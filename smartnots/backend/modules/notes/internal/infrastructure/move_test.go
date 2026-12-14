// Taşımanın gerçek MongoDB'ye karşı testleri. Bu grubun en
// kritik testleri burada: pipeline'lı güncelleme torunların ata
// zincirlerini doğru yeniden yazmak zorunda.

package infrastructure_test

import (
	"context"
	"testing"

	"smartnots/modules/notes/internal/domain"
	"smartnots/modules/notes/internal/infrastructure"
)

// mongoTree, taşıma testlerinin paylaştığı kurgu.
//
//	Yazılım
//	  Mimari
//	    DDD
//	      Aggregate
//	  Go
//	Spor
type mongoTree struct {
	software, architecture, ddd, agg, golang, spor string
}

func setupTree(t *testing.T, r *infrastructure.TopicRepository) mongoTree {
	t.Helper()

	software := add(t, r, user, "", "Yazılım")
	architecture := add(t, r, user, software, "Mimari", software)
	ddd := add(t, r, user, architecture, "DDD", software, architecture)
	agg := add(t, r, user, ddd, "Aggregate", software, architecture, ddd)
	golang := add(t, r, user, software, "Go", software)
	spor := add(t, r, user, "", "Spor")

	return mongoTree{software, architecture, ddd, agg, golang, spor}
}

// move, taşımayı domain'in hesapladığı yeni zincirle çağırır.
//
// Yeni zinciri testin kendisi uydurmuyor: gerçek akışta onu use case
// domain.ChildPath ile hesaplıyor ve test aynı yolu izliyor. Uydurulsaydı
// test geçerdi ama gerçek akış bozuk kalabilirdi.
func move(
	t *testing.T,
	r *infrastructure.TopicRepository,
	movedID, newParentID string,
) {
	t.Helper()
	ctx := context.Background()

	moved, err := r.FindByID(ctx, user, movedID)
	if err != nil {
		t.Fatalf("taşınacak konu başlığı okunamadı: %v", err)
	}

	var parent *domain.Topic
	if newParentID != "" {
		p, err := r.FindByID(ctx, user, newParentID)
		if err != nil {
			t.Fatalf("hedef konu başlığı okunamadı: %v", err)
		}
		parent = &p
	}

	if err := r.Move(
		ctx, user, moved, newParentID, domain.ChildPath(parent),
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
	r, _ := store(t)
	a := setupTree(t, r)

	move(t, r, a.architecture, a.golang)

	wantPath(t, r, user, a.architecture, "Mimari", a.software, a.golang)
	wantPath(t, r, user, a.ddd, "DDD", a.software, a.golang, a.architecture)
	wantPath(t, r, user, a.agg, "Aggregate",
		a.software, a.golang, a.architecture, a.ddd)

	// Üst başlıkler: yalnız taşınanın üstü değişti.
	got, err := r.FindByID(context.Background(), user, a.architecture)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.ParentID != a.golang {
		t.Errorf("Mimari'nin üstü %q, beklenen %q", got.ParentID, a.golang)
	}

	got, err = r.FindByID(context.Background(), user, a.ddd)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.ParentID != a.architecture {
		t.Errorf("DDD'nin üstü değişti: %q", got.ParentID)
	}
}

// TestMoveToAnotherRootBranch, başka bir kök dalına taşımayı doğrular.
func TestMoveToAnotherRootBranch(t *testing.T) {
	r, _ := store(t)
	a := setupTree(t, r)

	move(t, r, a.architecture, a.spor)

	wantPath(t, r, user, a.architecture, "Mimari", a.spor)
	wantPath(t, r, user, a.ddd, "DDD", a.spor, a.architecture)
	wantPath(t, r, user, a.agg, "Aggregate", a.spor, a.architecture, a.ddd)
}

// TestMoveToRootEmptiesTheChain, köke taşımada zincirlerin kısaldığını
// doğrular.
//
// Taşınanın zinciri BOŞALIYOR, torunlarınki taşınandan başlıyor.
func TestMoveToRootEmptiesTheChain(t *testing.T) {
	r, _ := store(t)
	a := setupTree(t, r)

	move(t, r, a.architecture, "")

	wantPath(t, r, user, a.architecture, "Mimari")
	wantPath(t, r, user, a.ddd, "DDD", a.architecture)
	wantPath(t, r, user, a.agg, "Aggregate", a.architecture, a.ddd)

	got, err := r.FindByID(context.Background(), user, a.architecture)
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
	r, _ := store(t)
	a := setupTree(t, r)

	move(t, r, a.agg, a.spor)

	wantPath(t, r, user, a.agg, "Aggregate", a.spor)

	// Geri kalan ağaç yerinde.
	wantPath(t, r, user, a.architecture, "Mimari", a.software)
	wantPath(t, r, user, a.ddd, "DDD", a.software, a.architecture)
	wantPath(t, r, user, a.golang, "Go", a.software)
}

// TestSubtreeIsCorrectAfterMove, taşımadan sonra alt ağaç sorgusunun
// doğru çalıştığını doğrular.
//
// Bu testin işi iki parçayı birlikte sınamak: zincirler yeniden yazıldı
// mı VE yazılan zincirler sorguyla uyumlu mu. Zincir yanlış biçimde
// yazılsaydı (örneğin taşınanın kimliği eksik kalsaydı) tek tek alan
// kontrolleri geçebilir ama sorgu yine de yanlış sonuç verirdi.
func TestSubtreeIsCorrectAfterMove(t *testing.T) {
	r, _ := store(t)
	ctx := context.Background()
	a := setupTree(t, r)

	move(t, r, a.architecture, a.golang)

	// Go'nun alt ağacı artık taşınan dalın tamamını içeriyor.
	got, err := r.Subtree(ctx, user, a.golang)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, names(got), "Aggregate", "DDD", "Go", "Mimari")

	// Yazılım'ın alt ağacı hâlâ hepsini içeriyor — taşıma onun içinde
	// kaldı.
	got, err = r.Subtree(ctx, user, a.software)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, names(got), "Aggregate", "DDD", "Go", "Mimari", "Yazılım")

	// Mimari'nin alt ağacı değişmedi.
	got, err = r.Subtree(ctx, user, a.architecture)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, names(got), "Aggregate", "DDD", "Mimari")
}

