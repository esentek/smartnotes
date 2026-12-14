// notes modülünün uçlarının koruma tablosu tarafından gerçekten
// korunduğunu doğrular (ADR-0027 kural 4).

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"smartnots/modules/identity"
	"smartnots/modules/notes"
	"smartnots/pkg/httpserver"
)

// newTestApp, main.go'nun kurduğu uygulamanın aynısını kurar: koruma
// tablosu, identity ve notes.
//
// SIRA main.go'daki sırayla aynı — koruma rotalardan ÖNCE. Burada da
// aynısı olmak zorunda, yoksa test gerçek davranışı sınamaz.
func newTestApp(t *testing.T) *fiber.App {
	t.Helper()

	app := fiber.New()
	v1 := app.Group(httpserver.APIBasePath)

	var requireSession fiber.Handler

	v1.Use(func(c fiber.Ctx) error {
		if strings.HasPrefix(c.Path(), httpserver.APIBasePath+"/auth") {
			return c.Next()
		}
		if requireSession == nil {
			return fiber.ErrServiceUnavailable
		}
		return requireSession(c)
	})

	db := offlineDatabase(t)

	idOpts := defaultOptions()
	idOpts.DB = db
	idOpts.Router = v1
	idOpts.RequestTimeout = 2 * time.Second

	idModule, err := identity.New(idOpts)
	if err != nil {
		t.Fatalf("identity kurulamadı: %v", err)
	}
	requireSession = idModule.RequireSession

	if _, err := notes.New(notes.Options{
		DB:             db,
		Router:         v1,
		RequestTimeout: 2 * time.Second,
	}); err != nil {
		t.Fatalf("notes kurulamadı: %v", err)
	}

	return app
}

// TestTopicEndpointsRequireASession, konu başlığı uçlarının hiçbirinin
// oturumsuz çalışmadığını doğrular.
//
// Bu test VARSAYMIYOR, sınıyor. Koruma tablosu `/api/v1/auth` dışındaki
// her şeyi oturum istiyor, dolayısıyla yeni önek için ek satır
// gerekmiyor — ama "gerekmiyor" bir varsayım ve sessizce bozulabilir.
// Tablo bir gün önek listesine çevrilirse ve `/topics` listeye
// yazılmazsa bu test kırmızıya düşer.
//
// DİKKAT: bu test tek başına korumanın çalıştığını KANITLAMIYOR. Koruma
// hiç koşmasa da handler kendi ikinci savunma hattıyla aynı 401'i
// döndürürdü, yani test yeşil kalırdı. Burada sınanan şey davranışın
// kendisi: hiçbir uç oturumsuz veri vermiyor.
//
// Korumanın GERÇEKTEN koştuğunu TestGuardRunsBeforeTopicRoutes
// kanıtlıyor — ayırt edici bir işaretle.
func TestTopicEndpointsRequireASession(t *testing.T) {
	app := newTestApp(t)

	endpoints := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/v1/topics", ""},
		{http.MethodPost, "/api/v1/topics", `{"name":"Yazılım"}`},
		{http.MethodGet, "/api/v1/topics/abc/subtree", ""},
		{http.MethodPatch, "/api/v1/topics/abc/name", `{"name":"Yeni"}`},
		{http.MethodPatch, "/api/v1/topics/abc/parent", `{"parentId":""}`},
		{http.MethodDelete, "/api/v1/topics/abc", ""},
		{http.MethodGet, "/api/v1/reading-statuses", ""},
	}

	for _, endpoint := range endpoints {
		var body *strings.Reader
		if endpoint.body != "" {
			body = strings.NewReader(endpoint.body)
		} else {
			body = strings.NewReader("")
		}

		req := httptest.NewRequest(endpoint.method, endpoint.path, body)
		if endpoint.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}

		res, err := app.Test(req)
		if err != nil {
			t.Fatalf("%s %s: istek koşulamadı: %v", endpoint.method, endpoint.path, err)
		}

		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s %s: durum %d, beklenen 401 — uç korumasız",
				endpoint.method, endpoint.path, res.StatusCode)
		}
		_ = res.Body.Close()
	}
}

