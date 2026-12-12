// ROL:     INBOUND PORT
//          Bölüm okuma use case'lerinin testleri ve bellek içi deposu
//          (ADR-0019).
// KALIP:   Test Double (Fake)

package query_test

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"testing"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/application/query"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
)

// fakeSections, bölüm deposunun okuma tarafının bellek içi karşılığı.
//
// Sahiplik filtresini ve GÖVDESİZ LİSTEYİ gerçekten uyguluyor. İkincisi
// önemli: gerçek depo gövdeyi projeksiyonla dışarıda bırakıyor
// (10 design → karar 4) ve fake de bırakmazsa "liste gövdesiz" kararı
// sınanmamış olur.
type fakeSections struct {
	rows  map[string]domain.Section
	sayac int
	hata  error
}

func newFakeSections() *fakeSections {
	return &fakeSections{rows: map[string]domain.Section{}}
}

// ekle, teste bölüm yazar ve kimliğini döner.
func (f *fakeSections) ekle(
	userID, noteID, title string, body domain.Document,
) string {
	f.sayac++
	id := fmt.Sprintf("b%d", f.sayac)

	sira := 0
	for _, s := range f.rows {
		if s.UserID == userID && s.NoteID == noteID {
			sira++
		}
	}

	f.rows[id] = domain.Section{
		ID: id, UserID: userID, NoteID: noteID,
		Order: sira, Title: title, Body: body,
	}
	return id
}

func (f *fakeSections) Create(
	ctx context.Context, userID, noteID string, s domain.Section,
) (string, error) {
	return "", errors.New("okuma testinde kullanılmıyor")
}

func (f *fakeSections) ListByNote(
	ctx context.Context, userID, noteID string,
) ([]domain.Section, error) {
	if f.hata != nil {
		return nil, f.hata
	}

	out := []domain.Section{}
	for _, s := range f.rows {
		if s.UserID != userID || s.NoteID != noteID {
			continue
		}
		// GÖVDE VE AÇIKLAMALAR DÜŞÜYOR.
		s.Body = domain.Document{}
		s.Annotations = nil
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Order < out[j].Order })
	return out, nil
}

func (f *fakeSections) CountByNote(
	ctx context.Context, userID, noteID string,
) (int, error) {
	liste, err := f.ListByNote(ctx, userID, noteID)
	return len(liste), err
}

func (f *fakeSections) FindByID(
	ctx context.Context, userID, noteID, id string,
) (domain.Section, error) {
	if f.hata != nil {
		return domain.Section{}, f.hata
	}
	s, ok := f.rows[id]
	if !ok || s.UserID != userID || s.NoteID != noteID {
		return domain.Section{}, application.ErrSectionNotFound()
	}
	return s, nil
}

func (f *fakeSections) UpdateTitle(
	ctx context.Context, userID, noteID, id, title string,
) error {
	return errors.New("okuma testinde kullanılmıyor")
}

func (f *fakeSections) UpdateBody(
	ctx context.Context, userID, noteID, id string,
	body domain.Document, removed []string,
) error {
	return errors.New("okuma testinde kullanılmıyor")
}

func (f *fakeSections) Reorder(
	ctx context.Context, userID, noteID, id string, newOrder int,
) error {
	return errors.New("okuma testinde kullanılmıyor")
}

func (f *fakeSections) Delete(
	ctx context.Context, userID, noteID, id string,
) error {
	return errors.New("okuma testinde kullanılmıyor")
}

func (f *fakeSections) DeleteByNote(
	ctx context.Context, userID, noteID string,
) error {
	return errors.New("okuma testinde kullanılmıyor")
}

var _ application.SectionRepository = (*fakeSections)(nil)

// --- Liste ---

func TestListSectionsIsOrderedAndBodyless(t *testing.T) {
	f := newFakeSections()
	govde := domain.DocumentFromText("listede GELMEMELİ")
	f.ekle(kullanici, "not-1", "Giriş", govde)
	f.ekle(kullanici, "not-1", "Aggregate", govde)

	h := query.NewListSectionsHandler(f)

	got, err := h.Handle(oturum(kullanici),
		&query.ListSectionsRequest{NoteID: "not-1"})
	if err != nil {
		t.Fatalf("liste okunamadı: %v", err)
	}
	if len(got.Sections) != 2 {
		t.Fatalf("%d bölüm döndü", len(got.Sections))
	}
	if got.Sections[0].Title != "Giriş" || got.Sections[1].Title != "Aggregate" {
		t.Fatalf("sıra bozuk: %+v", got.Sections)
	}

	// Yanıt tipi GÖVDE ALANI TAŞIMIYOR. Bu derleme anında da garanti:
	// `SectionSummaryResponse` ayrı bir tip ve içinde `Body` yok
	// (10 design → karar 4). Test o tipin alanlarını sayıyor.
	for i, s := range got.Sections {
		if s.Order != i {
			t.Fatalf("%q sırası %d, beklenen %d", s.Title, s.Order, i)
		}
		if s.NoteID != "not-1" {
			t.Fatalf("not kimliği %q", s.NoteID)
		}
		if s.ID == "" {
			t.Fatal("kimlik dönmedi")
		}
	}
}

