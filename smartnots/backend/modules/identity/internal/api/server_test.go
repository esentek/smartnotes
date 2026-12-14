// api/server.go testleri: uç sözleşmesi, yerleşim kuralları ve
// hız sınırı.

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
	harness := newApp(t, api.Limiters{})

	endpoints := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/api/v1/auth/verification-codes", `{"email":"omer@example.com"}`},
		{http.MethodPost, "/api/v1/auth/register", `{"displayName":"Ömer","email":"omer@example.com","password":"gizlisifre123","code":"11111"}`},
		{http.MethodPost, "/api/v1/auth/login", `{"email":"omer@example.com","password":"gizlisifre123"}`},
		{http.MethodPost, "/api/v1/auth/refresh", ""},
		{http.MethodPost, "/api/v1/auth/logout", ""},

		// ŞİFREMİ UNUTTUM: ikisi de oturum istemiyor.
		{http.MethodPost, "/api/v1/auth/password-reset-codes",
			`{"email":"omer@example.com"}`},
		{http.MethodPost, "/api/v1/auth/password-reset",
			`{"email":"omer@example.com","code":"11111","password":"gizlisifre123"}`},
	}

	for _, u := range endpoints {
		res := harness.do(t, u.method, u.path, u.body)
		if res.StatusCode == http.StatusNotFound {
			t.Errorf("%s %s bulunamadı", u.method, u.path)
		}
		if res.StatusCode == http.StatusMethodNotAllowed {
			t.Errorf("%s %s yöntemi kabul etmiyor", u.method, u.path)
		}
	}
}

func TestRegisterAndLoginReturnTheUserInTheBody(t *testing.T) {
	harness := newApp(t, api.Limiters{})
	harness.signUp(t, "omer@example.com", "gizlisifre123")

	res := harness.do(t, http.MethodPost, "/api/v1/auth/login",
		`{"email":"omer@example.com","password":"gizlisifre123"}`)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("giriş başarısız: %d %s", res.StatusCode, bodyOf(t, res))
	}

	body := bodyOf(t, res)
	// İstemci kim olduğunu buradan öğreniyor.
	if !contains(body, "omer@example.com") || !contains(body, `"user"`) {
		t.Errorf("yanıt kullanıcı bilgisi taşımıyor: %s", body)
	}
}

func TestVerificationCodeEndpointReturnsTheDevCode(t *testing.T) {
	// Geliştirme modunda kullanıcıya hangi kodu gireceği bildiriliyor;
	// e-posta gitmiyor (ADR-0030).
	harness := newApp(t, api.Limiters{})

	res := harness.do(t, http.MethodPost, "/api/v1/auth/verification-codes",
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
	harness := newApp(t, api.Limiters{})
	first := harness.signUp(t, "birinci@example.com", "gizlisifre123")

	refresh := cookieNamed2(first, api.RefreshPath)
	if refresh == nil {
		t.Fatal("yenileme çerezi bulunamadı")
	}

	// Gövdede başka bir jeton; çerezde gerçek jeton.
	res := harness.do(t, http.MethodPost, "/api/v1/auth/refresh",
		`{"refreshToken":"uydurma-jeton"}`, refresh)

	if res.StatusCode != http.StatusOK {
		t.Fatalf("gövde çerezi ezdi: %d %s", res.StatusCode, bodyOf(t, res))
	}
	if !contains(bodyOf(t, res), "birinci@example.com") {
		t.Error("yenileme çerezdeki jetonla yapılmadı")
	}
}

func TestRefreshWithoutCookieIsRejected(t *testing.T) {
	harness := newApp(t, api.Limiters{})

	res := harness.do(t, http.MethodPost, "/api/v1/auth/refresh", "")
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("durum %d, beklenen 401", res.StatusCode)
	}
	if code := errorCode(t, res); code != "auth.refresh_invalid" {
		t.Errorf("hata kodu %q, beklenen auth.refresh_invalid", code)
	}
}

func TestReusedRefreshTokenDropsEverySession(t *testing.T) {
	harness := newApp(t, api.Limiters{})
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

	refresh := cookieNamed2(cookies, api.RefreshPath)
	if refresh == nil {
		t.Fatal("yenileme çerezi bulunamadı")
	}

	if res := harness.do(t, http.MethodPost, "/api/v1/auth/refresh", "", refresh); res.StatusCode != http.StatusOK {
		t.Fatalf("ilk yenileme: %d", res.StatusCode)
	}

	res := harness.do(t, http.MethodPost, "/api/v1/auth/refresh", "", refresh)
	if code := errorCode(t, res); code != "auth.refresh_reused" {
		t.Errorf("hata kodu %q, beklenen auth.refresh_reused", code)
	}
	if harness.sessions.count() != 0 {
		t.Errorf("oturumlar düşmedi: %d kaldı", harness.sessions.count())
	}
}

