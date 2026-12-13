// ROL:     INBOUND PORT
//          Not okuma use case'lerinin testleri: liste sırası, alt başlık
//          karışmaması, sayı gruplaması ve hesap yalıtımı.
// KALIP:   Test Double (Fake)

package query_test

import (
	"context"
	"fmt"
	"sort"
	"testing"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/application/query"
	"smartnots/modules/notes/internal/domain"
)

// fakeNoteStore, not deposunun bellek içi karşılığı.
//
// Sıra gerçek davranışı taklit ediyor: her yazma bir sayaç artırıyor ve
// liste o sayaca göre AZALAN dönüyor — `updatedAt` sıralamasının
// karşılığı.
type fakeNoteStore struct {
	rows  map[string]domain.Note
	tik   map[string]int
	sayac int
}

func newFakeNoteStore() *fakeNoteStore {
	return &fakeNoteStore{
		rows: map[string]domain.Note{},
		tik:  map[string]int{},
	}
}

// ekle, test kurgusu için not yazar ve kimliğini döner.
func (f *fakeNoteStore) ekle(
	userID, topicID, title string, status domain.ReadingStatus,
) string {
	f.sayac++
	id := fmt.Sprintf("n%d", f.sayac)
	f.rows[id] = domain.Note{
		ID: id, UserID: userID, TopicID: topicID, Title: title, Status: status,
	}
	f.tik[id] = f.sayac
	return id
}

// dokun, notu "en son güncellenen" yapar.
func (f *fakeNoteStore) dokun(id string) {
	f.sayac++
	f.tik[id] = f.sayac
}

func (f *fakeNoteStore) FindByID(
	ctx context.Context, userID, id string,
) (domain.Note, error) {
	row, ok := f.rows[id]
	if !ok || row.UserID != userID {
		return domain.Note{}, application.ErrNoteNotFound()
	}
	return row, nil
}

func (f *fakeNoteStore) ListByTopicAndStatus(
	ctx context.Context, userID, topicID string, status domain.ReadingStatus,
) ([]domain.Note, error) {
	out := make([]domain.Note, 0)
	for _, row := range f.rows {
		if row.UserID == userID && row.TopicID == topicID && row.Status == status {
			out = append(out, row)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return f.tik[out[i].ID] > f.tik[out[j].ID]
	})
	return out, nil
}

func (f *fakeNoteStore) CountByUser(
	ctx context.Context, userID string,
) ([]application.NoteCount, error) {
	type anahtar struct {
		topicID string
		status  domain.ReadingStatus
	}
	toplam := map[anahtar]int{}
	for _, row := range f.rows {
		if row.UserID != userID {
			continue
		}
		toplam[anahtar{row.TopicID, row.Status}]++
	}

	out := make([]application.NoteCount, 0, len(toplam))
	for k, v := range toplam {
		out = append(out, application.NoteCount{
			TopicID: k.topicID, Status: k.status, Count: v,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].TopicID != out[j].TopicID {
			return out[i].TopicID < out[j].TopicID
		}
		return out[i].Status < out[j].Status
	})
	return out, nil
}

// Yazma metotları okuma testinde çağrılmamalı.
func (f *fakeNoteStore) Create(context.Context, domain.Note) (string, error) {
	return "", errYazma
}

func (f *fakeNoteStore) UpdateTitle(context.Context, string, string, string) error {
	return errYazma
}

func (f *fakeNoteStore) UpdateBody(
	context.Context, string, string, domain.Document, []string,
) error {
	return errYazma
}

func (f *fakeNoteStore) AddSource(
	_ context.Context, _, _ string, s domain.Source,
) (domain.Source, error) {
	return s, nil
}

func (f *fakeNoteStore) RemoveSource(_ context.Context, _, _, _ string) error {
	return nil
}

func (f *fakeNoteStore) UpdateStatus(
	context.Context, string, string, domain.ReadingStatus,
) error {
	return errYazma
}

func (f *fakeNoteStore) UpdateTopic(context.Context, string, string, string) error {
	return errYazma
}

func (f *fakeNoteStore) Delete(context.Context, string, string) error {
	return errYazma
}

var errYazma = fmt.Errorf("okuma testinde çağrılmamalı")

// --- not okuma ortamı --------------------------------------------------

type notOrtam struct {
	topics *fakeTopics
	notes  *fakeNoteStore

	list  *query.ListNotesHandler
	get   *query.GetNoteHandler
	count *query.CountNotesHandler
}

func notKur() *notOrtam {
	topics := newFakeTopics()
	notes := newFakeNoteStore()

	return &notOrtam{
		topics: topics,
		notes:  notes,
		list:   query.NewListNotesHandler(notes, topics),
		get:    query.NewGetNoteHandler(notes),
		count:  query.NewCountNotesHandler(notes),
	}
}

func baslikAdlari(resp *application.NoteListResponse) []string {
	out := make([]string, 0, len(resp.Notes))
	for _, n := range resp.Notes {
		out = append(out, n.Title)
	}
	return out
}