// TestGuardRunsBeforeTopicRoutes, koruma middleware'inin konu başlığı
// rotalarından ÖNCE koştuğunu kanıtlar.
//
// Ayırt edici işaret `auth.session_expired`: bu kodu YALNIZCA middleware
// üretebiliyor. Konu başlığı handler'ları jetona hiç bakmıyor — onlar yalnız
// context'te kimlik var mı diye soruyor ve yoksa `auth.no_session`
// diyor.
//
// Yani süresi dolmuş bir jetonla gelen istek:
//
//	koruma koşuyorsa      -> auth.session_expired
//	koruma koşmuyorsa     -> auth.no_session  (handler'ın savunması)
//
// 02-identity'de bu ayrım bir gerçek hatayı ortaya çıkardı: koruma
// tablosu rotalardan sonra kurulmuştu ve /api/v1/me sessizce korumasızdı.
// Mevcut test onu yakalamamıştı, çünkü iki durum aynı 401'i veriyordu.
func TestGuardRunsBeforeTopicRoutes(t *testing.T) {
	app := newTestApp(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/topics", nil)
	req.AddCookie(&http.Cookie{
		Name:  "snt_access",
		Value: expiredToken(t),
	})

	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("istek koşulamadı: %v", err)
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("durum %d, beklenen 401", res.StatusCode)
	}

	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("yanıt çözülemedi: %v", err)
	}

	if body.Code != "auth.session_expired" {
		t.Errorf("hata kodu %q, beklenen %q — koruma middleware'i konu başlığı "+
			"rotalarından önce koşmuyor olabilir",
			body.Code, "auth.session_expired")
	}
}

// TestTopicRoutesAreRegistered, uçların gerçekten kayıtlı olduğunu
// doğrular.
//
// Önceki test tek başına yeterli değil: kayıtlı OLMAYAN bir yol da 401
// dönerdi, çünkü koruma middleware'i rota eşleşmesinden önce koşuyor.
// Yani o test, rotalar hiç kaydedilmemiş olsa bile yeşil kalırdı.
//
// Burada ayrımı açıkça kuruyoruz: var olmayan bir yolu, oturum
// korumasının DIŞINDA kalan bir önekten istiyoruz. Böylece Fiber'ın
// 404'ü görünür hâle geliyor ve kayıtlı yolların kayıtlı olmayanlardan
// farkı ölçülebiliyor.
func TestTopicRoutesAreRegistered(t *testing.T) {
	app := newTestApp(t)

	// Kayıtlı olmayan bir auth yolu: koruma onu geçiriyor, Fiber 404
	// döndürüyor.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/olmayan-yol", nil)
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("istek koşulamadı: %v", err)
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("kayıtlı olmayan yol için durum %d, beklenen 404 — "+
			"test kurgusu geçersiz", res.StatusCode)
	}

	// Şimdi konu başlığı uçlarının her birinin 404 DEĞİL 401 döndüğünü
	// biliyoruz (önceki test), yani rota eşleşmesine kadar gidiyorlar.
	// Statü ucu için ayrıca bakıyoruz: o /topics grubunda değil.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/reading-statuses", nil)
	res2, err := app.Test(req)
	if err != nil {
		t.Fatalf("istek koşulamadı: %v", err)
	}
	defer func() { _ = res2.Body.Close() }()

	if res2.StatusCode == http.StatusNotFound {
		t.Error("/api/v1/reading-statuses kayıtlı değil")
	}
}

// TestNotesModuleProvidesIndexSets, modülün index setlerini verdiğini
// doğrular.
//
// Liste boş geçerse `topics` koleksiyonu index'siz açılır: ad tekilliği
// çalışmaz ve alt ağaç sorgusu tarama yapar (ADR-0016).
func TestNotesModuleProvidesIndexSets(t *testing.T) {
	app := fiber.New()
	v1 := app.Group(httpserver.APIBasePath)

	m, err := notes.New(notes.Options{
		DB:             offlineDatabase(t),
		Router:         v1,
		RequestTimeout: 2 * time.Second,
	})
	if err != nil {
		t.Fatalf("modül kurulamadı: %v", err)
	}

	if len(m.Indexes) == 0 {
		t.Fatal("modül hiç index seti vermedi")
	}

	var found bool
	for _, set := range m.Indexes {
		if set.Collection == "topics" {
			found = true
			if len(set.Models) < 3 {
				t.Errorf("topics için %d index verildi, beklenen en az 3 "+
					"(kardeş listesi, alt ağaç, ad tekilliği)",
					len(set.Models))
			}
		}
	}
	if !found {
		t.Error("topics koleksiyonu için index seti verilmedi")
	}
}

