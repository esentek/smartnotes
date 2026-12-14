// Bölüm handler'larının testleri. Depo sahte; gerçek MongoDB
// uyarlamasının testleri infrastructure/ altında (ADR-0019).

package command_test

import (
	"context"
	"errors"
	"testing"

	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
)

const (
	testNot = "not-1"
	foreign = "baska-not"
)

// sectionEnv, bölüm handler'larını ve sahte depoyu kurar.
type sectionEnv struct {
	store   *fakeSectionStore
	create  *command.CreateSectionHandler
	rename  *command.RenameSectionHandler
	body    *command.UpdateSectionBodyHandler
	reorder *command.ReorderSectionHandler
	remove  *command.DeleteSectionHandler
}

func setupSection() *sectionEnv {
	s := newFakeSectionStore()
	s.addNote(testNot, user)
	s.addNote(foreign, theOther)

	return &sectionEnv{
		store:   s,
		create:  command.NewCreateSectionHandler(s),
		rename:  command.NewRenameSectionHandler(s),
		body:    command.NewUpdateSectionBodyHandler(s),
		reorder: command.NewReorderSectionHandler(s),
		remove:  command.NewDeleteSectionHandler(s),
	}
}

// sectionCode, hatanın uygulama kodunu DÖNDÜRÜR.
//
// `wantCode` kodu bekleneni karşılaştırıyor; burada İKİ HATANIN kodu
// birbiriyle karşılaştırılıyor, yani beklenen bir değer yok. Sınanan şey
// iki ayrı durumun aynı cevabı vermesi (ADR-0012).
func sectionCode(t *testing.T, err error) string {
	t.Helper()

	ae, ok := apperr.From(err)
	if !ok {
		t.Fatalf("apperr beklendi, gelen: %v", err)
	}
	return ae.Code
}

// --- Görev 4.1: bölüm ekleme ---

func TestCreateSectionAssignsOrderAndReturnsIt(t *testing.T) {
	e := setupSection()

	first, err := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Giriş"})
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}
	if first.Order != 0 {
		t.Fatalf("ilk bölümün sırası %d, 0 beklenirdi", first.Order)
	}
	if first.ID == "" {
		t.Fatal("kimlik dönmedi")
	}

	second, err := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Aggregate"})
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}
	// SONA EKLENİYOR.
	if second.Order != 1 {
		t.Fatalf("ikinci bölümün sırası %d, 1 beklenirdi", second.Order)
	}
}

func TestCreateSectionTrimsTitle(t *testing.T) {
	e := setupSection()

	got, err := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "  Giriş  "})
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}
	if got.Title != "Giriş" {
		t.Fatalf("ad kırpılmadı: %q", got.Title)
	}
}

func TestCreateSectionRejectsEmptyTitle(t *testing.T) {
	e := setupSection()

	for _, name := range []string{"", "   ", "\t"} {
		_, err := e.create.Handle(session(user),
			&command.CreateSectionRequest{NoteID: testNot, Title: name})
		if err == nil {
			t.Fatalf("%q kabul edildi", name)
		}
		wantCode(t, err, "section.title_invalid")
	}
}

func TestCreateSectionStartsWithEmptyBody(t *testing.T) {
	e := setupSection()

	// İstek gövde ALANI TAŞIMIYOR; bölüm boş gövdeyle doğuyor.
	got, err := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Giriş"})
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}
	if domain.PlainText(got.Body) != "" {
		t.Fatalf("yeni bölüm boş gövdeyle doğmadı: %q",
			domain.PlainText(got.Body))
	}
}

