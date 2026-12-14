// domain/user.go testleri.

package domain_test

import (
	"errors"
	"strings"
	"testing"

	"smartnots/modules/identity/internal/domain"
)

func TestEmailIsNormalizedToLowerCaseAndTrimmed(t *testing.T) {
	// Normalizasyon olmasaydı "Omer@x.com" ile "omer@x.com" iki ayrı kayıt
	// olurdu ve tekil index ikisini de kabul ederdi — aynı posta kutusu iki
	// hesap demek.
	cases := map[string]string{
		"  Omer@Example.COM  ": "omer@example.com",
		"OMER@EXAMPLE.COM":     "omer@example.com",
		"omer@example.com":     "omer@example.com",
	}
	for in, want := range cases {
		if got := domain.NormalizeEmail(in); got != want {
			t.Errorf("NormalizeEmail(%q) = %q, beklenen %q", in, got, want)
		}
	}
}

func TestValidEmailIsAccepted(t *testing.T) {
	for _, email := range []string{
		"omer@example.com",
		"omer.yildiz@alt.example.com",
		"o+etiket@example.co.uk",
	} {
		if err := domain.ValidateEmail(email); err != nil {
			t.Errorf("geçerli adres reddedildi %q: %v", email, err)
		}
	}
}

func TestInvalidEmailIsRejected(t *testing.T) {
	cases := map[string]string{
		"boş":         "",
		"@ yok":       "omerexample.com",
		"yerel yok":   "@example.com",
		"alan yok":    "omer@",
		"iki @":       "omer@a@example.com",
		"boşluk":      "omer @example.com",
		"nokta yok":   "omer@example",
		"nokta başta": "omer@.example.com",
		"nokta sonda": "omer@example.",
		"çift nokta":  "omer@example..com",
		"çok uzun":    strings.Repeat("a", 250) + "@example.com",
		"satır sonu":  "omer@example.com\n",
	}
	for name, email := range cases {
		if err := domain.ValidateEmail(email); !errors.Is(err, domain.ErrEmailInvalid) {
			t.Errorf("%s: geçersiz adres kabul edildi %q", name, email)
		}
	}
}

func TestShortPasswordIsRejected(t *testing.T) {
	// Sınırın bir altı: 9 bayt.
	err := domain.ValidatePassword(strings.Repeat("a", domain.MinPasswordBytes-1))
	if !errors.Is(err, domain.ErrPasswordTooShort) {
		t.Errorf("kısa şifre kabul edildi: %v", err)
	}
	// Sınırın kendisi geçmeli.
	if err := domain.ValidatePassword(strings.Repeat("a", domain.MinPasswordBytes)); err != nil {
		t.Errorf("sınırdaki şifre reddedildi: %v", err)
	}
}

func TestLongPasswordIsRejectedNotTruncated(t *testing.T) {
	// 73 bayt — bcrypt'in sınırının bir üstü.
	long := strings.Repeat("a", domain.MaxPasswordBytes+1)

	err := domain.ValidatePassword(long)
	if !errors.Is(err, domain.ErrPasswordTooLong) {
		t.Fatalf("uzun şifre reddedilmedi: %v", err)
	}

	// Kırpılarak kabul edilmediğinin kanıtı: 72 baytlık hâli geçerken
	// 73 baytlık hâli hata döndürüyor. Kırpma yapılsaydı ikisi de geçerdi
	// ve 80 baytlık bir şifre yazan kullanıcı ilk 72 baytını bilen birine
	// karşı korunmasız kalırdı (ADR-0027 kural 42).
	if err := domain.ValidatePassword(long[:domain.MaxPasswordBytes]); err != nil {
		t.Errorf("sınırdaki şifre reddedildi: %v", err)
	}
}

func TestPasswordLimitIsCountedInBytesNotRunes(t *testing.T) {
	// 'ö' iki bayt. 36 tanesi 72 bayt eder — tam sınır.
	exactLimit := strings.Repeat("ö", 36)
	if len(exactLimit) != domain.MaxPasswordBytes {
		t.Fatalf("test kurgusu bozuk: %d bayt", len(exactLimit))
	}
	if err := domain.ValidatePassword(exactLimit); err != nil {
		t.Errorf("72 baytlık şifre reddedildi: %v", err)
	}

	// Bir karakter daha: 74 bayt. bcrypt'in saydığı birim bayt olduğu için
	// bu reddedilmeli.
	if err := domain.ValidatePassword(exactLimit + "ö"); !errors.Is(err, domain.ErrPasswordTooLong) {
		t.Error("74 baytlık şifre kabul edildi — sınır karakter sayıyor olmalı")
	}
}

func TestPasswordIsNotLeakedIntoError(t *testing.T) {
	const secret = "cok-gizli-sifre-degeri"

	err := domain.ValidatePassword(secret + strings.Repeat("x", 100))
	if err == nil {
		t.Fatal("hata beklenirken nil döndü")
	}
	if strings.Contains(err.Error(), secret) {
		t.Error("şifre hata mesajına yazıldı (ADR-0027 kural 22)")
	}
}

func TestDisplayNameLengthRules(t *testing.T) {
	cases := []struct {
		name        string
		displayName string
		accepted    bool
	}{
		{"çok kısa", "a", false},
		{"alt sınır", "ab", true},
		{"normal", "Ömer Yıldız", true},
		{"üst sınır", strings.Repeat("a", 50), true},
		{"çok uzun", strings.Repeat("a", 51), false},
		{"yalnız boşluk", "    ", false},
		{"satır sonu", "Ömer\nYıldız", false},
	}
	for _, c := range cases {
		err := domain.ValidateDisplayName(c.displayName)
		if c.accepted && err != nil {
			t.Errorf("%s: geçerli isim reddedildi: %v", c.name, err)
		}
		if !c.accepted && !errors.Is(err, domain.ErrDisplayNameInvalid) {
			t.Errorf("%s: geçersiz isim kabul edildi", c.name)
		}
	}
}

func TestDisplayNameLengthIsCountedInRunesNotBytes(t *testing.T) {
	// "ÖÖ" iki karakter ama dört bayt. Alt sınır karakter saydığı için
	// kabul edilmeli; bayt sayılsaydı da geçerdi, asıl ayrım üst sınırda:
	// 50 adet 'ö' = 100 bayt, yine de geçerli olmalı.
	if err := domain.ValidateDisplayName(strings.Repeat("ö", 50)); err != nil {
		t.Errorf("50 karakterlik isim reddedildi: %v", err)
	}
	if err := domain.ValidateDisplayName(strings.Repeat("ö", 51)); err == nil {
		t.Error("51 karakterlik isim kabul edildi")
	}
}

func TestDisplayNameIsTrimmed(t *testing.T) {
	if got := domain.NormalizeDisplayName("  Ömer  "); got != "Ömer" {
		t.Errorf("NormalizeDisplayName = %q, beklenen Ömer", got)
	}
}