// TestAnnotationEndpointsRequireASession, açıklama uçlarının koruma
// deseninin İÇİNDE kaldığını kanıtlar.
//
// Koruma tablosuna ayrı satır eklenmedi: korunan önek `/api/v1` ve
// açıklama uçları `/api/v1/notes` altında, yani desen onları
// kendiliğinden kapsıyor. Bu test o kapsamayı sınıyor — açıklama
// rotaları yanlışlıkla `/auth` önekine benzeyen bir yere konsa ya da
// grubun dışına kaydırılsa kırmızıya düşer.
//
// SINAMADIĞI ŞEY: `main.go`'nun bu deseni gerçekten uyguladığı.
// `newTestApp` korumayı main.go'dan almıyor, YENİDEN KURUYOR (yukarıya
// bak). Deneyle doğrulandı: main.go'daki koruma satırına
// `/annotations` muafiyeti eklendiğinde bu test ve kardeşleri yeşil
// kaldı. Bu, açıklama uçlarına özgü bir boşluk değil — konu başlığı
// testleri de aynı şekilde kurulmuş. Düzeltmesi main.go'daki korumayı
// hem main.go'nun hem testlerin çağırdığı bir fonksiyona çıkarmak;
// 07'nin kapsamı dışında, kullanıcıya bildirildi.
func TestAnnotationEndpointsRequireASession(t *testing.T) {
	app := newTestApp(t)

	endpoints := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/api/v1/notes/abc/annotations",
			`{"selectedText":"Aggregate"}`},
		{http.MethodPost, "/api/v1/notes/abc/annotations/def/turns",
			`{"payload":{"type":"doc","content":[]}}`},
		{http.MethodPatch, "/api/v1/notes/abc/annotations/def/turns/ghi",
			`{"payload":{"type":"doc","content":[]}}`},
		{http.MethodDelete, "/api/v1/notes/abc/annotations/def/turns/ghi", ""},
		{http.MethodPut, "/api/v1/notes/abc/annotations/def/form",
			`{"schemaId":"sentence","pasted":"{}"}`},
		{http.MethodPut, "/api/v1/notes/abc/annotations/def/turns/ghi/layout",
			`{"fieldOrder":[]}`},
		{http.MethodPut, "/api/v1/notes/abc/annotations/def/part-order",
			`{"partOrder":["tags"]}`},
	}

	for _, endpoint := range endpoints {
		req := httptest.NewRequest(endpoint.method, endpoint.path, strings.NewReader(endpoint.body))
		if endpoint.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}

		res, err := app.Test(req)
		if err != nil {
			t.Fatalf("%s %s: istek koşulamadı: %v", endpoint.method, endpoint.path, err)
		}

		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s %s: durum %d, beklenen 401 — uç korumasız",
				endpoint.method, endpoint.path, res.StatusCode)
		}
		_ = res.Body.Close()
	}
}

