// Ad biçimi, derinlik sınırı ve döngü yasağının testleri.

package domain_test

import (
	"errors"
	"strings"
	"testing"

	"smartnots/modules/notes/internal/domain"
)

// --- ad biçimi ---------------------------------------------------------

// TestNameIsTrimmedNotRejected, baştaki ve sondaki boşlukların kırpıldığını
// doğrular. Kullanıcı kazara boşlukla başlayan bir ad girdiğinde
// reddedilmek yerine düzeltiliyor.
func TestNameIsTrimmedNotRejected(t *testing.T) {
	got, err := domain.ValidateName("  Mimari  ")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got != "Mimari" {
		t.Errorf("ad %q, beklenen %q", got, "Mimari")
	}
}

// TestInnerSpacesAreKept, ortadaki boşluğa dokunulmadığını doğrular.
// "Clean Architecture" iki kelime ve arasındaki boşluk adın parçası.
func TestInnerSpacesAreKept(t *testing.T) {
	got, err := domain.ValidateName("Clean Architecture")
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got != "Clean Architecture" {
		t.Errorf("ad %q, beklenen %q", got, "Clean Architecture")
	}
}

// TestEmptyNameIsRejected, boş ve yalnız boşluktan oluşan adların
// reddedildiğini doğrular.
func TestEmptyNameIsRejected(t *testing.T) {
	for _, name := range []string{"", " ", "   ", "\t", "\n", " \t\n "} {
		if _, err := domain.ValidateName(name); !errors.Is(err, domain.ErrNameEmpty) {
			t.Errorf("%q için ErrNameEmpty beklendi, gelen: %v", name, err)
		}
	}
}

// TestNameAtTheLimitIsAccepted, tam sınırdaki adın kabul edildiğini
// doğrular. Sınır kontrolü ">" ile yapılmalı; ">=" olsaydı tam sınırdaki ad
// da reddedilirdi.
func TestNameAtTheLimitIsAccepted(t *testing.T) {
	name := strings.Repeat("a", domain.MaxNameRunes)

	got, err := domain.ValidateName(name)
	if err != nil {
		t.Fatalf("%d karakterlik ad reddedildi: %v", domain.MaxNameRunes, err)
	}
	if got != name {
		t.Errorf("ad değişti")
	}
}

// TestTooLongNameIsRejected, sınırı bir aşan adın reddedildiğini doğrular.
func TestTooLongNameIsRejected(t *testing.T) {
	name := strings.Repeat("a", domain.MaxNameRunes+1)

	if _, err := domain.ValidateName(name); !errors.Is(err, domain.ErrNameTooLong) {
		t.Errorf("ErrNameTooLong beklendi, gelen: %v", err)
	}
}

// TestTurkishLettersDoNotShrinkTheLimit, sınırın BAYT değil KARAKTER
// üzerinden sayıldığını doğrular.
//
// Bu testin asıl işi bu: "ğ" UTF-8'de iki bayt tutuyor. Sayım bayt
// üzerinden yapılsaydı yüz Türkçe harf iki yüz bayt eder ve sınır Türkçe
// adlar için sessizce yarıya inerdi — yani sınır dile göre değişirdi.
func TestTurkishLettersDoNotShrinkTheLimit(t *testing.T) {
	name := strings.Repeat("ğ", domain.MaxNameRunes)

	if len(name) <= domain.MaxNameRunes {
		t.Fatalf("test kurgusu bozuk: %d bayt, sınır %d — çok baytlı harf beklenirdi",
			len(name), domain.MaxNameRunes)
	}

	got, err := domain.ValidateName(name)
	if err != nil {
		t.Fatalf("yüz Türkçe harflik ad reddedildi: %v", err)
	}
	if got != name {
		t.Errorf("ad değişti")
	}
}

// --- seviye ------------------------------------------------------------

