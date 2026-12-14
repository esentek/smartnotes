// Yeniden kurma komutunu doğrular: boş defterde, dolu defterde,
// iki kez koştuğunda ve 09 öncesinde yazılmış notlarda.

package infrastructure_test

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"smartnots/modules/notes/internal/domain"
	"smartnots/modules/notes/internal/infrastructure"
)

// countRows, arama koleksiyonundaki satır sayısını döner.
func countRows(t *testing.T, filter bson.M) int64 {
	t.Helper()

	count, err := sharedDB.Collection(infrastructure.SearchCollection).
		CountDocuments(context.Background(), filter)
	if err != nil {
		t.Fatalf("satırlar sayılamadı: %v", err)
	}
	return count
}

// TestRebuildOnAnEmptyNotebookWritesNothing, boş defterde komutun hata
// vermediğini ve sıfır döndüğünü doğrular.
//
// Boş defter bir hata değil: yeni kurulan bir sisteme komut çalıştırmak
// olağan bir iş.
func TestRebuildOnAnEmptyNotebookWritesNothing(t *testing.T) {
	notes, _ := searchableNoteStore(t)

	written, err := notes.RebuildSearch(context.Background())
	if err != nil {
		t.Fatalf("boş defterde hata: %v", err)
	}
	if written != 0 {
		t.Errorf("yazılan satır %d, beklenen 0", written)
	}
}

// TestRebuildMakesOldNotesSearchable, 09 ÖNCESİNDE yazılmış notların
// aranabilir hâle geldiğini doğrular.
//
// GEÇİŞİN KENDİSİ BU. Not koleksiyonuna doğrudan yazıyor, depodan
// geçmiyor: eski kayıtların hiç arama satırı yok ve komut onları
// dolduruyor.
func TestRebuildMakesOldNotesSearchable(t *testing.T) {
	notes, _ := searchableNoteStore(t)
	ctx := context.Background()

	res, err := noteCollection(t).InsertOne(ctx, bson.M{
		"userId":  user,
		"topicId": "eski-baslik",
		"title":   "Eski Aggregate Notu",
		"status":  string(domain.StatusToRead),
		"body": bson.M{"type": "doc", "content": bson.A{
			bson.M{"type": "paragraph", "content": bson.A{
				bson.M{"type": "text", "text": "eskiden yazılmış transaction metni"},
			}},
		}},
	})
	if err != nil {
		t.Fatalf("eski not yazılamadı: %v", err)
	}
	id := res.InsertedID.(bson.ObjectID).Hex()

	// Komuttan ÖNCE aranamıyor.
	notFound(t, user, domain.SearchKindBody, "transaction", id)

	written, err := notes.RebuildSearch(ctx)
	if err != nil {
		t.Fatalf("yeniden kurulamadı: %v", err)
	}
	if written != 2 {
		t.Errorf("yazılan satır %d, beklenen 2 (ad + gövde)", written)
	}

	// Komuttan SONRA aranabiliyor.
	found(t, user, domain.SearchKindBody, "transaction", id)
	found(t, user, domain.SearchKindTitle, "Aggregate", id)
}

// TestRebuildIsIdempotent, komutun iki kez koştuğunda aynı sonucu
// verdiğini doğrular.
//
// Komut elle çalışıyor ve iki kez çalıştırılması olağan. İkinci koşu
// satırları ikiye katlasaydı arama aynı notu iki kez gösterirdi.
func TestRebuildIsIdempotent(t *testing.T) {
	notes, topics := searchableNoteStore(t)
	ctx := context.Background()

	id, aid := annotatedNote(t, notes, topics, user)
	addTurn(t, notes, user, id, aid, "bir yorum")
	if err := notes.UpdateBody(ctx, user, id,
		domain.DocumentFromText("gövde metni"), nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	first, err := notes.RebuildSearch(ctx)
	if err != nil {
		t.Fatalf("ilk koşu: %v", err)
	}
	firstCount := countRows(t, bson.M{})

	second, err := notes.RebuildSearch(ctx)
	if err != nil {
		t.Fatalf("ikinci koşu: %v", err)
	}
	secondCount := countRows(t, bson.M{})

	if first != second {
		t.Errorf("iki koşu farklı sayı verdi: %d ve %d", first, second)
	}
	if firstCount != secondCount {
		t.Errorf("koleksiyondaki satır sayısı değişti: %d -> %d",
			firstCount, secondCount)
	}
	if firstCount != 3 {
		t.Errorf("satır sayısı %d, beklenen 3 (ad + gövde + açıklama)",
			firstCount)
	}

	// Aranabilirlik ikinci koşudan sonra da duruyor.
	found(t, user, domain.SearchKindBody, "gövde", id)
	found(t, user, domain.SearchKindAnnotation, "yorum", id)
}

// TestRebuildRemovesOrphanRows, notu olmayan satırların silindiğini
// doğrular.
//
// ONARIM İŞİ BU: satırlar notlarla ayrı düşerse komut farkı kapatıyor.
// Ayrı koleksiyonun bedeli (design → karar 1) burada ödeniyor.
func TestRebuildRemovesOrphanRows(t *testing.T) {
	notes, topics := searchableNoteStore(t)
	ctx := context.Background()

	title := add(t, topics, user, "", "Mimari")
	addNote(t, notes, user, title, "Gerçek Not", domain.StatusToRead)

	// Artık var olmayan bir nota ait satır.
	if _, err := sharedDB.Collection(infrastructure.SearchCollection).
		InsertOne(ctx, bson.M{
			"userId": user,
			"kind":   string(domain.SearchKindBody),
			"noteId": "6666f00df00df00df00df00d",
			"text":   "hayalet metin",
		}); err != nil {
		t.Fatalf("hayalet satır yazılamadı: %v", err)
	}

	if _, err := notes.RebuildSearch(ctx); err != nil {
		t.Fatalf("yeniden kurulamadı: %v", err)
	}

	if count := countRows(t, bson.M{"text": "hayalet metin"}); count != 0 {
		t.Errorf("hayalet satır kalmış: %d", count)
	}
}

// TestRebuildCoversEveryAccount, komutun bütün hesapları taradığını
// doğrular.
//
// Tek hesap taranıp durulsaydı öbür hesabın araması hiç çalışmıyor
// sanılırdı.
func TestRebuildCoversEveryAccount(t *testing.T) {
	notes, topics := searchableNoteStore(t)
	ctx := context.Background()

	b1 := add(t, topics, user, "", "Mimari")
	id1 := addNote(t, notes, user, b1, "Birinci Hesap", domain.StatusToRead)

	b2 := add(t, topics, theOther, "", "Mimari")
	id2 := addNote(t, notes, theOther, b2, "İkinci Hesap", domain.StatusToRead)

	if _, err := notes.RebuildSearch(ctx); err != nil {
		t.Fatalf("yeniden kurulamadı: %v", err)
	}

	found(t, user, domain.SearchKindTitle, "Birinci", id1)
	found(t, theOther, domain.SearchKindTitle, "İkinci", id2)

	// Hesaplar birbirini GÖRMÜYOR: satırlar hesap kimliğini taşıyor.
	notFound(t, user, domain.SearchKindTitle, "İkinci", id2)
	notFound(t, theOther, domain.SearchKindTitle, "Birinci", id1)
}
