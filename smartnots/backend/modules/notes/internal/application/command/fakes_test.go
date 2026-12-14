// Handler testlerinin bellek içi depoları. Gerçek MongoDB
// uyarlamasının testleri infrastructure/ altında; burada iş
// kuralının kendisi deneniyor (ADR-0019).

package command_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
	"smartnots/pkg/authctx"
)

const (
	user     = "kullanici-1"
	theOther = "kullanici-2"
)

// fakeTopics, konu başlığı deposunun bellek içi karşılığı.
//
// Sahiplik filtresini GERÇEKTEN uyguluyor: her metot userID'yi kontrol
// ediyor. Uygulamasaydı testler sahiplik hatalarını hiç yakalamazdı ve
// yeşil kalırdı.
type fakeTopics struct {
	rows   map[string]domain.Topic
	count  int
	errors map[string]error
}

func newFakeTopics() *fakeTopics {
	return &fakeTopics{
		rows:   map[string]domain.Topic{},
		errors: map[string]error{},
	}
}

// failWith, belirli bir metodun hata döndürmesini sağlar. Veritabanı
// kaynaklı durumları (çift kayıt gibi) taklit etmek için.
func (f *fakeTopics) failWith(method string, err error) {
	f.errors[method] = err
}

func (f *fakeTopics) Create(
	ctx context.Context, h domain.Topic,
) (string, error) {
	if err := f.errors["Create"]; err != nil {
		return "", err
	}

	// Tekillik kontrolü: gerçek depoda veritabanının tekil index'i yapıyor.
	// Fake'in de yapması gerekiyor, yoksa testler çift kaydı yakalamazdı.
	for _, row := range f.rows {
		if row.UserID == h.UserID &&
			row.ParentID == h.ParentID &&
			strings.EqualFold(row.Name, h.Name) {
			return "", application.ErrNameTaken()
		}
	}

	f.count++
	id := fmt.Sprintf("h%d", f.count)
	h.ID = id
	f.rows[id] = h
	return id, nil
}

func (f *fakeTopics) FindByID(
	ctx context.Context, userID, id string,
) (domain.Topic, error) {
	if err := f.errors["FindByID"]; err != nil {
		return domain.Topic{}, err
	}

	row, ok := f.rows[id]
	if !ok || row.UserID != userID {
		// Sahibi değilse "yok" diyoruz — iki durum ayırt edilmiyor
		// (ADR-0012).
		return domain.Topic{}, application.ErrTopicNotFound()
	}
	return row, nil
}

func (f *fakeTopics) ListByUser(
	ctx context.Context, userID string,
) ([]domain.Topic, error) {
	if err := f.errors["ListByUser"]; err != nil {
		return nil, err
	}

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
	if err := f.errors["Subtree"]; err != nil {
		return nil, err
	}

	root, err := f.FindByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	out := []domain.Topic{root}
	for _, row := range f.rows {
		if row.UserID != userID {
			continue
		}
		for _, assign := range row.Path {
			if assign == id {
				out = append(out, row)
				break
			}
		}
	}
	return out, nil
}

func (f *fakeTopics) Rename(
	ctx context.Context, userID, id, name string,
) error {
	if err := f.errors["Rename"]; err != nil {
		return err
	}

	row, ok := f.rows[id]
	if !ok || row.UserID != userID {
		return application.ErrTopicNotFound()
	}

	for otherID, other := range f.rows {
		if otherID == id {
			continue
		}
		if other.UserID == userID &&
			other.ParentID == row.ParentID &&
			strings.EqualFold(other.Name, name) {
			return application.ErrNameTaken()
		}
	}

	row.Name = name
	f.rows[id] = row
	return nil
}