// --- testler -----------------------------------------------------------

func TestNoteListReturnsOnlyTheAskedStatus(t *testing.T) {
	e := notKur()
	baslik := e.topics.ekle(kullanici, "", "Yazılım")
	e.notes.ekle(kullanici, baslik, "Okunacak olan", domain.StatusToRead)
	e.notes.ekle(kullanici, baslik, "Okunmuş olan", domain.StatusRead)

	got, err := e.list.Handle(oturum(kullanici), &query.ListNotesRequest{
		TopicID: baslik, Status: string(domain.StatusToRead),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if len(got.Notes) != 1 || got.Notes[0].Title != "Okunacak olan" {
		t.Fatalf("liste %v", baslikAdlari(got))
	}
}

func TestMostRecentlyTouchedComesFirst(t *testing.T) {
	// Okuma akışında üzerinde çalışılan not elin altında olmalı
	// (design → karar 3).
	e := notKur()
	baslik := e.topics.ekle(kullanici, "", "Yazılım")
	ilk := e.notes.ekle(kullanici, baslik, "İlk", domain.StatusToRead)
	e.notes.ekle(kullanici, baslik, "İkinci", domain.StatusToRead)

	// İlk nota dokunuluyor: başa gelmeli.
	e.notes.dokun(ilk)

	got, err := e.list.Handle(oturum(kullanici), &query.ListNotesRequest{
		TopicID: baslik, Status: string(domain.StatusToRead),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	adlar := baslikAdlari(got)
	if len(adlar) != 2 || adlar[0] != "İlk" {
		t.Fatalf("sıra yanlış: %v", adlar)
	}
}

func TestSubtopicNotesDoNotLeakIntoTheList(t *testing.T) {
	// Kullanıcı ağaçta hangi başlığa tıkladıysa onun notlarını bekliyor.
	e := notKur()
	ust := e.topics.ekle(kullanici, "", "Yazılım")
	alt := e.topics.ekle(kullanici, ust, "Mimari", ust)
	e.notes.ekle(kullanici, ust, "Üstün notu", domain.StatusToRead)
	e.notes.ekle(kullanici, alt, "Altın notu", domain.StatusToRead)

	got, err := e.list.Handle(oturum(kullanici), &query.ListNotesRequest{
		TopicID: ust, Status: string(domain.StatusToRead),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if len(got.Notes) != 1 || got.Notes[0].Title != "Üstün notu" {
		t.Fatalf("alt başlığın notu karıştı: %v", baslikAdlari(got))
	}
}

func TestEmptyStatusReturnsEmptyList(t *testing.T) {
	e := notKur()
	baslik := e.topics.ekle(kullanici, "", "Yazılım")

	got, err := e.list.Handle(oturum(kullanici), &query.ListNotesRequest{
		TopicID: baslik, Status: string(domain.StatusWontRead),
	})
	if err != nil {
		t.Fatalf("boş statü hata verdi: %v", err)
	}
	if got.Notes == nil {
		t.Fatal("nil dilim döndü — JSON'da null olur ve istemci kırılır")
	}
	if len(got.Notes) != 0 {
		t.Fatalf("liste boş değil: %v", baslikAdlari(got))
	}
}

func TestListOfAnotherAccountsTopicIsNotFound(t *testing.T) {
	// Boş liste "o başlıkta not yok" demektir; başkasının başlığı için
	// bu cevabı vermek o başlığın VAR OLDUĞUNU söylerdi.
	e := notKur()
	baskasinin := e.topics.ekle(digeri, "", "Spor")

	_, err := e.list.Handle(oturum(kullanici), &query.ListNotesRequest{
		TopicID: baskasinin, Status: string(domain.StatusToRead),
	})
	wantCode(t, err, "topic.not_found")
}

func TestListWithUnknownStatusIsRejected(t *testing.T) {
	e := notKur()
	baslik := e.topics.ekle(kullanici, "", "Yazılım")

	_, err := e.list.Handle(oturum(kullanici), &query.ListNotesRequest{
		TopicID: baslik, Status: "bozuk",
	})
	wantCode(t, err, "note.status_invalid")
}

func TestGetReturnsTheNote(t *testing.T) {
	e := notKur()
	baslik := e.topics.ekle(kullanici, "", "Yazılım")
	id := e.notes.ekle(kullanici, baslik, "Aggregate nedir", domain.StatusToRead)

	got, err := e.get.Handle(oturum(kullanici), &query.GetNoteRequest{ID: id})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.Title != "Aggregate nedir" {
		t.Errorf("ad %q", got.Title)
	}
}

func TestGetOfAnotherAccountsNoteIsNotFound(t *testing.T) {
	e := notKur()
	baskasininBasligi := e.topics.ekle(digeri, "", "Spor")
	baskasininNotu := e.notes.ekle(
		digeri, baskasininBasligi, "Gizli", domain.StatusToRead,
	)

	_, err := e.get.Handle(oturum(kullanici), &query.GetNoteRequest{
		ID: baskasininNotu,
	})
	wantCode(t, err, "note.not_found")
}

func TestReadingDoesNotChangeTheOrder(t *testing.T) {
	// Okuma sırayı oynatsaydı kullanıcı baktığı notu bir daha bulamazdı.
	e := notKur()
	baslik := e.topics.ekle(kullanici, "", "Yazılım")
	ilk := e.notes.ekle(kullanici, baslik, "İlk", domain.StatusToRead)
	e.notes.ekle(kullanici, baslik, "İkinci", domain.StatusToRead)

	if _, err := e.get.Handle(
		oturum(kullanici), &query.GetNoteRequest{ID: ilk},
	); err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	got, err := e.list.Handle(oturum(kullanici), &query.ListNotesRequest{
		TopicID: baslik, Status: string(domain.StatusToRead),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	adlar := baslikAdlari(got)
	if adlar[0] != "İkinci" {
		t.Fatalf("okuma sırayı bozdu: %v", adlar)
	}
}

func TestCountsAreGroupedByTopicAndStatus(t *testing.T) {
	e := notKur()
	a := e.topics.ekle(kullanici, "", "Yazılım")
	b := e.topics.ekle(kullanici, "", "Spor")
	e.notes.ekle(kullanici, a, "1", domain.StatusToRead)
	e.notes.ekle(kullanici, a, "2", domain.StatusToRead)
	e.notes.ekle(kullanici, a, "3", domain.StatusRead)
	e.notes.ekle(kullanici, b, "4", domain.StatusToRead)

	got, err := e.count.Handle(oturum(kullanici), &query.CountNotesRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	bulunan := map[string]int{}
	for _, c := range got.Counts {
		bulunan[c.TopicID+"/"+c.Status] = c.Count
	}

	if bulunan[a+"/"+string(domain.StatusToRead)] != 2 {
		t.Errorf("a/to-read sayısı: %v", bulunan)
	}
	if bulunan[a+"/"+string(domain.StatusRead)] != 1 {
		t.Errorf("a/read sayısı: %v", bulunan)
	}
	if bulunan[b+"/"+string(domain.StatusToRead)] != 1 {
		t.Errorf("b/to-read sayısı: %v", bulunan)
	}
}

func TestCountsExcludeOtherAccounts(t *testing.T) {
	e := notKur()
	benim := e.topics.ekle(kullanici, "", "Yazılım")
	baskasinin := e.topics.ekle(digeri, "", "Spor")
	e.notes.ekle(kullanici, benim, "Benim", domain.StatusToRead)
	e.notes.ekle(digeri, baskasinin, "Onun", domain.StatusToRead)

	got, err := e.count.Handle(oturum(kullanici), &query.CountNotesRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	for _, c := range got.Counts {
		if c.TopicID == baskasinin {
			t.Fatalf("başka hesabın sayısı sızdı: %+v", c)
		}
	}
}

func TestCountsOfEmptyNotebookAreEmpty(t *testing.T) {
	e := notKur()

	got, err := e.count.Handle(oturum(kullanici), &query.CountNotesRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.Counts == nil {
		t.Fatal("nil dilim döndü — JSON'da null olur")
	}
	if len(got.Counts) != 0 {
		t.Fatalf("boş defterde sayı var: %+v", got.Counts)
	}
}

func TestNoteQueriesRequireASession(t *testing.T) {
	e := notKur()
	bos := t.Context()

	_, err := e.get.Handle(bos, &query.GetNoteRequest{ID: "x"})
	wantCode(t, err, "auth.no_session")

	_, err = e.count.Handle(bos, &query.CountNotesRequest{})
	wantCode(t, err, "auth.no_session")
}

// Açıklama yazma metotları: bu paket YALNIZ OKUYOR, hepsi hata dönüyor.
// Bir sorgu handler'ı yazma metodunu çağırırsa test kırmızıya düşsün.

func (f *fakeNoteStore) AddAnnotation(
	context.Context, string, string, string,
) (string, error) {
	return "", errYazma
}

func (f *fakeNoteStore) AddTurn(
	context.Context, string, string, string, domain.Document,
) (string, error) {
	return "", errYazma
}

func (f *fakeNoteStore) UpdateTurn(
	context.Context, string, string, string, string, domain.Document,
) error {
	return errYazma
}

func (f *fakeNoteStore) DeleteTurn(
	context.Context, string, string, string, string,
) error {
	return errYazma
}

func (f *fakeNoteStore) SetFormTurn(
	context.Context, string, string, string, domain.Form,
) (string, error) {
	return "", errYazma
}

func (f *fakeNoteStore) SetPartOrder(
	context.Context, string, string, string, []string,
) error {
	return errYazma
}

func (f *fakeNoteStore) AddTag(_ context.Context, _, _, _, _ string) error {
	return nil
}

func (f *fakeNoteStore) RemoveTag(_ context.Context, _, _, _, _ string) error {
	return nil
}
