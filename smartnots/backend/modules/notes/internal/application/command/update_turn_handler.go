// ROL:     INBOUND PORT
//          Bir halkanın içeriğini değiştiren use case.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// UpdateTurnRequest, halka güncelleme isteği.
type UpdateTurnRequest struct {
	ID           string          `uri:"id"`
	AnnotationID string          `uri:"annotationId"`
	TurnID       string          `uri:"turnId"`
	Payload      domain.Document `json:"payload"`
}

// UpdateTurnHandler, tek bir halkanın içeriğini değiştirir.
//
// YALNIZ o halka yazılıyor, iplik yeniden yazılmıyor: aynı anda başka
// bir halka eklenirse onu kaybetmemek için (07 design → karar 10).
//
// `seq` ve `kind` DEĞİŞMİYOR. Halkanın numarası ömrü boyunca aynı
// kalıyor; türü de bir düzenlemeyle değişecek bir şey değil.
type UpdateTurnHandler struct {
	notes application.NoteRepository
}

func NewUpdateTurnHandler(notes application.NoteRepository) *UpdateTurnHandler {
	return &UpdateTurnHandler{notes: notes}
}

// Handle, halkayı günceller ve notun güncel hâlini döner.
func (h *UpdateTurnHandler) Handle(
	ctx context.Context, req *UpdateTurnRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	temiz, err := domain.ValidateTurn(domain.Turn{
		Kind:    domain.TurnKindFree,
		Payload: req.Payload,
	})
	if err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	if err := h.notes.UpdateTurn(
		ctx, userID, req.ID, req.AnnotationID, req.TurnID, temiz.Payload,
	); err != nil {
		return nil, err
	}

	n, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	return ptr(application.ToNoteResponse(n)), nil
}
