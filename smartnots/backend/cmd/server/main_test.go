// Açılış kurulumunun testleri: modül kurulumu, index listesi ve
// koruma tablosu.

// Bu testler main() çağırmıyor — o süreci dinlemeye alıyor ve sinyal
// bekliyor. Bunun yerine main.go'nun KURDUĞU şeyi aynı parçalarla yeniden
// kuruyorlar: modül, koruma tablosu, index listesi.
//
// Riski bilerek alıyoruz: main.go'daki tablo değişirse bu test onu
// göremeyebilir. Alternatifi süreci alt süreç olarak çalıştırmaktı; testin
// MongoDB'ye bağımlı hâle gelmesi ve yavaşlaması pahasına. Koruma
// davranışının kendisi modules/identity/internal/api testlerinde ayrıca
// sınanıyor.

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"smartnots/modules/identity"
	"smartnots/pkg/httpserver"
)

const testJWTSecret = "test-imza-anahtari-sadece-testlerde-kullanilir"

// newTestModule, modülü BAĞLANMAMIŞ bir veritabanı tutamacıyla kurar.
//
// mongo.Connect tembel davranıyor: çağrıldığında ağa çıkmıyor, yalnız
// istemciyi kuruyor. Modül kurulumu da sorgu koşturmuyor, yalnız koleksiyon
// tutamaçları alıyor. Bu yüzden bu testler MongoDB olmadan koşabiliyor —
// sınadıkları şey kurulumun başarısı ve koruma tablosu, veri değil.
func newTestModule(t *testing.T, mod identity.Options) (*identity.Module, *fiber.App) {
	t.Helper()

	app := fiber.New()
	v1 := app.Group(httpserver.APIBasePath)

	mod.DB = offlineDatabase(t)
	mod.Router = v1
	if mod.RequestTimeout == 0 {
		mod.RequestTimeout = 2 * time.Second
	}

	// main.go'daki koruma tablosunun aynısı — SIRASI DAHİL.
	//
	// Koruma rotalardan ÖNCE kuruluyor. Bu sıra bir ayrıntı değil: Fiber
	// middleware'leri kayıt sırasına göre çalıştırıyor ve tablo modülden
	// sonra kurulursa rota handler'ı önce koşuyor, koruma hiç devreye
	// girmiyor. Uç o zaman sessizce korumasız kalıyor.
	var requireSession fiber.Handler

	v1.Use(func(c fiber.Ctx) error {
		if strings.HasPrefix(c.Path(), httpserver.APIBasePath+"/auth") {
			return c.Next()
		}
		return requireSession(c)
	})

	m, err := identity.New(mod)
	if err != nil {
		t.Fatalf("modül kurulamadı: %v", err)
	}
	requireSession = m.RequireSession

	return m, app
}

// defaultOptions, geçerli bir kurulumun ayarları.
func defaultOptions() identity.Options {
	return identity.Options{
		AccessTokenTTL:          15 * time.Minute,
		RefreshTokenTTL:         360 * time.Hour,
		VerificationCodeTTL:     10 * time.Minute,
		VerificationMaxAttempts: 5,
		VerificationMode:        identity.VerificationModeDev,
		DevCode:                 "11111",
		CookieSecure:            false,
		BcryptCost:              4,
		JWTSecret:               testJWTSecret,
	}
}

func TestModuleProvidesIndexSets(t *testing.T) {
	// Index'ler kurulmadan istek kabul edilmiyor (ADR-0016). Liste BOŞ
	// olmamalı: boş geçerse unique ve TTL kısıtları hiç kurulmaz ve aynı
	// adrese iki hesap açılabilir.
	m, _ := newTestModule(t, defaultOptions())

	if len(m.Indexes) == 0 {
		t.Fatal("modül hiç index seti vermedi")
	}

	beklenen := map[string]bool{
		"users":               false,
		"sessions":            false,
		"email_verifications": false,
	}
	total := 0
	for _, set := range m.Indexes {
		if _, ok := beklenen[set.Collection]; !ok {
			t.Errorf("beklenmeyen koleksiyon: %q", set.Collection)
			continue
		}
		beklenen[set.Collection] = true
		if len(set.Models) == 0 {
			t.Errorf("%q koleksiyonunun index listesi boş", set.Collection)
		}
		total += len(set.Models)
	}
	for name, bulundu := range beklenen {
		if !bulundu {
			t.Errorf("%q koleksiyonunun index seti yok", name)
		}
	}
	if total == 0 {
		t.Error("kurulacak index sayısı sıfır")
	}
	t.Logf("%d koleksiyon, %d index", len(m.Indexes), total)
}

