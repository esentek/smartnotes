// language_note.go testleri: iki şemanın baş alanları, şemasına
// ait olmayan alanın atılması, kuyruk, kayıt grupları, alan ve
// parça sırası, dil notunun karakter sınırı.

package domain_test

import (
	"errors"
	"strings"
	"testing"

	"smartnots/modules/notes/internal/domain"
)

// sentenceForm, cümle şemasında geçerli bir dil notu.
func sentenceForm() domain.Form {
	return domain.Form{
		SchemaID:    domain.SchemaSentence,
		Text:        "aggregate is a cluster of domain objects",
		Translation: "aggregate, alan nesnelerinin bir kümesidir",
		Meaning:     "Bir sınır içinde birlikte tutulan nesneler bütünü.",
	}
}

// wordForm, kelime şemasında geçerli bir dil notu.
func wordForm() domain.Form {
	return domain.Form{
		SchemaID:            domain.SchemaWord,
		Sentence:            "aggregate is a cluster of domain objects",
		SentenceTranslation: "aggregate, alan nesnelerinin bir kümesidir",
		Sense:               "küme, bütün",
		OtherSenses:         []string{"toplam", "yığışmak"},
		Examples: []domain.Example{
			{Text: "an aggregate of data", Translation: "bir veri kümesi"},
		},
	}
}

// entry, kuyruğa tek bir soru-cevap.
func entry(title, question, answer string) domain.Entry {
	return domain.Entry{Title: title, Question: question, Answer: answer}
}

// --- Şema ---

func TestValidateFormRejectsUnknownSchema(t *testing.T) {
	f := sentenceForm()
	f.SchemaID = "uydurma"

	if _, err := domain.ValidateForm(f); !errors.Is(err, domain.ErrSchemaInvalid) {
		t.Errorf("tanınmayan şema kabul edildi, hata: %v", err)
	}
}

func TestValidateFormAcceptsBothSchemas(t *testing.T) {
	for _, f := range []domain.Form{sentenceForm(), wordForm()} {
		got, err := domain.ValidateForm(f)
		if err != nil {
			t.Fatalf("%s reddedildi: %v", f.SchemaID, err)
		}
		if got.SchemaID != f.SchemaID {
			t.Errorf("şema değişti: %q -> %q", f.SchemaID, got.SchemaID)
		}
	}
}

// --- Şemasına ait olmayan alan ---

func TestValidateFormDropsFieldsFromOtherSchema(t *testing.T) {
	// Yapıştırılan çıktı dil modelinden geliyor; fazladan bir alan
	// yüzünden bütün kaydı reddetmek kullanıcının çalışmasını
	// kaybettirirdi (ADR-0032'deki ilkenin aynısı).
	f := sentenceForm()
	f.Sense = "kelime şemasının alanı"
	f.Words = []domain.WordSense{{Word: "cluster", Sense: "küme"}}

	got, err := domain.ValidateForm(f)
	if err != nil {
		t.Fatal(err)
	}
	if got.Sense != "" || len(got.Words) != 0 {
		t.Errorf("başka şemanın alanları atılmadı: sense=%q words=%v",
			got.Sense, got.Words)
	}
	if got.Text == "" {
		t.Error("kendi alanları da gitti")
	}
}

func TestValidateFormAcceptsMissingHeadField(t *testing.T) {
	f := sentenceForm()
	f.Meaning = ""

	got, err := domain.ValidateForm(f)
	if err != nil {
		t.Fatal(err)
	}
	if got.Meaning != "" {
		t.Errorf("boş alan uyduruldu: %q", got.Meaning)
	}
}

func TestValidateFormRejectsEmptyForm(t *testing.T) {
	if _, err := domain.ValidateForm(domain.Form{SchemaID: domain.SchemaSentence}); !errors.Is(err, domain.ErrTurnEmpty) {
		t.Error("tamamen boş dil notu kabul edildi")
	}
}

// --- Çok sözcüklü deyim ---

func TestValidateFormKeepsWordsAndCombined(t *testing.T) {
	f := wordForm()
	f.Words = []domain.WordSense{
		{Word: "cluster", Sense: "küme"},
		{Word: "of", Sense: "-in"},
	}
	f.Combined = "bir şeyin kümesi"

	got, err := domain.ValidateForm(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Words) != 2 {
		t.Fatalf("sözcükler kayboldu: %v", got.Words)
	}
	if got.Combined != "bir şeyin kümesi" {
		t.Errorf("birleşik anlam kayboldu: %q", got.Combined)
	}
}

