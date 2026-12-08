// ROL:     INBOUND PORT
//          Handler testlerinin bellek içi depoları. Gerçek MongoDB
//          uyarlamasının testleri infrastructure/ altında; burada iş
//          kuralının kendisi deneniyor (ADR-0019).
// KALIP:   Test Double (Fake)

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
	kullanici = "kullanici-1"
	digeri    = "kullanici-2"
)

// fakeTopics, konu başlığı deposunun bellek içi karşılığı.
//
// Sahiplik filtresini GERÇEKTEN uyguluyor: her metot userID'yi kontrol
// ediyor. Uygulamasaydı testler sahiplik hatalarını hiç yakalamazdı ve
// yeşil kalırdı.
type fakeTopics struct {
	rows    map[string]domain.Topic
	sayac   int
	hatalar map[string]error
}

func newFakeTopics() *fakeTopics {
	return &fakeTopics{
		rows:    map[string]domain.Topic{},
		hatalar: map[string]error{},
	}
}

// hataVer, belirli bir metodun hata döndürmesini sağlar. Veritabanı
// kaynaklı durumları (çift kayıt gibi) taklit etmek için.
func (f *fakeTopics) hataVer(metot string, err error) {
	f.hatalar[metot] = err
}

func (f *fakeTopics) Create(
	ctx context.Context, h domain.Topic,
) (string, error) {
	if err := f.hatalar["Create"]; err != nil {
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

	f.sayac++
	id := fmt.Sprintf("h%d", f.sayac)
	h.ID = id
	f.rows[id] = h
	return id, nil
}

func (f *fakeTopics) FindByID(
	ctx context.Context, userID, id string,
) (domain.Topic, error) {
	if err := f.hatalar["FindByID"]; err != nil {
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
	if err := f.hatalar["ListByUser"]; err != nil {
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
	if err := f.hatalar["Subtree"]; err != nil {
		return nil, err
	}

	kok, err := f.FindByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	out := []domain.Topic{kok}
	for _, row := range f.rows {
		if row.UserID != userID {
			continue
		}
		for _, ata := range row.Path {
			if ata == id {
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
	if err := f.hatalar["Rename"]; err != nil {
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
	if err := f.hatalar["Move"]; err != nil {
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
		konum := -1
		for i, ata := range other.Path {
			if ata == moved.ID {
				konum = i
				break
			}
		}
		if konum < 0 {
			continue
		}

		yeni := make([]string, 0, len(newPath)+1+len(other.Path)-konum-1)
		yeni = append(yeni, newPath...)
		yeni = append(yeni, moved.ID)
		yeni = append(yeni, other.Path[konum+1:]...)

		other.Path = yeni
		f.rows[id] = other
	}
	return nil
}

func (f *fakeTopics) Delete(ctx context.Context, userID, id string) error {
	if err := f.hatalar["Delete"]; err != nil {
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
	if err := f.hatalar["CountChildren"]; err != nil {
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
	sayilar map[string]int
	hata    error
}

func newFakeNotes() *fakeNotes {
	return &fakeNotes{sayilar: map[string]int{}}
}

func (f *fakeNotes) CountByTopic(
	ctx context.Context, userID, topicID string,
) (int, error) {
	if f.hata != nil {
		return 0, f.hata
	}
	return f.sayilar[userID+"/"+topicID], nil
}

// --- test ortamı -------------------------------------------------------

type ortam struct {
	topics *fakeTopics
	notes  *fakeNotes

	create *command.CreateTopicHandler
	rename *command.RenameTopicHandler
	move   *command.MoveTopicHandler
	delete *command.DeleteTopicHandler
}

func kur() *ortam {
	topics := newFakeTopics()
	notes := newFakeNotes()

	return &ortam{
		topics: topics,
		notes:  notes,
		create: command.NewCreateTopicHandler(topics),
		rename: command.NewRenameTopicHandler(topics),
		move:   command.NewMoveTopicHandler(topics),
		delete: command.NewDeleteTopicHandler(topics, notes),
	}
}

// oturum, kullanıcı kimliğini taşıyan context döner. Gerçek akışta bunu
// identity modülünün middleware'i kuruyor.
func oturum(userID string) context.Context {
	return authctx.WithUserID(context.Background(), userID)
}

// baslikEkle, test kurgusu için doğrudan depoya konu başlığı yazar.
func (e *ortam) baslikEkle(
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
