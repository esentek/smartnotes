// ROL:     INBOUND PORT
//          Nota bölüm ekleyen use case. Kayıt yazdığı için command/
//          altında (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// CreateSectionRequest, bölüm ekleme isteği.
//
// Kullanıcı kimliği ALANI YOK: kimlik context'ten okunuyor (ADR-0027
// kural 4).
//
// SIRA ALANI DA YOK ve bu kararın kendisi. Sırayı depo veriyor; yeni
// bölüm var olanların sonuna ekleniyor (ADR-0036 madde 6). İstemciden
// gelseydi iki istek aynı sırayı gönderebilir, ya da kullanıcı numara
// yazmak zorunda kalırdı — `note-sections` spec'i "kullanıcı sıra ya da
// numara MUST yazmaz" diyor.
//
// GÖVDE ALANI YOK: bölüm boş gövdeyle açılıyor, kullanıcı metni sayfada
// yazıyor. Not açma penceresinde de aynı tercih yapıldı — pencere ne
// kadar az şey sorarsa kullanıcı o kadar çabuk ekliyor.
//
// ÜST BÖLÜM ALANI YOK: bölümler düz, iç içe geçmiyor (ADR-0036 madde 3).
type CreateSectionRequest struct {
	NoteID string `uri:"id"`
	Title  string `json:"title"`
}

// CreateSectionHandler, nota yeni bölüm ekler.
//
// TEK depo alıyor. `CreateNoteHandler` iki depo alıyordu çünkü konu
// başlığının sahipliğini ayrıca doğrulaması gerekiyordu; burada o
// yoklama bölüm deposunun kendi içinde (10 design → karar 1'in
// adaptörü). Not yoksa ya da başka hesabınsa depo ErrNoteNotFound
// döndürüyor.
type CreateSectionHandler struct {
	sections application.SectionRepository
}

func NewCreateSectionHandler(
	sections application.SectionRepository,
) *CreateSectionHandler {
	return &CreateSectionHandler{sections: sections}
}

// Handle, bölümü ekler.
//
// Sıra önemli:
//
//  1. kimlik   — yoksa hiçbir şey okumuyoruz
//  2. biçim    — veritabanına gitmeden reddediyoruz
//  3. yazma    — notun varlığı, sahipliği ve sayı sınırı depoda
//
// Sayı sınırı BURADA kontrol edilmiyor ve bu bilinçli: sınır o anki
// bölüm sayısını bilmeyi gerektiriyor, depo onu zaten sayıyor. Burada
// da sayılsaydı iki tur atılırdı ve ikisi arasında sayı değişebilirdi.
func (h *CreateSectionHandler) Handle(
	ctx context.Context, req *CreateSectionRequest,
) (*application.SectionResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	if req.NoteID == "" {
		return nil, application.ErrNoteNotFound()
	}

	title, err := domain.ValidateSectionTitle(req.Title)
	if err != nil {
		return nil, application.FromSectionDomainError(err)
	}

	section := domain.Section{
		UserID: userID,
		NoteID: req.NoteID,
		Title:  title,
		Body:   domain.EmptyDocument(),
	}

	id, err := h.sections.Create(ctx, userID, req.NoteID, section)
	if err != nil {
		return nil, err
	}

	// SIRAYI GERİ OKUYORUZ. Depo onu kendisi veriyor, yani yazdıktan
	// sonra okunmadan bilinemiyor. İstemci yeni bölümü listeye eklerken
	// sırasını bilmek zorunda.
	created, err := h.sections.FindByID(ctx, userID, req.NoteID, id)
	if err != nil {
		return nil, err
	}
	return sectionPtr(application.ToSectionResponse(created)), nil
}

// sectionPtr, değeri işaretçiye çevirir. Serve yanıt olarak işaretçi
// bekliyor.
func sectionPtr(r application.SectionResponse) *application.SectionResponse {
	return &r
}
