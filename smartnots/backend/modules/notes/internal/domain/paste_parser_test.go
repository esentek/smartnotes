// ROL:     DOMAIN
//          paste_parser.go testleri: JSON bloğunun bulunması, Türkçe
//          anahtarlar, etiketli metin kademesi, tanınmayan metnin
//          reddedilmesi, çok sözcüklü deyim.
// KALIP:   -

package domain_test

import (
	"errors"
	"strings"
	"testing"

	"smartnots/modules/notes/internal/domain"
)

// gercekCevap, dil modelinin verdiği cevabın gerçekçi biçimi: önce
// Türkçe anlatım, sonra kod bloğunda JSON.
const gercekCevap = "Bu cümlede `aggregate` bir isim olarak kullanılmış ve " +
	"\"cluster of\" kalıbı \"bir şeyin kümesi\" anlamına geliyor. " +
	"Aşağıda uygulamanıza yapıştırabileceğiniz hâli var:\n" +
	"\n" +
	"```json\n" +
	"{\n" +
	"  \"schemaId\": \"sentence\",\n" +
	"  \"text\": \"aggregate is a cluster of domain objects\",\n" +
	"  \"translation\": \"aggregate, alan nesnelerinin bir kümesidir\",\n" +
	"  \"meaning\": \"Bir sınır içinde birlikte tutulan nesneler bütünü.\",\n" +
	"  \"entries\": [\n" +
	"    {\n" +
	"      \"title\": \"of edatı\",\n" +
	"      \"question\": \"neden of alıyor\",\n" +
	"      \"answer\": \"cluster bir isim ve neyin kümesi olduğunu of gösteriyor.\"\n" +
	"    }\n" +
	"  ]\n" +
	"}\n" +
	"```\n"

// --- 1. kademe: JSON ---

func TestParsePastedFormReadsJSONInCodeBlock(t *testing.T) {
	got, err := domain.ParsePastedForm(domain.SchemaSentence, gercekCevap)
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "aggregate is a cluster of domain objects" {
		t.Errorf("İngilizce metin: %q", got.Text)
	}
	if !strings.Contains(got.Translation, "alan nesnelerinin") {
		t.Errorf("çeviri: %q", got.Translation)
	}
	if len(got.Entries) != 1 {
		t.Fatalf("kayıt sayısı: %d", len(got.Entries))
	}
	if got.Entries[0].Title != "of edatı" {
		t.Errorf("kayıt başlığı: %q", got.Entries[0].Title)
	}
}

func TestParsePastedFormIgnoresProseBeforeJSON(t *testing.T) {
	// Türkçe anlatımda süslü parantez geçse bile JSON bulunmalı: kod
	// bloğu önce deneniyor.
	metin := "Şöyle düşün: {bir küme} gibi.\n\n" + gercekCevap
	if _, err := domain.ParsePastedForm(domain.SchemaSentence, metin); err != nil {
		t.Errorf("anlatımdaki süslü parantez ayrıştırmayı bozdu: %v", err)
	}
}

func TestParsePastedFormReadsBareJSONWithoutCodeBlock(t *testing.T) {
	metin := `{"text":"hello world","translation":"merhaba dünya"}`
	got, err := domain.ParsePastedForm(domain.SchemaSentence, metin)
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "hello world" {
		t.Errorf("çit olmadan okunamadı: %q", got.Text)
	}
}

func TestParsePastedFormAcceptsTurkishKeys(t *testing.T) {
	// Kullanıcı eski ya da elle düzenlediği bir çıktıyı yapıştırabilir
	// (design → karar 15).
	metin := `{"ingilizce":"hello","ceviri":"merhaba","anlatim":"selamlama",
	           "kayitlar":[{"baslik":"ton","soru":"resmi mi","cevap":"degil"}]}`
	got, err := domain.ParsePastedForm(domain.SchemaSentence, metin)
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "hello" || got.Translation != "merhaba" || got.Meaning != "selamlama" {
		t.Errorf("Türkçe anahtarlar okunmadı: %+v", got)
	}
	if len(got.Entries) != 1 || got.Entries[0].Question != "resmi mi" {
		t.Errorf("Türkçe kayıt anahtarları okunmadı: %v", got.Entries)
	}
}

