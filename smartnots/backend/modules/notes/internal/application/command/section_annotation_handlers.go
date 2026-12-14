// ROL:     INBOUND PORT
//          Bölümün açıklamalarını yöneten use case'ler: açıklama
//          açmak, halka eklemek, halkayı değiştirmek, halkayı silmek,
//          etiket takmak ve çıkarmak. Hepsi kayıt değiştirdiği için
//          command/ altında (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// DAVRANIŞ NOTUN AÇIKLAMALARIYLA AYNI (`note-sections` spec'i). Her
// handler not tarafındaki eşinin aynı kalıbını izliyor; tek fark
// isteğin bölüm kimliğini de taşıması ve yanıtın notun değil BÖLÜMÜN
// güncel hâli olması.
//
// AÇIKLAMA SİLME HANDLER'I YOK, not tarafıyla aynı sebeple: istemci
// gövdeden işareti kaldırıyor, gövde kaydı da karşılığı olmayan ipliği
// düşürüyor (07 design → karar 13). Ayrı bir handler iki yere
// dokunurdu ve bu projede transaction yok.

// sectionAnnotationDeps, altı handler'ın paylaştığı bağımlılıklar.
//
// İKİ ARAYÜZ alıyor: yazma için `SectionAnnotations`, yanıtı geri
// okumak için `SectionRepository`. Aynı struct ikisini de karşılıyor
// ama handler yalnız kullandığı sözleşmeyi görüyor (ADR-0006).
type sectionAnnotationDeps struct {
	writes application.SectionAnnotations
	reads  application.SectionRepository
}

// sectionResponse, işlemden sonra bölümün güncel hâlini döner.
//
// BÖLÜMÜN TAMAMI dönüyor, yalnız değişen parça değil: istemcinin
// gövdeye işareti koyabilmesi için kimliği, iplik listesini
// çizebilmesi için de kayıtların son hâlini bilmesi gerekiyor. Not
// tarafı da notun tamamını döndürüyor.
func (d sectionAnnotationDeps) sectionResponse(
	ctx context.Context, userID, noteID, sectionID string,
) (*application.SectionResponse, error) {
	s, err := d.reads.FindByID(ctx, userID, noteID, sectionID)
	if err != nil {
		return nil, err
	}
	return sectionPtr(application.ToSectionResponse(s)), nil
}

// --- Açıklama açma ---

// AddSectionAnnotationRequest, bölüme açıklama ekleme isteği.
//
// KİMLİK TAŞIMIYOR: açıklamanın kimliğini sunucu üretiyor. GÖVDE DE
// TAŞIMIYOR — işareti istemci editörde koyuyor ve ilk oto-kayıtla
// geliyor. Sıra bu yönde olmak zorunda: işaretin taşıdığı kimliği bu
// uç üretiyor, yani kayıt önce doğmalı.
type AddSectionAnnotationRequest struct {
	NoteID       string `uri:"id"`
	SectionID    string `uri:"sectionId"`
	SelectedText string `json:"selectedText"`
}

// AddSectionAnnotationHandler, bölüme yeni açıklama kaydı açar.
type AddSectionAnnotationHandler struct {
	sectionAnnotationDeps
}

func NewAddSectionAnnotationHandler(
	writes application.SectionAnnotations,
	reads application.SectionRepository,
) *AddSectionAnnotationHandler {
	return &AddSectionAnnotationHandler{
		sectionAnnotationDeps{writes: writes, reads: reads}}
}

func (h *AddSectionAnnotationHandler) Handle(
	ctx context.Context, req *AddSectionAnnotationRequest,
) (*application.SectionResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	text, err := domain.ValidateSelectedText(req.SelectedText)
	if err != nil {
		return nil, application.FromSectionDomainError(err)
	}

	// Depo sahipliği de sınırı da kendi sorgusunda kontrol ediyor; o
	// yüzden burada ayrıca okumuyoruz.
	if _, err := h.writes.AddAnnotation(
		ctx, userID, req.NoteID, req.SectionID, text); err != nil {
		return nil, err
	}
	return h.sectionResponse(ctx, userID, req.NoteID, req.SectionID)
}

// --- Halka ekleme ---

// AddSectionTurnRequest, bölümün ipliğine halka ekleme isteği.
type AddSectionTurnRequest struct {
	NoteID       string          `uri:"id"`
	SectionID    string          `uri:"sectionId"`
	AnnotationID string          `uri:"annotationId"`
	Payload      domain.Document `json:"payload"`
}