// TestLevelCountsFromOne, kök konu başlığının birinci seviye olduğunu doğrular.
func TestLevelCountsFromOne(t *testing.T) {
	cases := []struct {
		name string
		path []string
		want int
	}{
		{"kök", nil, 1},
		{"birinci alt", []string{"a"}, 2},
		{"ikinci alt", []string{"a", "b"}, 3},
		{"onuncu alt", make([]string, 10), 11},
	}

	for _, c := range cases {
		h := domain.Topic{Path: c.path}
		if got := h.Level(); got != c.want {
			t.Errorf("%s: seviye %d, beklenen %d", c.name, got, c.want)
		}
	}
}

// TestIsRootLooksAtParentOnly, kökün ölçütünün boş ParentID olduğunu
// doğrular. Ayrı bir "kök" tipi yok (03-sozluk).
func TestIsRootLooksAtParentOnly(t *testing.T) {
	if !(domain.Topic{ParentID: ""}).IsRoot() {
		t.Error("üst başlığı olmayan konu başlığı kök sayılmadı")
	}
	if (domain.Topic{ParentID: "a"}).IsRoot() {
		t.Error("üst başlığı olan konu başlığı kök sayıldı")
	}
}

// --- oluşturmada derinlik ---------------------------------------------

// TestCreateUnderRootIsAlwaysAllowed, kök konu başlığı açmanın hiçbir zaman
// derinlik sınırına çarpmadığını doğrular.
func TestCreateUnderRootIsAlwaysAllowed(t *testing.T) {
	if err := domain.CanCreateUnder(nil); err != nil {
		t.Errorf("kök konu başlığı açma reddedildi: %v", err)
	}
}

// TestCreateAtTheDepthLimit, sınırın tam kenarındaki davranışı doğrular.
//
// Üst başlık on dokuzuncu seviyedeyse yeni konu başlığı yirminci olur ve kabul
// edilir. Üst başlık yirmincideyse yeni konu başlığı yirmi birinci olur ve
// reddedilir.
func TestCreateAtTheDepthLimit(t *testing.T) {
	// Seviye = len(Path) + 1, yani on dokuzuncu seviye 18 ata demek.
	nineteenth := domain.Topic{ID: "p", Path: make([]string, 18)}
	if nineteenth.Level() != 19 {
		t.Fatalf("test kurgusu bozuk: seviye %d", nineteenth.Level())
	}
	if err := domain.CanCreateUnder(&nineteenth); err != nil {
		t.Errorf("yirminci seviye reddedildi: %v", err)
	}

	twentieth := domain.Topic{ID: "p", Path: make([]string, 19)}
	if twentieth.Level() != domain.MaxDepth {
		t.Fatalf("test kurgusu bozuk: seviye %d", twentieth.Level())
	}
	if err := domain.CanCreateUnder(&twentieth); !errors.Is(err, domain.ErrDepthExceeded) {
		t.Errorf("yirmi birinci seviye için ErrDepthExceeded beklendi, gelen: %v", err)
	}
}

// --- alt ağaç yüksekliği ----------------------------------------------

// TestSubtreeHeight, bir alt ağacın kaç kat aşağı indiğini doğrular.
func TestSubtreeHeight(t *testing.T) {
	// Yazılım(1) / Mimari(2) / DDD(3) / Aggregate(4)
	architecture := domain.Topic{ID: "mimari", Path: []string{"yazilim"}}

	cases := []struct {
		name        string
		descendants []domain.Topic
		want        int
	}{
		{"torun yok", nil, 0},
		{
			"kendisi listede",
			[]domain.Topic{architecture},
			0,
		},
		{
			"bir kat",
			[]domain.Topic{
				{ID: "ddd", Path: []string{"yazilim", "mimari"}},
			},
			1,
		},
		{
			"iki kat",
			[]domain.Topic{
				{ID: "ddd", Path: []string{"yazilim", "mimari"}},
				{ID: "agg", Path: []string{"yazilim", "mimari", "ddd"}},
			},
			2,
		},
		{
			"en derin torun sayılır, sıra önemsiz",
			[]domain.Topic{
				{ID: "agg", Path: []string{"yazilim", "mimari", "ddd"}},
				{ID: "ddd", Path: []string{"yazilim", "mimari"}},
			},
			2,
		},
	}

	for _, c := range cases {
		if got := domain.SubtreeHeight(architecture, c.descendants); got != c.want {
			t.Errorf("%s: yükseklik %d, beklenen %d", c.name, got, c.want)
		}
	}
}

