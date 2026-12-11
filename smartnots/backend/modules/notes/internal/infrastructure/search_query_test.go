// ROL:     DRIVEN ADAPTER
//          Arama sorgusunu doğrular: dizinden mi okuyor, Türkçe harfleri
//          nasıl katlıyor, sonuç satırı neyi taşıyor, hesaplar birbirini
//          görüyor mu.
// KALIP:   -

package infrastructure_test

import (
	"context"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
	"smartnots/modules/notes/internal/infrastructure"
)

// aramaKur, bir notu verilen gövdeyle kurar ve arama nesnesini döner.
func aramaKur(t *testing.T, govdeMetni string) (
	*infrastructure.SearchIndex, string,
) {
	t.Helper()

	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()

	baslik := ekle(t, topics, kullanici, "", "Mimari")
	id := notEkle(t, notes, kullanici, baslik, "Not", domain.StatusToRead)

	if err := notes.UpdateBody(ctx, kullanici, id,
		domain.DocumentFromText(govdeMetni), nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	return infrastructure.NewSearchIndex(paylasilanDB), id
}

// aranan, gövdede arar ve bulunan not kimliklerini döner.
func aranan(
	t *testing.T, x *infrastructure.SearchIndex, sorgu string,
) []application.SearchHit {
	t.Helper()

	hits, _, err := x.Search(context.Background(), kullanici,
		domain.SearchKindBody, sorgu, 10)
	if err != nil {
		t.Fatalf("%q aranamadı: %v", sorgu, err)
	}
	return hits
}

// --- 4.2 · dizinden okuma --------------------------------------------

// TestSearchReadsFromTheTextIndex, aramanın koleksiyonu TARAMADIĞINI,
// metin dizininden okuduğunu doğrular.
//
// Dizin kullanılmazsa arama her notu okur; defter büyüdükçe yavaşlar.
// Bu yüzden sonucun değil PLANIN kendisi sınanıyor.
func TestSearchReadsFromTheTextIndex(t *testing.T) {
	_, _ = aramaKur(t, "aggregate tek transaction")

	plan, err := paylasilanDB.Collection(infrastructure.SearchCollection).
		Find(context.Background(), bson.M{
			"userId": kullanici,
			"kind":   string(domain.SearchKindBody),
			"$text":  bson.M{"$search": "transaction"},
		})
	if err != nil {
		t.Fatalf("sorgu çalışmadı: %v", err)
	}
	_ = plan.Close(context.Background())

	var acikla bson.M
	err = paylasilanDB.RunCommand(context.Background(), bson.D{
		{Key: "explain", Value: bson.D{
			{Key: "find", Value: infrastructure.SearchCollection},
			{Key: "filter", Value: bson.D{
				{Key: "userId", Value: kullanici},
				{Key: "kind", Value: string(domain.SearchKindBody)},
				{Key: "$text", Value: bson.D{{Key: "$search", Value: "transaction"}}},
			}},
		}},
		{Key: "verbosity", Value: "queryPlanner"},
	}).Decode(&acikla)
	if err != nil {
		t.Fatalf("plan okunamadı: %v", err)
	}

	metin, err := bson.MarshalExtJSON(acikla, false, false)
	if err != nil {
		t.Fatalf("plan çözülemedi: %v", err)
	}
	plan2 := string(metin)

	if !strings.Contains(plan2, "TEXT_MATCH") {
		t.Errorf("plan metin dizinini kullanmıyor: %s", kisalt(plan2))
	}
	if !strings.Contains(plan2, "IXSCAN") {
		t.Errorf("plan index taraması yapmıyor: %s", kisalt(plan2))
	}
	if strings.Contains(plan2, "COLLSCAN") {
		t.Errorf("plan KOLEKSİYONU TARIYOR: %s", kisalt(plan2))
	}
}

func kisalt(s string) string {
	if len(s) > 500 {
		return s[:500]
	}
	return s
}

// --- 4.3 · Türkçe harfler --------------------------------------------

// TestUppercaseQueryFindsTurkishWord, büyük harfle yazılan sorgunun
// bulduğunu doğrular (spec → "Büyük harfle yazılan sorgu").
func TestUppercaseQueryFindsTurkishWord(t *testing.T) {
	x, id := aramaKur(t, "Işık hızı sabittir")

	for _, sorgu := range []string{"IŞIK", "ışık", "Işık"} {
		hits := aranan(t, x, sorgu)
		if len(hits) != 1 || hits[0].NoteID != id {
			t.Errorf("%q bulamadı: %+v", sorgu, hits)
		}
	}
}

// TestTurkishCaseRuleIsKept, Türkçe'nin kendi kuralının korunduğunu
// doğrular: `I` harfinin küçüğü `ı`.
//
// "ISIK" aranınca "ışık" bulunuyor, "ilik" bulunmuyor. Bu, İngilizce
// katlamayla karıştırılırsa tersi olurdu.
func TestTurkishCaseRuleIsKept(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()
	x := infrastructure.NewSearchIndex(paylasilanDB)

	baslik := ekle(t, topics, kullanici, "", "Mimari")

	isikli := notEkle(t, notes, kullanici, baslik, "Bir", domain.StatusToRead)
	ilikli := notEkle(t, notes, kullanici, baslik, "İki", domain.StatusToRead)

	if err := notes.UpdateBody(ctx, kullanici, isikli,
		domain.DocumentFromText("ışık hızı"), nil); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}
	if err := notes.UpdateBody(ctx, kullanici, ilikli,
		domain.DocumentFromText("ilik nakli"), nil); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	hits := aranan(t, x, "ISIK")

	if len(hits) != 1 {
		t.Fatalf("sonuç sayısı %d, beklenen 1: %+v", len(hits), hits)
	}
	if hits[0].NoteID != isikli {
		t.Errorf("yanlış not bulundu — ISIK, ılık değil ilik getirdi")
	}
}

