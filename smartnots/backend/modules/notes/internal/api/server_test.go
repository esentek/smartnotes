// ROL:     DRIVING ADAPTER
//          Rota tablosunun testleri: hangi uç hangi durum kodunu
//          döndürüyor ve hata kodu gövdede okunabiliyor mu.
// KALIP:   Test Double (Fake)

package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"smartnots/modules/notes/internal/api"
	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/application/query"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/authctx"
	"smartnots/pkg/httpserver"
)

const kullanici = "kullanici-1"

// fakeTopics, rota testlerinin bellek içi deposu.
//
// Gerçek MongoDB burada gerekmiyor: sınanan şey durum kodları ve hata
// gövdesi, veri davranışı değil. Veri davranışının testleri
// infrastructure/ altında gerçek veritabanına karşı koşuyor (ADR-0019).
type fakeTopics struct {
	rows  map[string]domain.Topic
	sayac int
}

func newFakeTopics() *fakeTopics {
	return &fakeTopics{rows: map[string]domain.Topic{}}
}

func (f *fakeTopics) Create(
	_ context.Context, h domain.Topic,
) (string, error) {
	f.sayac++
	id := fmt.Sprintf("h%d", f.sayac)
	h.ID = id
	f.rows[id] = h
	return id, nil
}

func (f *fakeTopics) FindByID(
	_ context.Context, userID, id string,
) (domain.Topic, error) {
	row, ok := f.rows[id]
	if !ok || row.UserID != userID {
		return domain.Topic{}, application.ErrTopicNotFound()
	}
	return row, nil
}

func (f *fakeTopics) ListByUser(
	_ context.Context, userID string,
) ([]domain.Topic, error) {
	out := []domain.Topic{}
	for _, row := range f.rows {
		if row.UserID == userID {
			out = append(out, row)
		}
	}
	return out, nil
}

func (f *fakeTopics) Subtree(
	ctx context.Context, userID, id string,
) ([]domain.Topic, error) {
	row, err := f.FindByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	return []domain.Topic{row}, nil
}

func (f *fakeTopics) Rename(
	_ context.Context, userID, id, name string,
) error {
	row, ok := f.rows[id]
	if !ok || row.UserID != userID {
		return application.ErrTopicNotFound()
	}
	row.Name = name
	f.rows[id] = row
	return nil
}

func (f *fakeTopics) Move(
	_ context.Context,
	userID string,
	moved domain.Topic,
	newParentID string,
	newPath []string,
) error {
	row, ok := f.rows[moved.ID]
	if !ok || row.UserID != userID {
		return application.ErrTopicNotFound()
	}
	row.ParentID = newParentID
	row.Path = newPath
	f.rows[moved.ID] = row
	return nil
}

func (f *fakeTopics) Delete(_ context.Context, userID, id string) error {
	row, ok := f.rows[id]
	if !ok || row.UserID != userID {
		return application.ErrTopicNotFound()
	}
	delete(f.rows, id)
	return nil
}

func (f *fakeTopics) CountChildren(
	_ context.Context, userID, parentID string,
) (int, error) {
	n := 0
	for _, row := range f.rows {
		if row.UserID == userID && row.ParentID == parentID {
			n++
		}
	}
	return n, nil
}

// fakeNotes, not sayacı.
type fakeNotes struct{ sayilar map[string]int }

func (f *fakeNotes) CountByTopic(
	_ context.Context, userID, topicID string,
) (int, error) {
	return f.sayilar[userID+"/"+topicID], nil
}

// uygulama, rota tablosu kurulmuş bir Fiber uygulaması döner.
//
// Kimliği context'e koyan basit bir middleware var: gerçek akışta bunu
// identity modülü yapıyor, ama bu test onun davranışını değil rota
// tablosunu sınıyor.
func uygulama(t *testing.T) (*fiber.App, *fakeTopics, *fakeNotes) {
	t.Helper()

	topics := newFakeTopics()
	notes := &fakeNotes{sayilar: map[string]int{}}

	app := fiber.New()
	v1 := app.Group(httpserver.APIBasePath)

	v1.Use(func(c fiber.Ctx) error {
		c.SetContext(authctx.WithUserID(c.Context(), kullanici))
		return c.Next()
	})

	api.Register(v1, api.Options{
		Handlers: api.Handlers{
			Commands: api.Commands{
				CreateTopic: command.NewCreateTopicHandler(topics),
				RenameTopic: command.NewRenameTopicHandler(topics),
				MoveTopic:   command.NewMoveTopicHandler(topics),
				DeleteTopic: command.NewDeleteTopicHandler(topics, notes),
			},
			Queries: api.Queries{
				ListTopics:          query.NewListTopicsHandler(topics),
				GetSubtree:          query.NewGetSubtreeHandler(topics),
				ListReadingStatuses: query.NewListReadingStatusesHandler(),
			},
		},
		RequestTimeout: 2 * time.Second,
	})

	return app, topics, notes
}