func TestParsePastedFormUsesCallerSchemaNotPastedOne(t *testing.T) {
	// Kullanıcı kutuyu açarken cümle mi kelime mi seçiyor; metnin
	// içindeki şema onun niyetini geçersiz kılamaz.
	metin := `{"schemaId":"word","text":"hello","translation":"merhaba"}`
	got, err := domain.ParsePastedForm(domain.SchemaSentence, metin)
	if err != nil {
		t.Fatal(err)
	}
	if got.SchemaID != domain.SchemaSentence {
		t.Errorf("yapıştırılan şema çağıranınkini ezdi: %q", got.SchemaID)
	}
}

func TestParsePastedFormDropsFieldsOfTheOtherSchema(t *testing.T) {
	metin := `{"text":"hello","translation":"merhaba","sense":"kelime alanı"}`
	got, err := domain.ParsePastedForm(domain.SchemaSentence, metin)
	if err != nil {
		t.Fatal(err)
	}
	if got.Sense != "" {
		t.Errorf("başka şemanın alanı girdi: %q", got.Sense)
	}
}

// --- Kelime şeması ---

func TestParsePastedFormReadsWordSchema(t *testing.T) {
	metin := "```json\n" + `{
	  "schemaId": "word",
	  "sentence": "aggregate is a cluster of domain objects",
	  "sentenceTranslation": "aggregate, alan nesnelerinin bir kümesidir",
	  "sense": "küme",
	  "otherSenses": ["toplam", "yığışmak"],
	  "examples": [{"text": "an aggregate of data", "translation": "bir veri kümesi"}]
	}` + "\n```"

	got, err := domain.ParsePastedForm(domain.SchemaWord, metin)
	if err != nil {
		t.Fatal(err)
	}
	if got.Sense != "küme" {
		t.Errorf("anlam: %q", got.Sense)
	}
	if len(got.OtherSenses) != 2 {
		t.Errorf("diğer anlamlar: %v", got.OtherSenses)
	}
	if len(got.Examples) != 1 || got.Examples[0].Translation != "bir veri kümesi" {
		t.Errorf("örnekler: %v", got.Examples)
	}
	if len(got.Words) != 0 {
		t.Errorf("tek sözcüklüde sözcükler doldu: %v", got.Words)
	}
}

func TestParsePastedFormReadsMultiWordIdiom(t *testing.T) {
	metin := `{
	  "schemaId": "word",
	  "sentence": "it is a cluster of objects",
	  "sense": "bir şeyin kümesi",
	  "words": [
	    {"word": "cluster", "sense": "küme"},
	    {"word": "of", "sense": "-in"}
	  ],
	  "combined": "bir şeyin kümesi anlamına gelir"
	}`

	got, err := domain.ParsePastedForm(domain.SchemaWord, metin)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Words) != 2 {
		t.Fatalf("sözcükler: %v", got.Words)
	}
	if got.Words[0].Word != "cluster" || got.Words[1].Word != "of" {
		t.Errorf("sözcük sırası bozuldu: %v", got.Words)
	}
	if got.Combined == "" {
		t.Error("birleşik anlam kayboldu")
	}
}

// --- 2. kademe: etiketli metin ---

func TestParsePastedFormFallsBackToTaggedText(t *testing.T) {
	metin := "[ceviri]\n" +
		"Toplu, tutarlı bir sınır içindeki varlıklar bütünüdür.\n" +
		"\n" +
		"[anlatim]\n" +
		"Sipariş ve kalemleri tek sınırda tut; stok başka sınırda kalsın.\n"

	got, err := domain.ParsePastedForm(domain.SchemaSentence, metin)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Translation, "varlıklar bütünüdür") {
		t.Errorf("çeviri etiketi okunmadı: %q", got.Translation)
	}
	if !strings.Contains(got.Meaning, "tek sınırda tut") {
		t.Errorf("anlatım etiketi okunmadı: %q", got.Meaning)
	}
}

func TestParsePastedFormReadsTaggedWordList(t *testing.T) {
	metin := "[cumle]\naggregate is a cluster\n\n" +
		"[anlam]\nküme\n\n" +
		"[kelimeler]\naggregate = bütün / küme\nboundary = sınır\n"

	got, err := domain.ParsePastedForm(domain.SchemaWord, metin)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.OtherSenses) != 2 {
		t.Errorf("kelime listesi: %v", got.OtherSenses)
	}
}

