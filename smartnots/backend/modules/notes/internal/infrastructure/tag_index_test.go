// Etiket toplamanın testleri. GERÇEK MongoDB'ye karşı koşuyor:
// toplama borusu taklit edilemez (ADR-0019).

package infrastructure_test

import (
	"context"
	"testing"

	"smartnots/modules/notes/internal/domain"
	"smartnots/modules/notes/internal/infrastructure"
	"smartnots/pkg/mongodb"
)

// tagStore, etiket toplayıcısını ve not deposunu kurar.
func tagStore(t *testing.T) (
	*infrastructure.TagIndex, *infrastructure.NoteRepository,
	*infrastructure.TopicRepository,
) {
	t.Helper()

	notes, topics := noteStore(t)

	if _, err := mongodb.EnsureIndexes(context.Background(), sharedDB,
		[]mongodb.IndexSet{infrastructure.TagIndexes()}); err != nil {
		t.Fatalf("etiket index'i kurulamadı: %v", err)
	}
	return infrastructure.NewTagIndex(sharedDB), notes, topics
}

// tagged, bir nota açıklama açıp etiketler takar ve not kimliğini
// döndürür.
func tagged(
	t *testing.T, notes *infrastructure.NoteRepository,
	userID, topicID, title, sentence string, tags ...string,
) string {
	t.Helper()
	ctx := context.Background()

	id := addNote(t, notes, userID, topicID, title, domain.StatusToRead)

	aid, err := notes.AddAnnotation(ctx, userID, id, sentence)
	if err != nil {
		t.Fatalf("test kurgusu: açıklama açılamadı: %v", err)
	}
	for _, e := range tags {
		if err := notes.AddTag(ctx, userID, id, aid, e); err != nil {
			t.Fatalf("test kurgusu: %q takılamadı: %v", e, err)
		}
	}
	return id
}

// count, listedeki bir etiketin sayısını verir.
func count(rows []struct {
	Tag   string
	Count int
}, name string) int {
	for _, t := range rows {
		if t.Tag == name {
			return t.Count
		}
	}
	return 0
}

func TestTagsAreCollectedAcrossTheWholeNotebook(t *testing.T) {
	// KAPSAM YOK: etiket defterin tamamında evrensel
	// (08 design → karar 3). Ağacın AYRI DALLARINDAKİ notlar birlikte
	// geliyor — asıl ihtiyaç tam orada doğuyor.
	tags, notes, topics := tagStore(t)
	ctx := context.Background()

	software := add(t, topics, "u1", "", "Yazılım")
	database := add(t, topics, "u1", "", "Veritabanı")

	tagged(t, notes, "u1", software, "DDD", "Aggregate bir sınırdır", "aggregate", "ddd")
	tagged(t, notes, "u1", database, "Mongo", "Tek transaction", "aggregate")

	got, err := tags.ListTags(ctx, "u1")
	if err != nil {
		t.Fatalf("toplanamadı: %v", err)
	}

	rows := make([]struct {
		Tag   string
		Count int
	}, 0, len(got))
	for _, g := range got {
		rows = append(rows, struct {
			Tag   string
			Count int
		}{g.Tag, g.Count})
	}

	if n := count(rows, "aggregate"); n != 2 {
		t.Errorf("aggregate sayısı %d, beklenen 2 (iki ayrı dal)", n)
	}
	if n := count(rows, "ddd"); n != 1 {
		t.Errorf("ddd sayısı %d, beklenen 1", n)
	}
}

func TestTagListIsSortedByCount(t *testing.T) {
	// Sıra HER ÇAĞRIDA AYNI olmak zorunda: sırasız dönseydi ray her
	// çizimde karışırdı.
	tags, notes, topics := tagStore(t)
	ctx := context.Background()
	title := add(t, topics, "u1", "", "Yazılım")

	tagged(t, notes, "u1", title, "Bir", "cümle bir", "cok", "az")
	tagged(t, notes, "u1", title, "Iki", "cümle iki", "cok")
	tagged(t, notes, "u1", title, "Uc", "cümle üç", "cok")

	got, err := tags.ListTags(ctx, "u1")
	if err != nil {
		t.Fatalf("toplanamadı: %v", err)
	}
	if len(got) < 2 {
		t.Fatalf("%d etiket döndü", len(got))
	}
	if got[0].Tag != "cok" {
		t.Errorf("ilk sırada %q, beklenen cok", got[0].Tag)
	}
}

func TestSameTagInTwoAnnotationsOfOneNoteCountsTwice(t *testing.T) {
	// Sayı etiketin kaç AÇIKLAMADA geçtiği — kaç notta değil.
	// Kullanıcıya gösterilen şey "bu etikete tıklarsam kaç şey
	// göreceğim".
	tags, notes, topics := tagStore(t)
	ctx := context.Background()
	title := add(t, topics, "u1", "", "Yazılım")

	id := tagged(t, notes, "u1", title, "Not", "birinci cümle", "aggregate")

	second, err := notes.AddAnnotation(ctx, "u1", id, "ikinci cümle")
	if err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}
	if err := notes.AddTag(ctx, "u1", id, second, "aggregate"); err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}

	got, err := tags.ListTags(ctx, "u1")
	if err != nil {
		t.Fatalf("toplanamadı: %v", err)
	}
	if got[0].Count != 2 {
		t.Errorf("sayı %d, beklenen 2", got[0].Count)
	}
}

