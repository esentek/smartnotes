// ROL:     INBOUND PORT
//          Yüklenmiş bir resmi okuyan use case.
// KALIP:   Query (CQRS)

package query

import (
	"context"
	"io"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// GetFileRequest, dosya isteği.
type GetFileRequest struct {
	ID string `uri:"id"`
}

// GetFileHandler, dosyayı açar.
//
// İKİ ADIM: önce künye (sahiplik burada kontrol ediliyor), sonra
// baytlar. Doğrudan diskten okunsaydı sahiplik hiç sorulmazdı ve
// kimliği bilen herkes dosyayı indirirdi.
//
// Baytlar BELLEĞE ALINMIYOR: açık bir okuyucu dönüyor ve kenar onu
// doğrudan yanıta akıtıyor. 10 MB'lik dosyaları belleğe almak, aynı
// anda gelen birkaç istekte sunucuyu şişirirdi.
type GetFileHandler struct {
	files application.FileRepository
	store application.FileStore
}

func NewGetFileHandler(
	files application.FileRepository,
	store application.FileStore,
) *GetFileHandler {
	return &GetFileHandler{files: files, store: store}
}

// Handle, dosyayı açar: okuyucu, tip ve boyut.
//
// Dönüş tipleri STDLIB: application katmanı web çerçevesini görmüyor
// (ADR-0005). Kenarın ihtiyaç duyduğu üç bilgi bunlar.
func (h *GetFileHandler) Handle(
	ctx context.Context, req *GetFileRequest,
) (io.ReadCloser, string, int64, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, "", 0, err
	}

	if !h.store.Available() {
		return nil, "", 0, application.ErrFileStoreUnavailable()
	}

	kunye, err := h.files.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, "", 0, application.FromNoteDomainError(err)
	}

	r, err := h.store.Open(ctx, userID, kunye.ID, domain.ExtensionFor(kunye.Mime))
	if err != nil {
		return nil, "", 0, application.FromNoteDomainError(err)
	}

	return r, kunye.Mime, kunye.Size, nil
}