// --- taşımada derinlik ------------------------------------------------

// TestMoveRespectsTheDepthLimit, taşımanın yalnız taşınanın seviyesine
// değil ALT AĞACIN TAMAMINA baktığını doğrular.
//
// Testin asıl işi ikinci durum: taşınan konu başlığının kendisi sınırın içine
// sığıyor ama en derin torunu taşıyor. Yalnız taşınana bakılsaydı bu taşıma
// kabul edilir ve ağaç sınırı aşardı.
func TestMoveRespectsTheDepthLimit(t *testing.T) {
	moved := domain.Topic{ID: "moved", Path: []string{"a"}}

	// On dokuzuncu seviyedeki hedef: 18 ata.
	nineteenth := domain.Topic{ID: "target", Path: make([]string, 18)}

	// Yüksekliği 0 olan alt ağaç yirminci seviyeye sığar.
	if err := domain.CanMoveUnder(moved, &nineteenth, 0); err != nil {
		t.Errorf("tek konu başlığının taşınması reddedildi: %v", err)
	}

	// Yüksekliği 1 olan alt ağaç yirmi birinciye taşar.
	if err := domain.CanMoveUnder(moved, &nineteenth, 1); !errors.Is(err, domain.ErrDepthExceeded) {
		t.Errorf("sınırı aşan alt ağaç için ErrDepthExceeded beklendi, gelen: %v", err)
	}
}

// TestMoveToRootChecksOnlySubtreeHeight, köke taşımada yeni seviyenin 1
// olduğunu doğrular.
func TestMoveToRootChecksOnlySubtreeHeight(t *testing.T) {
	moved := domain.Topic{ID: "moved", Path: make([]string, 10)}

	if err := domain.CanMoveUnder(moved, nil, domain.MaxDepth-1); err != nil {
		t.Errorf("köke taşıma reddedildi: %v", err)
	}
	if err := domain.CanMoveUnder(moved, nil, domain.MaxDepth); !errors.Is(err, domain.ErrDepthExceeded) {
		t.Errorf("köke taşımada sınır aşımı yakalanmadı, gelen: %v", err)
	}
}

// --- döngü -------------------------------------------------------------

// TestMoveIntoItselfIsRejected, bir konu başlığının kendi altına taşınamadığını
// doğrular.
func TestMoveIntoItselfIsRejected(t *testing.T) {
	h := domain.Topic{ID: "mimari", Path: []string{"yazilim"}}

	if err := domain.CanMoveUnder(h, &h, 0); !errors.Is(err, domain.ErrCycle) {
		t.Errorf("ErrCycle beklendi, gelen: %v", err)
	}
}

// TestMoveIntoOwnChildIsRejected, doğrudan çocuğun altına taşımanın
// reddedildiğini doğrular.
func TestMoveIntoOwnChildIsRejected(t *testing.T) {
	architecture := domain.Topic{ID: "mimari", Path: []string{"yazilim"}}
	ddd := domain.Topic{ID: "ddd", Path: []string{"yazilim", "mimari"}}

	if err := domain.CanMoveUnder(architecture, &ddd, 1); !errors.Is(err, domain.ErrCycle) {
		t.Errorf("ErrCycle beklendi, gelen: %v", err)
	}
}