func TestAnotherAccountsTagsAreNotCollected(t *testing.T) {
	tags, notes, topics := tagStore(t)
	ctx := context.Background()

	mine := add(t, topics, "u1", "", "Yazılım")
	theirs := add(t, topics, "u2", "", "Yazılım")

	tagged(t, notes, "u1", mine, "Benim", "cümle", "benimki")
	tagged(t, notes, "u2", theirs, "Onun", "cümle", "onunki")

	got, err := tags.ListTags(ctx, "u1")
	if err != nil {
		t.Fatalf("toplanamadı: %v", err)
	}
	for _, g := range got {
		if g.Tag == "onunki" {
			t.Fatal("başka hesabın etiketi listeye girdi")
		}
	}
}

func TestMatchesCarryTheSentenceAndTheSourceNote(t *testing.T) {
	tags, notes, topics := tagStore(t)
	ctx := context.Background()

	software := add(t, topics, "u1", "", "Yazılım")
	database := add(t, topics, "u1", "", "Veritabanı")

	tagged(t, notes, "u1", software, "DDD nedir", "Aggregate bir sınırdır", "aggregate")
	tagged(t, notes, "u1", database, "Mongo", "Tek transaction", "aggregate")

	got, err := tags.FindByTag(ctx, "u1", "aggregate")
	if err != nil {
		t.Fatalf("aranamadı: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("%d eşleşme, beklenen 2", len(got))
	}

	names := map[string]bool{}
	for _, m := range got {
		names[m.NoteTitle] = true
		if m.Annotation.SelectedText == "" {
			t.Error("işaretli metin boş döndü")
		}
		if m.NoteID == "" {
			t.Error("kaynak notun kimliği boş döndü")
		}
	}
	if !names["DDD nedir"] || !names["Mongo"] {
		t.Errorf("kaynak notların adları eksik: %v", names)
	}
}

func TestMatchesExcludeAnnotationsWithoutTheTag(t *testing.T) {
	// `$match` eşleşen NOTU getiriyor, notun BÜTÜN açıklamalarıyla.
	// Süzülmeseydi etiketsiz açıklamalar da sonuç görünümüne düşerdi.
	tags, notes, topics := tagStore(t)
	ctx := context.Background()
	title := add(t, topics, "u1", "", "Yazılım")

	id := tagged(t, notes, "u1", title, "Not", "etiketli cümle", "aggregate")

	if _, err := notes.AddAnnotation(ctx, "u1", id, "etiketsiz cümle"); err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}

	got, err := tags.FindByTag(ctx, "u1", "aggregate")
	if err != nil {
		t.Fatalf("aranamadı: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("%d eşleşme, beklenen 1 — etiketsiz açıklama da geldi", len(got))
	}
	if got[0].Annotation.SelectedText != "etiketli cümle" {
		t.Errorf("gelen cümle %q", got[0].Annotation.SelectedText)
	}
}

func TestAnotherAccountsMatchesAreNotReturned(t *testing.T) {
	tags, notes, topics := tagStore(t)
	ctx := context.Background()

	mine := add(t, topics, "u1", "", "Yazılım")
	theirs := add(t, topics, "u2", "", "Yazılım")

	tagged(t, notes, "u1", mine, "Benim", "benim cümlem", "ortak")
	tagged(t, notes, "u2", theirs, "Onun", "onun cümlesi", "ortak")

	got, err := tags.FindByTag(ctx, "u1", "ortak")
	if err != nil {
		t.Fatalf("aranamadı: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("%d eşleşme, beklenen 1", len(got))
	}
	if got[0].NoteTitle != "Benim" {
		t.Errorf("başka hesabın eşleşmesi döndü: %q", got[0].NoteTitle)
	}
}

func TestUnknownTagReturnsEmpty(t *testing.T) {
	// Hata DEĞİL: etiket ayrı bir kayıt değil, bir ad.
	tags, notes, topics := tagStore(t)
	ctx := context.Background()
	title := add(t, topics, "u1", "", "Yazılım")

	tagged(t, notes, "u1", title, "Not", "cümle", "aggregate")

	got, err := tags.FindByTag(ctx, "u1", "hicbir-yerde-yok")
	if err != nil {
		t.Fatalf("hata döndü: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("%d eşleşme döndü, beklenen 0", len(got))
	}
}

func TestATagOnlyAnnotationIsAMatch(t *testing.T) {
	// Yazısı olmayan, yalnız etiketli cümle de bir eşleşme
	// (08 design → karar 1).
	tags, notes, topics := tagStore(t)
	ctx := context.Background()
	title := add(t, topics, "u1", "", "Yazılım")

	tagged(t, notes, "u1", title, "Not", "yalnız etiketli cümle", "aggregate")

	got, err := tags.FindByTag(ctx, "u1", "aggregate")
	if err != nil {
		t.Fatalf("aranamadı: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("%d eşleşme, beklenen 1", len(got))
	}
	if len(got[0].Annotation.Turns) != 0 {
		t.Errorf("halka doğmuş: %v", got[0].Annotation.Turns)
	}
}