// TestQueryWithoutDiacriticsFinds, şapka ve noktalar yazılmadan da
// eşleştiğini doğrular (spec → "Şapka ve noktalar yazılmadan da
// eşleşir").
func TestQueryWithoutDiacriticsFinds(t *testing.T) {
	x, id := aramaKur(t, "Çocuk kitap okuyor, şehir büyük")

	for _, sorgu := range []string{"cocuk", "çocuk", "sehir", "şehir"} {
		hits := aranan(t, x, sorgu)
		if len(hits) != 1 || hits[0].NoteID != id {
			t.Errorf("%q bulamadı: %+v", sorgu, hits)
		}
	}
}

// TestDotlessITypedAsIIsNotFound, BİLİNEN SINIRI kayıt altına alır:
// "isik" yazan "ışık"ı bulamıyor.
//
// Türkçe açısından doğru davranış — "isik" başka bir kelime — ama
// Türkçe klavyesi olmayan kullanıcıyı zorluyor. Test bu sınırı
// belgeliyor: bir gün çare yazılırsa kırmızıya düşer ve kararın
// bilinçli değiştiğini gösterir (spec → "Arama tam kelime üzerindedir"
// ile aynı mantık).
func TestDotlessITypedAsIIsNotFound(t *testing.T) {
	x, _ := aramaKur(t, "ışık hızı sabittir")

	if hits := aranan(t, x, "isik"); len(hits) != 0 {
		t.Errorf("\"isik\" artık buluyor — sınır değişmiş: %+v", hits)
	}
}

// TestPartOfAWordIsNotFound, kelime ortasının aranmadığını doğrular
// (spec → "Arama tam kelime üzerindedir").
func TestPartOfAWordIsNotFound(t *testing.T) {
	x, _ := aramaKur(t, "mimari kararlar")

	if hits := aranan(t, x, "mim"); len(hits) != 0 {
		t.Errorf("kelime parçası buluyor — sınır değişmiş: %+v", hits)
	}
}

// --- sonuç satırının taşıdıkları --------------------------------------