func TestValidateFormDropsWordWithoutName(t *testing.T) {
	f := wordForm()
	f.Words = []domain.WordSense{{Word: "   ", Sense: "boş sözcük"}}

	got, err := domain.ValidateForm(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Words) != 0 {
		t.Errorf("adsız sözcük saklandı: %v", got.Words)
	}
}

// --- Kuyruk ---

func TestValidateFormKeepsEntriesInOrder(t *testing.T) {
	f := sentenceForm()
	f.Entries = []domain.Entry{
		entry("of edatı", "neden of alıyor", "çünkü ..."),
		entry("is a yapısı", "is a nedir", "çünkü ..."),
	}

	got, err := domain.ValidateForm(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Entries) != 2 {
		t.Fatalf("kayıt sayısı: %d", len(got.Entries))
	}
	if got.Entries[0].Question != "neden of alıyor" {
		t.Errorf("kayıt sırası bozuldu: %q", got.Entries[0].Question)
	}
	if got.Entries[0].Title != "of edatı" {
		t.Errorf("başlık kayboldu: %q", got.Entries[0].Title)
	}
}

func TestValidateFormDropsHalfEntry(t *testing.T) {
	f := sentenceForm()
	f.Entries = []domain.Entry{
		entry("", "soru var cevap yok", ""),
		entry("", "", "cevap var soru yok"),
		entry("", "ikisi de var", "cevap"),
	}

	got, err := domain.ValidateForm(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Entries) != 1 {
		t.Fatalf("yarım kayıtlar saklandı: %v", got.Entries)
	}
}

func TestValidateFormAcceptsFormWithoutEntries(t *testing.T) {
	got, err := domain.ValidateForm(sentenceForm())
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Entries) != 0 {
		t.Errorf("kayıt uyduruldu: %v", got.Entries)
	}
}

// --- Gruplar ---

func TestValidateFormKeepsGroups(t *testing.T) {
	f := sentenceForm()
	f.Entries = []domain.Entry{
		entry("", "neden of alıyor", "..."),
		entry("", "nasıl çevrilmiş", "..."),
	}
	f.Groups = []domain.EntryGroup{
		{Title: "Gramer", Questions: []string{"neden of alıyor"}},
		{Title: "Çeviri", Questions: []string{"nasıl çevrilmiş"}},
	}

	got, err := domain.ValidateForm(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Groups) != 2 {
		t.Fatalf("grup sayısı: %d", len(got.Groups))
	}
	if got.Groups[0].Title != "Gramer" {
		t.Errorf("grup sırası bozuldu: %q", got.Groups[0].Title)
	}
}

func TestValidateFormDropsGroupedQuestionThatNoLongerExists(t *testing.T) {
	// Tazelemenin asıl sınavı: dil modeli bir kaydı atlarsa o soru
	// gruptan DÜŞER. İndekse bağlı olsaydı yerine başka bir kayıt
	// geçer ve YANLIŞ grupta görünürdü.
	f := sentenceForm()
	f.Entries = []domain.Entry{entry("", "duran soru", "...")}
	f.Groups = []domain.EntryGroup{
		{Title: "Gramer", Questions: []string{"duran soru", "kaybolan soru"}},
	}

	got, err := domain.ValidateForm(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Groups) != 1 {
		t.Fatalf("grup sayısı: %d", len(got.Groups))
	}
	if len(got.Groups[0].Questions) != 1 || got.Groups[0].Questions[0] != "duran soru" {
		t.Errorf("kaybolan soru gruptan düşmedi: %v", got.Groups[0].Questions)
	}
}

func TestValidateFormPutsEntryInAtMostOneGroup(t *testing.T) {
	f := sentenceForm()
	f.Entries = []domain.Entry{entry("", "tek soru", "...")}
	f.Groups = []domain.EntryGroup{
		{Title: "Birinci", Questions: []string{"tek soru"}},
		{Title: "İkinci", Questions: []string{"tek soru"}},
	}

	got, err := domain.ValidateForm(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Groups) != 1 {
		t.Fatalf("kayıt iki gruba birden girdi: %v", got.Groups)
	}
	if got.Groups[0].Title != "Birinci" {
		t.Errorf("ilk grup değil ikincisi aldı: %q", got.Groups[0].Title)
	}
}

func TestValidateFormDropsEmptyGroup(t *testing.T) {
	f := sentenceForm()
	f.Entries = []domain.Entry{entry("", "duran soru", "...")}
	f.Groups = []domain.EntryGroup{
		{Title: "Boş kalan", Questions: []string{"olmayan soru"}},
		{Title: "   ", Questions: []string{"duran soru"}},
	}

	got, err := domain.ValidateForm(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Groups) != 0 {
		t.Errorf("boş grup saklandı: %v", got.Groups)
	}
}

// --- Alan sırası ---

