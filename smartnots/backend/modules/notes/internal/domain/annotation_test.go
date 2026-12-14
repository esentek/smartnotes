// annotation.go testleri: kimlik biçimi, halka ve etiket
// kuralları, gövdedeki işaretlerin kesişme ve bölünme denetimi,
// gövde-kayıt uzlaştırması.

package domain_test

import (
	"errors"
	"strings"
	"testing"

	"smartnots/modules/notes/internal/domain"
)

// Gerçek biçimde iki açıklama kimliği: 24 küçük harf onaltılık karakter.
const (
	id1 = "6756a1b2c3d4e5f607182930"
	id2 = "6756a1b2c3d4e5f607182931"
)

// mark, verilen kimlikle bir açıklama işareti kurar.
func mark(id string) domain.Mark {
	return domain.Mark{Type: "annotation", Attrs: domain.MarkAttrs{ID: id}}
}

// paragraph, verilen metin düğümlerinden tek paragraflı bir belge kurar.
func paragraph(nodes ...domain.Node) domain.Document {
	return domain.Document{
		Type:    "doc",
		Content: []domain.Node{{Type: "paragraph", Content: nodes}},
	}
}

// text, işaretli ya da işaretsiz bir metin düğümü.
func text(s string, marks ...domain.Mark) domain.Node {
	return domain.Node{Type: "text", Text: s, Marks: marks}
}

// freeTurn, tek paragraflı serbest halka.
func freeTurn(s string) domain.Turn {
	return domain.Turn{
		ID:      "t1",
		Seq:     1,
		Kind:    domain.TurnKindFree,
		Payload: docWithText(s),
	}
}

// --- Kimlik biçimi ---

func TestAnnotationIDFormat(t *testing.T) {
	valid := []string{id1, id2, "000000000000000000000000"}
	for _, s := range valid {
		if !domain.ValidAnnotationID(s) {
			t.Errorf("geçerli kimlik reddedildi: %q", s)
		}
	}

	// Her biri ayrı bir kapı: kısa, uzun, büyük harf, onaltılık olmayan,
	// boş. Biri açık kalsa gövdeye tıklandığında iplik bulunamazdı.
	invalid := []string{
		"",
		"6756a1b2c3d4e5f60718293",   // 23
		"6756a1b2c3d4e5f6071829300", // 25
		"6756A1B2C3D4E5F607182930",  // büyük harf
		"6756a1b2c3d4e5f60718293g",  // g onaltılık değil
		"../../../etc/passwd0000",
	}
	for _, s := range invalid {
		if domain.ValidAnnotationID(s) {
			t.Errorf("geçersiz kimlik kabul edildi: %q", s)
		}
	}
}

// --- İşaretin beyaz listeden geçişi ---

func TestAnnotationMarkSurvivesWithValidID(t *testing.T) {
	d, err := domain.SanitizeDocument(docWithText("Aggregate", mark(id1)))
	if err != nil {
		t.Fatal(err)
	}

	marks := firstMarks(t, d)
	if len(marks) != 1 || marks[0].Type != "annotation" {
		t.Fatalf("açıklama işareti kayboldu: %+v", marks)
	}
	if marks[0].Attrs.ID != id1 {
		t.Errorf("kimlik değişti: %q", marks[0].Attrs.ID)
	}
}

func TestAnnotationMarkDroppedWhenIDInvalid(t *testing.T) {
	// İşaret ATILIYOR ama METİN KALIYOR: kimliksiz bir işaret noktalı
	// çizgi çizer ve tıklandığında açacak bir şey bulamaz.
	d, err := domain.SanitizeDocument(docWithText("Aggregate", mark("bozuk")))
	if err != nil {
		t.Fatal(err)
	}

	if len(firstMarks(t, d)) != 0 {
		t.Error("kimliği bozuk açıklama işareti kabul edildi")
	}
	if strings.TrimSpace(domain.PlainText(d)) != "Aggregate" {
		t.Errorf("metin kayboldu: %q", domain.PlainText(d))
	}
}

// --- Açıklama kaydı ---

