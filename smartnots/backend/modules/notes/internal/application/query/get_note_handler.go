// ROL:     INBOUND PORT
//          Tek bir notu dönen use case. Yalnız OKUYOR (ADR-0008).
// KALIP:   Query (CQRS'in okuma tarafı)

package query

import (
	"context"

	"smartnots/modules/notes/internal/application"
)

// GetNoteRequest, tek not isteği.
type GetNoteRequest struct {
	ID string `uri:"id"`
}

// GetNoteHandler, bir notu döner.
type GetNoteHandler struct {
	notes application.NoteRepository
}

func NewGetNoteHandler(notes application.NoteRepository) *GetNoteHandler {
	return &GetNoteHandler{notes: notes}
}

// Handle, notu döner.
//
// Not yoksa ya da başka hesaba aitse bulunamadı dönüyor. Okuma SIRAYI
// BOZMUYOR: liste "en son güncellenen önce" sıralı ve okuma bir
// güncelleme değil. Okuma da sırayı oynatsaydı kullanıcı baktığı notu bir
// daha bulamazdı (design → karar 3).
func (h *GetNoteHandler) Handle(
	ctx context.Context, req *GetNoteRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	note, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}

	out := application.ToNoteResponse(note)
	return &out, nil
}
