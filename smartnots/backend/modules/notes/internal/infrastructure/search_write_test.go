// ROL:     DRIVEN ADAPTER
//          Arama satırlarının YAZILMASINI doğrular: gövde, not adı ve
//          açıklama değişince satır da değişiyor mu. Gerçek MongoDB'ye
//          karşı koşuyor — satırlar metin dizini üzerinden aranıyor ve
//          dizin davranışı taklit edilemez (ADR-0019).
// KALIP:   -

package infrastructure_test

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"smartnots/modules/notes/internal/domain"
	"smartnots/modules/notes/internal/infrastructure"
	"smartnots/pkg/mongodb"
)

// aramaliNotDepo, not deposunu ve TEMİZ bir arama koleksiyonunu kurar.
//
// Arama index'leri de kuruluyor: `$text` sorgusu dizin olmadan hiç
// çalışmıyor, dolayısıyla dizinsiz bir testte bütün aramalar hata
// verirdi.
func aramaliNotDepo(t *testing.T) (
	*infrastructure.NoteRepository, *infrastructure.TopicRepository,
) {
	t.Helper()

	notes, topics := notDepo(t)

	ctx := context.Background()
	if err := paylasilanDB.Collection(infrastructure.SearchCollection).
		Drop(ctx); err != nil {
		t.Fatalf("arama koleksiyonu düşürülemedi: %v", err)
	}
	if _, err := mongodb.EnsureIndexes(ctx, paylasilanDB,
		[]mongodb.IndexSet{infrastructure.SearchIndexes()}); err != nil {
		t.Fatalf("arama index'leri kurulamadı: %v", err)
	}

	return notes, topics
}

// ara, bir türde arama yapar ve eşleşen notların kimliklerini döner.
//
// Gerçek arama sorgusu grup 4'te geliyor; bu test SATIRLARIN yazıldığını
// sınıyor, dolayısıyla en az sorguyu kendisi kuruyor.
func ara(t *testing.T, userID string, kind domain.SearchKind, sorgu string) []string {
	t.Helper()

	cur, err := paylasilanDB.Collection(infrastructure.SearchCollection).
		Find(context.Background(), bson.M{
			"userId": userID,
			"kind":   string(kind),
			"$text":  bson.M{"$search": sorgu},
		})
	if err != nil {
		t.Fatalf("arama çalışmadı (%s / %q): %v", kind, sorgu, err)
	}
	defer func() { _ = cur.Close(context.Background()) }()

	// `noteId` ObjectID olarak saklanıyor (sonuç satırı nota ve konu
	// başlığına doğrudan bağlanabilsin diye); okurken hex'e çevriliyor.
	var satirlar []struct {
		NoteID       bson.ObjectID `bson:"noteId"`
		AnnotationID string        `bson:"annotationId"`
		Text         string        `bson:"text"`
	}
	if err := cur.All(context.Background(), &satirlar); err != nil {
		t.Fatalf("sonuç okunamadı: %v", err)
	}

	out := make([]string, 0, len(satirlar))
	for _, s := range satirlar {
		out = append(out, s.NoteID.Hex())
	}
	return out
}

// bulundu, aramanın verilen notu getirdiğini doğrular.
func bulundu(t *testing.T, userID string, kind domain.SearchKind, sorgu, noteID string) {
	t.Helper()

	for _, id := range ara(t, userID, kind, sorgu) {
		if id == noteID {
			return
		}
	}
	t.Errorf("%q (%s) notu bulmalıydı", sorgu, kind)
}

// bulunmadi, aramanın verilen notu GETİRMEDİĞİNİ doğrular.
func bulunmadi(t *testing.T, userID string, kind domain.SearchKind, sorgu, noteID string) {
	t.Helper()

	for _, id := range ara(t, userID, kind, sorgu) {
		if id == noteID {
			t.Errorf("%q (%s) notu bulmamalıydı", sorgu, kind)
			return
		}
	}
}

// --- 2.1 · gövde ------------------------------------------------------

