// Not uçlarının testleri: durum kodları, rota sırası ve yanıt
// gövdesinde hangi alanların GÖRÜNMEDİĞİ.

package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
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
	count int
}

func newFakeNoteStore() *fakeNoteStore {
	return &fakeNoteStore{rows: map[string]domain.Note{}}
}

func (f *fakeNoteStore) ekle(
	userID, topicID, title string, status domain.ReadingStatus,
) string {
	f.count++
	id := fmt.Sprintf("n%d", f.count)
	f.rows[id] = domain.Note{
		ID: id, UserID: userID, TopicID: topicID, Title: title, Status: status,
	}
	return id
}

func (f *fakeNoteStore) Create(
	_ context.Context, n domain.Note,
) (string, error) {
	f.count++
	id := fmt.Sprintf("n%d", f.count)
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
	_ context.Context, userID, id string,
	body domain.Document, removed []string,
) error {
	return f.set(userID, id, func(n *domain.Note) {
		n.Body = body
		if len(removed) > 0 {
			sil := make(map[string]bool, len(removed))
			for _, g := range removed {
				sil[g] = true
			}
			var rest []domain.Annotation
			for _, a := range n.Annotations {
				if !sil[a.ID] {
					rest = append(rest, a)
				}
			}
			n.Annotations = rest
		}
	})
}

func (f *fakeNoteStore) AddSource(
	_ context.Context, userID, id string, s domain.Source,
) (domain.Source, error) {
	f.count++
	s.ID = fmt.Sprintf("kaynak-%d", f.count)

	err := f.set(userID, id, func(n *domain.Note) {
		n.Sources = append(n.Sources, s)
	})
	if err != nil {
		return domain.Source{}, err
	}
	return s, nil
}

func (f *fakeNoteStore) RemoveSource(
	_ context.Context, userID, id, sourceID string,
) error {
	bulundu := false

	err := f.set(userID, id, func(n *domain.Note) {
		rest := make([]domain.Source, 0, len(n.Sources))
		for _, s := range n.Sources {
			if s.ID == sourceID {
				bulundu = true
				continue
			}
			rest = append(rest, s)
		}
		n.Sources = rest
	})
	if err != nil {
		return err
	}
	if !bulundu {
		return domain.ErrSourceNotFound
	}
	return nil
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
	count := &fakeNotes{counts: map[string]int{}}
	notes := newFakeNoteStore()
	sections := newFakeSections(notes)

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
				DeleteTopic:   command.NewDeleteTopicHandler(topics, count),
				CreateNote:    command.NewCreateNoteHandler(notes, topics),
				RenameNote:    command.NewRenameNoteHandler(notes),
				UpdateBody:    command.NewUpdateBodyHandler(notes),
				AddTag:        command.NewAddTagHandler(notes),
				RemoveTag:     command.NewRemoveTagHandler(notes),
				AddSource:     command.NewAddSourceHandler(notes),
				RemoveSource:  command.NewRemoveSourceHandler(notes),
				SetNoteStatus: command.NewSetNoteStatusHandler(notes),
				MoveNote:      command.NewMoveNoteHandler(notes, topics),
				// Not silme BÖLÜM DEPOSU DA alıyor: not silinince
				// bölümleri de gidiyor (ADR-0036, 10 design → karar 3).
				DeleteNote: command.NewDeleteNoteHandler(notes, sections),

				CreateSection:     command.NewCreateSectionHandler(sections),
				RenameSection:     command.NewRenameSectionHandler(sections),
				UpdateSectionBody: command.NewUpdateSectionBodyHandler(sections),
				ReorderSection:    command.NewReorderSectionHandler(sections),
				DeleteSection:     command.NewDeleteSectionHandler(sections),

				AddSectionAnnotation: command.NewAddSectionAnnotationHandler(
					sections, sections),
				AddSectionTurn: command.NewAddSectionTurnHandler(
					sections, sections),
				UpdateSectionTurn: command.NewUpdateSectionTurnHandler(
					sections, sections),
				DeleteSectionTurn: command.NewDeleteSectionTurnHandler(
					sections, sections),
				AddSectionTag: command.NewAddSectionTagHandler(
					sections, sections),
				RemoveSectionTag: command.NewRemoveSectionTagHandler(
					sections, sections),

				AddAnnotation: command.NewAddAnnotationHandler(notes),
				AddTurn:       command.NewAddTurnHandler(notes),
				UpdateTurn:    command.NewUpdateTurnHandler(notes),
				DeleteTurn:    command.NewDeleteTurnHandler(notes),

				SetForm:       command.NewSetFormHandler(notes),
				SetFormLayout: command.NewSetFormLayoutHandler(notes),
				SetPartOrder:  command.NewSetPartOrderHandler(notes),

				SetSectionForm: command.NewSetSectionFormHandler(
					sections, sections),
				SetSectionFormLayout: command.NewSetSectionFormLayoutHandler(
					sections, sections),
				SetSectionPartOrder: command.NewSetSectionPartOrderHandler(
					sections, sections),
			},
			Queries: api.Queries{
				ListTopics:          query.NewListTopicsHandler(topics),
				GetSubtree:          query.NewGetSubtreeHandler(topics),
				ListReadingStatuses: query.NewListReadingStatusesHandler(),
				ListNotes:           query.NewListNotesHandler(notes, topics),
				GetNote:             query.NewGetNoteHandler(notes),
				ListTags:            query.NewListTagsHandler(fakeTags{}),
				GetTag:              query.NewGetTagHandler(fakeTags{}),
				CountNotes:          query.NewCountNotesHandler(notes),
				ListSections:        query.NewListSectionsHandler(sections),
				GetSection:          query.NewGetSectionHandler(sections),
				ListSectionReferrers: query.NewListSectionReferrersHandler(
					sections),
				SearchNotes:    query.NewSearchNotesHandler(fakeSearch{}),
				GetDeskSummary: query.NewGetDeskSummaryHandler(fakeSummary{}),
			},
		},
		RequestTimeout: 2 * time.Second,
	})

	return app, topics, notes
}

func openTopic(t *testing.T, topics *fakeTopics, name string) string {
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
	title := openTopic(t, topics, "Yazılım")

	code, body := req(t, app, http.MethodPost, "/api/v1/notes",
		fmt.Sprintf(`{"topicId":%q,"title":"Aggregate nedir"}`, title))

	if code != http.StatusCreated {
		t.Fatalf("durum kodu %d, beklenen 201 (gövde: %v)", code, body)
	}
	if body["id"] == "" || body["id"] == nil {
		t.Errorf("yanıt kimlik taşımıyor: %v", body)
	}
}

