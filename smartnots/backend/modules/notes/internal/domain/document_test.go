// document.go testleri: beyaz liste, nitelik denetimi, metin
// sayımı ve eski düz metnin dönüşümü.

package domain_test

import (
	"strings"
	"testing"

	"smartnots/modules/notes/internal/domain"
)

// docWithText, tek paragraflı bir belge kurar.
func docWithText(s string, marks ...domain.Mark) domain.Document {
	return domain.Document{
		Type: "doc",
		Content: []domain.Node{{
			Type:    "paragraph",
			Content: []domain.Node{{Type: "text", Text: s, Marks: marks}},
		}},
	}
}

// firstMarks, ilk metin düğümünün işaretlerini döndürür.
func firstMarks(t *testing.T, d domain.Document) []domain.Mark {
	t.Helper()
	if len(d.Content) == 0 || len(d.Content[0].Content) == 0 {
		return nil
	}
	return d.Content[0].Content[0].Marks
}

func TestRootMustBeADocument(t *testing.T) {
	_, err := domain.SanitizeDocument(domain.Document{Type: "paragraph"})
	if err == nil {
		t.Fatal("kökü doc olmayan belge kabul edildi")
	}
}

func TestKnownNodesSurvive(t *testing.T) {
	for _, typeName := range []string{"paragraph", "bulletList", "orderedList", "listItem"} {
		d := domain.Document{Type: "doc", Content: []domain.Node{{Type: typeName}}}
		got, err := domain.SanitizeDocument(d)
		if err != nil {
			t.Fatalf("%s: beklenmeyen hata: %v", typeName, err)
		}
		if len(got.Content) != 1 || got.Content[0].Type != typeName {
			t.Errorf("%s düğümü atıldı", typeName)
		}
	}
}

func TestUnknownNodeIsDroppedButItsTextSurvives(t *testing.T) {
	// Tanınmayan bir sarmalayıcı yüzünden içindeki metnin de gitmesi,
	// kullanıcının yazdığını kaybetmek olurdu.
	d := domain.Document{Type: "doc", Content: []domain.Node{{
		Type: "table",
		Content: []domain.Node{{
			Type:    "paragraph",
			Content: []domain.Node{{Type: "text", Text: "kurtarilmali"}},
		}},
	}}}

	got, err := domain.SanitizeDocument(d)
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if strings.Contains(textOutput(got), "table") {
		t.Error("tanınmayan düğüm kaldı")
	}
	if !strings.Contains(domain.PlainText(got), "kurtarilmali") {
		t.Error("tanınmayan düğümün içindeki metin kayboldu")
	}
}

func textOutput(d domain.Document) string {
	var typeNames []string
	var walk func([]domain.Node)
	walk = func(ns []domain.Node) {
		for _, n := range ns {
			typeNames = append(typeNames, n.Type)
			walk(n.Content)
		}
	}
	walk(d.Content)
	return strings.Join(typeNames, ",")
}

func TestKnownMarksSurvive(t *testing.T) {
	for _, typeName := range []string{"bold", "italic", "underline", "strike"} {
		got, err := domain.SanitizeDocument(docWithText("a", domain.Mark{Type: typeName}))
		if err != nil {
			t.Fatalf("%s: %v", typeName, err)
		}
		if len(firstMarks(t, got)) != 1 {
			t.Errorf("%s işareti atıldı", typeName)
		}
	}
}

func TestUnknownMarkIsDropped(t *testing.T) {
	got, err := domain.SanitizeDocument(docWithText("a", domain.Mark{Type: "superscript"}))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(firstMarks(t, got)) != 0 {
		t.Error("tanınmayan işaret kaldı")
	}
	if domain.PlainText(got) != "a\n" {
		t.Errorf("metin bozuldu: %q", domain.PlainText(got))
	}
}