// TestHitCarriesTitleTopicAndSnippet, sonuç satırının notun adını, konu
// başlığını ve metin parçasını taşıdığını doğrular.
//
// Üçü de TEK sorgudan geliyor: eşleşme başına ayrıca not ve başlık
// sormak sekiz sonuç için on yedi tur demekti.
func TestHitCarriesTitleTopicAndSnippet(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()
	x := infrastructure.NewSearchIndex(paylasilanDB)

	baslik := ekle(t, topics, kullanici, "", "Yazılım Mimarisi")
	id := notEkle(t, notes, kullanici, baslik,
		"Aggregate Tasarımı", domain.StatusToRead)

	if err := notes.UpdateBody(ctx, kullanici, id,
		domain.DocumentFromText("bir aggregate tek transaction içinde durur"),
		nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	hits := aranan(t, x, "transaction")
	if len(hits) != 1 {
		t.Fatalf("sonuç sayısı %d, beklenen 1", len(hits))
	}

	h := hits[0]
	if h.NoteID != id {
		t.Errorf("not kimliği %q, beklenen %q", h.NoteID, id)
	}
	if h.NoteTitle != "Aggregate Tasarımı" {
		t.Errorf("not adı %q", h.NoteTitle)
	}
	if h.TopicName != "Yazılım Mimarisi" {
		t.Errorf("konu başlığı %q", h.TopicName)
	}
	if !strings.Contains(h.Snippet, "transaction") {
		t.Errorf("parça eşleşmeyi taşımıyor: %q", h.Snippet)
	}
}

// TestAnnotationHitCarriesItsID, açıklama aramasının hangi açıklamanın
// eşleştiğini söylediğini doğrular.
func TestAnnotationHitCarriesItsID(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	x := infrastructure.NewSearchIndex(paylasilanDB)

	id, aid := aciklamaliNot(t, notes, topics, kullanici)
	halkaEkle(t, notes, kullanici, id, aid, "burası önemli bir ayrıntı")

	hits, toplam, err := x.Search(context.Background(), kullanici,
		domain.SearchKindAnnotation, "ayrıntı", 10)
	if err != nil {
		t.Fatalf("aranamadı: %v", err)
	}
	if toplam != 1 || len(hits) != 1 {
		t.Fatalf("sonuç %d/%d, beklenen 1/1", len(hits), toplam)
	}
	if hits[0].AnnotationID != aid {
		t.Errorf("açıklama kimliği %q, beklenen %q", hits[0].AnnotationID, aid)
	}
}

// --- toplam sayı ------------------------------------------------------

// TestTotalCountsBeyondTheLimit, toplam sayının LİMİTTEN ÖNCEKİ sayı
// olduğunu doğrular.
//
// Açılır liste sekiz satır gösterip "yirmi sonucun tümünü gör" yazacak;
// o yazı bu sayıya dayanıyor.
func TestTotalCountsBeyondTheLimit(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()
	x := infrastructure.NewSearchIndex(paylasilanDB)

	baslik := ekle(t, topics, kullanici, "", "Mimari")
	for i := 0; i < 7; i++ {
		id := notEkle(t, notes, kullanici, baslik, "Not", domain.StatusToRead)
		if err := notes.UpdateBody(ctx, kullanici, id,
			domain.DocumentFromText("aggregate geçen gövde"), nil); err != nil {
			t.Fatalf("gövde yazılamadı: %v", err)
		}
	}

	hits, toplam, err := x.Search(ctx, kullanici,
		domain.SearchKindBody, "aggregate", 3)
	if err != nil {
		t.Fatalf("aranamadı: %v", err)
	}

	if len(hits) != 3 {
		t.Errorf("dönen satır %d, beklenen 3 (limit)", len(hits))
	}
	if toplam != 7 {
		t.Errorf("toplam %d, beklenen 7", toplam)
	}
}

// TestNoMatchGivesEmptyResult, eşleşme yokken boş sonuç ve sıfır
// döndüğünü doğrular — hata değil.
func TestNoMatchGivesEmptyResult(t *testing.T) {
	x, _ := aramaKur(t, "aggregate tek transaction")

	hits, toplam, err := x.Search(context.Background(), kullanici,
		domain.SearchKindBody, "bulunmayacakbirkelime", 10)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(hits) != 0 || toplam != 0 {
		t.Errorf("sonuç %d/%d, beklenen 0/0", len(hits), toplam)
	}
}

// --- 4.7 · hesap sınırı ----------------------------------------------

// TestSearchNeverCrossesAccounts, bir hesabın aramasının öbür hesabın
// notunu HİÇBİR modda, HİÇBİR sayıda göstermediğini doğrular.
//
// Bu projenin en sık ihlal edilen kuralı (ADR-0027). Sayının da
// sınanması önemli: eşleşme listesi süzülüp sayının süzülmemesi,
// "yirmi sonuç var" yazıp sekizini gösterememek demek olurdu — ve o
// sayı başkasının notlarını sayardı.
func TestSearchNeverCrossesAccounts(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()
	x := infrastructure.NewSearchIndex(paylasilanDB)

	b1 := ekle(t, topics, kullanici, "", "Mimari")
	benim := notEkle(t, notes, kullanici, b1, "Benim", domain.StatusToRead)

	b2 := ekle(t, topics, digeri, "", "Mimari")
	onun := notEkle(t, notes, digeri, b2, "Onun", domain.StatusToRead)

	// İKİSİNİN gövdesinde aynı kelime.
	for _, id := range []struct {
		kul string
		not string
	}{{kullanici, benim}, {digeri, onun}} {
		if err := notes.UpdateBody(ctx, id.kul, id.not,
			domain.DocumentFromText("ortak aggregate kelimesi"), nil); err != nil {
			t.Fatalf("gövde yazılamadı: %v", err)
		}
	}

	for _, kind := range domain.SearchKinds() {
		hits, toplam, err := x.Search(ctx, kullanici, kind, "aggregate", 10)
		if err != nil {
			t.Fatalf("%s aranamadı: %v", kind, err)
		}

		for _, h := range hits {
			if h.NoteID == onun {
				t.Errorf("%s: başkasının notu sonuçta", kind)
			}
		}
		if kind == domain.SearchKindBody {
			if toplam != 1 {
				t.Errorf("%s: toplam %d, beklenen 1 — sayı başkasının "+
					"notlarını sayıyor", kind, toplam)
			}
		}
	}
}

// TestUnknownKindIsRefused, tanınmayan türle aramanın reddedildiğini
// doğrular. Beyaz liste: tür domain'de sınanıyor ve sorguya hiç
// gelinmiyor.
func TestUnknownKindIsRefused(t *testing.T) {
	x, _ := aramaKur(t, "aggregate")

	if _, _, err := x.Search(context.Background(), kullanici,
		domain.SearchKind("etiket"), "aggregate", 10); err == nil {
		t.Error("tanınmayan tür kabul edildi")
	}
}

// TestGhostRowIsNotCountedEither, notu olmayan bir satırın ne sonuçta
// ne de SAYIDA görünmediğini doğrular.
//
// BU TESTİN NÖBETÇİLİK ETTİĞİ HATA GERÇEKTEN OLDU. İlk yazımda nota
// bağlanma `$facet`'in içindeydi: yalnız gösterilecek satırlar nota
// bağlanıyordu, `total` ise bağlanamayanları da sayıyordu. Canlı
// kontrolde uç "1 sonuç" dedi ve hiçbir satır göstermedi.
//
// Birim testleri bunu yakalamadı: testlerdeki her satırın notu vardı.
func TestGhostRowIsNotCountedEither(t *testing.T) {
	x, id := aramaKur(t, "aggregate tek transaction")

	// Notu olmayan bir satır: elle yazılıyor, çünkü depo yolundan
	// böyle bir satır doğmuyor.
	if _, err := paylasilanDB.Collection(infrastructure.SearchCollection).
		InsertOne(context.Background(), bson.M{
			"userId": kullanici,
			"kind":   string(domain.SearchKindBody),
			"noteId": bson.NewObjectID(),
			"text":   "hayalet aggregate satiri",
		}); err != nil {
		t.Fatalf("hayalet satır yazılamadı: %v", err)
	}

	hits, toplam, err := x.Search(context.Background(), kullanici,
		domain.SearchKindBody, "aggregate", 10)
	if err != nil {
		t.Fatalf("aranamadı: %v", err)
	}

	if toplam != 1 {
		t.Errorf("toplam %d, beklenen 1 — hayalet satır SAYIYA girmiş", toplam)
	}
	if len(hits) != 1 || hits[0].NoteID != id {
		t.Errorf("sonuç bozuk: %+v", hits)
	}
}

// TestRowOfADeletedNoteDisappears, notu silinen satırın hem sonuçtan
// hem sayıdan düştüğünü doğrular.
//
// Not silme satırları da siliyor (depo testi onu sınıyor); bu test
// aramanın kendi tarafından bakıyor.
func TestRowOfADeletedNoteDisappears(t *testing.T) {
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()
	x := infrastructure.NewSearchIndex(paylasilanDB)

	baslik := ekle(t, topics, kullanici, "", "Mimari")
	id := notEkle(t, notes, kullanici, baslik, "Not", domain.StatusToRead)
	if err := notes.UpdateBody(ctx, kullanici, id,
		domain.DocumentFromText("silinecek notun aggregate gövdesi"),
		nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	_, toplam, err := x.Search(ctx, kullanici, domain.SearchKindBody,
		"aggregate", 10)
	if err != nil || toplam != 1 {
		t.Fatalf("kurgu bozuk: toplam %d, hata %v", toplam, err)
	}

	if err := notes.Delete(ctx, kullanici, id); err != nil {
		t.Fatalf("not silinemedi: %v", err)
	}

	hits, toplam, err := x.Search(ctx, kullanici, domain.SearchKindBody,
		"aggregate", 10)
	if err != nil {
		t.Fatalf("aranamadı: %v", err)
	}
	if len(hits) != 0 || toplam != 0 {
		t.Errorf("silinen not aramada: %d/%d", len(hits), toplam)
	}
}
