// Taşıma use case'inin testleri. Bu grubun en kritik testleri
// burada: döngü yasağı ve alt ağaç derinliği.

package command_test

import (
	"context"
	"testing"

	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/domain"
)

// agac, testlerin paylaştığı kurgu.
//
//	Yazılım
//	  Mimari
//	    DDD
//	  Go
//	Spor
type tree struct {
	yazilim, mimari, ddd, golang, spor string
}

func (e *ortam) setupTree(t *testing.T) tree {
	t.Helper()

	yazilim := e.addTopic(t, kullanici, "", "Yazılım")
	mimari := e.addTopic(t, kullanici, yazilim, "Mimari", yazilim)
	ddd := e.addTopic(t, kullanici, mimari, "DDD", yazilim, mimari)
	golang := e.addTopic(t, kullanici, yazilim, "Go", yazilim)
	spor := e.addTopic(t, kullanici, "", "Spor")

	return tree{yazilim, mimari, ddd, golang, spor}
}

// TestMoveCarriesTheWholeSubtree, taşınan konu başlığının alt ağacıyla birlikte
// gittiğini ve torunların ata zincirlerinin yeniden yazıldığını doğrular.
//
// Bu testin asıl işi ikinci kısım: DDD taşınmadı ama ata zinciri
// değişmek zorunda, çünkü köke giden yolu artık Go'dan geçiyor. Zincir
// güncellenmezse DDD alt ağaç sorgularında yanlış yerde görünür.
func TestMoveCarriesTheWholeSubtree(t *testing.T) {
	e := kur()
	a := e.setupTree(t)

	got, err := e.move.Handle(oturum(kullanici), &command.MoveTopicRequest{
		ID:       a.mimari,
		ParentID: a.golang,
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.ParentID != a.golang {
		t.Errorf("yanıttaki üst başlık %q, beklenen %q", got.ParentID, a.golang)
	}

	// Taşınan konu başlığı: üstü ve zinciri yeni yere göre.
	mimari := e.topics.rows[a.mimari]
	if mimari.ParentID != a.golang {
		t.Errorf("Mimari'nin üstü %q", mimari.ParentID)
	}
	wantPath(t, "Mimari", mimari.Path, []string{a.yazilim, a.golang})

	// Torun: taşınmadı ama zinciri değişti.
	ddd := e.topics.rows[a.ddd]
	if ddd.ParentID != a.mimari {
		t.Errorf("DDD'nin üstü değişti: %q", ddd.ParentID)
	}
	wantPath(t, "DDD", ddd.Path, []string{a.yazilim, a.golang, a.mimari})
}

// TestMoveToRootClearsTheChain, köke taşımada ata zincirinin boşaldığını
// doğrular.
func TestMoveToRootClearsTheChain(t *testing.T) {
	e := kur()
	a := e.setupTree(t)

	if _, err := e.move.Handle(oturum(kullanici), &command.MoveTopicRequest{
		ID:       a.mimari,
		ParentID: "",
	}); err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	mimari := e.topics.rows[a.mimari]
	if mimari.ParentID != "" {
		t.Errorf("köke taşınan konu başlığının üstü %q", mimari.ParentID)
	}
	wantPath(t, "Mimari", mimari.Path, []string{})

	// Torunun zinciri de kısalmalı.
	wantPath(t, "DDD", e.topics.rows[a.ddd].Path, []string{a.mimari})
}

// TestMoveDeepSubtreeKeepsInnerOrder, iki kat derin bir alt ağacın
// taşındığında iç sıranın korunduğunu doğrular.
func TestMoveDeepSubtreeKeepsInnerOrder(t *testing.T) {
	e := kur()
	a := e.setupTree(t)

	// DDD'nin altına bir seviye daha: Yazılım/Mimari/DDD/Aggregate
	agg := e.addTopic(t, kullanici, a.ddd, "Aggregate",
		a.yazilim, a.mimari, a.ddd)

	if _, err := e.move.Handle(oturum(kullanici), &command.MoveTopicRequest{
		ID:       a.mimari,
		ParentID: a.spor,
	}); err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	wantPath(t, "Mimari", e.topics.rows[a.mimari].Path,
		[]string{a.spor})
	wantPath(t, "DDD", e.topics.rows[a.ddd].Path,
		[]string{a.spor, a.mimari})
	wantPath(t, "Aggregate", e.topics.rows[agg].Path,
		[]string{a.spor, a.mimari, a.ddd})
}

// TestMoveIntoItselfIsRejectedAndNothingChanges, konu başlığının kendi altına
// taşınamadığını ve hiçbir kaydın değişmediğini doğrular.
func TestMoveIntoItselfIsRejectedAndNothingChanges(t *testing.T) {
	e := kur()
	a := e.setupTree(t)

	once := e.topics.rows[a.mimari]

	_, err := e.move.Handle(oturum(kullanici), &command.MoveTopicRequest{
		ID:       a.mimari,
		ParentID: a.mimari,
	})
	wantCode(t, err, "topic.cycle")

	sonra := e.topics.rows[a.mimari]
	if sonra.ParentID != once.ParentID {
		t.Errorf("üst başlık değişti: %q -> %q", once.ParentID, sonra.ParentID)
	}
}

// TestMoveIntoOwnChildIsRejectedAndNothingChanges, doğrudan çocuğun
// altına taşımanın reddedildiğini doğrular.
func TestMoveIntoOwnChildIsRejectedAndNothingChanges(t *testing.T) {
	e := kur()
	a := e.setupTree(t)

	_, err := e.move.Handle(oturum(kullanici), &command.MoveTopicRequest{
		ID:       a.mimari,
		ParentID: a.ddd,
	})
	wantCode(t, err, "topic.cycle")

	// Hiçbir kayıt yer değiştirmemiş olmalı.
	wantPath(t, "Mimari", e.topics.rows[a.mimari].Path,
		[]string{a.yazilim})
	wantPath(t, "DDD", e.topics.rows[a.ddd].Path,
		[]string{a.yazilim, a.mimari})
}

// TestMoveIntoOwnGrandchildIsRejected, torunun altına taşımanın
// reddedildiğini doğrular.
//
// Ayrı test çünkü kontrol ata zincirinin TAMAMINI taramak zorunda. Yalnız
// hedefin üst başlığıne bakılsaydı bu durum kaçar ve dal ağaçtan kopardı.
func TestMoveIntoOwnGrandchildIsRejected(t *testing.T) {
	e := kur()
	a := e.setupTree(t)

	agg := e.addTopic(t, kullanici, a.ddd, "Aggregate",
		a.yazilim, a.mimari, a.ddd)

	_, err := e.move.Handle(oturum(kullanici), &command.MoveTopicRequest{
		ID:       a.mimari,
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
	e := kur()

	// Yirminci seviyeye kadar düz bir zincir.
	path := []string{}
	parent := ""
	var derin string
	for level := 1; level <= domain.MaxDepth; level++ {
		id := e.addTopic(t, kullanici, parent, "s"+string(rune('a'+level-1)), path...)
		path = append(append([]string{}, path...), id)
		parent = id
		if level == domain.MaxDepth-1 {
			derin = id
		}
	}

	// Ayrı bir kökte iki seviyelik alt ağaç: kök + bir çocuk.
	root := e.addTopic(t, kullanici, "", "Taşınacak")
	e.addTopic(t, kullanici, root, "Çocuk", root)

	// derin, on dokuzuncu seviyede. Altına taşınırsa kök yirminci,
	// çocuk yirmi birinci seviyede olur.
	_, err := e.move.Handle(oturum(kullanici), &command.MoveTopicRequest{
		ID:       root,
		ParentID: derin,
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
	e := kur()

	path := []string{}
	parent := ""
	var derin string
	for level := 1; level <= domain.MaxDepth-1; level++ {
		id := e.addTopic(t, kullanici, parent, "s"+string(rune('a'+level-1)), path...)
		path = append(append([]string{}, path...), id)
		parent = id
		derin = id
	}

	root := e.addTopic(t, kullanici, "", "Taşınacak")

	if _, err := e.move.Handle(oturum(kullanici), &command.MoveTopicRequest{
		ID:       root,
		ParentID: derin,
	}); err != nil {
		t.Errorf("tam sınıra taşıma reddedildi: %v", err)
	}
}

// TestMoveToTheSameParentIsANoop, aynı yere taşımanın hiçbir şeyi
// değiştirmediğini ve hata vermediğini doğrular.
func TestMoveToTheSameParentIsANoop(t *testing.T) {
	e := kur()
	a := e.setupTree(t)

	got, err := e.move.Handle(oturum(kullanici), &command.MoveTopicRequest{
		ID:       a.mimari,
		ParentID: a.yazilim,
	})
	if err != nil {
		t.Fatalf("aynı yere taşıma hata verdi: %v", err)
	}
	if got.ParentID != a.yazilim {
		t.Errorf("üst başlık %q", got.ParentID)
	}
	wantPath(t, "DDD", e.topics.rows[a.ddd].Path,
		[]string{a.yazilim, a.mimari})
}

// TestMoveUnderMissingParentIsRejected, var olmayan hedefin reddedildiğini
// doğrular.
func TestMoveUnderMissingParentIsRejected(t *testing.T) {
	e := kur()
	a := e.setupTree(t)

	_, err := e.move.Handle(oturum(kullanici), &command.MoveTopicRequest{
		ID:       a.mimari,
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
	e := kur()
	a := e.setupTree(t)

	baskasinin := e.addTopic(t, digeri, "", "Onun Konu başlığını")

	_, err := e.move.Handle(oturum(kullanici), &command.MoveTopicRequest{
		ID:       a.mimari,
		ParentID: baskasinin,
	})
	wantCode(t, err, "topic.parent_not_found")

	if e.topics.rows[a.mimari].ParentID != a.yazilim {
		t.Errorf("kayıt değişti")
	}
}

// TestMoveOfAnotherAccountsTopicIsRejected, başka hesabın konu başlığının
// taşınamadığını doğrular.
func TestMoveOfAnotherAccountsTopicIsRejected(t *testing.T) {
	e := kur()
	a := e.setupTree(t)

	baskasinin := e.addTopic(t, digeri, "", "Onun Konu başlığını")

	_, err := e.move.Handle(oturum(kullanici), &command.MoveTopicRequest{
		ID:       baskasinin,
		ParentID: a.yazilim,
	})
	wantCode(t, err, "topic.not_found")

	if e.topics.rows[baskasinin].ParentID != "" {
		t.Errorf("başka hesabın konu başlığını taşındı")
	}
}

// TestMoveWithoutSessionIsRejected, oturumsuz isteğin reddedildiğini
// doğrular.
func TestMoveWithoutSessionIsRejected(t *testing.T) {
	e := kur()
	a := e.setupTree(t)

	_, err := e.move.Handle(context.Background(), &command.MoveTopicRequest{
		ID:       a.mimari,
		ParentID: a.spor,
	})
	wantCode(t, err, "auth.no_session")

	if e.topics.rows[a.mimari].ParentID != a.yazilim {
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
