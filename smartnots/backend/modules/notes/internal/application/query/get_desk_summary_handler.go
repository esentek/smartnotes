// ROL:     INBOUND PORT
//          Defter özetini dönen use case. Yalnız OKUYOR (ADR-0008).
// KALIP:   Query (CQRS'in okuma tarafı)

package query

import (
	"context"

	"smartnots/modules/notes/internal/application"
)

// GetDeskSummaryRequest, özet isteği.
//
// ALAN YOK ve olmamalı: kullanıcı kimliği context'ten okunuyor, istek
// tipinden değil. İstek tipi istemciden geliyor; istemcinin verdiği bir
// kimliğe güvenilseydi herkes başkasının defterinin büyüklüğünü
// öğrenebilirdi (ADR-0012, ADR-0027 kural 4).
type GetDeskSummaryRequest struct{}

// GetDeskSummaryHandler, defterin dört sayısını döner.
//
// Hesap sayfasındaki özet görünümü bunu çağırıyor. İSTEMCİ KENDİ
// ELİNDEKİ LİSTEDEN SAYMIYOR: ekranda o an yalnız açık konu başlığının
// notları duruyor, yani elindeki liste defterin tamamı değil. Saysaydı
// kullanıcı başka bir başlık açtığında özet sayısı değişirdi
// (`account-management` spec'i).
type GetDeskSummaryHandler struct {
	summaries application.DeskSummaryReader
}

func NewGetDeskSummaryHandler(
	summaries application.DeskSummaryReader,
) *GetDeskSummaryHandler {
	return &GetDeskSummaryHandler{summaries: summaries}
}

// Handle, özeti döner.
func (h *GetDeskSummaryHandler) Handle(
	ctx context.Context, _ *GetDeskSummaryRequest,
) (*application.DeskSummaryResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	s, err := h.summaries.Summary(ctx, userID)
	if err != nil {
		return nil, err
	}
	return application.ToDeskSummaryResponse(s), nil
}
