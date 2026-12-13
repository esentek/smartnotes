// ROL:     DOMAIN
//          Dil notunun kuralları: iki şema, baş alanları, soru-cevap
//          kuyruğu, kayıt grupları ve alan sırası. Hiçbir şey import
//          etmiyor (ADR-0005).
// KALIP:   -

package domain

import (
	"strings"
	"unicode/utf8"
)

// Şema kimlikleri. Sözlükteki adlar: cümle şeması · kelime şeması.
//
// Şemaları ÜRÜN tanımlıyor; kullanıcı kendi şemasını yazamıyor. İkisi de
// bir BAŞ ile bir KUYRUK taşıyor: baş şemaya özel, kuyruk ikisinde de
// aynı.
const (
	SchemaSentence = "sentence"
	SchemaWord     = "word"
)

// Baş alanlarının adları.
//
// SIRALAMA BU ADLARA BAĞLANIYOR, konuma değil. Sebebi tazeleme: dil notu
// yeniden yapıştırıldığında bütün alanlar yeniden yazılıyor ve konum
// bilgisi anlamını yitiriyor. Adlar şemadan geldiği için sabit.
const (
	FieldText                = "text"
	FieldTranslation         = "translation"
	FieldMeaning             = "meaning"
	FieldSentence            = "sentence"
	FieldSentenceTranslation = "sentenceTranslation"
	FieldSense               = "sense"
	FieldOtherSenses         = "otherSenses"
	FieldExamples            = "examples"
	FieldWords               = "words"
	FieldCombined            = "combined"
)

// MaxFormTurnRunes, bir dil notunun BÜTÜN alanlarının toplam karakter
// sınırı.
//
// Serbest halkanınkinin (`MaxTurnRunes`, 10.000) üç katı. Sebebi kuyruğun
// kümülatif olması: dil modeli her turda bütün kayıt listesini yeniden
// üretiyor ve kayıt başına kabaca 1.000-1.500 karakter düşüyor. 10.000'de
// kalsaydı yedinci derin soruda kullanıcı tam işi bitmişken duvara
// çarpardı ve elindeki çıktı kurtarılamazdı.
const MaxFormTurnRunes = 30_000

// MaxFormLabelRunes, dil notunun kullanıcı tarafından verilen adının
// karakter sınırı.
//
// Kısa: bu bir ad, bir açıklama değil. Parça başlığında tek satırda
// durmak zorunda.
const MaxFormLabelRunes = 80

// MaxEntriesPerForm, bir dil notundaki kayıt sayısı sınırı.
const MaxEntriesPerForm = 100

// MaxGroupsPerForm, bir dil notundaki grup sayısı sınırı.
const MaxGroupsPerForm = 20

// Example, kelime şemasındaki örnek cümle.
type Example struct {
	Text        string `json:"text" bson:"text"`
	Translation string `json:"translation,omitempty" bson:"translation,omitempty"`
}

// WordSense, çok sözcüklü deyimde tek bir sözcüğün kendi başına anlamı.
type WordSense struct {
	Word  string `json:"word" bson:"word"`
	Sense string `json:"sense,omitempty" bson:"sense,omitempty"`
}

// Entry, kuyruğun tek bir kaydı: kullanıcının sorusu ve modelin cevabı.
//
// SORU DA SAKLANIYOR. Cevap tek başına saklansaydı kullanıcı üç ay sonra
// ipliği okuduğunda cevabın NEYE cevap olduğunu bilemezdi.
//
// TÜRE AYRILMIYOR: `gramer`, `çeviri`, `anlam` diye ayrı alanlar yok.
// Kullanıcı hepsini sorabildiği için her soru aynı biçime giriyor;
// `gramer` adlı bir alan olsaydı soruların çoğu yanlış kutuya düşerdi.
type Entry struct {
	Title    string `json:"title,omitempty" bson:"title,omitempty"`
	Question string `json:"question" bson:"question"`
	Answer   string `json:"answer" bson:"answer"`
}

// EntryGroup, kullanıcının açtığı başlık ve altına topladığı kayıtlar.
//
// KAYITLARI SORU METNİYLE TUTUYOR, sıra numarasıyla değil. Kuyruk
// ekleme-sadece olduğu için indeks kural gereği kaymıyor; ama dil modeli
// bu kuralı çiğneyip bir kaydı atladığında indeksler sessizce kayar ve
// kayıtlar YANLIŞ GRUPTA görünürdü. Metne bağlı olunca aynı durumda
// gruptan düşüyorlar — yanlış göstermektense göstermemek doğru.
type EntryGroup struct {
	Title     string   `json:"title" bson:"title"`
	Questions []string `json:"questions,omitempty" bson:"questions,omitempty"`
}

