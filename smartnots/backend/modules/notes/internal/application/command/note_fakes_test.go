// ROL:     INBOUND PORT
//          Not handler'larının bellek içi deposu ve test ortamı. Gerçek
//          MongoDB uyarlamasının testleri infrastructure/ altında (ADR-0019).
// KALIP:   Test Double (Fake)

package command_test

import (
	"context"
	"fmt"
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
	ctx context.Context, userID, id string,
	body domain.Document, giden []string,
) error {
	// Taklit de GERÇEK gibi davranıyor: gövdeyi yazıyor ve YALNIZ giden
	// kimlikleri çıkarıyor. Diziyi olduğu gibi bırakan bir taklit,
	// handler'in silme listesini hiç kullanmadığı hâlde testleri yeşil
	// tutardı.
	return f.guncelle(userID, id, func(n *domain.Note) {
		n.Body = body
		n.Annotations = annotationlariCikar(n.Annotations, giden)
	})
}

// annotationlariCikar, verilen kimlikleri diziden düşürür.
func annotationlariCikar(
	in []domain.Annotation, giden []string,
) []domain.Annotation {
	if len(giden) == 0 {
		return in
	}
	sil := make(map[string]bool, len(giden))
	for _, id := range giden {
		sil[id] = true
	}
	var out []domain.Annotation
	for _, a := range in {
		if !sil[a.ID] {
			out = append(out, a)
		}
	}
	return out
}

