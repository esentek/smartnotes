// ROL:     INBOUND PORT
//          Notun kaynak linkini değiştiren use case.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// UpdateSourceRequest, kaynak linki güncelleme isteği.
type UpdateSourceRequest struct {
	ID        string `uri:"id"`
	SourceURL string `json:"sourceUrl"`
}

// UpdateSourceHandler, notun kaynak linkini değiştirir.
//
// Link YALNIZ künye: sunucu o adrese hiçbir istek atmıyor ve içeriğini
// çekmiyor (ADR-0020). Bu yüzden değiştirilmesi dış dünyaya dokunan
// hiçbir iş tetiklemiyor; tek yaptığı saklanan dizeyi değiştirmek.
//
// Şema listesi `domain.ValidateSourceURL` içinde ve `http`/`https` ile
// sınırlı. Ad değiştirmeden AYRI bir uç, çünkü ikisinin kuralları ayrı:
// ad boş olamıyor, link olabiliyor.
type UpdateSourceHandler struct {
	notes application.NoteRepository
}

func NewUpdateSourceHandler(notes application.NoteRepository) *UpdateSourceHandler {
	return &UpdateSourceHandler{notes: notes}
}

// Handle, kaynak linkini değiştirir.
//
// Boş dize GEÇERLİ: kullanıcı kaynağı tamamen kaldırabiliyor. Not
// açılırken de link zorunlu değildi; sonradan zorunlu hâle gelmesi
// tutarsız olurdu.
func (h *UpdateSourceHandler) Handle(
	ctx context.Context, req *UpdateSourceRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	url, err := domain.ValidateSourceURL(req.SourceURL)
	if err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	// Sahiplik ÖNCE doğrulanıyor: başka hesabın notuna yazma denemesi
	// güncelleme sorgusuna hiç ulaşmıyor (ADR-0012).
	current, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}

	if err := h.notes.UpdateSourceURL(ctx, userID, req.ID, url); err != nil {
		return nil, err
	}

	current.SourceURL = url
	return ptr(application.ToNoteResponse(current)), nil
}
