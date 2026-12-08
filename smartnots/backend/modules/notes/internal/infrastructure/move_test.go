// ROL:     DRIVEN ADAPTER
//          Taşımanın gerçek MongoDB'ye karşı testleri. Bu grubun en
//          kritik testleri burada: pipeline'lı güncelleme torunların ata
//          zincirlerini doğru yeniden yazmak zorunda.
// KALIP:   -

package infrastructure_test

import (
	"context"
	"testing"

	"smartnots/modules/notes/internal/domain"
	"smartnots/modules/notes/internal/infrastructure"
)

// mongoAgac, taşıma testlerinin paylaştığı kurgu.
//
//	Yazılım
//	  Mimari
//	    DDD
//	      Aggregate
//	  Go
//	Spor
type mongoAgac struct {
	yazilim, mimari, ddd, agg, golang, spor string
}

func agacKur(t *testing.T, r *infrastructure.TopicRepository) mongoAgac {
	t.Helper()

	yazilim := ekle(t, r, kullanici, "", "Yazılım")
	mimari := ekle(t, r, kullanici, yazilim, "Mimari", yazilim)
	ddd := ekle(t, r, kullanici, mimari, "DDD", yazilim, mimari)
	agg := ekle(t, r, kullanici, ddd, "Aggregate", yazilim, mimari, ddd)
	golang := ekle(t, r, kullanici, yazilim, "Go", yazilim)
	spor := ekle(t, r, kullanici, "", "Spor")

	return mongoAgac{yazilim, mimari, ddd, agg, golang, spor}
}

// tasi, taşımayı domain'in hesapladığı yeni zincirle çağırır.
//
// Yeni zinciri testin kendisi uydurmuyor: gerçek akışta onu use case
// domain.ChildPath ile hesaplıyor ve test aynı yolu izliyor. Uydurulsaydı
// test geçerdi ama gerçek akış bozuk kalabilirdi.
func tasi(
	t *testing.T,
	r *infrastructure.TopicRepository,
	movedID, newParentID string,
) {
	t.Helper()
	ctx := context.Background()

	moved, err := r.FindByID(ctx, kullanici, movedID)
	if err != nil {
		t.Fatalf("taşınacak konu başlığı okunamadı: %v", err)
	}

	var parent *domain.Topic
	if newParentID != "" {
		p, err := r.FindByID(ctx, kullanici, newParentID)
		if err != nil {
			t.Fatalf("hedef konu başlığı okunamadı: %v", err)
		}
		parent = &p
	}

	if err := r.Move(
		ctx, kullanici, moved, newParentID, domain.ChildPath(parent),
	); err != nil {
		t.Fatalf("taşınamadı: %v", err)
	}
}

// TestMoveOneLevelRewritesDescendantChains, bir seviyelik taşımanın
// torunların ata zincirlerini yeniden yazdığını doğrular.
//
// Mimari, Go'nun altına taşınıyor:
//
//	Mimari:     [yazilim]                 -> [yazilim, go]
//	DDD:        [yazilim, mimari]         -> [yazilim, go, mimari]
//	Aggregate:  [yazilim, mimari, ddd]    -> [yazilim, go, mimari, ddd]
//
// DDD ve Aggregate TAŞINMADI ama zincirleri değişmek zorunda, çünkü köke
// giden yolları artık Go'dan geçiyor. Zincir güncellenmezse alt ağaç
// sorgusu onları yanlış yerde gösterir — kullanıcı Go'yu seçtiğinde
// DDD'nin notları listelenmez.
func TestMoveOneLevelRewritesDescendantChains(t *testing.T) {
	r, _ := depo(t)
	a := agacKur(t, r)

	tasi(t, r, a.mimari, a.golang)

	wantPath(t, r, kullanici, a.mimari, "Mimari", a.yazilim, a.golang)
	wantPath(t, r, kullanici, a.ddd, "DDD", a.yazilim, a.golang, a.mimari)
	wantPath(t, r, kullanici, a.agg, "Aggregate",
		a.yazilim, a.golang, a.mimari, a.ddd)

	// Üst başlıkler: yalnız taşınanın üstü değişti.
	got, err := r.FindByID(context.Background(), kullanici, a.mimari)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.ParentID != a.golang {
		t.Errorf("Mimari'nin üstü %q, beklenen %q", got.ParentID, a.golang)
	}

	got, err = r.FindByID(context.Background(), kullanici, a.ddd)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.ParentID != a.mimari {
		t.Errorf("DDD'nin üstü değişti: %q", got.ParentID)
	}
}

