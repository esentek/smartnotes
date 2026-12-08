// ROL:     DRIVEN ADAPTER
//          Konu başlığı deposunun gerçek MongoDB'ye karşı testleri.
// KALIP:   -

package infrastructure_test

import (
	"context"
	"testing"

	"smartnots/modules/notes/internal/domain"
)

// TestCreateStoresEveryField, yazılan konu başlığının bütün alanlarıyla geri
// okunduğunu doğrular.
func TestCreateStoresEveryField(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	yazilim := ekle(t, r, kullanici, "", "Yazılım")
	mimari := ekle(t, r, kullanici, yazilim, "Mimari", yazilim)

	got, err := r.FindByID(ctx, kullanici, mimari)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}

	if got.ID != mimari {
		t.Errorf("kimlik %q", got.ID)
	}
	if got.UserID != kullanici {
		t.Errorf("kullanıcı %q", got.UserID)
	}
	if got.ParentID != yazilim {
		t.Errorf("üst başlık %q", got.ParentID)
	}
	if got.Name != "Mimari" {
		t.Errorf("ad %q", got.Name)
	}
	wantPath(t, r, kullanici, mimari, "Mimari", yazilim)
}

// TestRootTopicHasEmptyChain, kök konu başlığının ata zincirinin boş
// kaydedildiğini doğrular.
//
// nil olarak yazılsaydı okuma tarafında nil dilim dönerdi; boş dilim
// beklenen biçim.
func TestRootTopicHasEmptyChain(t *testing.T) {
	r, _ := depo(t)

	id := ekle(t, r, kullanici, "", "Yazılım")

	got, err := r.FindByID(context.Background(), kullanici, id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.Path == nil {
		t.Error("ata zinciri nil — boş dilim beklenirdi")
	}
	if len(got.Path) != 0 {
		t.Errorf("kökün ata zinciri %v", got.Path)
	}
}

// TestTurkishCharactersSurviveTheRoundTrip, Türkçe harflerin bozulmadan
// geri geldiğini doğrular.
func TestTurkishCharactersSurviveTheRoundTrip(t *testing.T) {
	r, _ := depo(t)

	ad := "Çağrışımlar ve Öğrenme İlkeleri ŞŞğĞıIİüÜöÖ"
	id := ekle(t, r, kullanici, "", ad)

	got, err := r.FindByID(context.Background(), kullanici, id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.Name != ad {
		t.Errorf("ad %q, beklenen %q", got.Name, ad)
	}
}

// TestFindByIDRequiresTheOwner, başka hesabın konu başlığının okunamadığını
// doğrular.
//
// ADR-0012'nin en sık ihlal edilen yeri bu sorgu: filtreden `userId`
// düşerse kimlik bilen herkes başkasının konu başlığını okur.
func TestFindByIDRequiresTheOwner(t *testing.T) {
	r, _ := depo(t)

	baskasinin := ekle(t, r, digeri, "", "Onun Konu başlığını")

	_, err := r.FindByID(context.Background(), kullanici, baskasinin)
	wantCode(t, err, "topic.not_found")
}

// TestMalformedIDIsNotFound, biçimi bozuk kimliğin "bulunamadı"
// sayıldığını doğrular.
//
// Ayrı bir hata verilseydi istemciye kimliğin nasıl göründüğü hakkında
// bilgi sızardı.
func TestMalformedIDIsNotFound(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	for _, bozuk := range []string{"", "abc", "123", "zzzzzzzzzzzzzzzzzzzzzzzz"} {
		_, err := r.FindByID(ctx, kullanici, bozuk)
		wantCode(t, err, "topic.not_found")
	}
}

// TestListReturnsOnlyOwnTopicsSortedByName, listenin yalnız kendi
// konu başlıklarını ve ada göre sıralı döndüğünü doğrular.
func TestListReturnsOnlyOwnTopicsSortedByName(t *testing.T) {
	r, _ := depo(t)

	ekle(t, r, kullanici, "", "Yazılım")
	ekle(t, r, kullanici, "", "Spor")
	ekle(t, r, kullanici, "", "Müzik")
	ekle(t, r, digeri, "", "Onun Konu başlığını")

	got, err := r.ListByUser(context.Background(), kullanici)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, adlar(got), "Müzik", "Spor", "Yazılım")
}

// TestListOfEmptyNotebookIsEmptySlice, hiç konu başlığını olmayan kullanıcı için
// boş dilim döndüğünü doğrular.
func TestListOfEmptyNotebookIsEmptySlice(t *testing.T) {
	r, _ := depo(t)

	got, err := r.ListByUser(context.Background(), kullanici)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got == nil {
		t.Error("nil dilim döndü")
	}
	if len(got) != 0 {
		t.Errorf("%d konu başlığı döndü", len(got))
	}
}

// TestSubtreeIncludesSelfAndAllDescendants, alt ağacın konu başlığının kendisini
// ve her derinlikteki torunu içerdiğini doğrular.
func TestSubtreeIncludesSelfAndAllDescendants(t *testing.T) {
	r, _ := depo(t)

	a := ekle(t, r, kullanici, "", "A")
	b := ekle(t, r, kullanici, a, "B", a)
	c := ekle(t, r, kullanici, b, "C", a, b)
	ekle(t, r, kullanici, c, "D", a, b, c)

	got, err := r.Subtree(context.Background(), kullanici, a)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, adlar(got), "A", "B", "C", "D")
}

