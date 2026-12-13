// ROL:     DOMAIN
//          Yapıştırılan skill çıktısının ayrıştırılması: önce JSON
//          bloğu, bulunamazsa etiketli metin, ikisi de tanınmazsa ret.
//          Hiçbir üçüncü parti kütüphane kullanmıyor (ADR-0005).
// KALIP:   Chain of Responsibility (GoF, davranışsal) — iki kademe
//          sırayla deneniyor, ilk tanıyan sonucu üretiyor.

package domain

import (
	"encoding/json"
	"errors"
	"strings"
)

// ErrPasteUnrecognized, yapıştırılan metinde tanınan bir yapı yok.
//
// SESSİZCE SERBEST HALKAYA DÜŞMÜYOR: bu kutu yalnız dil notu için var,
// oraya tanınmayan bir metin gelirse kullanıcı yanlış kutuya
// yapıştırmıştır. Serbest yazının kendi yolu duruyor ("Açıklama ekle").
var ErrPasteUnrecognized = errors.New(
	"yapıştırılan metinde dil notu bulunamadı")

// MaxPasteRunes, ayrıştırılacak ham metnin üst sınırı.
//
// Dil notunun kendi sınırından (`MaxFormTurnRunes`) yüksek, çünkü ham
// metin Türkçe anlatımı da taşıyor; ayrıştırıldıktan sonra yalnız JSON
// kısmı kalıyor.
const MaxPasteRunes = 120_000

// pastedForm, yapıştırılan JSON'un gevşek karşılığı.
//
// İKİ ANAHTAR KÜMESİ: İngilizce adlar promptun ürettiği hâl; Türkçeleri
// kullanıcının elindeki eski ya da elle düzenlenmiş çıktılar için
// tanınıyor (design → karar 15). `json.Unmarshal` aynı alana iki ad
// bağlayamadığı için Türkçeler ayrı alanlara okunup birleştiriliyor.
type pastedForm struct {
	SchemaID string `json:"schemaId"`

	Text        string `json:"text"`
	Translation string `json:"translation"`
	Meaning     string `json:"meaning"`

	Sentence            string `json:"sentence"`
	SentenceTranslation string `json:"sentenceTranslation"`
	Sense               string `json:"sense"`
	Combined            string `json:"combined"`

	OtherSenses []string `json:"otherSenses"`

	Examples []struct {
		Text        string `json:"text"`
		Translation string `json:"translation"`
		// Türkçe karşılıklar
		TextAlias        string `json:"ingilizce"`
		TranslationAlias string `json:"turkce"`
	} `json:"examples"`

	Words []struct {
		Word  string `json:"word"`
		Sense string `json:"sense"`
		// Türkçe karşılıklar
		WordAlias  string `json:"sozcuk"`
		SenseAlias string `json:"anlam"`
	} `json:"words"`

	Entries []struct {
		Title    string `json:"title"`
		Question string `json:"question"`
		Answer   string `json:"answer"`
		// Türkçe karşılıklar
		TitleAlias    string `json:"baslik"`
		QuestionAlias string `json:"soru"`
		AnswerAlias   string `json:"cevap"`
	} `json:"entries"`

	// Türkçe anahtarlar — üst seviye.
	TextAlias                string `json:"ingilizce"`
	TranslationAlias         string `json:"ceviri"`
	MeaningAlias             string `json:"anlatim"`
	SentenceAlias            string `json:"cumle"`
	SentenceTranslationAlias string `json:"cumleTurkce"`
	SenseAlias               string `json:"anlam"`
	CombinedAlias            string `json:"birlesik"`

	OtherSensesAlias []string `json:"digerAnlamlar"`

	// Kayıtların Türkçe anahtarı.
	EntriesAlias []struct {
		TitleAlias    string `json:"baslik"`
		QuestionAlias string `json:"soru"`
		AnswerAlias   string `json:"cevap"`
	} `json:"kayitlar"`
}

// ParsePastedForm, yapıştırılan ham metni dil notuna çevirir.
//
// ŞEMAYI ÇAĞIRAN SÖYLÜYOR, yapıştırılan metin değil: kullanıcı kutuyu
// açarken cümle mi kelime mi seçmiş oluyor. Metnin içindeki `schemaId`
// yalnızca çağıranla UYUŞUYORSA bir şey ifade ediyor; uyuşmazsa
// çağıranınki geçerli, çünkü kullanıcının niyeti o.
func ParsePastedForm(schemaID, yapistirilan string) (Form, error) {
	if !ValidSchemaID(schemaID) {
		return Form{}, ErrSchemaInvalid
	}
	if strings.TrimSpace(yapistirilan) == "" {
		return Form{}, ErrPasteUnrecognized
	}
	if len([]rune(yapistirilan)) > MaxPasteRunes {
		return Form{}, ErrFormTooLong
	}

	// 1. kademe: JSON bloğu.
	if f, ok := parseJSONForm(schemaID, yapistirilan); ok {
		return ValidateForm(f)
	}

	// 2. kademe: etiketli metin.
	if f, ok := parseTaggedForm(schemaID, yapistirilan); ok {
		return ValidateForm(f)
	}

	return Form{}, ErrPasteUnrecognized
}

