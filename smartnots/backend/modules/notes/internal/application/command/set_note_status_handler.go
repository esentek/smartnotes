// ROL:     INBOUND PORT
//          Notun okuma statüsünü değiştiren use case.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// SetNoteStatusRequest, statü değiştirme isteği.
type SetNoteStatusRequest struct {
	ID     string `uri:"id"`
	Status string `json:"status"`
}

// SetNoteStatusHandler, notun okuma statüsünü değiştirir.
//
// Dört değer SABİT ve kodda duruyor; kullanıcı ekleyemez, silemez,
// yeniden adlandıramaz (topic-tree spec'i). Tanınmayan bir değer
// reddediliyor — istemci sabit yazmış olsa bile sunucu doğruluyor, çünkü
// istemci doğrulaması bir güvenlik sınırı değil (ADR-0027 kural 21).
type SetNoteStatusHandler struct {
	notes application.NoteRepository
}

func NewSetNoteStatusHandler(
	notes application.NoteRepository,
) *SetNoteStatusHandler {
	return &SetNoteStatusHandler{notes: notes}
}

// Handle, statüyü değiştirir.
func (h *SetNoteStatusHandler) Handle(
	ctx context.Context, req *SetNoteStatusRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	status := domain.ReadingStatus(req.Status)
	if err := domain.ValidateStatus(status); err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	current, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}

	if err := h.notes.UpdateStatus(ctx, userID, req.ID, status); err != nil {
		return nil, err
	}

	current.Status = status
	return ptr(application.ToNoteResponse(current)), nil
}
