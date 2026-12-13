// Arama use case'inin kuralları: boş sorgu, tanınmayan kapsam,
// limit sınırları, oturum zorunluluğu.

package query_test

import (
	"context"
	"testing"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/application/query"
	"smartnots/modules/notes/internal/domain"
)

// fakeSearch, arama adaptörünün bellek içi karşılığı.
//
// ÇAĞRILDI MI diye bakıyor: "boş sorgu aranmıyor" kuralını sınamanın
// tek yolu veritabanına hiç gidilmediğini görmek.
type fakeSearch struct {
	cagrildi bool

	lastUserID string
	lastKind   domain.SearchKind
	lastQuery  string
	lastLimit  int

	hits  []application.SearchHit
	total int
}

func (f *fakeSearch) Search(
	_ context.Context,
	userID string,
	kind domain.SearchKind,
	q string,
	limit int,
) ([]application.SearchHit, int, error) {
	f.cagrildi = true
	f.lastUserID = userID
	f.lastKind = kind
	f.lastQuery = q
	f.lastLimit = limit

	return f.hits, f.total, nil
}

func searchEnv() (*fakeSearch, *query.SearchNotesHandler) {
	f := &fakeSearch{}
	return f, query.NewSearchNotesHandler(f)
}

// TestEmptyQueryIsNotSearched, boş sorgunun veritabanına HİÇ
// gitmediğini doğrular.
//
// Boş liste dönüyor, hata DÖNMÜYOR: kullanıcı kutuyu boşalttığında
// istemci bunu bir arıza gibi göstermemeli (spec → "Arama açık bir
// hareketle başlar").
func TestEmptyQueryIsNotSearched(t *testing.T) {
	for _, q := range []string{"", "   ", "\t\n"} {
		f, h := searchEnv()

		out, err := h.Handle(oturum(kullanici), &query.SearchNotesRequest{
			Query: q,
			Mode:  string(domain.SearchKindBody),
		})
		if err != nil {
			t.Fatalf("%q: beklenmeyen hata: %v", q, err)
		}
		if f.cagrildi {
			t.Errorf("%q: boş sorgu için veritabanına gidildi", q)
		}
		if len(out.Hits) != 0 || out.Total != 0 {
			t.Errorf("%q: sonuç %d/%d, beklenen 0/0",
				q, len(out.Hits), out.Total)
		}
	}
}

// TestUnknownModeIsRefused, tanınmayan kapsamın reddedildiğini
// doğrular.
//
// Sessizce bir kapsama düşülseydi kullanıcı yanlış yerde arandığını
// hiç anlamazdı.
func TestUnknownModeIsRefused(t *testing.T) {
	for _, mod := range []string{"", "etiket", "tag", "govde", "Body", "BODY"} {
		f, h := searchEnv()

		_, err := h.Handle(oturum(kullanici), &query.SearchNotesRequest{
			Query: "aggregate",
			Mode:  mod,
		})

		wantCode(t, err, "search.mode_invalid")
		if f.cagrildi {
			t.Errorf("%q: tanınmayan kapsamla veritabanına gidildi", mod)
		}
	}
}

// TestThreeModesArePassedThrough, üç kapsamın da adaptöre olduğu gibi
// geçtiğini doğrular.
func TestThreeModesArePassedThrough(t *testing.T) {
	for _, kind := range domain.SearchKinds() {
		f, h := searchEnv()

		if _, err := h.Handle(oturum(kullanici), &query.SearchNotesRequest{
			Query: "aggregate",
			Mode:  string(kind),
		}); err != nil {
			t.Fatalf("%s: beklenmeyen hata: %v", kind, err)
		}

		if f.lastKind != kind {
			t.Errorf("kapsam %q olarak geçti, beklenen %q", f.lastKind, kind)
		}
	}
}

// TestSearchNeedsASession, oturumsuz aramanın reddedildiğini doğrular.
//
// Hesap kimliği olmadan arama yapılamaz; kimlik context'ten geliyor ve
// orada yoksa istek hiç kurulmamış demektir.
func TestSearchNeedsASession(t *testing.T) {
	f, h := searchEnv()

	_, err := h.Handle(context.Background(), &query.SearchNotesRequest{
		Query: "aggregate",
		Mode:  string(domain.SearchKindBody),
	})

	if err == nil {
		t.Fatal("oturumsuz arama kabul edildi")
	}
	if f.cagrildi {
		t.Error("oturumsuz istekte veritabanına gidildi")
	}
}