// parseJSONForm, metindeki JSON bloğunu bulup ayrıştırır.
func parseJSONForm(schemaID, text string) (Form, bool) {
	for _, candidate := range jsonCandidates(text) {
		var p pastedForm
		if err := json.Unmarshal([]byte(candidate), &p); err != nil {
			continue
		}
		f := p.toForm(schemaID)
		if formTasiyorMu(f) {
			return f, true
		}
	}
	return Form{}, false
}

// jsonAdaylari, metindeki olası JSON bloklarını döner.
//
// En DIŞTAKİ süslü parantez çiftinden başlıyor ve içe doğru daralıyor:
// dil modeli cevabın başına Türkçe anlatım koyuyor ve o anlatımda da süslü
// parantez geçebiliyor. Birden fazla aday denemek, tek bir tahmine
// güvenmekten sağlam.
func jsonCandidates(text string) []string {
	var candidates []string

	// Kod bloğu içindekiler önce: sohbet araçları JSON'u oraya koyuyor.
	for _, block := range codeBlocks(text) {
		if a := braceSpan(block); a != "" {
			candidates = append(candidates, a)
		}
	}
	if a := braceSpan(text); a != "" {
		candidates = append(candidates, a)
	}
	return candidates
}

// kodBloklari, üç ters tırnakla sınırlanmış blokların içeriğini döner.
func codeBlocks(text string) []string {
	const fence = "```"
	var blocks []string

	rest := text
	for {
		start := strings.Index(rest, fence)
		if start < 0 {
			return blocks
		}
		rest = rest[start+len(fence):]

		last := strings.Index(rest, fence)
		if last < 0 {
			return blocks
		}
		content := rest[:last]
		rest = rest[last+len(fence):]

		// İlk satır dil etiketi olabilir ("json"); süslü parantez
		// aramasını bozmuyor, olduğu gibi bırakılıyor.
		blocks = append(blocks, content)
	}
}

// susluAralik, metindeki ilk `{` ile son `}` arasını döner.
func braceSpan(text string) string {
	start := strings.Index(text, "{")
	last := strings.LastIndex(text, "}")
	if start < 0 || last <= start {
		return ""
	}
	return text[start : last+1]
}

// toForm, ayrıştırılan JSON'u şemaya göre dil notuna çevirir.
//
// Şemaya ait olmayan alanlar burada DOLDURULMUYOR bile; `ValidateForm`
// ayrıca temizliyor ama iki kat olması kasıtlı: biri biçimin, diğeri
// kuralın kapısı (ADR-0015).
func (p pastedForm) toForm(schemaID string) Form {
	f := Form{SchemaID: schemaID}

	switch schemaID {
	case SchemaSentence:
		f.Text = firstNonEmpty(p.Text, p.TextAlias)
		f.Translation = firstNonEmpty(p.Translation, p.TranslationAlias)
		f.Meaning = firstNonEmpty(p.Meaning, p.MeaningAlias)

	case SchemaWord:
		f.Sentence = firstNonEmpty(p.Sentence, p.SentenceAlias, p.TextAlias)
		f.SentenceTranslation = firstNonEmpty(p.SentenceTranslation, p.SentenceTranslationAlias, p.TranslationAlias)
		f.Sense = firstNonEmpty(p.Sense, p.SenseAlias)
		f.Combined = firstNonEmpty(p.Combined, p.CombinedAlias)

		f.OtherSenses = p.OtherSenses
		if len(f.OtherSenses) == 0 {
			f.OtherSenses = p.OtherSensesAlias
		}

		for _, e := range p.Examples {
			f.Examples = append(f.Examples, Example{
				Text:        firstNonEmpty(e.Text, e.TextAlias),
				Translation: firstNonEmpty(e.Translation, e.TranslationAlias),
			})
		}
		for _, w := range p.Words {
			f.Words = append(f.Words, WordSense{
				Word:  firstNonEmpty(w.Word, w.WordAlias),
				Sense: firstNonEmpty(w.Sense, w.SenseAlias),
			})
		}
	}

	for _, e := range p.Entries {
		f.Entries = append(f.Entries, Entry{
			Title:    firstNonEmpty(e.Title, e.TitleAlias),
			Question: firstNonEmpty(e.Question, e.QuestionAlias),
			Answer:   firstNonEmpty(e.Answer, e.AnswerAlias),
		})
	}
	for _, e := range p.EntriesAlias {
		f.Entries = append(f.Entries, Entry{
			Title:    e.TitleAlias,
			Question: e.QuestionAlias,
			Answer:   e.AnswerAlias,
		})
	}

	return f
}