func TestRateLimitIsAppliedToCodeRequests(t *testing.T) {
	// Sınır olmasaydı altı haneli bir kod kaba kuvvetle bulunabilir, ve
	// özüt maliyeti işlemciyi doldurabilirdi (ADR-0027 kural 39).
	harness := newApp(t, api.Limiters{
		CodeRequests: api.LimitPair{ByEmail: alwaysDeny{}},
	})

	res := harness.do(t, http.MethodPost, "/api/v1/auth/verification-codes",
		`{"email":"omer@example.com"}`)
	if code := errorCode(t, res); code != "auth.rate_limited" {
		t.Errorf("hata kodu %q, beklenen auth.rate_limited", code)
	}
}

func TestRateLimitIsAppliedToLogins(t *testing.T) {
	harness := newApp(t, api.Limiters{
		Logins: api.LimitPair{ByAddr: alwaysDeny{}},
	})

	res := harness.do(t, http.MethodPost, "/api/v1/auth/login",
		`{"email":"omer@example.com","password":"gizlisifre123"}`)
	if code := errorCode(t, res); code != "auth.rate_limited" {
		t.Errorf("hata kodu %q, beklenen auth.rate_limited", code)
	}
}

func TestRateLimitDoesNotTouchOtherEndpoints(t *testing.T) {
	// Sınır yalnız giriş ve kod isteme uçlarında; kayıt ve yenileme
	// etkilenmiyor.
	harness := newApp(t, api.Limiters{
		Logins:       api.LimitPair{ByAddr: alwaysDeny{}},
		CodeRequests: api.LimitPair{ByAddr: alwaysDeny{}},
	})

	res := harness.do(t, http.MethodPost, "/api/v1/auth/refresh", "")
	if code := errorCode(t, res); code == "auth.rate_limited" {
		t.Error("yenileme ucu hız sınırına takıldı")
	}
}

func TestNoHandlerOrServiceFileExists(t *testing.T) {
	// ADR-0008: api/handler.go ve service.go YAZILMAZ. Tekrar eden
	// controller kodu yok; her uç Serve ya da onu saran tek kabuk üzerinden
	// bağlanıyor.
	for _, forbidden := range []string{"handler.go", "service.go"} {
		if _, err := os.Stat(filepath.Join(".", forbidden)); err == nil {
			t.Errorf("%s yazılmış (ADR-0008)", forbidden)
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

// sharedSteps, adlandırma kuralının DIŞINDA kalan dosyalar.
//
// ÖLÇÜT: dosya bir use case değil, birden çok handler'ın paylaştığı bir
// adım. Her birinin kendi başlığı bunu söylüyor.
//
// Liste ELLE tutuluyor ve bu bilinçli: buraya bir satır eklemek bir karar
// olmalı. Kural "handler olmayan her dosya serbest"e çevrilseydi, yanlışlıkla
// yanlış adlandırılmış gerçek bir handler da sessizce geçerdi.
var sharedSteps = map[string]bool{
	// Oturum başlatma: kayıt ve giriş akışlarının ortak son adımı.
	"session_start.go": true,

	// Doğrulama kodunu harcama: kayıt ve şifre sıfırlama akışlarının
	// ortak adımı. Kopyalansaydı deneme sınırı gibi güvenlik kuralları
	// iki yerde ayrı ayrı yaşardı (ADR-0030).
	"code_consumer.go": true,
}

func TestHandlerFilesFollowTheNamingRule(t *testing.T) {
	// Dosya <use_case>_handler.go, struct <UseCase>Handler, yapıcı
	// New<UseCase>Handler (ADR-0008).
	for _, dir := range []string{"../application/command", "../application/query"} {
		logins, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("%s okunamadı: %v", dir, err)
		}
		for _, g := range logins {
			name := g.Name()
			if g.IsDir() || !strings.HasSuffix(name, ".go") ||
				strings.HasSuffix(name, "_test.go") {
				continue
			}
			if sharedSteps[name] {
				continue
			}
			if !strings.HasSuffix(name, "_handler.go") {
				t.Errorf("%s/%s adlandırma kuralına uymuyor (ADR-0008)", dir, name)
			}
		}
	}
}

// --- Şifre değiştirme ---

func TestPasswordChangeEndpointRequiresASession(t *testing.T) {
	// Uç /auth ALTINDA DEĞİL: koruma tablosu /api/v1/auth önekini komple
	// serbest bırakıyor, /account öneki ise varsayılan korumalı dala
	// düşüyor. Oturumsuz istek 401 alıyor.
	harness := newApp(t, api.Limiters{})

	res := harness.do(t, http.MethodPost, "/api/v1/account/password",
		`{"currentPassword":"gizlisifre123","newPassword":"yenisifre456"}`)

	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("durum %d, beklenen 401: %s", res.StatusCode, bodyOf(t, res))
	}
	if code := errorCode(t, res); code != "auth.no_session" {
		t.Errorf("hata kodu %q, beklenen auth.no_session", code)
	}
}

func TestPasswordChangeWritesFreshCookies(t *testing.T) {
	// İşlem BÜTÜN oturumları siliyor ve isteği yapan tarayıcı için
	// yenisini açıyor. Yeni jetonlar çereze yazılmazsa kullanıcı kendi
	// işleminden sonra dışarı düşerdi.
	harness := newApp(t, api.Limiters{})
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

	res := harness.do(t, http.MethodPost, "/api/v1/account/password",
		`{"currentPassword":"gizlisifre123","newPassword":"yenisifre456"}`,
		cookies...)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("durum %d, beklenen 200: %s", res.StatusCode, bodyOf(t, res))
	}

	newAccess := cookieNamed(res, "snt_access")
	if newAccess == nil || newAccess.Value == "" {
		t.Fatal("yanıt yeni erişim çerezi yazmıyor")
	}
	newRefresh := cookieNamed(res, "snt_refresh")
	if newRefresh == nil || newRefresh.Value == "" {
		t.Fatal("yanıt yeni yenileme çerezi yazmıyor")
	}

	// Eski YENİLEME jetonundan farklı: oturum gerçekten yenilendi. Erişim
	// jetonu karşılaştırılmıyor çünkü buradaki sahte üretici kullanıcı
	// başına hep aynı dizgeyi dönüyor; gerçek üreticinin çıktısı
	// infrastructure/token_issuer_test.go'nun konusu.
	previous := cookieNamed2(cookies, api.RefreshPath)
	if previous == nil {
		t.Fatal("kayıt yenileme çerezi yazmamış")
	}
	if previous.Value == newRefresh.Value {
		t.Error("yenileme jetonu değişmemiş: eski oturum sürüyor")
	}
}

