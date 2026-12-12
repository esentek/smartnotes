// ROL:     INBOUND PORT
//          Bölümleri okuyan use case'ler. Yalnız okuduğu için query/
//          altında (ADR-0008).
// KALIP:   Query (CQRS okuma tarafı)

package query

import (
	"context"

	"smartnots/modules/notes/internal/application"
)

// İKİ AYRI UÇ ve bu kararın kendisi (10 design → karar 4):
//
//	liste  -> GOVDESIZ. Sol ray ve "Bolumler" kutusu yalniz ad ve
//	          sira istiyor.
//	tek    -> GOVDELI. Bir sayfa acilirken o sayfanin govdesi.
//
// Tek uç olsaydı ya liste bütün gövdeleri taşırdı (on bölümlü notta tek
// sayfayı çizmek on gövdeyi okumak), ya da sayfa açılışı gövdesiz
// gelirdi. Yani bir sayfa iki sorgu: biri liste (ray için), biri o
// sayfanın gövdesi.

// --- Liste ---

// ListSectionsRequest, notun bölümlerini isteyen istek.
type ListSectionsRequest struct {
	NoteID string `uri:"id"`
}

// ListSectionsHandler, notun bölümlerini sıraya göre döner — gövdesiz.
type ListSectionsHandler struct {
	sections application.SectionRepository
}

func NewListSectionsHandler(
	sections application.SectionRepository,
) *ListSectionsHandler {
	return &ListSectionsHandler{sections: sections}
}

// Handle, listeyi döner.
//
// NOTUN VARLIĞI AYRICA DOĞRULANMIYOR. Var olmayan ya da başka hesaba
// ait bir not için boş liste dönüyor — bölümsüz notun cevabıyla aynı.
// Bu bilinçli: ayırt edilirse "o not var ama senin değil" bilgisi
// sızar (ADR-0012). Boş liste zararsız, çünkü kullanıcı o notun
// sayfasına zaten giremiyor.
func (h *ListSectionsHandler) Handle(
	ctx context.Context, req *ListSectionsRequest,
) (*application.SectionListResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	liste, err := h.sections.ListByNote(ctx, userID, req.NoteID)
	if err != nil {
		return nil, err
	}
	return application.ToSectionListResponse(liste), nil
}

// --- Tek bölüm ---

// GetSectionRequest, tek bölüm isteyen istek.
type GetSectionRequest struct {
	NoteID string `uri:"id"`
	ID     string `uri:"sectionId"`
}

// GetSectionHandler, tek bölümü gövdesiyle döner.
type GetSectionHandler struct {
	sections application.SectionRepository
}

func NewGetSectionHandler(
	sections application.SectionRepository,
) *GetSectionHandler {
	return &GetSectionHandler{sections: sections}
}

// Handle, bölümü döner.
//
// Depo üç alanla birden sorguluyor: kimlik, kullanıcı ve not. Bölüm
// kimliği tek başına yetmez — `noteId` olmadan başka bir notun bölümü
// bu notun sayfası gibi açılabilirdi (ADR-0012).
//
// Var olmayan, başka hesaba ait ve başka notun bölümü AYNI cevabı
// alıyor: üçü ayırt edilirse kaydın varlığı sızar.
func (h *GetSectionHandler) Handle(
	ctx context.Context, req *GetSectionRequest,
) (*application.SectionResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	s, err := h.sections.FindByID(ctx, userID, req.NoteID, req.ID)
	if err != nil {
		return nil, err
	}

	out := application.ToSectionResponse(s)
	return &out, nil
}

// --- Referans verenler ---

// ListSectionReferrersRequest, bir bölüme kimlerin bağlandığını
// soran istek.
type ListSectionReferrersRequest struct {
	NoteID string `uri:"id"`
	ID     string `uri:"sectionId"`
}

// ListSectionReferrersHandler, bu bölüme referans veren sayfaları
// döner.
//
// NİÇİN AYRI UÇ: silme onayı açılırken çağrılıyor ve gövdeleri
// okumayı gerektiriyor — pahalı. Bölüm okuma ucuna eklenseydi her
// sayfa açılışında da koşardı.
type ListSectionReferrersHandler struct {
	sections application.SectionRepository
}

func NewListSectionReferrersHandler(
	sections application.SectionRepository,
) *ListSectionReferrersHandler {
	return &ListSectionReferrersHandler{sections: sections}
}

func (h *ListSectionReferrersHandler) Handle(
	ctx context.Context, req *ListSectionReferrersRequest,
) (*application.SectionReferrerListResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	// BÖLÜM ÖNCE DOĞRULANIYOR: var olmayan ya da başka hesabın
	// bölümü için referans listesi döndürmek, o bölümün varlığı
	// hakkında bilgi verirdi (ADR-0012).
	if _, err := h.sections.FindByID(
		ctx, userID, req.NoteID, req.ID); err != nil {
		return nil, err
	}

	liste, err := h.sections.FindReferrers(
		ctx, userID, req.NoteID, req.ID)
	if err != nil {
		return nil, err
	}
	return application.ToSectionReferrerListResponse(liste), nil
}