func TestParsePastedFormTagsAreCaseInsensitive(t *testing.T) {
	metin := "[CEVIRI]\nmerhaba\n\n[Anlatim]\nselamlama\n"

	got, err := domain.ParsePastedForm(domain.SchemaSentence, metin)
	if err != nil {
		t.Fatal(err)
	}
	if got.Translation != "merhaba" || got.Meaning != "selamlama" {
		t.Errorf("büyük/küçük harfli etiket tanınmadı: %+v", got)
	}
}

func TestParsePastedFormTaggedTextDropsForeignTag(t *testing.T) {
	// Cümle şemasında `anlam` yok; o etiket atılmalı ama kalanı durmalı.
	metin := "[ceviri]\nmerhaba\n\n[anlam]\nkelime şemasının alanı\n"

	got, err := domain.ParsePastedForm(domain.SchemaSentence, metin)
	if err != nil {
		t.Fatal(err)
	}
	if got.Translation != "merhaba" {
		t.Errorf("geçerli etiket düştü: %q", got.Translation)
	}
	if got.Sense != "" {
		t.Errorf("başka şemanın etiketi girdi: %q", got.Sense)
	}
}

// --- 3. kademe: ret ---

func TestParsePastedFormRejectsPlainProse(t *testing.T) {
	metin := "Bu cümle şu anlama geliyor: bir küme, bir bütün. " +
		"Gramer olarak da özne yüklem uyumu var."

	if _, err := domain.ParsePastedForm(domain.SchemaSentence, metin); !errors.Is(err, domain.ErrPasteUnrecognized) {
		t.Errorf("düz yazı kabul edildi, hata: %v", err)
	}
}

func TestParsePastedFormRejectsTruncatedJSON(t *testing.T) {
	// Dil modelinin cevabı ortadan kesilince JSON bozuk geliyor.
	metin := "```json\n{\n  \"text\": \"hello\",\n  \"translation\": \"merh"

	if _, err := domain.ParsePastedForm(domain.SchemaSentence, metin); err == nil {
		t.Error("ortadan kesilmiş JSON kabul edildi")
	}
}

func TestParsePastedFormRejectsEmptyShell(t *testing.T) {
	// `{}` birinci kademeyi "başarılı" gösterip ikinciyi engellerdi.
	for _, metin := range []string{"{}", "```json\n{}\n```", "   ", ""} {
		if _, err := domain.ParsePastedForm(domain.SchemaSentence, metin); err == nil {
			t.Errorf("boş kabuk kabul edildi: %q", metin)
		}
	}
}

func TestParsePastedFormRejectsUnknownSchema(t *testing.T) {
	if _, err := domain.ParsePastedForm("uydurma", gercekCevap); !errors.Is(err, domain.ErrSchemaInvalid) {
		t.Error("tanınmayan şemayla ayrıştırma yapıldı")
	}
}

func TestParsePastedFormRejectsHugePaste(t *testing.T) {
	metin := "```json\n{\"text\":\"" + strings.Repeat("a", domain.MaxPasteRunes) + "\"}\n```"

	if _, err := domain.ParsePastedForm(domain.SchemaSentence, metin); !errors.Is(err, domain.ErrFormTooLong) {
		t.Errorf("devasa yapıştırma kabul edildi, hata: %v", err)
	}
}

// --- Kademe sırası ---

func TestParsePastedFormPrefersJSONOverTags(t *testing.T) {
	// Hem etiket hem JSON varsa JSON kazanmalı: kuyruk yalnız JSON'da
	// taşınabiliyor.
	metin := "[ceviri]\netiketten gelen\n\n" +
		"```json\n{\"text\":\"a\",\"translation\":\"JSON'dan gelen\"}\n```"

	got, err := domain.ParsePastedForm(domain.SchemaSentence, metin)
	if err != nil {
		t.Fatal(err)
	}
	if got.Translation != "JSON'dan gelen" {
		t.Errorf("etiket JSON'u ezdi: %q", got.Translation)
	}
}
