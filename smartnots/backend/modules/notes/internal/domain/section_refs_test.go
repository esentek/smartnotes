// ROL:     DOMAIN
//          Bölüm referanslarının sayılması ve sökülmesinin testleri.
//          Saf fonksiyonlar; veritabanı, context ve ağ yok.
// KALIP:   -

package domain_test

import (
	"strings"
	"testing"

	"smartnots/modules/notes/internal/domain"
)

const (
	hedef = "0123456789abcdef01234567"
	oteki = "ffffffffffffffffffffffff"
)

// refMetin, bölüm referansı taşıyan bir metin düğümü.
func refMetin(s, sectionID string, ek ...domain.Mark) domain.Node {
	marks := []domain.Mark{{
		Type:  "sectionRef",
		Attrs: domain.MarkAttrs{SectionID: sectionID},
	}}
	marks = append(marks, ek...)
	return domain.Node{Type: "text", Text: s, Marks: marks}
}

func duzMetin(s string) domain.Node {
	return domain.Node{Type: "text", Text: s}
}

func par(cocuk ...domain.Node) domain.Node {
	return domain.Node{Type: "paragraph", Content: cocuk}
}

func bel(cocuk ...domain.Node) domain.Document {
	return domain.Document{Type: "doc", Content: cocuk}
}

// --- Sayma ---

func TestCountsASingleReference(t *testing.T) {
	d := bel(par(duzMetin("bak "), refMetin("bir önceki bölümde", hedef)))

	if n := domain.CountSectionRefs(d, hedef); n != 1 {
		t.Fatalf("%d sayıldı, 1 beklenirdi", n)
	}
}

func TestAdjacentNodesCountAsOneReference(t *testing.T) {
	// Bir referans birden çok metin düğümüne yayılabiliyor: ortasındaki
	// kalın kelime ayrı bir düğüm oluyor. Kullanıcı ekranda BİR bağ
	// görüyor; "3 bağ" demek yanıltıcı olurdu.
	d := bel(par(
		refMetin("domain ", hedef),
		refMetin("problem", hedef, domain.Mark{Type: "bold"}),
		refMetin(" örgüsü", hedef),
	))

	if n := domain.CountSectionRefs(d, hedef); n != 1 {
		t.Fatalf("%d sayıldı, 1 beklenirdi", n)
	}
}

func TestSeparateParagraphsCountSeparately(t *testing.T) {
	// İki ayrı paragraftaki aynı referans iki ayrı YERDİR.
	d := bel(
		par(refMetin("birinci", hedef)),
		par(refMetin("ikinci", hedef)),
	)

	if n := domain.CountSectionRefs(d, hedef); n != 2 {
		t.Fatalf("%d sayıldı, 2 beklenirdi", n)
	}
}

func TestOtherSectionsAreNotCounted(t *testing.T) {
	d := bel(par(refMetin("başka bölüme", oteki)))

	if n := domain.CountSectionRefs(d, hedef); n != 0 {
		t.Fatalf("%d sayıldı, 0 beklenirdi", n)
	}
}

func TestEmptySectionIDCountsNothing(t *testing.T) {
	// Boş kimlik "birinci sayfa" demek ve birinci sayfaya referans
	// verilmiyor; boş kimlikle sayma bütün referansları yakalardı.
	d := bel(par(refMetin("bir şey", hedef)))

	if n := domain.CountSectionRefs(d, ""); n != 0 {
		t.Fatalf("%d sayıldı, 0 beklenirdi", n)
	}
}

func TestCountsInsideNestedBlocks(t *testing.T) {
	// Referans alıntının ya da liste maddesinin içinde de olabilir.
	d := bel(domain.Node{
		Type:    "blockquote",
		Content: []domain.Node{par(refMetin("alıntıda", hedef))},
	})

	if n := domain.CountSectionRefs(d, hedef); n != 1 {
		t.Fatalf("%d sayıldı, 1 beklenirdi", n)
	}
}

func TestEmptyDocumentCountsZero(t *testing.T) {
	if n := domain.CountSectionRefs(domain.EmptyDocument(), hedef); n != 0 {
		t.Fatalf("%d sayıldı", n)
	}
	if n := domain.CountSectionRefs(domain.Document{}, hedef); n != 0 {
		t.Fatalf("%d sayıldı", n)
	}
}