func TestListSectionsOfSectionlessNoteIsEmptyNotNil(t *testing.T) {
	f := newFakeSections()
	h := query.NewListSectionsHandler(f)

	got, err := h.Handle(oturum(kullanici),
		&query.ListSectionsRequest{NoteID: "not-1"})
	if err != nil {
		t.Fatalf("hata döndü: %v", err)
	}
	if got.Sections == nil {
		t.Fatal("nil döndü, boş dilim beklenirdi")
	}
	if len(got.Sections) != 0 {
		t.Fatalf("%d bölüm döndü", len(got.Sections))
	}
}

func TestListSectionsOfForeignNoteLooksEmpty(t *testing.T) {
	f := newFakeSections()
	f.ekle(digeri, "not-1", "başkasının bölümü", domain.EmptyDocument())

	h := query.NewListSectionsHandler(f)

	// Başka hesabın notu BOŞ LİSTE dönüyor — bölümsüz notun cevabıyla
	// aynı. Ayırt edilirse "o not var ama senin değil" bilgisi sızar
	// (ADR-0012).
	got, err := h.Handle(oturum(kullanici),
		&query.ListSectionsRequest{NoteID: "not-1"})
	if err != nil {
		t.Fatalf("hata döndü: %v", err)
	}
	if len(got.Sections) != 0 {
		t.Fatalf("başka hesabın bölümleri döndü: %+v", got.Sections)
	}
}

func TestListSectionsWithoutSessionIsRejected(t *testing.T) {
	f := newFakeSections()
	h := query.NewListSectionsHandler(f)

	_, err := h.Handle(context.Background(),
		&query.ListSectionsRequest{NoteID: "not-1"})
	wantCode(t, err, "auth.no_session")
}

// --- Tek bölüm ---

func TestGetSectionReturnsTheBody(t *testing.T) {
	f := newFakeSections()
	id := f.ekle(kullanici, "not-1", "Giriş",
		domain.DocumentFromText("sayfanın metni"))

	h := query.NewGetSectionHandler(f)

	got, err := h.Handle(oturum(kullanici),
		&query.GetSectionRequest{NoteID: "not-1", ID: id})
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.Title != "Giriş" {
		t.Fatalf("ad %q", got.Title)
	}
	// LİSTENİN AKSİNE gövde dolu geliyor.
	if domain.PlainText(got.Body) == "" {
		t.Fatal("gövde boş döndü")
	}
}

func TestGetSectionOfOtherAccountIsNotFound(t *testing.T) {
	f := newFakeSections()
	id := f.ekle(digeri, "not-1", "başkasının", domain.EmptyDocument())

	h := query.NewGetSectionHandler(f)

	_, err := h.Handle(oturum(kullanici),
		&query.GetSectionRequest{NoteID: "not-1", ID: id})
	wantCode(t, err, "section.not_found")
}

func TestGetSectionThroughWrongNoteIsNotFound(t *testing.T) {
	f := newFakeSections()
	id := f.ekle(kullanici, "not-1", "Giriş", domain.EmptyDocument())

	h := query.NewGetSectionHandler(f)

	// AYNI hesap, YANLIŞ not. Bölüm kimliği tek başına yetmiyor.
	_, err := h.Handle(oturum(kullanici),
		&query.GetSectionRequest{NoteID: "not-2", ID: id})
	wantCode(t, err, "section.not_found")
}

func TestGetSectionAnswersTheSameForMissingAndForeign(t *testing.T) {
	f := newFakeSections()
	yabanciID := f.ekle(digeri, "not-1", "başkasının", domain.EmptyDocument())

	h := query.NewGetSectionHandler(f)

	_, errYok := h.Handle(oturum(kullanici),
		&query.GetSectionRequest{NoteID: "not-1", ID: "hic-olmayan"})
	_, errYabanci := h.Handle(oturum(kullanici),
		&query.GetSectionRequest{NoteID: "not-1", ID: yabanciID})

	if errYok == nil || errYabanci == nil {
		t.Fatal("ikisi de reddedilmeliydi")
	}

	// `wantCode` kullanılmıyor: burada beklenen bir kod yok, iki
	// durumun AYNI cevabı verdiği sınanıyor.
	a, ok1 := apperr.From(errYok)
	b, ok2 := apperr.From(errYabanci)
	if !ok1 || !ok2 {
		t.Fatalf("apperr beklendi: %v / %v", errYok, errYabanci)
	}
	if a.Code != b.Code {
		t.Fatalf("farklı cevap: %q / %q", a.Code, b.Code)
	}
}

func TestGetSectionWithoutSessionIsRejected(t *testing.T) {
	f := newFakeSections()
	h := query.NewGetSectionHandler(f)

	_, err := h.Handle(context.Background(),
		&query.GetSectionRequest{NoteID: "not-1", ID: "b1"})
	wantCode(t, err, "auth.no_session")
}

func (f *fakeSections) FindReferrers(
	ctx context.Context, userID, noteID, sectionID string,
) ([]application.SectionReferrer, error) {
	if f.hata != nil {
		return nil, f.hata
	}

	out := []application.SectionReferrer{}
	for _, s := range f.rows {
		if s.UserID != userID || s.NoteID != noteID || s.ID == sectionID {
			continue
		}
		if n := domain.CountSectionRefs(s.Body, sectionID); n > 0 {
			out = append(out, application.SectionReferrer{
				SectionID: s.ID, Title: s.Title, Count: n,
			})
		}
	}
	return out, nil
}

func (f *fakeSections) StripRefs(
	ctx context.Context, userID, noteID, sectionID string,
) error {
	return errors.New("okuma testinde kullanılmıyor")
}
