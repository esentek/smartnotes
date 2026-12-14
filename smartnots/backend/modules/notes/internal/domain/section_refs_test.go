// Bölüm referanslarının sayılması ve sökülmesinin testleri.
// Saf fonksiyonlar; veritabanı, context ve ağ yok.

package domain_test

import (
	"strings"
	"testing"

	"smartnots/modules/notes/internal/domain"
)

const (
	target = "0123456789abcdef01234567"
	other  = "ffffffffffffffffffffffff"
)

// refText, bölüm referansı taşıyan bir metin düğümü.
func refText(s, sectionID string, extra ...domain.Mark) domain.Node {
	marks := []domain.Mark{{
		Type:  "sectionRef",
		Attrs: domain.MarkAttrs{SectionID: sectionID},
	}}
	marks = append(marks, extra...)
	return domain.Node{Type: "text", Text: s, Marks: marks}
}

func plainText(s string) domain.Node {
	return domain.Node{Type: "text", Text: s}
}

func par(children ...domain.Node) domain.Node {
	return domain.Node{Type: "paragraph", Content: children}
}

func docOf(children ...domain.Node) domain.Document {
	return domain.Document{Type: "doc", Content: children}
}

// --- Sayma ---

func TestCountsASingleReference(t *testing.T) {
	d := docOf(par(plainText("bak "), refText("bir önceki bölümde", target)))

	if n := domain.CountSectionRefs(d, target); n != 1 {
		t.Fatalf("%d sayıldı, 1 beklenirdi", n)
	}
}

func TestAdjacentNodesCountAsOneReference(t *testing.T) {
	// Bir referans birden çok metin düğümüne yayılabiliyor: ortasındaki
	// kalın kelime ayrı bir düğüm oluyor. Kullanıcı ekranda BİR bağ
	// görüyor; "3 bağ" demek yanıltıcı olurdu.
	d := docOf(par(
		refText("domain ", target),
		refText("problem", target, domain.Mark{Type: "bold"}),
		refText(" örgüsü", target),
	))

	if n := domain.CountSectionRefs(d, target); n != 1 {
		t.Fatalf("%d sayıldı, 1 beklenirdi", n)
	}
}

func TestSeparateParagraphsCountSeparately(t *testing.T) {
	// İki ayrı paragraftaki aynı referans iki ayrı YERDİR.
	d := docOf(
		par(refText("birinci", target)),
		par(refText("ikinci", target)),
	)

	if n := domain.CountSectionRefs(d, target); n != 2 {
		t.Fatalf("%d sayıldı, 2 beklenirdi", n)
	}
}

func TestOtherSectionsAreNotCounted(t *testing.T) {
	d := docOf(par(refText("başka bölüme", other)))

	if n := domain.CountSectionRefs(d, target); n != 0 {
		t.Fatalf("%d sayıldı, 0 beklenirdi", n)
	}
}

func TestEmptySectionIDCountsNothing(t *testing.T) {
	// Boş kimlik "birinci sayfa" demek ve birinci sayfaya referans
	// verilmiyor; boş kimlikle sayma bütün referansları yakalardı.
	d := docOf(par(refText("bir şey", target)))

	if n := domain.CountSectionRefs(d, ""); n != 0 {
		t.Fatalf("%d sayıldı, 0 beklenirdi", n)
	}
}

func TestCountsInsideNestedBlocks(t *testing.T) {
	// Referans alıntının ya da liste maddesinin içinde de olabilir.
	d := docOf(domain.Node{
		Type:    "blockquote",
		Content: []domain.Node{par(refText("alıntıda", target))},
	})

	if n := domain.CountSectionRefs(d, target); n != 1 {
		t.Fatalf("%d sayıldı, 1 beklenirdi", n)
	}
}

func TestEmptyDocumentCountsZero(t *testing.T) {
	if n := domain.CountSectionRefs(domain.EmptyDocument(), target); n != 0 {
		t.Fatalf("%d sayıldı", n)
	}
	if n := domain.CountSectionRefs(domain.Document{}, target); n != 0 {
		t.Fatalf("%d sayıldı", n)
	}
}

// --- Sökme ---

func TestStripRemovesTheMarkAndKeepsTheText(t *testing.T) {
	d := docOf(par(plainText("bak "), refText("bir önceki bölümde", target)))

	clean, changed := domain.StripSectionRefs(d, target)
	if !changed {
		t.Fatal("değişmedi denildi")
	}

	// METİN YERİNDE: sökülen şey yalnız işaret.
	text := strings.TrimSpace(domain.PlainText(clean))
	if text != "bak bir önceki bölümde" {
		t.Fatalf("metin bozuldu: %q", text)
	}
	if n := domain.CountSectionRefs(clean, target); n != 0 {
		t.Fatalf("%d referans kaldı", n)
	}
}

func TestStripKeepsOtherMarks(t *testing.T) {
	// Kalın kelime kalın kalmalı: yalnız referans işareti sökülüyor.
	d := docOf(par(refText("kalın söz", target, domain.Mark{Type: "bold"})))

	clean, _ := domain.StripSectionRefs(d, target)

	marks := clean.Content[0].Content[0].Marks
	if len(marks) != 1 || marks[0].Type != "bold" {
		t.Fatalf("işaretler bozuldu: %+v", marks)
	}
}

func TestStripKeepsOtherSectionsReferences(t *testing.T) {
	// Bir bölümü silmek BÜTÜN referansları götürmemeli.
	d := docOf(par(
		refText("silinene", target),
		plainText(" ve "),
		refText("duranına", other),
	))

	clean, changed := domain.StripSectionRefs(d, target)
	if !changed {
		t.Fatal("değişmedi denildi")
	}
	if n := domain.CountSectionRefs(clean, target); n != 0 {
		t.Fatalf("hedef referans kaldı: %d", n)
	}
	if n := domain.CountSectionRefs(clean, other); n != 1 {
		t.Fatalf("başka bölümün referansı gitti: %d", n)
	}
}

func TestStripOnDocumentWithoutRefsChangesNothing(t *testing.T) {
	d := docOf(par(plainText("düz metin")))

	clean, changed := domain.StripSectionRefs(d, target)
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
	d := docOf(par(refText("tek işaret", target)))

	clean, _ := domain.StripSectionRefs(d, target)

	if clean.Content[0].Content[0].Marks != nil {
		t.Fatalf("boş işaret dilimi kaldı: %+v",
			clean.Content[0].Content[0].Marks)
	}
}

func TestStripWorksInsideNestedBlocks(t *testing.T) {
	d := docOf(domain.Node{
		Type:    "blockquote",
		Content: []domain.Node{par(refText("alıntıda", target))},
	})

	clean, changed := domain.StripSectionRefs(d, target)
	if !changed {
		t.Fatal("değişmedi denildi")
	}
	if n := domain.CountSectionRefs(clean, target); n != 0 {
		t.Fatalf("%d referans kaldı", n)
	}
}

func TestStrippedDocumentStillPassesTheWhitelist(t *testing.T) {
	// Sökme belgeyi bozmamalı: sonuç yine sunucunun beyaz listesinden
	// geçmeli.
	d := docOf(par(refText("söz", target, domain.Mark{Type: "italic"})))

	clean, _ := domain.StripSectionRefs(d, target)

	if _, err := domain.ValidateDocument(clean); err != nil {
		t.Fatalf("temizlenen belge beyaz listeden geçmedi: %v", err)
	}
}
