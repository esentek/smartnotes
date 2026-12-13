// Bölüm gövdelerinin arama satırlarının gerçek MongoDB'ye
// karşı testleri (ADR-0019).

package infrastructure_test

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"smartnots/modules/notes/internal/domain"
	"smartnots/modules/notes/internal/infrastructure"
	"smartnots/pkg/mongodb"
)

// aramaliBolumDepo, arama dizini de kurulu bir bölüm deposu döner.
func searchableSectionStore(t *testing.T) (
	*infrastructure.SectionRepository,
	*infrastructure.NoteRepository,
	string,
) {
	t.Helper()

	r, notes, not := sectionStore(t)

	ctx := context.Background()
	if err := paylasilanDB.Collection(infrastructure.SearchCollection).
		Drop(ctx); err != nil {
		t.Fatalf("arama koleksiyonu düşürülemedi: %v", err)
	}
	if _, err := mongodb.EnsureIndexes(ctx, paylasilanDB,
		[]mongodb.IndexSet{infrastructure.SearchIndexes()}); err != nil {
		t.Fatalf("arama index'leri kurulamadı: %v", err)
	}

	// Notun kendi satırları index düşürüldüğü için gitti; gövdesini
	// yeniden yazarak geri getiriyoruz.
	if err := notes.UpdateBody(ctx, kullanici, not,
		domain.DocumentFromText("birinci sayfanın metni"), nil); err != nil {
		t.Fatalf("not gövdesi yazılamadı: %v", err)
	}

	return r, notes, not
}

// satirlar, bir türdeki arama satırlarını ham olarak döner.
func lines(
	t *testing.T, userID string, kind domain.SearchKind, query string,
) []struct {
	NoteID    bson.ObjectID `bson:"noteId"`
	SectionID string        `bson:"sectionId"`
	Text      string        `bson:"text"`
} {
	t.Helper()

	cur, err := paylasilanDB.Collection(infrastructure.SearchCollection).
		Find(context.Background(), bson.M{
			"userId": userID,
			"kind":   string(kind),
			"$text":  bson.M{"$search": query},
		})
	if err != nil {
		t.Fatalf("arama çalışmadı (%s / %q): %v", kind, query, err)
	}
	defer func() { _ = cur.Close(context.Background()) }()

	var out []struct {
		NoteID    bson.ObjectID `bson:"noteId"`
		SectionID string        `bson:"sectionId"`
		Text      string        `bson:"text"`
	}
	if err := cur.All(context.Background(), &out); err != nil {
		t.Fatalf("satırlar çözülemedi: %v", err)
	}
	return out
}

// --- Görev 5.2: dizin DEĞİŞMİYOR ---

func TestSearchIndexKeysAreUnchangedBySections(t *testing.T) {
	// ADR-0035: bileşik metin dizini `{userId, kind, text}` ve ön
	// eşitlikleri ZORUNLU. `sectionId` dizine GİRMİYOR — girerse
	// sorgunun ona da eşitlik vermesi gerekir ve var olan bütün arama
	// sorguları kırılır.
	set := infrastructure.SearchIndexes()

	bulundu := false
	for _, m := range set.Models {
		keys, ok := m.Keys.(bson.D)
		if !ok {
			continue
		}
		var names []string
		for _, k := range keys {
			names = append(names, k.Key)
		}
		if len(names) == 3 &&
			names[0] == "userId" && names[1] == "kind" && names[2] == "text" {
			bulundu = true
		}
		for _, name := range names {
			if name == "sectionId" {
				t.Fatal("sectionId metin dizinine girdi — ADR-0035'in ön " +
					"eşitlik sözleşmesi bozulur")
			}
		}
	}
	if !bulundu {
		t.Fatal("{userId, kind, text} dizini bulunamadı")
	}
}

// --- Görev 5.3: satır üretiliyor ve kaldırılıyor ---

