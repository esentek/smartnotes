// ROL:     INBOUND PORT
//          Bir konu başlığını ve bütün torunlarını dönen use case. Yalnız OKUYOR,
//          bu yüzden query/ altında (ADR-0008).
// KALIP:   Query (CQRS'in okuma tarafı)

package query

import (
	"context"

	"smartnots/modules/notes/internal/application"
)

// GetSubtreeRequest, alt ağaç isteği.
type GetSubtreeRequest struct {
	ID string `uri:"id"`
}

// GetSubtreeHandler, verilen konu başlığını ve bütün torunlarını döner.
//
// Ürünün ana özelliği buna dayanıyor: kullanıcı bir üst başlık seçtiğinde o
// konu başlığının VE altındaki bütün konu başlıklarının notlarından gelen etiketler
// toplanıyor. Kapsamı belirleyen liste bu uçtan geliyor.
//
// Sonuç seçilen konu başlığının KENDİSİNİ de içeriyor — "bu konu başlığı ve altındakiler"
// kapsamı kullanıcı akışında böyle tanımlı. İçermeseydi üst başlığa
// doğrudan bağlı notlar kapsam dışında kalırdı.
//
// Derinlik sonucu etkilemiyor: ata zinciri sayesinde üç kat aşağıdaki bir
// torun da aynı tek sorguda geliyor (design → karar 1).
type GetSubtreeHandler struct {
	topics application.TopicRepository
}

func NewGetSubtreeHandler(
	topics application.TopicRepository,
) *GetSubtreeHandler {
	return &GetSubtreeHandler{topics: topics}
}

// Handle, alt ağacı döner.
//
// Konu başlığı yoksa ya da sahibi bu kullanıcı değilse "bulunamadı" dönüyor; iki
// durum ayırt edilmiyor (ADR-0012).
func (h *GetSubtreeHandler) Handle(
	ctx context.Context, req *GetSubtreeRequest,
) (*application.TopicListResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := h.topics.Subtree(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	return application.ToTopicListResponse(rows), nil
}