func TestProtectedPrefixRequiresASession(t *testing.T) {
	// Koruma tablosundan bir uç kaçarsa o uç SESSİZCE korumasız kalır.
	// Bu test o kaçağın nöbetçisi (design → karar 1).
	_, app := newTestModule(t, defaultOptions())

	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/me", nil))
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("/api/v1/me oturumsuz %d döndü, beklenen 401", res.StatusCode)
	}
}

func TestAccountPrefixIsProtected(t *testing.T) {
	// Şifre değiştirme /auth altında DEĞİL: o önek komple serbest ve ucun
	// oraya konması, tabloya bakan bir sonraki okuyanı yanıltırdı. Bu
	// test ucun gerçekten korumalı dala düştüğünü sabitliyor.
	_, app := newTestModule(t, defaultOptions())

	r := httptest.NewRequest(http.MethodPost, "/api/v1/account/password", nil)
	res, err := app.Test(r)
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("durum %d, beklenen 401", res.StatusCode)
	}

	body := make([]byte, 256)
	n, _ := res.Body.Read(body)
	_ = res.Body.Close()
	if !strings.Contains(string(body[:n]), "auth.no_session") {
		t.Error("401 koruma tablosundan gelmiyor")
	}
}

func TestAuthPrefixIsOpen(t *testing.T) {
	// /api/v1/auth serbest: giriş yapmak için giriş yapmış olmak
	// gerekmiyor.
	_, app := newTestModule(t, defaultOptions())

	r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	res, err := app.Test(r)
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	// Yenileme jetonu yok, dolayısıyla 401 bekleniyor — ama KORUMA
	// yüzünden değil, jeton yokluğundan. Ayrımı hata kodu söylüyor.
	body := make([]byte, 256)
	n, _ := res.Body.Read(body)
	_ = res.Body.Close()
	if strings.Contains(string(body[:n]), "auth.no_session") {
		t.Error("yenileme ucu koruma tablosuna takıldı")
	}
}

func TestUnknownVerificationModeRefusesToStart(t *testing.T) {
	opts := defaultOptions()
	opts.VerificationMode = "guvercin"

	app := fiber.New()
	opts.Router = app.Group(httpserver.APIBasePath)
	opts.RequestTimeout = time.Second

	if _, err := identity.New(opts); err == nil {
		t.Error("bilinmeyen doğrulama moduyla modül kuruldu")
	}
}

func TestSMTPModeRefusesToStartWithoutItsSettings(t *testing.T) {
	// ESKİDEN bu test "henüz yazılmadı" durumunu sınıyordu. Kip yazıldı;
	// şimdi sınanan şey ayarların eksikliği.
	//
	// Sebep değişmedi: eksik ayar kodun hiç gitmemesi demek ve bu ancak
	// kullanıcı kod beklerken anlaşılırdı. Açılışta patlıyor (ADR-0037).
	opts := defaultOptions()
	opts.VerificationMode = identity.VerificationModeSMTP
	// Posta ayarları verilmedi.

	app := fiber.New()
	opts.Router = app.Group(httpserver.APIBasePath)
	opts.RequestTimeout = time.Second

	_, err := identity.New(opts)
	if err == nil {
		t.Fatal("ayarsız smtp kipiyle modül kuruldu")
	}
	if !strings.Contains(err.Error(), "posta") {
		t.Errorf("hata posta ayarlarından söz etmiyor: %v", err)
	}
}