func TestSectionBodyProducesASearchRow(t *testing.T) {
	r, _, not := searchableSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")
	if err := r.UpdateBody(ctx, kullanici, not, section,
		domain.DocumentFromText("bölümün içindeki transaction"),
		nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	got := lines(t, kullanici, domain.SearchKindBody, "transaction")
	if len(got) != 1 {
		t.Fatalf("%d satır döndü, 1 beklenirdi", len(got))
	}
	if got[0].SectionID != section {
		t.Fatalf("satır bölüm kimliği taşımıyor: %q", got[0].SectionID)
	}
}

func TestSectionBodyRowDoesNotOverwriteTheNoteRow(t *testing.T) {
	// EN KRİTİK TEST. İkisinin de `kind` değeri "body" ve `noteId`
	// aynı; anahtar süzgeci `sectionId` taşımasa bölümün satırı notun
	// satırını EZER ve birinci sayfa aramada kaybolur.
	r, _, not := searchableSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")
	if err := r.UpdateBody(ctx, kullanici, not, section,
		domain.DocumentFromText("bölümün metni"), nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	// Birinci sayfa HÂLÂ bulunuyor.
	notunkiler := lines(t, kullanici, domain.SearchKindBody, "birinci")
	if len(notunkiler) != 1 {
		t.Fatalf("notun gövde satırı kayboldu: %d satır", len(notunkiler))
	}
	if notunkiler[0].SectionID != "" {
		t.Fatalf("notun satırı bölüm kimliği taşıyor: %q",
			notunkiler[0].SectionID)
	}

	// Bölüm de bulunuyor.
	bolumunkiler := lines(t, kullanici, domain.SearchKindBody, "bölümün")
	if len(bolumunkiler) != 1 {
		t.Fatalf("bölümün gövde satırı yok: %d satır", len(bolumunkiler))
	}
}

func TestTwoSectionsDoNotOverwriteEachOther(t *testing.T) {
	r, _, not := searchableSectionStore(t)
	ctx := context.Background()

	bir := addSection(t, r, not, "bir")
	iki := addSection(t, r, not, "iki")

	if err := r.UpdateBody(ctx, kullanici, not, bir,
		domain.DocumentFromText("ortakkelime birinci"), nil); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}
	if err := r.UpdateBody(ctx, kullanici, not, iki,
		domain.DocumentFromText("ortakkelime ikinci"), nil); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	got := lines(t, kullanici, domain.SearchKindBody, "ortakkelime")
	if len(got) != 2 {
		t.Fatalf("%d satır döndü, 2 beklenirdi", len(got))
	}
	identities := map[string]bool{}
	for _, s := range got {
		identities[s.SectionID] = true
	}
	if !identities[bir] || !identities[iki] {
		t.Fatalf("iki bölüm ayrı satır üretmedi: %v", identities)
	}
}

func TestEmptyingASectionBodyRemovesItsRow(t *testing.T) {
	r, _, not := searchableSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")
	if err := r.UpdateBody(ctx, kullanici, not, section,
		domain.DocumentFromText("gidecekkelime"), nil); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}
	if len(lines(t, kullanici, domain.SearchKindBody, "gidecekkelime")) != 1 {
		t.Fatal("satır hiç yazılmadı")
	}

	// Gövde boşalınca satır SİLİNİYOR, boş satır tutulmuyor.
	if err := r.UpdateBody(ctx, kullanici, not, section,
		domain.EmptyDocument(), nil); err != nil {
		t.Fatalf("boşaltılamadı: %v", err)
	}
	if n := len(lines(
		t, kullanici, domain.SearchKindBody, "gidecekkelime")); n != 0 {
		t.Fatalf("%d satır kaldı", n)
	}
}

func TestDeletingASectionRemovesItsSearchRows(t *testing.T) {
	r, _, not := searchableSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")
	if err := r.UpdateBody(ctx, kullanici, not, section,
		domain.DocumentFromText("silinecekkelime"), nil); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}
	if _, err := r.AddAnnotation(
		ctx, kullanici, not, section, "aciklamakelimesi"); err != nil {
		t.Fatalf("açıklama eklenemedi: %v", err)
	}

	if err := r.Delete(ctx, kullanici, not, section); err != nil {
		t.Fatalf("silinemedi: %v", err)
	}

	if n := len(lines(
		t, kullanici, domain.SearchKindBody, "silinecekkelime")); n != 0 {
		t.Fatalf("gövde satırı kaldı: %d", n)
	}
	if n := len(lines(t, kullanici,
		domain.SearchKindAnnotation, "aciklamakelimesi")); n != 0 {
		t.Fatalf("açıklama satırı kaldı: %d", n)
	}

	// Notun kendi satırı DURUYOR.
	if n := len(lines(
		t, kullanici, domain.SearchKindBody, "birinci")); n != 1 {
		t.Fatalf("notun satırı da silindi: %d", n)
	}
}

