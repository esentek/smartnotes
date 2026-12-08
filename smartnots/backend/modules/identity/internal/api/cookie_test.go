// ROL:     DRIVING ADAPTER
//          api/cookie.go ve çerez davranışının testleri.
// KALIP:   -

package api_test

import (
	"net/http"
	"strings"
	"testing"

	"smartnots/modules/identity/internal/api"
)

func TestSessionCookiesCarryTheRequiredFlags(t *testing.T) {
	// Üç bayrağın üçü de zorunlu:
	//   HttpOnly  — JavaScript jetona erişemiyor (ADR-0027 kural 30)
	//   Secure    — çerez şifresiz bağlantıdan gitmiyor
	//   SameSite=Strict — CSRF bu bayrakla kapanıyor
	ta := newApp(t, api.Limiters{})
	cookies := ta.signUp(t, "omer@example.com", "gizlisifre123")

	if len(cookies) < 2 {
		t.Fatalf("iki çerez beklenirken %d geldi", len(cookies))
	}

	for _, c := range cookies {
		if !c.HttpOnly {
			t.Errorf("%s çerezi HttpOnly taşımıyor", c.Name)
		}
		if !c.Secure {
			t.Errorf("%s çerezi Secure taşımıyor", c.Name)
		}
		if c.SameSite != http.SameSiteStrictMode {
			t.Errorf("%s çerezi SameSite=Strict taşımıyor: %v", c.Name, c.SameSite)
		}
		if c.Value == "" {
			t.Errorf("%s çerezi boş", c.Name)
		}
	}
}

func TestRefreshCookieIsScopedToTheRefreshPath(t *testing.T) {
	// Yenileme çerezi yalnız yenileme ucunun yolunda gönderiliyor.
	// Gönderilmeseydi her isteğin günlüğünde, her ara sunucuda, her hata
	// raporunda on beş günlük bir jeton dolaşırdı (ADR-0029).
	ta := newApp(t, api.Limiters{})
	cookies := ta.signUp(t, "omer@example.com", "gizlisifre123")

	var erisim, yenileme *http.Cookie
	for _, c := range cookies {
		switch c.Path {
		case "/":
			erisim = c
		case api.RefreshPath:
			yenileme = c
		}
	}

	if erisim == nil {
		t.Fatal("kök yoluna bağlı erişim çerezi yok")
	}
	if yenileme == nil {
		t.Fatalf("yenileme çerezi %q yoluna bağlı değil", api.RefreshPath)
	}
	if erisim.Name == yenileme.Name {
		t.Error("iki çerez aynı adı taşıyor")
	}
}

func TestAccessCookieExpiresBeforeTheRefreshCookie(t *testing.T) {
	// Erişim jetonu kısa ömürlü olmak ZORUNDA: iptal edilemiyor,
	// dolayısıyla çalındığında geçerli kalacağı pencere bu süre kadar
	// (ADR-0029).
	ta := newApp(t, api.Limiters{})
	cookies := ta.signUp(t, "omer@example.com", "gizlisifre123")

	var erisim, yenileme *http.Cookie
	for _, c := range cookies {
		if c.Path == "/" {
			erisim = c
		} else {
			yenileme = c
		}
	}
	if erisim == nil || yenileme == nil {
		t.Fatal("çerezler bulunamadı")
	}
	if !erisim.Expires.Before(yenileme.Expires) {
		t.Errorf("erişim çerezi yenilemeden sonra sönüyor: %v / %v",
			erisim.Expires, yenileme.Expires)
	}
}

func TestLogoutClearsBothCookies(t *testing.T) {
	ta := newApp(t, api.Limiters{})
	cookies := ta.signUp(t, "omer@example.com", "gizlisifre123")

	res := ta.do(t, http.MethodPost, "/api/v1/auth/logout", "", cookies...)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("çıkış başarısız: %d %s", res.StatusCode, bodyOf(t, res))
	}

	bosaltilan := res.Cookies()
	if len(bosaltilan) < 2 {
		t.Fatalf("iki çerez boşaltılmalıydı, %d geldi", len(bosaltilan))
	}
	for _, c := range bosaltilan {
		if c.Value != "" {
			t.Errorf("%s çerezi boşaltılmadı: %q", c.Name, c.Value)
		}
		if c.MaxAge >= 0 {
			t.Errorf("%s çerezi süresi geçmiş olarak işaretlenmedi", c.Name)
		}
	}

	// Yolların yazarkenkiyle AYNI olması şart: farklı bir yolla gönderilen
	// silme isteği tarayıcıda başka bir çereze karşılık gelir ve asıl çerez
	// yerinde kalır.
	yollar := map[string]bool{}
	for _, c := range bosaltilan {
		yollar[c.Path] = true
	}
	if !yollar["/"] || !yollar[api.RefreshPath] {
		t.Errorf("boşaltma yolları yazarkenkiyle tutmuyor: %v", yollar)
	}
}

func TestNoEndpointReturnsATokenInTheBody(t *testing.T) {
	// Jeton gövdeye düştüğü an JavaScript onu okuyabilir hâle gelir ve
	// HttpOnly çerezin bütün kazancı kaybolur (ADR-0027 kural 30).
	ta := newApp(t, api.Limiters{})
	cookies := ta.signUp(t, "omer@example.com", "gizlisifre123")

	// Çerezlerdeki gerçek jeton değerleri.
	var jetonlar []string
	for _, c := range cookies {
		jetonlar = append(jetonlar, c.Value)
	}

	type istek struct {
		yol    string
		govde  string
		cookie []*http.Cookie
	}
	istekler := []istek{
		{"/api/v1/auth/verification-codes", `{"email":"yeni@example.com"}`, nil},
		{"/api/v1/auth/login", `{"email":"omer@example.com","password":"gizlisifre123"}`, nil},
		{"/api/v1/auth/refresh", "", cookies},
		{"/api/v1/auth/logout", "", cookies},
	}

	for _, i := range istekler {
		res := ta.do(t, http.MethodPost, i.yol, i.govde, i.cookie...)
		govde := bodyOf(t, res)

		for _, alan := range []string{
			"accessToken", "refreshToken", "AccessToken", "RefreshToken",
			"expiresAt", "ExpiresAt",
		} {
			if strings.Contains(govde, alan) {
				t.Errorf("%s yanıtı %q alanını taşıyor: %s", i.yol, alan, govde)
			}
		}
		for _, j := range jetonlar {
			if j != "" && strings.Contains(govde, j) {
				t.Errorf("%s yanıtı gerçek bir jetonu gövdede taşıyor", i.yol)
			}
		}
	}
}

func TestCookieSecureFollowsConfiguration(t *testing.T) {
	// Secure çerez yalnız HTTPS üzerinden gidiyor ve geliştirme
	// http://localhost'ta koşuyor. Ayarın yapılandırmadan gelmesinin sebebi
	// bu; üretimde false olması pkg/config tarafından reddediliyor.
	ta := newAppWithSecure(t, api.Limiters{}, false)
	cookies := ta.signUp(t, "omer@example.com", "gizlisifre123")

	for _, c := range cookies {
		if c.Secure {
			t.Errorf("%s çerezi ayara rağmen Secure taşıyor", c.Name)
		}
		// HttpOnly ve SameSite ayardan BAĞIMSIZ: onlar her zaman açık.
		if !c.HttpOnly {
			t.Errorf("%s çerezi HttpOnly kaybetti", c.Name)
		}
		if c.SameSite != http.SameSiteStrictMode {
			t.Errorf("%s çerezi SameSite kaybetti", c.Name)
		}
	}
}
