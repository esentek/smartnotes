// ROL:     INBOUND PORT
//          Etiketleri listeleyen ve bir etiketin eşleşmelerini getiren
//          use case'ler.
// KALIP:   Query (CQRS)

package query

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// ListTagsRequest, etiket listesi isteği. Parametre taşımıyor: kapsam
// yok, kullanıcı kimliği context'ten geliyor.
type ListTagsRequest struct{}

// ListTagsHandler, kullanıcının bütün etiketlerini listeler.
//
// KAPSAM YOK: defterin tamamı (08 design → karar 3). Etiketin işi
// dağınık yerlerdeki cümleleri birleştirmek; konu başlığıyla
// sınırlansaydı asıl ihtiyacın doğduğu yerde — aynı konuyu iki ayrı
// dalda işlemiş kullanıcıda — işe yaramazdı.
type ListTagsHandler struct {
	tags application.TagIndex
}

func NewListTagsHandler(tags application.TagIndex) *ListTagsHandler {
	return &ListTagsHandler{tags: tags}
}

// Handle, etiketleri döner.
func (h *ListTagsHandler) Handle(
	ctx context.Context, _ *ListTagsRequest,
) (*application.TagListResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := h.tags.ListTags(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := application.ToTagListResponse(rows)
	return &out, nil
}

// GetTagRequest, bir etiketin eşleşmeleri isteği.
//
// Ad YOLDA geliyor. Sorgu parametresi de olabilirdi ama o zaman adres
// paylaşılabilir bir şey olmaktan çıkardı: yol, görünümün kimliği
// (08 design → karar 8).
type GetTagRequest struct {
	Tag string `uri:"tag"`
}

// GetTagHandler, bir etiketin bütün eşleşmelerini getirir.
type GetTagHandler struct {
	tags application.TagIndex
}

func NewGetTagHandler(tags application.TagIndex) *GetTagHandler {
	return &GetTagHandler{tags: tags}
}

// Handle, eşleşmeleri döner.
//
// Eşleşmesi olmayan ad BOŞ liste veriyor, 404 DEĞİL: etiket ayrı bir
// kayıt değil, bir ad. "Yok" diyebilmek için var olan etiketlerin
// listesini tutmak gerekirdi ve o liste zaten açıklamaların içinden
// türüyor.
func (h *GetTagHandler) Handle(
	ctx context.Context, req *GetTagRequest,
) (*application.TagMatchListResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	// Ad takılırken normalleştiği için aranırken de aynı işlemden
	// geçiyor: yoksa adresten gelen `"  ddd  "` hiçbir şey bulamazdı.
	name := domain.NormalizeTag(req.Tag)

	eslesmeler, err := h.tags.FindByTag(ctx, userID, name)
	if err != nil {
		return nil, err
	}
	out := application.ToTagMatchListResponse(name, eslesmeler)
	return &out, nil
}