func TestDeleteNoteReturns204(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	id := notes.ekle(kullanici, title, "Not", domain.StatusToRead)

	code, _ := req(t, app, http.MethodDelete, "/api/v1/notes/"+id, "")

	if code != http.StatusNoContent {
		t.Fatalf("durum kodu %d, beklenen 204", code)
	}
}

func TestNoteReadEndpointsReturn200(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	id := notes.ekle(kullanici, title, "Not", domain.StatusToRead)

	paths := []string{
		"/api/v1/notes/" + id,
		"/api/v1/notes/counts",
		"/api/v1/topics/" + title + "/notes?status=to-read",
	}
	for _, path := range paths {
		code, body := req(t, app, http.MethodGet, path, "")
		if code != http.StatusOK {
			t.Errorf("%s: durum kodu %d, beklenen 200 (gövde: %v)",
				path, code, body)
		}
	}
}

func TestCountsRouteIsNotSwallowedByTheIDRoute(t *testing.T) {
	// SIRA TESTİ: /notes/counts, /notes/:id'den önce kayıtlı olmalı.
	// Sonra kaydedilseydi "counts" bir not kimliği sanılır ve bu uç
	// 404 dönerdi.
	app, _, _ := notUygulama(t)

	code, body := req(t, app, http.MethodGet, "/api/v1/notes/counts", "")

	if code != http.StatusOK {
		t.Fatalf("durum kodu %d, beklenen 200 (gövde: %v)", code, body)
	}
	if _, ok := body["counts"]; !ok {
		t.Fatalf("sayı ucu yerine başka bir şey döndü: %v", body)
	}
}

// TestSourceEndpointsAreWired, kaynak uçlarının bağlı olduğunu
// doğrular.
//
// Eski `PATCH /:id/source` ucu KALKTI: tek bir adresi değiştiren bir
// uç, listeye eklemeyi ve listeden çıkarmayı anlatamıyor
// (07 design → karar 18).
func TestSourceEndpointsAreWired(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	id := notes.ekle(kullanici, title, "Not", domain.StatusToRead)

	code, body := req(t, app, http.MethodPost,
		"/api/v1/notes/"+id+"/sources",
		`{"url":"https://example.com/x","label":"Makale"}`)
	if code != http.StatusCreated {
		t.Fatalf("ekleme durumu %d, beklenen 201 (gövde: %v)", code, body)
	}

	sources, _ := body["sources"].([]any)
	if len(sources) != 1 {
		t.Fatalf("%d kaynak döndü, beklenen 1", len(sources))
	}

	first, _ := sources[0].(map[string]any)
	sid, _ := first["id"].(string)
	if sid == "" {
		t.Fatal("kaynak kimliği dönmedi")
	}

	code, body = req(t, app, http.MethodDelete,
		"/api/v1/notes/"+id+"/sources/"+sid, "")
	if code != http.StatusOK {
		t.Fatalf("silme durumu %d, beklenen 200 (gövde: %v)", code, body)
	}

	rest, _ := body["sources"].([]any)
	if len(rest) != 0 {
		t.Errorf("%d kaynak kaldı, beklenen 0", len(rest))
	}
}

func TestNotePatchEndpointsReturn200(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	hedef := openTopic(t, topics, "Spor")
	id := notes.ekle(kullanici, title, "Not", domain.StatusToRead)

	durumlar := []struct {
		path string
		body string
	}{
		{"/api/v1/notes/" + id + "/title", `{"title":"Yeni ad"}`},
		// Gövde BELGE olarak gidiyor, dize olarak değil
		// (06-zengin-metin).
		{"/api/v1/notes/" + id + "/body", `{"body":{"type":"doc",` +
			`"content":[{"type":"paragraph","content":[` +
			`{"type":"text","text":"gövde"}]}]}}`},
		{"/api/v1/notes/" + id + "/status", `{"status":"read"}`},
		{"/api/v1/notes/" + id + "/topic", fmt.Sprintf(`{"topicId":%q}`, hedef)},
	}
	for _, d := range durumlar {
		code, body := req(t, app, http.MethodPatch, d.path, d.body)
		if code != http.StatusOK {
			t.Errorf("%s: durum kodu %d, beklenen 200 (gövde: %v)",
				d.path, code, body)
		}
	}
}

func TestNoteResponseHidesInternalFields(t *testing.T) {
	// userId yanıta GİRMEMELİ: kimin olduğu istemciye söylenmez, zaten
	// yalnız sahibine dönüyor. updatedAt de bir saklama detayı.
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	id := notes.ekle(kullanici, title, "Not", domain.StatusToRead)

	_, body := req(t, app, http.MethodGet, "/api/v1/notes/"+id, "")

	for _, yasak := range []string{"userId", "updatedAt"} {
		if _, ok := body[yasak]; ok {
			t.Errorf("%q alanı yanıta sızdı: %v", yasak, body)
		}
	}
}

