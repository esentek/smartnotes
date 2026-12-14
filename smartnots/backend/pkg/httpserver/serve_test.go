// pkg/httpserver testleri. Fiber v3'ün Bind davranışı sürümler
// arasında değişti; bu testler gerçek HTTP isteğiyle koşuyor, yoksa
// bir sürüm yükseltmesi uçları sessizce bozabilir (design.md → risk).

package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"smartnots/pkg/apperr"
)

const testTimeout = 2 * time.Second

// --- Test yardımcıları ---

// echoRequest, bind edilen bütün alanları geri yansıtan istek tipi.
type echoRequest struct {
	TitleAlias    string `json:"baslik"`
	Query         string `query:"q"`
	ID            string `uri:"id"`
	Authorization string `header:"Authorization"`
}

type echoResponse struct {
	TitleAlias    string `json:"baslik"`
	Query         string `json:"sorgu"`
	ID            string `json:"id"`
	Authorization string `json:"yetki"`
}

// echoHandler, inbound port'u karşılayan bir use case taklidi. httpserver'ı
// IMPORT ETMİYOR olmasına dikkat: aynı imzaya sahip olduğu için örtük
// karşılıyor (ADR-0007). Burada aynı pakette olduğu için import yok.
type echoHandler struct{}

func (echoHandler) Handle(_ context.Context, r *echoRequest) (*echoResponse, error) {
	return &echoResponse{
		TitleAlias:    r.TitleAlias,
		Query:         r.Query,
		ID:            r.ID,
		Authorization: r.Authorization,
	}, nil
}

// failingHandler, verilen hatayı döndüren handler.
type failingHandler struct{ err error }

func (h failingHandler) Handle(context.Context, *echoRequest) (*echoResponse, error) {
	return nil, h.err
}

// panickingHandler, kasten panikler.
type panickingHandler struct{}

func (panickingHandler) Handle(context.Context, *echoRequest) (*echoResponse, error) {
	panic("kasten panik")
}

// blockingHandler, context'in süresi dolana kadar bekler.
type blockingHandler struct{}

