// ROL:     INBOUND PORT
//          Notu silen use case.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
)

// DeleteNoteRequest, silme isteği.
type DeleteNoteRequest struct {
	ID string `uri:"id"`
}

// DeleteNoteHandler, notu siler.
//
// Konu başlığı silmenin aksine KOŞUL YOK: notun altında bir şey yok.
// Açıklama sonraki fazda geldiğinde bu handler'a dönülüp açıklamaların da
// silinmesi gerekecek — o faz bu dosyayı değiştirecek.
//
// Onay istemci tarafında soruluyor: geri alınamaz bir iş ve çöp kutusu yok.
type DeleteNoteHandler struct {
	notes application.NoteRepository
}

func NewDeleteNoteHandler(
	notes application.NoteRepository,
) *DeleteNoteHandler {
	return &DeleteNoteHandler{notes: notes}
}

// Handle, notu siler.
//
// Yanıt YOK: 204 dönüyor ve gövdesi boş. Silinen kaydı geri döndürmenin
// anlamı olmazdı.
func (h *DeleteNoteHandler) Handle(
	ctx context.Context, req *DeleteNoteRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.notes.Delete(ctx, userID, req.ID); err != nil {
		return nil, err
	}
	return nil, nil
}
