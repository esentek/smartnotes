// ROL:     DRIVING ADAPTER
//          Serve'ün ikizi: JSON yerine BAYT taşıyan uçları bağlar
//          (yükleme ve indirme). Tekrar eden controller kodu burada da
//          yok (ADR-0007, ADR-0025).
// KALIP:   Template Method (GoF, davranışsal)

package httpserver

import (
	"context"
	"io"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"

	"smartnots/pkg/apperr"
)

// UploadHandler, gövdesi dosya olan use case.
//
// İMZA YALNIZ STDLIB TİPLERİ taşıyor. Fiber'ın kendi tiplerini geçirmek
// kolay olurdu ama application katmanı web çerçevesini göremiyor
// (ADR-0005) ve bu arayüzü orası karşılıyor.
type UploadHandler[I any, O any] interface {
	Handle(ctx context.Context, req *I, body io.Reader, size int64) (*O, error)
}

// ServeUpload, multipart bir dosya alan ucu bağlar.
//
// YOL VE SORGU PARAMETRELERİ bağlanıyor, GÖVDE bağlanmıyor: gövde
// dosyanın kendisi.
//
// Dosya BELLEĞE ALINMADAN akıtılıyor: `Open()` ile bir okuyucu açılıp
// handler'a veriliyor. Fiber'ın `SaveFile`'ı diske yazardı ve nereye
// yazılacağına karar vermek handler'ın işi.
func ServeUpload[I any, O any](
	h UploadHandler[I, O],
	field string,
	successStatus int,
	timeout time.Duration,
) fiber.Handler {
	return func(c fiber.Ctx) error {
		var req I

		if err := c.Bind().URI(&req); err != nil {
			return WriteError(c, apperr.Invalid(
				"request.invalid_params", "yol parametresi okunamadı"))
		}
		if err := c.Bind().Query(&req); err != nil {
			return WriteError(c, apperr.Invalid(
				"request.invalid_query", "sorgu parametresi okunamadı"))
		}

		fh, err := c.FormFile(field)
		if err != nil {
			return WriteError(c, apperr.Invalid(
				"request.file_missing", "istekte dosya yok"))
		}

		f, err := fh.Open()
		if err != nil {
			return WriteError(c, apperr.Invalid(
				"request.file_unreadable", "dosya okunamadı"))
		}
		defer func() { _ = f.Close() }()

		ctx, cancel := context.WithTimeout(c.Context(), timeout)
		defer cancel()

		// `fh.Size` İSTEMCİDEN geliyor ve yalan olabilir: handler onu
		// bilgi olarak alıyor, karar olarak değil. Gerçek boyut
		// okunurken sayılıyor.
		out, err := h.Handle(ctx, &req, f, fh.Size)
		if err != nil {
			return WriteError(c, err)
		}

		return c.Status(successStatus).JSON(out)
	}
}

// BlobHandler, yanıtı dosya olan use case.
//
// Dört değer dönüyor ve bu çirkin ama kasıtlı: okuyucu, tip, boyut ve
// hata. Bir yapı tipi tanımlamak daha okunur olurdu ama o tipin burada,
// yani `httpserver` içinde durması gerekirdi — ve application onu
// import edemiyor (ADR-0005).
type BlobHandler[I any] interface {
	Handle(ctx context.Context, req *I) (io.ReadCloser, string, int64, error)
}

// ServeBlob, yanıtı dosya olan ucu bağlar.
func ServeBlob[I any](h BlobHandler[I], timeout time.Duration) fiber.Handler {
	return func(c fiber.Ctx) error {
		var req I

		if err := c.Bind().URI(&req); err != nil {
			return WriteError(c, apperr.Invalid(
				"request.invalid_params", "yol parametresi okunamadı"))
		}

		ctx, cancel := context.WithTimeout(c.Context(), timeout)
		defer cancel()

		r, mime, size, err := h.Handle(ctx, &req)
		if err != nil {
			return WriteError(c, err)
		}

		// DOSYA BURADA KAPATILMIYOR ve bu kasıtlı.
		//
		// Gövde handler DÖNDÜKTEN SONRA yazılıyor: `SendStream`
		// okuyucuyu yalnız kaydediyor, baytları sunucu sonra çekiyor.
		// Burada bir `defer Close()` olsaydı dosya daha okunmadan
		// kapanır ve istemciye BOŞ yanıt giderdi — tarayıcıda "kırık
		// resim" olarak görünürdü.
		//
		// Kapatmayı fasthttp yapıyor: okuyucu `io.Closer` ise bütün
		// baytlar okunduktan sonra kapatıyor. Deneyle doğrulandı —
		// `defer` eklendiğinde dosya İKİ KERE kapanıyordu.

		c.Set(fiber.HeaderContentType, mime)

		// ÖNBELLEK KAPALI DEĞİL ama ÖZEL: dosya oturuma bağlı, ortak bir
		// vekil sunucu onu başka bir kullanıcıya veremez. İçerik hiç
		// değişmiyor (kimlik başına tek dosya), o yüzden tarayıcı uzun
		// süre tutabiliyor.
		c.Set(fiber.HeaderCacheControl, "private, max-age=86400")

		// Tarayıcı resmi GÖSTERSİN, indirmesin.
		c.Set(fiber.HeaderContentDisposition, "inline")

		if size > 0 {
			c.Set(fiber.HeaderContentLength, strconv.FormatInt(size, 10))
		}

		// Boyut VERİLİYOR: verilmezse fasthttp gövdeyi parça parça
		// (chunked) gönderiyor ve tarayıcı resmin ne kadar olduğunu
		// bilmiyor.
		if size <= 0 {
			// Boyutu bilinmeyen kayit: parca parca gonderiliyor.
			// Sifir verilseydi govde hic yazilmazdi.
			return c.SendStream(r)
		}
		return c.SendStream(r, int(size))
	}
}
