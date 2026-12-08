// ROL:     INBOUND PORT
//          Konu başlığının adını değiştiren use case. Kayıt güncellediği için
//          command/ altında (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// RenameTopicRequest, yeniden adlandırma isteği.
//
// ID yol parametresinden geliyor (`uri:"id"`), ad gövdeden. Serve bind
// sırası gövde -> sorgu -> yol olduğu için gövdeden gelen bir `id` alanı
// yol parametresini EZEMİYOR: adres en bağlayıcı olan.
type RenameTopicRequest struct {
	ID   string `uri:"id"`
	Name string `json:"name"`
}

// RenameTopicHandler, konu başlığının adını değiştirir.
//
// Yalnız ad değişiyor. Üst başlık, ata zinciri ve alt başlıklar bu işlemde
// hiç ELLENMİYOR — taşıma ayrı bir uç (ADR-0022, "uç başına tek iş").
type RenameTopicHandler struct {
	topics application.TopicRepository
}

func NewRenameTopicHandler(
	topics application.TopicRepository,
) *RenameTopicHandler {
	return &RenameTopicHandler{topics: topics}
}

// Handle, adı değiştirir.
//
// Konu başlığı önce OKUNUYOR, sonra güncelleniyor. Doğrudan güncelleme de
// çalışırdı ama o zaman "konu başlığı yok" ile "ad çakıştı" ayırt edilemezdi:
// ikisi de güncellemenin başarısız olması olurdu. Okuma, var olmayan bir
// konu başlığı için net bir cevap veriyor.
//
// Okuma sahipliği de kontrol ediyor: başka hesabın konu başlığını "yok" görünüyor.
func (h *RenameTopicHandler) Handle(
	ctx context.Context, req *RenameTopicRequest,
) (*application.TopicResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	name, err := domain.ValidateName(req.Name)
	if err != nil {
		return nil, application.FromDomainError(err)
	}

	current, err := h.topics.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}

	if err := h.topics.Rename(ctx, userID, req.ID, name); err != nil {
		return nil, err
	}

	// Yanıt güncellenmiş hâli taşıyor: istemci ağacı yeniden çekmek
	// zorunda kalmıyor. Üst başlık okunan kayıttan geliyor, çünkü yeniden
	// adlandırma onu değiştirmiyor.
	return &application.TopicResponse{
		ID:       current.ID,
		ParentID: current.ParentID,
		Name:     name,
	}, nil
}