func (f *fakeNoteStore) AddSource(
	_ context.Context, userID, id string, s domain.Source,
) (domain.Source, error) {
	f.sayac++
	s.ID = "kaynak-" + itoa(f.sayac)

	err := f.guncelle(userID, id, func(n *domain.Note) {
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

	err := f.guncelle(userID, id, func(n *domain.Note) {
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

	create    *command.CreateNoteHandler
	rename    *command.RenameNoteHandler
	body      *command.UpdateBodyHandler
	addSource *command.AddSourceHandler
	rmSource  *command.RemoveSourceHandler
	addTag    *command.AddTagHandler
	rmTag     *command.RemoveTagHandler
	status    *command.SetNoteStatusHandler
	move      *command.MoveNoteHandler
	delete    *command.DeleteNoteHandler

	setForm   *command.SetFormHandler
	setLayout *command.SetFormLayoutHandler
	setParts  *command.SetPartOrderHandler
	addTurn   *command.AddTurnHandler
	delTurn   *command.DeleteTurnHandler
}

func notKur() *notOrtam {
	topics := newFakeTopics()
	notes := newFakeNoteStore()

	return &notOrtam{
		topics:    topics,
		notes:     notes,
		create:    command.NewCreateNoteHandler(notes, topics),
		rename:    command.NewRenameNoteHandler(notes),
		body:      command.NewUpdateBodyHandler(notes),
		addSource: command.NewAddSourceHandler(notes),
		rmSource:  command.NewRemoveSourceHandler(notes),
		addTag:    command.NewAddTagHandler(notes),
		rmTag:     command.NewRemoveTagHandler(notes),
		status:    command.NewSetNoteStatusHandler(notes),
		move:      command.NewMoveNoteHandler(notes, topics),
		// Not silme BÖLÜM DEPOSU DA alıyor: not silinince bölümleri
		// de gidiyor (ADR-0036, 10 design → karar 3). Buradaki sahte
		// depo boş; bu testler bölüm kurmuyor.
		delete: command.NewDeleteNoteHandler(notes, newFakeSectionStore()),

		setForm:   command.NewSetFormHandler(notes),
		setLayout: command.NewSetFormLayoutHandler(notes),
		setParts:  command.NewSetPartOrderHandler(notes),
		addTurn:   command.NewAddTurnHandler(notes),
		delTurn:   command.NewDeleteTurnHandler(notes),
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

// acikla, test kurgusu için bir nota açıklama kaydı ekler.
//
// Handler'lardan GEÇMİYOR: açıklama uçları henüz yok ve bu testlerin
// konusu gövde kaydının açıklamalara ne yaptığı.
func (f *fakeNoteStore) acikla(id string, a domain.Annotation) {
	n, ok := f.rows[id]
	if !ok {
		return
	}
	n.Annotations = append(n.Annotations, a)
	f.rows[id] = n
}

// --- Açıklama (07, grup 5) ---
//
// Taklit GERÇEK gibi davranıyor: kimlik üretiyor, sıra numarası veriyor,
// sınırı uyguluyor. Yalnız hata dönen bir taklit, handler'ın bu yolları
// hiç kullanmadığı hâlde testleri yeşil tutardı.

func (f *fakeNoteStore) AddAnnotation(
	_ context.Context, userID, noteID, selectedText string,
) (string, error) {
	n, ok := f.rows[noteID]
	if !ok || n.UserID != userID {
		return "", application.ErrNoteNotFound()
	}
	if len(n.Annotations) >= domain.MaxAnnotationsPerNote {
		return "", application.ErrTooManyAnnotations()
	}

	f.sayac++
	id := fmt.Sprintf("%024d", f.sayac)
	n.Annotations = append(n.Annotations, domain.Annotation{
		ID: id, SelectedText: selectedText,
	})
	f.rows[noteID] = n
	return id, nil
}

func (f *fakeNoteStore) AddTurn(
	_ context.Context, userID, noteID, annotationID string,
	payload domain.Document,
) (string, error) {
	n, i, err := f.aciklama(userID, noteID, annotationID)
	if err != nil {
		return "", err
	}
	if len(n.Annotations[i].Turns) >= domain.MaxTurnsPerAnnotation {
		return "", application.ErrTooManyTurns()
	}

	f.sayac++
	id := fmt.Sprintf("t%d", f.sayac)
	n.Annotations[i].Turns = append(n.Annotations[i].Turns, domain.Turn{
		ID:      id,
		Seq:     domain.NextTurnSeq(n.Annotations[i]),
		Kind:    domain.TurnKindFree,
		Payload: payload,
	})
	f.rows[noteID] = n
	return id, nil
}

// SetFormTurn, dil notunu yazar: yoksa ekler, varsa TAZELER.
//
// Gerçek deponun davranışını izliyor; tazelemede halkanın kimliği ve
// sıra numarası değişmiyor.
func (f *fakeNoteStore) SetFormTurn(
	_ context.Context, userID, noteID, annotationID string,
	form domain.Form,
) (string, error) {
	n, i, err := f.aciklama(userID, noteID, annotationID)
	if err != nil {
		return "", err
	}

	for j := range n.Annotations[i].Turns {
		if n.Annotations[i].Turns[j].Kind == domain.TurnKindForm {
			kopya := form
			n.Annotations[i].Turns[j].Form = &kopya
			f.rows[noteID] = n
			return n.Annotations[i].Turns[j].ID, nil
		}
	}

	if len(n.Annotations[i].Turns) >= domain.MaxTurnsPerAnnotation {
		return "", application.ErrTooManyTurns()
	}

	f.sayac++
	id := fmt.Sprintf("t%d", f.sayac)
	kopya := form
	n.Annotations[i].Turns = append(n.Annotations[i].Turns, domain.Turn{
		ID:   id,
		Seq:  domain.NextTurnSeq(n.Annotations[i]),
		Kind: domain.TurnKindForm,
		Form: &kopya,
	})
	f.rows[noteID] = n
	return id, nil
}

func (f *fakeNoteStore) SetPartOrder(
	_ context.Context, userID, noteID, annotationID string,
	order []string,
) error {
	n, i, err := f.aciklama(userID, noteID, annotationID)
	if err != nil {
		return err
	}
	n.Annotations[i].PartOrder = order
	f.rows[noteID] = n
	return nil
}

func (f *fakeNoteStore) UpdateTurn(
	_ context.Context, userID, noteID, annotationID, turnID string,
	payload domain.Document,
) error {
	n, i, err := f.aciklama(userID, noteID, annotationID)
	if err != nil {
		return err
	}
	for j, t := range n.Annotations[i].Turns {
		if t.ID == turnID {
			n.Annotations[i].Turns[j].Payload = payload
			f.rows[noteID] = n
			return nil
		}
	}
	return application.ErrTurnNotFound()
}

func (f *fakeNoteStore) DeleteTurn(
	_ context.Context, userID, noteID, annotationID, turnID string,
) error {
	n, i, err := f.aciklama(userID, noteID, annotationID)
	if err != nil {
		return err
	}
	for j, t := range n.Annotations[i].Turns {
		if t.ID == turnID {
			turns := n.Annotations[i].Turns
			n.Annotations[i].Turns = append(turns[:j], turns[j+1:]...)
			f.rows[noteID] = n
			return nil
		}
	}
	return application.ErrTurnNotFound()
}

// aciklama, notu ve açıklamanın dizideki yerini bulur.
func (f *fakeNoteStore) aciklama(
	userID, noteID, annotationID string,
) (domain.Note, int, error) {
	n, ok := f.rows[noteID]
	if !ok || n.UserID != userID {
		return domain.Note{}, 0, application.ErrNoteNotFound()
	}
	for i, a := range n.Annotations {
		if a.ID == annotationID {
			return n, i, nil
		}
	}
	return domain.Note{}, 0, application.ErrAnnotationNotFound()
}

// AddTag ve RemoveTag, taklidin GERÇEK gibi davranan hâli: sınırı
// uyguluyor, bilinmeyen açıklamayı bildiriyor, aynı adı iki kere
// takmıyor.
//
// İlk hâli yalnız diziye ekliyordu ve iki test bu yüzden yanlış
// sebeple kırmızıya düştü: sınır ve bilinmeyen açıklama kontrolleri
// handler'da değil DEPODA, ve taklit onları hiç uygulamıyordu.
func (f *fakeNoteStore) AddTag(
	_ context.Context, userID, noteID, annotationID, tag string,
) error {
	bulundu := false
	var hata error

	err := f.guncelle(userID, noteID, func(n *domain.Note) {
		for i := range n.Annotations {
			if n.Annotations[i].ID != annotationID {
				continue
			}
			bulundu = true

			for _, m := range n.Annotations[i].Tags {
				if m == tag {
					return
				}
			}
			if len(n.Annotations[i].Tags) >= domain.MaxTagsPerAnnotation {
				hata = application.ErrTooManyTags()
				return
			}
			n.Annotations[i].Tags = append(n.Annotations[i].Tags, tag)
		}
	})
	if err != nil {
		return err
	}
	if hata != nil {
		return hata
	}
	if !bulundu {
		return application.ErrAnnotationNotFound()
	}
	return nil
}

func (f *fakeNoteStore) RemoveTag(
	_ context.Context, userID, noteID, annotationID, tag string,
) error {
	bulundu := false

	err := f.guncelle(userID, noteID, func(n *domain.Note) {
		for i := range n.Annotations {
			if n.Annotations[i].ID != annotationID {
				continue
			}
			bulundu = true

			kalan := make([]string, 0, len(n.Annotations[i].Tags))
			for _, m := range n.Annotations[i].Tags {
				if m != tag {
					kalan = append(kalan, m)
				}
			}
			n.Annotations[i].Tags = kalan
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
