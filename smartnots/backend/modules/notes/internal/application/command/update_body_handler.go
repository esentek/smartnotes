// ROL:     INBOUND PORT
//          Notun gövdesini değiştiren use case.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// UpdateBodyRequest, gövde güncelleme isteği.
//
// Body BİÇİMLİ BELGE, düz dize değil (06-zengin-metin).
type UpdateBodyRequest struct {
	ID   string          `uri:"id"`
	Body domain.Document `json:"body"`
}

// UpdateBodyHandler, notun gövdesini değiştirir.
//
// Gövde BİÇİMLİ BELGE olarak saklanıyor (06-zengin-metin). Belge
// sunucuda beyaz listeye göre temizleniyor: tanınmayan düğüm ve işaret
// tipleri atılıyor, geri kalanı saklanıyor. İstemcinin gönderdiğine
// GÜVENİLMİYOR — belge ileride paylaşım yoluyla başka bir hesabın
// tarayıcısında çizilecek (ADR-0021).
type UpdateBodyHandler struct {
	notes application.NoteRepository
}

func NewUpdateBodyHandler(notes application.NoteRepository) *UpdateBodyHandler {
	return &UpdateBodyHandler{notes: notes}
}

// Handle, gövdeyi değiştirir.
func (h *UpdateBodyHandler) Handle(
	ctx context.Context, req *UpdateBodyRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	body, err := domain.ValidateDocument(req.Body)
	if err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	// Açıklama işaretlerinin kuralları: iki açıklama aynı metni
	// paylaşamaz ve bir açıklamanın işareti tek parça olmalı.
	// İSTEMCİYE GÜVENİLMİYOR — editör ikisini de engelliyor ama o bir
	// arayüz kuralı, elle kurulmuş bir istek onu atlar.
	if err := domain.ValidateAnnotationMarks(body); err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	current, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}

	// GÖVDE KAZANIR (07 design → karar 10). İstemci açıklama
	// kayıtlarını GÖNDERMİYOR; onlar kendi uçlarından değişiyor. Burada
	// olan tek şey, gövdeden kalkan işaretlerin ipliklerinin de
	// düşmesi ve kaydı olmayan işaretlerin gövdeden silinmesi.
	//
	// Kullanıcının emeği sessizce gitmiyor: işaretin kalkması istemcide
	// zaten onay istiyor (karar 8). Burada temizlenen, onaylanmış
	// silmenin kalıntısı.
	body, annotations, removed := domain.ReconcileAnnotations(
		body, current.Annotations)

	if err := h.notes.UpdateBody(ctx, userID, req.ID, body, removed); err != nil {
		return nil, err
	}

	current.Body = body
	current.Annotations = annotations
	return ptr(application.ToNoteResponse(current)), nil
}
