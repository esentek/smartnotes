// ROL:     INBOUND PORT
//          Not handler'larının bellek içi deposu ve test ortamı. Gerçek
//          MongoDB uyarlamasının testleri infrastructure/ altında (ADR-0019).
// KALIP:   Test Double (Fake)

package command_test

import (
	"context"
	"sort"
	"testing"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/domain"
)

// fakeNoteStore, not deposunun bellek içi karşılığı.
//
// Sahiplik filtresini GERÇEKTEN uyguluyor: her metot userID'yi kontrol
// ediyor. Uygulamasaydı testler sahiplik hatalarını hiç yakalamaz ve
// yeşil kalırdı.
//
// Sıra da gerçek davranışı taklit ediyor: her yazma bir sayaç artırıyor ve
// liste o sayaca göre AZALAN dönüyor — gerçek depodaki `updatedAt`
// sıralamasının karşılığı.
type fakeNoteStore struct {
	rows  map[string]domain.Note
	tik   map[string]int
	sayac int
	hata  map[string]error
}

func newFakeNoteStore() *fakeNoteStore {
	return &fakeNoteStore{
		rows: map[string]domain.Note{},
		tik:  map[string]int{},
		hata: map[string]error{},
	}
}

func (f *fakeNoteStore) hataVer(metot string, err error) { f.hata[metot] = err }

func (f *fakeNoteStore) dokun(id string) {
	f.sayac++
	f.tik[id] = f.sayac
}

func (f *fakeNoteStore) Create(
	ctx context.Context, n domain.Note,
) (string, error) {
	if err := f.hata["Create"]; err != nil {
		return "", err
	}
	f.sayac++
	id := "not-" + itoa(f.sayac)
	n.ID = id
	f.rows[id] = n
	f.tik[id] = f.sayac
	return id, nil
}

func (f *fakeNoteStore) FindByID(
	ctx context.Context, userID, id string,
) (domain.Note, error) {
	if err := f.hata["FindByID"]; err != nil {
		return domain.Note{}, err
	}
	row, ok := f.rows[id]
	if !ok || row.UserID != userID {
		return domain.Note{}, application.ErrNoteNotFound()
	}
	return row, nil
}

func (f *fakeNoteStore) ListByTopicAndStatus(
	ctx context.Context, userID, topicID string, status domain.ReadingStatus,
) ([]domain.Note, error) {
	if err := f.hata["ListByTopicAndStatus"]; err != nil {
		return nil, err
	}
	out := make([]domain.Note, 0)
	for _, row := range f.rows {
		if row.UserID == userID && row.TopicID == topicID && row.Status == status {
			out = append(out, row)
		}
	}
	// En son dokunulan başta.
	sort.Slice(out, func(i, j int) bool {
		return f.tik[out[i].ID] > f.tik[out[j].ID]
	})
	return out, nil
}

func (f *fakeNoteStore) CountByUser(
	ctx context.Context, userID string,
) ([]application.NoteCount, error) {
	if err := f.hata["CountByUser"]; err != nil {
		return nil, err
	}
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

func (f *fakeNoteStore) UpdateTitle(
	ctx context.Context, userID, id, title string,
) error {
	return f.guncelle(userID, id, func(n *domain.Note) { n.Title = title })
}

func (f *fakeNoteStore) UpdateBody(
	ctx context.Context, userID, id string, body domain.Document,
) error {
	return f.guncelle(userID, id, func(n *domain.Note) { n.Body = body })
}

func (f *fakeNoteStore) UpdateSourceURL(
	ctx context.Context, userID, id, sourceURL string,
) error {
	return f.guncelle(userID, id, func(n *domain.Note) { n.SourceURL = sourceURL })
}

func (f *fakeNoteStore) UpdateStatus(
	ctx context.Context, userID, id string, status domain.ReadingStatus,
) error {
	return f.guncelle(userID, id, func(n *domain.Note) { n.Status = status })
}

func (f *fakeNoteStore) UpdateTopic(
	ctx context.Context, userID, id, topicID string,
) error {
	// YALNIZ başlık değişiyor. Statüye dokunmuyor — gerçek depo da
	// dokunmuyor ve taşımanın statüyü koruduğu buradan sınanıyor.
	return f.guncelle(userID, id, func(n *domain.Note) { n.TopicID = topicID })
}

func (f *fakeNoteStore) guncelle(
	userID, id string, uygula func(*domain.Note),
) error {
	row, ok := f.rows[id]
	if !ok || row.UserID != userID {
		return application.ErrNoteNotFound()
	}
	uygula(&row)
	f.rows[id] = row
	f.dokun(id)
	return nil
}

func (f *fakeNoteStore) Delete(ctx context.Context, userID, id string) error {
	if err := f.hata["Delete"]; err != nil {
		return err
	}
	row, ok := f.rows[id]
	if !ok || row.UserID != userID {
		return application.ErrNoteNotFound()
	}
	delete(f.rows, id)
	return nil
}

// itoa, küçük sayıları dizgeye çevirir. strconv yerine elle: test
// dosyasında tek kullanımı var.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	out := ""
	for n > 0 {
		out = string(rune('0'+n%10)) + out
		n /= 10
	}
	return out
}

// --- not test ortamı ---------------------------------------------------

type notOrtam struct {
	topics *fakeTopics
	notes  *fakeNoteStore

	create *command.CreateNoteHandler
	rename *command.RenameNoteHandler
	body   *command.UpdateBodyHandler
	source *command.UpdateSourceHandler
	status *command.SetNoteStatusHandler
	move   *command.MoveNoteHandler
	delete *command.DeleteNoteHandler
}

func notKur() *notOrtam {
	topics := newFakeTopics()
	notes := newFakeNoteStore()

	return &notOrtam{
		topics: topics,
		notes:  notes,
		create: command.NewCreateNoteHandler(notes, topics),
		rename: command.NewRenameNoteHandler(notes),
		body:   command.NewUpdateBodyHandler(notes),
		source: command.NewUpdateSourceHandler(notes),
		status: command.NewSetNoteStatusHandler(notes),
		move:   command.NewMoveNoteHandler(notes, topics),
		delete: command.NewDeleteNoteHandler(notes),
	}
}

// baslik, test kurgusu için doğrudan depoya konu başlığı yazar.
func (e *notOrtam) baslik(t *testing.T, userID, name string) string {
	t.Helper()

	id, err := e.topics.Create(context.Background(), domain.Topic{
		UserID: userID, ParentID: "", Name: name, Path: []string{},
	})
	if err != nil {
		t.Fatalf("test kurgusu: %q yazılamadı: %v", name, err)
	}
	return id
}

// not, test kurgusu için doğrudan depoya not yazar.
func (e *notOrtam) not(
	t *testing.T, userID, topicID, title string, status domain.ReadingStatus,
) string {
	t.Helper()

	id, err := e.notes.Create(context.Background(), domain.Note{
		UserID: userID, TopicID: topicID, Title: title, Status: status,
	})
	if err != nil {
		t.Fatalf("test kurgusu: %q yazılamadı: %v", title, err)
	}
	return id
}