func (f *fakeTopics) Move(
	ctx context.Context,
	userID string,
	moved domain.Topic,
	newParentID string,
	newPath []string,
) error {
	if err := f.errors["Move"]; err != nil {
		return err
	}

	row, ok := f.rows[moved.ID]
	if !ok || row.UserID != userID {
		return application.ErrTopicNotFound()
	}

	row.ParentID = newParentID
	row.Path = newPath
	f.rows[moved.ID] = row

	// Alt ağacın ata zincirleri: taşınana kadarki ön ek değişiyor,
	// sonrası aynı kalıyor. Gerçek depo bunu tek komutla yapıyor;
	// fake aynı sonucu döngüyle üretiyor.
	for id, other := range f.rows {
		if id == moved.ID || other.UserID != userID {
			continue
		}
		pos := -1
		for i, assign := range other.Path {
			if assign == moved.ID {
				pos = i
				break
			}
		}
		if pos < 0 {
			continue
		}

		updated := make([]string, 0, len(newPath)+1+len(other.Path)-pos-1)
		updated = append(updated, newPath...)
		updated = append(updated, moved.ID)
		updated = append(updated, other.Path[pos+1:]...)

		other.Path = updated
		f.rows[id] = other
	}
	return nil
}

func (f *fakeTopics) Delete(ctx context.Context, userID, id string) error {
	if err := f.errors["Delete"]; err != nil {
		return err
	}

	row, ok := f.rows[id]
	if !ok || row.UserID != userID {
		return application.ErrTopicNotFound()
	}
	delete(f.rows, id)
	return nil
}

func (f *fakeTopics) CountChildren(
	ctx context.Context, userID, parentID string,
) (int, error) {
	if err := f.errors["CountChildren"]; err != nil {
		return 0, err
	}

	n := 0
	for _, row := range f.rows {
		if row.UserID == userID && row.ParentID == parentID {
			n++
		}
	}
	return n, nil
}

// fakeNotes, not sayacının bellek içi karşılığı.
type fakeNotes struct {
	counts map[string]int
	err    error
}

func newFakeNotes() *fakeNotes {
	return &fakeNotes{counts: map[string]int{}}
}

func (f *fakeNotes) CountByTopic(
	ctx context.Context, userID, topicID string,
) (int, error) {
	if f.err != nil {
		return 0, f.err
	}
	return f.counts[userID+"/"+topicID], nil
}

// --- test ortamı -------------------------------------------------------

type env struct {
	topics *fakeTopics
	notes  *fakeNotes

	create *command.CreateTopicHandler
	rename *command.RenameTopicHandler
	move   *command.MoveTopicHandler
	delete *command.DeleteTopicHandler
}

func setup() *env {
	topics := newFakeTopics()
	notes := newFakeNotes()

	return &env{
		topics: topics,
		notes:  notes,
		create: command.NewCreateTopicHandler(topics),
		rename: command.NewRenameTopicHandler(topics),
		move:   command.NewMoveTopicHandler(topics),
		delete: command.NewDeleteTopicHandler(topics, notes),
	}
}

// session, kullanıcı kimliğini taşıyan context döner. Gerçek akışta bunu
// identity modülünün middleware'i kuruyor.
func session(userID string) context.Context {
	return authctx.WithUserID(context.Background(), userID)
}

// addTopic, test kurgusu için doğrudan depoya konu başlığı yazar.
func (e *env) addTopic(
	t *testing.T, userID, parentID, name string, path ...string,
) string {
	t.Helper()

	if path == nil {
		path = []string{}
	}
	id, err := e.topics.Create(context.Background(), domain.Topic{
		UserID:   userID,
		ParentID: parentID,
		Name:     name,
		Path:     path,
	})
	if err != nil {
		t.Fatalf("test kurgusu: %q yazılamadı: %v", name, err)
	}
	return id
}

// wantCode, hatanın beklenen kodu taşıdığını doğrular.
func wantCode(t *testing.T, err error, code string) {
	t.Helper()

	if err == nil {
		t.Fatalf("hata beklendi (%s), gelen: nil", code)
	}
	ae, ok := apperr.From(err)
	if !ok {
		t.Fatalf("apperr beklendi (%s), gelen: %v", code, err)
	}
	if ae.Code != code {
		t.Errorf("hata kodu %q, beklenen %q", ae.Code, code)
	}
}
