// ROL:     INBOUND PORT
//          Bir halkayı silen use case.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
)

// DeleteTurnRequest, halka silme isteği.
type DeleteTurnRequest struct {
	ID           string `uri:"id"`
	AnnotationID string `uri:"annotationId"`
	TurnID       string `uri:"turnId"`
}

// DeleteTurnHandler, ipliğin tek halkasını siler.
//
// AÇIKLAMAYI SİLMİYOR. Son halka da silinse açıklama ve işareti yerinde
// kalıyor: iplik boş bir açıklama geçerli bir hâl, kullanıcı sonra
// yeniden yazabilir. Açıklamanın kendisi, gövdeden işareti kalkınca
// gidiyor (07 design → karar 13).
//
// Kalan halkaların numaraları DEĞİŞMİYOR — bir halkaya verilen numara
// ömrü boyunca aynı kalıyor, yoksa açık bir ipliğin numaraları
// kullanıcının gözü önünde kayardı.
type DeleteTurnHandler struct {
	notes application.NoteRepository
}

func NewDeleteTurnHandler(notes application.NoteRepository) *DeleteTurnHandler {
	return &DeleteTurnHandler{notes: notes}
}

// Handle, halkayı siler ve notun güncel hâlini döner.
func (h *DeleteTurnHandler) Handle(
	ctx context.Context, req *DeleteTurnRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.notes.DeleteTurn(
		ctx, userID, req.ID, req.AnnotationID, req.TurnID,
	); err != nil {
		return nil, err
	}

	n, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	return ptr(application.ToNoteResponse(n)), nil
}
