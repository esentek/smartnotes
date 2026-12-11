// ROL:     INBOUND PORT
//          Gövdedeki bir seçime açıklama bağlayan use case.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// AddAnnotationRequest, açıklama ekleme isteği.
//
// KİMLİK TAŞIMIYOR: açıklamanın kimliğini sunucu üretiyor. İstemci
// üretseydi aynı kimliği iki kere gönderebilir ya da başka bir
// açıklamanın kimliğini tahmin edebilirdi.
//
// GÖVDE DE TAŞIMIYOR. İşareti istemci editörde koyuyor ve ilk
// oto-kayıtla geliyor. Sıra bu yönde olmak zorunda: işaretin taşıdığı
// kimliği bu uç üretiyor, yani kayıt önce doğmalı.
type AddAnnotationRequest struct {
	ID           string `uri:"id"`
	SelectedText string `json:"selectedText"`
}

// AddAnnotationHandler, nota yeni bir açıklama kaydı açar.
//
// İşaretli metin kaydın İÇİNDE saklanıyor ve işi GÖSTERİM: etiket sonuç
// sayfası "işaretli cümle"yi gösteriyor, silme onayı kullanıcıya hangi
// açıklamanın gideceğini söylüyor. İkisi de gövdeyi ayrıştırmadan
// buradan okunuyor. Konum bulmaya yaramıyor — o iş gövdedeki işaretin
// kendisinde (ADR-0032, 07 design → karar 12).
type AddAnnotationHandler struct {
	notes application.NoteRepository
}

func NewAddAnnotationHandler(notes application.NoteRepository) *AddAnnotationHandler {
	return &AddAnnotationHandler{notes: notes}
}

// Handle, açıklamayı açar ve notun güncel hâlini döner.
func (h *AddAnnotationHandler) Handle(
	ctx context.Context, req *AddAnnotationRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	metin, err := domain.ValidateSelectedText(req.SelectedText)
	if err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	// Depo sahipliği de sınırı da kendi sorgusunda kontrol ediyor; o
	// yüzden burada ayrıca okumuyoruz.
	if _, err := h.notes.AddAnnotation(ctx, userID, req.ID, metin); err != nil {
		return nil, err
	}

	// NOTUN TAMAMI dönüyor, yalnız yeni açıklama değil: istemcinin
	// gövdeye işareti koyabilmesi için kimliği, iplik listesini
	// çizebilmesi için de kayıtların son hâlini bilmesi gerekiyor.
	n, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	return ptr(application.ToNoteResponse(n)), nil
}
