// Etiket sorgusunun bölümleri de taradığının gerçek MongoDB'ye
// karşı testleri (10 design → karar 11).

package infrastructure_test

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
	"smartnots/modules/notes/internal/infrastructure"
	"smartnots/pkg/mongodb"
)

// taggedSectionStore, etiket index'leri de kurulu bir ortam döner.
func taggedSectionStore(t *testing.T) (
	*infrastructure.SectionRepository,
	*infrastructure.NoteRepository,
	*infrastructure.TagIndex,
	string,
) {
	t.Helper()

	r, notes, not := sectionStore(t)

	if _, err := mongodb.EnsureIndexes(context.Background(), sharedDB,
		[]mongodb.IndexSet{
			infrastructure.TagIndexes(),
			infrastructure.SectionTagIndexes(),
		}); err != nil {
		t.Fatalf("etiket index'leri kurulamadı: %v", err)
	}

	return r, notes, infrastructure.NewTagIndex(sharedDB), not
}

// sectionCount, bir etiketin listede yazan sayısını döner.
//
// Adı "sayi" DEĞİL: o ad tag_index_test.go içinde zaten var ve farklı
// bir tip alıyor. Aynı pakette aynı ada iki fonksiyon yazılamıyor.
func sectionCount(rows []application.TagCount, tag string) int {
	for _, c := range rows {
		if c.Tag == tag {
			return c.Count
		}
	}
	return -1
}

// --- Görev 6.1: bölümde kullanılan etiket listeye giriyor ---

func TestTagUsedOnlyInASectionAppearsInTheList(t *testing.T) {
	r, _, tags, not := taggedSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")
	aid, err := r.AddAnnotation(ctx, user, not, section, "cümle")
	if err != nil {
		t.Fatalf("açıklama eklenemedi: %v", err)
	}
	if err := r.AddTag(
		ctx, user, not, section, aid, "YalnizBolumde"); err != nil {
		t.Fatalf("etiket takılamadı: %v", err)
	}

	rows, err := tags.ListTags(ctx, user)
	if err != nil {
		t.Fatalf("etiketler okunamadı: %v", err)
	}

	// Bu tarama olmadan kullanıcı etiketlediği şeyi BULAMAZDI ve hata
	// da almazdı — sessiz kayıp.
	if n := sectionCount(rows, "YalnizBolumde"); n != 1 {
		t.Fatalf("bölümdeki etiket listede %d, 1 beklenirdi", n)
	}
}

// --- Görev 6.2: sayım iki kaynağı topluyor ---

func TestTagCountSumsNoteAndSectionUses(t *testing.T) {
	r, notes, tags, not := taggedSectionStore(t)
	ctx := context.Background()

	// Notun kendi açıklamasına bir kez.
	notAid, err := notes.AddAnnotation(ctx, user, not, "notta")
	if err != nil {
		t.Fatalf("not açıklaması eklenemedi: %v", err)
	}
	if err := notes.AddTag(
		ctx, user, not, notAid, "Ortak"); err != nil {
		t.Fatalf("etiket takılamadı: %v", err)
	}

	// Bölümün açıklamalarına iki kez.
	section := addSection(t, r, not, "Aggregate")
	for i := 0; i < 2; i++ {
		aid, err := r.AddAnnotation(ctx, user, not, section, "cümle")
		if err != nil {
			t.Fatalf("açıklama eklenemedi: %v", err)
		}
		if err := r.AddTag(
			ctx, user, not, section, aid, "Ortak"); err != nil {
			t.Fatalf("etiket takılamadı: %v", err)
		}
	}

	rows, err := tags.ListTags(ctx, user)
	if err != nil {
		t.Fatalf("etiketler okunamadı: %v", err)
	}

	// AD ÜZERİNDEN BİRLEŞİYOR: aynı ad tek satır, sayı toplanıyor
	// (ADR-0011 etiketi bir ad sayıyor).
	if n := sectionCount(rows, "Ortak"); n != 3 {
		t.Fatalf("sayı %d, 3 beklenirdi", n)
	}

	// Tek satır olduğunu da doğruluyoruz.
	howMany := 0
	for _, c := range rows {
		if c.Tag == "Ortak" {
			howMany++
		}
	}
	if howMany != 1 {
		t.Fatalf("aynı ad %d satır oldu", howMany)
	}
}

// --- Görev 6.3 ve 6.4: eşleşmeler ve sayfa bilgisi ---

