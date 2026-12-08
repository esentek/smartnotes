// ROL:     DRIVING ADAPTER
//          api/middleware.go testleri.
// KALIP:   -

package api_test

import (
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"

	"smartnots/modules/identity/internal/api"
)

func TestProtectedEndpointRejectsRequestWithoutSession(t *testing.T) {
	// Korunan hiçbir uç oturum olmadan çalışmıyor (ADR-0027 kural 1).
	ta := newApp(t, api.Limiters{})

	res := ta.do(t, http.MethodGet, "/api/v1/me", "")
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("durum %d, beklenen 401", res.StatusCode)
	}
	if code := errorCode(t, res); code != "auth.no_session" {
		t.Errorf("hata kodu %q, beklenen auth.no_session", code)
	}
}

func TestExpiredAccessTokenIsReportedSeparately(t *testing.T) {
	// İstemci YALNIZ session_expired görünce yenileme deniyor. Bozuk bir
	// jeton da aynı kodu döndürseydi istemci sonsuz yenileme denemesine
	// girerdi (design → karar 13).
	ta := newApp(t, api.Limiters{})
	cookies := ta.signUp(t, "omer@example.com", "gizlisifre123")

	erisim := cookieNamed2(cookies, "/")
	if erisim == nil {
		t.Fatal("erişim çerezi bulunamadı")
	}
	ta.issuer.expire(erisim.Value)

	res := ta.do(t, http.MethodGet, "/api/v1/me", "", erisim)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("durum %d, beklenen 401", res.StatusCode)
	}
	if code := errorCode(t, res); code != "auth.session_expired" {
		t.Errorf("hata kodu %q, beklenen auth.session_expired", code)
	}
}

func TestGarbageTokenIsReportedAsNoSession(t *testing.T) {
	ta := newApp(t, api.Limiters{})

	res := ta.do(t, http.MethodGet, "/api/v1/me", "",
		&http.Cookie{Name: "snt_access", Value: "uydurma-jeton"})

	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("durum %d, beklenen 401", res.StatusCode)
	}
	if code := errorCode(t, res); code != "auth.no_session" {
		t.Errorf("hata kodu %q, beklenen auth.no_session", code)
	}
}

func TestValidSessionReachesTheHandler(t *testing.T) {
	ta := newApp(t, api.Limiters{})
	cookies := ta.signUp(t, "omer@example.com", "gizlisifre123")

	res := ta.do(t, http.MethodGet, "/api/v1/me", "", cookies...)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("durum %d, beklenen 200: %s", res.StatusCode, bodyOf(t, res))
	}

	govde := bodyOf(t, res)
	for _, beklenen := range []string{"omer@example.com", "Ömer"} {
		if !contains(govde, beklenen) {
			t.Errorf("yanıt %q taşımıyor: %s", beklenen, govde)
		}
	}
}

func TestAuthorizationHeaderIsAcceptedWithoutCookie(t *testing.T) {
	// Tarayıcı dışı istemciler için ikinci yol: masaüstü ve mobil istemci
	// çerez yönetmek zorunda kalmıyor (ADR-0029).
	ta := newApp(t, api.Limiters{})
	cookies := ta.signUp(t, "omer@example.com", "gizlisifre123")

	erisim := cookieNamed2(cookies, "/")
	if erisim == nil {
		t.Fatal("erişim çerezi bulunamadı")
	}

	r := newRequest(http.MethodGet, "/api/v1/me", "")
	r.Header.Set(fiber.HeaderAuthorization, "Bearer "+erisim.Value)

	res, err := ta.app.Test(r)
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("başlıkla gelen istek reddedildi: %d %s",
			res.StatusCode, bodyOf(t, res))
	}
}