func TestOnlyHexColoursAreAccepted(t *testing.T) {
	// Serbest CSS rengi kabul edilseydi url(), expression() ve var()
	// aynı kapıdan girerdi.
	bad := []string{
		"url(javascript:alert(1))",
		"expression(alert(1))",
		"var(--x)",
		"red",
		"#fff",
		"#1234567",
		"#zzzzzz",
		"",
	}
	for _, color := range bad {
		d := docWithText("a", domain.Mark{
			Type:  "textStyle",
			Attrs: domain.MarkAttrs{Color: color},
		})
		got, _ := domain.SanitizeDocument(d)
		if len(firstMarks(t, got)) != 0 {
			t.Errorf("%q rengi kabul edildi", color)
		}
	}

	good, _ := domain.SanitizeDocument(docWithText("a", domain.Mark{
		Type:  "textStyle",
		Attrs: domain.MarkAttrs{Color: "#0e7490"},
	}))
	if len(firstMarks(t, good)) != 1 {
		t.Error("geçerli altılık renk atıldı")
	}
}

func TestFontFamilyAndSizeAreWhitelisted(t *testing.T) {
	d := docWithText("a", domain.Mark{
		Type: "textStyle",
		Attrs: domain.MarkAttrs{
			FontFamily: "Comic Sans MS",
			FontSize:   "calc(100px)",
		},
	})
	got, _ := domain.SanitizeDocument(d)
	if len(firstMarks(t, got)) != 0 {
		t.Error("listede olmayan yazı tipi/boyutu kabul edildi")
	}

	good, _ := domain.SanitizeDocument(docWithText("a", domain.Mark{
		Type:  "textStyle",
		Attrs: domain.MarkAttrs{FontFamily: "Georgia, serif", FontSize: "18px"},
	}))
	if len(firstMarks(t, good)) != 1 {
		t.Error("izinli yazı tipi atıldı")
	}
}

func TestDangerousLinkSchemesAreDropped(t *testing.T) {
	for _, href := range []string{
		"javascript:alert(1)",
		"data:text/html,<script>",
		"file:///etc/passwd",
		"ftp://example.com/a",
		"",
	} {
		d := docWithText("a", domain.Mark{
			Type:  "link",
			Attrs: domain.MarkAttrs{Href: href},
		})
		got, _ := domain.SanitizeDocument(d)
		if len(firstMarks(t, got)) != 0 {
			t.Errorf("%q bağlantısı kabul edildi", href)
		}
	}

	good, _ := domain.SanitizeDocument(docWithText("a", domain.Mark{
		Type:  "link",
		Attrs: domain.MarkAttrs{Href: "https://example.com/a"},
	}))
	if len(firstMarks(t, good)) != 1 {
		t.Error("https bağlantısı atıldı")
	}
}

func TestPlainTextIgnoresFormatting(t *testing.T) {
	d := docWithText("Aggregate", domain.Mark{Type: "bold"}, domain.Mark{
		Type:  "textStyle",
		Attrs: domain.MarkAttrs{Color: "#0e7490", FontSize: "24px"},
	})

	if got := strings.TrimSpace(domain.PlainText(d)); got != "Aggregate" {
		t.Errorf("metin %q", got)
	}
}

func TestLimitCountsTextNotFormatting(t *testing.T) {
	// Biçim yoğun ama metni kısa bir belge kabul edilmeli: kullanıcı
	// yazdığını sayabiliyor, belgenin ağırlığını sayamıyor.
	body := make([]domain.Node, 0, 500)
	for i := 0; i < 500; i++ {
		body = append(body, domain.Node{
			Type: "paragraph",
			Content: []domain.Node{{
				Type: "text",
				Text: "x",
				Marks: []domain.Mark{
					{Type: "bold"},
					{Type: "italic"},
					{Type: "underline"},
					{Type: "textStyle", Attrs: domain.MarkAttrs{Color: "#0e7490"}},
				},
			}},
		})
	}

	if _, err := domain.ValidateDocument(domain.Document{Type: "doc", Content: body}); err != nil {
		t.Fatalf("biçim yoğun ama kısa belge reddedildi: %v", err)
	}
}