// --- Sökme ---

func TestStripRemovesTheMarkAndKeepsTheText(t *testing.T) {
	d := bel(par(duzMetin("bak "), refMetin("bir önceki bölümde", hedef)))

	temiz, degisti := domain.StripSectionRefs(d, hedef)
	if !degisti {
		t.Fatal("değişmedi denildi")
	}

	// METİN YERİNDE: sökülen şey yalnız işaret.
	metin := strings.TrimSpace(domain.PlainText(temiz))
	if metin != "bak bir önceki bölümde" {
		t.Fatalf("metin bozuldu: %q", metin)
	}
	if n := domain.CountSectionRefs(temiz, hedef); n != 0 {
		t.Fatalf("%d referans kaldı", n)
	}
}

func TestStripKeepsOtherMarks(t *testing.T) {
	// Kalın kelime kalın kalmalı: yalnız referans işareti sökülüyor.
	d := bel(par(refMetin("kalın söz", hedef, domain.Mark{Type: "bold"})))

	temiz, _ := domain.StripSectionRefs(d, hedef)

	marks := temiz.Content[0].Content[0].Marks
	if len(marks) != 1 || marks[0].Type != "bold" {
		t.Fatalf("işaretler bozuldu: %+v", marks)
	}
}

func TestStripKeepsOtherSectionsReferences(t *testing.T) {
	// Bir bölümü silmek BÜTÜN referansları götürmemeli.
	d := bel(par(
		refMetin("silinene", hedef),
		duzMetin(" ve "),
		refMetin("duranına", oteki),
	))

	temiz, degisti := domain.StripSectionRefs(d, hedef)
	if !degisti {
		t.Fatal("değişmedi denildi")
	}
	if n := domain.CountSectionRefs(temiz, hedef); n != 0 {
		t.Fatalf("hedef referans kaldı: %d", n)
	}
	if n := domain.CountSectionRefs(temiz, oteki); n != 1 {
		t.Fatalf("başka bölümün referansı gitti: %d", n)
	}
}

func TestStripOnDocumentWithoutRefsChangesNothing(t *testing.T) {
	d := bel(par(duzMetin("düz metin")))

	temiz, degisti := domain.StripSectionRefs(d, hedef)
	if degisti {
		t.Fatal("değişmediği hâlde değişti denildi")
	}
	if strings.TrimSpace(domain.PlainText(temiz)) != "düz metin" {
		t.Fatalf("metin bozuldu: %q", domain.PlainText(temiz))
	}
}

func TestStripLeavesNoEmptyMarkSlice(t *testing.T) {
	// İşaretsiz kalan metin düğümü `marks` alanını HİÇ taşımamalı,
	// yoksa kayıtta boş dizi birikiyor.
	d := bel(par(refMetin("tek işaret", hedef)))

	temiz, _ := domain.StripSectionRefs(d, hedef)

	if temiz.Content[0].Content[0].Marks != nil {
		t.Fatalf("boş işaret dilimi kaldı: %+v",
			temiz.Content[0].Content[0].Marks)
	}
}

func TestStripWorksInsideNestedBlocks(t *testing.T) {
	d := bel(domain.Node{
		Type:    "blockquote",
		Content: []domain.Node{par(refMetin("alıntıda", hedef))},
	})

	temiz, degisti := domain.StripSectionRefs(d, hedef)
	if !degisti {
		t.Fatal("değişmedi denildi")
	}
	if n := domain.CountSectionRefs(temiz, hedef); n != 0 {
		t.Fatalf("%d referans kaldı", n)
	}
}

func TestStrippedDocumentStillPassesTheWhitelist(t *testing.T) {
	// Sökme belgeyi bozmamalı: sonuç yine sunucunun beyaz listesinden
	// geçmeli.
	d := bel(par(refMetin("söz", hedef, domain.Mark{Type: "italic"})))

	temiz, _ := domain.StripSectionRefs(d, hedef)

	if _, err := domain.ValidateDocument(temiz); err != nil {
		t.Fatalf("temizlenen belge beyaz listeden geçmedi: %v", err)
	}
}
