// ROL:     INBOUND PORT
//          Açıklama ipliğine halka ekleyen use case.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// AddTurnRequest, halka ekleme isteği.
//
// `kind` TAŞIMIYOR: şu an yalnız serbest halka var. Form halkası grup
// 8'de geliyor ve o gün alanın eklenmesi, istemcinin bugün gönderdiği
// bir değerin sessizce yok sayılmasından iyi.
//
// `seq` de taşımıyor: sıra numarasını depo veriyor, çünkü ipliğin o
// anki hâlini istemci bilmiyor.
type AddTurnRequest struct {
	ID           string          `uri:"id"`
	AnnotationID string          `uri:"annotationId"`
	Payload      domain.Document `json:"payload"`
}

// AddTurnHandler, ipliğin sonuna halka ekler.
//
// Halka GÖVDEYLE AYNI beyaz listeden geçiyor: ikisi de aynı araç
// çubuğunu kullanıyor (07 design → karar 11) ve iki ayrı beyaz liste
// zamanla birbirinden ayrı düşerdi.
type AddTurnHandler struct {
	notes application.NoteRepository
}

func NewAddTurnHandler(notes application.NoteRepository) *AddTurnHandler {
	return &AddTurnHandler{notes: notes}
}

// Handle, halkayı ekler ve notun güncel hâlini döner.
func (h *AddTurnHandler) Handle(
	ctx context.Context, req *AddTurnRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	// Kind BURADA veriliyor, istekten değil: istemciye halka türü
	// seçtirmek, ayrıştırıcısı olmayan bir türü kabul etmeye açık
	// kapı bırakmak olurdu.
	clean, err := domain.ValidateTurn(domain.Turn{
		Kind:    domain.TurnKindFree,
		Payload: req.Payload,
	})
	if err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	if _, err := h.notes.AddTurn(
		ctx, userID, req.ID, req.AnnotationID, clean.Payload,
	); err != nil {
		return nil, err
	}

	n, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	return ptr(application.ToNoteResponse(n)), nil
}