func TestCreateSectionWithoutSessionIsRejected(t *testing.T) {
	e := setupSection()

	// İKİNCİ SAVUNMA HATTI: koruma tablosu bu ucu zaten oturumsuz
	// geçirmiyor, ama tablodan bir önek kaçarsa handler yine veri
	// yazmıyor (ADR-0027 kural 1).
	_, err := e.create.Handle(context.Background(),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Giriş"})
	if err == nil {
		t.Fatal("oturumsuz istek kabul edildi")
	}
	wantCode(t, err, "auth.no_session")
}

// --- Görev 4.5: sahiplik ---

func TestCreateSectionOnOtherAccountsNoteIsRejected(t *testing.T) {
	e := setupSection()

	// Not kimliği DOĞRU ama başka hesabın notu.
	_, err := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: foreign, Title: "sızma"})
	if err == nil {
		t.Fatal("başka hesabın notuna bölüm eklendi")
	}
	wantCode(t, err, "note.not_found")
}

func TestMissingNoteAndForeignNoteAnswerTheSame(t *testing.T) {
	e := setupSection()

	_, errMissing := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: "hic-olmayan", Title: "a"})
	_, errForeign := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: foreign, Title: "a"})

	if errMissing == nil || errForeign == nil {
		t.Fatal("ikisi de reddedilmeliydi")
	}
	// İKİ DURUM AYIRT EDİLMİYOR: ayırt edilirse "o not var ama senin
	// değil" bilgisi sızar (ADR-0012).
	if sectionCode(t, errMissing) != sectionCode(t, errForeign) {
		t.Fatalf("farklı cevap: %q / %q",
			sectionCode(t, errMissing), sectionCode(t, errForeign))
	}
}

func TestSectionOfOtherAccountCannotBeRenamed(t *testing.T) {
	e := setupSection()

	got, err := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Giriş"})
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}

	_, err = e.rename.Handle(session(theOther), &command.RenameSectionRequest{
		NoteID: testNot, ID: got.ID, Title: "sızma"})
	if err == nil {
		t.Fatal("başka hesap adı değiştirdi")
	}
	wantCode(t, err, "section.not_found")
}

func TestSectionCannotBeReachedThroughAnotherNote(t *testing.T) {
	e := setupSection()
	e.store.addNote("not-2", user)

	got, err := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Giriş"})
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}

	// AYNI hesap, YANLIŞ not. Bölüm kimliği tek başına yetmiyor:
	// `noteId` olmadan başka bir notun bölümü bu notun sayfası gibi
	// açılabilirdi (ADR-0012).
	_, err = e.rename.Handle(session(user), &command.RenameSectionRequest{
		NoteID: "not-2", ID: got.ID, Title: "yeni"})
	if err == nil {
		t.Fatal("bölüme başka notun üzerinden erişildi")
	}
}

// --- Görev 4.2: ad, gövde, sıra, silme ---

func TestRenameSectionKeepsBodyAndOrder(t *testing.T) {
	e := setupSection()

	_, _ = e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "bir"})
	second, _ := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "iki"})

	if _, err := e.body.Handle(session(user),
		&command.UpdateSectionBodyRequest{
			NoteID: testNot, ID: second.ID,
			Body: domain.DocumentFromText("duran metin"),
		}); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	got, err := e.rename.Handle(session(user),
		&command.RenameSectionRequest{
			NoteID: testNot, ID: second.ID, Title: "yeni ad"})
	if err != nil {
		t.Fatalf("ad değiştirilemedi: %v", err)
	}
	if got.Title != "yeni ad" {
		t.Errorf("ad %q", got.Title)
	}
	if got.Order != 1 {
		t.Errorf("sıra değişti: %d", got.Order)
	}
	if domain.PlainText(got.Body) == "" {
		t.Error("gövde kayboldu")
	}
}

