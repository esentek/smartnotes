// Taşıma use case'inin testleri. Bu grubun en kritik testleri
// burada: döngü yasağı ve alt ağaç derinliği.

package command_test

import (
	"context"
	"testing"

	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/domain"
)

// tree, testlerin paylaştığı kurgu.
//
//	Yazılım
//	  Mimari
//	    DDD
//	  Go
//	Spor
type tree struct {
	software, architecture, ddd, golang, spor string
}

func (e *env) setupTree(t *testing.T) tree {
	t.Helper()

	software := e.addTopic(t, user, "", "Yazılım")
	architecture := e.addTopic(t, user, software, "Mimari", software)
	ddd := e.addTopic(t, user, architecture, "DDD", software, architecture)
	golang := e.addTopic(t, user, software, "Go", software)
	spor := e.addTopic(t, user, "", "Spor")

	return tree{software, architecture, ddd, golang, spor}
}

// TestMoveCarriesTheWholeSubtree, taşınan konu başlığının alt ağacıyla birlikte
// gittiğini ve torunların ata zincirlerinin yeniden yazıldığını doğrular.
//
// Bu testin asıl işi ikinci kısım: DDD taşınmadı ama ata zinciri
// değişmek zorunda, çünkü köke giden yolu artık Go'dan geçiyor. Zincir
// güncellenmezse DDD alt ağaç sorgularında yanlış yerde görünür.
func TestMoveCarriesTheWholeSubtree(t *testing.T) {
	e := setup()
	a := e.setupTree(t)

	got, err := e.move.Handle(session(user), &command.MoveTopicRequest{
		ID:       a.architecture,
		ParentID: a.golang,
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.ParentID != a.golang {
		t.Errorf("yanıttaki üst başlık %q, beklenen %q", got.ParentID, a.golang)
	}

	// Taşınan konu başlığı: üstü ve zinciri yeni yere göre.
	architecture := e.topics.rows[a.architecture]
	if architecture.ParentID != a.golang {
		t.Errorf("Mimari'nin üstü %q", architecture.ParentID)
	}
	wantPath(t, "Mimari", architecture.Path, []string{a.software, a.golang})

	// Torun: taşınmadı ama zinciri değişti.
	ddd := e.topics.rows[a.ddd]
	if ddd.ParentID != a.architecture {
		t.Errorf("DDD'nin üstü değişti: %q", ddd.ParentID)
	}
	wantPath(t, "DDD", ddd.Path, []string{a.software, a.golang, a.architecture})
}

// TestMoveToRootClearsTheChain, köke taşımada ata zincirinin boşaldığını
// doğrular.
func TestMoveToRootClearsTheChain(t *testing.T) {
	e := setup()
	a := e.setupTree(t)

	if _, err := e.move.Handle(session(user), &command.MoveTopicRequest{
		ID:       a.architecture,
		ParentID: "",
	}); err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	architecture := e.topics.rows[a.architecture]
	if architecture.ParentID != "" {
		t.Errorf("köke taşınan konu başlığının üstü %q", architecture.ParentID)
	}
	wantPath(t, "Mimari", architecture.Path, []string{})

	// Torunun zinciri de kısalmalı.
	wantPath(t, "DDD", e.topics.rows[a.ddd].Path, []string{a.architecture})
}

// TestMoveDeepSubtreeKeepsInnerOrder, iki kat derin bir alt ağacın
// taşındığında iç sıranın korunduğunu doğrular.
func TestMoveDeepSubtreeKeepsInnerOrder(t *testing.T) {
	e := setup()
	a := e.setupTree(t)

	// DDD'nin altına bir seviye daha: Yazılım/Mimari/DDD/Aggregate
	agg := e.addTopic(t, user, a.ddd, "Aggregate",
		a.software, a.architecture, a.ddd)

	if _, err := e.move.Handle(session(user), &command.MoveTopicRequest{
		ID:       a.architecture,
		ParentID: a.spor,
	}); err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	wantPath(t, "Mimari", e.topics.rows[a.architecture].Path,
		[]string{a.spor})
	wantPath(t, "DDD", e.topics.rows[a.ddd].Path,
		[]string{a.spor, a.architecture})
	wantPath(t, "Aggregate", e.topics.rows[agg].Path,
		[]string{a.spor, a.architecture, a.ddd})
}

// TestMoveIntoItselfIsRejectedAndNothingChanges, konu başlığının kendi altına
// taşınamadığını ve hiçbir kaydın değişmediğini doğrular.
func TestMoveIntoItselfIsRejectedAndNothingChanges(t *testing.T) {
	e := setup()
	a := e.setupTree(t)

	once := e.topics.rows[a.architecture]

	_, err := e.move.Handle(session(user), &command.MoveTopicRequest{
		ID:       a.architecture,
		ParentID: a.architecture,
	})
	wantCode(t, err, "topic.cycle")

	after := e.topics.rows[a.architecture]
	if after.ParentID != once.ParentID {
		t.Errorf("üst başlık değişti: %q -> %q", once.ParentID, after.ParentID)
	}
}

// TestMoveIntoOwnChildIsRejectedAndNothingChanges, doğrudan çocuğun
// altına taşımanın reddedildiğini doğrular.
func TestMoveIntoOwnChildIsRejectedAndNothingChanges(t *testing.T) {
	e := setup()
	a := e.setupTree(t)

	_, err := e.move.Handle(session(user), &command.MoveTopicRequest{
		ID:       a.architecture,
		ParentID: a.ddd,
	})
	wantCode(t, err, "topic.cycle")

	// Hiçbir kayıt yer değiştirmemiş olmalı.
	wantPath(t, "Mimari", e.topics.rows[a.architecture].Path,
		[]string{a.software})
	wantPath(t, "DDD", e.topics.rows[a.ddd].Path,
		[]string{a.software, a.architecture})
}

// TestMoveIntoOwnGrandchildIsRejected, torunun altına taşımanın
// reddedildiğini doğrular.
//
// Ayrı test çünkü kontrol ata zincirinin TAMAMINI taramak zorunda. Yalnız
// hedefin üst başlığıne bakılsaydı bu durum kaçar ve dal ağaçtan kopardı.
func TestMoveIntoOwnGrandchildIsRejected(t *testing.T) {
	e := setup()
	a := e.setupTree(t)

	agg := e.addTopic(t, user, a.ddd, "Aggregate",
		a.software, a.architecture, a.ddd)

	_, err := e.move.Handle(session(user), &command.MoveTopicRequest{
		ID:       a.architecture,
		ParentID: agg,
	})
	wantCode(t, err, "topic.cycle")
}

// TestMoveThatWouldOverflowTheDepthIsRejected, alt ağacı derinlik
// sınırını aşıracak taşımanın reddedildiğini doğrular.
//
// Kurgu: taşınan konu başlığının kendisi sınıra SIĞIYOR ama bir torunu taşıyor.
// Yalnız taşınanın seviyesine bakılsaydı bu taşıma kabul edilirdi.
func TestMoveThatWouldOverflowTheDepthIsRejected(t *testing.T) {
	e := setup()

	// Yirminci seviyeye kadar düz bir zincir.
	path := []string{}
	parent := ""
	var deep string
	for level := 1; level <= domain.MaxDepth; level++ {
		id := e.addTopic(t, user, parent, "s"+string(rune('a'+level-1)), path...)
		path = append(append([]string{}, path...), id)
		parent = id
		if level == domain.MaxDepth-1 {
			deep = id
		}
	}

	// Ayrı bir kökte iki seviyelik alt ağaç: kök + bir çocuk.
	root := e.addTopic(t, user, "", "Taşınacak")
	e.addTopic(t, user, root, "Çocuk", root)

	// derin, on dokuzuncu seviyede. Altına taşınırsa kök yirminci,
	// çocuk yirmi birinci seviyede olur.
	_, err := e.move.Handle(session(user), &command.MoveTopicRequest{
		ID:       root,
		ParentID: deep,
	})
	wantCode(t, err, "topic.depth_exceeded")

	if e.topics.rows[root].ParentID != "" {
		t.Errorf("reddedilen taşımada kayıt değişti")
	}
}

// TestMoveOfASingleTopicToTheLimitIsAllowed, alt ağacı olmayan konu başlığının
// tam sınıra taşınabildiğini doğrular. Derinlik kontrolü fazla sıkı
// olmamalı.
func TestMoveOfASingleTopicToTheLimitIsAllowed(t *testing.T) {
	e := setup()

	path := []string{}
	parent := ""
	var deep string
	for level := 1; level <= domain.MaxDepth-1; level++ {
		id := e.addTopic(t, user, parent, "s"+string(rune('a'+level-1)), path...)
		path = append(append([]string{}, path...), id)
		parent = id
		deep = id
	}

	root := e.addTopic(t, user, "", "Taşınacak")

	if _, err := e.move.Handle(session(user), &command.MoveTopicRequest{
		ID:       root,
		ParentID: deep,
	}); err != nil {
		t.Errorf("tam sınıra taşıma reddedildi: %v", err)
	}
}

// TestMoveToTheSameParentIsANoop, aynı yere taşımanın hiçbir şeyi
// değiştirmediğini ve hata vermediğini doğrular.
func TestMoveToTheSameParentIsANoop(t *testing.T) {
	e := setup()
	a := e.setupTree(t)

	got, err := e.move.Handle(session(user), &command.MoveTopicRequest{
		ID:       a.architecture,
		ParentID: a.software,
	})
	if err != nil {
		t.Fatalf("aynı yere taşıma hata verdi: %v", err)
	}
	if got.ParentID != a.software {
		t.Errorf("üst başlık %q", got.ParentID)
	}
	wantPath(t, "DDD", e.topics.rows[a.ddd].Path,
		[]string{a.software, a.architecture})
}

// TestMoveUnderMissingParentIsRejected, var olmayan hedefin reddedildiğini
// doğrular.
func TestMoveUnderMissingParentIsRejected(t *testing.T) {
	e := setup()
	a := e.setupTree(t)

	_, err := e.move.Handle(session(user), &command.MoveTopicRequest{
		ID:       a.architecture,
		ParentID: "olmayan",
	})
	wantCode(t, err, "topic.parent_not_found")
}

// TestMoveUnderAnotherAccountsTopicIsRejected, başka hesabın konu başlığının
// hedef seçilemediğini doğrular.
//
// Bu sınır olmasaydı bir kullanıcı kendi konu başlığını başkasının ağacına
// sokabilirdi.
func TestMoveUnderAnotherAccountsTopicIsRejected(t *testing.T) {
	e := setup()
	a := e.setupTree(t)

	someoneElses := e.addTopic(t, theOther, "", "Onun Konu başlığını")

	_, err := e.move.Handle(session(user), &command.MoveTopicRequest{
		ID:       a.architecture,
		ParentID: someoneElses,
	})
	wantCode(t, err, "topic.parent_not_found")

	if e.topics.rows[a.architecture].ParentID != a.software {
		t.Errorf("kayıt değişti")
	}
}

// TestMoveOfAnotherAccountsTopicIsRejected, başka hesabın konu başlığının
// taşınamadığını doğrular.
func TestMoveOfAnotherAccountsTopicIsRejected(t *testing.T) {
	e := setup()
	a := e.setupTree(t)

	someoneElses := e.addTopic(t, theOther, "", "Onun Konu başlığını")

	_, err := e.move.Handle(session(user), &command.MoveTopicRequest{
		ID:       someoneElses,
		ParentID: a.software,
	})
	wantCode(t, err, "topic.not_found")

	if e.topics.rows[someoneElses].ParentID != "" {
		t.Errorf("başka hesabın konu başlığını taşındı")
	}
}

// TestMoveWithoutSessionIsRejected, oturumsuz isteğin reddedildiğini
// doğrular.
func TestMoveWithoutSessionIsRejected(t *testing.T) {
	e := setup()
	a := e.setupTree(t)

	_, err := e.move.Handle(context.Background(), &command.MoveTopicRequest{
		ID:       a.architecture,
		ParentID: a.spor,
	})
	wantCode(t, err, "auth.no_session")

	if e.topics.rows[a.architecture].ParentID != a.software {
		t.Errorf("oturumsuz istek kaydı taşıdı")
	}
}

// wantPath, bir konu başlığının ata zincirini doğrular.
func wantPath(t *testing.T, name string, got, want []string) {
	t.Helper()

	if len(got) != len(want) {
		t.Errorf("%s: ata zinciri %v, beklenen %v", name, got, want)
		return
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%s: ata zinciri %v, beklenen %v", name, got, want)
			return
		}
	}
}