func TestMissingJWTSecretRefusesToStart(t *testing.T) {
	// pkg/config bunu zaten yakalıyor; burası ikinci savunma hattı
	// (ADR-0027 kural 33).
	opts := defaultOptions()
	opts.JWTSecret = ""

	app := fiber.New()
	opts.Router = app.Group(httpserver.APIBasePath)
	opts.RequestTimeout = time.Second

	if _, err := identity.New(opts); err == nil {
		t.Error("imza anahtarı olmadan modül kuruldu")
	}
}

func TestDevCodeIsRequiredInDevMode(t *testing.T) {
	opts := defaultOptions()
	opts.DevCode = ""

	app := fiber.New()
	opts.Router = app.Group(httpserver.APIBasePath)
	opts.RequestTimeout = time.Second

	if _, err := identity.New(opts); err == nil {
		t.Error("kodsuz dev moduyla modül kuruldu")
	}
}

func TestMainDoesNotImportModuleInternals(t *testing.T) {
	// Go'nun internal kuralı bunu zaten engelliyor; test kuralın
	// GÖRÜNÜR olması için (ADR-0004, ADR-0026).
	raw, err := os.ReadFile(filepath.Join(".", "main.go"))
	if err != nil {
		t.Fatalf("main.go okunamadı: %v", err)
	}
	if strings.Contains(string(raw), "/internal/") {
		t.Error("main.go bir modülün internal/ ağacını import ediyor")
	}
}

func TestMainDoesNotLogTheSecret(t *testing.T) {
	// İmza anahtarı log'a yazılmaz (ADR-0027 kural 22). Kaba ama etkili
	// bir kontrol: aynı satırda hem log çağrısı hem JWTSecret geçmemeli.
	raw, err := os.ReadFile(filepath.Join(".", "main.go"))
	if err != nil {
		t.Fatalf("main.go okunamadı: %v", err)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if !strings.Contains(line, "JWTSecret") &&
			!strings.Contains(line, "MongoURI") {
			continue
		}
		if strings.Contains(line, "lg.Info") || strings.Contains(line, "lg.Error") ||
			strings.Contains(line, "zap.String") {
			t.Errorf("sır log'a yazılıyor olabilir: %s", strings.TrimSpace(line))
		}
	}
}

// offlineDatabase, ağa çıkmayan bir veritabanı tutamacı döner.
//
// mongo.Connect tembel: bağlantı ilk sorguda kuruluyor. Bu testler sorgu
// koşturmadığı için gerçek bir MongoDB gerekmiyor.
func offlineDatabase(t *testing.T) *mongo.Database {
	t.Helper()
	client, err := mongo.Connect(
		options.Client().ApplyURI("mongodb://127.0.0.1:1"))
	if err != nil {
		t.Fatalf("istemci kurulamadı: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = client.Disconnect(ctx)
	})
	return client.Database("smartnots_test")
}

func TestGuardTableActuallyRunsBeforeTheRoute(t *testing.T) {
	// BU TESTİN NÖBETÇİLİK ETTİĞİ HATA: koruma tablosu rotalardan SONRA
	// kurulursa Fiber rota handler'ını önce çalıştırıyor ve koruma hiç
	// devreye girmiyor. Uç sessizce korumasız kalıyor.
	//
	// "Oturumsuz istek 401 alıyor mu" sorusu bunu YAKALAMIYOR: koruma
	// çalışmasa bile handler'ın kendi savunması auth.no_session döndürüyor
	// ve test yeşil kalıyor — yanlış sebeple.
	//
	// Ayırt edici işaret auth.session_expired: bu kodu YALNIZCA middleware
	// üretebiliyor. Handler jetona hiç bakmıyor, dolayısıyla "süresi
	// dolmuş" diyemez. Kod geliyorsa koruma gerçekten koşmuş demektir.
	_, app := newTestModule(t, defaultOptions())

	r := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	r.AddCookie(&http.Cookie{Name: "snt_access", Value: expiredToken(t)})

	res, err := app.Test(r)
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}

	body := make([]byte, 512)
	n, _ := res.Body.Read(body)
	_ = res.Body.Close()
	answer := string(body[:n])

	if !strings.Contains(answer, "auth.session_expired") {
		t.Errorf("koruma tablosu çalışmadı — yanıt: %s", answer)
	}
}

