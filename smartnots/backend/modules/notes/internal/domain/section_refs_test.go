// Bölüm referanslarının sayılması ve sökülmesinin testleri.
// Saf fonksiyonlar; veritabanı, context ve ağ yok.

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
func refText(s, sectionID string, ek ...domain.Mark) domain.Node {
	marks := []domain.Mark{{
		Type:  "sectionRef",
		Attrs: domain.MarkAttrs{SectionID: sectionID},
	}}
	marks = append(marks, ek...)
	return domain.Node{Type: "text", Text: s, Marks: marks}
}

func plainText(s string) domain.Node {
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
	d := bel(par(plainText("bak "), refText("bir önceki bölümde", hedef)))

	if n := domain.CountSectionRefs(d, hedef); n != 1 {
		t.Fatalf("%d sayıldı, 1 beklenirdi", n)
	}
}

func TestAdjacentNodesCountAsOneReference(t *testing.T) {
	// Bir referans birden çok metin düğümüne yayılabiliyor: ortasındaki
	// kalın kelime ayrı bir düğüm oluyor. Kullanıcı ekranda BİR bağ
	// görüyor; "3 bağ" demek yanıltıcı olurdu.
	d := bel(par(
		refText("domain ", hedef),
		refText("problem", hedef, domain.Mark{Type: "bold"}),
		refText(" örgüsü", hedef),
	))

	if n := domain.CountSectionRefs(d, hedef); n != 1 {
		t.Fatalf("%d sayıldı, 1 beklenirdi", n)
	}
}

func TestSeparateParagraphsCountSeparately(t *testing.T) {
	// İki ayrı paragraftaki aynı referans iki ayrı YERDİR.
	d := bel(
		par(refText("birinci", hedef)),
		par(refText("ikinci", hedef)),
	)

	if n := domain.CountSectionRefs(d, hedef); n != 2 {
		t.Fatalf("%d sayıldı, 2 beklenirdi", n)
	}
}

func TestOtherSectionsAreNotCounted(t *testing.T) {
	d := bel(par(refText("başka bölüme", oteki)))

	if n := domain.CountSectionRefs(d, hedef); n != 0 {
		t.Fatalf("%d sayıldı, 0 beklenirdi", n)
	}
}

func TestEmptySectionIDCountsNothing(t *testing.T) {
	// Boş kimlik "birinci sayfa" demek ve birinci sayfaya referans
	// verilmiyor; boş kimlikle sayma bütün referansları yakalardı.
	d := bel(par(refText("bir şey", hedef)))

	if n := domain.CountSectionRefs(d, ""); n != 0 {
		t.Fatalf("%d sayıldı, 0 beklenirdi", n)
	}
}

func TestCountsInsideNestedBlocks(t *testing.T) {
	// Referans alıntının ya da liste maddesinin içinde de olabilir.
	d := bel(domain.Node{
		Type:    "blockquote",
		Content: []domain.Node{par(refText("alıntıda", hedef))},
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
	d := bel(par(plainText("bak "), refText("bir önceki bölümde", hedef)))

	clean, changed := domain.StripSectionRefs(d, hedef)
	if !changed {
		t.Fatal("değişmedi denildi")
	}

	// METİN YERİNDE: sökülen şey yalnız işaret.
	text := strings.TrimSpace(domain.PlainText(clean))
	if text != "bak bir önceki bölümde" {
		t.Fatalf("metin bozuldu: %q", text)
	}
	if n := domain.CountSectionRefs(clean, hedef); n != 0 {
		t.Fatalf("%d referans kaldı", n)
	}
}

func TestStripKeepsOtherMarks(t *testing.T) {
	// Kalın kelime kalın kalmalı: yalnız referans işareti sökülüyor.
	d := bel(par(refText("kalın söz", hedef, domain.Mark{Type: "bold"})))

	clean, _ := domain.StripSectionRefs(d, hedef)

	marks := clean.Content[0].Content[0].Marks
	if len(marks) != 1 || marks[0].Type != "bold" {
		t.Fatalf("işaretler bozuldu: %+v", marks)
	}
}

func TestStripKeepsOtherSectionsReferences(t *testing.T) {
	// Bir bölümü silmek BÜTÜN referansları götürmemeli.
	d := bel(par(
		refText("silinene", hedef),
		plainText(" ve "),
		refText("duranına", oteki),
	))

	clean, changed := domain.StripSectionRefs(d, hedef)
	if !changed {
		t.Fatal("değişmedi denildi")
	}
	if n := domain.CountSectionRefs(clean, hedef); n != 0 {
		t.Fatalf("hedef referans kaldı: %d", n)
	}
	if n := domain.CountSectionRefs(clean, oteki); n != 1 {
		t.Fatalf("başka bölümün referansı gitti: %d", n)
	}
}

func TestStripOnDocumentWithoutRefsChangesNothing(t *testing.T) {
	d := bel(par(plainText("düz metin")))

	clean, changed := domain.StripSectionRefs(d, hedef)
	if changed {
		t.Fatal("değişmediği hâlde değişti denildi")
	}
	if strings.TrimSpace(domain.PlainText(clean)) != "düz metin" {
		t.Fatalf("metin bozuldu: %q", domain.PlainText(clean))
	}
}

func TestStripLeavesNoEmptyMarkSlice(t *testing.T) {
	// İşaretsiz kalan metin düğümü `marks` alanını HİÇ taşımamalı,
	// yoksa kayıtta boş dizi birikiyor.
	d := bel(par(refText("tek işaret", hedef)))

	clean, _ := domain.StripSectionRefs(d, hedef)

	if clean.Content[0].Content[0].Marks != nil {
		t.Fatalf("boş işaret dilimi kaldı: %+v",
			clean.Content[0].Content[0].Marks)
	}
}

func TestStripWorksInsideNestedBlocks(t *testing.T) {
	d := bel(domain.Node{
		Type:    "blockquote",
		Content: []domain.Node{par(refText("alıntıda", hedef))},
	})

	clean, changed := domain.StripSectionRefs(d, hedef)
	if !changed {
		t.Fatal("değişmedi denildi")
	}
	if n := domain.CountSectionRefs(clean, hedef); n != 0 {
		t.Fatalf("%d referans kaldı", n)
	}
}

func TestStrippedDocumentStillPassesTheWhitelist(t *testing.T) {
	// Sökme belgeyi bozmamalı: sonuç yine sunucunun beyaz listesinden
	// geçmeli.
	d := bel(par(refText("söz", hedef, domain.Mark{Type: "italic"})))

	clean, _ := domain.StripSectionRefs(d, hedef)

	if _, err := domain.ValidateDocument(clean); err != nil {
		t.Fatalf("temizlenen belge beyaz listeden geçmedi: %v", err)
	}
}
