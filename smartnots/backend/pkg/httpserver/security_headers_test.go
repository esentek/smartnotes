// pkg/httpserver/security_headers.go testleri.

package httpserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// basliklar, sağlık ucuna bir istek atıp yanıt başlıklarını döner.
//
// Sağlık ucu seçildi çünkü oturum istemiyor: ölçülen şey başlıkların HER
// yanıta konduğu, korunan uçların davranışı değil.
func basliklar(t *testing.T) http.Header {
	t.Helper()

	s := newTestServer(t)
	res, err := s.app.Test(
		httptest.NewRequest(http.MethodGet, "/health/live", nil))
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	return res.Header
}

func TestSniffingIsTurnedOff(t *testing.T) {
	// EN ÖNEMLİ BAŞLIK. Kullanıcının yüklediği resimler aynı kaynaktan
	// servis ediliyor; tarayıcı içeriğe bakıp "bu aslında HTML" derse
	// yüklenen bir dosya sayfa gibi çalışır ve oturum çerezi onun eline
	// geçer (ADR-0033).
	if got := basliklar(t).Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, beklenen nosniff", got)
	}
}

func TestFramingIsRefused(t *testing.T) {
	// Tıklama hırsızlığı: saldırgan bizi görünmez bir çerçeveye alıp
	// kullanıcıya farkında olmadan düğmelerimize bastırıyor.
	h := basliklar(t)
	if got := h.Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("X-Frame-Options = %q, beklenen DENY", got)
	}
	// Modern karşılığı da yazılıyor: eski tarayıcılar CSP'nin bu
	// maddesini tanımıyor, yenileri X-Frame-Options'ı önemsemiyor.
	if !strings.Contains(h.Get("Content-Security-Policy"),
		"frame-ancestors 'none'") {
		t.Error("CSP frame-ancestors taşımıyor")
	}
}

func TestInlineScriptIsNotAllowed(t *testing.T) {
	// Bir HTML enjeksiyonu açığı bulunsa bile enjekte edilen script
	// çalışmamalı. İstemci derlenmiş dosyalardan yükleniyor, satır içi
	// script kullanmıyor — bu yüzden taviz vermeye gerek yok.
	csp := basliklar(t).Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self'") {
		t.Errorf("CSP script-src eksik: %q", csp)
	}
	// script-src'ten SONRA 'unsafe-inline' gelmemeli. style-src'teki
	// taviz bilinçli ve ayrı.
	betik := csp[strings.Index(csp, "script-src"):]
	betik = betik[:strings.Index(betik, ";")]
	if strings.Contains(betik, "unsafe-inline") ||
		strings.Contains(betik, "unsafe-eval") {
		t.Errorf("script-src taviz veriyor: %q", betik)
	}
}

func TestFullAddressDoesNotLeakToOtherSites(t *testing.T) {
	// Not adresleri kimlik taşıyor (`/n/<id>`); dış bir bağlantıya
	// tıklandığında o kimlik karşı tarafın günlüğüne düşmemeli.
	if got := basliklar(t).Get("Referrer-Policy"); got != "same-origin" {
		t.Errorf("Referrer-Policy = %q", got)
	}
}

func TestServerDoesNotIntroduceItself(t *testing.T) {
	// Sürüm ve çerçeve bilgisi saldırgana yardım eder, kullanıcıya bir
	// şey katmaz.
	h := basliklar(t)
	for _, ad := range []string{"Server", "X-Powered-By"} {
		if got := h.Get(ad); got != "" {
			t.Errorf("%s başlığı dolu: %q", ad, got)
		}
	}
}
