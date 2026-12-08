// ROL:     INBOUND PORT
//          Dört okuma statüsünü dönen use case. Yalnız OKUYOR, bu yüzden
//          query/ altında (ADR-0008).
// KALIP:   Query (CQRS'in okuma tarafı)

package query

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// ListReadingStatusesRequest, statü listesi isteği.
type ListReadingStatusesRequest struct{}

// ListReadingStatusesHandler, dört okuma statüsünü döner.
//
// NEDEN BİR UÇ VAR: dört ad hem sunucuda hem istemcide yazılsaydı iki
// doğruluk kaynağı olurdu ve biri değişince diğeri sessizce bozulurdu.
// Maliyeti açılışta tek bir istek (design → karar 7).
//
// DEPO YOK: statüler sabit ve kodda duruyor. Veritabanında bir "statüler"
// koleksiyonu olsaydı kullanıcı onu değiştirebilir ya da bir kayıt
// silinebilirdi; dört adın sabit olması ürünün kararı
// (01-kullanici-akislari → 8).
//
// Kullanıcı kimliği DE OKUNMUYOR: dönen bilgi herkes için aynı ve gizli
// bir şey taşımıyor. Oturum şartını koruma tablosu koyuyor
// (cmd/server/main.go); burada ikinci bir kontrol, kimliğe göre
// değişmeyen bir cevap için gereksiz olurdu.
type ListReadingStatusesHandler struct{}

func NewListReadingStatusesHandler() *ListReadingStatusesHandler {
	return &ListReadingStatusesHandler{}
}

// Handle, dört statüyü sabit sırayla döner.
func (h *ListReadingStatusesHandler) Handle(
	_ context.Context, _ *ListReadingStatusesRequest,
) (*application.ReadingStatusListResponse, error) {
	return application.ToReadingStatusListResponse(domain.ReadingStatuses()), nil
}