// Etiketli metnin etiketleri. TÜRKÇE kalıyorlar: bu biçim kullanıcının
// gözüyle okunmak için var, kod adı değil (design → karar 15).
var taggedFields = map[string]string{
	"ceviri":      FieldTranslation,
	"anlatim":     FieldMeaning,
	"ingilizce":   FieldText,
	"cumle":       FieldSentence,
	"anlam":       FieldSense,
	"kelimeler":   FieldOtherSenses,
	"ornekler":    FieldExamples,
	"sozcukler":   FieldWords,
	"birlesik":    FieldCombined,
	"translation": FieldTranslation,
	"meaning":     FieldMeaning,
	"text":        FieldText,
	"sentence":    FieldSentence,
	"sense":       FieldSense,
}

// parseTaggedForm, `[etiket]` biçimli metni ayrıştırır.
//
// Kuyruk bu biçimde TAŞINMIYOR: soru-cevap listesi iç içe bir yapı ve
// düz etiketlerle temsil edilemiyor — JSON'un birinci kademe olmasının
// sebebi de bu. Etiketli metin yalnız BAŞ kısmını kurtarıyor.
func parseTaggedForm(schemaID, text string) (Form, bool) {
	fields := map[string]string{}

	var suAnki string
	var body []string

	end := func() {
		if suAnki == "" {
			return
		}
		value := strings.TrimSpace(strings.Join(body, "\n"))
		if value != "" {
			fields[suAnki] = value
		}
		suAnki = ""
		body = nil
	}

	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if name, ok := tagName(trimmed); ok {
			end()
			suAnki = name
			continue
		}
		if suAnki != "" {
			body = append(body, line)
		}
	}
	end()

	if len(fields) == 0 {
		return Form{}, false
	}

	f := Form{SchemaID: schemaID}
	valid := map[string]bool{}
	for _, a := range SchemaFields(schemaID) {
		valid[a] = true
	}

	for field, value := range fields {
		if !valid[field] {
			continue
		}
		switch field {
		case FieldText:
			f.Text = value
		case FieldTranslation:
			f.Translation = value
		case FieldMeaning:
			f.Meaning = value
		case FieldSentence:
			f.Sentence = value
		case FieldSentenceTranslation:
			f.SentenceTranslation = value
		case FieldSense:
			f.Sense = value
		case FieldCombined:
			f.Combined = value
		case FieldOtherSenses:
			f.OtherSenses = lines(value)
		case FieldExamples:
			for _, s := range lines(value) {
				f.Examples = append(f.Examples, Example{Text: s})
			}
		case FieldWords:
			for _, s := range lines(value) {
				word, sense := esitlikteBol(s)
				f.Words = append(f.Words, WordSense{Word: word, Sense: sense})
			}
		}
	}

	if !formTasiyorMu(f) {
		return Form{}, false
	}
	return f, true
}

// etiketAdi, `[ceviri]` biçimli bir satırdan alan adını çıkarır.
//
// Harf büyüklüğü için `strings.ToLower` KULLANILMIYOR (ADR-0034): etiket
// adları ASCII sabitler, o yüzden karşılaştırma `EqualFold` ile yapılıyor
// — bir tarafı ASCII sabit olan karşılaştırmada izin verilen yol bu.
func tagName(line string) (string, bool) {
	if len(line) < 3 || line[0] != '[' || line[len(line)-1] != ']' {
		return "", false
	}
	content := strings.TrimSpace(line[1 : len(line)-1])
	if content == "" {
		return "", false
	}
	for tag, field := range taggedFields {
		if strings.EqualFold(content, tag) {
			return field, true
		}
	}
	return "", false
}

// satirlar, çok satırlı bir alanı boş olmayan satırlara böler.
func lines(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		if k := strings.TrimSpace(line); k != "" {
			out = append(out, k)
		}
	}
	return out
}

// esitlikteBol, `kelime = anlam` satırını ikiye ayırır.
func esitlikteBol(s string) (string, string) {
	if i := strings.Index(s, "="); i >= 0 {
		return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+1:])
	}
	return strings.TrimSpace(s), ""
}

// ilkDolu, verilenlerden boş olmayan ilkini döner.
func firstNonEmpty(candidates ...string) string {
	for _, a := range candidates {
		if strings.TrimSpace(a) != "" {
			return a
		}
	}
	return ""
}

// formTasiyorMu, ayrıştırmanın gerçekten bir şey bulup bulmadığı.
//
// Boş bir kabuk "tanındı" sayılmıyor: `{}` yapıştırıldığında birinci
// kademe başarılı görünüp ikinci kademeyi engellerdi.
func formTasiyorMu(f Form) bool {
	return strings.TrimSpace(FormText(f)) != ""
}