func TestOversizedTextIsRejected(t *testing.T) {
	d := docWithText(strings.Repeat("a", domain.MaxBodyRunes+1))

	if _, err := domain.ValidateDocument(d); err == nil {
		t.Fatal("sınırı aşan gövde kabul edildi")
	}
}

func TestEmptyDocumentIsAccepted(t *testing.T) {
	if _, err := domain.ValidateDocument(domain.EmptyDocument()); err != nil {
		t.Fatalf("boş gövde reddedildi: %v", err)
	}
}

func TestPlainTextRoundTripsThroughDocument(t *testing.T) {
	// 06 öncesinde gövdeler dize olarak saklanıyordu; okuma yolu
	// ikisini de kabul ediyor.
	d := domain.DocumentFromText("ilk satır\n\nüçüncü satır")

	got := domain.PlainText(d)
	for _, wait := range []string{"ilk satır", "üçüncü satır"} {
		if !strings.Contains(got, wait) {
			t.Errorf("%q kayboldu: %q", wait, got)
		}
	}
}

func TestEmptyTextBecomesEmptyDocument(t *testing.T) {
	d := domain.DocumentFromText("")

	if d.Type != "doc" || len(d.Content) != 0 {
		t.Errorf("boş metin boş belgeye dönüşmedi: %+v", d)
	}
}

func TestFontSizeIsARangeNotAList(t *testing.T) {
	// Boyut sabit listeden aralığa döndü: liste her genişlediğinde
	// sunucu ve istemci birlikte değişmek zorundaydı.
	for _, good := range []string{"8px", "13px", "17px", "48px", "96px"} {
		got, _ := domain.SanitizeDocument(docWithText("a", domain.Mark{
			Type:  "textStyle",
			Attrs: domain.MarkAttrs{FontSize: good},
		}))
		if len(firstMarks(t, got)) != 1 {
			t.Errorf("%s reddedildi", good)
		}
	}
}

func TestFontSizeOutOfRangeOrWrongUnitIsDropped(t *testing.T) {
	bad := []string{
		"7px",            // alt sınırın altı
		"97px",           // üst sınırın üstü
		"2em",            // göreli birim: metni devasa yapmaya açık
		"150%",           // aynı
		"calc(10px * 9)", // serbest CSS kapısı
		"var(--x)",
		"16",   // birimsiz
		"-5px", // eksi
		"px",
		"",
	}
	for _, s := range bad {
		got, _ := domain.SanitizeDocument(docWithText("a", domain.Mark{
			Type:  "textStyle",
			Attrs: domain.MarkAttrs{FontSize: s},
		}))
		if len(firstMarks(t, got)) != 0 {
			t.Errorf("%q boyutu kabul edildi", s)
		}
	}
}

func TestHeadingLevelIsBounded(t *testing.T) {
	// Seviyesi geçersiz başlık DÜŞMÜYOR, birinciye iniyor: başlık
	// olduğu bilgisi seviyesinden daha değerli.
	for _, incoming := range []int{0, -3, 4, 99} {
		d := domain.Document{Type: "doc", Content: []domain.Node{{
			Type:  "heading",
			Attrs: &domain.NodeAttrs{Level: incoming},
		}}}
		got, _ := domain.SanitizeDocument(d)
		if len(got.Content) != 1 || got.Content[0].Type != "heading" {
			t.Fatalf("%d: başlık düştü", incoming)
		}
		if attr(got.Content[0]).Level != 1 {
			t.Errorf("%d: seviye %d", incoming, attr(got.Content[0]).Level)
		}
	}

	for _, good := range []int{1, 2, 3} {
		d := domain.Document{Type: "doc", Content: []domain.Node{{
			Type:  "heading",
			Attrs: &domain.NodeAttrs{Level: good},
		}}}
		got, _ := domain.SanitizeDocument(d)
		if attr(got.Content[0]).Level != good {
			t.Errorf("%d seviyesi bozuldu: %d", good, attr(got.Content[0]).Level)
		}
	}
}

