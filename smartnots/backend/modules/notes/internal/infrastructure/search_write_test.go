// Arama satırlarının YAZILMASINI doğrular: gövde, not adı ve
// açıklama değişince satır da değişiyor mu. Gerçek MongoDB'ye
// karşı koşuyor — satırlar metin dizini üzerinden aranıyor ve
// dizin davranışı taklit edilemez (ADR-0019).

package infrastructure_test

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"smartnots/modules/notes/internal/domain"
	"smartnots/modules/notes/internal/infrastructure"
	"smartnots/pkg/mongodb"
)

// searchableNoteStore, not deposunu ve TEMİZ bir arama koleksiyonunu kurar.
//
// Arama index'leri de kuruluyor: `$text` sorgusu dizin olmadan hiç
// çalışmıyor, dolayısıyla dizinsiz bir testte bütün aramalar hata
// verirdi.
func searchableNoteStore(t *testing.T) (
	*infrastructure.NoteRepository, *infrastructure.TopicRepository,
) {
	t.Helper()

	notes, topics := noteStore(t)

	ctx := context.Background()
	if err := sharedDB.Collection(infrastructure.SearchCollection).
		Drop(ctx); err != nil {
		t.Fatalf("arama koleksiyonu düşürülemedi: %v", err)
	}
	if _, err := mongodb.EnsureIndexes(ctx, sharedDB,
		[]mongodb.IndexSet{infrastructure.SearchIndexes()}); err != nil {
		t.Fatalf("arama index'leri kurulamadı: %v", err)
	}

	return notes, topics
}

// search, bir türde arama yapar ve eşleşen notların kimliklerini döner.
//
// Gerçek arama sorgusu grup 4'te geliyor; bu test SATIRLARIN yazıldığını
// sınıyor, dolayısıyla en az sorguyu kendisi kuruyor.
func search(t *testing.T, userID string, kind domain.SearchKind, query string) []string {
	t.Helper()

	cur, err := sharedDB.Collection(infrastructure.SearchCollection).
		Find(context.Background(), bson.M{
			"userId": userID,
			"kind":   string(kind),
			"$text":  bson.M{"$search": query},
		})
	if err != nil {
		t.Fatalf("arama çalışmadı (%s / %q): %v", kind, query, err)
	}
	defer func() { _ = cur.Close(context.Background()) }()

	// `noteId` ObjectID olarak saklanıyor (sonuç satırı nota ve konu
	// başlığına doğrudan bağlanabilsin diye); okurken hex'e çevriliyor.
	var lines []struct {
		NoteID       bson.ObjectID `bson:"noteId"`
		AnnotationID string        `bson:"annotationId"`
		Text         string        `bson:"text"`
	}
	if err := cur.All(context.Background(), &lines); err != nil {
		t.Fatalf("sonuç okunamadı: %v", err)
	}

	out := make([]string, 0, len(lines))
	for _, s := range lines {
		out = append(out, s.NoteID.Hex())
	}
	return out
}

// found, aramanın verilen notu getirdiğini doğrular.
func found(t *testing.T, userID string, kind domain.SearchKind, query, noteID string) {
	t.Helper()

	for _, id := range search(t, userID, kind, query) {
		if id == noteID {
			return
		}
	}
	t.Errorf("%q (%s) notu bulmalıydı", query, kind)
}

// notFound, aramanın verilen notu GETİRMEDİĞİNİ doğrular.
func notFound(t *testing.T, userID string, kind domain.SearchKind, query, noteID string) {
	t.Helper()

	for _, id := range search(t, userID, kind, query) {
		if id == noteID {
			t.Errorf("%q (%s) notu bulmamalıydı", query, kind)
			return
		}
	}
}

// --- 2.1 · gövde ------------------------------------------------------