func TestNewAnnotationTrimsAndValidates(t *testing.T) {
	a, err := domain.NewAnnotation(id1, "  Aggregate  ")
	if err != nil {
		t.Fatal(err)
	}
	if a.SelectedText != "Aggregate" {
		t.Errorf("baştaki/sondaki boşluk kalmış: %q", a.SelectedText)
	}

	if _, err := domain.NewAnnotation("bozuk", "Aggregate"); err == nil {
		t.Error("kimliği bozuk açıklama kabul edildi")
	}
	if _, err := domain.NewAnnotation(id1, "   "); err == nil {
		t.Error("boş seçim kabul edildi")
	}

	long := strings.Repeat("a", domain.MaxSelectedTextRunes+1)
	if _, err := domain.NewAnnotation(id1, long); err == nil {
		t.Error("sınırı aşan seçim kabul edildi")
	}
}

// --- Halka ---

func TestValidateTurnAcceptsFreeRing(t *testing.T) {
	got, err := domain.ValidateTurn(freeTurn("tek transaction"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(domain.PlainText(got.Payload)) != "tek transaction" {
		t.Errorf("içerik bozuldu: %q", domain.PlainText(got.Payload))
	}
}

func TestValidateTurnRejectsFormWithoutContent(t *testing.T) {
	// Türü "dil notu" deyip içerik göndermemek: eskiden bütün form
	// halkaları reddediliyordu, artık yalnız içeriksiz olan.
	turn := freeTurn("x")
	turn.Kind = domain.TurnKindForm
	turn.Payload = domain.Document{}

	if _, err := domain.ValidateTurn(turn); !errors.Is(err, domain.ErrFormMissing) {
		t.Errorf("içeriksiz dil notu kabul edildi, hata: %v", err)
	}
}

func TestValidateTurnRejectsFreeTurnCarryingForm(t *testing.T) {
	// Serbest halka şema alanı taşıyorsa istemci türü yanlış göndermiş
	// demektir. Sessizce atmak kullanıcının yapıştırdığını kaybettirirdi.
	turn := freeTurn("x")
	turn.Form = &domain.Form{SchemaID: domain.SchemaSentence, Text: "a"}

	if _, err := domain.ValidateTurn(turn); !errors.Is(err, domain.ErrFormOnFreeTurn) {
		t.Errorf("şema alanı taşıyan serbest halka kabul edildi, hata: %v", err)
	}
}

func TestValidateTurnRejectsUnknownKind(t *testing.T) {
	turn := freeTurn("x")
	turn.Kind = "uydurma"

	if _, err := domain.ValidateTurn(turn); err == nil {
		t.Error("tanınmayan halka türü kabul edildi")
	}
}

func TestValidateTurnRejectsEmpty(t *testing.T) {
	for _, s := range []string{"", "   ", "\n\t "} {
		if _, err := domain.ValidateTurn(freeTurn(s)); err == nil {
			t.Errorf("boş halka kabul edildi: %q", s)
		}
	}
}

func TestValidateTurnRejectsTooLong(t *testing.T) {
	long := strings.Repeat("a", domain.MaxTurnRunes+1)
	if _, err := domain.ValidateTurn(freeTurn(long)); err == nil {
		t.Error("sınırı aşan halka kabul edildi")
	}
}

func TestValidateTurnAppliesWhitelist(t *testing.T) {
	// Halka gövdeyle AYNI beyaz listeden geçiyor (karar 11). İki ayrı
	// liste olsaydı biri değişince öteki geride kalırdı.
	turn := freeTurn("")
	turn.Payload = domain.Document{
		Type: "doc",
		Content: []domain.Node{{
			Type: "paragraph",
			Content: []domain.Node{
				text("güvenli"),
				{Type: "table", Content: []domain.Node{text("içeriden")}},
			},
		}},
	}

	got, err := domain.ValidateTurn(turn)
	if err != nil {
		t.Fatal(err)
	}

	text := domain.PlainText(got.Payload)
	if !strings.Contains(text, "güvenli") {
		t.Errorf("güvenli metin kayboldu: %q", text)
	}
	if strings.Contains(text, "table") {
		t.Errorf("tanınmayan düğüm tipi sızdı: %q", text)
	}
}

// --- Etiket ---

func TestNormalizeTagCollapsesWhitespace(t *testing.T) {
	// Spec: "aynı yazımdaki etiket adı tek etiket sayılır". İç boşluk
	// indirilmezse "Event  Sourcing" ile "Event Sourcing" listede iki
	// kere görünür ve kullanıcı farkı göremez.
	cases := map[string]string{
		"  Aggregate  ":      "Aggregate",
		"Event  Sourcing":    "Event Sourcing",
		"Event\tSourcing":    "Event Sourcing",
		"Event \n Sourcing ": "Event Sourcing",
	}
	for in, want := range cases {
		if got := domain.NormalizeTag(in); got != want {
			t.Errorf("NormalizeTag(%q) = %q, beklenen %q", in, got, want)
		}
	}
}

func TestNormalizeTagKeepsCase(t *testing.T) {
	// Büyük/küçük harf birleştirilmiyor: Türkçe'de harf küçültme dile
	// bağlı (I/ı, İ/i) ve otomatik birleştirme yanlış birleştirir.
	if got := domain.NormalizeTag("Aggregate"); got != "Aggregate" {
		t.Errorf("harf değişti: %q", got)
	}
	if domain.NormalizeTag("aggregate") == domain.NormalizeTag("Aggregate") {
		t.Error("farklı yazımlar tek etikete indirildi")
	}
}

func TestValidateTagLimits(t *testing.T) {
	if _, err := domain.ValidateTag("   "); err == nil {
		t.Error("boş etiket kabul edildi")
	}
	long := strings.Repeat("a", domain.MaxTagRunes+1)
	if _, err := domain.ValidateTag(long); err == nil {
		t.Error("sınırı aşan etiket kabul edildi")
	}
}

// --- Gövdedeki kimlikler ---

func TestAnnotationIDsInBodyIsOrderedAndUnique(t *testing.T) {
	// Aynı kimlik birden fazla metin düğümünde OLABİLİR: kalın bir
	// kelimeyi kapsayan seçim üç düğüme bölünüyor ve üçü de aynı
	// kimliği taşıyor.
	d := paragraph(
		text("bir ", mark(id1)),
		text("kalın", mark(id1), domain.Mark{Type: "bold"}),
		text(" parça", mark(id1)),
		text(" ve "),
		text("ikinci", mark(id2)),
	)

	got := domain.AnnotationIDsInBody(d)
	if len(got) != 2 || got[0] != id1 || got[1] != id2 {
		t.Fatalf("kimlikler yanlış: %v", got)
	}
}

// --- Kesişme ve bölünme ---

func TestMarksValidWhenSelectionSpansSeveralTextNodes(t *testing.T) {
	// Bölünme SAYILMIYOR: düğümler arka arkaya geliyor.
	d := paragraph(
		text("bir ", mark(id1)),
		text("kalın", mark(id1), domain.Mark{Type: "bold"}),
		text(" parça", mark(id1)),
	)

	if err := domain.ValidateAnnotationMarks(d); err != nil {
		t.Errorf("tek parça seçim bölünmüş sayıldı: %v", err)
	}
}

func TestMarksValidWhenSelectionSpansTwoParagraphs(t *testing.T) {
	// Paragraf düğümü işaret taşımıyor; metin düğümleri yine arka
	// arkaya geliyor.
	d := domain.Document{
		Type: "doc",
		Content: []domain.Node{
			{Type: "paragraph", Content: []domain.Node{text("ilk", mark(id1))}},
			{Type: "paragraph", Content: []domain.Node{text("ikinci", mark(id1))}},
		},
	}

	if err := domain.ValidateAnnotationMarks(d); err != nil {
		t.Errorf("iki paragrafa yayılan seçim bölünmüş sayıldı: %v", err)
	}
}

func TestMarksValidAcrossHardBreak(t *testing.T) {
	// `hardBreak` işaret taşımıyor ve metin düğümü de değil; araya
	// girip bir seçimi bölmemeli.
	d := paragraph(
		text("ilk", mark(id1)),
		domain.Node{Type: "hardBreak"},
		text("ikinci", mark(id1)),
	)

	if err := domain.ValidateAnnotationMarks(d); err != nil {
		t.Errorf("satır sonu seçimi böldü: %v", err)
	}
}

func TestMarksRejectOverlap(t *testing.T) {
	// Spec'in doğrudan kuralı: iki açıklama aynı metni paylaşamaz.
	d := paragraph(text("Aggregate", mark(id1), mark(id2)))

	if err := domain.ValidateAnnotationMarks(d); !errors.Is(err, domain.ErrAnnotationOverlap) {
		t.Errorf("kesişen işaretler kabul edildi, hata: %v", err)
	}
}

func TestMarksRejectSplit(t *testing.T) {
	// Kopyala-yapıştırın arka kapısı: aynı kimlik iki ayrı yerde.
	// İstemci yapıştırırken işareti düşürüyor, ama elle kurulmuş bir
	// istek bunu yapabilir ve iki noktalı çizgi aynı ipliği açardı.
	d := paragraph(
		text("Aggregate", mark(id1)),
		text(" arada "),
		text("Aggregate", mark(id1)),
	)

	if err := domain.ValidateAnnotationMarks(d); !errors.Is(err, domain.ErrAnnotationSplit) {
		t.Errorf("bölünmüş işaret kabul edildi, hata: %v", err)
	}
}

func TestMarksRejectSplitAcrossParagraphs(t *testing.T) {
	d := domain.Document{
		Type: "doc",
		Content: []domain.Node{
			{Type: "paragraph", Content: []domain.Node{text("ilk", mark(id1))}},
			{Type: "paragraph", Content: []domain.Node{text("arada")}},
			{Type: "paragraph", Content: []domain.Node{text("son", mark(id1))}},
		},
	}

	if err := domain.ValidateAnnotationMarks(d); !errors.Is(err, domain.ErrAnnotationSplit) {
		t.Errorf("paragraflar arası bölünme kabul edildi, hata: %v", err)
	}
}

func TestMarksValidWhenTwoAnnotationsAreAdjacent(t *testing.T) {
	// Yan yana ama AYRI metinler: kesişme değil.
	d := paragraph(
		text("birinci", mark(id1)),
		text("ikinci", mark(id2)),
	)

	if err := domain.ValidateAnnotationMarks(d); err != nil {
		t.Errorf("yan yana iki açıklama reddedildi: %v", err)
	}
}

// --- Gövde kazanır ---

func TestReconcileDropsThreadWithoutMark(t *testing.T) {
	// Gövdede işareti olmayan iplik atılıyor (karar 10).
	d := paragraph(text("Aggregate", mark(id1)))
	stored := []domain.Annotation{
		{ID: id1, SelectedText: "Aggregate"},
		{ID: id2, SelectedText: "silinmiş cümle", Turns: []domain.Turn{freeTurn("emek")}},
	}

	_, rest, removed := domain.ReconcileAnnotations(d, stored)

	if len(rest) != 1 || rest[0].ID != id1 {
		t.Fatalf("işareti olmayan iplik atılmadı: %+v", rest)
	}

	// Giden kimlik AYRICA dönüyor: depo diziyi yeniden yazmıyor, yalnız
	// bunları çıkarıyor — yoksa oto-kayıt araya giren bir halkayı silerdi.
	if len(removed) != 1 || removed[0] != id2 {
		t.Errorf("silme listesi yanlış: %v", removed)
	}
}

func TestReconcileDropsMarkWithoutThread(t *testing.T) {
	// İpliği olmayan işaret gövdeden siliniyor, METİN KALIYOR.
	d := paragraph(text("Aggregate", mark(id1), domain.Mark{Type: "bold"}))

	got, rest, removed := domain.ReconcileAnnotations(d, nil)

	if len(removed) != 0 {
		t.Errorf("kayıtta olmayanı silmeye çalıştı: %v", removed)
	}

	if len(rest) != 0 {
		t.Errorf("olmayan iplik uydurdu: %+v", rest)
	}
	if ids := domain.AnnotationIDsInBody(got); len(ids) != 0 {
		t.Errorf("ipliği olmayan işaret gövdede kaldı: %v", ids)
	}
	if strings.TrimSpace(domain.PlainText(got)) != "Aggregate" {
		t.Errorf("metin kayboldu: %q", domain.PlainText(got))
	}

	// Açıklama dışındaki işaretler ETKİLENMİYOR.
	marks := firstMarks(t, got)
	if len(marks) != 1 || marks[0].Type != "bold" {
		t.Errorf("başka işaretler de silindi: %+v", marks)
	}
}

func TestReconcileKeepsBodyOrder(t *testing.T) {
	// Sıra GÖVDEDEN geliyor. Kayıttaki eski sıra korunsaydı iki sıra
	// arasında fark olduğunda hangisinin doğru olduğu belirsiz kalırdı.
	d := paragraph(
		text("ikinci", mark(id2)),
		text(" ve "),
		text("birinci", mark(id1)),
	)
	stored := []domain.Annotation{
		{ID: id1, SelectedText: "birinci"},
		{ID: id2, SelectedText: "ikinci"},
	}

	_, rest, _ := domain.ReconcileAnnotations(d, stored)

	if len(rest) != 2 || rest[0].ID != id2 || rest[1].ID != id1 {
		t.Fatalf("sıra gövdeden gelmedi: %+v", rest)
	}
}