// AddSectionTurnHandler, bölümdeki bir ipliğin sonuna halka ekler.
type AddSectionTurnHandler struct {
	sectionAnnotationDeps
}

func NewAddSectionTurnHandler(
	writes application.SectionAnnotations,
	reads application.SectionRepository,
) *AddSectionTurnHandler {
	return &AddSectionTurnHandler{
		sectionAnnotationDeps{writes: writes, reads: reads}}
}

func (h *AddSectionTurnHandler) Handle(
	ctx context.Context, req *AddSectionTurnRequest,
) (*application.SectionResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	// Halka GÖVDEYLE AYNI doğrulamadan geçiyor: halka da gövdeyle aynı
	// araç çubuğunu kullanıyor (07 design → karar 11), yani beyaz liste
	// tek yerde kalıyor.
	// Kind BURADA veriliyor, istekten DEĞİL: istemciye halka türü
	// seçtirmek, ayrıştırıcısı olmayan bir türü kabul etmeye açık kapı
	// bırakmak olurdu. Not tarafı da aynısını yapıyor.
	clean, err := domain.ValidateTurn(domain.Turn{
		Kind:    domain.TurnKindFree,
		Payload: req.Payload,
	})
	if err != nil {
		return nil, application.FromSectionDomainError(err)
	}

	if _, err := h.writes.AddTurn(ctx, userID, req.NoteID, req.SectionID,
		req.AnnotationID, clean.Payload); err != nil {
		return nil, err
	}
	return h.sectionResponse(ctx, userID, req.NoteID, req.SectionID)
}

// --- Halka değiştirme ---

// UpdateSectionTurnRequest, halka içeriği değiştirme isteği.
type UpdateSectionTurnRequest struct {
	NoteID       string          `uri:"id"`
	SectionID    string          `uri:"sectionId"`
	AnnotationID string          `uri:"annotationId"`
	TurnID       string          `uri:"turnId"`
	Payload      domain.Document `json:"payload"`
}

// UpdateSectionTurnHandler, bir halkanın içeriğini değiştirir.
type UpdateSectionTurnHandler struct {
	sectionAnnotationDeps
}

func NewUpdateSectionTurnHandler(
	writes application.SectionAnnotations,
	reads application.SectionRepository,
) *UpdateSectionTurnHandler {
	return &UpdateSectionTurnHandler{
		sectionAnnotationDeps{writes: writes, reads: reads}}
}

func (h *UpdateSectionTurnHandler) Handle(
	ctx context.Context, req *UpdateSectionTurnRequest,
) (*application.SectionResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	// Kind BURADA veriliyor, istekten DEĞİL: istemciye halka türü
	// seçtirmek, ayrıştırıcısı olmayan bir türü kabul etmeye açık kapı
	// bırakmak olurdu. Not tarafı da aynısını yapıyor.
	clean, err := domain.ValidateTurn(domain.Turn{
		Kind:    domain.TurnKindFree,
		Payload: req.Payload,
	})
	if err != nil {
		return nil, application.FromSectionDomainError(err)
	}

	if err := h.writes.UpdateTurn(ctx, userID, req.NoteID, req.SectionID,
		req.AnnotationID, req.TurnID, clean.Payload); err != nil {
		return nil, err
	}
	return h.sectionResponse(ctx, userID, req.NoteID, req.SectionID)
}

// --- Halka silme ---

// DeleteSectionTurnRequest, halka silme isteği.
type DeleteSectionTurnRequest struct {
	NoteID       string `uri:"id"`
	SectionID    string `uri:"sectionId"`
	AnnotationID string `uri:"annotationId"`
	TurnID       string `uri:"turnId"`
}

// DeleteSectionTurnHandler, bir halkayı ipliğinden çıkarır.
type DeleteSectionTurnHandler struct {
	sectionAnnotationDeps
}

func NewDeleteSectionTurnHandler(
	writes application.SectionAnnotations,
	reads application.SectionRepository,
) *DeleteSectionTurnHandler {
	return &DeleteSectionTurnHandler{
		sectionAnnotationDeps{writes: writes, reads: reads}}
}

func (h *DeleteSectionTurnHandler) Handle(
	ctx context.Context, req *DeleteSectionTurnRequest,
) (*application.SectionResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.writes.DeleteTurn(ctx, userID, req.NoteID, req.SectionID,
		req.AnnotationID, req.TurnID); err != nil {
		return nil, err
	}
	return h.sectionResponse(ctx, userID, req.NoteID, req.SectionID)
}

