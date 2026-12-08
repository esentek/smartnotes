// ROL:     DRIVING ADAPTER
//          api/server.go testleri: uç sözleşmesi, yerleşim kuralları ve
//          hız sınırı.
// KALIP:   -

package api_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smartnots/modules/identity/internal/api"
)

func TestEndpointsAreReachableAtTheAgreedPaths(t *testing.T) {
	// Yollar ADR-0022'nin sözleşmesi; değişirlerse istemci kırılır.
	ta := newApp(t, api.Limiters{})

	uclar := []struct {
		yontem string
		yol    string
		govde  string
	}{
		{http.MethodPost, "/api/v1/auth/verification-codes", `{"email":"omer@example.com"}`},
		{http.MethodPost, "/api/v1/auth/register", `{"displayName":"Ömer","email":"omer@example.com","password":"gizlisifre123","code":"11111"}`},
		{http.MethodPost, "/api/v1/auth/login", `{"email":"omer@example.com","password":"gizlisifre123"}`},
		{http.MethodPost, "/api/v1/auth/refresh", ""},
		{http.MethodPost, "/api/v1/auth/logout", ""},
	}

	for _, u := range uclar {
		res := ta.do(t, u.yontem, u.yol, u.govde)
		if res.StatusCode == http.StatusNotFound {
			t.Errorf("%s %s bulunamadı", u.yontem, u.yol)
		}
		if res.StatusCode == http.StatusMethodNotAllowed {
			t.Errorf("%s %s yöntemi kabul etmiyor", u.yontem, u.yol)
		}
	}
}

func TestRegisterAndLoginReturnTheUserInTheBody(t *testing.T) {
	ta := newApp(t, api.Limiters{})
	ta.signUp(t, "omer@example.com", "gizlisifre123")

	res := ta.do(t, http.MethodPost, "/api/v1/auth/login",
		`{"email":"omer@example.com","password":"gizlisifre123"}`)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("giriş başarısız: %d %s", res.StatusCode, bodyOf(t, res))
	}

	govde := bodyOf(t, res)
	// İstemci kim olduğunu buradan öğreniyor.
	if !contains(govde, "omer@example.com") || !contains(govde, `"user"`) {
		t.Errorf("yanıt kullanıcı bilgisi taşımıyor: %s", govde)
	}
}

func TestVerificationCodeEndpointReturnsTheDevCode(t *testing.T) {
	// Geliştirme modunda kullanıcıya hangi kodu gireceği bildiriliyor;
	// e-posta gitmiyor (ADR-0030).
	ta := newApp(t, api.Limiters{})

	res := ta.do(t, http.MethodPost, "/api/v1/auth/verification-codes",
		`{"email":"omer@example.com"}`)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("durum %d: %s", res.StatusCode, bodyOf(t, res))
	}
	if !contains(bodyOf(t, res), testDevCode) {
		t.Error("dev modda kod yanıtta bildirilmedi")
	}
}

func TestBodyCannotOverrideTheRefreshCookie(t *testing.T) {
	// Gövdeden gelen bir değer çerezi EZEMEZ. Ezebilseydi SameSite
	// korumasının anlamı kalmazdı: başka bir siteden gönderilen istek
	// gövdeye jeton koyarak oturum açabilirdi.
	ta := newApp(t, api.Limiters{})
	birinci := ta.signUp(t, "birinci@example.com", "gizlisifre123")

	yenileme := cookieNamed2(birinci, api.RefreshPath)
	if yenileme == nil {
		t.Fatal("yenileme çerezi bulunamadı")
	}

	// Gövdede başka bir jeton; çerezde gerçek jeton.
	res := ta.do(t, http.MethodPost, "/api/v1/auth/refresh",
		`{"refreshToken":"uydurma-jeton"}`, yenileme)

	if res.StatusCode != http.StatusOK {
		t.Fatalf("gövde çerezi ezdi: %d %s", res.StatusCode, bodyOf(t, res))
	}
	if !contains(bodyOf(t, res), "birinci@example.com") {
		t.Error("yenileme çerezdeki jetonla yapılmadı")
	}
}

func TestRefreshWithoutCookieIsRejected(t *testing.T) {
	ta := newApp(t, api.Limiters{})

	res := ta.do(t, http.MethodPost, "/api/v1/auth/refresh", "")
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("durum %d, beklenen 401", res.StatusCode)
	}
	if code := errorCode(t, res); code != "auth.refresh_invalid" {
		t.Errorf("hata kodu %q, beklenen auth.refresh_invalid", code)
	}
}

