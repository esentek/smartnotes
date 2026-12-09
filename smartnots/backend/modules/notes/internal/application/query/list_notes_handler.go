// ROL:     INBOUND PORT
//          Bir konu başlığının belirli statüdeki notlarını dönen use case.
//          Yalnız OKUYOR, bu yüzden query/ altında (ADR-0008).
// KALIP:   Query (CQRS'in okuma tarafı)

package query

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
)

// ListNotesRequest, not listesi isteği.
//
// Konu başlığı yoldan, statü sorgu parametresinden geliyor. Statü de yola
// konabilirdi ama o zaman adres "bu statü bir kaynak" der gibi olurdu;
// statü notun bir alanı, ayrı bir kaynak değil.
type ListNotesRequest struct {
	TopicID string `uri:"id"`
	Status  string `query:"status"`
}

// ListNotesHandler, bir konu başlığının belirli statüdeki notlarını döner.
//
// Liste EN SON GÜNCELLENEN ÖNCE sıralı geliyor (design → karar 3).
//
// Yalnız o başlığın DOĞRUDAN notları dönüyor; alt başlıkların notları
// girmiyor. Alt ağacın tamamını toplamak ayrı bir iş olurdu ve kullanıcı
// ağaçta hangi başlığa tıkladıysa onun notlarını bekliyor.
type ListNotesHandler struct {
	notes  application.NoteRepository
	topics application.TopicRepository
}

func NewListNotesHandler(
	notes application.NoteRepository,
	topics application.TopicRepository,
) *ListNotesHandler {
	return &ListNotesHandler{notes: notes, topics: topics}
}

// Handle, listeyi döner.
//
// Konu başlığının sahipliği ÖNCE doğrulanıyor. Doğrulanmasaydı başka
// hesabın başlık kimliğiyle sorgu atan biri boş liste alırdı — boş liste
// "o başlıkta not yok" demektir ve bu, var olmayan bir başlıkla aynı
// cevap değil. Sahiplik kontrolü ikisini de "bulunamadı" yapıyor.
func (h *ListNotesHandler) Handle(
	ctx context.Context, req *ListNotesRequest,
) (*application.NoteListResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	status := domain.ReadingStatus(req.Status)
	if err := domain.ValidateStatus(status); err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	if _, err := h.topics.FindByID(ctx, userID, req.TopicID); err != nil {
		if apperr.IsNotFound(err) {
			return nil, application.ErrTopicNotFound()
		}
		return nil, err
	}

	rows, err := h.notes.ListByTopicAndStatus(ctx, userID, req.TopicID, status)
	if err != nil {
		return nil, err
	}
	return application.ToNoteListResponse(rows), nil
}