// istek, verilen uca istek atar ve yanıtı döner.
func istek(
	t *testing.T, app *fiber.App, method, path, body string,
) (int, map[string]any) {
	t.Helper()

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = res.Body.Close() }()

	out := map[string]any{}
	if res.StatusCode != http.StatusNoContent {
		_ = json.NewDecoder(res.Body).Decode(&out)
	}
	return res.StatusCode, out
}

// TestCreateReturns201, konu başlığı oluşturmanın 201 döndürdüğünü doğrular.
//
// 201 Created: yeni bir kaynak doğuyor ve yanıt onun kimliğini taşıyor.
// 200 dönülse istemci kaynağın oluşup oluşmadığını koddan anlayamazdı.
func TestCreateReturns201(t *testing.T) {
	app, _, _ := uygulama(t)

	code, body := istek(t, app, http.MethodPost, "/api/v1/topics",
		`{"name":"Yazılım"}`)

	if code != http.StatusCreated {
		t.Errorf("durum %d, beklenen 201", code)
	}
	if body["id"] == "" || body["id"] == nil {
		t.Errorf("yanıt kimlik taşımıyor: %v", body)
	}
	if body["name"] != "Yazılım" {
		t.Errorf("ad %v", body["name"])
	}
}

// TestDeleteReturns204, silmenin 204 döndürdüğünü ve gövde yazmadığını
// doğrular.
func TestDeleteReturns204(t *testing.T) {
	app, topics, _ := uygulama(t)

	id, _ := topics.Create(context.Background(), domain.Topic{
		UserID: kullanici, Name: "Yazılım", Path: []string{},
	})

	code, _ := istek(t, app, http.MethodDelete, "/api/v1/topics/"+id, "")
	if code != http.StatusNoContent {
		t.Errorf("durum %d, beklenen 204", code)
	}
}

// TestReadEndpointsReturn200, okuma uçlarının 200 döndürdüğünü doğrular.
func TestReadEndpointsReturn200(t *testing.T) {
	app, topics, _ := uygulama(t)

	id, _ := topics.Create(context.Background(), domain.Topic{
		UserID: kullanici, Name: "Yazılım", Path: []string{},
	})

	cases := []struct{ path string }{
		{"/api/v1/topics"},
		{"/api/v1/topics/" + id + "/subtree"},
		{"/api/v1/reading-statuses"},
	}

	for _, c := range cases {
		code, _ := istek(t, app, http.MethodGet, c.path, "")
		if code != http.StatusOK {
			t.Errorf("%s: durum %d, beklenen 200", c.path, code)
		}
	}
}

// TestPatchEndpointsReturn200, yeniden adlandırma ve taşımanın 200
// döndürdüğünü ve güncellenmiş kaydı taşıdığını doğrular.
func TestPatchEndpointsReturn200(t *testing.T) {
	app, topics, _ := uygulama(t)
	ctx := context.Background()

	yazilim, _ := topics.Create(ctx, domain.Topic{
		UserID: kullanici, Name: "Yazılım", Path: []string{},
	})
	mimari, _ := topics.Create(ctx, domain.Topic{
		UserID: kullanici, ParentID: yazilim, Name: "Mimari",
		Path: []string{yazilim},
	})

	code, body := istek(t, app, http.MethodPatch,
		"/api/v1/topics/"+mimari+"/name", `{"name":"Yazılım Mimarisi"}`)
	if code != http.StatusOK {
		t.Errorf("adlandırma durumu %d, beklenen 200", code)
	}
	if body["name"] != "Yazılım Mimarisi" {
		t.Errorf("yanıttaki ad %v", body["name"])
	}

	code, body = istek(t, app, http.MethodPatch,
		"/api/v1/topics/"+mimari+"/parent", `{"parentId":""}`)
	if code != http.StatusOK {
		t.Errorf("taşıma durumu %d, beklenen 200", code)
	}
	if body["parentId"] != "" {
		t.Errorf("yanıttaki üst başlık %v", body["parentId"])
	}
}