func TestUpdateSectionBodyPassesTheSameWhitelist(t *testing.T) {
	e := setupSection()

	got, _ := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Giriş"})

	// Tanınmayan düğüm ATILIYOR ama çocukları kurtuluyor ve istek
	// HATA DÖNDÜRMÜYOR — notun gövdesiyle aynı davranış (ADR-0032).
	dirty := domain.Document{
		Type: "doc",
		Content: []domain.Node{{
			Type: "uydurma",
			Content: []domain.Node{{
				Type:    "paragraph",
				Content: []domain.Node{{Type: "text", Text: "kurtulan"}},
			}},
		}},
	}

	saved, err := e.body.Handle(session(user),
		&command.UpdateSectionBodyRequest{
			NoteID: testNot, ID: got.ID, Body: dirty})
	if err != nil {
		t.Fatalf("tanınmayan düğüm hata döndürdü: %v", err)
	}
	if domain.PlainText(saved.Body) == "" {
		t.Fatal("çocuk düğüm kurtarılmadı")
	}
}

func TestUpdateSectionBodyDropsOrphanAnnotations(t *testing.T) {
	e := setupSection()

	got, _ := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Giriş"})

	// Açıklamaları doğrudan depoya koyuyoruz: açıklama uçları ayrı
	// görevde (4.6). Burada sınanan şey gövde yazmanın silme listesi.
	s := e.store.rows[got.ID]
	s.Annotations = []domain.Annotation{
		{ID: "aaaaaaaaaaaaaaaaaaaaaaaa", SelectedText: "kalan"},
		{ID: "bbbbbbbbbbbbbbbbbbbbbbbb", SelectedText: "giden"},
	}
	e.store.rows[got.ID] = s

	saved, err := e.body.Handle(session(user),
		&command.UpdateSectionBodyRequest{
			NoteID: testNot, ID: got.ID,
			Body:                 domain.DocumentFromText("yeni"),
			RemovedAnnotationIDs: []string{"bbbbbbbbbbbbbbbbbbbbbbbb"},
		})
	if err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}
	if len(saved.Annotations) != 1 {
		t.Fatalf("%d açıklama kaldı, 1 beklenirdi", len(saved.Annotations))
	}
	if saved.Annotations[0].ID != "aaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Fatalf("yanlış açıklama kaldı: %q", saved.Annotations[0].ID)
	}
}

func TestReorderReturnsTheWholeList(t *testing.T) {
	e := setupSection()

	_, _ = e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "bir"})
	_, _ = e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "iki"})
	third, _ := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "uc"})

	rows, err := e.reorder.Handle(session(user),
		&command.ReorderSectionRequest{
			NoteID: testNot, ID: third.ID, Order: 0})
	if err != nil {
		t.Fatalf("taşınamadı: %v", err)
	}

	// BÜTÜN LİSTE dönüyor: taşıma aradaki bütün sıraları değiştiriyor.
	want := []string{"uc", "bir", "iki"}
	if len(rows.Sections) != len(want) {
		t.Fatalf("%d bölüm döndü", len(rows.Sections))
	}
	for i, name := range want {
		if rows.Sections[i].Title != name {
			t.Fatalf("%d. sırada %q, beklenen %q",
				i, rows.Sections[i].Title, name)
		}
		if rows.Sections[i].Order != i {
			t.Fatalf("%q sırası %d, beklenen %d",
				name, rows.Sections[i].Order, i)
		}
	}
}

func TestReorderOutOfRangeIsRejectedByHandler(t *testing.T) {
	e := setupSection()

	got, _ := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "bir"})

	for _, target := range []int{-1, 5} {
		_, err := e.reorder.Handle(session(user),
			&command.ReorderSectionRequest{
				NoteID: testNot, ID: got.ID, Order: target})
		if err == nil {
			t.Fatalf("%d hedefi kabul edildi", target)
		}
		wantCode(t, err, "section.order_invalid")
	}
}

func TestDeleteSectionClosesTheGap(t *testing.T) {
	e := setupSection()

	_, _ = e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "bir"})
	second, _ := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "iki"})
	_, _ = e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "uc"})

	if _, err := e.remove.Handle(session(user),
		&command.DeleteSectionRequest{
			NoteID: testNot, ID: second.ID}); err != nil {
		t.Fatalf("silinemedi: %v", err)
	}

	rest := e.store.noteMatches(user, testNot)
	if len(rest) != 2 {
		t.Fatalf("%d bölüm kaldı", len(rest))
	}
	for i, s := range rest {
		if s.Order != i {
			t.Fatalf("%q sırası %d, beklenen %d", s.Title, s.Order, i)
		}
	}
}

