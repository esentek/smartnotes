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
				DeleteNote:    command.NewDeleteNoteHandler(notes),

				AddAnnotation: command.NewAddAnnotationHandler(notes),
				AddTurn:       command.NewAddTurnHandler(notes),
				UpdateTurn:    command.NewUpdateTurnHandler(notes),
				DeleteTurn:    command.NewDeleteTurnHandler(notes),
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
				SearchNotes:         query.NewSearchNotesHandler(sahteArama{}),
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