func TestCodeAndQuoteSurvive(t *testing.T) {
	// Teknik makale yapıştırılıyor: kod bloğu ve alıntı paragrafa
	// düşerse yapının kendisi kayboluyor.
	for _, typeName := range []string{"codeBlock", "blockquote", "taskList", "taskItem"} {
		d := domain.Document{Type: "doc", Content: []domain.Node{{Type: typeName}}}
		got, _ := domain.SanitizeDocument(d)
		if len(got.Content) != 1 || got.Content[0].Type != typeName {
			t.Errorf("%s atıldı", typeName)
		}
	}
}

func TestInlineCodeMarkSurvives(t *testing.T) {
	got, _ := domain.SanitizeDocument(docWithText("x", domain.Mark{Type: "code"}))
	if len(firstMarks(t, got)) != 1 {
		t.Error("satır içi kod işareti atıldı")
	}
}

func TestInvalidAlignmentIsDroppedButNodeStays(t *testing.T) {
	d := domain.Document{Type: "doc", Content: []domain.Node{{
		Type:    "paragraph",
		Attrs:   &domain.NodeAttrs{TextAlign: "url(javascript:1)"},
		Content: []domain.Node{{Type: "text", Text: "metin"}},
	}}}

	got, _ := domain.SanitizeDocument(d)
	if attr(got.Content[0]).TextAlign != "" {
		t.Errorf("geçersiz hizalama kabul edildi: %q", attr(got.Content[0]).TextAlign)
	}
	if domain.PlainText(got) != "metin\n" {
		t.Errorf("metin kayboldu: %q", domain.PlainText(got))
	}
}

func TestTaskItemKeepsItsCheckedState(t *testing.T) {
	correct := true
	d := domain.Document{Type: "doc", Content: []domain.Node{{
		Type:  "taskItem",
		Attrs: &domain.NodeAttrs{Checked: &correct},
	}}}

	got, _ := domain.SanitizeDocument(d)
	c := attr(got.Content[0]).Checked
	if c == nil || !*c {
		t.Errorf("işaretli madde işaretsize döndü: %+v", c)
	}
}

// attr, düğümün niteliklerini nil'e dayanıklı biçimde döndürür.
//
// `Attrs` İŞARETÇİ: niteliği olmayan düğüm `nil` taşıyor, yoksa her
// düğüm boş bir `attrs` nesnesi gezdirirdi.
func attr(n domain.Node) domain.NodeAttrs {
	if n.Attrs == nil {
		return domain.NodeAttrs{}
	}
	return *n.Attrs
}

func TestNodesWithoutAttrsCarryNothing(t *testing.T) {
	// `attrs` İŞARETÇİ olmasaydı niteliksiz her düğüm `"attrs":{}`
	// taşırdı. Beş bin metin düğümlü bir notta bu, her kayıtta ve her
	// okumada onlarca kilobaytlık saf gürültü — oto-kayıt belgenin
	// tamamını gönderdiği için bedeli sürekli ödenirdi.
	got, err := domain.SanitizeDocument(docWithText("sade metin"))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	p := got.Content[0]
	if p.Attrs != nil {
		t.Errorf("paragraf boş nitelik taşıyor: %+v", *p.Attrs)
	}
	if p.Content[0].Attrs != nil {
		t.Errorf("metin düğümü boş nitelik taşıyor: %+v", *p.Content[0].Attrs)
	}
}

// --- Bölüm referansı işareti (ADR-0036, 10 design → karar 5) ---

func TestSectionRefMarkSurvives(t *testing.T) {
	target := "0123456789abcdef01234567"

	got, err := domain.SanitizeDocument(docWithText("bir önceki bölümde",
		domain.Mark{
			Type:  "sectionRef",
			Attrs: domain.MarkAttrs{SectionID: target},
		}))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	marks := firstMarks(t, got)
	if len(marks) != 1 {
		t.Fatalf("referans işareti atıldı: %d işaret kaldı", len(marks))
	}
	if marks[0].Attrs.SectionID != target {
		t.Fatalf("hedef kimliği bozuldu: %q", marks[0].Attrs.SectionID)
	}
}

