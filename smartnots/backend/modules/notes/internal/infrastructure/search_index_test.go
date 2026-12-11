// ROL:     DRIVEN ADAPTER
//          Arama dizininin GERÇEK MongoDB'ye karşı doğrulanması: dizin
//          kuruluyor mu, Türkçe dili üzerinde mi, ve hesap kimliği
//          verilmeyen arama gerçekten hata veriyor mu.
// KALIP:   -

package infrastructure_test

import (
	"context"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"smartnots/modules/notes/internal/infrastructure"
	"smartnots/pkg/mongodb"
)

// aramaDepo, temiz bir arama koleksiyonu kurar ve index'leri yazar.
//
// Koleksiyon DÜŞÜRÜLÜYOR: index'ler de gidiyor ve yeniden kuruluyor,
// yani "index gerçekten kuruluyor mu" sorusu her testte yeniden
// sorulmuş oluyor.
func aramaDepo(t *testing.T) *infrastructure.SearchIndex {
	t.Helper()
	if paylasilanDB == nil {
		t.Skip("Docker yok — depo testleri atlandı")
	}

	ctx := context.Background()
	if err := paylasilanDB.Collection(infrastructure.SearchCollection).
		Drop(ctx); err != nil {
		t.Fatalf("arama koleksiyonu düşürülemedi: %v", err)
	}

	if _, err := mongodb.EnsureIndexes(ctx, paylasilanDB,
		[]mongodb.IndexSet{infrastructure.SearchIndexes()}); err != nil {
		t.Fatalf("index'ler kurulamadı: %v", err)
	}

	return infrastructure.NewSearchIndex(paylasilanDB)
}

// satirYaz, teste doğrudan bir arama satırı yazar.
//
// Satırların normal yolu depo metotlarından geçiyor (grup 2); bu test
// DİZİNİ sınıyor, satır yazmayı değil, bu yüzden koleksiyona doğrudan
// yazıyor.
func satirYaz(t *testing.T, userID, kind, noteID, text string) {
	t.Helper()

	_, err := paylasilanDB.Collection(infrastructure.SearchCollection).
		InsertOne(context.Background(), bson.M{
			"userId": userID,
			"kind":   kind,
			"noteId": noteID,
			"text":   text,
		})
	if err != nil {
		t.Fatalf("satır yazılamadı: %v", err)
	}
}

// TestSearchIndexIsBuiltWithTurkishLanguage, metin dizininin kurulduğunu
// ve dilinin Türkçe olduğunu `listIndexes` çıktısından doğrular.
//
// Dil YANLIŞSA harf katlaması bozulur ve bunu sessizce yapar: "IŞIK"
// araması çalışmaz ama hiçbir hata da çıkmaz. Bu yüzden ayarın kendisi
// sınanıyor, yalnız davranışı değil.
func TestSearchIndexIsBuiltWithTurkishLanguage(t *testing.T) {
	aramaDepo(t)

	cur, err := paylasilanDB.Collection(infrastructure.SearchCollection).
		Indexes().List(context.Background())
	if err != nil {
		t.Fatalf("index'ler okunamadı: %v", err)
	}
	defer func() { _ = cur.Close(context.Background()) }()

	var dizinler []bson.M
	if err := cur.All(context.Background(), &dizinler); err != nil {
		t.Fatalf("index'ler çözülemedi: %v", err)
	}

	var metinDizini bson.M
	adlar := make([]string, 0, len(dizinler))
	for _, d := range dizinler {
		ad, _ := d["name"].(string)
		adlar = append(adlar, ad)
		if ad == "user_kind_text" {
			metinDizini = d
		}
	}

	if metinDizini == nil {
		t.Fatalf("user_kind_text dizini kurulmamış; kurulanlar: %v", adlar)
	}

	if dil, _ := metinDizini["default_language"].(string); dil != "turkish" {
		t.Errorf("dizin dili %q, beklenen \"turkish\"", dil)
	}

	// ANAHTAR SIRASI sınanıyor, yalnız varlığı değil: `userId` ve
	// `kind` metin anahtarından ÖNCE gelmek zorunda. Sıra bozulursa
	// aşağıdaki sahiplik güvencesi sessizce kaybolur.
	//
	// Anahtar SIRALI bir belge (bson.D), sırasız harita değil — sıra
	// MongoDB için anlamlı olduğu için böyle dönüyor.
	anahtar, ok := metinDizini["key"].(bson.D)
	if !ok {
		t.Fatalf("dizin anahtarı okunamadı: %T %v",
			metinDizini["key"], metinDizini["key"])
	}

	sira := make([]string, 0, len(anahtar))
	for _, e := range anahtar {
		sira = append(sira, e.Key)
	}

	// `_fts` ve `_ftsx` MongoDB'nin metin anahtarına verdiği iç adlar;
	// "text" alanı dizinde bu iki anahtar olarak görünüyor.
	want := []string{"userId", "kind", "_fts", "_ftsx"}
	if len(sira) != len(want) {
		t.Fatalf("anahtar sırası %v, beklenen %v", sira, want)
	}
	for i := range want {
		if sira[i] != want[i] {
			t.Fatalf("anahtar sırası %v, beklenen %v", sira, want)
		}
	}

	// Silme ve yeniden yazma dizini de kurulmuş olmalı.
	if !strings.Contains(strings.Join(adlar, ","), "user_note_kind") {
		t.Errorf("user_note_kind dizini kurulmamış; kurulanlar: %v", adlar)
	}
}

