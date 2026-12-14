// Defter özetinin testleri. GERÇEK MongoDB'ye karşı koşuyor:
// toplama borusu taklit edilemez (ADR-0019).

package infrastructure_test

import (
	"context"
	"testing"

	"smartnots/modules/notes/internal/domain"
	"smartnots/modules/notes/internal/infrastructure"
	"smartnots/pkg/mongodb"
)

// summaryStore, özet okuyucusunu ve ihtiyaç duyduğu depoları kurar.
func summaryStore(t *testing.T) (
	*infrastructure.DeskSummary,
	*infrastructure.NoteRepository,
	*infrastructure.TopicRepository,
	*infrastructure.SectionRepository,
) {
	t.Helper()

	notes, topics := noteStore(t)

	if _, err := mongodb.EnsureIndexes(context.Background(), sharedDB,
		[]mongodb.IndexSet{infrastructure.SectionIndexes()}); err != nil {
		t.Fatalf("bölüm index'leri kurulamadı: %v", err)
	}

	return infrastructure.NewDeskSummary(sharedDB), notes, topics,
		infrastructure.NewSectionRepository(sharedDB)
}

// addSectionFor, BAŞKA bir hesap için bölüm yazar.
//
// Var olan bolumEkle yardımcısı kullanıcıyı sabit tutuyor; sahiplik
// testinin öteki hesaba da bölüm yazması gerekiyor.
func addSectionFor(
	t *testing.T, r *infrastructure.SectionRepository,
	userID, notID, name string,
) string {
	t.Helper()

	id, err := r.Create(context.Background(), userID, notID,
		domain.Section{Title: name, Body: domain.EmptyDocument()})
	if err != nil {
		t.Fatalf("%q yazılamadı: %v", name, err)
	}
	return id
}

// readSummary, özeti okur.
func readSummary(
	t *testing.T, s *infrastructure.DeskSummary, userID string,
) (notes, topics, annotations, tags int) {
	t.Helper()

	out, err := s.Summary(context.Background(), userID)
	if err != nil {
		t.Fatalf("özet okunamadı: %v", err)
	}
	return out.Notes, out.Topics, out.Annotations, out.Tags
}

func TestSummaryCountsTheWholeNotebook(t *testing.T) {
	// Sayılar defterin TAMAMINI kapsıyor: ağacın ayrı dallarındaki notlar
	// ve bütün okuma statüleri birlikte sayılıyor.
	summary, notes, topics, _ := summaryStore(t)

	software := add(t, topics, user, "", "Yazılım")
	database := add(t, topics, user, "", "Veritabanı")
	// Alt başlık da sayılıyor: ağaç iç içe, sayı yalnız kökleri değil
	// tamamını kapsıyor.
	add(t, topics, user, software, "DDD", software)

	addNote(t, notes, user, software, "Aggregate", domain.StatusToRead)
	addNote(t, notes, user, software, "Entity", domain.StatusRead)
	addNote(t, notes, user, database, "Mongo", domain.StatusToReread)

	n, b, _, _ := readSummary(t, summary, user)
	if n != 3 {
		t.Errorf("not sayısı %d, beklenen 3", n)
	}
	if b != 3 {
		t.Errorf("konu başlığı sayısı %d, beklenen 3", b)
	}
}

func TestSummaryCountsAnnotationsFromNotesAndSections(t *testing.T) {
	// NOTUN GÖVDESİNDEKİLER VE BÖLÜM SAYFALARINDAKİLER BİRLİKTE
	// (ADR-0036). Yalnız biri sayılsaydı kullanıcı bölümlere yazdığı
	// açıklamaları özette göremez ve hata da almazdı — sessiz kayıp.
	summary, notes, topics, sections := summaryStore(t)
	ctx := context.Background()

	title := add(t, topics, user, "", "Yazılım")
	not := addNote(t, notes, user, title, "Aggregate", domain.StatusToRead)

	// Notun gövdesinde iki açıklama.
	for _, sentence := range []string{"Aggregate bir sınırdır", "Entity kimliklidir"} {
		if _, err := notes.AddAnnotation(ctx, user, not, sentence); err != nil {
			t.Fatalf("test kurgusu: açıklama açılamadı: %v", err)
		}
	}

	// Bölüm sayfasında bir açıklama.
	section := addSection(t, sections, not, "İkinci sayfa")
	if _, err := sections.AddAnnotation(
		ctx, user, not, section, "Bölümdeki cümle",
	); err != nil {
		t.Fatalf("test kurgusu: bölüm açıklaması açılamadı: %v", err)
	}

	_, _, a, _ := readSummary(t, summary, user)
	if a != 3 {
		t.Errorf("açıklama sayısı %d, beklenen 3 — "+
			"bölüm açıklamaları sayılmıyor olabilir", a)
	}
}