// --- Etiket ---

// AddSectionTagRequest, bölümün açıklamasına etiket takma isteği.
type AddSectionTagRequest struct {
	NoteID       string `uri:"id"`
	SectionID    string `uri:"sectionId"`
	AnnotationID string `uri:"annotationId"`
	Tag          string `json:"tag"`
}

// AddSectionTagHandler, açıklamaya etiket takar.
type AddSectionTagHandler struct {
	sectionAnnotationDeps
}

func NewAddSectionTagHandler(
	writes application.SectionAnnotations,
	reads application.SectionRepository,
) *AddSectionTagHandler {
	return &AddSectionTagHandler{
		sectionAnnotationDeps{writes: writes, reads: reads}}
}

func (h *AddSectionTagHandler) Handle(
	ctx context.Context, req *AddSectionTagRequest,
) (*application.SectionResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	// Etiket adı NOTUNKİYLE aynı doğrulamadan geçiyor: `#` işareti
	// saklanan ada girmiyor, aynı yazımdaki ad tek etiket sayılıyor
	// (ADR-0011, `tag-index` spec'i).
	name, err := domain.ValidateTag(req.Tag)
	if err != nil {
		return nil, application.FromSectionDomainError(err)
	}

	if err := h.writes.AddTag(ctx, userID, req.NoteID, req.SectionID,
		req.AnnotationID, name); err != nil {
		return nil, err
	}
	return h.sectionResponse(ctx, userID, req.NoteID, req.SectionID)
}

// RemoveSectionTagRequest, etiket çıkarma isteği.
//
// Etiket adı YOL PARAMETRESİNDEN geliyor, gövdeden değil: silme
// isteğinin gövdesi olmaması beklenen biçim.
type RemoveSectionTagRequest struct {
	NoteID       string `uri:"id"`
	SectionID    string `uri:"sectionId"`
	AnnotationID string `uri:"annotationId"`
	Tag          string `uri:"tag"`
}

// RemoveSectionTagHandler, etiketi açıklamadan çıkarır.
type RemoveSectionTagHandler struct {
	sectionAnnotationDeps
}

func NewRemoveSectionTagHandler(
	writes application.SectionAnnotations,
	reads application.SectionRepository,
) *RemoveSectionTagHandler {
	return &RemoveSectionTagHandler{
		sectionAnnotationDeps{writes: writes, reads: reads}}
}

func (h *RemoveSectionTagHandler) Handle(
	ctx context.Context, req *RemoveSectionTagRequest,
) (*application.SectionResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	// Çıkarılacak ad da DOĞRULANIYOR: doğrulanmazsa biçimi bozuk bir ad
	// sessizce hiçbir şeyi silmez ve kullanıcı etiketin kaldığını
	// görür.
	name, err := domain.ValidateTag(req.Tag)
	if err != nil {
		return nil, application.FromSectionDomainError(err)
	}

	if err := h.writes.RemoveTag(ctx, userID, req.NoteID, req.SectionID,
		req.AnnotationID, name); err != nil {
		return nil, err
	}
	return h.sectionResponse(ctx, userID, req.NoteID, req.SectionID)
}

// --- Dil notu ---
//
// Üçü de not tarafının eşi (`form_handlers.go`); tek fark isteğin bölüm
// kimliğini de taşıması ve yanıtın BÖLÜMÜN güncel hâli olması.

// findSectionAnnotation, bölümün bir açıklamasını döner.
func (d sectionAnnotationDeps) findSectionAnnotation(
	ctx context.Context, userID, noteID, sectionID, annotationID string,
) (domain.Annotation, error) {
	s, err := d.reads.FindByID(ctx, userID, noteID, sectionID)
	if err != nil {
		return domain.Annotation{}, err
	}
	for _, a := range s.Annotations {
		if a.ID == annotationID {
			return a, nil
		}
	}
	return domain.Annotation{}, application.ErrAnnotationNotFound()
}

// SetSectionFormRequest, bölümdeki ipliğe yapıştırmadan dil notu yazma
// isteği.
type SetSectionFormRequest struct {
	NoteID       string `uri:"id"`
	SectionID    string `uri:"sectionId"`
	AnnotationID string `uri:"annotationId"`
	SchemaID     string `json:"schemaId"`
	Pasted       string `json:"pasted"`
}

// SetSectionFormHandler, bölümdeki ipliğin dil notunu yazar.
type SetSectionFormHandler struct {
	sectionAnnotationDeps
}

