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

	konum := eslesmeKonumu(text, query)
	if konum < 0 {
		// Eşleşme konumu bulunamadı: baştan kes.
		return kes(text, 0, SnippetRunes, false, true)
	}

	// Eşleşme parçanın ORTASINA geliyor: öncesi ve sonrası birlikte
	// görünsün, yoksa bağlam yarım kalır.
	basla := konum - SnippetRunes/3
	if basla < 0 {
		basla = 0
	}
	return kes(text, basla, SnippetRunes, basla > 0, true)
}

// eslesmeKonumu, sorgunun metindeki ilk konumunu KARAKTER olarak döner;
// bulunamazsa -1.
//
// Sorgu birden çok kelimeyse ilk olarak hangisi geçiyorsa o: kullanıcı
// "transaction içinde" aradığında metinde önce hangisi varsa parça
// oradan başlıyor.
func eslesmeKonumu(text, query string) int {
	enYakin := -1

	for _, kelime := range strings.Fields(temizleSorgu(query)) {
		bayt := strings.Index(text, kelime)
		if bayt < 0 {
			continue
		}
		konum := utf8.RuneCountInString(text[:bayt])
		if enYakin < 0 || konum < enYakin {
			enYakin = konum
		}
	}
	return enYakin
}

// temizleSorgu, metin aramasının işaretlerini sorgudan çıkarır.
//
// Kullanıcı `"transaction içinde"` diye tırnaklı bir öbek arayabiliyor
// ve `-kelime` ile bir kelimeyi dışlayabiliyor; bu işaretler metnin
// içinde geçmiyor, konum ararken onları aramak boşa arama olurdu.
func temizleSorgu(query string) string {
	temiz := strings.ReplaceAll(query, "\"", " ")

	var b strings.Builder
	for _, kelime := range strings.Fields(temiz) {
		if strings.HasPrefix(kelime, "-") {
			continue
		}
		b.WriteString(kelime)
		b.WriteString(" ")
	}
	return b.String()
}

// kes, metinden karakter aralığı keser ve kelime ortasından kesmemek
// için sınırları en yakın boşluğa çeker.
func kes(text string, basla, uzunluk int, oncesiVar, sonrasiVar bool) string {
	harfler := []rune(text)

	bit := basla + uzunluk
	if bit >= len(harfler) {
		bit = len(harfler)
		sonrasiVar = false
	}

	if oncesiVar {
		basla = sonrakiBosluk(harfler, basla)
	}
	if sonrasiVar {
		bit = oncekiBosluk(harfler, bit, basla)
	}

	parca := strings.TrimSpace(string(harfler[basla:bit]))
	if oncesiVar {
		parca = snippetMarker + parca
	}
	if sonrasiVar {
		parca += snippetMarker
	}
	return parca
}

// sonrakiBosluk, verilen konumdan SONRAKİ ilk boşluğun ardını döner.
func sonrakiBosluk(harfler []rune, konum int) int {
	for i := konum; i < len(harfler) && i < konum+40; i++ {
		if harfler[i] == ' ' {
			return i + 1
		}
	}
	return konum
}

// oncekiBosluk, verilen konumdan ÖNCEKİ ilk boşluğu döner.
func oncekiBosluk(harfler []rune, konum, alt int) int {
	for i := konum - 1; i > alt && i > konum-40; i-- {
		if harfler[i] == ' ' {
			return i
		}
	}
	return konum
}
