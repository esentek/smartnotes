// ROL:     INBOUND PORT
//          Arama sonucunda gösterilecek metin parçasını keser. Saf
//          fonksiyon: ne veritabanı ne HTTP biliyor.
// KALIP:   -

package application

import (
	"strings"
	"unicode/utf8"
)

// SnippetRunes, parçanın en fazla kaç KARAKTER olacağı.
//
// Bayt değil karakter: Türkçe harfler UTF-8'de iki bayt tutuyor, bayt
// sayımı parçayı Türkçe metinlerde yarıya indirirdi.
//
// Yaklaşık iki satır. Daha kısası eşleşmenin bağlamını göstermiyor,
// daha uzunu açılır listede sekiz satırı ekrandan taşırıyor.
const SnippetRunes = 160

// snippetMarker, parçanın kesildiği yeri gösteren işaret.
const snippetMarker = "…"

// Snippet, metnin eşleşme çevresinden bir parçasını keser.
//
// KONUM ARAMASI HARF DUYARLI ve bu bilinçli bir sınır. Harf katlaması
// bu projede yalnız veritabanında yapılıyor (ADR-0034); konumu bulmak
// için Go'da küçültme yapmak, Türkçe katlamanın ikinci bir uygulamasını
// doğurmak demekti.
//
// Sonucu şu: eşleşme başka bir harf büyüklüğüyle yazılmışsa (kullanıcı
// "IŞIK" aradı, metinde "Işık" geçiyor) konum bulunamıyor ve parça
// metnin BAŞINDAN kesiliyor. Sonuç yine doğru — o not gerçekten
// eşleşti, çünkü eşleşme kararını veritabanı verdi — yalnız parçada
// eşleşen kelime görünmeyebiliyor.
//
// Parça kelime ortasından kesilmiyor: sınıra en yakın boşluğa
// çekiliyor. Yarım kelimeyle başlayan bir parça okunmuyor.
func Snippet(text, query string) string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\n", " "))
	if text == "" {
		return ""
	}
	if utf8.RuneCountInString(text) <= SnippetRunes {
		return text
	}

	pos := matchIndex(text, query)
	if pos < 0 {
		// Eşleşme konumu bulunamadı: baştan kes.
		return cut(text, 0, SnippetRunes, false, true)
	}

	// Eşleşme parçanın ORTASINA geliyor: öncesi ve sonrası birlikte
	// görünsün, yoksa bağlam yarım kalır.
	from := pos - SnippetRunes/3
	if from < 0 {
		from = 0
	}
	return cut(text, from, SnippetRunes, from > 0, true)
}

// eslesmeKonumu, sorgunun metindeki ilk konumunu KARAKTER olarak döner;
// bulunamazsa -1.
//
// Sorgu birden çok kelimeyse ilk olarak hangisi geçiyorsa o: kullanıcı
// "transaction içinde" aradığında metinde önce hangisi varsa parça
// oradan başlıyor.
func matchIndex(text, query string) int {
	enYakin := -1

	for _, word := range strings.Fields(normalizeQuery(query)) {
		size := strings.Index(text, word)
		if size < 0 {
			continue
		}
		pos := utf8.RuneCountInString(text[:size])
		if enYakin < 0 || pos < enYakin {
			enYakin = pos
		}
	}
	return enYakin
}

// temizleSorgu, metin aramasının işaretlerini sorgudan çıkarır.
//
// Kullanıcı `"transaction içinde"` diye tırnaklı bir öbek arayabiliyor
// ve `-kelime` ile bir kelimeyi dışlayabiliyor; bu işaretler metnin
// içinde geçmiyor, konum ararken onları aramak boşa arama olurdu.
func normalizeQuery(query string) string {
	clean := strings.ReplaceAll(query, "\"", " ")

	var b strings.Builder
	for _, word := range strings.Fields(clean) {
		if strings.HasPrefix(word, "-") {
			continue
		}
		b.WriteString(word)
		b.WriteString(" ")
	}
	return b.String()
}

// kes, metinden karakter aralığı keser ve kelime ortasından kesmemek
// için sınırları en yakın boşluğa çeker.
func cut(text string, from, length int, hasBefore, hasAfter bool) string {
	runes := []rune(text)

	to := from + length
	if to >= len(runes) {
		to = len(runes)
		hasAfter = false
	}

	if hasBefore {
		from = spaceAfter(runes, from)
	}
	if hasAfter {
		to = spaceBefore(runes, to, from)
	}

	piece := strings.TrimSpace(string(runes[from:to]))
	if hasBefore {
		piece = snippetMarker + piece
	}
	if hasAfter {
		piece += snippetMarker
	}
	return piece
}

// sonrakiBosluk, verilen konumdan SONRAKİ ilk boşluğun ardını döner.
func spaceAfter(runes []rune, pos int) int {
	for i := pos; i < len(runes) && i < pos+40; i++ {
		if runes[i] == ' ' {
			return i + 1
		}
	}
	return pos
}

// oncekiBosluk, verilen konumdan ÖNCEKİ ilk boşluğu döner.
func spaceBefore(runes []rune, pos, alt int) int {
	for i := pos - 1; i > alt && i > pos-40; i-- {
		if runes[i] == ' ' {
			return i
		}
	}
	return pos
}