func TestCookieWinsOverHeader(t *testing.T) {
	// SIRA ÖNEMLİ ve çerez önce geliyor. Tarayıcı çerezi kendisi ekliyor;
	// başlığı ise sayfadaki JavaScript ekleyebilir. Başlık önce okunsaydı,
	// bir HTML enjeksiyonu açığı kendi jetonunu başlığa koyup çerezdeki
	// gerçek oturumu geçersiz kılabilirdi.
	ta := newApp(t, api.Limiters{})
	birinci := ta.signUp(t, "birinci@example.com", "gizlisifre123")
	ikinci := ta.signUp(t, "ikinci@example.com", "gizlisifre123")

	birinciErisim := cookieNamed2(birinci, "/")
	ikinciErisim := cookieNamed2(ikinci, "/")
	if birinciErisim == nil || ikinciErisim == nil {
		t.Fatal("erişim çerezleri bulunamadı")
	}

	r := newRequest(http.MethodGet, "/api/v1/me", "")
	r.AddCookie(birinciErisim)
	r.Header.Set(fiber.HeaderAuthorization, "Bearer "+ikinciErisim.Value)

	res, err := ta.app.Test(r)
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("durum %d: %s", res.StatusCode, bodyOf(t, res))
	}

	govde := bodyOf(t, res)
	if !contains(govde, "birinci@example.com") {
		t.Errorf("çerezdeki jeton kullanılmadı: %s", govde)
	}
	if contains(govde, "ikinci@example.com") {
		t.Errorf("başlıktaki jeton çerezi ezdi: %s", govde)
	}
}

func TestMalformedAuthorizationHeaderIsIgnored(t *testing.T) {
	ta := newApp(t, api.Limiters{})

	for _, h := range []string{"Bearer", "Basic abc", "erisim:kullanici-1", ""} {
		r := newRequest(http.MethodGet, "/api/v1/me", "")
		if h != "" {
			r.Header.Set(fiber.HeaderAuthorization, h)
		}
		res, err := ta.app.Test(r)
		if err != nil {
			t.Fatalf("istek başarısız: %v", err)
		}
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("bozuk başlık %q kabul edildi: %d", h, res.StatusCode)
		}
	}
}

func TestAuthEndpointsAreNotProtected(t *testing.T) {
	// /api/v1/auth öneki serbest: giriş yapmak için giriş yapmış olmak
	// gerekmiyor (design → karar 1).
	ta := newApp(t, api.Limiters{})

	res := ta.do(t, http.MethodPost, "/api/v1/auth/verification-codes",
		`{"email":"omer@example.com"}`)
	if res.StatusCode == http.StatusUnauthorized {
		t.Error("kod isteme ucu oturum istedi")
	}

	res = ta.do(t, http.MethodPost, "/api/v1/auth/login",
		`{"email":"yok@example.com","password":"gizlisifre123"}`)
	if code := errorCode(t, res); code == "auth.no_session" {
		t.Error("giriş ucu oturum istedi")
	}
}

func TestRefreshAndLogoutWorkWithoutAccessToken(t *testing.T) {
	// İkisi de erişim jetonunun süresi dolmuşken çalışmak ZORUNDA
	// (design → karar 1).
	ta := newApp(t, api.Limiters{})
	cookies := ta.signUp(t, "omer@example.com", "gizlisifre123")

	yenileme := cookieNamed2(cookies, api.RefreshPath)
	if yenileme == nil {
		t.Fatal("yenileme çerezi bulunamadı")
	}

	// YALNIZ yenileme çerezi gönderiliyor; erişim çerezi yok.
	res := ta.do(t, http.MethodPost, "/api/v1/auth/refresh", "", yenileme)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erişim jetonsuz yenileme reddedildi: %d %s",
			res.StatusCode, bodyOf(t, res))
	}

	yeni := cookieNamed(res, yenileme.Name)
	if yeni == nil || yeni.Value == yenileme.Value {
		t.Error("yenileme jetonu dönmedi")
	}

	res = ta.do(t, http.MethodPost, "/api/v1/auth/logout", "", yeni)
	if res.StatusCode != http.StatusOK {
		t.Errorf("erişim jetonsuz çıkış reddedildi: %d", res.StatusCode)
	}
}