// TestQueryIsTrimmedBeforeSearching, sorgunun kırpılmış hâliyle
// arandığını doğrular. Kırpılmazsa baştaki boşluk metin aramasında
// gereksiz bir terim üretirdi.
func TestQueryIsTrimmedBeforeSearching(t *testing.T) {
	f, h := searchEnv()

	if _, err := h.Handle(oturum(kullanici), &query.SearchNotesRequest{
		Query: "   aggregate   ",
		Mode:  string(domain.SearchKindBody),
	}); err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if f.lastQuery != "aggregate" {
		t.Errorf("aranan söz %q, beklenen \"aggregate\"", f.lastQuery)
	}
}

// TestLimitDefaultsAndIsCapped, limitin sınırların içine çekildiğini
// doğrular.
//
// Sıfır "verilmedi" sayılıyor: istemci alanı hiç göndermediğinde Go'da
// sıfır geliyor ve bunu hata saymak her çağrıda limit yazmayı zorunlu
// kılardı. Üst sınır ise tek bir isteğin binlerce satır çekmesini
// engelliyor.
func TestLimitDefaultsAndIsCapped(t *testing.T) {
	cases := map[int]int{
		0:                        query.DefaultSearchLimit,
		-5:                       query.DefaultSearchLimit,
		3:                        3,
		query.MaxSearchLimit:     query.MaxSearchLimit,
		query.MaxSearchLimit + 1: query.MaxSearchLimit,
		100000:                   query.MaxSearchLimit,
	}

	for istenen, beklenen := range cases {
		f, h := searchEnv()

		if _, err := h.Handle(oturum(kullanici), &query.SearchNotesRequest{
			Query: "aggregate",
			Mode:  string(domain.SearchKindBody),
			Limit: istenen,
		}); err != nil {
			t.Fatalf("%d: beklenmeyen hata: %v", istenen, err)
		}

		if f.lastLimit != beklenen {
			t.Errorf("limit %d istendi, %d geçti, beklenen %d",
				istenen, f.lastLimit, beklenen)
		}
	}
}

// TestSearchUsesTheSessionAccount, aramanın oturumdaki hesapla
// yapıldığını doğrular.
//
// İstemciden gelen bir hesap kimliği KULLANILMIYOR; kimlik yalnız
// jetondan okunuyor (ADR-0027).
func TestSearchUsesTheSessionAccount(t *testing.T) {
	f, h := searchEnv()

	if _, err := h.Handle(oturum(digeri), &query.SearchNotesRequest{
		Query: "aggregate",
		Mode:  string(domain.SearchKindBody),
	}); err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if f.lastUserID != digeri {
		t.Errorf("hesap %q ile arandı, beklenen %q", f.lastUserID, digeri)
	}
}

// TestResponseCarriesModeAndQuery, yanıtın aranan sözü ve kapsamı
// taşıdığını doğrular.
//
// İstemci yanıtı aldığında kutuda başka bir şey yazıyor olabilir;
// sonucu yanlış sorguya yakıştırmaması için yanıtın kendisi ne
// aradığını söylüyor.
func TestResponseCarriesModeAndQuery(t *testing.T) {
	f, h := searchEnv()
	f.hits = []application.SearchHit{{
		NoteID:    "n1",
		NoteTitle: "Aggregate Tasarımı",
		TopicName: "Mimari",
		Snippet:   "…bir aggregate tek transaction…",
	}}
	f.total = 12

	out, err := h.Handle(oturum(kullanici), &query.SearchNotesRequest{
		Query: "aggregate",
		Mode:  string(domain.SearchKindAnnotation),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if out.Mode != "annotation" || out.Query != "aggregate" {
		t.Errorf("yanıt kapsamı/sorgusu: %q / %q", out.Mode, out.Query)
	}
	if out.Total != 12 {
		t.Errorf("toplam %d, beklenen 12", out.Total)
	}
	if len(out.Hits) != 1 || out.Hits[0].NoteTitle != "Aggregate Tasarımı" {
		t.Errorf("eşleşmeler bozuldu: %+v", out.Hits)
	}
}