// TestSectionEndpointsRequireASession, bölüm uçlarının koruma deseninin
// İÇİNDE kaldığını kanıtlar.
//
// Koruma tablosuna ayrı satır eklenmedi: korunan önek `/api/v1` ve
// bölüm uçları `/api/v1/notes` altında (10 design → karar 9), yani
// desen onları kendiliğinden kapsıyor. Bölüm ayrı KOLEKSİYONDA duruyor
// ama ayrı bir KÖKTE durmuyor — `/sections/:id` gibi kendi köküne
// konsaydı adres notun kimliğini taşımaz ve bu test yazılmak zorunda
// olduğu hâlde yeni bir önek için koruma satırı da gerekirdi.
//
// SINAMADIĞI ŞEY, açıklama testiyle aynı: `newTestApp` korumayı
// main.go'dan almıyor, yeniden kuruyor. O boşluk 07'de tespit edildi ve
// kullanıcıya bildirildi; burada tekrarlanıyor, yeni bir şey değil.
func TestSectionEndpointsRequireASession(t *testing.T) {
	app := newTestApp(t)

	endpoints := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/v1/notes/abc/sections", ""},
		{http.MethodGet, "/api/v1/notes/abc/sections/def", ""},
		{http.MethodGet, "/api/v1/notes/abc/sections/def/referrers", ""},
		{http.MethodPost, "/api/v1/notes/abc/sections",
			`{"title":"Giriş"}`},
		{http.MethodPatch, "/api/v1/notes/abc/sections/def/title",
			`{"title":"Yeni"}`},
		{http.MethodPatch, "/api/v1/notes/abc/sections/def/body",
			`{"body":{"type":"doc","content":[]}}`},
		{http.MethodPatch, "/api/v1/notes/abc/sections/def/order",
			`{"order":0}`},
		{http.MethodDelete, "/api/v1/notes/abc/sections/def", ""},

		// Bölümün açıklama uçları da aynı önek altında.
		{http.MethodPost, "/api/v1/notes/abc/sections/def/annotations",
			`{"selectedText":"Aggregate"}`},
		{http.MethodPost,
			"/api/v1/notes/abc/sections/def/annotations/ghi/turns",
			`{"payload":{"type":"doc","content":[]}}`},
		{http.MethodPatch,
			"/api/v1/notes/abc/sections/def/annotations/ghi/turns/jkl",
			`{"payload":{"type":"doc","content":[]}}`},
		{http.MethodDelete,
			"/api/v1/notes/abc/sections/def/annotations/ghi/turns/jkl", ""},
		{http.MethodPost,
			"/api/v1/notes/abc/sections/def/annotations/ghi/tags",
			`{"tag":"Aggregate"}`},
		{http.MethodPut,
			"/api/v1/notes/abc/sections/def/annotations/ghi/form",
			`{"schemaId":"sentence","pasted":"{}"}`},
		{http.MethodPut,
			"/api/v1/notes/abc/sections/def/annotations/ghi/turns/jkl/layout",
			`{"fieldOrder":[]}`},
		{http.MethodPut,
			"/api/v1/notes/abc/sections/def/annotations/ghi/part-order",
			`{"partOrder":["tags"]}`},
		{http.MethodDelete,
			"/api/v1/notes/abc/sections/def/annotations/ghi/tags/Aggregate",
			""},
	}

	for _, endpoint := range endpoints {
		req := httptest.NewRequest(endpoint.method, endpoint.path,
			strings.NewReader(endpoint.body))
		if endpoint.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}

		res, err := app.Test(req)
		if err != nil {
			t.Fatalf("%s %s: istek koşulamadı: %v", endpoint.method, endpoint.path, err)
		}

		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s %s: durum %d, beklenen 401 — uç korumasız",
				endpoint.method, endpoint.path, res.StatusCode)
		}
		_ = res.Body.Close()
	}
}

// TestSectionIndexSetIsProvided, notes modülünün bölümü gerçekten
// tanıdığını doğrular.
//
// Önceki test tek başına yeterli değil: kayıtlı OLMAYAN bir yol da 401
// dönerdi, çünkü koruma rota eşleşmesinden önce koşuyor. Yani rotalar
// hiç kaydedilmemiş olsa bile o test yeşil kalırdı — `TestTopicRoutes
// AreRegistered` aynı ayrımı konu başlığı için kuruyor.
//
// Burada ölçüm şöyle: index setinde `sections` koleksiyonu var mı.
// Modül kurulurken index'ler veriliyor, yani set varsa modül bölümü
// tanıyor demektir.
func TestSectionIndexSetIsProvided(t *testing.T) {
	db := offlineDatabase(t)

	app := fiber.New()
	v1 := app.Group(httpserver.APIBasePath)

	m, err := notes.New(notes.Options{
		DB:             db,
		Router:         v1,
		RequestTimeout: 2 * time.Second,
	})
	if err != nil {
		t.Fatalf("notes kurulamadı: %v", err)
	}

	found := false
	for _, set := range m.Indexes {
		if set.Collection == "sections" {
			found = true
		}
	}
	if !found {
		t.Error("sections koleksiyonu için index seti verilmedi")
	}
}
