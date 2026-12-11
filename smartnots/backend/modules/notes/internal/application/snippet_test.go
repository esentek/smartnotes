// ROL:     INBOUND PORT
//          Parça kesmenin kurallarını doğrular: sınır, kelime ortasından
//          kesmeme, eşleşmenin görünmesi ve harf duyarlılığının bilinen
//          sınırı.
// KALIP:   -

package application_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"smartnots/modules/notes/internal/application"
)

// uzunMetin, sınırı aşan bir metin üretir; aranan kelime istenen
// konumda duruyor.
func uzunMetin(oncesi int, kelime string) string {
	var b strings.Builder
	for i := 0; i < oncesi; i++ {
		b.WriteString("dolgu ")
	}
	b.WriteString(kelime)
	for i := 0; i < 60; i++ {
		b.WriteString(" dolgu")
	}
	return b.String()
}

// TestShortTextIsReturnedWhole, sınırın altındaki metnin olduğu gibi
// döndüğünü doğrular. Kısa metinde kesmenin anlamı yok.
func TestShortTextIsReturnedWhole(t *testing.T) {
	metin := "Aggregate tek transaction içinde kaydedilir"

	if got := application.Snippet(metin, "transaction"); got != metin {
		t.Errorf("kısa metin değişti: %q", got)
	}
}

// TestSnippetStaysWithinTheLimit, parçanın sınırı aşmadığını doğrular.
//
// Sınır KARAKTER üzerinden: Türkçe harfler iki bayt tuttuğu için bayt
// sayımı Türkçe metinlerde parçayı yarıya indirirdi.
func TestSnippetStaysWithinTheLimit(t *testing.T) {
	// Yalnız Türkçe harf: bayt sayımı yapılıyorsa burada yakalanır.
	metin := strings.Repeat("şğüöçİı ", 100)

	got := application.Snippet(metin, "şğüöçİı")
	harf := utf8.RuneCountInString(got)

	// İşaretler (…) ve boşluğa çekme payı: sınır artı küçük bir tolerans.
	if harf > application.SnippetRunes+10 {
		t.Errorf("parça %d karakter, sınır %d", harf, application.SnippetRunes)
	}
}

// TestSnippetShowsTheMatch, eşleşen kelimenin parçanın İÇİNDE olduğunu
// doğrular.
//
// Parçanın bütün sebebi bu: kullanıcı tıklamadan önce neyin eşleştiğini
// görmeli.
func TestSnippetShowsTheMatch(t *testing.T) {
	metin := uzunMetin(60, "transaction")

	got := application.Snippet(metin, "transaction")

	if !strings.Contains(got, "transaction") {
		t.Errorf("eşleşme parçada yok: %q", got)
	}
}

// TestSnippetShowsContextBeforeTheMatch, eşleşmenin parçanın BAŞINDA
// değil ortasında durduğunu doğrular — öncesi de görünüyor.
func TestSnippetShowsContextBeforeTheMatch(t *testing.T) {
	metin := uzunMetin(60, "transaction")

	got := application.Snippet(metin, "transaction")

	if strings.HasPrefix(got, "transaction") ||
		strings.HasPrefix(got, "…transaction") {
		t.Errorf("eşleşmenin öncesi görünmüyor: %q", got)
	}
	if !strings.Contains(got, "dolgu") {
		t.Errorf("bağlam yok: %q", got)
	}
}

// TestCutSnippetIsMarked, kesilen tarafların işaretlendiğini doğrular.
// İşaret olmasa kullanıcı parçayı metnin tamamı sanar.
func TestCutSnippetIsMarked(t *testing.T) {
	metin := uzunMetin(60, "transaction")

	got := application.Snippet(metin, "transaction")

	if !strings.HasPrefix(got, "…") {
		t.Errorf("öncesi kesilmiş ama işaretlenmemiş: %q", got)
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("sonrası kesilmiş ama işaretlenmemiş: %q", got)
	}
}

// TestSnippetDoesNotStartMidWord, parçanın kelime ortasından
// başlamadığını doğrular.
func TestSnippetDoesNotStartMidWord(t *testing.T) {
	// Uzun ve ayırt edilebilir kelimeler: ortasından kesilirse görünür.
	metin := strings.Repeat("aggregatetasarimi ", 40) + "transaction" +
		strings.Repeat(" aggregatetasarimi", 40)

	got := strings.TrimPrefix(application.Snippet(metin, "transaction"), "…")
	ilk := strings.Fields(got)

	if len(ilk) == 0 {
		t.Fatalf("parça boş: %q", got)
	}
	if ilk[0] != "aggregatetasarimi" && ilk[0] != "transaction" {
		t.Errorf("parça kelime ortasından başlıyor: %q", ilk[0])
	}
}

// TestSnippetIgnoresSearchSyntax, tırnak ve dışlama işaretlerinin
// konum ararken yok sayıldığını doğrular.
//
// Kullanıcı `"transaction içinde"` diye öbek arayabiliyor; tırnak
// metnin içinde geçmediği için onu aramak konum bulunamaması demekti.
func TestSnippetIgnoresSearchSyntax(t *testing.T) {
	metin := uzunMetin(60, "transaction")

	for _, sorgu := range []string{
		`"transaction"`,
		`transaction -aggregate`,
		`"transaction içinde"`,
	} {
		got := application.Snippet(metin, sorgu)
		if !strings.Contains(got, "transaction") {
			t.Errorf("%q: eşleşme parçada yok: %q", sorgu, got)
		}
	}
}

// TestSnippetFallsBackToTheStart, konum bulunamadığında parçanın
// metnin BAŞINDAN kesildiğini doğrular.
//
// BİLİNEN SINIR, hata değil: konum araması harf duyarlı. Kullanıcı
// "IŞIK" aradığında metindeki "Işık" bulunamıyor ve parça baştan
// kesiliyor. Sonucun kendisi doğru — eşleşme kararını veritabanı verdi
// ve o Türkçe'yi doğru katlıyor — yalnız parçada eşleşen kelime
// görünmeyebiliyor.
//
// Test bu davranışı KAYIT ALTINA alıyor: bir gün düzeltilirse bu test
// kırmızıya düşer ve kararın bilinçli değiştiğini gösterir.
func TestSnippetFallsBackToTheStart(t *testing.T) {
	metin := "Işık hızı sabittir " + strings.Repeat("dolgu ", 60)

	got := application.Snippet(metin, "IŞIK")

	if !strings.HasPrefix(got, "Işık hızı") {
		t.Errorf("baştan kesilmedi: %q", got)
	}
	if strings.HasPrefix(got, "…") {
		t.Errorf("baştan kesilen parça öncesi-kesildi diye işaretlenmiş: %q", got)
	}
}

// TestEmptyTextGivesEmptySnippet, boş metnin boş parça verdiğini
// doğrular.
func TestEmptyTextGivesEmptySnippet(t *testing.T) {
	for _, metin := range []string{"", "   ", "\n\n"} {
		if got := application.Snippet(metin, "bir şey"); got != "" {
			t.Errorf("%q için parça %q, beklenen boş", metin, got)
		}
	}
}

// TestNewlinesBecomeSpaces, satır sonlarının boşluğa döndüğünü
// doğrular. Parça tek satırda çiziliyor; satır sonu orada görünmez bir
// boşluğa dönüşmeli, iki kelimeyi birleştirmemeli.
func TestNewlinesBecomeSpaces(t *testing.T) {
	got := application.Snippet("birinci\nikinci", "ikinci")

	if got != "birinci ikinci" {
		t.Errorf("parça %q, beklenen \"birinci ikinci\"", got)
	}
}
