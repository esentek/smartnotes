// ROL:     DRIVING ADAPTER
//          Not uçlarının testleri: durum kodları, rota sırası ve yanıt
//          gövdesinde hangi alanların GÖRÜNMEDİĞİ.
// KALIP:   Test Double (Fake)

package api_test

import (
	"context"
	"fmt"
	"net/http"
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

// fakeNoteStore, rota testlerinin bellek içi not deposu.
type fakeNoteStore struct {
	rows  map[string]domain.Note
	sayac int
}

func newFakeNoteStore() *fakeNoteStore {
	return &fakeNoteStore{rows: map[string]domain.Note{}}
}

func (f *fakeNoteStore) ekle(
	userID, topicID, title string, status domain.ReadingStatus,
) string {
	f.sayac++
	id := fmt.Sprintf("n%d", f.sayac)
	f.rows[id] = domain.Note{
		ID: id, UserID: userID, TopicID: topicID, Title: title, Status: status,
	}
	return id
}

func (f *fakeNoteStore) Create(
	_ context.Context, n domain.Note,
) (string, error) {
	f.sayac++
	id := fmt.Sprintf("n%d", f.sayac)
	n.ID = id
	f.rows[id] = n
	return id, nil
}

func (f *fakeNoteStore) FindByID(
	_ context.Context, userID, id string,
) (domain.Note, error) {
	row, ok := f.rows[id]
	if !ok || row.UserID != userID {
		return domain.Note{}, application.ErrNoteNotFound()
	}
	return row, nil
}

func (f *fakeNoteStore) ListByTopicAndStatus(
	_ context.Context, userID, topicID string, status domain.ReadingStatus,
) ([]domain.Note, error) {
	out := make([]domain.Note, 0)
	for _, row := range f.rows {
		if row.UserID == userID && row.TopicID == topicID && row.Status == status {
			out = append(out, row)
		}
	}
	return out, nil
}

func (f *fakeNoteStore) CountByUser(
	_ context.Context, userID string,
) ([]application.NoteCount, error) {
	out := make([]application.NoteCount, 0)
	for _, row := range f.rows {
		if row.UserID == userID {
			out = append(out, application.NoteCount{
				TopicID: row.TopicID, Status: row.Status, Count: 1,
			})
		}
	}
	return out, nil
}

func (f *fakeNoteStore) UpdateTitle(
	_ context.Context, userID, id, title string,
) error {
	return f.set(userID, id, func(n *domain.Note) { n.Title = title })
}

func (f *fakeNoteStore) UpdateBody(
	_ context.Context, userID, id string, body domain.Document,
) error {
	return f.set(userID, id, func(n *domain.Note) { n.Body = body })
}

func (f *fakeNoteStore) UpdateSourceURL(
	_ context.Context, userID, id, sourceURL string,
) error {
	return f.set(userID, id, func(n *domain.Note) { n.SourceURL = sourceURL })
}

func (f *fakeNoteStore) UpdateStatus(
	_ context.Context, userID, id string, status domain.ReadingStatus,
) error {
	return f.set(userID, id, func(n *domain.Note) { n.Status = status })
}

func (f *fakeNoteStore) UpdateTopic(
	_ context.Context, userID, id, topicID string,
) error {
	return f.set(userID, id, func(n *domain.Note) { n.TopicID = topicID })
}

func (f *fakeNoteStore) set(
	userID, id string, uygula func(*domain.Note),
) error {
	row, ok := f.rows[id]
	if !ok || row.UserID != userID {
		return application.ErrNoteNotFound()
	}
	uygula(&row)
	f.rows[id] = row
	return nil
}

func (f *fakeNoteStore) Delete(_ context.Context, userID, id string) error {
	row, ok := f.rows[id]
	if !ok || row.UserID != userID {
		return application.ErrNoteNotFound()
	}
	delete(f.rows, id)
	return nil
}

// notUygulama, not uçlarını da bağlı bir uygulama kurar.
func notUygulama(t *testing.T) (*fiber.App, *fakeTopics, *fakeNoteStore) {
	t.Helper()

	topics := newFakeTopics()
	sayac := &fakeNotes{sayilar: map[string]int{}}
	notes := newFakeNoteStore()

	app := fiber.New()
	v1 := app.Group(httpserver.APIBasePath)

	v1.Use(func(c fiber.Ctx) error {
		c.SetContext(authctx.WithUserID(c.Context(), kullanici))
		return c.Next()
	})

	api.Register(v1, api.Options{
		Handlers: api.Handlers{
			Commands: api.Commands{
				CreateTopic:   command.NewCreateTopicHandler(topics),
				RenameTopic:   command.NewRenameTopicHandler(topics),
				MoveTopic:     command.NewMoveTopicHandler(topics),
				DeleteTopic:   command.NewDeleteTopicHandler(topics, sayac),
				CreateNote:    command.NewCreateNoteHandler(notes, topics),
				RenameNote:    command.NewRenameNoteHandler(notes),
				UpdateBody:    command.NewUpdateBodyHandler(notes),
				UpdateSource:  command.NewUpdateSourceHandler(notes),
				SetNoteStatus: command.NewSetNoteStatusHandler(notes),
				MoveNote:      command.NewMoveNoteHandler(notes, topics),
				DeleteNote:    command.NewDeleteNoteHandler(notes),
			},
			Queries: api.Queries{
				ListTopics:          query.NewListTopicsHandler(topics),
				GetSubtree:          query.NewGetSubtreeHandler(topics),
				ListReadingStatuses: query.NewListReadingStatusesHandler(),
				ListNotes:           query.NewListNotesHandler(notes, topics),
				GetNote:             query.NewGetNoteHandler(notes),
				CountNotes:          query.NewCountNotesHandler(notes),
			},
		},
		RequestTimeout: 2 * time.Second,
	})

	return app, topics, notes
}

func baslikAc(t *testing.T, topics *fakeTopics, name string) string {
	t.Helper()

	id, err := topics.Create(context.Background(), domain.Topic{
		UserID: kullanici, Name: name, Path: []string{},
	})
	if err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}
	return id
}

