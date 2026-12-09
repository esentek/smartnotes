// ROL:     DOMAIN
//          Not kurallarının testleri. Saf fonksiyonlar; veritabanı,
//          context ve ağ yok.
// KALIP:   -

package domain_test

import (
	"errors"
	"strings"
	"testing"

	"smartnots/modules/notes/internal/domain"
)

func TestTitleIsTrimmed(t *testing.T) {
	got, err := domain.ValidateTitle("  Aggregate nedir  ")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got != "Aggregate nedir" {
		t.Fatalf("ad kırpılmadı: %q", got)
	}
}

func TestInnerSpacingIsKept(t *testing.T) {
	// Ortadaki boşluk adın parçası: "Clean Architecture" iki kelime.
	got, err := domain.ValidateTitle("Clean  Architecture")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got != "Clean  Architecture" {
		t.Fatalf("ortadaki boşluk bozuldu: %q", got)
	}
}

func TestEmptyTitleIsRejected(t *testing.T) {
	for _, in := range []string{"", "   ", "\t\n"} {
		if _, err := domain.ValidateTitle(in); !errors.Is(err, domain.ErrTitleEmpty) {
			t.Fatalf("%q için ErrTitleEmpty bekleniyordu, gelen: %v", in, err)
		}
	}
}

func TestTitleAtLimitIsAccepted(t *testing.T) {
	at := strings.Repeat("a", domain.MaxTitleRunes)

	if _, err := domain.ValidateTitle(at); err != nil {
		t.Fatalf("sınırdaki ad reddedildi: %v", err)
	}
}

func TestTitleOverLimitIsRejected(t *testing.T) {
	over := strings.Repeat("a", domain.MaxTitleRunes+1)

	if _, err := domain.ValidateTitle(over); !errors.Is(err, domain.ErrTitleTooLong) {
		t.Fatalf("ErrTitleTooLong bekleniyordu, gelen: %v", err)
	}
}

func TestTurkishLettersDoNotShrinkTitleLimit(t *testing.T) {
	// Türkçe harfler UTF-8'de iki bayt. Bayt sayılsaydı bu ad sınırın iki
	// katı görünür ve reddedilirdi.
	turkish := strings.Repeat("ğ", domain.MaxTitleRunes)

	if _, err := domain.ValidateTitle(turkish); err != nil {
		t.Fatalf("Türkçe ad sınırı erken doldurdu: %v", err)
	}
}

func TestEmptyBodyIsAccepted(t *testing.T) {
	// Not boş gövdeyle açılıyor; kullanıcı makaleyi sonra yapıştırıyor.
	if _, err := domain.ValidateBody(""); err != nil {
		t.Fatalf("boş gövde reddedildi: %v", err)
	}
}

func TestBodyAtLimitIsAccepted(t *testing.T) {
	at := strings.Repeat("a", domain.MaxBodyRunes)

	if _, err := domain.ValidateBody(at); err != nil {
		t.Fatalf("sınırdaki gövde reddedildi: %v", err)
	}
}

func TestBodyOverLimitIsRejected(t *testing.T) {
	over := strings.Repeat("a", domain.MaxBodyRunes+1)

	if _, err := domain.ValidateBody(over); !errors.Is(err, domain.ErrBodyTooLong) {
		t.Fatalf("ErrBodyTooLong bekleniyordu, gelen: %v", err)
	}
}

func TestTurkishLettersDoNotShrinkBodyLimit(t *testing.T) {
	turkish := strings.Repeat("ş", domain.MaxBodyRunes)

	if _, err := domain.ValidateBody(turkish); err != nil {
		t.Fatalf("Türkçe gövde sınırı erken doldurdu: %v", err)
	}
}

func TestBodyIsNotTrimmed(t *testing.T) {
	// Gövdede girinti metnin parçası olabilir.
	body := "  girintili satır\n"

	got, err := domain.ValidateBody(body)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got != body {
		t.Fatalf("gövde kırpıldı: %q", got)
	}
}

func TestEmptySourceURLIsAccepted(t *testing.T) {
	got, err := domain.ValidateSourceURL("   ")
	if err != nil {
		t.Fatalf("boş kaynak linki reddedildi: %v", err)
	}
	if got != "" {
		t.Fatalf("boş link boş dönmedi: %q", got)
	}
}

func TestHTTPAndHTTPSAreAccepted(t *testing.T) {
	for _, in := range []string{
		"http://example.com/a",
		"https://example.com/a",
		"HTTPS://example.com/a",
		"HtTp://example.com",
	} {
		if _, err := domain.ValidateSourceURL(in); err != nil {
			t.Fatalf("%q reddedildi: %v", in, err)
		}
	}
}

func TestDangerousSchemesAreRejected(t *testing.T) {
	// Bunların her biri tıklanabilir bağlantı olarak çizilseydi, nota
	// bakan kişinin tarayıcısında kod çalışabilirdi.
	for _, in := range []string{
		"javascript:alert(1)",
		"JavaScript:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		"vbscript:msgbox(1)",
		"file:///etc/passwd",
		"ftp://example.com",
		"example.com",
		"//example.com",
	} {
		if _, err := domain.ValidateSourceURL(in); !errors.Is(err, domain.ErrSourceURLScheme) {
			t.Fatalf("%q kabul edildi — reddedilmeliydi (gelen: %v)", in, err)
		}
	}
}

func TestSchemeAloneIsRejected(t *testing.T) {
	// "https://" tek başına bir adres değil.
	for _, in := range []string{"https://", "http://"} {
		if _, err := domain.ValidateSourceURL(in); !errors.Is(err, domain.ErrSourceURLScheme) {
			t.Fatalf("%q kabul edildi: %v", in, err)
		}
	}
}

func TestSourceURLIsTrimmed(t *testing.T) {
	// Baştaki boşluk kırpılmasaydı " javascript:..." önek kontrolünü
	// atlatabilirdi.
	got, err := domain.ValidateSourceURL("  https://example.com/a  ")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got != "https://example.com/a" {
		t.Fatalf("link kırpılmadı: %q", got)
	}
}

func TestLeadingSpaceDoesNotSmuggleAScheme(t *testing.T) {
	if _, err := domain.ValidateSourceURL("   javascript:alert(1)"); !errors.Is(
		err, domain.ErrSourceURLScheme,
	) {
		t.Fatalf("boşlukla kaçırılan şema kabul edildi: %v", err)
	}
}

func TestValidateStatusAcceptsTheFour(t *testing.T) {
	for _, info := range domain.ReadingStatuses() {
		if err := domain.ValidateStatus(info.Value); err != nil {
			t.Fatalf("%q reddedildi: %v", info.Value, err)
		}
	}
}

func TestValidateStatusRejectsUnknown(t *testing.T) {
	for _, in := range []domain.ReadingStatus{"", "okunacak", "READ", "deleted"} {
		if err := domain.ValidateStatus(in); !errors.Is(err, domain.ErrStatusInvalid) {
			t.Fatalf("%q kabul edildi: %v", in, err)
		}
	}
}