func TestSummaryCountsDistinctTagNames(t *testing.T) {
	// AYNI AD TEK sayılıyor: ADR-0011 etiketi bir kayıt değil bir AD
	// sayıyor. Kullanıcıya gösterilen şey "kaç farklı etiketim var".
	summary, notes, topics, sections := summaryStore(t)
	ctx := context.Background()

	title := add(t, topics, user, "", "Yazılım")
	not := addNote(t, notes, user, title, "Aggregate", domain.StatusToRead)

	first, err := notes.AddAnnotation(ctx, user, not, "Birinci cümle")
	if err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}
	second, err := notes.AddAnnotation(ctx, user, not, "İkinci cümle")
	if err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}

	for _, e := range []string{"ddd", "aggregate"} {
		if err := notes.AddTag(ctx, user, not, first, e); err != nil {
			t.Fatalf("test kurgusu: %q takılamadı: %v", e, err)
		}
	}
	// "ddd" İKİNCİ KEZ takılıyor: ayrı ad sayısını artırmamalı.
	for _, e := range []string{"ddd", "mongo"} {
		if err := notes.AddTag(ctx, user, not, second, e); err != nil {
			t.Fatalf("test kurgusu: %q takılamadı: %v", e, err)
		}
	}

	// Bölüm açıklamasındaki etiket de sayılıyor; "ddd" orada da geçiyor
	// ve yine tek sayılmalı.
	section := addSection(t, sections, not, "İkinci sayfa")
	sectionAnnotation, err := sections.AddAnnotation(
		ctx, user, not, section, "Bölümdeki cümle")
	if err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}
	for _, e := range []string{"ddd", "bolum"} {
		if err := sections.AddTag(
			ctx, user, not, section, sectionAnnotation, e,
		); err != nil {
			t.Fatalf("test kurgusu: %q takılamadı: %v", e, err)
		}
	}

	_, _, _, tg := readSummary(t, summary, user)
	// ddd, aggregate, mongo, bolum
	if tg != 4 {
		t.Errorf("etiket sayısı %d, beklenen 4", tg)
	}
}

func TestSummaryCountsOnlyItsOwnAccount(t *testing.T) {
	// Tek süzgeç kullanıcı kimliği (ADR-0012). Başka hesabın kayıtları bu
	// sayılara girmemeli.
	summary, notes, topics, sections := summaryStore(t)
	ctx := context.Background()

	mine := add(t, topics, user, "", "Benim")
	myNote := addNote(t, notes, user, mine, "Notum", domain.StatusToRead)
	aid, err := notes.AddAnnotation(ctx, user, myNote, "Benim cümlem")
	if err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}
	if err := notes.AddTag(ctx, user, myNote, aid, "benim"); err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}

	// Öteki hesabın defteri daha kalabalık.
	theirs := add(t, topics, theOther, "", "Onun")
	for _, name := range []string{"A", "B", "C"} {
		theirNote := addNote(t, notes, theOther, theirs, name, domain.StatusToRead)
		oaid, err := notes.AddAnnotation(ctx, theOther, theirNote, "Onun cümlesi")
		if err != nil {
			t.Fatalf("test kurgusu: %v", err)
		}
		if err := notes.AddTag(ctx, theOther, theirNote, oaid, "onun"); err != nil {
			t.Fatalf("test kurgusu: %v", err)
		}
		section := addSectionFor(t, sections, theOther, theirNote, "Onun sayfası")
		if _, err := sections.AddAnnotation(
			ctx, theOther, theirNote, section, "Onun bölüm cümlesi",
		); err != nil {
			t.Fatalf("test kurgusu: %v", err)
		}
	}

	n, b, a, tg := readSummary(t, summary, user)
	if n != 1 || b != 1 || a != 1 || tg != 1 {
		t.Errorf("özet başka hesabın defterini sayıyor: "+
			"not=%d başlık=%d açıklama=%d etiket=%d", n, b, a, tg)
	}
}

func TestEmptyNotebookReportsZeros(t *testing.T) {
	// Hiç kaydı olmayan hesap için dört sıfır, hata değil: yeni hesabın
	// defteri boş ve bu olağan.
	summary, _, _, _ := summaryStore(t)

	n, b, a, tg := readSummary(t, summary, "hic-kaydi-olmayan")
	if n != 0 || b != 0 || a != 0 || tg != 0 {
		t.Errorf("boş defterde sıfır beklenirken "+
			"not=%d başlık=%d açıklama=%d etiket=%d", n, b, a, tg)
	}
}

func TestNotesWithoutAnnotationsStillCount(t *testing.T) {
	// `$unwind` açıklaması olmayan belgeyi ELİYOR. Not sayısı ayrı bir
	// sorgudan geldiği için bundan etkilenmiyor; bu test o ayrımın
	// nöbetçisi.
	summary, notes, topics, _ := summaryStore(t)

	title := add(t, topics, user, "", "Yazılım")
	addNote(t, notes, user, title, "Boş not", domain.StatusToRead)
	addNote(t, notes, user, title, "Öteki boş not", domain.StatusToRead)

	n, _, a, tg := readSummary(t, summary, user)
	if n != 2 {
		t.Errorf("not sayısı %d, beklenen 2", n)
	}
	if a != 0 || tg != 0 {
		t.Errorf("açıklaması olmayan notta açıklama=%d etiket=%d, "+
			"ikisi de sıfır olmalı", a, tg)
	}
}

func TestAnnotationsWithoutTagsCount(t *testing.T) {
	// Etiketsiz açıklama SAYILIYOR ama etiket sayısına girmiyor.
	// `$addToSet` boş diziyi de topluyor; `$ifNull` ve `$setUnion`
	// adımları o boşluğun ayrı bir ad gibi sayılmasını engelliyor.
	summary, notes, topics, _ := summaryStore(t)
	ctx := context.Background()

	title := add(t, topics, user, "", "Yazılım")
	not := addNote(t, notes, user, title, "Aggregate", domain.StatusToRead)
	if _, err := notes.AddAnnotation(ctx, user, not, "Etiketsiz"); err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}

	_, _, a, tg := readSummary(t, summary, user)
	if a != 1 {
		t.Errorf("açıklama sayısı %d, beklenen 1", a)
	}
	if tg != 0 {
		t.Errorf("etiket sayısı %d, beklenen 0", tg)
	}
}
