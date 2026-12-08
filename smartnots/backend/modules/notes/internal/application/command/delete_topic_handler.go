// ROL:     INBOUND PORT
//          Konu başlığı silen use case. Kayıt sildiği için command/ altında
//          (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
)

// DeleteTopicRequest, silme isteği.
type DeleteTopicRequest struct {
	ID string `uri:"id"`
}

// DeleteTopicHandler, konu başlığını siler — yalnızca içi boşsa.
//
// ZİNCİRLEME SİLME YOK. Bir konu başlığını silmek altındaki yüzlerce notu
// götürebilir ve geri alma mekanizması yok. Kullanıcı önce içini
// boşaltıyor; bu, bir yanlış tıklamanın defteri silmesini engelliyor.
//
// Doluluk iki kaynağa bakıyor ve ikisi ayrı port: alt başlıklar konu başlığı
// deposunun, notlar NoteCounter'ın işi. Not bu fazda henüz yazılmadı;
// `notes` koleksiyonu da yok ve sayım sıfır dönüyor. Kural yine de bugün
// çalışıyor, not fazı geldiğinde buraya dönmek gerekmiyor
// (design → karar 8).
type DeleteTopicHandler struct {
	topics application.TopicRepository
	notes  application.NoteCounter
}

func NewDeleteTopicHandler(
	topics application.TopicRepository,
	notes application.NoteCounter,
) *DeleteTopicHandler {
	return &DeleteTopicHandler{topics: topics, notes: notes}
}

// Handle, konu başlığını siler.
//
// Yanıt tipi *TopicResponse ama her zaman nil dönüyor: silme işleminin
// döndürecek bir kaynağı yok. Serve bunu 204 olarak yazıyor.
//
// Kontrol sırası — önce alt başlık, sonra not:
//
// İkisi de aynı hatayı veriyor, dolayısıyla sıra kullanıcıya görünmüyor.
// Ama alt başlık sayımı aynı koleksiyonda ve index'li; not sayımı başka bir
// koleksiyona gidiyor. Ucuz olan önce koşuyor ve çoğu durumda ikinciye hiç
// gerek kalmıyor.
func (h *DeleteTopicHandler) Handle(
	ctx context.Context, req *DeleteTopicRequest,
) (*application.TopicResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	// Varlık ve sahiplik kontrolü. Doğrudan silme de çalışırdı ama o zaman
	// "konu başlığı yok" ile "konu başlığı dolu" ayırt edilemezdi.
	if _, err := h.topics.FindByID(ctx, userID, req.ID); err != nil {
		return nil, err
	}

	children, err := h.topics.CountChildren(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	if children > 0 {
		return nil, application.ErrNotEmpty()
	}

	notes, err := h.notes.CountByTopic(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	if notes > 0 {
		return nil, application.ErrNotEmpty()
	}

	if err := h.topics.Delete(ctx, userID, req.ID); err != nil {
		return nil, err
	}
	return nil, nil
}
