// ROL:     DOMAIN
//          Bölüm kurallarının testleri. Saf fonksiyonlar; veritabanı,
//          context ve ağ yok.
// KALIP:   -

package domain_test

import (
	"errors"
	"strings"
	"testing"

	"smartnots/modules/notes/internal/domain"
)

// --- Ad biçimi (görev 1.2) ---

func TestSectionTitleIsTrimmed(t *testing.T) {
	got, err := domain.ValidateSectionTitle("  Giriş  ")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got != "Giriş" {
		t.Fatalf("ad kırpılmadı: %q", got)
	}
}

func TestSectionTitleInnerSpacingIsKept(t *testing.T) {
	// Ortadaki boşluk adın parçası.
	got, err := domain.ValidateSectionTitle("Aggregate  nedir")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got != "Aggregate  nedir" {
		t.Fatalf("ortadaki boşluk bozuldu: %q", got)
	}
}

func TestEmptySectionTitleIsRejected(t *testing.T) {
	for _, in := range []string{"", "   ", "\t\n"} {
		_, err := domain.ValidateSectionTitle(in)
		if !errors.Is(err, domain.ErrSectionTitleEmpty) {
			t.Fatalf("%q için ErrSectionTitleEmpty bekleniyordu, gelen: %v",
				in, err)
		}
	}
}

func TestSectionTitleAtLimitIsAccepted(t *testing.T) {
	// Türkçe harf seçildi bilinçli: sınır KARAKTER üzerinden sayılıyor,
	// bayt üzerinden olsaydı bu ad sınırın iki katı sayılıp reddedilirdi.
	ad := strings.Repeat("ş", domain.MaxSectionTitleRunes)

	got, err := domain.ValidateSectionTitle(ad)
	if err != nil {
		t.Fatalf("sınırdaki ad reddedildi: %v", err)
	}
	if got != ad {
		t.Fatalf("ad bozuldu")
	}
}

func TestSectionTitleOverLimitIsRejected(t *testing.T) {
	ad := strings.Repeat("ş", domain.MaxSectionTitleRunes+1)

	_, err := domain.ValidateSectionTitle(ad)
	if !errors.Is(err, domain.ErrSectionTitleTooLong) {
		t.Fatalf("ErrSectionTitleTooLong bekleniyordu, gelen: %v", err)
	}
}

func TestSectionTitleLimitMatchesNoteTitleLimit(t *testing.T) {
	// `note-sections` spec'i: "uzunluk sınırı not adıyla aynıdır".
	// İki sabit ayrı düşerse bu test kırmızıya düşüyor.
	if domain.MaxSectionTitleRunes != domain.MaxTitleRunes {
		t.Fatalf("bölüm adı sınırı not adı sınırından ayrı düştü: %d != %d",
			domain.MaxSectionTitleRunes, domain.MaxTitleRunes)
	}
}

// --- Ad tekilliği YOK (görev 1.3) ---

func TestSameSectionTitleTwiceIsAccepted(t *testing.T) {
	// Aynı notun iki bölümü aynı adı taşıyabilir: bölüm sırayla anılıyor,
	// adıyla adreslenmiyor. Konu başlığındaki tekillik kuralı buraya
	// TAŞINMIYOR.
	ilk, err := domain.ValidateSectionTitle("Kaynaklar")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	ikinci, err := domain.ValidateSectionTitle("Kaynaklar")
	if err != nil {
		t.Fatalf("aynı ad ikinci kez reddedildi: %v", err)
	}
	if ilk != ikinci {
		t.Fatalf("aynı ad iki ayrı sonuç verdi: %q / %q", ilk, ikinci)
	}
}

// --- Bölüm sayısı sınırı (görev 1.4) ---

func TestSectionCountBelowLimitIsAccepted(t *testing.T) {
	if err := domain.ValidateSectionCount(domain.MaxSectionsPerNote - 1); err != nil {
		t.Fatalf("sınırın altındaki sayı reddedildi: %v", err)
	}
}

func TestSectionCountAtLimitIsRejected(t *testing.T) {
	// `current` eklemeden ÖNCEki sayı. Sınıra ulaşıldığında yeni bölüm
	// eklenemez; yani sınırdaki değer REDDEDİLİYOR, sınırın bir altı
	// kabul ediliyor.
	err := domain.ValidateSectionCount(domain.MaxSectionsPerNote)
	if !errors.Is(err, domain.ErrTooManySections) {
		t.Fatalf("ErrTooManySections bekleniyordu, gelen: %v", err)
	}
}

func TestSectionCountOverLimitIsRejected(t *testing.T) {
	err := domain.ValidateSectionCount(domain.MaxSectionsPerNote + 7)
	if !errors.Is(err, domain.ErrTooManySections) {
		t.Fatalf("ErrTooManySections bekleniyordu, gelen: %v", err)
	}
}