// TestMoveToAnotherRootBranch, başka bir kök dalına taşımayı doğrular.
func TestMoveToAnotherRootBranch(t *testing.T) {
	r, _ := depo(t)
	a := agacKur(t, r)

	tasi(t, r, a.mimari, a.spor)

	wantPath(t, r, kullanici, a.mimari, "Mimari", a.spor)
	wantPath(t, r, kullanici, a.ddd, "DDD", a.spor, a.mimari)
	wantPath(t, r, kullanici, a.agg, "Aggregate", a.spor, a.mimari, a.ddd)
}

// TestMoveToRootEmptiesTheChain, köke taşımada zincirlerin kısaldığını
// doğrular.
//
// Taşınanın zinciri BOŞALIYOR, torunlarınki taşınandan başlıyor.
func TestMoveToRootEmptiesTheChain(t *testing.T) {
	r, _ := depo(t)
	a := agacKur(t, r)

	tasi(t, r, a.mimari, "")

	wantPath(t, r, kullanici, a.mimari, "Mimari")
	wantPath(t, r, kullanici, a.ddd, "DDD", a.mimari)
	wantPath(t, r, kullanici, a.agg, "Aggregate", a.mimari, a.ddd)

	got, err := r.FindByID(context.Background(), kullanici, a.mimari)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.ParentID != "" {
		t.Errorf("köke taşınanın üstü %q", got.ParentID)
	}
}

// TestMoveLeafTouchesNothingElse, yaprak konu başlığının taşınmasının başka
// kayda dokunmadığını doğrular.
func TestMoveLeafTouchesNothingElse(t *testing.T) {
	r, _ := depo(t)
	a := agacKur(t, r)

	tasi(t, r, a.agg, a.spor)

	wantPath(t, r, kullanici, a.agg, "Aggregate", a.spor)

	// Geri kalan ağaç yerinde.
	wantPath(t, r, kullanici, a.mimari, "Mimari", a.yazilim)
	wantPath(t, r, kullanici, a.ddd, "DDD", a.yazilim, a.mimari)
	wantPath(t, r, kullanici, a.golang, "Go", a.yazilim)
}

// TestSubtreeIsCorrectAfterMove, taşımadan sonra alt ağaç sorgusunun
// doğru çalıştığını doğrular.
//
// Bu testin işi iki parçayı birlikte sınamak: zincirler yeniden yazıldı
// mı VE yazılan zincirler sorguyla uyumlu mu. Zincir yanlış biçimde
// yazılsaydı (örneğin taşınanın kimliği eksik kalsaydı) tek tek alan
// kontrolleri geçebilir ama sorgu yine de yanlış sonuç verirdi.
func TestSubtreeIsCorrectAfterMove(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()
	a := agacKur(t, r)

	tasi(t, r, a.mimari, a.golang)

	// Go'nun alt ağacı artık taşınan dalın tamamını içeriyor.
	got, err := r.Subtree(ctx, kullanici, a.golang)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, adlar(got), "Aggregate", "DDD", "Go", "Mimari")

	// Yazılım'ın alt ağacı hâlâ hepsini içeriyor — taşıma onun içinde
	// kaldı.
	got, err = r.Subtree(ctx, kullanici, a.yazilim)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, adlar(got), "Aggregate", "DDD", "Go", "Mimari", "Yazılım")

	// Mimari'nin alt ağacı değişmedi.
	got, err = r.Subtree(ctx, kullanici, a.mimari)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, adlar(got), "Aggregate", "DDD", "Mimari")
}