func TestSchemaFieldsDefaultOrder(t *testing.T) {
	got := domain.SchemaFields(domain.SchemaSentence)
	requested := []string{domain.FieldText, domain.FieldTranslation, domain.FieldMeaning}

	if len(got) != len(requested) {
		t.Fatalf("alan sayısı: %d", len(got))
	}
	for i := range requested {
		if got[i] != requested[i] {
			t.Errorf("%d. alan %q, beklenen %q", i, got[i], requested[i])
		}
	}
}

func TestNormalizeFieldOrderKeepsUserOrder(t *testing.T) {
	got := domain.NormalizeFieldOrder(domain.SchemaSentence,
		[]string{domain.FieldTranslation, domain.FieldText})

	if got[0] != domain.FieldTranslation || got[1] != domain.FieldText {
		t.Errorf("kullanıcının sırası korunmadı: %v", got)
	}
	if len(got) != 3 || got[2] != domain.FieldMeaning {
		t.Errorf("eksik alan sona eklenmedi: %v", got)
	}
}

func TestNormalizeFieldOrderFallsBackToDefault(t *testing.T) {
	for name, given := range map[string][]string{
		"boş":        nil,
		"tanınmayan": {"uydurma", "başka"},
	} {
		got := domain.NormalizeFieldOrder(domain.SchemaSentence, given)
		if len(got) != 3 || got[0] != domain.FieldText {
			t.Errorf("%s: varsayılana düşmedi: %v", name, got)
		}
	}
}

func TestNormalizeFieldOrderDropsUnknownField(t *testing.T) {
	got := domain.NormalizeFieldOrder(domain.SchemaSentence,
		[]string{domain.FieldMeaning, "uydurma", domain.FieldSense})

	for _, a := range got {
		if a == "uydurma" || a == domain.FieldSense {
			t.Errorf("şemada olmayan alan sırada kaldı: %v", got)
		}
	}
	if got[0] != domain.FieldMeaning {
		t.Errorf("geçerli ad düştü: %v", got)
	}
}

func TestValidateFormStoresFieldOrder(t *testing.T) {
	f := sentenceForm()
	f.FieldOrder = []string{domain.FieldMeaning, domain.FieldText}

	got, err := domain.ValidateForm(f)
	if err != nil {
		t.Fatal(err)
	}
	if got.FieldOrder[0] != domain.FieldMeaning {
		t.Errorf("alan sırası saklanmadı: %v", got.FieldOrder)
	}
}

// --- Parça sırası ---

func TestNormalizePartOrderKeepsUserOrder(t *testing.T) {
	got := domain.NormalizePartOrder([]string{domain.PartForm, domain.PartTags})

	if got[0] != domain.PartForm || got[1] != domain.PartTags {
		t.Errorf("kullanıcının sırası korunmadı: %v", got)
	}
	if len(got) != 3 || got[2] != domain.PartFree {
		t.Errorf("eksik parça sona eklenmedi: %v", got)
	}
}

func TestNormalizePartOrderFallsBackToDefault(t *testing.T) {
	for name, given := range map[string][]string{
		"boş":        nil,
		"tanınmayan": {"bölüm", "uydurma"},
	} {
		got := domain.NormalizePartOrder(given)
		if len(got) != 3 || got[0] != domain.PartTags {
			t.Errorf("%s: varsayılana düşmedi: %v", name, got)
		}
	}
}

// --- Sınır ---

func TestValidateFormAcceptsLongerThanFreeTurnLimit(t *testing.T) {
	// Serbest halka sınırını aşıyor ama dil notu sınırının altında:
	// kümülatif kuyruk tam burada yaşıyor.
	f := sentenceForm()
	f.Entries = []domain.Entry{
		entry("uzun", "soru", strings.Repeat("a", domain.MaxTurnRunes+500)),
	}

	if _, err := domain.ValidateForm(f); err != nil {
		t.Errorf("serbest halka sınırını aşan dil notu reddedildi: %v", err)
	}
}

func TestValidateFormRejectsOverFormLimit(t *testing.T) {
	f := sentenceForm()
	f.Entries = []domain.Entry{
		entry("", "soru", strings.Repeat("a", domain.MaxFormTurnRunes+1)),
	}

	if _, err := domain.ValidateForm(f); !errors.Is(err, domain.ErrFormTooLong) {
		t.Errorf("sınırı aşan dil notu kabul edildi, hata: %v", err)
	}
}

func TestValidateFormCountsRunesNotBytes(t *testing.T) {
	// Türkçe harfler çok baytlı: bayt sayılsaydı sınır erken dolardı.
	f := sentenceForm()
	f.Entries = []domain.Entry{
		entry("", "soru", strings.Repeat("ğ", domain.MaxFormTurnRunes-200)),
	}

	if _, err := domain.ValidateForm(f); err != nil {
		t.Errorf("karakter yerine bayt sayılmış: %v", err)
	}
}

