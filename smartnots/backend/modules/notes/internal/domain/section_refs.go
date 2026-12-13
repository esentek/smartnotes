// ROL:     DOMAIN
//          Bölüm referanslarının gövde içinde sayılması ve sökülmesi.
//          Hiçbir şey import etmiyor — üçüncü parti kütüphane ve
//          context yasak (ADR-0005).
// KALIP:   -

package domain

// NEDEN BU DOSYA VAR.
//
// Bir bölüm silindiğinde ona bağlanan referanslar hedefsiz kalıyor.
// İlk çözüm onları ÇİZİMDE düz metne düşürmekti: işaret belgede
// duruyor, kullanıcı tıklıyor ve hiçbir şey olmuyordu.
//
// O çözüm yanlıştı. Kullanıcı ekranda altı çizili bir metin görüyor ve
// neden çalışmadığını bilmiyor; belgede de ölü bir işaret birikiyor.
// Doğrusu: silmeden ÖNCE nerede olduğunu söylemek, silerken de
// işareti SÖKMEK.
//
// METİN HER ZAMAN KORUNUYOR. Sökülen şey yalnız işaret — kullanıcının
// yazdığı cümle yerinde kalıyor, tıklanabilirliği gidiyor. Bu
// ADR-0032'nin "tanınmayan düğüm atılır, çocukları kurtarılır"
// davranışıyla aynı yönde.

// CountSectionRefs, belgede verilen bölüme kaç referans olduğunu
// sayar.
//
// İŞARET SAYISI, metin düğümü sayısı değil. Bir referans birden çok
// metin düğümüne yayılabiliyor: ortasındaki kalın kelime ayrı bir
// düğüm oluyor. Bitişik düğümler TEK referans sayılıyor, yoksa
// kullanıcıya "3 bağ" denirdi ama ekranda bir tane görünürdü.
func CountSectionRefs(d Document, sectionID string) int {
	if sectionID == "" {
		return 0
	}

	count := 0
	hadPrevious := false
	countNode(Node{Type: d.Type, Content: d.Content}, sectionID, &count, &hadPrevious)
	return count
}

// sayDugum, ağacı gezerek bitişik referansları tek sayar.
//
// `onceki` bir önceki metin düğümünün aynı referansı taşıyıp
// taşımadığını tutuyor. Blok sınırında sıfırlanıyor: iki ayrı
// paragraftaki aynı referans iki ayrı yerdir.
func countNode(n Node, sectionID string, count *int, previous *bool) {
	if n.Type == "text" {
		if hasMark(n.Marks, sectionID) {
			if !*previous {
				*count++
			}
			*previous = true
			return
		}
		*previous = false
		return
	}

	// Metin olmayan her düğüm bir sınır: içine girmeden önce ve
	// çıktıktan sonra bitişiklik kopuyor.
	*previous = false
	for _, c := range n.Content {
		countNode(c, sectionID, count, previous)
	}
	*previous = false
}

// isaretVarMi, işaret listesinde o bölüme referans var mı.
func hasMark(marks []Mark, sectionID string) bool {
	for _, m := range marks {
		if m.Type == markSectionRef && m.Attrs.SectionID == sectionID {
			return true
		}
	}
	return false
}

// StripSectionRefs, belgedeki o bölüme ait referans işaretlerini söker
// ve temizlenmiş belgeyi döner.
//
// METNE DOKUNMUYOR: yalnız işaret listesinden o işaret çıkarılıyor.
// Düğümü silmek kullanıcının yazdığı cümleyi silmek olurdu.
//
// BAŞKA BÖLÜMLERE AİT referanslar KALIYOR: süzgeç hem tipi hem hedefi
// karşılaştırıyor. Yalnız tipe bakılsaydı bir bölümü silmek bütün
// referansları götürürdü.
func StripSectionRefs(d Document, sectionID string) (Document, bool) {
	if sectionID == "" {
		return d, false
	}

	root, changed := stripNode(
		Node{Type: d.Type, Attrs: nil, Content: d.Content}, sectionID)

	return Document{Type: d.Type, Content: root.Content}, changed
}

// temizleDugum, bir düğümü ve altını temizler.
func stripNode(n Node, sectionID string) (Node, bool) {
	changed := false

	if n.Type == "text" && hasMark(n.Marks, sectionID) {
		remaining := make([]Mark, 0, len(n.Marks))
		for _, m := range n.Marks {
			if m.Type == markSectionRef && m.Attrs.SectionID == sectionID {
				changed = true
				continue
			}
			remaining = append(remaining, m)
		}

		// BOŞ DİLİM YERİNE nil: işaretsiz bir metin düğümü `marks`
		// alanını hiç taşımamalı, yoksa kayıtta boş dizi birikiyor.
		if len(remaining) == 0 {
			n.Marks = nil
		} else {
			n.Marks = remaining
		}
	}

	if len(n.Content) == 0 {
		return n, changed
	}

	children := make([]Node, 0, len(n.Content))
	for _, c := range n.Content {
		clean, d := stripNode(c, sectionID)
		if d {
			changed = true
		}
		children = append(children, clean)
	}
	n.Content = children

	return n, changed
}