func NewSetSectionFormHandler(
	writes application.SectionAnnotations,
	reads application.SectionRepository,
) *SetSectionFormHandler {
	return &SetSectionFormHandler{
		sectionAnnotationDeps{writes: writes, reads: reads}}
}

func (h *SetSectionFormHandler) Handle(
	ctx context.Context, req *SetSectionFormRequest,
) (*application.SectionResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	form, err := domain.ParsePastedForm(req.SchemaID, req.Pasted)
	if err != nil {
		return nil, application.FromSectionDomainError(err)
	}

	a, err := h.findSectionAnnotation(
		ctx, userID, req.NoteID, req.SectionID, req.AnnotationID)
	if err != nil {
		return nil, err
	}

	form, err = domain.ValidateForm(carryLayout(form, a))
	if err != nil {
		return nil, application.FromSectionDomainError(err)
	}

	if _, err := h.writes.SetFormTurn(ctx, userID, req.NoteID, req.SectionID,
		req.AnnotationID, form); err != nil {
		return nil, err
	}
	return h.sectionResponse(ctx, userID, req.NoteID, req.SectionID)
}

// SetSectionFormLayoutRequest, bölümdeki dil notunun düzenini yazma
// isteği.
type SetSectionFormLayoutRequest struct {
	NoteID       string              `uri:"id"`
	SectionID    string              `uri:"sectionId"`
	AnnotationID string              `uri:"annotationId"`
	TurnID       string              `uri:"turnId"`
	Label        string              `json:"label"`
	FieldOrder   []string            `json:"fieldOrder"`
	Groups       []domain.EntryGroup `json:"groups"`
}

// SetSectionFormLayoutHandler, bölümdeki dil notunun alan sırasını ve
// gruplarını yazar.
type SetSectionFormLayoutHandler struct {
	sectionAnnotationDeps
}

func NewSetSectionFormLayoutHandler(
	writes application.SectionAnnotations,
	reads application.SectionRepository,
) *SetSectionFormLayoutHandler {
	return &SetSectionFormLayoutHandler{
		sectionAnnotationDeps{writes: writes, reads: reads}}
}

func (h *SetSectionFormLayoutHandler) Handle(
	ctx context.Context, req *SetSectionFormLayoutRequest,
) (*application.SectionResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	a, err := h.findSectionAnnotation(
		ctx, userID, req.NoteID, req.SectionID, req.AnnotationID)
	if err != nil {
		return nil, err
	}

	current := domain.FormTurn(a)
	if current == nil || current.ID != req.TurnID || current.Form == nil {
		return nil, application.ErrTurnNotFound()
	}

	form := *current.Form
	form.Label = req.Label
	form.FieldOrder = req.FieldOrder
	form.Groups = req.Groups

	clean, err := domain.ValidateForm(form)
	if err != nil {
		return nil, application.FromSectionDomainError(err)
	}

	if _, err := h.writes.SetFormTurn(ctx, userID, req.NoteID, req.SectionID,
		req.AnnotationID, clean); err != nil {
		return nil, err
	}
	return h.sectionResponse(ctx, userID, req.NoteID, req.SectionID)
}

// SetSectionPartOrderRequest, bölümdeki ipliğin parça sırasını yazma
// isteği.
type SetSectionPartOrderRequest struct {
	NoteID       string   `uri:"id"`
	SectionID    string   `uri:"sectionId"`
	AnnotationID string   `uri:"annotationId"`
	PartOrder    []string `json:"partOrder"`
}

// SetSectionPartOrderHandler, bölümdeki ipliğin parça sırasını yazar.
type SetSectionPartOrderHandler struct {
	sectionAnnotationDeps
}

func NewSetSectionPartOrderHandler(
	writes application.SectionAnnotations,
	reads application.SectionRepository,
) *SetSectionPartOrderHandler {
	return &SetSectionPartOrderHandler{
		sectionAnnotationDeps{writes: writes, reads: reads}}
}

func (h *SetSectionPartOrderHandler) Handle(
	ctx context.Context, req *SetSectionPartOrderRequest,
) (*application.SectionResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	order := domain.NormalizePartOrder(req.PartOrder)

	if err := h.writes.SetPartOrder(ctx, userID, req.NoteID, req.SectionID,
		req.AnnotationID, order); err != nil {
		return nil, err
	}
	return h.sectionResponse(ctx, userID, req.NoteID, req.SectionID)
}