func TestNoteErrorCodesAreReadableInTheBody(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	id := notes.ekle(kullanici, title, "Not", domain.StatusToRead)

	durumlar := []struct {
		name     string
		metot    string
		path     string
		body     string
		code     int
		wantCode string
	}{
		{
			"başlıksız not", http.MethodPost, "/api/v1/notes",
			`{"title":"Başlıksız"}`, http.StatusBadRequest,
			"note.topic_required",
		},
		{
			"zararlı kaynak linki", http.MethodPost, "/api/v1/notes",
			fmt.Sprintf(`{"topicId":%q,"title":"X","sourceUrl":"javascript:alert(1)"}`,
				title),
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
		t.Run(d.name, func(t *testing.T) {
			code, body := req(t, app, d.metot, d.path, d.body)
			if code != d.code {
				t.Errorf("durum kodu %d, beklenen %d (gövde: %v)",
					code, d.code, body)
			}
			if body["code"] != d.wantCode {
				t.Errorf("hata kodu %v, beklenen %q", body["code"], d.wantCode)
			}
			if body["message"] == "" || body["message"] == nil {
				t.Errorf("mesaj boş: %v", body)
			}
		})
	}
}

func TestNotePathParameterBeatsTheBody(t *testing.T) {
	// Gövdeden gelen bir `id` alanı yol parametresini EZEMEZ: adres en
	// bağlayıcı olan. Ezebilseydi kullanıcı başka bir notu güncelleyebilirdi.
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	hedef := notes.ekle(kullanici, title, "Hedef", domain.StatusToRead)
	baska := notes.ekle(kullanici, title, "Başka", domain.StatusToRead)

	code, _ := req(t, app, http.MethodPatch,
		"/api/v1/notes/"+hedef+"/title",
		fmt.Sprintf(`{"id":%q,"title":"Değişti"}`, baska))

	if code != http.StatusOK {
		t.Fatalf("durum kodu %d", code)
	}
	if notes.rows[hedef].Title != "Değişti" {
		t.Errorf("yoldaki not değişmedi: %q", notes.rows[hedef].Title)
	}
	if notes.rows[baska].Title != "Başka" {
		t.Errorf("gövdedeki kimlik yolu ezdi: %q", notes.rows[baska].Title)
	}
}

// --- Açıklama (07, grup 5) ---
//
// Rota testlerinin sorusu "istek doğru handler'a mı gidiyor ve yanıt
// kodu doğru mu". Taklit o yüzden sade tutuldu ama sahipliği GERÇEKTEN
// uyguluyor — yoksa 404 davranışı sınanamazdı.

func (f *fakeNoteStore) AddAnnotation(
	_ context.Context, userID, noteID, selectedText string,
) (string, error) {
	f.count++
	id := fmt.Sprintf("%024d", f.count)
	err := f.set(userID, noteID, func(n *domain.Note) {
		n.Annotations = append(n.Annotations, domain.Annotation{
			ID: id, SelectedText: selectedText,
		})
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

// SetFormTurn, dil notunu yazar: yoksa ekler, varsa tazeler.
func (f *fakeNoteStore) SetFormTurn(
	_ context.Context, userID, noteID, annotationID string,
	form domain.Form,
) (string, error) {
	f.count++
	id := fmt.Sprintf("t%d", f.count)
	bulundu := false

	err := f.set(userID, noteID, func(n *domain.Note) {
		for i := range n.Annotations {
			if n.Annotations[i].ID != annotationID {
				continue
			}
			bulundu = true
			for j := range n.Annotations[i].Turns {
				if n.Annotations[i].Turns[j].Kind == domain.TurnKindForm {
					copyOf := form
					n.Annotations[i].Turns[j].Form = &copyOf
					id = n.Annotations[i].Turns[j].ID
					return
				}
			}
			copyOf := form
			n.Annotations[i].Turns = append(n.Annotations[i].Turns,
				domain.Turn{
					ID:   id,
					Seq:  domain.NextTurnSeq(n.Annotations[i]),
					Kind: domain.TurnKindForm,
					Form: &copyOf,
				})
		}
	})
	if err != nil {
		return "", err
	}
	if !bulundu {
		return "", application.ErrAnnotationNotFound()
	}
	return id, nil
}

func (f *fakeNoteStore) SetPartOrder(
	_ context.Context, userID, noteID, annotationID string,
	order []string,
) error {
	bulundu := false
	err := f.set(userID, noteID, func(n *domain.Note) {
		for i := range n.Annotations {
			if n.Annotations[i].ID == annotationID {
				bulundu = true
				n.Annotations[i].PartOrder = order
			}
		}
	})
	if err != nil {
		return err
	}
	if !bulundu {
		return application.ErrAnnotationNotFound()
	}
	return nil
}

func (f *fakeNoteStore) AddTurn(
	_ context.Context, userID, noteID, annotationID string,
	payload domain.Document,
) (string, error) {
	f.count++
	id := fmt.Sprintf("t%d", f.count)
	bulundu := false
	err := f.set(userID, noteID, func(n *domain.Note) {
		for i := range n.Annotations {
			if n.Annotations[i].ID == annotationID {
				bulundu = true
				n.Annotations[i].Turns = append(n.Annotations[i].Turns,
					domain.Turn{
						ID:      id,
						Seq:     domain.NextTurnSeq(n.Annotations[i]),
						Kind:    domain.TurnKindFree,
						Payload: payload,
					})
			}
		}
	})
	if err != nil {
		return "", err
	}
	if !bulundu {
		return "", application.ErrAnnotationNotFound()
	}
	return id, nil
}

func (f *fakeNoteStore) UpdateTurn(
	_ context.Context, userID, noteID, annotationID, turnID string,
	payload domain.Document,
) error {
	bulundu := false
	err := f.set(userID, noteID, func(n *domain.Note) {
		for i := range n.Annotations {
			if n.Annotations[i].ID != annotationID {
				continue
			}
			for j := range n.Annotations[i].Turns {
				if n.Annotations[i].Turns[j].ID == turnID {
					bulundu = true
					n.Annotations[i].Turns[j].Payload = payload
				}
			}
		}
	})
	if err != nil {
		return err
	}
	if !bulundu {
		return application.ErrTurnNotFound()
	}
	return nil
}

func (f *fakeNoteStore) DeleteTurn(
	_ context.Context, userID, noteID, annotationID, turnID string,
) error {
	bulundu := false
	err := f.set(userID, noteID, func(n *domain.Note) {
		for i := range n.Annotations {
			if n.Annotations[i].ID != annotationID {
				continue
			}
			var rest []domain.Turn
			for _, t := range n.Annotations[i].Turns {
				if t.ID == turnID {
					bulundu = true
					continue
				}
				rest = append(rest, t)
			}
			n.Annotations[i].Turns = rest
		}
	})
	if err != nil {
		return err
	}
	if !bulundu {
		return application.ErrTurnNotFound()
	}
	return nil
}

// --- Açıklama rotaları (07, grup 5) ---
//
// Sorulan şey "istek doğru handler'a mı gidiyor ve durum kodu doğru mu".
// İş kurallarının testi domain ve depo tarafında.

func TestAddAnnotationReturns201(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	id := notes.ekle(kullanici, title, "Not", domain.StatusToRead)

	code, body := req(t, app, http.MethodPost,
		"/api/v1/notes/"+id+"/annotations",
		`{"selectedText":"Aggregate"}`)

	if code != http.StatusCreated {
		t.Fatalf("durum kodu %d, beklenen 201 (gövde: %v)", code, body)
	}

	// Yanıt NOTUN TAMAMI: istemci gövdeye işareti koyabilmek için
	// açıklamanın kimliğine ihtiyaç duyuyor.
	anots, ok := body["annotations"].([]any)
	if !ok || len(anots) != 1 {
		t.Fatalf("yanıt açıklamayı taşımıyor: %v", body)
	}
	first, _ := anots[0].(map[string]any)
	if first["id"] == "" || first["id"] == nil {
		t.Errorf("açıklama kimliği yok: %v", first)
	}
}

func TestEmptySelectedTextIsRejected(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	id := notes.ekle(kullanici, title, "Not", domain.StatusToRead)

	code, body := req(t, app, http.MethodPost,
		"/api/v1/notes/"+id+"/annotations", `{"selectedText":"   "}`)

	if code != http.StatusBadRequest {
		t.Fatalf("durum kodu %d, beklenen 400 (gövde: %v)", code, body)
	}
	if body["code"] != "annotation.selected_text_invalid" {
		t.Errorf("hata kodu %v", body["code"])
	}
}

func TestTurnRoutesAreRegistered(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	id := notes.ekle(kullanici, title, "Not", domain.StatusToRead)

	// Açıklama uçtan açılıyor: kimliği de oradan öğreniyoruz.
	_, body := req(t, app, http.MethodPost,
		"/api/v1/notes/"+id+"/annotations", `{"selectedText":"Aggregate"}`)
	anots, _ := body["annotations"].([]any)
	if len(anots) == 0 {
		t.Fatal("test kurgusu: açıklama açılamadı")
	}
	first, _ := anots[0].(map[string]any)
	anotID, _ := first["id"].(string)

	base := "/api/v1/notes/" + id + "/annotations/" + anotID + "/turns"
	payload := `{"payload":{"type":"doc","content":[{"type":"paragraph",` +
		`"content":[{"type":"text","text":"tek transaction"}]}]}}`

	// 201: yeni bir halka doğuyor.
	code, body := req(t, app, http.MethodPost, base, payload)
	if code != http.StatusCreated {
		t.Fatalf("halka ekleme durumu %d, beklenen 201 (gövde: %v)", code, body)
	}

	turnID := firstTurnID(t, body)

	// 200: güncelleme ipliğin yeni hâlini döndürüyor.
	code, body = req(t, app, http.MethodPatch, base+"/"+turnID, payload)
	if code != http.StatusOK {
		t.Fatalf("halka güncelleme durumu %d, beklenen 200 (gövde: %v)", code, body)
	}

	// 200, 204 DEĞİL: halka silindikten sonra ipliğin kalan hâli
	// dönüyor ve istemci onu çiziyor.
	code, body = req(t, app, http.MethodDelete, base+"/"+turnID, "")
	if code != http.StatusOK {
		t.Fatalf("halka silme durumu %d, beklenen 200 (gövde: %v)", code, body)
	}
}

// ilkHalkaKimligi, yanıttaki ilk açıklamanın ilk halkasının kimliği.
func firstTurnID(t *testing.T, body map[string]any) string {
	t.Helper()

	anots, _ := body["annotations"].([]any)
	if len(anots) == 0 {
		t.Fatalf("yanıt açıklama taşımıyor: %v", body)
	}
	first, _ := anots[0].(map[string]any)
	turns, _ := first["turns"].([]any)
	if len(turns) == 0 {
		t.Fatalf("yanıt halka taşımıyor: %v", first)
	}
	h, _ := turns[0].(map[string]any)
	id, _ := h["id"].(string)
	if id == "" {
		t.Fatalf("halka kimliği yok: %v", h)
	}
	return id
}

func TestTurnOnUnknownAnnotationReturns404(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	id := notes.ekle(kullanici, title, "Not", domain.StatusToRead)

	// İçerik GEÇERLİ olmak zorunda: handler önce halkanın kurallarını
	// doğruluyor, sonra açıklamayı arıyor. Boş içerik gönderilse 400
	// dönerdi ve bu test 404'ü hiç sınamazdı.
	code, body := req(t, app, http.MethodPost,
		"/api/v1/notes/"+id+"/annotations/yok/turns",
		`{"payload":{"type":"doc","content":[{"type":"paragraph",`+
			`"content":[{"type":"text","text":"içerik"}]}]}}`)

	// 404, 403 DEĞİL: kaydın var olup olmadığı sızdırılmıyor
	// (ADR-0012).
	if code != http.StatusNotFound {
		t.Fatalf("durum kodu %d, beklenen 404 (gövde: %v)", code, body)
	}
}

func TestEmptyTurnIsRejected(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	id := notes.ekle(kullanici, title, "Not", domain.StatusToRead)

	_, body := req(t, app, http.MethodPost,
		"/api/v1/notes/"+id+"/annotations", `{"selectedText":"Aggregate"}`)
	anots, _ := body["annotations"].([]any)
	first, _ := anots[0].(map[string]any)
	anotID, _ := first["id"].(string)

	code, body := req(t, app, http.MethodPost,
		"/api/v1/notes/"+id+"/annotations/"+anotID+"/turns",
		`{"payload":{"type":"doc","content":[]}}`)

	if code != http.StatusBadRequest {
		t.Fatalf("durum kodu %d, beklenen 400 (gövde: %v)", code, body)
	}
	if body["code"] != "annotation.turn_invalid" {
		t.Errorf("hata kodu %v", body["code"])
	}
}

func (f *fakeNoteStore) AddTag(
	_ context.Context, userID, noteID, annotationID, tag string,
) error {
	return f.set(userID, noteID, func(n *domain.Note) {
		for i := range n.Annotations {
			if n.Annotations[i].ID != annotationID {
				continue
			}
			for _, m := range n.Annotations[i].Tags {
				if m == tag {
					return
				}
			}
			n.Annotations[i].Tags = append(n.Annotations[i].Tags, tag)
		}
	})
}

func (f *fakeNoteStore) RemoveTag(
	_ context.Context, userID, noteID, annotationID, tag string,
) error {
	return f.set(userID, noteID, func(n *domain.Note) {
		for i := range n.Annotations {
			if n.Annotations[i].ID != annotationID {
				continue
			}
			rest := make([]string, 0, len(n.Annotations[i].Tags))
			for _, m := range n.Annotations[i].Tags {
				if m != tag {
					rest = append(rest, m)
				}
			}
			n.Annotations[i].Tags = rest
		}
	})
}

// sahteEtiketler, etiket uçlarının bağlı olduğunu sınamaya yeten
// en küçük taklit. Toplamanın kendisi depo testlerinde, gerçek
// MongoDB'ye karşı sınanıyor.
type fakeTags struct{}

func (fakeTags) ListTags(
	_ context.Context, _ string,
) ([]application.TagCount, error) {
	return []application.TagCount{{Tag: "aggregate", Count: 2}}, nil
}

func (fakeTags) FindByTag(
	_ context.Context, _, tag string,
) ([]application.TagMatch, error) {
	return []application.TagMatch{{
		NoteID:     "n1",
		NoteTitle:  "DDD nedir",
		Annotation: domain.Annotation{ID: "a1", SelectedText: "cümle", Tags: []string{tag}},
	}}, nil
}

// sahteArama, arama ucunun bağlı olduğunu sınamaya yeten en küçük
// uyarlama. Aramanın KENDİSİ depo testlerinde sınanıyor; burada sorulan
// soru "istek doğru handler'a ulaşıyor mu".
type fakeSearch struct{}

func (fakeSearch) Search(
	_ context.Context, _ string, kind domain.SearchKind, q string, _ int,
) ([]application.SearchHit, int, error) {
	return []application.SearchHit{{
		NoteID:    "n1",
		NoteTitle: "arama handler'ina ulasildi",
		TopicName: string(kind),
		Snippet:   q,
	}}, 1, nil
}

// TestSearchRouteIsNotSwallowedByTheIDRoute, /notes/search adresinin
// ARAMA handler'ına gittiğini doğrular.
//
// BU TESTİN NÖBETÇİLİK ETTİĞİ HATA GERÇEKTEN OLDU: rota ilk yazımda
// `/notes/:id`den SONRA kaydedilmişti. Fiber rotaları kayıt sırasına
// göre eşliyor, dolayısıyla "search" bir not kimliği sanıldı ve uç
// "Not bulunamadı" döndürdü.
//
// Birim testleri bunu YAKALAMADI: arama handler'ı kendi testlerinde
// doğru çalışıyordu, ona hiç gelinmiyordu. Koruma testi de yakalamadı:
// oturum kontrolü rotadan önce koşuyor ve 401 dönüyordu.
//
// Ayırt edici işaret yanıtın kendisi: not ucu notu döndürür, arama ucu
// `hits` döndürür.
func TestSearchRouteIsNotSwallowedByTheIDRoute(t *testing.T) {
	app, _, _ := notUygulama(t)

	res, err := app.Test(httptest.NewRequest(http.MethodGet,
		"/api/v1/notes/search?q=aggregate&mode=body", nil))
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("arama ucu %d döndü, beklenen 200 — "+
			"rota /:id tarafından yutulmuş olabilir", res.StatusCode)
	}

	var answer application.SearchResponse
	if err := json.NewDecoder(res.Body).Decode(&answer); err != nil {
		t.Fatalf("yanıt çözülemedi: %v", err)
	}
	_ = res.Body.Close()

	if len(answer.Hits) != 1 {
		t.Fatalf("yanıt arama yanıtı değil: %+v", answer)
	}
	if answer.Hits[0].NoteTitle != "arama handler'ina ulasildi" {
		t.Errorf("istek başka bir handler'a gitmiş: %+v", answer.Hits[0])
	}
	// Kapsam ve söz handler'a GEÇİYOR: sorgu dizisi bağlanıyor.
	if answer.Hits[0].TopicName != "body" || answer.Hits[0].Snippet != "aggregate" {
		t.Errorf("sorgu dizisi handler'a geçmedi: %+v", answer.Hits[0])
	}
}

// --- Bölüm uçları (ADR-0036) -------------------------------------------

// fakeSections, bölüm deposunun rota testleri için en küçük karşılığı.
//
// Sahiplik filtresini GERÇEKTEN uyguluyor: rota testleri uçların
// kayıtlı olduğunu sınıyor ama bir uç yanlışlıkla başka hesabın
// kaydını döndürüyorsa bunu burada görmek gerekiyor.
//
// Gövdesiz liste de taklit ediliyor (10 design → karar 4): gerçek depo
// gövdeyi projeksiyonla dışarıda bırakıyor.
type fakeSections struct {
	rows  map[string]domain.Section
	count int

	// notlar, NOT DEPOSUNUN KENDİSİ. Sahiplik yoklaması gerçek
	// adaptörün yaptığının aynısı: bölüm yazmadan önce "bu not var mı
	// ve bu kullanıcının mı" diye notlara soruyor
	// (infrastructure/section_repository.go → notSahibiMi).
	//
	// Ayrı bir `map[string]string` tutulsaydı testlerin notu İKİ yere
	// yazması gerekirdi ve biri unutulduğunda sahiplik yoklaması
	// sessizce yanlış cevap verirdi.
	notes *fakeNoteStore
}

func newFakeSections(notes *fakeNoteStore) *fakeSections {
	return &fakeSections{
		rows:  map[string]domain.Section{},
		notes: notes,
	}
}

func (f *fakeSections) find(userID, noteID, id string) (domain.Section, bool) {
	s, ok := f.rows[id]
	if !ok || s.UserID != userID || s.NoteID != noteID {
		return domain.Section{}, false
	}
	return s, true
}

func (f *fakeSections) notunkiler(userID, noteID string) []domain.Section {
	out := []domain.Section{}
	for _, s := range f.rows {
		if s.UserID == userID && s.NoteID == noteID {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Order < out[j].Order })
	return out
}

func (f *fakeSections) Create(
	ctx context.Context, userID, noteID string, s domain.Section,
) (string, error) {
	n, ok := f.notes.rows[noteID]
	if !ok || n.UserID != userID {
		return "", application.ErrNoteNotFound()
	}

	f.count++
	id := apiFakeIdentity(f.count)

	s.ID = id
	s.UserID = userID
	s.NoteID = noteID
	s.Order = len(f.notunkiler(userID, noteID))
	f.rows[id] = s
	return id, nil
}

func (f *fakeSections) ListByNote(
	ctx context.Context, userID, noteID string,
) ([]domain.Section, error) {
	out := []domain.Section{}
	for _, s := range f.notunkiler(userID, noteID) {
		s.Body = domain.Document{}
		s.Annotations = nil
		out = append(out, s)
	}
	return out, nil
}

func (f *fakeSections) CountByNote(
	ctx context.Context, userID, noteID string,
) (int, error) {
	return len(f.notunkiler(userID, noteID)), nil
}

func (f *fakeSections) FindByID(
	ctx context.Context, userID, noteID, id string,
) (domain.Section, error) {
	s, ok := f.find(userID, noteID, id)
	if !ok {
		return domain.Section{}, application.ErrSectionNotFound()
	}
	return s, nil
}

func (f *fakeSections) UpdateTitle(
	ctx context.Context, userID, noteID, id, title string,
) error {
	s, ok := f.find(userID, noteID, id)
	if !ok {
		return application.ErrSectionNotFound()
	}
	s.Title = title
	f.rows[id] = s
	return nil
}

func (f *fakeSections) UpdateBody(
	ctx context.Context, userID, noteID, id string,
	body domain.Document, removed []string,
) error {
	s, ok := f.find(userID, noteID, id)
	if !ok {
		return application.ErrSectionNotFound()
	}
	s.Body = body
	f.rows[id] = s
	return nil
}

func (f *fakeSections) Reorder(
	ctx context.Context, userID, noteID, id string, newOrder int,
) error {
	s, ok := f.find(userID, noteID, id)
	if !ok {
		return application.ErrSectionNotFound()
	}
	if newOrder < 0 || newOrder >= len(f.notunkiler(userID, noteID)) {
		return application.ErrSectionOrderInvalid()
	}
	s.Order = newOrder
	f.rows[id] = s
	return nil
}

func (f *fakeSections) Delete(
	ctx context.Context, userID, noteID, id string,
) error {
	if _, ok := f.find(userID, noteID, id); !ok {
		return application.ErrSectionNotFound()
	}
	delete(f.rows, id)
	return nil
}

func (f *fakeSections) DeleteByNote(
	ctx context.Context, userID, noteID string,
) error {
	for id, s := range f.rows {
		if s.UserID == userID && s.NoteID == noteID {
			delete(f.rows, id)
		}
	}
	return nil
}

var _ application.SectionRepository = (*fakeSections)(nil)

// Açıklama metotları: rota testleri uçların kayıtlı olduğunu sınıyor,
// yani her ucun karşılığı bir metot olmak zorunda. Davranış notun
// açıklamalarıyla aynı (`note-sections` spec'i).
func (f *fakeSections) findAnnotation(
	userID, noteID, sectionID, annotationID string,
) (domain.Section, int, error) {
	s, ok := f.find(userID, noteID, sectionID)
	if !ok {
		return domain.Section{}, 0, application.ErrSectionNotFound()
	}
	for i, a := range s.Annotations {
		if a.ID == annotationID {
			return s, i, nil
		}
	}
	return domain.Section{}, 0, application.ErrAnnotationNotFound()
}

func (f *fakeSections) AddAnnotation(
	ctx context.Context, userID, noteID, sectionID, selectedText string,
) (string, error) {
	s, ok := f.find(userID, noteID, sectionID)
	if !ok {
		return "", application.ErrSectionNotFound()
	}

	f.count++
	id := apiFakeIdentity(f.count)
	s.Annotations = append(s.Annotations, domain.Annotation{
		ID: id, SelectedText: selectedText,
	})
	f.rows[sectionID] = s
	return id, nil
}

// SetFormTurn, bölümdeki dil notunu yazar: yoksa ekler, varsa tazeler.
func (f *fakeSections) SetFormTurn(
	_ context.Context, userID, noteID, sectionID, annotationID string,
	form domain.Form,
) (string, error) {
	s, i, err := f.findAnnotation(userID, noteID, sectionID, annotationID)
	if err != nil {
		return "", err
	}

	for j := range s.Annotations[i].Turns {
		if s.Annotations[i].Turns[j].Kind == domain.TurnKindForm {
			copyOf := form
			s.Annotations[i].Turns[j].Form = &copyOf
			f.rows[sectionID] = s
			return s.Annotations[i].Turns[j].ID, nil
		}
	}

	f.count++
	id := apiFakeIdentity(f.count)
	copyOf := form
	s.Annotations[i].Turns = append(s.Annotations[i].Turns, domain.Turn{
		ID:   id,
		Seq:  domain.NextTurnSeq(s.Annotations[i]),
		Kind: domain.TurnKindForm,
		Form: &copyOf,
	})
	f.rows[sectionID] = s
	return id, nil
}

func (f *fakeSections) SetPartOrder(
	_ context.Context, userID, noteID, sectionID, annotationID string,
	order []string,
) error {
	s, i, err := f.findAnnotation(userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}
	s.Annotations[i].PartOrder = order
	f.rows[sectionID] = s
	return nil
}

func (f *fakeSections) AddTurn(
	ctx context.Context, userID, noteID, sectionID, annotationID string,
	payload domain.Document,
) (string, error) {
	s, i, err := f.findAnnotation(userID, noteID, sectionID, annotationID)
	if err != nil {
		return "", err
	}

	f.count++
	id := apiFakeIdentity(f.count)
	s.Annotations[i].Turns = append(s.Annotations[i].Turns, domain.Turn{
		ID:      id,
		Seq:     domain.NextTurnSeq(s.Annotations[i]),
		Kind:    domain.TurnKindFree,
		Payload: payload,
	})
	f.rows[sectionID] = s
	return id, nil
}

func (f *fakeSections) UpdateTurn(
	ctx context.Context, userID, noteID, sectionID, annotationID,
	turnID string, payload domain.Document,
) error {
	s, i, err := f.findAnnotation(userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}
	for j, tr := range s.Annotations[i].Turns {
		if tr.ID == turnID {
			s.Annotations[i].Turns[j].Payload = payload
			f.rows[sectionID] = s
			return nil
		}
	}
	return application.ErrTurnNotFound()
}

func (f *fakeSections) DeleteTurn(
	ctx context.Context, userID, noteID, sectionID, annotationID,
	turnID string,
) error {
	s, i, err := f.findAnnotation(userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}

	rest := []domain.Turn{}
	bulundu := false
	for _, tr := range s.Annotations[i].Turns {
		if tr.ID == turnID {
			bulundu = true
			continue
		}
		rest = append(rest, tr)
	}
	if !bulundu {
		return application.ErrTurnNotFound()
	}
	s.Annotations[i].Turns = rest
	f.rows[sectionID] = s
	return nil
}

func (f *fakeSections) AddTag(
	ctx context.Context, userID, noteID, sectionID, annotationID,
	tag string,
) error {
	s, i, err := f.findAnnotation(userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}
	for _, current := range s.Annotations[i].Tags {
		if current == tag {
			return nil
		}
	}
	s.Annotations[i].Tags = append(s.Annotations[i].Tags, tag)
	f.rows[sectionID] = s
	return nil
}

func (f *fakeSections) RemoveTag(
	ctx context.Context, userID, noteID, sectionID, annotationID,
	tag string,
) error {
	s, i, err := f.findAnnotation(userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}

	rest := []string{}
	for _, current := range s.Annotations[i].Tags {
		if current != tag {
			rest = append(rest, current)
		}
	}
	s.Annotations[i].Tags = rest
	f.rows[sectionID] = s
	return nil
}

var _ application.SectionAnnotations = (*fakeSections)(nil)

// --- Bölüm rotaları (ADR-0036) -----------------------------------------

// TestSectionRoutesAreRegistered, bölüm uçlarının gerçekten kayıtlı
// olduğunu doğrular.
//
// NİÇİN GEREKLİ: koruma testi (`cmd/server`) kayıtlı OLMAYAN bir yol
// için de 401 döndürüyor, çünkü koruma rota eşleşmesinden önce koşuyor.
// Yani rotalar hiç kaydedilmemiş olsa bile o test yeşil kalırdı. Burada
// oturum var, dolayısıyla 404 ile gerçek cevap ayırt ediliyor.
func TestSectionRoutesAreRegistered(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	not := notes.ekle(kullanici, title, "Deneme 1", domain.StatusToRead)

	code, body := req(t, app, http.MethodPost,
		"/api/v1/notes/"+not+"/sections", `{"title":"Giriş"}`)
	if code != http.StatusCreated {
		t.Fatalf("ekleme durumu %d, beklenen 201: %v", code, body)
	}

	// SIRAYI SUNUCU VERİYOR ve yanıtta dönüyor: istemci göndermiyor
	// (ADR-0036 madde 6).
	if body["order"] != float64(0) {
		t.Errorf("yanıt sırayı taşımıyor: %v", body)
	}
	if body["title"] != "Giriş" {
		t.Errorf("ad %v", body["title"])
	}

	section, _ := body["id"].(string)
	if section == "" {
		t.Fatalf("yanıt kimlik taşımıyor: %v", body)
	}

	path := "/api/v1/notes/" + not + "/sections/" + section

	uclar := []struct {
		yontem string
		path   string
		body   string
		beklen int
	}{
		{http.MethodGet, "/api/v1/notes/" + not + "/sections", "", 200},
		{http.MethodGet, path, "", 200},
		{http.MethodGet, path + "/referrers", "", 200},
		{http.MethodPatch, path + "/title", `{"title":"Yeni"}`, 200},
		{http.MethodPatch, path + "/body",
			`{"body":{"type":"doc","content":[]}}`, 200},
		{http.MethodPatch, path + "/order", `{"order":0}`, 200},
		{http.MethodPost, path + "/annotations",
			`{"selectedText":"cümle"}`, 201},
	}

	for _, u := range uclar {
		code, body := req(t, app, u.yontem, u.path, u.body)
		if code != u.beklen {
			t.Errorf("%s %s: durum %d, beklenen %d — %v",
				u.yontem, u.path, code, u.beklen, body)
		}
	}

	// Silme EN SONDA: yukarıdaki uçlar bölümü kullanıyor.
	if code, body := req(t, app, http.MethodDelete, path, ""); code != 204 {
		t.Errorf("silme durumu %d, beklenen 204 — %v", code, body)
	}
}

// TestSectionListIsBodyless, liste yanıtının gövde taşımadığını
// doğrular (10 design → karar 4).
func TestSectionListIsBodyless(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	not := notes.ekle(kullanici, title, "Deneme 1", domain.StatusToRead)

	_, added := req(t, app, http.MethodPost,
		"/api/v1/notes/"+not+"/sections", `{"title":"Giriş"}`)
	section, _ := added["id"].(string)

	govdeli := `{"body":{"type":"doc","content":[{"type":"paragraph",` +
		`"content":[{"type":"text","text":"gelmemeli"}]}]}}`
	if code, _ := req(t, app, http.MethodPatch,
		"/api/v1/notes/"+not+"/sections/"+section+"/body",
		govdeli); code != 200 {
		t.Fatalf("gövde yazılamadı: %d", code)
	}

	_, rows := req(t, app, http.MethodGet,
		"/api/v1/notes/"+not+"/sections", "")

	lines, _ := rows["sections"].([]any)
	if len(lines) != 1 {
		t.Fatalf("%d bölüm döndü: %v", len(lines), rows)
	}

	line, _ := lines[0].(map[string]any)
	// `body` ALANI HİÇ YOK: liste yanıtı ayrı bir tip
	// (`SectionSummaryResponse`) ve içinde gövde alanı tanımlı değil.
	if _, found := line["body"]; found {
		t.Errorf("liste gövde taşıyor: %v", line)
	}
	if line["title"] != "Giriş" {
		t.Errorf("ad gelmedi: %v", line)
	}
}

// TestSectionRouteDoesNotSwallowTheNoteRoute, iki ucun birbirini
// yutmadığını doğrular.
//
// `/notes/:id/sections` ile `/notes/:id` aynı önekte. Sıra yanlış
// olsaydı biri diğerini yutardı — `counts` ucunda tam bu yaşandı
// (TestCountsRouteIsNotSwallowedByTheIDRoute).
func TestSectionRouteDoesNotSwallowTheNoteRoute(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	not := notes.ekle(kullanici, title, "Deneme 1", domain.StatusToRead)

	if code, body := req(t, app, http.MethodGet,
		"/api/v1/notes/"+not, ""); code != 200 {
		t.Fatalf("not ucu bozuldu: %d — %v", code, body)
	}
	if code, body := req(t, app, http.MethodGet,
		"/api/v1/notes/"+not+"/sections", ""); code != 200 {
		t.Fatalf("bölüm ucu bozuldu: %d — %v", code, body)
	}
}

// TestSectionAnnotationRoutesAreRegistered, bölümün açıklama uçlarının
// kayıtlı olduğunu doğrular.
func TestSectionAnnotationRoutesAreRegistered(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	not := notes.ekle(kullanici, title, "Deneme 1", domain.StatusToRead)

	_, added := req(t, app, http.MethodPost,
		"/api/v1/notes/"+not+"/sections", `{"title":"Giriş"}`)
	section, _ := added["id"].(string)
	path := "/api/v1/notes/" + not + "/sections/" + section

	_, resp := req(t, app, http.MethodPost, path+"/annotations",
		`{"selectedText":"işaretli cümle"}`)
	aid := firstAnnotationID(t, resp)

	_, halkali := req(t, app, http.MethodPost,
		path+"/annotations/"+aid+"/turns",
		`{"payload":{"type":"doc","content":[{"type":"paragraph",`+
			`"content":[{"type":"text","text":"yazı"}]}]}}`)
	tid := firstTurnID(t, halkali)

	uclar := []struct {
		yontem string
		path   string
		body   string
		beklen int
	}{
		// BOŞ HALKA GÖNDERİLMİYOR: halka boş olamaz ve sunucu 400
		// döndürüyor. İlk yazımda boş gönderiliyordu ve test 500
		// yakaladı — gerçek hata eşleyicide ortaya çıktı.
		{http.MethodPatch, path + "/annotations/" + aid + "/turns/" + tid,
			`{"payload":{"type":"doc","content":[{"type":"paragraph",` +
				`"content":[{"type":"text","text":"yeni yazı"}]}]}}`, 200},
		{http.MethodPost, path + "/annotations/" + aid + "/tags",
			`{"tag":"Aggregate"}`, 201},
		{http.MethodDelete,
			path + "/annotations/" + aid + "/tags/Aggregate", "", 200},
		{http.MethodDelete,
			path + "/annotations/" + aid + "/turns/" + tid, "", 200},
	}

	for _, u := range uclar {
		code, body := req(t, app, u.yontem, u.path, u.body)
		if code != u.beklen {
			t.Errorf("%s %s: durum %d, beklenen %d — %v",
				u.yontem, u.path, code, u.beklen, body)
		}
	}
}

// ilkAciklamaKimligi, yanıttaki ilk açıklamanın kimliğini döner.
func firstAnnotationID(t *testing.T, body map[string]any) string {
	t.Helper()

	rows, _ := body["annotations"].([]any)
	if len(rows) == 0 {
		t.Fatalf("yanıtta açıklama yok: %v", body)
	}
	first, _ := rows[0].(map[string]any)
	id, _ := first["id"].(string)
	if id == "" {
		t.Fatalf("açıklama kimliği yok: %v", first)
	}
	return id
}

// TestSectionErrorsAreMappedNotLeakedAs500, bölüm uçlarının domain
// hatalarını DOĞRU KODLA döndürdüğünü doğrular.
//
// BU TEST BİR HATADAN DOĞDU. `FromSectionDomainError` ilk yazımda
// notun eşleyicisinin kopyasıydı ve halka/etiket dalları yazılmamıştı:
// boş bir halka 400 yerine 500 dönüyordu — ham domain hatası dışa
// sızıyordu.
//
// Düzeltme paylaşılan kısmı `FromNoteDomainError`'a devretmek oldu. Bu
// test o devretmeyi KORUYOR: devretme sökülürse buradaki durumların
// hepsi 500'e düşer.
func TestSectionErrorsAreMappedNotLeakedAs500(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	not := notes.ekle(kullanici, title, "Deneme 1", domain.StatusToRead)

	_, added := req(t, app, http.MethodPost,
		"/api/v1/notes/"+not+"/sections", `{"title":"Giriş"}`)
	section, _ := added["id"].(string)
	path := "/api/v1/notes/" + not + "/sections/" + section

	_, resp := req(t, app, http.MethodPost, path+"/annotations",
		`{"selectedText":"işaretli cümle"}`)
	aid := firstAnnotationID(t, resp)

	durumlar := []struct {
		name   string
		yontem string
		path   string
		body   string
		code   string
	}{
		{
			name:   "boş halka",
			yontem: http.MethodPost,
			path:   path + "/annotations/" + aid + "/turns",
			body:   `{"payload":{"type":"doc","content":[]}}`,
			code:   "annotation.turn_invalid",
		},
		{
			name:   "boş işaretli metin",
			yontem: http.MethodPost,
			path:   path + "/annotations",
			body:   `{"selectedText":"   "}`,
			code:   "annotation.selected_text_invalid",
		},
		{
			name:   "boş etiket adı",
			yontem: http.MethodPost,
			path:   path + "/annotations/" + aid + "/tags",
			body:   `{"tag":"  "}`,
			code:   "annotation.tag_invalid",
		},
		{
			name:   "boş bölüm adı",
			yontem: http.MethodPatch,
			path:   path + "/title",
			body:   `{"title":"  "}`,
			code:   "section.title_invalid",
		},
		{
			name:   "aralık dışı sıra",
			yontem: http.MethodPatch,
			path:   path + "/order",
			body:   `{"order":99}`,
			code:   "section.order_invalid",
		},
	}

	for _, d := range durumlar {
		code, body := req(t, app, d.yontem, d.path, d.body)

		if code >= 500 {
			t.Errorf("%s: durum %d — domain hatası eşlenmeden sızdı: %v",
				d.name, code, body)
			continue
		}
		if body["code"] != d.code {
			t.Errorf("%s: kod %v, beklenen %q", d.name, body["code"], d.code)
		}
	}
}

func (f *fakeSections) FindReferrers(
	ctx context.Context, userID, noteID, sectionID string,
) ([]application.SectionReferrer, error) {
	out := []application.SectionReferrer{}
	for _, s := range f.notunkiler(userID, noteID) {
		if s.ID == sectionID {
			continue
		}
		if n := domain.CountSectionRefs(s.Body, sectionID); n > 0 {
			out = append(out, application.SectionReferrer{
				SectionID: s.ID, Title: s.Title, Count: n,
			})
		}
	}
	return out, nil
}

func (f *fakeSections) StripRefs(
	ctx context.Context, userID, noteID, sectionID string,
) error {
	for _, s := range f.notunkiler(userID, noteID) {
		clean, changed := domain.StripSectionRefs(s.Body, sectionID)
		if !changed {
			continue
		}
		s.Body = clean
		f.rows[s.ID] = s
	}
	return nil
}

// apiSahteKimlik, veritabanının ürettiğiyle AYNI BİÇİMDE kimlik
// üretir: 24 küçük harf onaltılık karakter.
//
// Gövdedeki bölüm referansı işareti hedefinin biçimini doğruluyor
// (domain → ValidSectionID) ve biçimi bozuk olan işaret ATILIYOR.
// "bolum-1" gibi kimlikler referans kurgularını sessizce düşürüyordu.
func apiFakeIdentity(n int) string {
	return fmt.Sprintf("%024x", n)
}

// sahteOzet, defter özeti okuyucusunun rota testi için en küçük
// karşılığı. Dönen sayılar, isteğin gerçekten bu handler'a geldiğini
// başka hiçbir uçla karışmayacak biçimde işaretliyor.
type fakeSummary struct{}

func (fakeSummary) Summary(
	_ context.Context, _ string,
) (application.DeskSummary, error) {
	return application.DeskSummary{
		Notes: 7, Topics: 3, Annotations: 11, Tags: 5,
	}, nil
}

// TestSummaryRouteIsNotSwallowedByTheIDRoute, /notes/summary adresinin
// ÖZET handler'ına gittiğini doğrular.
//
// Aynı tuzak /notes/search'te bir kez kuruldu: rota /:id'den sonra
// kaydedilince "summary" bir not kimliği sanılır ve uç "Not bulunamadı"
// döndürür. Birim testleri bunu yakalamaz — handler kendi testinde doğru
// çalışıyordur, ona hiç gelinmez.
func TestSummaryRouteIsNotSwallowedByTheIDRoute(t *testing.T) {
	app, _, _ := notUygulama(t)

	res, err := app.Test(httptest.NewRequest(http.MethodGet,
		"/api/v1/notes/summary", nil))
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("özet ucu %d döndü, beklenen 200 — "+
			"rota /:id tarafından yutulmuş olabilir", res.StatusCode)
	}

	var answer application.DeskSummaryResponse
	if err := json.NewDecoder(res.Body).Decode(&answer); err != nil {
		t.Fatalf("yanıt çözülemedi: %v", err)
	}
	_ = res.Body.Close()

	if answer.Notes != 7 || answer.Topics != 3 ||
		answer.Annotations != 11 || answer.Tags != 5 {
		t.Errorf("istek başka bir handler'a gitmiş: %+v", answer)
	}
}