// --- testler -----------------------------------------------------------

func TestCreateNoteReturns201(t *testing.T) {
	app, topics, _ := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")

	kod, govde := istek(t, app, http.MethodPost, "/api/v1/notes",
		fmt.Sprintf(`{"topicId":%q,"title":"Aggregate nedir"}`, baslik))

	if kod != http.StatusCreated {
		t.Fatalf("durum kodu %d, beklenen 201 (gövde: %v)", kod, govde)
	}
	if govde["id"] == "" || govde["id"] == nil {
		t.Errorf("yanıt kimlik taşımıyor: %v", govde)
	}
}

func TestDeleteNoteReturns204(t *testing.T) {
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	id := notes.ekle(kullanici, baslik, "Not", domain.StatusToRead)

	kod, _ := istek(t, app, http.MethodDelete, "/api/v1/notes/"+id, "")

	if kod != http.StatusNoContent {
		t.Fatalf("durum kodu %d, beklenen 204", kod)
	}
}

func TestNoteReadEndpointsReturn200(t *testing.T) {
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	id := notes.ekle(kullanici, baslik, "Not", domain.StatusToRead)

	yollar := []string{
		"/api/v1/notes/" + id,
		"/api/v1/notes/counts",
		"/api/v1/topics/" + baslik + "/notes?status=to-read",
	}
	for _, yol := range yollar {
		kod, govde := istek(t, app, http.MethodGet, yol, "")
		if kod != http.StatusOK {
			t.Errorf("%s: durum kodu %d, beklenen 200 (gövde: %v)",
				yol, kod, govde)
		}
	}
}

func TestCountsRouteIsNotSwallowedByTheIDRoute(t *testing.T) {
	// SIRA TESTİ: /notes/counts, /notes/:id'den önce kayıtlı olmalı.
	// Sonra kaydedilseydi "counts" bir not kimliği sanılır ve bu uç
	// 404 dönerdi.
	app, _, _ := notUygulama(t)

	kod, govde := istek(t, app, http.MethodGet, "/api/v1/notes/counts", "")

	if kod != http.StatusOK {
		t.Fatalf("durum kodu %d, beklenen 200 (gövde: %v)", kod, govde)
	}
	if _, ok := govde["counts"]; !ok {
		t.Fatalf("sayı ucu yerine başka bir şey döndü: %v", govde)
	}
}