func TestReusedRefreshTokenDropsEverySession(t *testing.T) {
	ta := newApp(t, api.Limiters{})
	cookies := ta.signUp(t, "omer@example.com", "gizlisifre123")

	yenileme := cookieNamed2(cookies, api.RefreshPath)
	if yenileme == nil {
		t.Fatal("yenileme çerezi bulunamadı")
	}

	if res := ta.do(t, http.MethodPost, "/api/v1/auth/refresh", "", yenileme); res.StatusCode != http.StatusOK {
		t.Fatalf("ilk yenileme: %d", res.StatusCode)
	}

	res := ta.do(t, http.MethodPost, "/api/v1/auth/refresh", "", yenileme)
	if code := errorCode(t, res); code != "auth.refresh_reused" {
		t.Errorf("hata kodu %q, beklenen auth.refresh_reused", code)
	}
	if ta.sessions.count() != 0 {
		t.Errorf("oturumlar düşmedi: %d kaldı", ta.sessions.count())
	}
}

func TestRateLimitIsAppliedToCodeRequests(t *testing.T) {
	// Sınır olmasaydı altı haneli bir kod kaba kuvvetle bulunabilir, ve
	// özüt maliyeti işlemciyi doldurabilirdi (ADR-0027 kural 39).
	ta := newApp(t, api.Limiters{
		CodeRequests: api.LimitPair{ByEmail: alwaysDeny{}},
	})

	res := ta.do(t, http.MethodPost, "/api/v1/auth/verification-codes",
		`{"email":"omer@example.com"}`)
	if code := errorCode(t, res); code != "auth.rate_limited" {
		t.Errorf("hata kodu %q, beklenen auth.rate_limited", code)
	}
}

func TestRateLimitIsAppliedToLogins(t *testing.T) {
	ta := newApp(t, api.Limiters{
		Logins: api.LimitPair{ByAddr: alwaysDeny{}},
	})

	res := ta.do(t, http.MethodPost, "/api/v1/auth/login",
		`{"email":"omer@example.com","password":"gizlisifre123"}`)
	if code := errorCode(t, res); code != "auth.rate_limited" {
		t.Errorf("hata kodu %q, beklenen auth.rate_limited", code)
	}
}

func TestRateLimitDoesNotTouchOtherEndpoints(t *testing.T) {
	// Sınır yalnız giriş ve kod isteme uçlarında; kayıt ve yenileme
	// etkilenmiyor.
	ta := newApp(t, api.Limiters{
		Logins:       api.LimitPair{ByAddr: alwaysDeny{}},
		CodeRequests: api.LimitPair{ByAddr: alwaysDeny{}},
	})

	res := ta.do(t, http.MethodPost, "/api/v1/auth/refresh", "")
	if code := errorCode(t, res); code == "auth.rate_limited" {
		t.Error("yenileme ucu hız sınırına takıldı")
	}
}

func TestNoHandlerOrServiceFileExists(t *testing.T) {
	// ADR-0008: api/handler.go ve service.go YAZILMAZ. Tekrar eden
	// controller kodu yok; her uç Serve ya da onu saran tek kabuk üzerinden
	// bağlanıyor.
	for _, yasak := range []string{"handler.go", "service.go"} {
		if _, err := os.Stat(filepath.Join(".", yasak)); err == nil {
			t.Errorf("%s yazılmış (ADR-0008)", yasak)
		}
	}

	// application/ ağacında da service.go olmamalı.
	for _, dir := range []string{
		"../application", "../application/command", "../application/query",
	} {
		if _, err := os.Stat(filepath.Join(dir, "service.go")); err == nil {
			t.Errorf("%s/service.go yazılmış (ADR-0008)", dir)
		}
	}
}

func TestHandlerFilesFollowTheNamingRule(t *testing.T) {
	// Dosya <use_case>_handler.go, struct <UseCase>Handler, yapıcı
	// New<UseCase>Handler (ADR-0008).
	for _, dir := range []string{"../application/command", "../application/query"} {
		girisler, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("%s okunamadı: %v", dir, err)
		}
		for _, g := range girisler {
			ad := g.Name()
			if g.IsDir() || !strings.HasSuffix(ad, ".go") ||
				strings.HasSuffix(ad, "_test.go") {
				continue
			}
			// session_start.go bir use case değil, paylaşılan adım;
			// dosyanın kendi başlığı bunu söylüyor.
			if ad == "session_start.go" {
				continue
			}
			if !strings.HasSuffix(ad, "_handler.go") {
				t.Errorf("%s/%s adlandırma kuralına uymuyor (ADR-0008)", dir, ad)
			}
		}
	}
}
