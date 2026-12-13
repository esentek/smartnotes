// ROL:     INBOUND PORT
//          Açıklamaya etiket takan ve çıkaran use case'ler.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// AddTagRequest, etiket takma isteği.
//
// `#` TAŞIMIYOR. Kullanıcı yalnız adı yazıyor ve işaret çizim anında
// ekleniyor. Saklansaydı aynı etiket `#ddd` ve `ddd` diye iki kere
// doğabilirdi (08 design → karar 5).
type AddTagRequest struct {
	ID           string `uri:"id"`
	AnnotationID string `uri:"annotationId"`
	Tag          string `json:"tag"`
}

// AddTagHandler, açıklamaya etiket takar.
//
// ETİKET AYRI BİR KAYIT DEĞİL, bir ad. Açıklamanın içinde yaşıyor:
// ayrı koleksiyon olsaydı her açıklama okumasında ikinci bir sorgu
// gerekirdi ve etiketin tek başına bir ömrü yok — takılı olduğu
// açıklama gidince o da gidiyor.
type AddTagHandler struct {
	notes application.NoteRepository
}

func NewAddTagHandler(notes application.NoteRepository) *AddTagHandler {
	return &AddTagHandler{notes: notes}
}

// Handle, etiketi takar ve notun güncel hâlini döner.
func (h *AddTagHandler) Handle(
	ctx context.Context, req *AddTagRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	// Ad BURADA normalleşiyor: boşlukları sadeleşiyor, uzunluğu
	// denetleniyor. Büyük/küçük harf KORUNUYOR (08 design → karar 9).
	name, err := domain.ValidateTag(req.Tag)
	if err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	if err := h.notes.AddTag(ctx, userID, req.ID, req.AnnotationID, name); err != nil {
		return nil, err
	}

	// NOTUN TAMAMI dönüyor: istemci hem ipliği hem sağ rayı yeniden
	// çiziyor ve ikisi de notun bütün açıklamalarına bakıyor.
	n, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	return ptr(application.ToNoteResponse(n)), nil
}

// RemoveTagRequest, etiket çıkarma isteği.
//
// Etiket adı YOLDA geliyor, gövdede değil: silinecek şeyi yolun kendisi
// gösteriyor ve istek gövdesiz kalıyor.
type RemoveTagRequest struct {
	ID           string `uri:"id"`
	AnnotationID string `uri:"annotationId"`
	Tag          string `uri:"tag"`
}

// RemoveTagHandler, etiketi açıklamadan çıkarır.
//
// Aynı adın BAŞKA açıklamalardaki kullanımları etkilenmiyor: etiket
// paylaşılan bir kayıt değil, her açıklamada ayrı duran bir ad.
type RemoveTagHandler struct {
	notes application.NoteRepository
}

func NewRemoveTagHandler(notes application.NoteRepository) *RemoveTagHandler {
	return &RemoveTagHandler{notes: notes}
}

// Handle, etiketi çıkarır ve notun güncel hâlini döner.
func (h *RemoveTagHandler) Handle(
	ctx context.Context, req *RemoveTagRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	// Ad takılırken normalleştiği için çıkarırken de aynı işlemden
	// geçiyor: yoksa `"  ddd  "` ile `"ddd"` farklı sayılır ve
	// kullanıcının gördüğü etiket silinmezdi.
	name := domain.NormalizeTag(req.Tag)

	if err := h.notes.RemoveTag(ctx, userID, req.ID, req.AnnotationID, name); err != nil {
		return nil, err
	}

	n, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	return ptr(application.ToNoteResponse(n)), nil
}