// Form, bir dil notunun içeriği.
//
// TEK STRUCT, İKİ ŞEMA. Alanların bir kısmı cümle şemasına, bir kısmı
// kelime şemasına ait; kullanılmayanlar boş duruyor. İki ayrı struct
// yazmak Mongo tarafında iki ayrı alt belge, ayrıştırıcıda iki ayrı yol
// ve `Turn` içinde iki ayrı işaretçi demekti. Hangi alanın hangi şemaya
// ait olduğu `SchemaFields` ile zorlanıyor: şemasına ait olmayan alan
// doğrulamada ATILIYOR.
type Form struct {
	SchemaID string `json:"schemaId" bson:"schemaId"`

	// Label, kullanıcının dil notuna verdiği ad.
	//
	// KULLANICININ KENDİ İŞİ, dil modelinin değil: tazelemede taşınıyor,
	// yapıştırılan çıktıdan okunmuyor. Boşsa parça başlığında şema ve
	// kayıt sayısı görünüyor.
	Label string `json:"label,omitempty" bson:"label,omitempty"`

	// Cümle şemasının başı.
	Text        string `json:"text,omitempty" bson:"text,omitempty"`
	Translation string `json:"translation,omitempty" bson:"translation,omitempty"`
	Meaning     string `json:"meaning,omitempty" bson:"meaning,omitempty"`

	// Kelime şemasının başı.
	Sentence            string      `json:"sentence,omitempty" bson:"sentence,omitempty"`
	SentenceTranslation string      `json:"sentenceTranslation,omitempty" bson:"sentenceTranslation,omitempty"`
	Sense               string      `json:"sense,omitempty" bson:"sense,omitempty"`
	OtherSenses         []string    `json:"otherSenses,omitempty" bson:"otherSenses,omitempty"`
	Examples            []Example   `json:"examples,omitempty" bson:"examples,omitempty"`
	Words               []WordSense `json:"words,omitempty" bson:"words,omitempty"`
	Combined            string      `json:"combined,omitempty" bson:"combined,omitempty"`

	// Kuyruk: iki şemada da aynı.
	Entries []Entry      `json:"entries,omitempty" bson:"entries,omitempty"`
	Groups  []EntryGroup `json:"groups,omitempty" bson:"groups,omitempty"`

	// FieldOrder, baş kutularının kullanıcının verdiği sırası.
	// Boşsa ya da tanınmıyorsa şemanın varsayılan sırasına düşülüyor.
	FieldOrder []string `json:"fieldOrder,omitempty" bson:"fieldOrder,omitempty"`
}

// ValidSchemaID, şema kimliğinin tanınıp tanınmadığı.
func ValidSchemaID(s string) bool {
	return s == SchemaSentence || s == SchemaWord
}

// SchemaFields, bir şemanın baş alanlarını VARSAYILAN SIRASIYLA döner.
//
// Cümle şemasının sırası okuma sırası: önce metnin kendisi, sonra ne
// dediği, sonra neden öyle dediği.
func SchemaFields(schemaID string) []string {
	switch schemaID {
	case SchemaSentence:
		return []string{FieldText, FieldTranslation, FieldMeaning}
	case SchemaWord:
		return []string{
			FieldSentence,
			FieldSentenceTranslation,
			FieldSense,
			FieldOtherSenses,
			FieldExamples,
			FieldWords,
			FieldCombined,
		}
	default:
		return nil
	}
}

// NormalizeFieldOrder, saklanacak alan sırasını üretir.
//
// Şemada olmayan ad ATILIYOR, eksik kalan alanlar varsayılan sırasındaki
// yerlerinden SONA ekleniyor. Böylece sıra her zaman şemanın bütün
// alanlarını tam olarak bir kez taşıyor ve çizim tarafının eksik alan
// derdi olmuyor.
//
// Sıra verilmemişse ya da hiçbir adı tanınmıyorsa varsayılana düşülüyor.
func NormalizeFieldOrder(schemaID string, verilen []string) []string {
	alanlar := SchemaFields(schemaID)
	if len(alanlar) == 0 {
		return nil
	}

	gecerli := make(map[string]bool, len(alanlar))
	for _, a := range alanlar {
		gecerli[a] = true
	}

	sira := make([]string, 0, len(alanlar))
	kondu := make(map[string]bool, len(alanlar))
	for _, a := range verilen {
		if gecerli[a] && !kondu[a] {
			sira = append(sira, a)
			kondu[a] = true
		}
	}
	if len(sira) == 0 {
		return alanlar
	}
	for _, a := range alanlar {
		if !kondu[a] {
			sira = append(sira, a)
		}
	}
	return sira
}