// --- Gövde aynı beyaz listeden geçiyor (görev 1.5) ---

func TestSectionBodyUsesTheSameWhitelist(t *testing.T) {
	// Beyaz liste dışı düğüm ATILIYOR ve çocukları KURTARILIYOR; istek
	// hata döndürmüyor (ADR-0032). Bölüm gövdesi notun gövdesiyle aynı
	// fonksiyondan geçtiği için bu davranış bedava geliyor — ikinci bir
	// gövde yolu yazılmadığının kanıtı bu test.
	belge := domain.Document{
		Type: "doc",
		Content: []domain.Node{{
			Type: "uydurma-dugum",
			Content: []domain.Node{{
				Type: "paragraph",
				Content: []domain.Node{{
					Type: "text",
					Text: "kurtarılan metin",
				}},
			}},
		}},
	}

	temiz, err := domain.ValidateSectionBody(belge)
	if err != nil {
		t.Fatalf("tanınmayan düğüm hata döndürdü: %v", err)
	}
	// PlainText blok sonuna satır sonu koyuyor; karşılaştırma kırpılıyor.
	if strings.TrimSpace(domain.PlainText(temiz)) != "kurtarılan metin" {
		t.Fatalf("çocuk düğüm kurtarılmadı: %q", domain.PlainText(temiz))
	}
}

func TestSectionBodyOverLimitIsRejected(t *testing.T) {
	belge := domain.DocumentFromText(
		strings.Repeat("a", domain.MaxBodyRunes+1))

	if _, err := domain.ValidateSectionBody(belge); !errors.Is(
		err, domain.ErrBodyTooLong) {
		t.Fatalf("ErrBodyTooLong bekleniyordu, gelen: %v", err)
	}
}

func TestEmptySectionBodyIsAccepted(t *testing.T) {
	// Bölüm boş gövdeyle açılıyor; kullanıcı metni sonra yazıyor.
	if _, err := domain.ValidateSectionBody(domain.EmptyDocument()); err != nil {
		t.Fatalf("boş gövde reddedildi: %v", err)
	}
}

// --- Açıklama sayısı sınırı (görev 1.6) ---

func TestSectionAnnotationCountLimitMatchesNote(t *testing.T) {
	if err := domain.ValidateSectionAnnotationCount(
		domain.MaxAnnotationsPerNote - 1); err != nil {
		t.Fatalf("sınırın altındaki sayı reddedildi: %v", err)
	}

	err := domain.ValidateSectionAnnotationCount(domain.MaxAnnotationsPerNote)
	if !errors.Is(err, domain.ErrTooManyAnnotations) {
		t.Fatalf("ErrTooManyAnnotations bekleniyordu, gelen: %v", err)
	}
}

// --- Kimlik biçimi ve sahiplik ---

func TestValidSectionIDFormat(t *testing.T) {
	gecerli := "0123456789abcdef01234567"
	if !domain.ValidSectionID(gecerli) {
		t.Fatalf("geçerli kimlik reddedildi: %q", gecerli)
	}

	for _, kotu := range []string{
		"",
		"kisa",
		"0123456789abcdef0123456",   // 23 hane
		"0123456789abcdef012345678", // 25 hane
		"0123456789ABCDEF01234567",  // büyük harf
		"0123456789abcdefg1234567",  // onaltılık dışı
	} {
		if domain.ValidSectionID(kotu) {
			t.Fatalf("geçersiz kimlik kabul edildi: %q", kotu)
		}
	}
}

func TestSectionOwnershipIsCheckedWithUserAndNote(t *testing.T) {
	b := domain.Section{
		ID:     "0123456789abcdef01234567",
		UserID: "kullanici-1",
		NoteID: "not-1",
	}

	if !domain.ValidateSectionOwner(b, "kullanici-1", "not-1") {
		t.Fatalf("sahibi olan erişemedi")
	}

	// Kimlik doğru bilinse bile başka hesap erişemiyor (ADR-0012).
	if domain.ValidateSectionOwner(b, "kullanici-2", "not-1") {
		t.Fatalf("başka hesap erişti")
	}

	// Doğru hesap ama yanlış not: bölüm kimliği tek başına yetmiyor.
	if domain.ValidateSectionOwner(b, "kullanici-1", "not-2") {
		t.Fatalf("başka notun bölümüne erişildi")
	}
}

func TestSectionWithoutOwnerIsRejected(t *testing.T) {
	// Boş alanların boş istekle eşleşip geçmesi engelleniyor.
	bos := domain.Section{ID: "0123456789abcdef01234567"}
	if domain.ValidateSectionOwner(bos, "", "") {
		t.Fatalf("sahipsiz bölüm boş kimlikle eşleşti")
	}
}
