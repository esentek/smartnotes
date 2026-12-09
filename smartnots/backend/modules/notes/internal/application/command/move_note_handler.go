// ROL:     INBOUND PORT
//          Notu başka bir konu başlığının altına taşıyan use case.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/pkg/apperr"
)

// MoveNoteRequest, not taşıma isteği.
type MoveNoteRequest struct {
	ID      string `uri:"id"`
	TopicID string `json:"topicId"`
}

// MoveNoteHandler, notu başka bir konu başlığının altına taşır.
//
// TAŞIMA STATÜYÜ DEĞİŞTİRMEZ (01-kullanici-akislari → 8). Okunacaklar'daki
// bir not "Spor" başlığına taşınırsa Spor / Okunacaklar'da durur. Bu
// yüzden depo metodu yalnız konu başlığına dokunuyor; statüye hiç
// değmiyor ve kural kazara bozulamıyor.
type MoveNoteHandler struct {
	notes  application.NoteRepository
	topics application.TopicRepository
}

func NewMoveNoteHandler(
	notes application.NoteRepository,
	topics application.TopicRepository,
) *MoveNoteHandler {
	return &MoveNoteHandler{notes: notes, topics: topics}
}

// Handle, notu taşır.
//
// Hedef başlığın varlığı VE sahipliği doğrulanıyor. Doğrulanmasaydı bir
// kullanıcı kendi notunu başkasının başlığının altına "taşıyıp"
// kaybedebilirdi: not artık kendi ağacında hiçbir yerde görünmezdi.
func (h *MoveNoteHandler) Handle(
	ctx context.Context, req *MoveNoteRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	if req.TopicID == "" {
		return nil, application.ErrTopicRequired()
	}

	current, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}

	if _, err := h.topics.FindByID(ctx, userID, req.TopicID); err != nil {
		if apperr.IsNotFound(err) {
			return nil, application.ErrParentNotFound()
		}
		return nil, err
	}

	if err := h.notes.UpdateTopic(ctx, userID, req.ID, req.TopicID); err != nil {
		return nil, err
	}

	current.TopicID = req.TopicID
	return ptr(application.ToNoteResponse(current)), nil
}