// TestTextSearchWorksWithAccountAndKind, önek eşitlikleri verilen
// aramanın çalıştığını doğrular. Aşağıdaki testin anlamlı olması için
// mutlu yolun çalıştığı önce gösteriliyor.
func TestTextSearchWorksWithAccountAndKind(t *testing.T) {
	aramaDepo(t)

	satirYaz(t, kullanici, "body", "n1", "aggregate tek transaction içinde")
	satirYaz(t, kullanici, "title", "n1", "aggregate tasarımı")

	var sonuc []searchSatiri
	cur, err := paylasilanDB.Collection(infrastructure.SearchCollection).
		Find(context.Background(), bson.M{
			"userId": kullanici,
			"kind":   "body",
			"$text":  bson.M{"$search": "transaction"},
		})
	if err != nil {
		t.Fatalf("arama çalışmadı: %v", err)
	}
	if err := cur.All(context.Background(), &sonuc); err != nil {
		t.Fatalf("sonuç okunamadı: %v", err)
	}

	if len(sonuc) != 1 {
		t.Fatalf("sonuç sayısı %d, beklenen 1: %+v", len(sonuc), sonuc)
	}
	if sonuc[0].Kind != "body" {
		t.Errorf("tür %q, beklenen \"body\"", sonuc[0].Kind)
	}
}

// TestSearchWithoutAccountIsRefused, HESAP KİMLİĞİ VERİLMEYEN aramanın
// hata döndüğünü doğrular.
//
// Tasarımın en değerli güvencesi bu (design → karar 2). Sahiplik
// süzgecini unutan bir sorgu sessizce başkasının notunu döndürmüyor,
// MongoDB onu reddediyor — çünkü bileşik metin dizini önek anahtarları
// için eşitlik şartı istiyor.
//
// Test KIRILARAK kanıtlanmış hâlde: aşağıdaki sorgu zaten "bozuk"
// olanı, yani süzgeci olmayanı. Dizinin anahtar sırası bozulursa bu
// sorgu çalışır ve test kırmızıya düşer.
func TestSearchWithoutAccountIsRefused(t *testing.T) {
	aramaDepo(t)

	satirYaz(t, kullanici, "body", "n1", "aggregate tek transaction içinde")
	satirYaz(t, digeri, "body", "n9", "başkasının aggregate notu")

	_, err := paylasilanDB.Collection(infrastructure.SearchCollection).
		Find(context.Background(), bson.M{
			"$text": bson.M{"$search": "aggregate"},
		})

	if err == nil {
		t.Fatal("hesap kimliği olmadan arama ÇALIŞTI — " +
			"sahiplik güvencesi kaybolmuş")
	}
	if !strings.Contains(err.Error(), "text index") {
		t.Errorf("beklenen hata metin dizini şikâyetiydi, gelen: %v", err)
	}
}

// TestSearchWithoutKindIsRefused, türü verilmeyen aramanın da
// reddedildiğini doğrular. `kind` ikinci önek anahtarı, yani o da
// zorunlu.
func TestSearchWithoutKindIsRefused(t *testing.T) {
	aramaDepo(t)

	satirYaz(t, kullanici, "body", "n1", "aggregate tek transaction")

	_, err := paylasilanDB.Collection(infrastructure.SearchCollection).
		Find(context.Background(), bson.M{
			"userId": kullanici,
			"$text":  bson.M{"$search": "aggregate"},
		})

	if err == nil {
		t.Fatal("tür verilmeden arama çalıştı — " +
			"modlar birbirine karışabilir")
	}
}

// searchSatiri, testin okuduğu satır biçimi. Üretim tipi dışa kapalı
// (küçük harfli), test kendi biçimini tanımlıyor.
type searchSatiri struct {
	UserID string `bson:"userId"`
	Kind   string `bson:"kind"`
	NoteID string `bson:"noteId"`
	Text   string `bson:"text"`
}
