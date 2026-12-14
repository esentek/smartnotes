// api/middleware.go testleri.

package api_test

import (
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"

	"smartnots/modules/identity/internal/api"
)

func TestProtectedEndpointRejectsRequestWithoutSession(t *testing.T) {
	// Korunan hiçbir uç oturum olmadan çalışmıyor (ADR-0027 kural 1).
	harness := newApp(t, api.Limiters{})

	res := harness.do(t, http.MethodGet, "/api/v1/me", "")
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
	harness := newApp(t, api.Limiters{})
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

	access := cookieNamed2(cookies, "/")
	if access == nil {
		t.Fatal("erişim çerezi bulunamadı")
	}
	harness.issuer.expire(access.Value)

	res := harness.do(t, http.MethodGet, "/api/v1/me", "", access)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("durum %d, beklenen 401", res.StatusCode)
	}
	if code := errorCode(t, res); code != "auth.session_expired" {
		t.Errorf("hata kodu %q, beklenen auth.session_expired", code)
	}
}

func TestGarbageTokenIsReportedAsNoSession(t *testing.T) {
	harness := newApp(t, api.Limiters{})

	res := harness.do(t, http.MethodGet, "/api/v1/me", "",
		&http.Cookie{Name: "snt_access", Value: "uydurma-jeton"})

	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("durum %d, beklenen 401", res.StatusCode)
	}
	if code := errorCode(t, res); code != "auth.no_session" {
		t.Errorf("hata kodu %q, beklenen auth.no_session", code)
	}
}

func TestValidSessionReachesTheHandler(t *testing.T) {
	harness := newApp(t, api.Limiters{})
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

	res := harness.do(t, http.MethodGet, "/api/v1/me", "", cookies...)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("durum %d, beklenen 200: %s", res.StatusCode, bodyOf(t, res))
	}

	body := bodyOf(t, res)
	for _, expected := range []string{"omer@example.com", "Ömer"} {
		if !contains(body, expected) {
			t.Errorf("yanıt %q taşımıyor: %s", expected, body)
		}
	}
}

func TestAuthorizationHeaderIsAcceptedWithoutCookie(t *testing.T) {
	// Tarayıcı dışı istemciler için ikinci yol: masaüstü ve mobil istemci
	// çerez yönetmek zorunda kalmıyor (ADR-0029).
	harness := newApp(t, api.Limiters{})
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

	access := cookieNamed2(cookies, "/")
	if access == nil {
		t.Fatal("erişim çerezi bulunamadı")
	}

	r := newRequest(http.MethodGet, "/api/v1/me", "")
	r.Header.Set(fiber.HeaderAuthorization, "Bearer "+access.Value)

	res, err := harness.app.Test(r)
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
	harness := newApp(t, api.Limiters{})
	first := harness.signUp(t, "birinci@example.com", "gizlisifre123")
	second := harness.signUp(t, "ikinci@example.com", "gizlisifre123")

	firstAccess := cookieNamed2(first, "/")
	secondAccess := cookieNamed2(second, "/")
	if firstAccess == nil || secondAccess == nil {
		t.Fatal("erişim çerezleri bulunamadı")
	}

	r := newRequest(http.MethodGet, "/api/v1/me", "")
	r.AddCookie(firstAccess)
	r.Header.Set(fiber.HeaderAuthorization, "Bearer "+secondAccess.Value)

	res, err := harness.app.Test(r)
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("durum %d: %s", res.StatusCode, bodyOf(t, res))
	}

	body := bodyOf(t, res)
	if !contains(body, "birinci@example.com") {
		t.Errorf("çerezdeki jeton kullanılmadı: %s", body)
	}
	if contains(body, "ikinci@example.com") {
		t.Errorf("başlıktaki jeton çerezi ezdi: %s", body)
	}
}

func TestMalformedAuthorizationHeaderIsIgnored(t *testing.T) {
	harness := newApp(t, api.Limiters{})

	for _, h := range []string{"Bearer", "Basic abc", "erisim:kullanici-1", ""} {
		r := newRequest(http.MethodGet, "/api/v1/me", "")
		if h != "" {
			r.Header.Set(fiber.HeaderAuthorization, h)
		}
		res, err := harness.app.Test(r)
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
	harness := newApp(t, api.Limiters{})

	res := harness.do(t, http.MethodPost, "/api/v1/auth/verification-codes",
		`{"email":"omer@example.com"}`)
	if res.StatusCode == http.StatusUnauthorized {
		t.Error("kod isteme ucu oturum istedi")
	}

	res = harness.do(t, http.MethodPost, "/api/v1/auth/login",
		`{"email":"yok@example.com","password":"gizlisifre123"}`)
	if code := errorCode(t, res); code == "auth.no_session" {
		t.Error("giriş ucu oturum istedi")
	}
}

func TestRefreshAndLogoutWorkWithoutAccessToken(t *testing.T) {
	// İkisi de erişim jetonunun süresi dolmuşken çalışmak ZORUNDA
	// (design → karar 1).
	harness := newApp(t, api.Limiters{})
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

	refresh := cookieNamed2(cookies, api.RefreshPath)
	if refresh == nil {
		t.Fatal("yenileme çerezi bulunamadı")
	}

	// YALNIZ yenileme çerezi gönderiliyor; erişim çerezi yok.
	res := harness.do(t, http.MethodPost, "/api/v1/auth/refresh", "", refresh)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erişim jetonsuz yenileme reddedildi: %d %s",
			res.StatusCode, bodyOf(t, res))
	}

	updated := cookieNamed(res, refresh.Name)
	if updated == nil || updated.Value == refresh.Value {
		t.Error("yenileme jetonu dönmedi")
	}

	res = harness.do(t, http.MethodPost, "/api/v1/auth/logout", "", updated)
	if res.StatusCode != http.StatusOK {
		t.Errorf("erişim jetonsuz çıkış reddedildi: %d", res.StatusCode)
	}
}