func TestTagMatchesComeFromBothCollections(t *testing.T) {
	r, notes, tags, not := taggedSectionStore(t)
	ctx := context.Background()

	notAid, _ := notes.AddAnnotation(ctx, user, not, "nottaki cümle")
	if err := notes.AddTag(
		ctx, user, not, notAid, "Ortak"); err != nil {
		t.Fatalf("etiket takılamadı: %v", err)
	}

	section := addSection(t, r, not, "Aggregate nedir")
	sectionAID, _ := r.AddAnnotation(ctx, user, not, section, "bölümdeki")
	if err := r.AddTag(
		ctx, user, not, section, sectionAID, "Ortak"); err != nil {
		t.Fatalf("etiket takılamadı: %v", err)
	}

	matches, err := tags.FindByTag(ctx, user, "Ortak")
	if err != nil {
		t.Fatalf("eşleşmeler okunamadı: %v", err)
	}
	if len(matches) != 2 {
		t.Fatalf("%d eşleşme döndü, 2 beklenirdi", len(matches))
	}

	var noteMatch, sectionMatch *application.TagMatch
	for i := range matches {
		if matches[i].SectionID == "" {
			noteMatch = &matches[i]
		} else {
			sectionMatch = &matches[i]
		}
	}
	if noteMatch == nil {
		t.Fatal("notun eşleşmesi gelmedi")
	}
	if sectionMatch == nil {
		t.Fatal("bölümün eşleşmesi gelmedi")
	}

	// BİRİNCİ SAYFA: bölüm adı YAZILMIYOR.
	if noteMatch.SectionTitle != "" {
		t.Fatalf("birinci sayfa bölüm adı taşıyor: %q",
			noteMatch.SectionTitle)
	}
	// BÖLÜM: adı YAZILIYOR.
	if sectionMatch.SectionTitle != "Aggregate nedir" {
		t.Fatalf("bölüm adı %q", sectionMatch.SectionTitle)
	}
	if sectionMatch.SectionID != section {
		t.Fatalf("bölüm kimliği %q", sectionMatch.SectionID)
	}

	// İKİSİ DE notun adını taşıyor: bölümün kaydında not adı yok,
	// sorgu onu nota bağlanarak alıyor.
	for _, m := range matches {
		if m.NoteTitle != "Deneme 1" {
			t.Fatalf("not adı %q", m.NoteTitle)
		}
		if m.NoteID != not {
			t.Fatalf("not kimliği %q", m.NoteID)
		}
	}
}

func TestTagMatchKeepsTheWholeAnnotation(t *testing.T) {
	r, _, tags, not := taggedSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")
	aid, _ := r.AddAnnotation(ctx, user, not, section, "işaretli cümle")
	if _, err := r.AddTurn(ctx, user, not, section, aid,
		domain.DocumentFromText("halkanın metni")); err != nil {
		t.Fatalf("halka eklenemedi: %v", err)
	}
	if err := r.AddTag(
		ctx, user, not, section, aid, "Etiket"); err != nil {
		t.Fatalf("etiket takılamadı: %v", err)
	}

	matches, err := tags.FindByTag(ctx, user, "Etiket")
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if len(matches) != 1 {
		t.Fatalf("%d eşleşme", len(matches))
	}

	a := matches[0].Annotation
	if a.SelectedText != "işaretli cümle" {
		t.Fatalf("işaretli metin %q", a.SelectedText)
	}
	if len(a.Turns) != 1 {
		t.Fatalf("%d halka geldi", len(a.Turns))
	}
}

func TestTagMatchesFilterOutUntaggedAnnotations(t *testing.T) {
	r, _, tags, not := taggedSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")
	tagged, _ := r.AddAnnotation(ctx, user, not, section, "etiketli")
	if _, err := r.AddAnnotation(
		ctx, user, not, section, "etiketsiz"); err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}
	if err := r.AddTag(
		ctx, user, not, section, tagged, "Etiket"); err != nil {
		t.Fatalf("etiket takılamadı: %v", err)
	}

	matches, err := tags.FindByTag(ctx, user, "Etiket")
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	// Süzgeç olmasa aynı bölümün etiketsiz açıklaması da düşerdi.
	if len(matches) != 1 {
		t.Fatalf("%d eşleşme döndü", len(matches))
	}
	if matches[0].Annotation.SelectedText != "etiketli" {
		t.Fatalf("yanlış açıklama: %q",
			matches[0].Annotation.SelectedText)
	}
}

func TestSectionTagsDoNotLeakToOtherAccounts(t *testing.T) {
	r, _, tags, not := taggedSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")
	aid, _ := r.AddAnnotation(ctx, user, not, section, "cümle")
	if err := r.AddTag(
		ctx, user, not, section, aid, "Gizli"); err != nil {
		t.Fatalf("etiket takılamadı: %v", err)
	}

	rows, err := tags.ListTags(ctx, theOther)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if n := sectionCount(rows, "Gizli"); n != -1 {
		t.Fatalf("başka hesaba sızdı: %d", n)
	}

	matches, err := tags.FindByTag(ctx, theOther, "Gizli")
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("başka hesaba %d eşleşme sızdı", len(matches))
	}
}

// --- Görev 6.5: bölüme topicId KOPYALANMIYOR ---

func TestSectionDocumentHasNoTopicID(t *testing.T) {
	r, _, _, not := taggedSectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Aggregate")

	oid, err := bson.ObjectIDFromHex(section)
	if err != nil {
		t.Fatalf("kimlik çevrilemedi: %v", err)
	}

	var raw bson.M
	if err := sharedDB.Collection("sections").
		FindOne(ctx, bson.M{"_id": oid}).Decode(&raw); err != nil {
		t.Fatalf("ham kayıt okunamadı: %v", err)
	}

	// ADR-0011 nota `headingPath` yazmayı reddetti: konu başlığı
	// taşınınca ikinci bir `updateMany` gerekiyor ve okumada bir sorgu
	// kazanmak için yazmada risk alınmıyor. Aynı karar bölüm için de
	// verildi (10 design → karar 11).
	if _, found := raw["topicId"]; found {
		t.Fatal("bölüme topicId kopyalanmış — ADR-0011'in reddettiği kalıp")
	}
}
