// ROL:     INBOUND PORT
//          Notun gövdesini değiştiren use case.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// UpdateBodyRequest, gövde güncelleme isteği.
type UpdateBodyRequest struct {
	ID   string `uri:"id"`
	Body string `json:"body"`
}

// UpdateBodyHandler, notun gövdesini değiştirir.
//
// Gövde DÜZ METİN olarak saklanıyor; biçimlendirme işaretlemesi
// yorumlanmıyor (03-sozluk). İstemci yapıştırılan HTML'i düz metne
// indirgiyor ve çizerken de işaretleme yorumlamıyor (ADR-0021).
type UpdateBodyHandler struct {
	notes application.NoteRepository
}

func NewUpdateBodyHandler(notes application.NoteRepository) *UpdateBodyHandler {
	return &UpdateBodyHandler{notes: notes}
}

// Handle, gövdeyi değiştirir.
func (h *UpdateBodyHandler) Handle(
	ctx context.Context, req *UpdateBodyRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	body, err := domain.ValidateBody(req.Body)
	if err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	current, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}

	if err := h.notes.UpdateBody(ctx, userID, req.ID, body); err != nil {
		return nil, err
	}

	current.Body = body
	return ptr(application.ToNoteResponse(current)), nil
}