// expiredToken, süresi çoktan dolmuş geçerli imzalı bir jeton üretir.
//
// golang-jwt burada doğrudan kullanılıyor: test, modülün jeton üreticisine
// erişemiyor (internal/) ve zaten amaç üreticiyi değil KORUMANIN KOŞTUĞUNU
// sınamak.
func expiredToken(t *testing.T) string {
	t.Helper()

	past := time.Now().Add(-time.Hour)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   "kullanici-1",
		IssuedAt:  jwt.NewNumericDate(past),
		ExpiresAt: jwt.NewNumericDate(past.Add(time.Minute)),
	})

	signed, err := token.SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatalf("jeton imzalanamadı: %v", err)
	}
	return signed
}

func TestSearchEndpointIsBehindTheGuard(t *testing.T) {
	// Arama ucu 09'da açıldı ve defterin BÜTÜN metnini okuyor: korumasız
	// kalması, bir hesabın notlarının jetonsuz aranabilmesi demek olurdu.
	//
	// Koruma listesi yok, önek kuralı var: /api/v1 altındaki her şey
	// /auth dışında jeton istiyor. Bu test o kuralın arama ucunu da
	// kapsadığının nöbetçisi.
	//
	// Ayırt edici işaret auth.session_expired: bu kodu YALNIZCA
	// middleware üretebiliyor. Handler jetona hiç bakmıyor, dolayısıyla
	// kod geliyorsa koruma gerçekten koşmuş demektir.
	_, app := newTestModule(t, defaultOptions())

	r := httptest.NewRequest(http.MethodGet,
		"/api/v1/notes/search?q=aggregate&mode=body", nil)
	r.AddCookie(&http.Cookie{Name: "snt_access", Value: expiredToken(t)})

	res, err := app.Test(r)
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}

	body := make([]byte, 512)
	n, _ := res.Body.Read(body)
	_ = res.Body.Close()
	answer := string(body[:n])

	if !strings.Contains(answer, "auth.session_expired") {
		t.Errorf("arama ucu korumanın dışında — yanıt: %s", answer)
	}
}

func TestSearchWithoutASessionIsRefused(t *testing.T) {
	_, app := newTestModule(t, defaultOptions())

	res, err := app.Test(httptest.NewRequest(http.MethodGet,
		"/api/v1/notes/search?q=aggregate&mode=body", nil))
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("arama oturumsuz %d döndü, beklenen 401", res.StatusCode)
	}
}

func TestSummaryEndpointIsBehindTheGuard(t *testing.T) {
	// Özet ucu defterin BÜTÜN kayıtlarını sayıyor. Korumasız kalsaydı
	// jetonsuz biri bir hesabın kaç notu olduğunu öğrenebilirdi — içeriği
	// değil ama büyüklüğü de bilgidir (ADR-0012).
	//
	// Ayırt edici işaret auth.session_expired: bu kodu YALNIZCA middleware
	// üretebiliyor, handler jetona hiç bakmıyor.
	_, app := newTestModule(t, defaultOptions())

	r := httptest.NewRequest(http.MethodGet, "/api/v1/notes/summary", nil)
	r.AddCookie(&http.Cookie{Name: "snt_access", Value: expiredToken(t)})

	res, err := app.Test(r)
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}

	body := make([]byte, 512)
	n, _ := res.Body.Read(body)
	_ = res.Body.Close()
	answer := string(body[:n])

	if !strings.Contains(answer, "auth.session_expired") {
		t.Errorf("özet ucu korumanın dışında — yanıt: %s", answer)
	}
}

func TestSummaryWithoutASessionIsRefused(t *testing.T) {
	_, app := newTestModule(t, defaultOptions())

	res, err := app.Test(httptest.NewRequest(http.MethodGet,
		"/api/v1/notes/summary", nil))
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("özet oturumsuz %d döndü, beklenen 401", res.StatusCode)
	}
}
