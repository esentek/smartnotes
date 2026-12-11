// ROL:     INBOUND PORT + DRIVING ADAPTER
//          Dosyada iki şey var:
//            Handler[I,O] → inbound port sözleşmesi; use case'lerin (command /
//                           query handler'larının) karşıladığı şekil.
//            Serve[I,O]   → o port'u HTTP'ye bağlayan driving adapter'ı
//                           üreten jenerik fabrika (ADR-0007). WriteError da
//                           hata -> HTTP çevirisiyle aynı adaptör işidir.
//
//          Port'un burada (pkg/) durması iç katmanın dışa taşındığı anlamına
//          gelmez; Go kuralı gereği arayüz onu KULLANAN pakette tanımlanır ve
//          onu kullanan Serve'dür. Application tarafı bu arayüzü import etmez,
//          yalnız aynı imzaya sahip olduğu için örtük (implicit) karşılar —
//          bu yüzden bağımlılık yönü bozulmaz.
//
//          Alan bilgisi taşımaz; her modülün api/ katmanı kendi rotalarını bu
//          mekanizmayla kurar. Asıl driving adapter (rota tablosu) modülün
//          api/ katmanında kalır.
// KALIP:   Adapter (GoF, yapısal) + Go Generics

package httpserver

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"

	"smartnots/pkg/apperr"
)

// Handler, inbound port: bir istek (I) alır, bir yanıt (O) döner.
//
// Somut handler'lar (CreateNoteHandler gibi) yalnız bu imzaya sahip bir Handle
// metoduyla bu arayüzü örtük (implicit) karşılar; httpserver'ı import etmeleri
// gerekmez. Go'da "implements" anahtar kelimesi yok.
type Handler[I any, O any] interface {
	Handle(ctx context.Context, req *I) (*O, error)
}

// Serve, hexagonal mimarideki DRIVING ADAPTER'ı (primary / inbound adapter)
// üreten fonksiyondur: dış dünyadan (HTTP) gelen isteği alıp uygulamanın
// inbound port'unu çağıran, dönen sonucu yine dış dünyanın formatına çeviren
// taraf. Klasik katmanlı projelerdeki Controller'ın bu mimarideki karşılığı
// budur.
//
// Orada her kaynak için bir controller sınıfı yazılır ve Create/Update/Delete
// metotlarının her biri aynı dört adımı tekrar eder: isteği çöz, use case'i
// çağır, hatayı HTTP koduna çevir, yanıtı serileştir. Burada o dört adım tek
// bir jenerik fonksiyonda toplanmıştır — controller sınıfı yazmak yerine
// controller üretiliyor.
//
// Tip parametreleri derleme anında bağlandığı için istek ve yanıt tipleri
// sözleşmede görünür; any taşımaya ve tip dönüştürmeye gerek kalmaz.
//
// Akış: gövdeyi, sorgu dizisini, yol parametrelerini ve başlıkları I'ya bind
// et, h.Handle'ı çağır, başarıda successStatus koduyla O'yu JSON yaz.
// successStatus 204 ise ya da çıktı nil ise gövdesiz yanıt döner; hata
// apperr.Kind'ına göre HTTP koduna çevrilir.
//
// Bind sırası en genelden en özele: gövde -> sorgu -> yol -> başlık. Aynı alan
// iki yerden gelirse sonraki kazanır; yol parametresi gövdeyi ezer, çünkü
// adresin kendisi en bağlayıcı olanıdır. İstek struct'ında alanlar `json:`,
// `query:`, `uri:` ve `header:` etiketleriyle işaretlenir.
//
// timeout, bu ucun toplam süre sınırı. Tek bir kronometre başlar ve bütün
// katmanlar aynı saati paylaşır: handler'ın harcadığı süre repo'ya kalan
// süreden düşer. Süre dolunca context iptal olur ve sürücü işlemi bırakır.
// Sınır olmazsa yanıt vermeyen bir sorgu bağlantıyı süresiz tutar.
func Serve[I any, O any](
	h Handler[I, O],
	successStatus int,
	timeout time.Duration,
) fiber.Handler {
	return func(c fiber.Ctx) error {
		var req I

		// Gövde YALNIZCA varsa okunur. Fiber v3'te gövdesiz bir GET isteğinde
		// Bind().Body() hata döndürebiliyor; bu kontrol olmadan her okuma ucu
		// 400 dönerdi.
		if len(c.Body()) > 0 {
			if err := c.Bind().Body(&req); err != nil {
				return WriteError(c, apperr.Invalid(
					"request.invalid_body", "istek gövdesi okunamadı"))
			}
		}
		if err := c.Bind().Query(&req); err != nil {
			return WriteError(c, apperr.Invalid(
				"request.invalid_query", "sorgu parametresi okunamadı"))
		}
		if err := c.Bind().URI(&req); err != nil {
			return WriteError(c, apperr.Invalid(
				"request.invalid_params", "yol parametresi okunamadı"))
		}
		if err := c.Bind().Header(&req); err != nil {
			return WriteError(c, apperr.Invalid(
				"request.invalid_header", "istek başlığı okunamadı"))
		}

		ctx, cancel := context.WithTimeout(c.Context(), timeout)
		defer cancel()

		out, err := h.Handle(ctx, &req)
		if err != nil {
			return WriteError(c, err)
		}

		if successStatus == fiber.StatusNoContent || out == nil {
			return c.SendStatus(fiber.StatusNoContent)
		}
		return c.Status(successStatus).JSON(out)
	}
}

// WriteError, bir hatayı apperr.Kind'ına göre HTTP yanıtına çevirir; api/
// katmanının tekrar eden hata-yazma kodunu tek yere toplar (ADR-0014).
//
// İki yol var ve ayrımı bilinçli:
//
//	BEKLENEN hata (apperr.Kind'ı olan) — doğrudan burada yazılır. Kod ve mesaj
//	istemciye geçer, log'a bir şey yazılmaz: kullanıcı yanlış veri girdiğinde
//	log kirletmenin anlamı yok.
//
//	BEKLENMEYEN hata (zincirde apperr yok ya da Kind'ı Unknown) — yazılmaz,
//	Fiber'a GERİ DÖNDÜRÜLÜR. Böylece server.go'daki errorHandler devreye girer,
//	hatayı yol ve yöntemle birlikte log'a yazar ve istemciye tek tip 500 gövdesi
//	döner. Burada yanıt yazılsaydı o log hiç oluşmazdı — 500'ler sessizce
//	kaybolurdu.
func WriteError(c fiber.Ctx, err error) error {
	if ae, ok := apperr.From(err); ok && ae.Kind != apperr.KindUnknown {
		return c.Status(kindToHTTP(ae.Kind)).JSON(fiber.Map{
			"code":    ae.Code,
			"message": ae.Message,
		})
	}
	return err
}

func kindToHTTP(k apperr.Kind) int {
	switch k {
	case apperr.KindInvalid:
		return fiber.StatusBadRequest
	case apperr.KindUnauthorized:
		return fiber.StatusUnauthorized
	case apperr.KindForbidden:
		return fiber.StatusForbidden
	case apperr.KindNotFound:
		return fiber.StatusNotFound
	case apperr.KindConflict:
		return fiber.StatusConflict
	case apperr.KindUnavailable:
		return fiber.StatusServiceUnavailable
	default:
		return fiber.StatusInternalServerError
	}
}