// TestSavedBodyBecomesSearchable, kaydedilen gövdenin arandığında
// bulunduğunu doğrular.
func TestSavedBodyBecomesSearchable(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()

	baslik := ekle(t, topics, kullanici, "", "Mimari")
	id := notEkle(t, notes, kullanici, baslik, "Not", domain.StatusToRead)

	govde := domain.DocumentFromText("Aggregate tek transaction içinde kaydedilir")
	if err := notes.UpdateBody(ctx, kullanici, id, govde, nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	bulundu(t, kullanici, domain.SearchKindBody, "transaction", id)
}

// TestNewNoteTitleIsSearchableImmediately, notun oluşturulduğu anda
// adının aranabilir olduğunu doğrular — ayrıca bir kaydetme gerekmiyor.
func TestNewNoteTitleIsSearchableImmediately(t *testing.T) {
	notes, topics := aramaliNotDepo(t)

	baslik := ekle(t, topics, kullanici, "", "Mimari")
	id := notEkle(t, notes, kullanici, baslik,
		"Olay Kaynaklı Sistemler", domain.StatusToRead)

	bulundu(t, kullanici, domain.SearchKindTitle, "kaynaklı", id)
}

// --- 2.2 · silinen kelime ---------------------------------------------

// TestWordRemovedFromBodyIsNoLongerFound, gövdeden silinen kelimenin
// sonraki aramada bulunmadığını doğrular.
//
// Satır GÜNCELLENMEZSE bu test kırmızıya düşer: eski metin orada kalır
// ve arama silinmiş bir kelimeyi bulmaya devam eder.
func TestWordRemovedFromBodyIsNoLongerFound(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()

	baslik := ekle(t, topics, kullanici, "", "Mimari")
	id := notEkle(t, notes, kullanici, baslik, "Not", domain.StatusToRead)

	ilk := domain.DocumentFromText("Aggregate ve transaction birlikte")
	if err := notes.UpdateBody(ctx, kullanici, id, ilk, nil); err != nil {
		t.Fatalf("ilk gövde yazılamadı: %v", err)
	}
	bulundu(t, kullanici, domain.SearchKindBody, "transaction", id)

	ikinci := domain.DocumentFromText("Aggregate tek başına")
	if err := notes.UpdateBody(ctx, kullanici, id, ikinci, nil); err != nil {
		t.Fatalf("ikinci gövde yazılamadı: %v", err)
	}

	bulunmadi(t, kullanici, domain.SearchKindBody, "transaction", id)
	bulundu(t, kullanici, domain.SearchKindBody, "Aggregate", id)
}

// TestEmptiedBodyLeavesNoRow, gövdesi temizlenen notun arama satırının
// SİLİNDİĞİNİ doğrular — boş satır yazılmıyor.
func TestEmptiedBodyLeavesNoRow(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()

	baslik := ekle(t, topics, kullanici, "", "Mimari")
	id := notEkle(t, notes, kullanici, baslik, "Not", domain.StatusToRead)

	if err := notes.UpdateBody(ctx, kullanici, id,
		domain.DocumentFromText("silinecek metin"), nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}
	if err := notes.UpdateBody(ctx, kullanici, id,
		domain.EmptyDocument(), nil); err != nil {
		t.Fatalf("gövde temizlenemedi: %v", err)
	}

	sayi, err := paylasilanDB.Collection(infrastructure.SearchCollection).
		CountDocuments(ctx, bson.M{
			"userId": kullanici,
			"noteId": id,
			"kind":   string(domain.SearchKindBody),
		})
	if err != nil {
		t.Fatalf("satırlar sayılamadı: %v", err)
	}
	if sayi != 0 {
		t.Errorf("boş gövdenin satırı kalmış: %d satır", sayi)
	}
}

// --- 2.3 · not adı ----------------------------------------------------

// TestRenamingANoteUpdatesItsTitleRow, ad değişince eski adın
// bulunmadığını, yeni adın bulunduğunu doğrular.
func TestRenamingANoteUpdatesItsTitleRow(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()

	baslik := ekle(t, topics, kullanici, "", "Mimari")
	id := notEkle(t, notes, kullanici, baslik,
		"Aggregate Tasarımı", domain.StatusToRead)
	bulundu(t, kullanici, domain.SearchKindTitle, "Tasarımı", id)

	if err := notes.UpdateTitle(ctx, kullanici, id,
		"Olay Kaynaklı Sistemler"); err != nil {
		t.Fatalf("ad değiştirilemedi: %v", err)
	}

	bulunmadi(t, kullanici, domain.SearchKindTitle, "Tasarımı", id)
	bulundu(t, kullanici, domain.SearchKindTitle, "Sistemler", id)
}

// --- 2.4 · açıklama ---------------------------------------------------

// TestMarkedSentenceAloneIsSearchable, hiç halkası olmayan bir
// açıklamanın da aranabildiğini doğrular.
//
// Yalnız etiketi olan ya da yalnız işaretlenmiş bir cümle de kullanıcı
// için bir kayıt; aranamazsa işaretlemenin yarısı kaybolur.
func TestMarkedSentenceAloneIsSearchable(t *testing.T) {
	notes, topics := aramaliNotDepo(t)

	id, _ := aciklamaliNot(t, notes, topics, kullanici)

	bulundu(t, kullanici, domain.SearchKindAnnotation, "Aggregate", id)
}

// TestTurnTextIsSearchable, kullanıcının yazdığı halkanın metninin
// aranabildiğini doğrular.
func TestTurnTextIsSearchable(t *testing.T) {
	notes, topics := aramaliNotDepo(t)

	id, aid := aciklamaliNot(t, notes, topics, kullanici)
	halkaEkle(t, notes, kullanici, id, aid, "burası yanlış, aslında tersi")

	bulundu(t, kullanici, domain.SearchKindAnnotation, "aslında", id)
	// İşaretli cümle ve halka AYNI satırda: aynı açıklama iki kez
	// sonuç olmasın.
	bulundu(t, kullanici, domain.SearchKindAnnotation, "Aggregate", id)
}

// TestUpdatedTurnTextIsSearchable, halka düzeltilince satırın da
// düzeldiğini doğrular.
func TestUpdatedTurnTextIsSearchable(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()

	id, aid := aciklamaliNot(t, notes, topics, kullanici)
	tid := halkaEkle(t, notes, kullanici, id, aid, "ilk yazdığım")

	if err := notes.UpdateTurn(ctx, kullanici, id, aid, tid,
		domain.DocumentFromText("düzeltilmiş hâli")); err != nil {
		t.Fatalf("halka güncellenemedi: %v", err)
	}

	bulunmadi(t, kullanici, domain.SearchKindAnnotation, "yazdığım", id)
	bulundu(t, kullanici, domain.SearchKindAnnotation, "düzeltilmiş", id)
}

// TestDeletedTurnTextIsNoLongerFound, silinen halkanın metninin
// bulunmadığını ama işaretli cümlenin kaldığını doğrular.
func TestDeletedTurnTextIsNoLongerFound(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()

	id, aid := aciklamaliNot(t, notes, topics, kullanici)
	tid := halkaEkle(t, notes, kullanici, id, aid, "gidecek metin")

	if err := notes.DeleteTurn(ctx, kullanici, id, aid, tid); err != nil {
		t.Fatalf("halka silinemedi: %v", err)
	}

	bulunmadi(t, kullanici, domain.SearchKindAnnotation, "gidecek", id)
	bulundu(t, kullanici, domain.SearchKindAnnotation, "Aggregate", id)
}

// TestUnmarkedAnnotationRowIsPruned, işareti gövdeden kalkan
// açıklamanın satırının silindiğini doğrular.
//
// `UpdateBody` kalkan açıklamaları `$pull` ile çıkarıyor; satırların da
// onunla birlikte gitmesi gerekiyor, yoksa arama artık var olmayan bir
// açıklamayı sonuç olarak gösterir.
func TestUnmarkedAnnotationRowIsPruned(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()

	id, aid := aciklamaliNot(t, notes, topics, kullanici)
	halkaEkle(t, notes, kullanici, id, aid, "kalkacak açıklamanın yorumu")
	bulundu(t, kullanici, domain.SearchKindAnnotation, "kalkacak", id)

	if err := notes.UpdateBody(ctx, kullanici, id,
		domain.DocumentFromText("gövde"), []string{aid}); err != nil {
		t.Fatalf("açıklama kaldırılamadı: %v", err)
	}

	bulunmadi(t, kullanici, domain.SearchKindAnnotation, "kalkacak", id)
	bulunmadi(t, kullanici, domain.SearchKindAnnotation, "Aggregate", id)
}

// --- 2.5 · not silme --------------------------------------------------

// TestDeletingANoteRemovesItsSearchRows, silinen notun bütün arama
// satırlarının gittiğini doğrular.
func TestDeletingANoteRemovesItsSearchRows(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()

	id, aid := aciklamaliNot(t, notes, topics, kullanici)
	halkaEkle(t, notes, kullanici, id, aid, "silinecek notun yorumu")
	if err := notes.UpdateBody(ctx, kullanici, id,
		domain.DocumentFromText("silinecek notun gövdesi"), nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	if err := notes.Delete(ctx, kullanici, id); err != nil {
		t.Fatalf("not silinemedi: %v", err)
	}

	sayi, err := paylasilanDB.Collection(infrastructure.SearchCollection).
		CountDocuments(ctx, bson.M{"userId": kullanici, "noteId": id})
	if err != nil {
		t.Fatalf("satırlar sayılamadı: %v", err)
	}
	if sayi != 0 {
		t.Errorf("silinen notun %d satırı kalmış", sayi)
	}

	bulunmadi(t, kullanici, domain.SearchKindBody, "gövdesi", id)
	bulunmadi(t, kullanici, domain.SearchKindAnnotation, "yorumu", id)
	bulunmadi(t, kullanici, domain.SearchKindTitle, "Not", id)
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
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()

	baslik := ekle(t, topics, kullanici, "", "Mimari")
	id := notEkle(t, notes, kullanici, baslik, "Not", domain.StatusToRead)

	// "Aggregate tek " + **transaction** + " içinde kaydedilir"
	govde := domain.Document{Type: "doc", Content: []domain.Node{{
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

	if err := notes.UpdateBody(ctx, kullanici, id, govde, nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	// Üç düğüme dağılmış söz dizisinin HER PARÇASI bulunuyor.
	for _, sorgu := range []string{
		"Aggregate", "transaction", "kaydedilir", "\"transaction içinde\"",
	} {
		bulundu(t, kullanici, domain.SearchKindBody, sorgu, id)
	}
}

// TestFormattingBetweenWordsDoesNotJoinThem, araya giren blokların iki
// kelimeyi tek kelime gibi göstermediğini doğrular.
//
// Paragrafların arasına satır sonu konuyor (`PlainText`); konmasaydı
// "birinci" ve "ikinci" uç uca eklenip "birinciikinci" olurdu ve
// ikisi de aranamazdı.
func TestFormattingBetweenWordsDoesNotJoinThem(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()

	baslik := ekle(t, topics, kullanici, "", "Mimari")
	id := notEkle(t, notes, kullanici, baslik, "Not", domain.StatusToRead)

	govde := domain.Document{Type: "doc", Content: []domain.Node{
		{Type: "paragraph", Content: []domain.Node{
			{Type: "text", Text: "birinci"},
		}},
		{Type: "paragraph", Content: []domain.Node{
			{Type: "text", Text: "ikinci"},
		}},
	}}

	if err := notes.UpdateBody(ctx, kullanici, id, govde, nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	bulundu(t, kullanici, domain.SearchKindBody, "birinci", id)
	bulundu(t, kullanici, domain.SearchKindBody, "ikinci", id)
}