func (blockingHandler) Handle(ctx context.Context, _ *echoRequest) (*echoResponse, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func newTestServer(t *testing.T) *Server {
	t.Helper()
	return New(Options{Log: zap.NewNop(), Version: "0.3.0"})
}

func doRequest(t *testing.T, app *fiber.App, r *http.Request) (*http.Response, []byte) {
	t.Helper()
	res, err := app.Test(r)
	if err != nil {
		t.Fatalf("doRequest başarısız: %v", err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("yanıt gövdesi okunamadı: %v", err)
	}
	return res, body
}

// --- Bind testleri ---

func TestServeBindsFromFourSources(t *testing.T) {
	srv := newTestServer(t)
	srv.app.Post("/yanki/:id", Serve[echoRequest, echoResponse](
		echoHandler{}, fiber.StatusOK, testTimeout))

	r := httptest.NewRequest(http.MethodPost, "/yanki/abc123?q=ara",
		strings.NewReader(`{"baslik":"Aggregate nedir"}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer jeton")

	res, body := doRequest(t, srv.app, r)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("durum = %d, beklenen 200 (%s)", res.StatusCode, body)
	}

	var y echoResponse
	if err := json.Unmarshal(body, &y); err != nil {
		t.Fatalf("yanıt çözülemedi: %v (%s)", err, body)
	}

	if y.TitleAlias != "Aggregate nedir" {
		t.Errorf("gövde bind edilmedi: Baslik = %q", y.TitleAlias)
	}
	if y.Query != "ara" {
		t.Errorf("sorgu dizisi bind edilmedi: Sorgu = %q", y.Query)
	}
	if y.ID != "abc123" {
		t.Errorf("yol parametresi bind edilmedi: ID = %q", y.ID)
	}
	if y.Authorization != "Bearer jeton" {
		t.Errorf("başlık bind edilmedi: Yetki = %q", y.Authorization)
	}
}

func TestServeAcceptsBodylessGET(t *testing.T) {
	// Fiber v3'te gövdesiz bir GET isteğinde Bind().Body() hata döndürebiliyor.
	// Bu kontrol olmadan her okuma ucu 400 dönerdi.
	srv := newTestServer(t)
	srv.app.Get("/yanki/:id", Serve[echoRequest, echoResponse](
		echoHandler{}, fiber.StatusOK, testTimeout))

	r := httptest.NewRequest(http.MethodGet, "/yanki/xyz", nil)

	res, body := doRequest(t, srv.app, r)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("durum = %d, beklenen 200 (%s)", res.StatusCode, body)
	}

	var y echoResponse
	_ = json.Unmarshal(body, &y)
	if y.ID != "xyz" {
		t.Errorf("gövdesiz istekte yol parametresi kayboldu: ID = %q", y.ID)
	}
}

func TestServeReturns400ForMalformedBody(t *testing.T) {
	srv := newTestServer(t)
	srv.app.Post("/yanki/:id", Serve[echoRequest, echoResponse](
		echoHandler{}, fiber.StatusOK, testTimeout))

	r := httptest.NewRequest(http.MethodPost, "/yanki/abc",
		strings.NewReader(`{bu gecerli json degil`))
	r.Header.Set("Content-Type", "application/json")

	res, body := doRequest(t, srv.app, r)
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("durum = %d, beklenen 400 (%s)", res.StatusCode, body)
	}
	if !strings.Contains(string(body), "request.invalid_body") {
		t.Errorf("hata kodu yanıtta yok: %s", body)
	}
}

// --- Başarı kodu testleri ---

func TestServeReturnsJSONWith201(t *testing.T) {
	srv := newTestServer(t)
	srv.app.Post("/yanki/:id", Serve[echoRequest, echoResponse](
		echoHandler{}, fiber.StatusCreated, testTimeout))

	r := httptest.NewRequest(http.MethodPost, "/yanki/abc", nil)

	res, body := doRequest(t, srv.app, r)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("durum = %d, beklenen 201", res.StatusCode)
	}
	if len(body) == 0 {
		t.Error("201 yanıtı gövdesiz döndü")
	}
}

func TestServeReturnsNoBodyWith204(t *testing.T) {
	srv := newTestServer(t)
	srv.app.Delete("/yanki/:id", Serve[echoRequest, echoResponse](
		echoHandler{}, fiber.StatusNoContent, testTimeout))

	r := httptest.NewRequest(http.MethodDelete, "/yanki/abc", nil)

	res, body := doRequest(t, srv.app, r)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("durum = %d, beklenen 204", res.StatusCode)
	}
	if len(body) != 0 {
		t.Errorf("204 yanıtı gövde taşıyor: %s", body)
	}
}

// --- Hata eşlemesi ---

func TestKindIsMappedToHTTPStatus(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
		code string
	}{
		{"invalid", apperr.Invalid("x.invalid", "geçersiz"), 400, "x.invalid"},
		{"unauthorized", apperr.Unauthorized("x.unauth", "giriş yok"), 401, "x.unauth"},
		{"forbidden", apperr.Forbidden("x.forbidden", "yasak"), 403, "x.forbidden"},
		{"not found", apperr.NotFound("x.not_found", "bulunamadı"), 404, "x.not_found"},
		{"conflict", apperr.Conflict("x.conflict", "çelişki"), 409, "x.conflict"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := newTestServer(t)
			srv.app.Get("/x/:id", Serve[echoRequest, echoResponse](
				failingHandler{err: c.err}, fiber.StatusOK, testTimeout))

			res, body := doRequest(t, srv.app,
				httptest.NewRequest(http.MethodGet, "/x/1", nil))

			if res.StatusCode != c.want {
				t.Errorf("durum = %d, beklenen %d (%s)", res.StatusCode, c.want, body)
			}

			var m map[string]string
			if err := json.Unmarshal(body, &m); err != nil {
				t.Fatalf("yanıt çözülemedi: %v (%s)", err, body)
			}
			if m["code"] != c.code {
				t.Errorf("code = %q, beklenen %q", m["code"], c.code)
			}
			if m["message"] == "" {
				t.Error("message alanı boş")
			}
		})
	}
}

func TestUnexpectedErrorReturns500WithoutLeakingInternals(t *testing.T) {
	srv := newTestServer(t)
	secret := errors.New("mongo: kullanici=admin sifre=s3cret adresinde hata")
	srv.app.Get("/x/:id", Serve[echoRequest, echoResponse](
		failingHandler{err: secret}, fiber.StatusOK, testTimeout))

	res, body := doRequest(t, srv.app,
		httptest.NewRequest(http.MethodGet, "/x/1", nil))

	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("durum = %d, beklenen 500 (%s)", res.StatusCode, body)
	}
	// İç ayrıntı istemciye sızmamalı (ADR-0027 kural 25).
	if strings.Contains(string(body), "s3cret") ||
		strings.Contains(string(body), "mongo") {
		t.Errorf("iç ayrıntı yanıta sızdı: %s", body)
	}
	if !strings.Contains(string(body), "internal.unexpected") {
		t.Errorf("tek tip 500 kodu dönmedi: %s", body)
	}
}

func TestApperrWithUnknownKindAlsoReturns500(t *testing.T) {
	srv := newTestServer(t)
	srv.app.Get("/x/:id", Serve[echoRequest, echoResponse](
		failingHandler{err: apperr.Unknown(errors.New("patladı"))},
		fiber.StatusOK, testTimeout))

	res, _ := doRequest(t, srv.app,
		httptest.NewRequest(http.MethodGet, "/x/1", nil))

	if res.StatusCode != http.StatusInternalServerError {
		t.Errorf("durum = %d, beklenen 500", res.StatusCode)
	}
}

// --- Panik koruması ---

func TestPanickingHandlerReturns500AndServerStaysUp(t *testing.T) {
	srv := newTestServer(t)
	srv.app.Get("/panik/:id", Serve[echoRequest, echoResponse](
		panickingHandler{}, fiber.StatusOK, testTimeout))
	srv.app.Get("/saglam/:id", Serve[echoRequest, echoResponse](
		echoHandler{}, fiber.StatusOK, testTimeout))

	res, _ := doRequest(t, srv.app,
		httptest.NewRequest(http.MethodGet, "/panik/1", nil))
	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("panik sonrası durum = %d, beklenen 500", res.StatusCode)
	}

	// Asıl kanıt: panikten SONRA gelen istek hâlâ çalışıyor.
	res2, _ := doRequest(t, srv.app,
		httptest.NewRequest(http.MethodGet, "/saglam/2", nil))
	if res2.StatusCode != http.StatusOK {
		t.Errorf("panikten sonra sunucu çalışmıyor: durum = %d", res2.StatusCode)
	}
}

// --- Zaman aşımı ---

func TestServeLimitsRequestDuration(t *testing.T) {
	srv := newTestServer(t)
	srv.app.Get("/bekle/:id", Serve[echoRequest, echoResponse](
		blockingHandler{}, fiber.StatusOK, 50*time.Millisecond))

	start := time.Now()
	res, _ := doRequest(t, srv.app,
		httptest.NewRequest(http.MethodGet, "/bekle/1", nil))
	elapsed := time.Since(start)

	// Handler context iptal olana kadar bekliyor; süre sınırı çalışmıyorsa
	// test zaman aşımına uğrardı.
	if elapsed > time.Second {
		t.Errorf("doRequest %v sürdü, süre sınırı çalışmıyor", elapsed)
	}
	if res.StatusCode != http.StatusInternalServerError {
		t.Errorf("durum = %d, beklenen 500 (context iptali apperr değil)",
			res.StatusCode)
	}
}

// --- Sağlık uçları ---

func TestLiveIgnoresDatabaseAndReturns200(t *testing.T) {
	// Ready kontrolü HER ZAMAN hata döndürüyor; live buna bakmamalı.
	srv := New(Options{
		Log:     zap.NewNop(),
		Version: "0.3.0",
		Ready:   func(fiber.Ctx) error { return errors.New("veritabanı yok") },
	})

	res, body := doRequest(t, srv.app,
		httptest.NewRequest(http.MethodGet, "/health/live", nil))

	if res.StatusCode != http.StatusOK {
		t.Fatalf("durum = %d, beklenen 200", res.StatusCode)
	}

	var m map[string]string
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("yanıt çözülemedi: %v (%s)", err, body)
	}
	if m["version"] != "0.3.0" {
		t.Errorf("version = %q, beklenen 0.3.0", m["version"])
	}
	if m["status"] != "ayakta" {
		t.Errorf("status = %q", m["status"])
	}
}

func TestReadyReturns200WhenReady(t *testing.T) {
	srv := New(Options{
		Log:     zap.NewNop(),
		Version: "0.3.0",
		Ready:   func(fiber.Ctx) error { return nil },
	})

	res, body := doRequest(t, srv.app,
		httptest.NewRequest(http.MethodGet, "/health/ready", nil))

	if res.StatusCode != http.StatusOK {
		t.Fatalf("durum = %d, beklenen 200 (%s)", res.StatusCode, body)
	}
}

func TestReadyReturns503WhenNotReady(t *testing.T) {
	srv := New(Options{
		Log:     zap.NewNop(),
		Version: "0.3.0",
		Ready: func(fiber.Ctx) error {
			return errors.New("mongodb: erişilemiyor (sifre=s3cret)")
		},
	})

	res, body := doRequest(t, srv.app,
		httptest.NewRequest(http.MethodGet, "/health/ready", nil))

	if res.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("durum = %d, beklenen 503 (%s)", res.StatusCode, body)
	}
	// Hata metni yanıta girmemeli.
	if strings.Contains(string(body), "s3cret") {
		t.Errorf("iç ayrıntı sağlık yanıtına sızdı: %s", body)
	}
}

func TestHealthEndpointsRequireNoAuth(t *testing.T) {
	srv := newTestServer(t)

	for _, path := range []string{"/health/live", "/health/ready"} {
		res, _ := doRequest(t, srv.app,
			httptest.NewRequest(http.MethodGet, path, nil))
		if res.StatusCode == http.StatusUnauthorized {
			t.Errorf("%s kimlik istedi", path)
		}
	}
}

func TestHealthEndpointsLiveOutsideAPIGroup(t *testing.T) {
	// Sağlık uçları istemci sözleşmesinin sürümlenen parçası değil (ADR-0016).
	srv := newTestServer(t)

	res, _ := doRequest(t, srv.app,
		httptest.NewRequest(http.MethodGet, APIBasePath+"/health/live", nil))
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("sağlık ucu %s altında da yanıt verdi: durum = %d",
			APIBasePath, res.StatusCode)
	}
}

func TestAPIGroupIsUnderVersionedPath(t *testing.T) {
	srv := newTestServer(t)
	srv.API().Get("/deneme", func(c fiber.Ctx) error {
		return c.SendString("tamam")
	})

	res, _ := doRequest(t, srv.app,
		httptest.NewRequest(http.MethodGet, "/api/v1/deneme", nil))
	if res.StatusCode != http.StatusOK {
		t.Errorf("durum = %d, beklenen 200", res.StatusCode)
	}
}