// TestErrorCodesAreReadableInTheBody, hata kodlarının gövdede okunabilir
// olduğunu doğrular.
//
// İstemci koda göre davranıyor: aynı adın alınmış olması ile derinlik
// sınırı farklı mesajlar gerektiriyor. Kod gövdeye yazılmazsa istemci
// yalnız durum kodunu görür ve kullanıcıya ne olduğunu söyleyemez
// (ADR-0014).
func TestErrorCodesAreReadableInTheBody(t *testing.T) {
	app, topics, notes := uygulama(t)
	ctx := context.Background()

	yazilim, _ := topics.Create(ctx, domain.Topic{
		UserID: kullanici, Name: "Yazılım", Path: []string{},
	})
	topics.Create(ctx, domain.Topic{
		UserID: kullanici, ParentID: yazilim, Name: "Mimari",
		Path: []string{yazilim},
	})
	notes.sayilar[kullanici+"/"+yazilim] = 0

	cases := []struct {
		name   string
		method string
		path   string
		body   string
		status int
		code   string
	}{
		{
			"geçersiz ad", http.MethodPost, "/api/v1/topics",
			`{"name":"   "}`, http.StatusBadRequest, "topic.name_invalid",
		},
		{
			"olmayan üst başlık", http.MethodPost, "/api/v1/topics",
			`{"name":"Test","parentId":"olmayan"}`,
			http.StatusNotFound, "topic.parent_not_found",
		},
		{
			"olmayan konu başlığı", http.MethodGet,
			"/api/v1/topics/olmayan/subtree", "",
			http.StatusNotFound, "topic.not_found",
		},
		{
			"dolu konu başlığı", http.MethodDelete, "/api/v1/topics/" + yazilim, "",
			http.StatusConflict, "topic.not_empty",
		},
		{
			"döngü", http.MethodPatch,
			"/api/v1/topics/" + yazilim + "/parent",
			`{"parentId":"` + yazilim + `"}`,
			http.StatusBadRequest, "topic.cycle",
		},
	}

	for _, c := range cases {
		code, body := istek(t, app, c.method, c.path, c.body)

		if code != c.status {
			t.Errorf("%s: durum %d, beklenen %d", c.name, code, c.status)
		}
		if body["code"] != c.code {
			t.Errorf("%s: hata kodu %v, beklenen %q", c.name, body["code"], c.code)
		}
		if body["message"] == nil || body["message"] == "" {
			t.Errorf("%s: kullanıcıya dönen mesaj boş", c.name)
		}
	}
}

// TestPathParameterBeatsTheBody, yol parametresinin gövdeden gelen aynı
// adlı alanı ezdiğini doğrular.
//
// Serve'ün bind sırası gövde -> sorgu -> yol. Ters olsaydı istemci
// gövdeye başka bir `id` yazıp adresteki konu başlığı yerine onu
// adlandırabilirdi.
func TestPathParameterBeatsTheBody(t *testing.T) {
	app, topics, _ := uygulama(t)
	ctx := context.Background()

	hedef, _ := topics.Create(ctx, domain.Topic{
		UserID: kullanici, Name: "Hedef", Path: []string{},
	})
	kurban, _ := topics.Create(ctx, domain.Topic{
		UserID: kullanici, Name: "Kurban", Path: []string{},
	})

	// Gövdeye kurbanın kimliğini yazıyoruz; adres hedefi gösteriyor.
	code, _ := istek(t, app, http.MethodPatch,
		"/api/v1/topics/"+hedef+"/name",
		`{"id":"`+kurban+`","name":"Değişti"}`)
	if code != http.StatusOK {
		t.Fatalf("durum %d", code)
	}

	if topics.rows[hedef].Name != "Değişti" {
		t.Errorf("adresteki konu başlığı değişmedi: %q", topics.rows[hedef].Name)
	}
	if topics.rows[kurban].Name != "Kurban" {
		t.Errorf("gövdedeki kimlik adresi ezdi: %q",
			topics.rows[kurban].Name)
	}
}

