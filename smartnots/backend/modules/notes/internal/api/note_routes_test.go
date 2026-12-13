// ROL:     DRIVING ADAPTER
//          Not uçlarının testleri: durum kodları, rota sırası ve yanıt
//          gövdesinde hangi alanların GÖRÜNMEDİĞİ.
// KALIP:   Test Double (Fake)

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
	_ context.Context, userID, id string,
	body domain.Document, giden []string,
) error {
	return f.set(userID, id, func(n *domain.Note) {
		n.Body = body
		if len(giden) > 0 {
			sil := make(map[string]bool, len(giden))
			for _, g := range giden {
				sil[g] = true
			}
			var kalan []domain.Annotation
			for _, a := range n.Annotations {
				if !sil[a.ID] {
					kalan = append(kalan, a)
				}
			}
			n.Annotations = kalan
		}
	})
}

func (f *fakeNoteStore) AddSource(
	_ context.Context, userID, id string, s domain.Source,
) (domain.Source, error) {
	f.sayac++
	s.ID = fmt.Sprintf("kaynak-%d", f.sayac)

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
		kalan := make([]domain.Source, 0, len(n.Sources))
		for _, s := range n.Sources {
			if s.ID == sourceID {
				bulundu = true
				continue
			}
			kalan = append(kalan, s)
		}
		n.Sources = kalan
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
	sayac := &fakeNotes{sayilar: map[string]int{}}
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
				DeleteTopic:   command.NewDeleteTopicHandler(topics, sayac),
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
				ListTags:            query.NewListTagsHandler(sahteEtiketler{}),
				GetTag:              query.NewGetTagHandler(sahteEtiketler{}),
				CountNotes:          query.NewCountNotesHandler(notes),
				ListSections:        query.NewListSectionsHandler(sections),
				GetSection:          query.NewGetSectionHandler(sections),
				ListSectionReferrers: query.NewListSectionReferrersHandler(
					sections),
				SearchNotes: query.NewSearchNotesHandler(sahteArama{}),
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

// TestSourceEndpointsAreWired, kaynak uçlarının bağlı olduğunu
// doğrular.
//
// Eski `PATCH /:id/source` ucu KALKTI: tek bir adresi değiştiren bir
// uç, listeye eklemeyi ve listeden çıkarmayı anlatamıyor
// (07 design → karar 18).
func TestSourceEndpointsAreWired(t *testing.T) {
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	id := notes.ekle(kullanici, baslik, "Not", domain.StatusToRead)

	kod, govde := istek(t, app, http.MethodPost,
		"/api/v1/notes/"+id+"/sources",
		`{"url":"https://example.com/x","label":"Makale"}`)
	if kod != http.StatusCreated {
		t.Fatalf("ekleme durumu %d, beklenen 201 (gövde: %v)", kod, govde)
	}

	kaynaklar, _ := govde["sources"].([]any)
	if len(kaynaklar) != 1 {
		t.Fatalf("%d kaynak döndü, beklenen 1", len(kaynaklar))
	}

	ilk, _ := kaynaklar[0].(map[string]any)
	sid, _ := ilk["id"].(string)
	if sid == "" {
		t.Fatal("kaynak kimliği dönmedi")
	}

	kod, govde = istek(t, app, http.MethodDelete,
		"/api/v1/notes/"+id+"/sources/"+sid, "")
	if kod != http.StatusOK {
		t.Fatalf("silme durumu %d, beklenen 200 (gövde: %v)", kod, govde)
	}

	kalan, _ := govde["sources"].([]any)
	if len(kalan) != 0 {
		t.Errorf("%d kaynak kaldı, beklenen 0", len(kalan))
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

// --- Açıklama (07, grup 5) ---
//
// Rota testlerinin sorusu "istek doğru handler'a mı gidiyor ve yanıt
// kodu doğru mu". Taklit o yüzden sade tutuldu ama sahipliği GERÇEKTEN
// uyguluyor — yoksa 404 davranışı sınanamazdı.

func (f *fakeNoteStore) AddAnnotation(
	_ context.Context, userID, noteID, selectedText string,
) (string, error) {
	f.sayac++
	id := fmt.Sprintf("%024d", f.sayac)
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
	f.sayac++
	id := fmt.Sprintf("t%d", f.sayac)
	bulundu := false

	err := f.set(userID, noteID, func(n *domain.Note) {
		for i := range n.Annotations {
			if n.Annotations[i].ID != annotationID {
				continue
			}
			bulundu = true
			for j := range n.Annotations[i].Turns {
				if n.Annotations[i].Turns[j].Kind == domain.TurnKindForm {
					kopya := form
					n.Annotations[i].Turns[j].Form = &kopya
					id = n.Annotations[i].Turns[j].ID
					return
				}
			}
			kopya := form
			n.Annotations[i].Turns = append(n.Annotations[i].Turns,
				domain.Turn{
					ID:   id,
					Seq:  domain.NextTurnSeq(n.Annotations[i]),
					Kind: domain.TurnKindForm,
					Form: &kopya,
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
	f.sayac++
	id := fmt.Sprintf("t%d", f.sayac)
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
			var kalan []domain.Turn
			for _, t := range n.Annotations[i].Turns {
				if t.ID == turnID {
					bulundu = true
					continue
				}
				kalan = append(kalan, t)
			}
			n.Annotations[i].Turns = kalan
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
	baslik := baslikAc(t, topics, "Yazılım")
	id := notes.ekle(kullanici, baslik, "Not", domain.StatusToRead)

	kod, govde := istek(t, app, http.MethodPost,
		"/api/v1/notes/"+id+"/annotations",
		`{"selectedText":"Aggregate"}`)

	if kod != http.StatusCreated {
		t.Fatalf("durum kodu %d, beklenen 201 (gövde: %v)", kod, govde)
	}

	// Yanıt NOTUN TAMAMI: istemci gövdeye işareti koyabilmek için
	// açıklamanın kimliğine ihtiyaç duyuyor.
	anots, ok := govde["annotations"].([]any)
	if !ok || len(anots) != 1 {
		t.Fatalf("yanıt açıklamayı taşımıyor: %v", govde)
	}
	ilk, _ := anots[0].(map[string]any)
	if ilk["id"] == "" || ilk["id"] == nil {
		t.Errorf("açıklama kimliği yok: %v", ilk)
	}
}

func TestEmptySelectedTextIsRejected(t *testing.T) {
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	id := notes.ekle(kullanici, baslik, "Not", domain.StatusToRead)

	kod, govde := istek(t, app, http.MethodPost,
		"/api/v1/notes/"+id+"/annotations", `{"selectedText":"   "}`)

	if kod != http.StatusBadRequest {
		t.Fatalf("durum kodu %d, beklenen 400 (gövde: %v)", kod, govde)
	}
	if govde["code"] != "annotation.selected_text_invalid" {
		t.Errorf("hata kodu %v", govde["code"])
	}
}

func TestTurnRoutesAreRegistered(t *testing.T) {
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	id := notes.ekle(kullanici, baslik, "Not", domain.StatusToRead)

	// Açıklama uçtan açılıyor: kimliği de oradan öğreniyoruz.
	_, govde := istek(t, app, http.MethodPost,
		"/api/v1/notes/"+id+"/annotations", `{"selectedText":"Aggregate"}`)
	anots, _ := govde["annotations"].([]any)
	if len(anots) == 0 {
		t.Fatal("test kurgusu: açıklama açılamadı")
	}
	ilk, _ := anots[0].(map[string]any)
	anotID, _ := ilk["id"].(string)

	temel := "/api/v1/notes/" + id + "/annotations/" + anotID + "/turns"
	payload := `{"payload":{"type":"doc","content":[{"type":"paragraph",` +
		`"content":[{"type":"text","text":"tek transaction"}]}]}}`

	// 201: yeni bir halka doğuyor.
	kod, govde := istek(t, app, http.MethodPost, temel, payload)
	if kod != http.StatusCreated {
		t.Fatalf("halka ekleme durumu %d, beklenen 201 (gövde: %v)", kod, govde)
	}

	turnID := ilkHalkaKimligi(t, govde)

	// 200: güncelleme ipliğin yeni hâlini döndürüyor.
	kod, govde = istek(t, app, http.MethodPatch, temel+"/"+turnID, payload)
	if kod != http.StatusOK {
		t.Fatalf("halka güncelleme durumu %d, beklenen 200 (gövde: %v)", kod, govde)
	}

	// 200, 204 DEĞİL: halka silindikten sonra ipliğin kalan hâli
	// dönüyor ve istemci onu çiziyor.
	kod, govde = istek(t, app, http.MethodDelete, temel+"/"+turnID, "")
	if kod != http.StatusOK {
		t.Fatalf("halka silme durumu %d, beklenen 200 (gövde: %v)", kod, govde)
	}
}

// ilkHalkaKimligi, yanıttaki ilk açıklamanın ilk halkasının kimliği.
func ilkHalkaKimligi(t *testing.T, govde map[string]any) string {
	t.Helper()

	anots, _ := govde["annotations"].([]any)
	if len(anots) == 0 {
		t.Fatalf("yanıt açıklama taşımıyor: %v", govde)
	}
	ilk, _ := anots[0].(map[string]any)
	turns, _ := ilk["turns"].([]any)
	if len(turns) == 0 {
		t.Fatalf("yanıt halka taşımıyor: %v", ilk)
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
	baslik := baslikAc(t, topics, "Yazılım")
	id := notes.ekle(kullanici, baslik, "Not", domain.StatusToRead)

	// İçerik GEÇERLİ olmak zorunda: handler önce halkanın kurallarını
	// doğruluyor, sonra açıklamayı arıyor. Boş içerik gönderilse 400
	// dönerdi ve bu test 404'ü hiç sınamazdı.
	kod, govde := istek(t, app, http.MethodPost,
		"/api/v1/notes/"+id+"/annotations/yok/turns",
		`{"payload":{"type":"doc","content":[{"type":"paragraph",`+
			`"content":[{"type":"text","text":"içerik"}]}]}}`)

	// 404, 403 DEĞİL: kaydın var olup olmadığı sızdırılmıyor
	// (ADR-0012).
	if kod != http.StatusNotFound {
		t.Fatalf("durum kodu %d, beklenen 404 (gövde: %v)", kod, govde)
	}
}

func TestEmptyTurnIsRejected(t *testing.T) {
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	id := notes.ekle(kullanici, baslik, "Not", domain.StatusToRead)

	_, govde := istek(t, app, http.MethodPost,
		"/api/v1/notes/"+id+"/annotations", `{"selectedText":"Aggregate"}`)
	anots, _ := govde["annotations"].([]any)
	ilk, _ := anots[0].(map[string]any)
	anotID, _ := ilk["id"].(string)

	kod, govde := istek(t, app, http.MethodPost,
		"/api/v1/notes/"+id+"/annotations/"+anotID+"/turns",
		`{"payload":{"type":"doc","content":[]}}`)

	if kod != http.StatusBadRequest {
		t.Fatalf("durum kodu %d, beklenen 400 (gövde: %v)", kod, govde)
	}
	if govde["code"] != "annotation.turn_invalid" {
		t.Errorf("hata kodu %v", govde["code"])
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
			kalan := make([]string, 0, len(n.Annotations[i].Tags))
			for _, m := range n.Annotations[i].Tags {
				if m != tag {
					kalan = append(kalan, m)
				}
			}
			n.Annotations[i].Tags = kalan
		}
	})
}

// sahteEtiketler, etiket uçlarının bağlı olduğunu sınamaya yeten
// en küçük taklit. Toplamanın kendisi depo testlerinde, gerçek
// MongoDB'ye karşı sınanıyor.
type sahteEtiketler struct{}

func (sahteEtiketler) ListTags(
	_ context.Context, _ string,
) ([]application.TagCount, error) {
	return []application.TagCount{{Tag: "aggregate", Count: 2}}, nil
}

func (sahteEtiketler) FindByTag(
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
type sahteArama struct{}

func (sahteArama) Search(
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

	var cevap application.SearchResponse
	if err := json.NewDecoder(res.Body).Decode(&cevap); err != nil {
		t.Fatalf("yanıt çözülemedi: %v", err)
	}
	_ = res.Body.Close()

	if len(cevap.Hits) != 1 {
		t.Fatalf("yanıt arama yanıtı değil: %+v", cevap)
	}
	if cevap.Hits[0].NoteTitle != "arama handler'ina ulasildi" {
		t.Errorf("istek başka bir handler'a gitmiş: %+v", cevap.Hits[0])
	}
	// Kapsam ve söz handler'a GEÇİYOR: sorgu dizisi bağlanıyor.
	if cevap.Hits[0].TopicName != "body" || cevap.Hits[0].Snippet != "aggregate" {
		t.Errorf("sorgu dizisi handler'a geçmedi: %+v", cevap.Hits[0])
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
	sayac int

	// notlar, NOT DEPOSUNUN KENDİSİ. Sahiplik yoklaması gerçek
	// adaptörün yaptığının aynısı: bölüm yazmadan önce "bu not var mı
	// ve bu kullanıcının mı" diye notlara soruyor
	// (infrastructure/section_repository.go → notSahibiMi).
	//
	// Ayrı bir `map[string]string` tutulsaydı testlerin notu İKİ yere
	// yazması gerekirdi ve biri unutulduğunda sahiplik yoklaması
	// sessizce yanlış cevap verirdi.
	notlar *fakeNoteStore
}

func newFakeSections(notlar *fakeNoteStore) *fakeSections {
	return &fakeSections{
		rows:   map[string]domain.Section{},
		notlar: notlar,
	}
}

func (f *fakeSections) bul(userID, noteID, id string) (domain.Section, bool) {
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
	n, ok := f.notlar.rows[noteID]
	if !ok || n.UserID != userID {
		return "", application.ErrNoteNotFound()
	}

	f.sayac++
	id := apiSahteKimlik(f.sayac)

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
	s, ok := f.bul(userID, noteID, id)
	if !ok {
		return domain.Section{}, application.ErrSectionNotFound()
	}
	return s, nil
}

func (f *fakeSections) UpdateTitle(
	ctx context.Context, userID, noteID, id, title string,
) error {
	s, ok := f.bul(userID, noteID, id)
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
	s, ok := f.bul(userID, noteID, id)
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
	s, ok := f.bul(userID, noteID, id)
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
	if _, ok := f.bul(userID, noteID, id); !ok {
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
func (f *fakeSections) aciklamaBul(
	userID, noteID, sectionID, annotationID string,
) (domain.Section, int, error) {
	s, ok := f.bul(userID, noteID, sectionID)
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
	s, ok := f.bul(userID, noteID, sectionID)
	if !ok {
		return "", application.ErrSectionNotFound()
	}

	f.sayac++
	id := apiSahteKimlik(f.sayac)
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
	s, i, err := f.aciklamaBul(userID, noteID, sectionID, annotationID)
	if err != nil {
		return "", err
	}

	for j := range s.Annotations[i].Turns {
		if s.Annotations[i].Turns[j].Kind == domain.TurnKindForm {
			kopya := form
			s.Annotations[i].Turns[j].Form = &kopya
			f.rows[sectionID] = s
			return s.Annotations[i].Turns[j].ID, nil
		}
	}

	f.sayac++
	id := apiSahteKimlik(f.sayac)
	kopya := form
	s.Annotations[i].Turns = append(s.Annotations[i].Turns, domain.Turn{
		ID:   id,
		Seq:  domain.NextTurnSeq(s.Annotations[i]),
		Kind: domain.TurnKindForm,
		Form: &kopya,
	})
	f.rows[sectionID] = s
	return id, nil
}

func (f *fakeSections) SetPartOrder(
	_ context.Context, userID, noteID, sectionID, annotationID string,
	order []string,
) error {
	s, i, err := f.aciklamaBul(userID, noteID, sectionID, annotationID)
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
	s, i, err := f.aciklamaBul(userID, noteID, sectionID, annotationID)
	if err != nil {
		return "", err
	}

	f.sayac++
	id := apiSahteKimlik(f.sayac)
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
	s, i, err := f.aciklamaBul(userID, noteID, sectionID, annotationID)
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
	s, i, err := f.aciklamaBul(userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}

	kalan := []domain.Turn{}
	bulundu := false
	for _, tr := range s.Annotations[i].Turns {
		if tr.ID == turnID {
			bulundu = true
			continue
		}
		kalan = append(kalan, tr)
	}
	if !bulundu {
		return application.ErrTurnNotFound()
	}
	s.Annotations[i].Turns = kalan
	f.rows[sectionID] = s
	return nil
}

func (f *fakeSections) AddTag(
	ctx context.Context, userID, noteID, sectionID, annotationID,
	tag string,
) error {
	s, i, err := f.aciklamaBul(userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}
	for _, mevcut := range s.Annotations[i].Tags {
		if mevcut == tag {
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
	s, i, err := f.aciklamaBul(userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}

	kalan := []string{}
	for _, mevcut := range s.Annotations[i].Tags {
		if mevcut != tag {
			kalan = append(kalan, mevcut)
		}
	}
	s.Annotations[i].Tags = kalan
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
	baslik := baslikAc(t, topics, "Yazılım")
	not := notes.ekle(kullanici, baslik, "Deneme 1", domain.StatusToRead)

	kod, govde := istek(t, app, http.MethodPost,
		"/api/v1/notes/"+not+"/sections", `{"title":"Giriş"}`)
	if kod != http.StatusCreated {
		t.Fatalf("ekleme durumu %d, beklenen 201: %v", kod, govde)
	}

	// SIRAYI SUNUCU VERİYOR ve yanıtta dönüyor: istemci göndermiyor
	// (ADR-0036 madde 6).
	if govde["order"] != float64(0) {
		t.Errorf("yanıt sırayı taşımıyor: %v", govde)
	}
	if govde["title"] != "Giriş" {
		t.Errorf("ad %v", govde["title"])
	}

	bolum, _ := govde["id"].(string)
	if bolum == "" {
		t.Fatalf("yanıt kimlik taşımıyor: %v", govde)
	}

	yol := "/api/v1/notes/" + not + "/sections/" + bolum

	uclar := []struct {
		yontem string
		yol    string
		govde  string
		beklen int
	}{
		{http.MethodGet, "/api/v1/notes/" + not + "/sections", "", 200},
		{http.MethodGet, yol, "", 200},
		{http.MethodGet, yol + "/referrers", "", 200},
		{http.MethodPatch, yol + "/title", `{"title":"Yeni"}`, 200},
		{http.MethodPatch, yol + "/body",
			`{"body":{"type":"doc","content":[]}}`, 200},
		{http.MethodPatch, yol + "/order", `{"order":0}`, 200},
		{http.MethodPost, yol + "/annotations",
			`{"selectedText":"cümle"}`, 201},
	}

	for _, u := range uclar {
		kod, govde := istek(t, app, u.yontem, u.yol, u.govde)
		if kod != u.beklen {
			t.Errorf("%s %s: durum %d, beklenen %d — %v",
				u.yontem, u.yol, kod, u.beklen, govde)
		}
	}

	// Silme EN SONDA: yukarıdaki uçlar bölümü kullanıyor.
	if kod, govde := istek(t, app, http.MethodDelete, yol, ""); kod != 204 {
		t.Errorf("silme durumu %d, beklenen 204 — %v", kod, govde)
	}
}

// TestSectionListIsBodyless, liste yanıtının gövde taşımadığını
// doğrular (10 design → karar 4).
func TestSectionListIsBodyless(t *testing.T) {
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	not := notes.ekle(kullanici, baslik, "Deneme 1", domain.StatusToRead)

	_, eklenen := istek(t, app, http.MethodPost,
		"/api/v1/notes/"+not+"/sections", `{"title":"Giriş"}`)
	bolum, _ := eklenen["id"].(string)

	govdeli := `{"body":{"type":"doc","content":[{"type":"paragraph",` +
		`"content":[{"type":"text","text":"gelmemeli"}]}]}}`
	if kod, _ := istek(t, app, http.MethodPatch,
		"/api/v1/notes/"+not+"/sections/"+bolum+"/body",
		govdeli); kod != 200 {
		t.Fatalf("gövde yazılamadı: %d", kod)
	}

	_, liste := istek(t, app, http.MethodGet,
		"/api/v1/notes/"+not+"/sections", "")

	satirlar, _ := liste["sections"].([]any)
	if len(satirlar) != 1 {
		t.Fatalf("%d bölüm döndü: %v", len(satirlar), liste)
	}

	satir, _ := satirlar[0].(map[string]any)
	// `body` ALANI HİÇ YOK: liste yanıtı ayrı bir tip
	// (`SectionSummaryResponse`) ve içinde gövde alanı tanımlı değil.
	if _, varMi := satir["body"]; varMi {
		t.Errorf("liste gövde taşıyor: %v", satir)
	}
	if satir["title"] != "Giriş" {
		t.Errorf("ad gelmedi: %v", satir)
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
	baslik := baslikAc(t, topics, "Yazılım")
	not := notes.ekle(kullanici, baslik, "Deneme 1", domain.StatusToRead)

	if kod, govde := istek(t, app, http.MethodGet,
		"/api/v1/notes/"+not, ""); kod != 200 {
		t.Fatalf("not ucu bozuldu: %d — %v", kod, govde)
	}
	if kod, govde := istek(t, app, http.MethodGet,
		"/api/v1/notes/"+not+"/sections", ""); kod != 200 {
		t.Fatalf("bölüm ucu bozuldu: %d — %v", kod, govde)
	}
}

// TestSectionAnnotationRoutesAreRegistered, bölümün açıklama uçlarının
// kayıtlı olduğunu doğrular.
func TestSectionAnnotationRoutesAreRegistered(t *testing.T) {
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	not := notes.ekle(kullanici, baslik, "Deneme 1", domain.StatusToRead)

	_, eklenen := istek(t, app, http.MethodPost,
		"/api/v1/notes/"+not+"/sections", `{"title":"Giriş"}`)
	bolum, _ := eklenen["id"].(string)
	yol := "/api/v1/notes/" + not + "/sections/" + bolum

	_, yanit := istek(t, app, http.MethodPost, yol+"/annotations",
		`{"selectedText":"işaretli cümle"}`)
	aid := ilkAciklamaKimligi(t, yanit)

	_, halkali := istek(t, app, http.MethodPost,
		yol+"/annotations/"+aid+"/turns",
		`{"payload":{"type":"doc","content":[{"type":"paragraph",`+
			`"content":[{"type":"text","text":"yazı"}]}]}}`)
	tid := ilkHalkaKimligi(t, halkali)

	uclar := []struct {
		yontem string
		yol    string
		govde  string
		beklen int
	}{
		// BOŞ HALKA GÖNDERİLMİYOR: halka boş olamaz ve sunucu 400
		// döndürüyor. İlk yazımda boş gönderiliyordu ve test 500
		// yakaladı — gerçek hata eşleyicide ortaya çıktı.
		{http.MethodPatch, yol + "/annotations/" + aid + "/turns/" + tid,
			`{"payload":{"type":"doc","content":[{"type":"paragraph",` +
				`"content":[{"type":"text","text":"yeni yazı"}]}]}}`, 200},
		{http.MethodPost, yol + "/annotations/" + aid + "/tags",
			`{"tag":"Aggregate"}`, 201},
		{http.MethodDelete,
			yol + "/annotations/" + aid + "/tags/Aggregate", "", 200},
		{http.MethodDelete,
			yol + "/annotations/" + aid + "/turns/" + tid, "", 200},
	}

	for _, u := range uclar {
		kod, govde := istek(t, app, u.yontem, u.yol, u.govde)
		if kod != u.beklen {
			t.Errorf("%s %s: durum %d, beklenen %d — %v",
				u.yontem, u.yol, kod, u.beklen, govde)
		}
	}
}

// ilkAciklamaKimligi, yanıttaki ilk açıklamanın kimliğini döner.
func ilkAciklamaKimligi(t *testing.T, govde map[string]any) string {
	t.Helper()

	liste, _ := govde["annotations"].([]any)
	if len(liste) == 0 {
		t.Fatalf("yanıtta açıklama yok: %v", govde)
	}
	ilk, _ := liste[0].(map[string]any)
	id, _ := ilk["id"].(string)
	if id == "" {
		t.Fatalf("açıklama kimliği yok: %v", ilk)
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
	baslik := baslikAc(t, topics, "Yazılım")
	not := notes.ekle(kullanici, baslik, "Deneme 1", domain.StatusToRead)

	_, eklenen := istek(t, app, http.MethodPost,
		"/api/v1/notes/"+not+"/sections", `{"title":"Giriş"}`)
	bolum, _ := eklenen["id"].(string)
	yol := "/api/v1/notes/" + not + "/sections/" + bolum

	_, yanit := istek(t, app, http.MethodPost, yol+"/annotations",
		`{"selectedText":"işaretli cümle"}`)
	aid := ilkAciklamaKimligi(t, yanit)

	durumlar := []struct {
		ad     string
		yontem string
		yol    string
		govde  string
		kod    string
	}{
		{
			ad:     "boş halka",
			yontem: http.MethodPost,
			yol:    yol + "/annotations/" + aid + "/turns",
			govde:  `{"payload":{"type":"doc","content":[]}}`,
			kod:    "annotation.turn_invalid",
		},
		{
			ad:     "boş işaretli metin",
			yontem: http.MethodPost,
			yol:    yol + "/annotations",
			govde:  `{"selectedText":"   "}`,
			kod:    "annotation.selected_text_invalid",
		},
		{
			ad:     "boş etiket adı",
			yontem: http.MethodPost,
			yol:    yol + "/annotations/" + aid + "/tags",
			govde:  `{"tag":"  "}`,
			kod:    "annotation.tag_invalid",
		},
		{
			ad:     "boş bölüm adı",
			yontem: http.MethodPatch,
			yol:    yol + "/title",
			govde:  `{"title":"  "}`,
			kod:    "section.title_invalid",
		},
		{
			ad:     "aralık dışı sıra",
			yontem: http.MethodPatch,
			yol:    yol + "/order",
			govde:  `{"order":99}`,
			kod:    "section.order_invalid",
		},
	}

	for _, d := range durumlar {
		kod, govde := istek(t, app, d.yontem, d.yol, d.govde)

		if kod >= 500 {
			t.Errorf("%s: durum %d — domain hatası eşlenmeden sızdı: %v",
				d.ad, kod, govde)
			continue
		}
		if govde["code"] != d.kod {
			t.Errorf("%s: kod %v, beklenen %q", d.ad, govde["code"], d.kod)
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
		temiz, degisti := domain.StripSectionRefs(s.Body, sectionID)
		if !degisti {
			continue
		}
		s.Body = temiz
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
func apiSahteKimlik(n int) string {
	return fmt.Sprintf("%024x", n)
}
