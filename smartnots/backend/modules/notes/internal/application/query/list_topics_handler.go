// ROL:     INBOUND PORT
//          Kullanıcının bütün konu başlıklarını dönen use case. Yalnız OKUYOR,
//          bu yüzden query/ altında (ADR-0008).
// KALIP:   Query (CQRS'in okuma tarafı)

package query

import (
	"context"

	"smartnots/modules/notes/internal/application"
)

// ListTopicsRequest, konu ağacı isteği.
//
// ALAN YOK ve olmamalı: kullanıcı kimliği context'ten okunuyor. Bir
// `userId` alanı olsaydı istemci oraya başkasının kimliğini yazıp onun
// ağacını okuyabilirdi (ADR-0027 kural 4).
type ListTopicsRequest struct{}

// ListTopicsHandler, kullanıcının bütün konu başlıklarını döner.
//
// Ağacın TAMAMI tek istekte dönüyor ve düz liste hâlinde: her kayıt üst
// konu başlığını taşıyor, istemci ağacı ondan kuruyor.
//
// İç içe JSON döndürmek de mümkündü ama elendi: aynı veri iki biçimde
// dolaşır ve iç içe biçim yalnız istemciye hizmet eder — sunucu tarafında
// hiçbir yerde kullanılmıyor (design → karar 9).
//
// Konu başlığı başına ayrı istek YAPILMIYOR: on seviyelik bir ağaç on istek
// demek olurdu ve her biri ağ turu.
type ListTopicsHandler struct {
	topics application.TopicRepository
}

func NewListTopicsHandler(
	topics application.TopicRepository,
) *ListTopicsHandler {
	return &ListTopicsHandler{topics: topics}
}

// Handle, konu başlığı listesini döner.
//
// Hiç konu başlığı yoksa boş liste dönüyor, hata değil: yeni kullanıcının
// defteri boş ve bu normal bir durum. Hata dönülse istemci açılışta hata
// ekranı gösterirdi.
func (h *ListTopicsHandler) Handle(
	ctx context.Context, _ *ListTopicsRequest,
) (*application.TopicListResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := h.topics.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return application.ToTopicListResponse(rows), nil
}