func TestDeletingTheNoteRemovesSectionRowsToo(t *testing.T) {
	r, notes, not := searchableSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")
	if err := r.UpdateBody(ctx, kullanici, not, section,
		domain.DocumentFromText("notlasilecek"), nil); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	// `DeleteByNote` arama satırlarını `noteId` ile siliyor, yani
	// bölüm satırları da gidiyor — ayrı bir temizlik gerekmiyor.
	if err := notes.Delete(ctx, kullanici, not); err != nil {
		t.Fatalf("not silinemedi: %v", err)
	}

	if n := len(lines(
		t, kullanici, domain.SearchKindBody, "notlasilecek")); n != 0 {
		t.Fatalf("bölümün satırı kaldı: %d", n)
	}
}

// --- Notun açıklamalarını yazmak bölümünkileri SİLMİYOR ---

func TestWritingNoteAnnotationsDoesNotPruneSectionRows(t *testing.T) {
	// Bu bir hata önlemesi: `PruneAnnotations` süzgeci `sectionId`
	// şartı taşımasa, notun gövdesini kaydetmek o notun BÜTÜN
	// bölümlerinin açıklama satırlarını silerdi.
	r, notes, not := searchableSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")
	if _, err := r.AddAnnotation(
		ctx, kullanici, not, section, "bolumunaciklamasi"); err != nil {
		t.Fatalf("açıklama eklenemedi: %v", err)
	}
	if n := len(lines(t, kullanici,
		domain.SearchKindAnnotation, "bolumunaciklamasi")); n != 1 {
		t.Fatalf("satır yazılmadı: %d", n)
	}

	// Notun gövdesini yazıyoruz: notun kendi açıklaması yok, yani
	// `keep` listesi BOŞ geliyor.
	if err := notes.UpdateBody(ctx, kullanici, not,
		domain.DocumentFromText("yeni birinci sayfa"), nil); err != nil {
		t.Fatalf("not gövdesi yazılamadı: %v", err)
	}

	if n := len(lines(t, kullanici,
		domain.SearchKindAnnotation, "bolumunaciklamasi")); n != 1 {
		t.Fatalf("bölümün açıklama satırı silindi: %d", n)
	}
}

func TestSectionAnnotationProducesARowWithBothIDs(t *testing.T) {
	r, _, not := searchableSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")
	aid, err := r.AddAnnotation(ctx, kullanici, not, section, "isaretlicumle")
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}

	got := lines(t, kullanici, domain.SearchKindAnnotation, "isaretlicumle")
	if len(got) != 1 {
		t.Fatalf("%d satır döndü", len(got))
	}
	if got[0].SectionID != section {
		t.Fatalf("bölüm kimliği %q", got[0].SectionID)
	}
	if aid == "" {
		t.Fatal("açıklama kimliği boş")
	}
}

// --- Görev 5.4, 5.5, 5.6: arama SORGUSU (boru hattı) ---

func TestSearchReturnsOneHitPerPage(t *testing.T) {
	r, _, not := searchableSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")
	if err := r.UpdateBody(ctx, kullanici, not, section,
		domain.DocumentFromText("ayniKelime bölümde"), nil); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	// Aynı kelimeyi notun kendi gövdesine de yazıyoruz.
	notes := infrastructure.NewNoteRepository(paylasilanDB)
	if err := notes.UpdateBody(ctx, kullanici, not,
		domain.DocumentFromText("ayniKelime birinci sayfada"), nil); err != nil {
		t.Fatalf("not gövdesi yazılamadı: %v", err)
	}

	search := infrastructure.NewSearchIndex(paylasilanDB)
	hits, total, err := search.Search(
		ctx, kullanici, domain.SearchKindBody, "ayniKelime", 20)
	if err != nil {
		t.Fatalf("arama yapılamadı: %v", err)
	}

	// İKİ AYRI SONUÇ SATIRI: her sayfa için bir tane.
	if total != 2 {
		t.Fatalf("toplam %d, 2 beklenirdi", total)
	}
	if len(hits) != 2 {
		t.Fatalf("%d satır döndü", len(hits))
	}
}

