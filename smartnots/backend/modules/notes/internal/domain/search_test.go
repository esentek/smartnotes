// ROL:     DOMAIN
//          Arama satırının kurallarını doğrular: üç tür sabit, sahipsiz
//          ve boş satır yazılamıyor, metnin harfleri değişmiyor.
// KALIP:   -

package domain_test

import (
	"errors"
	"testing"

	"smartnots/modules/notes/internal/domain"
)

// TestThreeSearchKindsInFixedOrder, üç türün sabit sırayla döndüğünü
// doğrular. Sıra arayüzdeki çiplerin sırası; değişirse kullanıcı her
// yenilemede farklı bir sıra görür.
func TestThreeSearchKindsInFixedOrder(t *testing.T) {
	got := domain.SearchKinds()

	want := []domain.SearchKind{
		domain.SearchKindTitle,
		domain.SearchKindBody,
		domain.SearchKindAnnotation,
	}

	if len(got) != len(want) {
		t.Fatalf("tür sayısı %d, beklenen %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d. tür %q, beklenen %q", i, got[i], want[i])
		}
	}
}

// TestSearchKindsReturnsACopy, listenin kopya döndüğünü doğrular. Aynı
// dilim paylaşılsaydı bir çağıran onu değiştirip bütün uygulamanın
// gördüğü listeyi bozabilirdi.
func TestSearchKindsReturnsACopy(t *testing.T) {
	first := domain.SearchKinds()
	first[0] = "bozuldu"

	if domain.SearchKinds()[0] != domain.SearchKindTitle {
		t.Error("liste dışarıdan değiştirilebiliyor")
	}
}

// TestStoredKindValuesAreEnglish, saklanan değerlerin İngilizce
// kaldığını doğrular.
//
// Dil kuralı: veritabanı şeması İngilizce (CLAUDE.md → Dil). Okuma
// statülerinde bu bir kere Türkçe yazılıp sonra çevrilmek zorunda
// kalmıştı; test o dönüşü engelliyor.
func TestStoredKindValuesAreEnglish(t *testing.T) {
	cases := map[domain.SearchKind]string{
		domain.SearchKindTitle:      "title",
		domain.SearchKindBody:       "body",
		domain.SearchKindAnnotation: "annotation",
	}

	for got, want := range cases {
		if string(got) != want {
			t.Errorf("saklanan değer %q, beklenen %q", got, want)
		}
	}
}

// TestOnlyThreeKindsAreValid, beyaz listenin çalıştığını doğrular:
// tanımadığımız bir tür reddediliyor.
func TestOnlyThreeKindsAreValid(t *testing.T) {
	for _, k := range domain.SearchKinds() {
		if !domain.IsValidSearchKind(k) {
			t.Errorf("%q geçerli olmalıydı", k)
		}
	}

	for _, k := range []domain.SearchKind{"", "etiket", "tag", "Body", "BODY", "govde"} {
		if domain.IsValidSearchKind(k) {
			t.Errorf("%q reddedilmeliydi", k)
		}
	}
}

// TestSearchRowNeedsAKnownKind, tanınmayan türle satır
// doğrulanamadığını gösterir.
func TestSearchRowNeedsAKnownKind(t *testing.T) {
	_, err := domain.ValidateSearchRow(domain.SearchRow{
		UserID: "u1",
		NoteID: "n1",
		Kind:   "govde",
		Text:   "bir metin",
	})

	if !errors.Is(err, domain.ErrSearchKindInvalid) {
		t.Errorf("hata %v, beklenen ErrSearchKindInvalid", err)
	}
}

// TestSearchRowNeedsAnOwner, sahibi ya da kaynak notu olmayan satırın
// yazılamadığını doğrular.
//
// Bu projenin en sık ihlal edilen kuralı kayıt sahipliği (ADR-0027).
// Sahipsiz bir arama satırı, hangi hesaba ait olduğu bilinmeyen
// aranabilir bir metin demek olurdu.
func TestSearchRowNeedsAnOwner(t *testing.T) {
	cases := map[string]domain.SearchRow{
		"hesap yok":          {NoteID: "n1", Kind: domain.SearchKindBody, Text: "metin"},
		"hesap boşluk":       {UserID: "  ", NoteID: "n1", Kind: domain.SearchKindBody, Text: "metin"},
		"not yok":            {UserID: "u1", Kind: domain.SearchKindBody, Text: "metin"},
		"açıklama kimliksiz": {UserID: "u1", NoteID: "n1", Kind: domain.SearchKindAnnotation, Text: "metin"},
	}

	for ad, r := range cases {
		if _, err := domain.ValidateSearchRow(r); !errors.Is(err, domain.ErrSearchRowOwnerless) {
			t.Errorf("%s: hata %v, beklenen ErrSearchRowOwnerless", ad, err)
		}
	}
}

// TestSearchRowNeedsText, boş metinli satırın yazılamadığını doğrular.
// Yalnız boşluktan oluşan bir metin aranabilir bir şey değil.
func TestSearchRowNeedsText(t *testing.T) {
	for _, metin := range []string{"", "   ", "\n\t "} {
		_, err := domain.ValidateSearchRow(domain.SearchRow{
			UserID: "u1",
			NoteID: "n1",
			Kind:   domain.SearchKindBody,
			Text:   metin,
		})
		if !errors.Is(err, domain.ErrSearchRowEmpty) {
			t.Errorf("%q: hata %v, beklenen ErrSearchRowEmpty", metin, err)
		}
	}
}

// TestSearchRowKeepsLetterCase, metnin harflerine DOKUNULMADIĞINI
// doğrular.
//
// Katlamayı metin dizininin dili yapıyor (ADR-0034). Burada küçültme
// yapılsaydı Türkçe'de yanlış olurdu: "IŞIK" kelimesinin küçüğü "ışık",
// Go'nun strings.ToLower'ı ise "ışik" üretir.
func TestSearchRowKeepsLetterCase(t *testing.T) {
	got, err := domain.ValidateSearchRow(domain.SearchRow{
		UserID: "u1",
		NoteID: "n1",
		Kind:   domain.SearchKindBody,
		Text:   "  IŞIK hızı İstanbul'da da Sabittir  ",
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if got.Text != "IŞIK hızı İstanbul'da da Sabittir" {
		t.Errorf("metin değişti: %q", got.Text)
	}
}

// TestValidAnnotationRowPasses, dolu bir açıklama satırının geçtiğini
// doğrular.
func TestValidAnnotationRowPasses(t *testing.T) {
	got, err := domain.ValidateSearchRow(domain.SearchRow{
		UserID:       "u1",
		NoteID:       "n1",
		Kind:         domain.SearchKindAnnotation,
		AnnotationID: "a7",
		Text:         "burası önemli",
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.AnnotationID != "a7" || got.Kind != domain.SearchKindAnnotation {
		t.Errorf("satır bozuldu: %+v", got)
	}
}
