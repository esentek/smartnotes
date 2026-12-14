// Not okuma use case'lerinin testleri: liste sırası, alt başlık
// karışmaması, sayı gruplaması ve hesap yalıtımı.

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
	tick  map[string]int
	count int
}

func newFakeNoteStore() *fakeNoteStore {
	return &fakeNoteStore{
		rows: map[string]domain.Note{},
		tick: map[string]int{},
	}
}

// add, test kurgusu için not yazar ve kimliğini döner.
func (f *fakeNoteStore) add(
	userID, topicID, title string, status domain.ReadingStatus,
) string {
	f.count++
	id := fmt.Sprintf("n%d", f.count)
	f.rows[id] = domain.Note{
		ID: id, UserID: userID, TopicID: topicID, Title: title, Status: status,
	}
	f.tick[id] = f.count
	return id
}

// touch, notu "en son güncellenen" yapar.
func (f *fakeNoteStore) touch(id string) {
	f.count++
	f.tick[id] = f.count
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
		return f.tick[out[i].ID] > f.tick[out[j].ID]
	})
	return out, nil
}

func (f *fakeNoteStore) CountByUser(
	ctx context.Context, userID string,
) ([]application.NoteCount, error) {
	type key struct {
		topicID string
		status  domain.ReadingStatus
	}
	total := map[key]int{}
	for _, row := range f.rows {
		if row.UserID != userID {
			continue
		}
		total[key{row.TopicID, row.Status}]++
	}

	out := make([]application.NoteCount, 0, len(total))
	for k, v := range total {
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
	return "", errWrite
}

func (f *fakeNoteStore) UpdateTitle(context.Context, string, string, string) error {
	return errWrite
}

func (f *fakeNoteStore) UpdateBody(
	context.Context, string, string, domain.Document, []string,
) error {
	return errWrite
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
	return errWrite
}

func (f *fakeNoteStore) UpdateTopic(context.Context, string, string, string) error {
	return errWrite
}

func (f *fakeNoteStore) Delete(context.Context, string, string) error {
	return errWrite
}

var errWrite = fmt.Errorf("okuma testinde çağrılmamalı")

// --- not okuma ortamı --------------------------------------------------

type noteEnv struct {
	topics *fakeTopics
	notes  *fakeNoteStore

	list  *query.ListNotesHandler
	get   *query.GetNoteHandler
	count *query.CountNotesHandler
}

func setupNote() *noteEnv {
	topics := newFakeTopics()
	notes := newFakeNoteStore()

	return &noteEnv{
		topics: topics,
		notes:  notes,
		list:   query.NewListNotesHandler(notes, topics),
		get:    query.NewGetNoteHandler(notes),
		count:  query.NewCountNotesHandler(notes),
	}
}

func topicNames(resp *application.NoteListResponse) []string {
	out := make([]string, 0, len(resp.Notes))
	for _, n := range resp.Notes {
		out = append(out, n.Title)
	}
	return out
}

// --- testler -----------------------------------------------------------

func TestNoteListReturnsOnlyTheAskedStatus(t *testing.T) {
	e := setupNote()
	title := e.topics.add(user, "", "Yazılım")
	e.notes.add(user, title, "Okunacak olan", domain.StatusToRead)
	e.notes.add(user, title, "Okunmuş olan", domain.StatusRead)

	got, err := e.list.Handle(session(user), &query.ListNotesRequest{
		TopicID: title, Status: string(domain.StatusToRead),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if len(got.Notes) != 1 || got.Notes[0].Title != "Okunacak olan" {
		t.Fatalf("liste %v", topicNames(got))
	}
}

func TestMostRecentlyTouchedComesFirst(t *testing.T) {
	// Okuma akışında üzerinde çalışılan not elin altında olmalı
	// (design → karar 3).
	e := setupNote()
	title := e.topics.add(user, "", "Yazılım")
	first := e.notes.add(user, title, "İlk", domain.StatusToRead)
	e.notes.add(user, title, "İkinci", domain.StatusToRead)

	// İlk nota dokunuluyor: başa gelmeli.
	e.notes.touch(first)

	got, err := e.list.Handle(session(user), &query.ListNotesRequest{
		TopicID: title, Status: string(domain.StatusToRead),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	names := topicNames(got)
	if len(names) != 2 || names[0] != "İlk" {
		t.Fatalf("sıra yanlış: %v", names)
	}
}

func TestSubtopicNotesDoNotLeakIntoTheList(t *testing.T) {
	// Kullanıcı ağaçta hangi başlığa tıkladıysa onun notlarını bekliyor.
	e := setupNote()
	parent := e.topics.add(user, "", "Yazılım")
	alt := e.topics.add(user, parent, "Mimari", parent)
	e.notes.add(user, parent, "Üstün notu", domain.StatusToRead)
	e.notes.add(user, alt, "Altın notu", domain.StatusToRead)

	got, err := e.list.Handle(session(user), &query.ListNotesRequest{
		TopicID: parent, Status: string(domain.StatusToRead),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if len(got.Notes) != 1 || got.Notes[0].Title != "Üstün notu" {
		t.Fatalf("alt başlığın notu karıştı: %v", topicNames(got))
	}
}

func TestEmptyStatusReturnsEmptyList(t *testing.T) {
	e := setupNote()
	title := e.topics.add(user, "", "Yazılım")

	got, err := e.list.Handle(session(user), &query.ListNotesRequest{
		TopicID: title, Status: string(domain.StatusWontRead),
	})
	if err != nil {
		t.Fatalf("boş statü hata verdi: %v", err)
	}
	if got.Notes == nil {
		t.Fatal("nil dilim döndü — JSON'da null olur ve istemci kırılır")
	}
	if len(got.Notes) != 0 {
		t.Fatalf("liste boş değil: %v", topicNames(got))
	}
}

func TestListOfAnotherAccountsTopicIsNotFound(t *testing.T) {
	// Boş liste "o başlıkta not yok" demektir; başkasının başlığı için
	// bu cevabı vermek o başlığın VAR OLDUĞUNU söylerdi.
	e := setupNote()
	someoneElses := e.topics.add(theOther, "", "Spor")

	_, err := e.list.Handle(session(user), &query.ListNotesRequest{
		TopicID: someoneElses, Status: string(domain.StatusToRead),
	})
	wantCode(t, err, "topic.not_found")
}

func TestListWithUnknownStatusIsRejected(t *testing.T) {
	e := setupNote()
	title := e.topics.add(user, "", "Yazılım")

	_, err := e.list.Handle(session(user), &query.ListNotesRequest{
		TopicID: title, Status: "bozuk",
	})
	wantCode(t, err, "note.status_invalid")
}

func TestGetReturnsTheNote(t *testing.T) {
	e := setupNote()
	title := e.topics.add(user, "", "Yazılım")
	id := e.notes.add(user, title, "Aggregate nedir", domain.StatusToRead)

	got, err := e.get.Handle(session(user), &query.GetNoteRequest{ID: id})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.Title != "Aggregate nedir" {
		t.Errorf("ad %q", got.Title)
	}
}

func TestGetOfAnotherAccountsNoteIsNotFound(t *testing.T) {
	e := setupNote()
	someoneElsesTopic := e.topics.add(theOther, "", "Spor")
	othersNote := e.notes.add(
		theOther, someoneElsesTopic, "Gizli", domain.StatusToRead,
	)

	_, err := e.get.Handle(session(user), &query.GetNoteRequest{
		ID: othersNote,
	})
	wantCode(t, err, "note.not_found")
}

func TestReadingDoesNotChangeTheOrder(t *testing.T) {
	// Okuma sırayı oynatsaydı kullanıcı baktığı notu bir daha bulamazdı.
	e := setupNote()
	title := e.topics.add(user, "", "Yazılım")
	first := e.notes.add(user, title, "İlk", domain.StatusToRead)
	e.notes.add(user, title, "İkinci", domain.StatusToRead)

	if _, err := e.get.Handle(
		session(user), &query.GetNoteRequest{ID: first},
	); err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	got, err := e.list.Handle(session(user), &query.ListNotesRequest{
		TopicID: title, Status: string(domain.StatusToRead),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	names := topicNames(got)
	if names[0] != "İkinci" {
		t.Fatalf("okuma sırayı bozdu: %v", names)
	}
}

func TestCountsAreGroupedByTopicAndStatus(t *testing.T) {
	e := setupNote()
	a := e.topics.add(user, "", "Yazılım")
	b := e.topics.add(user, "", "Spor")
	e.notes.add(user, a, "1", domain.StatusToRead)
	e.notes.add(user, a, "2", domain.StatusToRead)
	e.notes.add(user, a, "3", domain.StatusRead)
	e.notes.add(user, b, "4", domain.StatusToRead)

	got, err := e.count.Handle(session(user), &query.CountNotesRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	found := map[string]int{}
	for _, c := range got.Counts {
		found[c.TopicID+"/"+c.Status] = c.Count
	}

	if found[a+"/"+string(domain.StatusToRead)] != 2 {
		t.Errorf("a/to-read sayısı: %v", found)
	}
	if found[a+"/"+string(domain.StatusRead)] != 1 {
		t.Errorf("a/read sayısı: %v", found)
	}
	if found[b+"/"+string(domain.StatusToRead)] != 1 {
		t.Errorf("b/to-read sayısı: %v", found)
	}
}

func TestCountsExcludeOtherAccounts(t *testing.T) {
	e := setupNote()
	mine := e.topics.add(user, "", "Yazılım")
	someoneElses := e.topics.add(theOther, "", "Spor")
	e.notes.add(user, mine, "Benim", domain.StatusToRead)
	e.notes.add(theOther, someoneElses, "Onun", domain.StatusToRead)

	got, err := e.count.Handle(session(user), &query.CountNotesRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	for _, c := range got.Counts {
		if c.TopicID == someoneElses {
			t.Fatalf("başka hesabın sayısı sızdı: %+v", c)
		}
	}
}

func TestCountsOfEmptyNotebookAreEmpty(t *testing.T) {
	e := setupNote()

	got, err := e.count.Handle(session(user), &query.CountNotesRequest{})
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
	e := setupNote()
	empty := t.Context()

	_, err := e.get.Handle(empty, &query.GetNoteRequest{ID: "x"})
	wantCode(t, err, "auth.no_session")

	_, err = e.count.Handle(empty, &query.CountNotesRequest{})
	wantCode(t, err, "auth.no_session")
}

// Açıklama yazma metotları: bu paket YALNIZ OKUYOR, hepsi hata dönüyor.
// Bir sorgu handler'ı yazma metodunu çağırırsa test kırmızıya düşsün.

func (f *fakeNoteStore) AddAnnotation(
	context.Context, string, string, string,
) (string, error) {
	return "", errWrite
}

func (f *fakeNoteStore) AddTurn(
	context.Context, string, string, string, domain.Document,
) (string, error) {
	return "", errWrite
}

func (f *fakeNoteStore) UpdateTurn(
	context.Context, string, string, string, string, domain.Document,
) error {
	return errWrite
}

func (f *fakeNoteStore) DeleteTurn(
	context.Context, string, string, string, string,
) error {
	return errWrite
}

func (f *fakeNoteStore) SetFormTurn(
	context.Context, string, string, string, domain.Form,
) (string, error) {
	return "", errWrite
}

func (f *fakeNoteStore) SetPartOrder(
	context.Context, string, string, string, []string,
) error {
	return errWrite
}

func (f *fakeNoteStore) AddTag(_ context.Context, _, _, _, _ string) error {
	return nil
}

func (f *fakeNoteStore) RemoveTag(_ context.Context, _, _, _, _ string) error {
	return nil
}