func TestSearchHitCarriesTheSectionTitle(t *testing.T) {
	r, _, not := searchableSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate nedir")
	if err := r.UpdateBody(ctx, kullanici, not, section,
		domain.DocumentFromText("yalnizBolumde geçiyor"), nil); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	search := infrastructure.NewSearchIndex(paylasilanDB)
	hits, _, err := search.Search(
		ctx, kullanici, domain.SearchKindBody, "yalnizBolumde", 20)
	if err != nil {
		t.Fatalf("arama yapılamadı: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("%d satır döndü", len(hits))
	}

	if hits[0].SectionID != section {
		t.Fatalf("bölüm kimliği %q", hits[0].SectionID)
	}
	if hits[0].SectionTitle != "Aggregate nedir" {
		t.Fatalf("bölüm adı %q", hits[0].SectionTitle)
	}
	// Notun adı ve konu başlığı DA geliyor: satır üçünü birlikte
	// gösteriyor.
	if hits[0].NoteTitle == "" {
		t.Fatal("not adı gelmedi")
	}
}

func TestFirstPageHitCarriesNoSectionTitle(t *testing.T) {
	// Depo yalnız notun birinci sayfasının satırını yazmak için
	// kuruluyor; bu test bölüm eklemiyor.
	searchableSectionStore(t)
	ctx := context.Background()

	search := infrastructure.NewSearchIndex(paylasilanDB)
	hits, _, err := search.Search(
		ctx, kullanici, domain.SearchKindBody, "birinci", 20)
	if err != nil {
		t.Fatalf("arama yapılamadı: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("%d satır döndü", len(hits))
	}

	// Eşleşme notun kendi gövdesinde: bölüm adı YAZILMIYOR
	// (`note-search` spec'i).
	if hits[0].SectionID != "" || hits[0].SectionTitle != "" {
		t.Fatalf("birinci sayfa bölüm bilgisi taşıyor: %q / %q",
			hits[0].SectionID, hits[0].SectionTitle)
	}
}

func TestSearchDoesNotLeakOtherAccountsSections(t *testing.T) {
	r, notes, not := searchableSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")
	if err := r.UpdateBody(ctx, kullanici, not, section,
		domain.DocumentFromText("gizliKelime"), nil); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}
	_ = notes

	search := infrastructure.NewSearchIndex(paylasilanDB)
	hits, total, err := search.Search(
		ctx, digeri, domain.SearchKindBody, "gizliKelime", 20)
	if err != nil {
		t.Fatalf("arama yapılamadı: %v", err)
	}
	if total != 0 || len(hits) != 0 {
		t.Fatalf("başka hesaba sızdı: %d satır", len(hits))
	}
}

func TestHitOfADeletedSectionCannotBeOpened(t *testing.T) {
	// Bölüm silinince arama satırları da siliniyor, yani normalde
	// sonuç hiç çıkmıyor. Yarıda kalmış bir silmede satır kalabilir;
	// o satıra tıklamak kaydın varlığını SIZDIRMAMALI.
	r, _, not := searchableSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")
	if err := r.UpdateBody(ctx, kullanici, not, section,
		domain.DocumentFromText("kalankelime"), nil); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	// Bölümü ELLE siliyoruz, arama satırına dokunmadan — yarıda
	// kalmış silmenin taklidi.
	oid, _ := bson.ObjectIDFromHex(section)
	if _, err := paylasilanDB.Collection("sections").
		DeleteOne(ctx, bson.M{"_id": oid}); err != nil {
		t.Fatalf("elle silinemedi: %v", err)
	}

	search := infrastructure.NewSearchIndex(paylasilanDB)
	hits, _, err := search.Search(
		ctx, kullanici, domain.SearchKindBody, "kalankelime", 20)
	if err != nil {
		t.Fatalf("arama yapılamadı: %v", err)
	}

	// SATIR DÜŞMÜYOR ama bölüm adı BOŞ geliyor: `preserveNullAndEmpty
	// Arrays` sayesinde satır kalıyor, bağlanacak bölüm olmadığı için
	// ad yazılmıyor.
	if len(hits) != 1 {
		t.Fatalf("%d satır döndü, 1 beklenirdi", len(hits))
	}
	if hits[0].SectionTitle != "" {
		t.Fatalf("silinmiş bölümün adı geldi: %q", hits[0].SectionTitle)
	}

	// O sayfaya gitmek BULUNAMADI diyor ve "vardı ama silindi" demiyor.
	if _, err := r.FindByID(ctx, kullanici, not, section); err == nil {
		t.Fatal("silinmiş bölüm okunabildi")
	} else if k := codeOf(t, err); k != "section.not_found" {
		t.Fatalf("kod %q", k)
	}
}
