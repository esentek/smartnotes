// ROL:     DRIVEN ADAPTER
//          Yeniden kurma komutunu doğrular: boş defterde, dolu defterde,
//          iki kez koştuğunda ve 09 öncesinde yazılmış notlarda.
// KALIP:   -

package infrastructure_test

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"smartnots/modules/notes/internal/domain"
	"smartnots/modules/notes/internal/infrastructure"
)

// satirSay, arama koleksiyonundaki satır sayısını döner.
func satirSay(t *testing.T, filtre bson.M) int64 {
	t.Helper()

	sayi, err := paylasilanDB.Collection(infrastructure.SearchCollection).
		CountDocuments(context.Background(), filtre)
	if err != nil {
		t.Fatalf("satırlar sayılamadı: %v", err)
	}
	return sayi
}

// TestRebuildOnAnEmptyNotebookWritesNothing, boş defterde komutun hata
// vermediğini ve sıfır döndüğünü doğrular.
//
// Boş defter bir hata değil: yeni kurulan bir sisteme komut çalıştırmak
// olağan bir iş.
func TestRebuildOnAnEmptyNotebookWritesNothing(t *testing.T) {
	notes, _ := aramaliNotDepo(t)

	yazilan, err := notes.RebuildSearch(context.Background())
	if err != nil {
		t.Fatalf("boş defterde hata: %v", err)
	}
	if yazilan != 0 {
		t.Errorf("yazılan satır %d, beklenen 0", yazilan)
	}
}

// TestRebuildMakesOldNotesSearchable, 09 ÖNCESİNDE yazılmış notların
// aranabilir hâle geldiğini doğrular.
//
// GEÇİŞİN KENDİSİ BU. Not koleksiyonuna doğrudan yazıyor, depodan
// geçmiyor: eski kayıtların hiç arama satırı yok ve komut onları
// dolduruyor.
func TestRebuildMakesOldNotesSearchable(t *testing.T) {
	notes, _ := aramaliNotDepo(t)
	ctx := context.Background()

	res, err := notKoleksiyonu(t).InsertOne(ctx, bson.M{
		"userId":  kullanici,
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
	bulunmadi(t, kullanici, domain.SearchKindBody, "transaction", id)

	yazilan, err := notes.RebuildSearch(ctx)
	if err != nil {
		t.Fatalf("yeniden kurulamadı: %v", err)
	}
	if yazilan != 2 {
		t.Errorf("yazılan satır %d, beklenen 2 (ad + gövde)", yazilan)
	}

	// Komuttan SONRA aranabiliyor.
	bulundu(t, kullanici, domain.SearchKindBody, "transaction", id)
	bulundu(t, kullanici, domain.SearchKindTitle, "Aggregate", id)
}

// TestRebuildIsIdempotent, komutun iki kez koştuğunda aynı sonucu
// verdiğini doğrular.
//
// Komut elle çalışıyor ve iki kez çalıştırılması olağan. İkinci koşu
// satırları ikiye katlasaydı arama aynı notu iki kez gösterirdi.
func TestRebuildIsIdempotent(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()

	id, aid := aciklamaliNot(t, notes, topics, kullanici)
	halkaEkle(t, notes, kullanici, id, aid, "bir yorum")
	if err := notes.UpdateBody(ctx, kullanici, id,
		domain.DocumentFromText("gövde metni"), nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	ilk, err := notes.RebuildSearch(ctx)
	if err != nil {
		t.Fatalf("ilk koşu: %v", err)
	}
	ilkSayi := satirSay(t, bson.M{})

	ikinci, err := notes.RebuildSearch(ctx)
	if err != nil {
		t.Fatalf("ikinci koşu: %v", err)
	}
	ikinciSayi := satirSay(t, bson.M{})

	if ilk != ikinci {
		t.Errorf("iki koşu farklı sayı verdi: %d ve %d", ilk, ikinci)
	}
	if ilkSayi != ikinciSayi {
		t.Errorf("koleksiyondaki satır sayısı değişti: %d -> %d",
			ilkSayi, ikinciSayi)
	}
	if ilkSayi != 3 {
		t.Errorf("satır sayısı %d, beklenen 3 (ad + gövde + açıklama)",
			ilkSayi)
	}

	// Aranabilirlik ikinci koşudan sonra da duruyor.
	bulundu(t, kullanici, domain.SearchKindBody, "gövde", id)
	bulundu(t, kullanici, domain.SearchKindAnnotation, "yorum", id)
}

// TestRebuildRemovesOrphanRows, notu olmayan satırların silindiğini
// doğrular.
//
// ONARIM İŞİ BU: satırlar notlarla ayrı düşerse komut farkı kapatıyor.
// Ayrı koleksiyonun bedeli (design → karar 1) burada ödeniyor.
func TestRebuildRemovesOrphanRows(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()

	baslik := ekle(t, topics, kullanici, "", "Mimari")
	notEkle(t, notes, kullanici, baslik, "Gerçek Not", domain.StatusToRead)

	// Artık var olmayan bir nota ait satır.
	if _, err := paylasilanDB.Collection(infrastructure.SearchCollection).
		InsertOne(ctx, bson.M{
			"userId": kullanici,
			"kind":   string(domain.SearchKindBody),
			"noteId": "6666f00df00df00df00df00d",
			"text":   "hayalet metin",
		}); err != nil {
		t.Fatalf("hayalet satır yazılamadı: %v", err)
	}

	if _, err := notes.RebuildSearch(ctx); err != nil {
		t.Fatalf("yeniden kurulamadı: %v", err)
	}

	if sayi := satirSay(t, bson.M{"text": "hayalet metin"}); sayi != 0 {
		t.Errorf("hayalet satır kalmış: %d", sayi)
	}
}

// TestRebuildCoversEveryAccount, komutun bütün hesapları taradığını
// doğrular.
//
// Tek hesap taranıp durulsaydı öbür hesabın araması hiç çalışmıyor
// sanılırdı.
func TestRebuildCoversEveryAccount(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()

	b1 := ekle(t, topics, kullanici, "", "Mimari")
	id1 := notEkle(t, notes, kullanici, b1, "Birinci Hesap", domain.StatusToRead)

	b2 := ekle(t, topics, digeri, "", "Mimari")
	id2 := notEkle(t, notes, digeri, b2, "İkinci Hesap", domain.StatusToRead)

	if _, err := notes.RebuildSearch(ctx); err != nil {
		t.Fatalf("yeniden kurulamadı: %v", err)
	}

	bulundu(t, kullanici, domain.SearchKindTitle, "Birinci", id1)
	bulundu(t, digeri, domain.SearchKindTitle, "İkinci", id2)

	// Hesaplar birbirini GÖRMÜYOR: satırlar hesap kimliğini taşıyor.
	bulunmadi(t, kullanici, domain.SearchKindTitle, "İkinci", id2)
	bulunmadi(t, digeri, domain.SearchKindTitle, "Birinci", id1)
}
