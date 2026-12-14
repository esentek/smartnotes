// api/cookie.go ve çerez davranışının testleri.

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
	harness := newApp(t, api.Limiters{})
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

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
	harness := newApp(t, api.Limiters{})
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

	var access, refresh *http.Cookie
	for _, c := range cookies {
		switch c.Path {
		case "/":
			access = c
		case api.RefreshPath:
			refresh = c
		}
	}

	if access == nil {
		t.Fatal("kök yoluna bağlı erişim çerezi yok")
	}
	if refresh == nil {
		t.Fatalf("yenileme çerezi %q yoluna bağlı değil", api.RefreshPath)
	}
	if access.Name == refresh.Name {
		t.Error("iki çerez aynı adı taşıyor")
	}
}

func TestAccessCookieExpiresBeforeTheRefreshCookie(t *testing.T) {
	// Erişim jetonu kısa ömürlü olmak ZORUNDA: iptal edilemiyor,
	// dolayısıyla çalındığında geçerli kalacağı pencere bu süre kadar
	// (ADR-0029).
	harness := newApp(t, api.Limiters{})
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

	var access, refresh *http.Cookie
	for _, c := range cookies {
		if c.Path == "/" {
			access = c
		} else {
			refresh = c
		}
	}
	if access == nil || refresh == nil {
		t.Fatal("çerezler bulunamadı")
	}
	if !access.Expires.Before(refresh.Expires) {
		t.Errorf("erişim çerezi yenilemeden sonra sönüyor: %v / %v",
			access.Expires, refresh.Expires)
	}
}

func TestLogoutClearsBothCookies(t *testing.T) {
	harness := newApp(t, api.Limiters{})
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

	res := harness.do(t, http.MethodPost, "/api/v1/auth/logout", "", cookies...)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("çıkış başarısız: %d %s", res.StatusCode, bodyOf(t, res))
	}

	cleared := res.Cookies()
	if len(cleared) < 2 {
		t.Fatalf("iki çerez boşaltılmalıydı, %d geldi", len(cleared))
	}
	for _, c := range cleared {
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
	paths := map[string]bool{}
	for _, c := range cleared {
		paths[c.Path] = true
	}
	if !paths["/"] || !paths[api.RefreshPath] {
		t.Errorf("boşaltma yolları yazarkenkiyle tutmuyor: %v", paths)
	}
}

func TestNoEndpointReturnsATokenInTheBody(t *testing.T) {
	// Jeton gövdeye düştüğü an JavaScript onu okuyabilir hâle gelir ve
	// HttpOnly çerezin bütün kazancı kaybolur (ADR-0027 kural 30).
	harness := newApp(t, api.Limiters{})
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

	// Çerezlerdeki gerçek jeton değerleri.
	var tokens []string
	for _, c := range cookies {
		tokens = append(tokens, c.Value)
	}

	type req struct {
		path   string
		body   string
		cookie []*http.Cookie
	}
	requests := []req{
		{"/api/v1/auth/verification-codes", `{"email":"yeni@example.com"}`, nil},
		{"/api/v1/auth/login", `{"email":"omer@example.com","password":"gizlisifre123"}`, nil},
		{"/api/v1/auth/refresh", "", cookies},
		{"/api/v1/auth/logout", "", cookies},
	}

	for _, i := range requests {
		res := harness.do(t, http.MethodPost, i.path, i.body, i.cookie...)
		body := bodyOf(t, res)

		for _, field := range []string{
			"accessToken", "refreshToken", "AccessToken", "RefreshToken",
			"expiresAt", "ExpiresAt",
		} {
			if strings.Contains(body, field) {
				t.Errorf("%s yanıtı %q alanını taşıyor: %s", i.path, field, body)
			}
		}
		for _, j := range tokens {
			if j != "" && strings.Contains(body, j) {
				t.Errorf("%s yanıtı gerçek bir jetonu gövdede taşıyor", i.path)
			}
		}
	}
}

func TestCookieSecureFollowsConfiguration(t *testing.T) {
	// Secure çerez yalnız HTTPS üzerinden gidiyor ve geliştirme
	// http://localhost'harness koşuyor. Ayarın yapılandırmadan gelmesinin sebebi
	// bu; üretimde false olması pkg/config tarafından reddediliyor.
	harness := newAppWithSecure(t, api.Limiters{}, false)
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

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