// --- Halka olarak doğrulama ---

func TestValidateTurnAcceptsFormTurn(t *testing.T) {
	f := sentenceForm()
	turn := domain.Turn{ID: "a", Seq: 1, Kind: domain.TurnKindForm, Form: &f}

	got, err := domain.ValidateTurn(turn)
	if err != nil {
		t.Fatal(err)
	}
	if got.Form == nil {
		t.Fatal("dil notu kayboldu")
	}
	if got.Form.Text != f.Text {
		t.Errorf("içerik bozuldu: %q", got.Form.Text)
	}
	if len(got.Payload.Content) != 0 {
		t.Error("dil notuna belge yapıştırıldı")
	}
}

// --- Arama metni ---

func TestAnnotationSearchTextIncludesFormFields(t *testing.T) {
	// `PlainText` dil notunu boş görür; aranabilir metin onun alanlarını
	// ayrıca gezmezse içerik SESSİZCE aranamaz olurdu.
	f := sentenceForm()
	f.Entries = []domain.Entry{entry("of edatı", "neden of alıyor", "ilgi kurar")}

	a := domain.Annotation{
		ID:           id1,
		SelectedText: "aggregate is a cluster",
		Turns: []domain.Turn{
			{ID: "t1", Seq: 1, Kind: domain.TurnKindForm, Form: &f},
		},
	}

	text := domain.AnnotationSearchText(a)
	for _, wanted := range []string{
		"alan nesnelerinin", // baş
		"ilgi kurar",        // kaydın cevabı
		"neden of alıyor",   // kaydın sorusu
		"of edatı",          // kaydın başlığı
	} {
		if !strings.Contains(text, wanted) {
			t.Errorf("aranabilir metinde yok: %q", wanted)
		}
	}
}

// --- Dil notunu bulma ---

func TestFormTurnFindsTheSingleFormTurn(t *testing.T) {
	f := sentenceForm()
	a := domain.Annotation{
		ID: id1,
		Turns: []domain.Turn{
			freeTurn("kendi yazdığım"),
			{ID: "t2", Seq: 2, Kind: domain.TurnKindForm, Form: &f},
		},
	}

	got := domain.FormTurn(a)
	if got == nil {
		t.Fatal("dil notu bulunamadı")
	}
	if got.Seq != 2 {
		t.Errorf("yanlış halka döndü: seq=%d", got.Seq)
	}
}

func TestFormTurnReturnsNilWhenThereIsNone(t *testing.T) {
	a := domain.Annotation{ID: id1, Turns: []domain.Turn{freeTurn("yalnız yazı")}}

	if domain.FormTurn(a) != nil {
		t.Error("olmayan dil notu bulundu")
	}
}

// --- Kullanıcının verdiği ad ---

func TestValidateFormKeepsLabel(t *testing.T) {
	f := sentenceForm()
	f.Label = "  \"cluster of\" kalıbı  "

	got, err := domain.ValidateForm(f)
	if err != nil {
		t.Fatal(err)
	}
	if got.Label != `"cluster of" kalıbı` {
		t.Errorf("ad kırpılmadı ya da bozuldu: %q", got.Label)
	}
}

func TestValidateFormRejectsTooLongLabel(t *testing.T) {
	f := sentenceForm()
	f.Label = strings.Repeat("a", domain.MaxFormLabelRunes+1)

	if _, err := domain.ValidateForm(f); !errors.Is(err, domain.ErrFormLabelTooLong) {
		t.Errorf("uzun ad kabul edildi, hata: %v", err)
	}
}

func TestFormLabelIsSearchable(t *testing.T) {
	// Ad kullanıcının kendi yazdığı metin; aranabilir olmazsa kendi
	// verdiği adla kendi notunu bulamazdı.
	f := sentenceForm()
	f.Label = "cluster kalıbı"

	a := domain.Annotation{
		ID:           id1,
		SelectedText: "aggregate is a cluster",
		Turns: []domain.Turn{
			{ID: "t1", Seq: 1, Kind: domain.TurnKindForm, Form: &f},
		},
	}

	if !strings.Contains(domain.AnnotationSearchText(a), "cluster kalıbı") {
		t.Error("ad aranabilir metne girmedi")
	}
}

func TestValidateFormAcceptsEmptyLabel(t *testing.T) {
	got, err := domain.ValidateForm(sentenceForm())
	if err != nil {
		t.Fatal(err)
	}
	if got.Label != "" {
		t.Errorf("ad uyduruldu: %q", got.Label)
	}
}