func TestNotePatchEndpointsReturn200(t *testing.T) {
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	hedef := baslikAc(t, topics, "Spor")
	id := notes.ekle(kullanici, baslik, "Not", domain.StatusToRead)

	durumlar := []struct {
		yol   string
		govde string
	}{
		{"/api/v1/notes/" + id + "/title", `{"title":"Yeni ad"}`},
		// Gövde BELGE olarak gidiyor, dize olarak değil
		// (06-zengin-metin).
		{"/api/v1/notes/" + id + "/body", `{"body":{"type":"doc",` +
			`"content":[{"type":"paragraph","content":[` +
			`{"type":"text","text":"gövde"}]}]}}`},
		{"/api/v1/notes/" + id + "/source", `{"sourceUrl":"https://example.com/x"}`},
		{"/api/v1/notes/" + id + "/status", `{"status":"read"}`},
		{"/api/v1/notes/" + id + "/topic", fmt.Sprintf(`{"topicId":%q}`, hedef)},
	}
	for _, d := range durumlar {
		kod, govde := istek(t, app, http.MethodPatch, d.yol, d.govde)
		if kod != http.StatusOK {
			t.Errorf("%s: durum kodu %d, beklenen 200 (gövde: %v)",
				d.yol, kod, govde)
		}
	}
}

func TestNoteResponseHidesInternalFields(t *testing.T) {
	// userId yanıta GİRMEMELİ: kimin olduğu istemciye söylenmez, zaten
	// yalnız sahibine dönüyor. updatedAt de bir saklama detayı.
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	id := notes.ekle(kullanici, baslik, "Not", domain.StatusToRead)

	_, govde := istek(t, app, http.MethodGet, "/api/v1/notes/"+id, "")

	for _, yasak := range []string{"userId", "updatedAt"} {
		if _, ok := govde[yasak]; ok {
			t.Errorf("%q alanı yanıta sızdı: %v", yasak, govde)
		}
	}
}

func TestNoteErrorCodesAreReadableInTheBody(t *testing.T) {
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	id := notes.ekle(kullanici, baslik, "Not", domain.StatusToRead)

	durumlar := []struct {
		ad     string
		metot  string
		yol    string
		govde  string
		kod    int
		bekKod string
	}{
		{
			"başlıksız not", http.MethodPost, "/api/v1/notes",
			`{"title":"Başlıksız"}`, http.StatusBadRequest,
			"note.topic_required",
		},
		{
			"zararlı kaynak linki", http.MethodPost, "/api/v1/notes",
			fmt.Sprintf(`{"topicId":%q,"title":"X","sourceUrl":"javascript:alert(1)"}`,
				baslik),
			http.StatusBadRequest, "note.source_url_invalid",
		},
		{
			"tanınmayan statü", http.MethodPatch,
			"/api/v1/notes/" + id + "/status",
			`{"status":"bozuk"}`, http.StatusBadRequest, "note.status_invalid",
		},
		{
			"olmayan not", http.MethodGet, "/api/v1/notes/yok", "",
			http.StatusNotFound, "note.not_found",
		},
	}

	for _, d := range durumlar {
		t.Run(d.ad, func(t *testing.T) {
			kod, govde := istek(t, app, d.metot, d.yol, d.govde)
			if kod != d.kod {
				t.Errorf("durum kodu %d, beklenen %d (gövde: %v)",
					kod, d.kod, govde)
			}
			if govde["code"] != d.bekKod {
				t.Errorf("hata kodu %v, beklenen %q", govde["code"], d.bekKod)
			}
			if govde["message"] == "" || govde["message"] == nil {
				t.Errorf("mesaj boş: %v", govde)
			}
		})
	}
}

func TestNotePathParameterBeatsTheBody(t *testing.T) {
	// Gövdeden gelen bir `id` alanı yol parametresini EZEMEZ: adres en
	// bağlayıcı olan. Ezebilseydi kullanıcı başka bir notu güncelleyebilirdi.
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	hedef := notes.ekle(kullanici, baslik, "Hedef", domain.StatusToRead)
	baska := notes.ekle(kullanici, baslik, "Başka", domain.StatusToRead)

	kod, _ := istek(t, app, http.MethodPatch,
		"/api/v1/notes/"+hedef+"/title",
		fmt.Sprintf(`{"id":%q,"title":"Değişti"}`, baska))

	if kod != http.StatusOK {
		t.Fatalf("durum kodu %d", kod)
	}
	if notes.rows[hedef].Title != "Değişti" {
		t.Errorf("yoldaki not değişmedi: %q", notes.rows[hedef].Title)
	}
	if notes.rows[baska].Title != "Başka" {
		t.Errorf("gövdedeki kimlik yolu ezdi: %q", notes.rows[baska].Title)
	}
}