func TestSectionRefWithBadIDIsDroppedButTextSurvives(t *testing.T) {
	// Biçimi bozuk referans ATILIYOR, kimliksiz bırakılmıyor: kimliksiz
	// bir referans tıklanabilir görünür ama gidecek yer bulamaz.
	//
	// Metin KORUNUYOR ve istek hata DÖNDÜRMÜYOR — kullanıcının yazdığı
	// kaybolmuyor (ADR-0032'nin "tanınmayan düğüm atılır" davranışı).
	for _, bad := range []string{
		"",
		"kisa",
		"0123456789abcdef0123456",
		"0123456789ABCDEF01234567",
		"../../etc/passwd",
		"0123456789abcdefg1234567",
	} {
		got, err := domain.SanitizeDocument(docWithText("metin", domain.Mark{
			Type:  "sectionRef",
			Attrs: domain.MarkAttrs{SectionID: bad},
		}))
		if err != nil {
			t.Fatalf("%q: hata döndü: %v", bad, err)
		}
		if len(firstMarks(t, got)) != 0 {
			t.Errorf("%q: geçersiz referans kaldı", bad)
		}
		if domain.PlainText(got) != "metin\n" {
			t.Errorf("%q: metin bozuldu: %q", bad, domain.PlainText(got))
		}
	}
}

func TestSectionRefToMissingTargetIsAccepted(t *testing.T) {
	// Sunucu hedefin VARLIĞINI doğrulamıyor (10 design → karar 5):
	// doğrulamak her gövde yazmasında ikinci bir koleksiyona sorgu
	// demekti ve gövde kendiliğinden kaydediliyor. Domain ayrıca hiçbir
	// şey import etmiyor (ADR-0005).
	//
	// Biçimi geçerli ama var olmayan bir kimlik KABUL EDİLİYOR; kırıklık
	// çizimde düz metne düşerek ele alınıyor.
	missing := "ffffffffffffffffffffffff"

	got, err := domain.SanitizeDocument(docWithText("yok olan bölüm", domain.Mark{
		Type:  "sectionRef",
		Attrs: domain.MarkAttrs{SectionID: missing},
	}))
	if err != nil {
		t.Fatalf("var olmayan hedef reddedildi: %v", err)
	}
	if len(firstMarks(t, got)) != 1 {
		t.Fatal("biçimi geçerli referans atıldı")
	}
}

func TestSectionRefDoesNotCarryOtherAttributes(t *testing.T) {
	// Referansın TEK niteliği hedefin kimliği. Başka nitelikler
	// gelirse düşüyor: `href` buradan geçerse iç referans dışa açılan
	// bir bağlantıya dönerdi.
	got, err := domain.SanitizeDocument(docWithText("a", domain.Mark{
		Type: "sectionRef",
		Attrs: domain.MarkAttrs{
			SectionID: "0123456789abcdef01234567",
			Href:      "https://ornek.test",
			Color:     "#ff0000",
			ID:        "aaaaaaaaaaaaaaaaaaaaaaaa",
		},
	}))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	marks := firstMarks(t, got)
	if len(marks) != 1 {
		t.Fatalf("işaret atıldı")
	}
	a := marks[0].Attrs
	if a.Href != "" || a.Color != "" || a.ID != "" {
		t.Fatalf("fazladan nitelik geçti: %+v", a)
	}
}

func TestAnnotationIDAndSectionIDAreSeparateFields(t *testing.T) {
	// İki hedef AYRI alanda duruyor. Aynı alanı paylaşsalardı bozuk bir
	// belgede açıklama kimliği bölüm referansı gibi okunabilirdi.
	//
	// Açıklama işaretine `sectionId` verilince düşüyor, çünkü açıklama
	// `ID` bekliyor.
	got, err := domain.SanitizeDocument(docWithText("a", domain.Mark{
		Type:  "annotation",
		Attrs: domain.MarkAttrs{SectionID: "0123456789abcdef01234567"},
	}))
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(firstMarks(t, got)) != 0 {
		t.Fatal("açıklama işareti bölüm kimliğiyle geçti")
	}
}
