// ROL:     INBOUND PORT
//          Dil notunu yöneten use case'ler: yapıştırılan çıktıyı
//          dil notuna çevirmek, formun düzenini yazmak ve ipliğin parça
//          sırasını yazmak. Üçü de kayıt değiştirdiği için command/
//          altında (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// findAnnotation, notun bir açıklamasını döner.
func findAnnotation(n domain.Note, annotationID string) (domain.Annotation, bool) {
	for _, a := range n.Annotations {
		if a.ID == annotationID {
			return a, true
		}
	}
	return domain.Annotation{}, false
}

// carryLayout, tazelemede kullanıcının verdiği düzeni yeni forma taşır.
//
// TAZELEME KULLANICININ EMEĞİNİ SİLMEMELİ. Dil modeli her turda bütün
// alanları yeniden üretiyor; alan sırası ve kayıt grupları ise
// kullanıcının kendi işi. Taşınmasalardı her yapıştırmada sıfırlanırlardı.
//
// Taşınan değerler HAM gidiyor, `ValidateForm` onları yeniden geçiriyor:
// şema değiştiyse eski alan sırası düşüyor, kuyruktan kalkan bir soru da
// grubundan düşüyor.
//
// AD DA TAŞINIYOR: dil notuna verilen ad kullanıcının kendi işi, dil
// modeli onu üretmiyor. Taşınmasaydı her yapıştırmada silinirdi.
func carryLayout(updated domain.Form, a domain.Annotation) domain.Form {
	current := domain.FormTurn(a)
	if current == nil || current.Form == nil {
		return updated
	}
	updated.Label = current.Form.Label
	updated.FieldOrder = current.Form.FieldOrder
	updated.Groups = current.Form.Groups
	return updated
}

// --- Yapıştırmadan dil notu ---

// SetFormRequest, yapıştırılan çıktıdan dil notu yazma isteği.
//
// HAM METİN GÖNDERİLİYOR, hazır bir form değil: ayrıştırma sunucuda
// (design → karar 15). İstemci ayrıştırsaydı "bu gerçekten o şema mı"
// sorusunun tek cevabı istemcinin sözü olurdu.
//
// ŞEMAYI İSTEK TAŞIYOR, çünkü kullanıcı kutuyu açarken cümle mi kelime
// mi seçiyor; yapıştırılan metnin içindeki şema onun niyetini ezemez.
type SetFormRequest struct {
	ID           string `uri:"id"`
	AnnotationID string `uri:"annotationId"`
	SchemaID     string `json:"schemaId"`
	Pasted       string `json:"pasted"`
}

// SetFormHandler, yapıştırılan çıktıyı dil notuna çevirir.
//
// EKLEME VE TAZELEME AYNI USE CASE: bir açıklamada en fazla bir dil notu
// bulunuyor, o yüzden "yoksa ekle, varsa üstüne yaz" tek bir iş.
type SetFormHandler struct {
	notes application.NoteRepository
}

func NewSetFormHandler(notes application.NoteRepository) *SetFormHandler {
	return &SetFormHandler{notes: notes}
}

// Handle, dil notunu yazar ve notun güncel hâlini döner.
func (h *SetFormHandler) Handle(
	ctx context.Context, req *SetFormRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	form, err := domain.ParsePastedForm(req.SchemaID, req.Pasted)
	if err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	n, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	a, ok := findAnnotation(n, req.AnnotationID)
	if !ok {
		return nil, application.ErrAnnotationNotFound()
	}

	form, err = domain.ValidateForm(carryLayout(form, a))
	if err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	if _, err := h.notes.SetFormTurn(
		ctx, userID, req.ID, req.AnnotationID, form,
	); err != nil {
		return nil, err
	}

	n, err = h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	return ptr(application.ToNoteResponse(n)), nil
}

// --- Formun düzeni ---

// SetFormLayoutRequest, dil notunun düzenini yazma isteği.
//
// İKİSİ BİRLİKTE: alan sırası ve kayıt grupları aynı işin iki yüzü —
// "formun düzeni". Ayrı uçlar olsaydı birini yazan istek diğerini
// okumadan göndermek zorunda kalırdı.
type SetFormLayoutRequest struct {
	ID           string              `uri:"id"`
	AnnotationID string              `uri:"annotationId"`
	TurnID       string              `uri:"turnId"`
	Label        string              `json:"label"`
	FieldOrder   []string            `json:"fieldOrder"`
	Groups       []domain.EntryGroup `json:"groups"`
}

// SetFormLayoutHandler, dil notunun alan sırasını ve gruplarını yazar.
type SetFormLayoutHandler struct {
	notes application.NoteRepository
}

func NewSetFormLayoutHandler(notes application.NoteRepository) *SetFormLayoutHandler {
	return &SetFormLayoutHandler{notes: notes}
}

// Handle, düzeni yazar ve notun güncel hâlini döner.
func (h *SetFormLayoutHandler) Handle(
	ctx context.Context, req *SetFormLayoutRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	n, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	a, ok := findAnnotation(n, req.AnnotationID)
	if !ok {
		return nil, application.ErrAnnotationNotFound()
	}

	// Yoldaki halka kimliği GERÇEKTEN dil notunun olmalı: başka bir
	// halkanın kimliğiyle gelen istek sessizce dil notunu değiştirmesin.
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
		return nil, application.FromNoteDomainError(err)
	}

	if _, err := h.notes.SetFormTurn(
		ctx, userID, req.ID, req.AnnotationID, clean,
	); err != nil {
		return nil, err
	}

	n, err = h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	return ptr(application.ToNoteResponse(n)), nil
}

// --- İpliğin parça sırası ---

// SetPartOrderRequest, ipliğin parça sırasını yazma isteği.
type SetPartOrderRequest struct {
	ID           string   `uri:"id"`
	AnnotationID string   `uri:"annotationId"`
	PartOrder    []string `json:"partOrder"`
}

// SetPartOrderHandler, ipliğin parça sırasını yazar.
type SetPartOrderHandler struct {
	notes application.NoteRepository
}

func NewSetPartOrderHandler(notes application.NoteRepository) *SetPartOrderHandler {
	return &SetPartOrderHandler{notes: notes}
}

// Handle, sırayı yazar ve notun güncel hâlini döner.
//
// TANINMAYAN AD HATA DEĞİL: `NormalizePartOrder` onu atıyor ve eksik
// kalanları varsayılan yerlerine koyuyor. Sıra bozuk diye ipliği
// çizmemek olmaz.
func (h *SetPartOrderHandler) Handle(
	ctx context.Context, req *SetPartOrderRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	order := domain.NormalizePartOrder(req.PartOrder)

	if err := h.notes.SetPartOrder(
		ctx, userID, req.ID, req.AnnotationID, order,
	); err != nil {
		return nil, err
	}

	n, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	return ptr(application.ToNoteResponse(n)), nil
}