func TestDeleteSectionWorksWhenFull(t *testing.T) {
	e := setupSection()

	got, _ := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "dolu"})
	if _, err := e.body.Handle(session(user),
		&command.UpdateSectionBodyRequest{
			NoteID: testNot, ID: got.ID,
			Body: domain.DocumentFromText("içinde metin var"),
		}); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	// Konu başlığının "içi boşsa silinir" kuralı buraya TAŞINMIYOR
	// (10 design → karar 6).
	if _, err := e.remove.Handle(session(user),
		&command.DeleteSectionRequest{
			NoteID: testNot, ID: got.ID}); err != nil {
		t.Fatalf("dolu bölüm silinemedi: %v", err)
	}
}

func TestSectionCountLimitIsEnforced(t *testing.T) {
	e := setupSection()

	for i := 0; i < domain.MaxSectionsPerNote; i++ {
		if _, err := e.create.Handle(session(user),
			&command.CreateSectionRequest{
				NoteID: testNot, Title: "bolum"}); err != nil {
			t.Fatalf("%d. bölüm eklenemedi: %v", i, err)
		}
	}

	_, err := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "fazla"})
	if err == nil {
		t.Fatal("sınır aşıldı")
	}
	wantCode(t, err, "section.too_many")
}

func TestRepositoryErrorsSurface(t *testing.T) {
	e := setupSection()

	// Depo hatası YUTULMUYOR: sarılmadan yukarı çıkıyor, yoksa
	// "bulunamadı" ile "yazma başarısız" ayırt edilemezdi.
	broken := errors.New("veritabanı düştü")
	e.store.failWith("Create", broken)

	_, err := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Giriş"})
	if !errors.Is(err, broken) {
		t.Fatalf("depo hatası yutuldu: %v", err)
	}
}

// --- Not silinince bölümleri de gidiyor (ÜRETİM YOLU) ---

func TestDeleteNoteHandlerAlsoDeletesSections(t *testing.T) {
	// BU TEST BİR HATADAN DOĞDU. `DeleteByNote` depoda yazılıydı ama
	// `DeleteNoteHandler`'a hiç bağlanmamıştı: not siliniyor,
	// bölümleri kalıyordu. Depo testi yeşildi çünkü silmeyi ELLE
	// yapıyordu — üretim yolunu hiç çağırmıyordu. Hata tarayıcıda
	// uçtan uca kontrolde çıktı.
	//
	// Bu test üretim yolunu çağırıyor: handler'ın kendisini.
	e := setupSection()

	_, err := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Giriş"})
	if err != nil {
		t.Fatalf("bölüm eklenemedi: %v", err)
	}
	if len(e.store.noteMatches(user, testNot)) != 1 {
		t.Fatal("test kurgusu: bölüm yazılmadı")
	}

	notes := newFakeNoteStore()
	notes.rows[testNot] = domain.Note{
		ID: testNot, UserID: user, TopicID: "t1", Title: "Deneme 1",
	}

	remove := command.NewDeleteNoteHandler(notes, e.store)
	if _, err := remove.Handle(session(user),
		&command.DeleteNoteRequest{ID: testNot}); err != nil {
		t.Fatalf("not silinemedi: %v", err)
	}

	if n := len(e.store.noteMatches(user, testNot)); n != 0 {
		t.Fatalf("%d bölüm kaldı — not silindi ama bölümleri gitmedi", n)
	}
}

