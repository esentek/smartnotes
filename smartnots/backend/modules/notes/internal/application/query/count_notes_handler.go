// ROL:     INBOUND PORT
//          Not sayılarını konu başlığı ve statü kırılımında dönen use case.
//          Yalnız OKUYOR (ADR-0008).
// KALIP:   Query (CQRS'in okuma tarafı)

package query

import (
	"context"

	"smartnots/modules/notes/internal/application"
)

// CountNotesRequest, sayı isteği.
//
// ALAN YOK: kullanıcı kimliği context'ten okunuyor ve sayılar kullanıcının
// BÜTÜN notları için dönüyor.
type CountNotesRequest struct{}

// CountNotesHandler, not sayılarını döner.
//
// Ağaçtaki her statü satırı yanında sayı gösteriyor. Yirmi başlıklı bir
// ağaçta bu seksen satır demek; satır başına istek yapılsaydı seksen istek
// olurdu ve ağaç her açılıp kapandığında yenilenirdi (design → karar 2).
//
// Sayılar HESAPLANIYOR, saklanmıyor. Sayacı başlık belgesinde tutmak her
// ekleme, silme, taşıma ve statü değişikliğinde güncelleme gerektirirdi;
// sayaç gerçekten kayarsa kullanıcı yanlış sayı görür ve düzeltecek yol
// olmazdı.
type CountNotesHandler struct {
	notes application.NoteRepository
}

func NewCountNotesHandler(
	notes application.NoteRepository,
) *CountNotesHandler {
	return &CountNotesHandler{notes: notes}
}

// Handle, sayıları döner.
//
// Hiç notu olmayan kullanıcı için boş liste dönüyor, hata değil: yeni
// kullanıcının defteri boş ve bu normal.
func (h *CountNotesHandler) Handle(
	ctx context.Context, _ *CountNotesRequest,
) (*application.NoteCountListResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	counts, err := h.notes.CountByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return application.ToNoteCountListResponse(counts), nil
}