// FormText, dil notunun BÜTÜN metnini tek dizgede döner.
//
// İki yerde kullanılıyor: uzunluk sınırı ve aranabilir metin. İkisi aynı
// kaynaktan okunmak zorunda, yoksa sınırın saydığı ile aramanın gördüğü
// ayrı düşerdi.
func FormText(f Form) string {
	var b strings.Builder

	yaz := func(s string) {
		if strings.TrimSpace(s) == "" {
			return
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(s)
	}

	yaz(f.Label)

	yaz(f.Text)
	yaz(f.Translation)
	yaz(f.Meaning)

	yaz(f.Sentence)
	yaz(f.SentenceTranslation)
	yaz(f.Sense)
	for _, s := range f.OtherSenses {
		yaz(s)
	}
	for _, e := range f.Examples {
		yaz(e.Text)
		yaz(e.Translation)
	}
	for _, w := range f.Words {
		yaz(w.Word)
		yaz(w.Sense)
	}
	yaz(f.Combined)

	for _, e := range f.Entries {
		yaz(e.Title)
		yaz(e.Question)
		yaz(e.Answer)
	}
	for _, g := range f.Groups {
		yaz(g.Title)
	}

	return b.String()
}

// ValidateForm, dil notunu doğrular ve saklanacak hâlini döner.
//
// ŞEMASINA AİT OLMAYAN ALAN ATILIYOR, hata döndürülmüyor: yapıştırılan
// çıktı dil modelinden geliyor ve fazladan bir alan yüzünden bütün kaydı
// reddetmek, kullanıcının elindeki çalışmayı kaybettirirdi. Aynı ilke
// gövdenin beyaz listesinde de var (ADR-0032).
func ValidateForm(f Form) (Form, error) {
	if !ValidSchemaID(f.SchemaID) {
		return Form{}, ErrSchemaInvalid
	}

	temiz := Form{SchemaID: f.SchemaID}

	temiz.Label = strings.TrimSpace(f.Label)
	if utf8.RuneCountInString(temiz.Label) > MaxFormLabelRunes {
		return Form{}, ErrFormLabelTooLong
	}

	switch f.SchemaID {
	case SchemaSentence:
		temiz.Text = strings.TrimSpace(f.Text)
		temiz.Translation = strings.TrimSpace(f.Translation)
		temiz.Meaning = strings.TrimSpace(f.Meaning)
	case SchemaWord:
		temiz.Sentence = strings.TrimSpace(f.Sentence)
		temiz.SentenceTranslation = strings.TrimSpace(f.SentenceTranslation)
		temiz.Sense = strings.TrimSpace(f.Sense)
		temiz.Combined = strings.TrimSpace(f.Combined)

		for _, s := range f.OtherSenses {
			if k := strings.TrimSpace(s); k != "" {
				temiz.OtherSenses = append(temiz.OtherSenses, k)
			}
		}
		for _, e := range f.Examples {
			metin := strings.TrimSpace(e.Text)
			if metin == "" {
				continue
			}
			temiz.Examples = append(temiz.Examples, Example{
				Text:        metin,
				Translation: strings.TrimSpace(e.Translation),
			})
		}
		for _, w := range f.Words {
			sozcuk := strings.TrimSpace(w.Word)
			if sozcuk == "" {
				continue
			}
			temiz.Words = append(temiz.Words, WordSense{
				Word:  sozcuk,
				Sense: strings.TrimSpace(w.Sense),
			})
		}
	}

	// Kuyruk: sorusu ya da cevabı olmayan kayıt atılıyor.
	for _, e := range f.Entries {
		soru := strings.TrimSpace(e.Question)
		cevap := strings.TrimSpace(e.Answer)
		if soru == "" || cevap == "" {
			continue
		}
		temiz.Entries = append(temiz.Entries, Entry{
			Title:    strings.TrimSpace(e.Title),
			Question: soru,
			Answer:   cevap,
		})
	}
	if len(temiz.Entries) > MaxEntriesPerForm {
		return Form{}, ErrTooManyEntries
	}

	temiz.Groups = normalizeGroups(temiz.Entries, f.Groups)
	if len(temiz.Groups) > MaxGroupsPerForm {
		return Form{}, ErrTooManyGroups
	}

	temiz.FieldOrder = NormalizeFieldOrder(f.SchemaID, f.FieldOrder)

	metin := FormText(temiz)
	if strings.TrimSpace(metin) == "" {
		return Form{}, ErrTurnEmpty
	}
	if utf8.RuneCountInString(metin) > MaxFormTurnRunes {
		return Form{}, ErrFormTooLong
	}

	return temiz, nil
}

// normalizeGroups, grupları var olan kayıtlara göre temizler.
//
// Üç kural:
//
//  1. Kuyrukta karşılığı olmayan soru metni gruptan DÜŞER.
//  2. Bir kayıt en fazla bir grupta bulunur; ikinci grup onu almaz.
//  3. Hiç kaydı kalmayan grup atılır — boş başlık gösterilmez.
func normalizeGroups(kayitlar []Entry, gruplar []EntryGroup) []EntryGroup {
	if len(gruplar) == 0 {
		return nil
	}

	var mevcut map[string]bool
	if len(kayitlar) > 0 {
		mevcut = make(map[string]bool, len(kayitlar))
		for _, k := range kayitlar {
			mevcut[k.Question] = true
		}
	}

	alinan := map[string]bool{}
	var temiz []EntryGroup

	for _, g := range gruplar {
		baslik := strings.TrimSpace(g.Title)
		if baslik == "" {
			continue
		}

		var sorular []string
		for _, s := range g.Questions {
			soru := strings.TrimSpace(s)
			if soru == "" || !mevcut[soru] || alinan[soru] {
				continue
			}
			alinan[soru] = true
			sorular = append(sorular, soru)
		}
		if len(sorular) == 0 {
			continue
		}
		temiz = append(temiz, EntryGroup{Title: baslik, Questions: sorular})
	}
	return temiz
}