// TestSavedBodyBecomesSearchable, kaydedilen gövdenin arandığında
// bulunduğunu doğrular.
func TestSavedBodyBecomesSearchable(t *testing.T) {
	notes, topics := searchableNoteStore(t)
	ctx := context.Background()

	title := add(t, topics, user, "", "Mimari")
	id := addNote(t, notes, user, title, "Not", domain.StatusToRead)

	body := domain.DocumentFromText("Aggregate tek transaction içinde kaydedilir")
	if err := notes.UpdateBody(ctx, user, id, body, nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	found(t, user, domain.SearchKindBody, "transaction", id)
}

// TestNewNoteTitleIsSearchableImmediately, notun oluşturulduğu anda
// adının aranabilir olduğunu doğrular — ayrıca bir kaydetme gerekmiyor.
func TestNewNoteTitleIsSearchableImmediately(t *testing.T) {
	notes, topics := searchableNoteStore(t)

	title := add(t, topics, user, "", "Mimari")
	id := addNote(t, notes, user, title,
		"Olay Kaynaklı Sistemler", domain.StatusToRead)

	found(t, user, domain.SearchKindTitle, "kaynaklı", id)
}

// --- 2.2 · silinen kelime ---------------------------------------------

// TestWordRemovedFromBodyIsNoLongerFound, gövdeden silinen kelimenin
// sonraki aramada bulunmadığını doğrular.
//
// Satır GÜNCELLENMEZSE bu test kırmızıya düşer: eski metin orada kalır
// ve arama silinmiş bir kelimeyi bulmaya devam eder.
func TestWordRemovedFromBodyIsNoLongerFound(t *testing.T) {
	notes, topics := searchableNoteStore(t)
	ctx := context.Background()

	title := add(t, topics, user, "", "Mimari")
	id := addNote(t, notes, user, title, "Not", domain.StatusToRead)

	first := domain.DocumentFromText("Aggregate ve transaction birlikte")
	if err := notes.UpdateBody(ctx, user, id, first, nil); err != nil {
		t.Fatalf("ilk gövde yazılamadı: %v", err)
	}
	found(t, user, domain.SearchKindBody, "transaction", id)

	second := domain.DocumentFromText("Aggregate tek başına")
	if err := notes.UpdateBody(ctx, user, id, second, nil); err != nil {
		t.Fatalf("ikinci gövde yazılamadı: %v", err)
	}

	notFound(t, user, domain.SearchKindBody, "transaction", id)
	found(t, user, domain.SearchKindBody, "Aggregate", id)
}

// TestEmptiedBodyLeavesNoRow, gövdesi temizlenen notun arama satırının
// SİLİNDİĞİNİ doğrular — boş satır yazılmıyor.
func TestEmptiedBodyLeavesNoRow(t *testing.T) {
	notes, topics := searchableNoteStore(t)
	ctx := context.Background()

	title := add(t, topics, user, "", "Mimari")
	id := addNote(t, notes, user, title, "Not", domain.StatusToRead)

	if err := notes.UpdateBody(ctx, user, id,
		domain.DocumentFromText("silinecek metin"), nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}
	if err := notes.UpdateBody(ctx, user, id,
		domain.EmptyDocument(), nil); err != nil {
		t.Fatalf("gövde temizlenemedi: %v", err)
	}

	count, err := sharedDB.Collection(infrastructure.SearchCollection).
		CountDocuments(ctx, bson.M{
			"userId": user,
			"noteId": id,
			"kind":   string(domain.SearchKindBody),
		})
	if err != nil {
		t.Fatalf("satırlar sayılamadı: %v", err)
	}
	if count != 0 {
		t.Errorf("boş gövdenin satırı kalmış: %d satır", count)
	}
}

// --- 2.3 · not adı ----------------------------------------------------

// TestRenamingANoteUpdatesItsTitleRow, ad değişince eski adın
// bulunmadığını, yeni adın bulunduğunu doğrular.
func TestRenamingANoteUpdatesItsTitleRow(t *testing.T) {
	notes, topics := searchableNoteStore(t)
	ctx := context.Background()

	title := add(t, topics, user, "", "Mimari")
	id := addNote(t, notes, user, title,
		"Aggregate Tasarımı", domain.StatusToRead)
	found(t, user, domain.SearchKindTitle, "Tasarımı", id)

	if err := notes.UpdateTitle(ctx, user, id,
		"Olay Kaynaklı Sistemler"); err != nil {
		t.Fatalf("ad değiştirilemedi: %v", err)
	}

	notFound(t, user, domain.SearchKindTitle, "Tasarımı", id)
	found(t, user, domain.SearchKindTitle, "Sistemler", id)
}

// --- 2.4 · açıklama ---------------------------------------------------

// TestMarkedSentenceAloneIsSearchable, hiç halkası olmayan bir
// açıklamanın da aranabildiğini doğrular.
//
// Yalnız etiketi olan ya da yalnız işaretlenmiş bir cümle de kullanıcı
// için bir kayıt; aranamazsa işaretlemenin yarısı kaybolur.
func TestMarkedSentenceAloneIsSearchable(t *testing.T) {
	notes, topics := searchableNoteStore(t)

	id, _ := annotatedNote(t, notes, topics, user)

	found(t, user, domain.SearchKindAnnotation, "Aggregate", id)
}

// TestTurnTextIsSearchable, kullanıcının yazdığı halkanın metninin
// aranabildiğini doğrular.
func TestTurnTextIsSearchable(t *testing.T) {
	notes, topics := searchableNoteStore(t)

	id, aid := annotatedNote(t, notes, topics, user)
	addTurn(t, notes, user, id, aid, "burası yanlış, aslında tersi")

	found(t, user, domain.SearchKindAnnotation, "aslında", id)
	// İşaretli cümle ve halka AYNI satırda: aynı açıklama iki kez
	// sonuç olmasın.
	found(t, user, domain.SearchKindAnnotation, "Aggregate", id)
}

// TestUpdatedTurnTextIsSearchable, halka düzeltilince satırın da
// düzeldiğini doğrular.
func TestUpdatedTurnTextIsSearchable(t *testing.T) {
	notes, topics := searchableNoteStore(t)
	ctx := context.Background()

	id, aid := annotatedNote(t, notes, topics, user)
	tid := addTurn(t, notes, user, id, aid, "ilk yazdığım")

	if err := notes.UpdateTurn(ctx, user, id, aid, tid,
		domain.DocumentFromText("düzeltilmiş hâli")); err != nil {
		t.Fatalf("halka güncellenemedi: %v", err)
	}

	notFound(t, user, domain.SearchKindAnnotation, "yazdığım", id)
	found(t, user, domain.SearchKindAnnotation, "düzeltilmiş", id)
}

// TestDeletedTurnTextIsNoLongerFound, silinen halkanın metninin
// bulunmadığını ama işaretli cümlenin kaldığını doğrular.
func TestDeletedTurnTextIsNoLongerFound(t *testing.T) {
	notes, topics := searchableNoteStore(t)
	ctx := context.Background()

	id, aid := annotatedNote(t, notes, topics, user)
	tid := addTurn(t, notes, user, id, aid, "gidecek metin")

	if err := notes.DeleteTurn(ctx, user, id, aid, tid); err != nil {
		t.Fatalf("halka silinemedi: %v", err)
	}

	notFound(t, user, domain.SearchKindAnnotation, "gidecek", id)
	found(t, user, domain.SearchKindAnnotation, "Aggregate", id)
}

// TestUnmarkedAnnotationRowIsPruned, işareti gövdeden kalkan
// açıklamanın satırının silindiğini doğrular.
//
// `UpdateBody` kalkan açıklamaları `$pull` ile çıkarıyor; satırların da
// onunla birlikte gitmesi gerekiyor, yoksa arama artık var olmayan bir
// açıklamayı sonuç olarak gösterir.
func TestUnmarkedAnnotationRowIsPruned(t *testing.T) {
	notes, topics := searchableNoteStore(t)
	ctx := context.Background()

	id, aid := annotatedNote(t, notes, topics, user)
	addTurn(t, notes, user, id, aid, "kalkacak açıklamanın yorumu")
	found(t, user, domain.SearchKindAnnotation, "kalkacak", id)

	if err := notes.UpdateBody(ctx, user, id,
		domain.DocumentFromText("gövde"), []string{aid}); err != nil {
		t.Fatalf("açıklama kaldırılamadı: %v", err)
	}

	notFound(t, user, domain.SearchKindAnnotation, "kalkacak", id)
	notFound(t, user, domain.SearchKindAnnotation, "Aggregate", id)
}

// --- 2.5 · not silme --------------------------------------------------

// TestDeletingANoteRemovesItsSearchRows, silinen notun bütün arama
// satırlarının gittiğini doğrular.
func TestDeletingANoteRemovesItsSearchRows(t *testing.T) {
	notes, topics := searchableNoteStore(t)
	ctx := context.Background()

	id, aid := annotatedNote(t, notes, topics, user)
	addTurn(t, notes, user, id, aid, "silinecek notun yorumu")
	if err := notes.UpdateBody(ctx, user, id,
		domain.DocumentFromText("silinecek notun gövdesi"), nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	if err := notes.Delete(ctx, user, id); err != nil {
		t.Fatalf("not silinemedi: %v", err)
	}

	count, err := sharedDB.Collection(infrastructure.SearchCollection).
		CountDocuments(ctx, bson.M{"userId": user, "noteId": id})
	if err != nil {
		t.Fatalf("satırlar sayılamadı: %v", err)
	}
	if count != 0 {
		t.Errorf("silinen notun %d satırı kalmış", count)
	}

	notFound(t, user, domain.SearchKindBody, "gövdesi", id)
	notFound(t, user, domain.SearchKindAnnotation, "yorumu", id)
	notFound(t, user, domain.SearchKindTitle, "Not", id)
}

// --- 2.6 · biçim yüzünden bölünmüş söz dizisi -------------------------

// TestPhraseSplitByFormattingIsFound, biçim yüzünden parçalara
// bölünmüş bir söz dizisinin bulunduğunu doğrular.
//
// ARAMANIN BÜTÜN SEBEBİ BU. Gövdede "transaction" kelimesi kalın
// olduğu için cümle üç ayrı düğüme bölünüyor ve veritabanı düğümlerin
// içinde "transaction içinde" dizisini göremiyor. Düz metin satırı tam
// bunu çözüyor.
func TestPhraseSplitByFormattingIsFound(t *testing.T) {
	notes, topics := searchableNoteStore(t)
	ctx := context.Background()

	title := add(t, topics, user, "", "Mimari")
	id := addNote(t, notes, user, title, "Not", domain.StatusToRead)

	// "Aggregate tek " + **transaction** + " içinde kaydedilir"
	body := domain.Document{Type: "doc", Content: []domain.Node{{
		Type: "paragraph",
		Content: []domain.Node{
			{Type: "text", Text: "Aggregate tek "},
			{
				Type:  "text",
				Text:  "transaction",
				Marks: []domain.Mark{{Type: "bold"}},
			},
			{Type: "text", Text: " içinde kaydedilir"},
		},
	}}}

	if err := notes.UpdateBody(ctx, user, id, body, nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	// Üç düğüme dağılmış söz dizisinin HER PARÇASI bulunuyor.
	for _, query := range []string{
		"Aggregate", "transaction", "kaydedilir", "\"transaction içinde\"",
	} {
		found(t, user, domain.SearchKindBody, query, id)
	}
}

// TestFormattingBetweenWordsDoesNotJoinThem, araya giren blokların iki
// kelimeyi tek kelime gibi göstermediğini doğrular.
//
// Paragrafların arasına satır sonu konuyor (`PlainText`); konmasaydı
// "birinci" ve "ikinci" uç uca eklenip "birinciikinci" olurdu ve
// ikisi de aranamazdı.
func TestFormattingBetweenWordsDoesNotJoinThem(t *testing.T) {
	notes, topics := searchableNoteStore(t)
	ctx := context.Background()

	title := add(t, topics, user, "", "Mimari")
	id := addNote(t, notes, user, title, "Not", domain.StatusToRead)

	body := domain.Document{Type: "doc", Content: []domain.Node{
		{Type: "paragraph", Content: []domain.Node{
			{Type: "text", Text: "birinci"},
		}},
		{Type: "paragraph", Content: []domain.Node{
			{Type: "text", Text: "ikinci"},
		}},
	}}

	if err := notes.UpdateBody(ctx, user, id, body, nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	found(t, user, domain.SearchKindBody, "birinci", id)
	found(t, user, domain.SearchKindBody, "ikinci", id)
}