// TestSubtreeExcludesSiblingBranches, kardeş dalların sonuca girmediğini
// doğrular.
func TestSubtreeExcludesSiblingBranches(t *testing.T) {
	r, _ := depo(t)

	yazilim := ekle(t, r, kullanici, "", "Yazılım")
	mimari := ekle(t, r, kullanici, yazilim, "Mimari", yazilim)
	ekle(t, r, kullanici, mimari, "DDD", yazilim, mimari)
	ekle(t, r, kullanici, yazilim, "Go", yazilim)

	got, err := r.Subtree(context.Background(), kullanici, mimari)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, adlar(got), "DDD", "Mimari")
}

// TestSubtreeOfLeafIsItself, yaprak konu başlığının alt ağacının yalnız kendisi
// olduğunu doğrular.
//
// Bu testin işi ata zincirinin konu başlığının KENDİSİNİ taşımadığını korumak:
// sorgu yalnız `path` koşuluyla yazılsaydı yaprak konu başlığı hiç dönmezdi
// (design → karar 1).
func TestSubtreeOfLeafIsItself(t *testing.T) {
	r, _ := depo(t)

	yazilim := ekle(t, r, kullanici, "", "Yazılım")
	ddd := ekle(t, r, kullanici, yazilim, "DDD", yazilim)

	got, err := r.Subtree(context.Background(), kullanici, ddd)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, adlar(got), "DDD")
}

// TestSubtreeOfAnotherAccountIsNotFound, başka hesabın konu başlığının alt
// ağacının sorulamadığını doğrular.
func TestSubtreeOfAnotherAccountIsNotFound(t *testing.T) {
	r, _ := depo(t)

	baskasinin := ekle(t, r, digeri, "", "Onun")
	ekle(t, r, digeri, baskasinin, "Onun Altı", baskasinin)

	_, err := r.Subtree(context.Background(), kullanici, baskasinin)
	wantCode(t, err, "topic.not_found")
}

// TestSubtreeNeverCrossesAccounts, iki hesabın aynı yapıda ağaçları
// varken alt ağaç sonucunun karışmadığını doğrular.
func TestSubtreeNeverCrossesAccounts(t *testing.T) {
	r, _ := depo(t)

	benimKok := ekle(t, r, kullanici, "", "Kök")
	ekle(t, r, kullanici, benimKok, "Benim Alt", benimKok)

	onunKok := ekle(t, r, digeri, "", "Kök")
	ekle(t, r, digeri, onunKok, "Onun Alt", onunKok)

	got, err := r.Subtree(context.Background(), kullanici, benimKok)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, adlar(got), "Benim Alt", "Kök")
}

// TestRenameChangesOnlyTheName, yeniden adlandırmanın yalnız adı
// değiştirdiğini doğrular.
func TestRenameChangesOnlyTheName(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	yazilim := ekle(t, r, kullanici, "", "Yazılım")
	mimari := ekle(t, r, kullanici, yazilim, "Mimari", yazilim)

	if err := r.Rename(ctx, kullanici, mimari, "Yazılım Mimarisi"); err != nil {
		t.Fatalf("adlandırılamadı: %v", err)
	}

	got, err := r.FindByID(ctx, kullanici, mimari)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.Name != "Yazılım Mimarisi" {
		t.Errorf("ad %q", got.Name)
	}
	if got.ParentID != yazilim {
		t.Errorf("üst başlık değişti: %q", got.ParentID)
	}
	wantPath(t, r, kullanici, mimari, "Mimari", yazilim)
}

