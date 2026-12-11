// ROL:     INBOUND PORT
//          Nota resim yükleyen use case.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"bufio"
	"context"
	"io"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// UploadImageRequest, resim yükleme isteği.
//
// GÖVDE TAŞIMIYOR: baytlar ayrı geliyor (multipart). Buradaki tek şey
// resmin hangi nota ait olduğu.
type UploadImageRequest struct {
	ID string `uri:"id"`
}

// UploadImageResponse, yüklenen dosyanın künyesi.
//
// NOTUN TAMAMI DÖNMÜYOR, diğer uçların aksine: gövde henüz değişmedi.
// İstemci bu adresi alıp düğümü kendisi koyuyor ve gövde oto-kayıtla
// gidiyor (07 design → karar 15).
type UploadImageResponse struct {
	ID  string `json:"id"`
	Src string `json:"src"`

	Mime string `json:"mime"`
	Size int64  `json:"size"`
}

// UploadImageHandler, resmi diske yazar ve künyesini kaydeder.
//
// SIRA: tip oku → diske yaz → künyeyi kaydet. Künye yazılamazsa dosya
// siliniyor; silme de başarısız olursa diskte öksüz bir dosya kalıyor
// ve bu kabul edilmiş bir bedel (ADR-0033).
//
// Tersi sıra — önce künye, sonra dosya — daha güvenli görünürdü ama
// dosya yazılamadığında veritabanında karşılığı olmayan bir künye
// bırakırdı: kullanıcı resmi görür, tıklayınca açılmazdı.
type UploadImageHandler struct {
	notes application.NoteRepository
	files application.FileRepository
	store application.FileStore

	maxBytes int64
}

func NewUploadImageHandler(
	notes application.NoteRepository,
	files application.FileRepository,
	store application.FileStore,
	maxBytes int64,
) *UploadImageHandler {
	return &UploadImageHandler{
		notes:    notes,
		files:    files,
		store:    store,
		maxBytes: maxBytes,
	}
}

// Handle, dosyayı yükler.
//
// `body` okunurken SINIRLANIYOR: `maxBytes + 1` bayta kadar okunuyor ve
// fazlası geldiyse reddediliyor. Sınırsız okumak, tek bir isteğin diski
// doldurabilmesi demekti.
func (h *UploadImageHandler) Handle(
	ctx context.Context, req *UploadImageRequest, body io.Reader, _ int64,
) (*UploadImageResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	if !h.store.Available() {
		return nil, application.ErrFileStoreUnavailable()
	}

	// NOT BU KULLANICININ MI: sahiplik burada kontrol ediliyor, yoksa
	// başkasının notuna dosya bağlanabilirdi.
	if _, err := h.notes.FindByID(ctx, userID, req.ID); err != nil {
		return nil, err
	}

	// TİP DOSYANIN İÇERİĞİNDEN okunuyor, istemcinin söylediğinden değil.
	// `bufio` ile önden bakılıyor ve o baytlar kaybolmuyor.
	okuyucu := bufio.NewReaderSize(body, domain.MaxImageSniff*2)
	bas, err := okuyucu.Peek(domain.MaxImageSniff)
	if err != nil && err != io.EOF && len(bas) == 0 {
		return nil, application.ErrFileEmpty()
	}
	if len(bas) == 0 {
		return nil, application.ErrFileEmpty()
	}

	mime := domain.SniffImageMime(bas)
	if mime == "" {
		return nil, application.ErrFileTypeNotAllowed()
	}
	uzanti := domain.ExtensionFor(mime)

	id := h.files.NewID()

	// Sınırdan BİR FAZLA bayt okunuyor: tam sınırda biten dosya geçerli,
	// bir fazlası reddediliyor. Sınırı okumadan önce bilmek mümkün
	// değil — `Content-Length` istemciden geliyor ve yalan olabilir.
	sinirli := io.LimitReader(okuyucu, h.maxBytes+1)

	n, err := h.store.Write(ctx, userID, id, uzanti, sinirli)
	if err != nil {
		return nil, err
	}

	if n == 0 {
		_ = h.store.Remove(ctx, userID, id, uzanti)
		return nil, application.ErrFileEmpty()
	}
	if n > h.maxBytes {
		_ = h.store.Remove(ctx, userID, id, uzanti)
		return nil, application.ErrFileTooLarge(h.maxBytes / (1024 * 1024))
	}

	kunye := application.StoredFile{
		ID:     id,
		UserID: userID,
		NoteID: req.ID,
		Mime:   mime,
		Size:   n,
	}
	if err := h.files.Create(ctx, kunye); err != nil {
		_ = h.store.Remove(ctx, userID, id, uzanti)
		return nil, err
	}

	return &UploadImageResponse{
		ID:   id,
		Src:  domain.FileSrc(id),
		Mime: mime,
		Size: n,
	}, nil
}