func TestPasswordChangeDoesNotLeakTokensIntoTheBody(t *testing.T) {
	// Jeton YALNIZ HttpOnly çerezle gidiyor. Gövdeye düşseydi sayfadaki
	// JavaScript onu okuyabilir hâle gelirdi (ADR-0027 kural 30).
	harness := newApp(t, api.Limiters{})
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

	res := harness.do(t, http.MethodPost, "/api/v1/account/password",
		`{"currentPassword":"gizlisifre123","newPassword":"yenisifre456"}`,
		cookies...)

	body := bodyOf(t, res)
	for _, forbidden := range []string{"accessToken", "refreshToken", "AccessToken"} {
		if strings.Contains(body, forbidden) {
			t.Errorf("gövde %q taşıyor: %s", forbidden, body)
		}
	}
}

func TestWrongCurrentPasswordDoesNotLookLikeADeadSession(t *testing.T) {
	// 401 DÖNMEMELİ. İstemci her 401'i "oturum söndü" sayıyor: önce
	// sessizce yenilemeyi deniyor, olmazsa kullanıcıyı giriş ekranına
	// atıyor (frontend api/client.js). Bu hata oturumla ilgili değil —
	// oturum açık ve geçerli, yanlış olan gövdedeki bir alan.
	//
	// 401 dönseydi kullanıcı mevcut şifresini bir kez yanlış yazdığında
	// uygulamadan ATILIRDI.
	harness := newApp(t, api.Limiters{})
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

	res := harness.do(t, http.MethodPost, "/api/v1/account/password",
		`{"currentPassword":"yanlissifre1","newPassword":"yenisifre456"}`,
		cookies...)

	if res.StatusCode == http.StatusUnauthorized {
		t.Fatal("yanlış mevcut şifre 401 döndü: istemci kullanıcıyı atar")
	}
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("durum %d, beklenen 400: %s", res.StatusCode, bodyOf(t, res))
	}
	if code := errorCode(t, res); code != "auth.current_password_invalid" {
		t.Errorf("hata kodu %q", code)
	}
}

func TestDisplayNameEndpointRequiresASession(t *testing.T) {
	harness := newApp(t, api.Limiters{})

	res := harness.do(t, http.MethodPatch, "/api/v1/account/display-name",
		`{"displayName":"Ömer Yıldız"}`)

	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("durum %d, beklenen 401: %s", res.StatusCode, bodyOf(t, res))
	}
	if code := errorCode(t, res); code != "auth.no_session" {
		t.Errorf("hata kodu %q", code)
	}
}

func TestDisplayNameEndpointReturnsTheUpdatedUser(t *testing.T) {
	// Yanıt GÜNCEL kullanıcıyı harnessşıyor: istemci kendi yazdığını değil,
	// sunucunun döndüğünü ekrana koyuyor.
	harness := newApp(t, api.Limiters{})
	cookies := harness.signUp(t, "omer@example.com", "gizlisifre123")

	res := harness.do(t, http.MethodPatch, "/api/v1/account/display-name",
		`{"displayName":"  Ömer Yıldız  "}`, cookies...)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("durum %d: %s", res.StatusCode, bodyOf(t, res))
	}

	body := bodyOf(t, res)
	if !strings.Contains(body, `"displayName":"Ömer Yıldız"`) {
		t.Errorf("yanıt normalize edilmiş adı taşımıyor: %s", body)
	}
	// Şifre özütü yanıta GİRMİYOR (ADR-0027 kural 8).
	if strings.Contains(body, "passwordHash") || strings.Contains(body, "ozut") {
		t.Errorf("yanıt şifre özütü taşıyor: %s", body)
	}
}
