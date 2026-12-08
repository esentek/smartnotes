// ROL:     INBOUND PORT
//          Handler'ların saati Clock üzerinden aldığını, time.Now()
//          çağırmadığını doğrulayan testler (design → karar 10).
// KALIP:   -

// Bu dosya iki ayrı kanıt sunuyor:
//
//  1. STATİK — command/ ağacındaki üretim dosyalarında time.Now() geçmiyor.
//  2. DAVRANIŞSAL — sahte saat ileri sarıldığında davranış değişiyor. Bu,
//     birincisinden güçlü: handler time.Now()'u dolaylı bir yoldan çağırsaydı
//     sahte saati ileri sarmak hiçbir şeyi değiştirmezdi.

package command_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"smartnots/modules/identity/internal/application/command"
)

func TestHandlersDoNotCallTimeNowDirectly(t *testing.T) {
	girisler, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("klasör okunamadı: %v", err)
	}

	var taranan int
	for _, g := range girisler {
		ad := g.Name()
		if g.IsDir() || !strings.HasSuffix(ad, ".go") ||
			strings.HasSuffix(ad, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(".", ad))
		if err != nil {
			t.Fatalf("%s okunamadı: %v", ad, err)
		}
		taranan++
		if strings.Contains(string(raw), "time.Now()") {
			t.Errorf("%s time.Now() çağırıyor — saat Clock üzerinden "+
				"alınmalı (design → karar 10)", ad)
		}
	}
	if taranan == 0 {
		t.Fatal("hiçbir dosya taranmadı — test kurgusu bozuk")
	}
	t.Logf("%d üretim dosyası tarandı", taranan)
}

func TestFakeClockActuallyDrivesExpiry(t *testing.T) {
	// Davranışsal kanıt: handler gerçek saate bakıyor olsaydı sahte saati
	// ileri sarmak hiçbir şeyi değiştirmezdi ve kod sönmezdi.
	e := newEnv(true)
	code := e.askCode(t, "omer@example.com")

	// Süre dolmadan bir an önce: kod hâlâ geçerli.
	e.clock.advance(testCodeTTL - time.Second)
	if _, err := e.register.Handle(context.Background(), &command.RegisterRequest{
		DisplayName: "Ömer", Email: "omer@example.com",
		Password: "gizlisifre123", Code: code,
	}); err != nil {
		t.Fatalf("süre dolmadan kod reddedildi: %v", err)
	}

	// İkinci bir hesap için aynı deneme, bu kez süre dolduktan sonra.
	e2 := newEnv(true)
	code2 := e2.askCode(t, "ikinci@example.com")
	e2.clock.advance(testCodeTTL)

	_, err := e2.register.Handle(context.Background(), &command.RegisterRequest{
		DisplayName: "Ömer", Email: "ikinci@example.com",
		Password: "gizlisifre123", Code: code2,
	})
	wantCode(t, err, "auth.code_expired")
}

func TestSessionExpiryFollowsTheInjectedClock(t *testing.T) {
	e := newEnv(true)
	oturum := e.signUp(t, "omer@example.com", "gizlisifre123")

	// Son kullanma anı, sahte saatin verdiği ana göre hesaplanmış olmalı.
	kayit := e.sessions.rows[hashFor(oturum.RefreshToken)]
	beklenen := e.clock.Now().Add(testRefreshTTL)
	if !kayit.ExpiresAt.Equal(beklenen) {
		t.Errorf("son kullanma anı %v, beklenen %v", kayit.ExpiresAt, beklenen)
	}
}