// TestMoveIntoOwnGrandchildIsRejected, torunun altına taşımanın
// reddedildiğini doğrular.
//
// Ayrı bir test çünkü kontrol ata zincirinin TAMAMINI taramak zorunda.
// Yalnız hedefin ParentID'sine bakılsaydı bu durum kaçardı.
func TestMoveIntoOwnGrandchildIsRejected(t *testing.T) {
	architecture := domain.Topic{ID: "mimari", Path: []string{"yazilim"}}
	agg := domain.Topic{
		ID:   "agg",
		Path: []string{"yazilim", "mimari", "ddd"},
	}

	if err := domain.CanMoveUnder(architecture, &agg, 2); !errors.Is(err, domain.ErrCycle) {
		t.Errorf("ErrCycle beklendi, gelen: %v", err)
	}
}

// TestMoveUnderUnrelatedTopicIsAllowed, ilgisiz bir konu başlığının altına
// taşımanın kabul edildiğini doğrular. Döngü kontrolü fazla geniş olmamalı.
func TestMoveUnderUnrelatedTopicIsAllowed(t *testing.T) {
	architecture := domain.Topic{ID: "mimari", Path: []string{"yazilim"}}
	spor := domain.Topic{ID: "spor", Path: nil}

	if err := domain.CanMoveUnder(architecture, &spor, 1); err != nil {
		t.Errorf("ilgisiz konu başlığının altına taşıma reddedildi: %v", err)
	}
}

// TestMoveToRootIsAllowed, köke taşımanın döngü kontrolüne çarpmadığını
// doğrular.
func TestMoveToRootIsAllowed(t *testing.T) {
	h := domain.Topic{ID: "mimari", Path: []string{"yazilim"}}

	if err := domain.CanMoveUnder(h, nil, 0); err != nil {
		t.Errorf("köke taşıma reddedildi: %v", err)
	}
}

// --- ata zinciri üretimi ----------------------------------------------

// TestChildPathOfRootIsEmpty, kök konu başlığının ata zincirinin boş olduğunu
// doğrular.
func TestChildPathOfRootIsEmpty(t *testing.T) {
	if got := domain.ChildPath(nil); len(got) != 0 {
		t.Errorf("kök için boş zincir beklendi, gelen: %v", got)
	}
}

// TestChildPathAppendsTheParent, çocuğun zincirinin üst başlığın zinciri
// artı üst başlığın kendisi olduğunu doğrular.
func TestChildPathAppendsTheParent(t *testing.T) {
	parent := domain.Topic{ID: "mimari", Path: []string{"yazilim"}}

	got := domain.ChildPath(&parent)
	want := []string{"yazilim", "mimari"}

	if len(got) != len(want) {
		t.Fatalf("zincir uzunluğu %d, beklenen %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d. ata %q, beklenen %q", i, got[i], want[i])
		}
	}
}

// TestChildPathDoesNotShareMemory, dönen zincirin üst başlığın zinciriyle
// bellek paylaşmadığını doğrular.
//
// Paylaşsaydı iki kardeş konu başlığı aynı diziyi kullanır ve birinin değişmesi
// diğerini bozardı. append'in kapasitesi yettiğinde aynı diziyi kullanması
// Go'da sessiz bir tuzak.
func TestChildPathDoesNotShareMemory(t *testing.T) {
	// Kapasitesi fazla olan bir zincir: append yeni dizi ayırmak zorunda
	// kalmaz, yani paylaşım riski burada en yüksek.
	base := make([]string, 1, 10)
	base[0] = "yazilim"
	parent := domain.Topic{ID: "mimari", Path: base}

	first := domain.ChildPath(&parent)
	second := domain.ChildPath(&parent)

	first[0] = "bozuk"

	if second[0] != "yazilim" {
		t.Errorf("zincirler bellek paylaşıyor: ikinci zincir %q oldu", second[0])
	}
	if parent.Path[0] != "yazilim" {
		t.Errorf("üst başlığın zinciri bozuldu: %q", parent.Path[0])
	}
}