// TestInvalidBodyIsRejected, çözülemeyen gövdenin 400 döndürdüğünü
// doğrular.
func TestInvalidBodyIsRejected(t *testing.T) {
	app, _, _ := uygulama(t)

	code, body := istek(t, app, http.MethodPost, "/api/v1/topics",
		`{bozuk json`)

	if code != http.StatusBadRequest {
		t.Errorf("durum %d, beklenen 400", code)
	}
	if body["code"] != "request.invalid_body" {
		t.Errorf("hata kodu %v", body["code"])
	}
}

// TestListReturnsEmptyArrayNotNull, boş defterin `[]` döndürdüğünü
// doğrular.
//
// `null` dönerse istemcinin üzerinde döngü kurması hata verir ve yeni
// kullanıcı boş ekran yerine hata görür.
func TestListReturnsEmptyArrayNotNull(t *testing.T) {
	app, _, _ := uygulama(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/topics", nil)
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("istek koşulamadı: %v", err)
	}
	defer func() { _ = res.Body.Close() }()

	var raw strings.Builder
	buf := make([]byte, 256)
	for {
		n, err := res.Body.Read(buf)
		raw.Write(buf[:n])
		if err != nil {
			break
		}
	}

	if !strings.Contains(raw.String(), `"topics":[]`) {
		t.Errorf("boş liste [] olarak yazılmadı: %s", raw.String())
	}
}

// TestStatusesReturnValueAndLabel, statü ucunun saklanan değeri ve
// görünen adı birlikte döndürdüğünü doğrular.
func TestStatusesReturnValueAndLabel(t *testing.T) {
	app, _, _ := uygulama(t)

	code, body := istek(t, app, http.MethodGet, "/api/v1/reading-statuses", "")
	if code != http.StatusOK {
		t.Fatalf("durum %d", code)
	}

	liste, ok := body["statuses"].([]any)
	if !ok {
		t.Fatalf("statuses alanı yok: %v", body)
	}
	if len(liste) != 4 {
		t.Fatalf("statü sayısı %d, beklenen 4", len(liste))
	}

	ilk, ok := liste[0].(map[string]any)
	if !ok {
		t.Fatalf("statü biçimi beklenmedik: %v", liste[0])
	}
	if ilk["value"] != "to-reread" {
		t.Errorf("ilk statünün değeri %v", ilk["value"])
	}
	if ilk["label"] != "Tekrar Okunacaklar" {
		t.Errorf("ilk statünün adı %v", ilk["label"])
	}
}

// TestResponseNeverCarriesThePath, hiçbir yanıtın ata zincirini
// taşımadığını doğrular.
//
// Zincir bir saklama detayı. Sızdırılsaydı istemci ona göre kod yazar ve
// saklama biçimini değiştirmek istemciyi de kırardı.
func TestResponseNeverCarriesThePath(t *testing.T) {
	app, topics, _ := uygulama(t)
	ctx := context.Background()

	yazilim, _ := topics.Create(ctx, domain.Topic{
		UserID: kullanici, Name: "Yazılım", Path: []string{},
	})
	mimari, _ := topics.Create(ctx, domain.Topic{
		UserID: kullanici, ParentID: yazilim, Name: "Mimari",
		Path: []string{yazilim},
	})

	yollar := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/v1/topics", ""},
		{http.MethodGet, "/api/v1/topics/" + mimari + "/subtree", ""},
		{http.MethodPost, "/api/v1/topics", `{"name":"Yeni"}`},
		{http.MethodPatch, "/api/v1/topics/" + mimari + "/name",
			`{"name":"Değişti"}`},
	}

	for _, y := range yollar {
		req := httptest.NewRequest(y.method, y.path, strings.NewReader(y.body))
		if y.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		res, err := app.Test(req)
		if err != nil {
			t.Fatalf("%s %s: %v", y.method, y.path, err)
		}

		var raw strings.Builder
		buf := make([]byte, 512)
		for {
			n, err := res.Body.Read(buf)
			raw.Write(buf[:n])
			if err != nil {
				break
			}
		}
		_ = res.Body.Close()

		for _, yasak := range []string{`"path"`, `"userId"`} {
			if strings.Contains(raw.String(), yasak) {
				t.Errorf("%s %s: yanıtta %s alanı var: %s",
					y.method, y.path, yasak, raw.String())
			}
		}
	}
}
