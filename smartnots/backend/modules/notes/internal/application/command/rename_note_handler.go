// ROL:     INBOUND PORT
//          Notun adını değiştiren use case.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// RenameNoteRequest, not adı değiştirme isteği.
//
// ID yol parametresinden geliyor (`uri:"id"`), ad gövdeden.
type RenameNoteRequest struct {
	ID    string `uri:"id"`
	Title string `json:"title"`
}

// RenameNoteHandler, notun adını değiştirir.
//
// Ad, gövde, statü ve konu başlığı AYRI uçlar. Tek bir "güncelle" ucu her
// istekte hangi alanın değiştiğini çözmek zorunda kalır ve dört ayrı kural
// kümesi tek yere girerdi (ADR-0022, "uç başına tek iş").
type RenameNoteHandler struct {
	notes application.NoteRepository
}

func NewRenameNoteHandler(notes application.NoteRepository) *RenameNoteHandler {
	return &RenameNoteHandler{notes: notes}
}

// Handle, adı değiştirir.
//
// Not önce OKUNUYOR: okuma sahipliği de kontrol ediyor ve var olmayan bir
// not için net bir cevap veriyor. Doğrudan güncelleme yapılsaydı "not yok"
// ile "yazma başarısız" ayırt edilemezdi.
func (h *RenameNoteHandler) Handle(
	ctx context.Context, req *RenameNoteRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	title, err := domain.ValidateTitle(req.Title)
	if err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	current, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}

	if err := h.notes.UpdateTitle(ctx, userID, req.ID, title); err != nil {
		return nil, err
	}

	current.Title = title
	return ptr(application.ToNoteResponse(current)), nil
}