// TestSubtreeAfterMoveToRoot, köke taşımadan sonra alt ağaç sorgusunu
// doğrular.
func TestSubtreeAfterMoveToRoot(t *testing.T) {
	r, _ := store(t)
	ctx := context.Background()
	a := setupTree(t, r)

	move(t, r, a.architecture, "")

	// Yazılım'ın altında artık yalnız Go var.
	got, err := r.Subtree(ctx, user, a.software)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, names(got), "Go", "Yazılım")

	// Mimari dalı eksiksiz duruyor.
	got, err = r.Subtree(ctx, user, a.architecture)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	wantNames(t, names(got), "Aggregate", "DDD", "Mimari")
}

// TestTwoConsecutiveMovesStayConsistent, üst üste iki taşımanın
// zincirleri bozmadığını doğrular.
//
// Pipeline her seferinde kaydın O ANKİ zincirinden hesap yaptığı için
// ikinci taşıma birincinin sonucunu girdi alıyor. Hesap yanlışsa hata
// ikinci taşımada birikip görünür hâle geliyor.
func TestTwoConsecutiveMovesStayConsistent(t *testing.T) {
	r, _ := store(t)
	a := setupTree(t, r)

	move(t, r, a.architecture, a.golang)
	move(t, r, a.architecture, a.spor)

	wantPath(t, r, user, a.architecture, "Mimari", a.spor)
	wantPath(t, r, user, a.ddd, "DDD", a.spor, a.architecture)
	wantPath(t, r, user, a.agg, "Aggregate", a.spor, a.architecture, a.ddd)
}

// TestMoveNeverTouchesAnotherAccount, taşımanın başka hesabın
// kayıtlarına dokunmadığını doğrular.
//
// Kurgu kasten tuzaklı: diğer hesabın bir konu başlığını, taşınan konu başlığının
// kimliğini ata zincirinde taşıyor. Taşıma filtresinde `userId`
// olmasaydı pipeline o kaydı da güncellerdi.
func TestMoveNeverTouchesAnotherAccount(t *testing.T) {
	r, _ := store(t)
	a := setupTree(t, r)

	// Diğer hesapta, zincirinde a.mimari geçen bir kayıt.
	trap := add(t, r, theOther, a.architecture, "Tuzak", a.software, a.architecture)

	move(t, r, a.architecture, a.spor)

	wantPathFor(t, r, theOther, trap, "Tuzak", a.software, a.architecture)
}

// TestMoveOfAnotherAccountIsNotFound, başka hesabın konu başlığının
// taşınamadığını doğrular.
func TestMoveOfAnotherAccountIsNotFound(t *testing.T) {
	r, _ := store(t)
	ctx := context.Background()

	someoneElses := add(t, r, theOther, "", "Onun")
	target := add(t, r, user, "", "Benim")

	moved, err := r.FindByID(ctx, theOther, someoneElses)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}

	// Kullanıcı kimliği olarak KENDİMİZİ veriyoruz: başkasının kaydını
	// taşımaya çalışıyoruz.
	err = r.Move(ctx, user, moved, target, []string{target})
	wantCode(t, err, "topic.not_found")

	// Kayıt yerinde kalmış olmalı.
	wantPathFor(t, r, theOther, someoneElses, "Onun")
}

// wantPathFor, wantPath'in belirli bir kullanıcı için çalışan hâli.
func wantPathFor(
	t *testing.T,
	r *infrastructure.TopicRepository,
	userID, id, name string,
	want ...string,
) {
	t.Helper()

	got, err := r.FindByID(context.Background(), userID, id)
	if err != nil {
		t.Fatalf("%s okunamadı: %v", name, err)
	}
	if len(got.Path) != len(want) {
		t.Errorf("%s: ata zinciri %v, beklenen %v", name, got.Path, want)
		return
	}
	for i := range want {
		if got.Path[i] != want[i] {
			t.Errorf("%s: ata zinciri %v, beklenen %v", name, got.Path, want)
			return
		}
	}
}