// TestSubtreeAfterMoveToRoot, köke taşımadan sonra alt ağaç sorgusunu
// doğrular.
func TestSubtreeAfterMoveToRoot(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()
	a := agacKur(t, r)

	tasi(t, r, a.mimari, "")

	// Yazılım'ın altında artık yalnız Go var.
	got, err := r.Subtree(ctx, kullanici, a.yazilim)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, adlar(got), "Go", "Yazılım")

	// Mimari dalı eksiksiz duruyor.
	got, err = r.Subtree(ctx, kullanici, a.mimari)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, adlar(got), "Aggregate", "DDD", "Mimari")
}

// TestTwoConsecutiveMovesStayConsistent, üst üste iki taşımanın
// zincirleri bozmadığını doğrular.
//
// Pipeline her seferinde kaydın O ANKİ zincirinden hesap yaptığı için
// ikinci taşıma birincinin sonucunu girdi alıyor. Hesap yanlışsa hata
// ikinci taşımada birikip görünür hâle geliyor.
func TestTwoConsecutiveMovesStayConsistent(t *testing.T) {
	r, _ := depo(t)
	a := agacKur(t, r)

	tasi(t, r, a.mimari, a.golang)
	tasi(t, r, a.mimari, a.spor)

	wantPath(t, r, kullanici, a.mimari, "Mimari", a.spor)
	wantPath(t, r, kullanici, a.ddd, "DDD", a.spor, a.mimari)
	wantPath(t, r, kullanici, a.agg, "Aggregate", a.spor, a.mimari, a.ddd)
}

// TestMoveNeverTouchesAnotherAccount, taşımanın başka hesabın
// kayıtlarına dokunmadığını doğrular.
//
// Kurgu kasten tuzaklı: diğer hesabın bir konu başlığını, taşınan konu başlığının
// kimliğini ata zincirinde taşıyor. Taşıma filtresinde `userId`
// olmasaydı pipeline o kaydı da güncellerdi.
func TestMoveNeverTouchesAnotherAccount(t *testing.T) {
	r, _ := depo(t)
	a := agacKur(t, r)

	// Diğer hesapta, zincirinde a.mimari geçen bir kayıt.
	tuzak := ekle(t, r, digeri, a.mimari, "Tuzak", a.yazilim, a.mimari)

	tasi(t, r, a.mimari, a.spor)

	wantPathFor(t, r, digeri, tuzak, "Tuzak", a.yazilim, a.mimari)
}

// TestMoveOfAnotherAccountIsNotFound, başka hesabın konu başlığının
// taşınamadığını doğrular.
func TestMoveOfAnotherAccountIsNotFound(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	baskasinin := ekle(t, r, digeri, "", "Onun")
	hedef := ekle(t, r, kullanici, "", "Benim")

	moved, err := r.FindByID(ctx, digeri, baskasinin)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}

	// Kullanıcı kimliği olarak KENDİMİZİ veriyoruz: başkasının kaydını
	// taşımaya çalışıyoruz.
	err = r.Move(ctx, kullanici, moved, hedef, []string{hedef})
	wantCode(t, err, "topic.not_found")

	// Kayıt yerinde kalmış olmalı.
	wantPathFor(t, r, digeri, baskasinin, "Onun")
}

// wantPathFor, wantPath'in belirli bir kullanıcı için çalışan hâli.
func wantPathFor(
	t *testing.T,
	r *infrastructure.TopicRepository,
	userID, id, ad string,
	want ...string,
) {
	t.Helper()

	got, err := r.FindByID(context.Background(), userID, id)
	if err != nil {
		t.Fatalf("%s okunamadı: %v", ad, err)
	}
	if len(got.Path) != len(want) {
		t.Errorf("%s: ata zinciri %v, beklenen %v", ad, got.Path, want)
		return
	}
	for i := range want {
		if got.Path[i] != want[i] {
			t.Errorf("%s: ata zinciri %v, beklenen %v", ad, got.Path, want)
			return
		}
	}
}
