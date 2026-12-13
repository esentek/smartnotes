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
		Ingilizce string `json:"ingilizce"`
		Turkce    string `json:"turkce"`
	} `json:"examples"`

	Words []struct {
		Word  string `json:"word"`
		Sense string `json:"sense"`
		// Türkçe karşılıklar
		Sozcuk string `json:"sozcuk"`
		Anlam  string `json:"anlam"`
	} `json:"words"`

	Entries []struct {
		Title    string `json:"title"`
		Question string `json:"question"`
		Answer   string `json:"answer"`
		// Türkçe karşılıklar
		Baslik string `json:"baslik"`
		Soru   string `json:"soru"`
		Cevap  string `json:"cevap"`
	} `json:"entries"`

	// Türkçe anahtarlar — üst seviye.
	Ingilizce   string `json:"ingilizce"`
	Ceviri      string `json:"ceviri"`
	Anlatim     string `json:"anlatim"`
	Cumle       string `json:"cumle"`
	CumleTurkce string `json:"cumleTurkce"`
	Anlam       string `json:"anlam"`
	Birlesik    string `json:"birlesik"`

	DigerAnlamlar []string `json:"digerAnlamlar"`

	// Kayıtların Türkçe anahtarı.
	Kayitlar []struct {
		Baslik string `json:"baslik"`
		Soru   string `json:"soru"`
		Cevap  string `json:"cevap"`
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
func parseJSONForm(schemaID, metin string) (Form, bool) {
	for _, aday := range jsonAdaylari(metin) {
		var p pastedForm
		if err := json.Unmarshal([]byte(aday), &p); err != nil {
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
func jsonAdaylari(metin string) []string {
	var adaylar []string

	// Kod bloğu içindekiler önce: sohbet araçları JSON'u oraya koyuyor.
	for _, blok := range kodBloklari(metin) {
		if a := susluAralik(blok); a != "" {
			adaylar = append(adaylar, a)
		}
	}
	if a := susluAralik(metin); a != "" {
		adaylar = append(adaylar, a)
	}
	return adaylar
}

// kodBloklari, üç ters tırnakla sınırlanmış blokların içeriğini döner.
func kodBloklari(metin string) []string {
	const cit = "```"
	var bloklar []string

	kalan := metin
	for {
		bas := strings.Index(kalan, cit)
		if bas < 0 {
			return bloklar
		}
		kalan = kalan[bas+len(cit):]

		son := strings.Index(kalan, cit)
		if son < 0 {
			return bloklar
		}
		icerik := kalan[:son]
		kalan = kalan[son+len(cit):]

		// İlk satır dil etiketi olabilir ("json"); süslü parantez
		// aramasını bozmuyor, olduğu gibi bırakılıyor.
		bloklar = append(bloklar, icerik)
	}
}

// susluAralik, metindeki ilk `{` ile son `}` arasını döner.
func susluAralik(metin string) string {
	bas := strings.Index(metin, "{")
	son := strings.LastIndex(metin, "}")
	if bas < 0 || son <= bas {
		return ""
	}
	return metin[bas : son+1]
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
		f.Text = ilkDolu(p.Text, p.Ingilizce)
		f.Translation = ilkDolu(p.Translation, p.Ceviri)
		f.Meaning = ilkDolu(p.Meaning, p.Anlatim)

	case SchemaWord:
		f.Sentence = ilkDolu(p.Sentence, p.Cumle, p.Ingilizce)
		f.SentenceTranslation = ilkDolu(p.SentenceTranslation, p.CumleTurkce, p.Ceviri)
		f.Sense = ilkDolu(p.Sense, p.Anlam)
		f.Combined = ilkDolu(p.Combined, p.Birlesik)

		f.OtherSenses = p.OtherSenses
		if len(f.OtherSenses) == 0 {
			f.OtherSenses = p.DigerAnlamlar
		}

		for _, e := range p.Examples {
			f.Examples = append(f.Examples, Example{
				Text:        ilkDolu(e.Text, e.Ingilizce),
				Translation: ilkDolu(e.Translation, e.Turkce),
			})
		}
		for _, w := range p.Words {
			f.Words = append(f.Words, WordSense{
				Word:  ilkDolu(w.Word, w.Sozcuk),
				Sense: ilkDolu(w.Sense, w.Anlam),
			})
		}
	}

	for _, e := range p.Entries {
		f.Entries = append(f.Entries, Entry{
			Title:    ilkDolu(e.Title, e.Baslik),
			Question: ilkDolu(e.Question, e.Soru),
			Answer:   ilkDolu(e.Answer, e.Cevap),
		})
	}
	for _, e := range p.Kayitlar {
		f.Entries = append(f.Entries, Entry{
			Title:    e.Baslik,
			Question: e.Soru,
			Answer:   e.Cevap,
		})
	}

	return f
}

// Etiketli metnin etiketleri. TÜRKÇE kalıyorlar: bu biçim kullanıcının
// gözüyle okunmak için var, kod adı değil (design → karar 15).
var etiketAlanlari = map[string]string{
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
func parseTaggedForm(schemaID, metin string) (Form, bool) {
	alanlar := map[string]string{}

	var suAnki string
	var govde []string

	bitir := func() {
		if suAnki == "" {
			return
		}
		deger := strings.TrimSpace(strings.Join(govde, "\n"))
		if deger != "" {
			alanlar[suAnki] = deger
		}
		suAnki = ""
		govde = nil
	}

	for _, satir := range strings.Split(metin, "\n") {
		kirpik := strings.TrimSpace(satir)
		if ad, ok := etiketAdi(kirpik); ok {
			bitir()
			suAnki = ad
			continue
		}
		if suAnki != "" {
			govde = append(govde, satir)
		}
	}
	bitir()

	if len(alanlar) == 0 {
		return Form{}, false
	}

	f := Form{SchemaID: schemaID}
	gecerli := map[string]bool{}
	for _, a := range SchemaFields(schemaID) {
		gecerli[a] = true
	}

	for alan, deger := range alanlar {
		if !gecerli[alan] {
			continue
		}
		switch alan {
		case FieldText:
			f.Text = deger
		case FieldTranslation:
			f.Translation = deger
		case FieldMeaning:
			f.Meaning = deger
		case FieldSentence:
			f.Sentence = deger
		case FieldSentenceTranslation:
			f.SentenceTranslation = deger
		case FieldSense:
			f.Sense = deger
		case FieldCombined:
			f.Combined = deger
		case FieldOtherSenses:
			f.OtherSenses = satirlar(deger)
		case FieldExamples:
			for _, s := range satirlar(deger) {
				f.Examples = append(f.Examples, Example{Text: s})
			}
		case FieldWords:
			for _, s := range satirlar(deger) {
				sozcuk, anlam := esitlikteBol(s)
				f.Words = append(f.Words, WordSense{Word: sozcuk, Sense: anlam})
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
func etiketAdi(satir string) (string, bool) {
	if len(satir) < 3 || satir[0] != '[' || satir[len(satir)-1] != ']' {
		return "", false
	}
	icerik := strings.TrimSpace(satir[1 : len(satir)-1])
	if icerik == "" {
		return "", false
	}
	for etiket, alan := range etiketAlanlari {
		if strings.EqualFold(icerik, etiket) {
			return alan, true
		}
	}
	return "", false
}

// satirlar, çok satırlı bir alanı boş olmayan satırlara böler.
func satirlar(s string) []string {
	var cikti []string
	for _, satir := range strings.Split(s, "\n") {
		if k := strings.TrimSpace(satir); k != "" {
			cikti = append(cikti, k)
		}
	}
	return cikti
}

// esitlikteBol, `kelime = anlam` satırını ikiye ayırır.
func esitlikteBol(s string) (string, string) {
	if i := strings.Index(s, "="); i >= 0 {
		return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+1:])
	}
	return strings.TrimSpace(s), ""
}

// ilkDolu, verilenlerden boş olmayan ilkini döner.
func ilkDolu(adaylar ...string) string {
	for _, a := range adaylar {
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