func TestDeleteNoteDoesNotTouchOtherNotesSections(t *testing.T) {
	e := setupSection()
	e.store.addNote("not-2", user)

	if _, err := e.create.Handle(session(user),
		&command.CreateSectionRequest{
			NoteID: testNot, Title: "silinecek"}); err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}
	if _, err := e.create.Handle(session(user),
		&command.CreateSectionRequest{
			NoteID: "not-2", Title: "duracak"}); err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}

	notes := newFakeNoteStore()
	notes.rows[testNot] = domain.Note{
		ID: testNot, UserID: user, TopicID: "t1", Title: "Deneme 1",
	}

	remove := command.NewDeleteNoteHandler(notes, e.store)
	if _, err := remove.Handle(session(user),
		&command.DeleteNoteRequest{ID: testNot}); err != nil {
		t.Fatalf("not silinemedi: %v", err)
	}

	if n := len(e.store.noteMatches(user, "not-2")); n != 1 {
		t.Fatalf("başka notun bölümü silindi: %d kaldı", n)
	}
}

// --- Silinen bölümün bağları sökülüyor (ADR-0036) ---

// bodyWithRef, verilen bölüme referans veren bir gövde üretir.
func bodyWithRef(text, sectionID string) domain.Document {
	return domain.Document{
		Type: "doc",
		Content: []domain.Node{{
			Type: "paragraph",
			Content: []domain.Node{{
				Type: "text",
				Text: text,
				Marks: []domain.Mark{{
					Type:  "sectionRef",
					Attrs: domain.MarkAttrs{SectionID: sectionID},
				}},
			}},
		}},
	}
}

func TestDeletingASectionStripsReferencesToIt(t *testing.T) {
	// BU TEST BİR HATADAN DOĞDU. Bölüm silinince ona bağlanan
	// metinler altı çizili kalıyor, tıklanınca hiçbir şey olmuyordu.
	// İlk çözüm onları çizimde düz metne düşürmekti — ölü işaret
	// belgede duruyordu. Doğrusu işareti SÖKMEK.
	e := setupSection()

	targetB, err := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Hedef"})
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}
	linking, err := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Bağlayan"})
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}

	if _, err := e.body.Handle(session(user),
		&command.UpdateSectionBodyRequest{
			NoteID: testNot, ID: linking.ID,
			Body: bodyWithRef("bir önceki bölümde", targetB.ID),
		}); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	// Kurgu doğru mu: referans gerçekten duruyor.
	once := e.store.rows[linking.ID]
	if n := domain.CountSectionRefs(once.Body, targetB.ID); n != 1 {
		t.Fatalf("test kurgusu: %d referans", n)
	}

	if _, err := e.remove.Handle(session(user),
		&command.DeleteSectionRequest{
			NoteID: testNot, ID: targetB.ID}); err != nil {
		t.Fatalf("silinemedi: %v", err)
	}

	after := e.store.rows[linking.ID]
	if n := domain.CountSectionRefs(after.Body, targetB.ID); n != 0 {
		t.Fatalf("%d referans kaldı — silinen bölüme bağ duruyor", n)
	}

	// METİN YERİNDE: sökülen şey yalnız işaret.
	if domain.PlainText(after.Body) == "" {
		t.Fatal("metin de silindi")
	}
}

func TestDeletingASectionKeepsReferencesToOtherSections(t *testing.T) {
	// Bir bölümü silmek BÜTÜN referansları götürmemeli.
	e := setupSection()

	doomed, _ := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Silinecek"})
	kept, _ := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Duracak"})
	linking, _ := e.create.Handle(session(user),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Bağlayan"})

	if _, err := e.body.Handle(session(user),
		&command.UpdateSectionBodyRequest{
			NoteID: testNot, ID: linking.ID,
			Body: bodyWithRef("duracak olana", kept.ID),
		}); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	if _, err := e.remove.Handle(session(user),
		&command.DeleteSectionRequest{
			NoteID: testNot, ID: doomed.ID}); err != nil {
		t.Fatalf("silinemedi: %v", err)
	}

	after := e.store.rows[linking.ID]
	if n := domain.CountSectionRefs(after.Body, kept.ID); n != 1 {
		t.Fatalf("duran bölümün referansı gitti: %d", n)
	}
}