// TestRenameOfAnotherAccountIsNotFound, başka hesabın konu başlığının
// adlandırılamadığını doğrular.
func TestRenameOfAnotherAccountIsNotFound(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	baskasinin := ekle(t, r, digeri, "", "Onun")

	err := r.Rename(ctx, kullanici, baskasinin, "Ele geçirildi")
	wantCode(t, err, "topic.not_found")

	got, err := r.FindByID(ctx, digeri, baskasinin)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.Name != "Onun" {
		t.Errorf("başka hesabın konu başlığını değişti: %q", got.Name)
	}
}

// TestDeleteRemovesOnlyTheTopic, silmenin yalnız o kaydı sildiğini
// doğrular.
func TestDeleteRemovesOnlyTheTopic(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	yazilim := ekle(t, r, kullanici, "", "Yazılım")
	spor := ekle(t, r, kullanici, "", "Spor")

	if err := r.Delete(ctx, kullanici, yazilim); err != nil {
		t.Fatalf("silinemedi: %v", err)
	}

	if _, err := r.FindByID(ctx, kullanici, yazilim); err == nil {
		t.Error("konu başlığı silinmedi")
	}
	if _, err := r.FindByID(ctx, kullanici, spor); err != nil {
		t.Errorf("başka konu başlığı silindi: %v", err)
	}
}

// TestDeleteOfAnotherAccountIsNotFound, başka hesabın konu başlığının
// silinemediğini doğrular.
func TestDeleteOfAnotherAccountIsNotFound(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	baskasinin := ekle(t, r, digeri, "", "Onun")

	err := r.Delete(ctx, kullanici, baskasinin)
	wantCode(t, err, "topic.not_found")

	if _, err := r.FindByID(ctx, digeri, baskasinin); err != nil {
		t.Errorf("başka hesabın konu başlığını silindi: %v", err)
	}
}

// TestCountChildrenCountsOneLevelOnly, sayımın yalnız doğrudan çocukları
// saydığını doğrular.
//
// Bütün alt ağaç sayılsaydı silme koşulu aynı sonucu verirdi ama sayı
// gereksiz büyük olurdu; bir seviye yeterli.
func TestCountChildrenCountsOneLevelOnly(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	yazilim := ekle(t, r, kullanici, "", "Yazılım")
	mimari := ekle(t, r, kullanici, yazilim, "Mimari", yazilim)
	ekle(t, r, kullanici, mimari, "DDD", yazilim, mimari)
	ekle(t, r, kullanici, yazilim, "Go", yazilim)

	// Yazılım'ın doğrudan iki çocuğu var: Mimari ve Go.
	n, err := r.CountChildren(ctx, kullanici, yazilim)
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if n != 2 {
		t.Errorf("doğrudan çocuk sayısı %d, beklenen 2", n)
	}

	// DDD'nin hiç çocuğu yok.
	ddd, err := r.Subtree(ctx, kullanici, mimari)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	var dddID string
	for _, h := range ddd {
		if h.Name == "DDD" {
			dddID = h.ID
		}
	}
	n, err = r.CountChildren(ctx, kullanici, dddID)
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if n != 0 {
		t.Errorf("yaprak konu başlığının çocuk sayısı %d", n)
	}
}

// TestCountChildrenIgnoresOtherAccounts, sayımın başka hesapların
// konu başlıklarını saymadığını doğrular.
func TestCountChildrenIgnoresOtherAccounts(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	// İki hesap da kök seviyede konu başlığı açıyor: parentId ikisinde de boş.
	ekle(t, r, kullanici, "", "Benim")
	ekle(t, r, digeri, "", "Onun")
	ekle(t, r, digeri, "", "Onun İkincisi")

	n, err := r.CountChildren(ctx, kullanici, "")
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if n != 1 {
		t.Errorf("kök seviye sayısı %d, beklenen 1", n)
	}
}

// TestChainIsStoredAsGivenNotRecomputed, deponun ata zincirini olduğu
// gibi sakladığını doğrular.
//
// Zinciri depo kendisi hesaplamıyor: hesap domain'de (ChildPath) ve
// burada yeniden hesaplanması iki doğruluk kaynağı yaratırdı.
func TestChainIsStoredAsGivenNotRecomputed(t *testing.T) {
	r, _ := depo(t)

	// Bilerek "tutarsız" bir zincir yazıyoruz: depo onu değiştirmemeli.
	id, err := r.Create(context.Background(), domain.Topic{
		UserID:   kullanici,
		ParentID: "p1",
		Name:     "Test",
		Path:     []string{"a", "b", "c"},
	})
	if err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}
	wantPath(t, r, kullanici, id, "Test", "a", "b", "c")
}
