// ROL:     DOMAIN
//          Gövdenin biçimli belgesi ve beyaz listesi.
// KALIP:   Composite (GoF, yapısal)

package domain

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"
)

// TİP BEYAZ LİSTENİN KENDİSİ.
//
// Doğrulama ayrı bir geçiş değil: belgenin çözümlendiği tipler zaten
// sınırı çiziyor. Tanımsız alanlar çözümlenmiyor, düşüyor. Üstüne iki
// kat daha var — tip adları sabit kümeye karşı, nitelikler tipe göre
// ayrı ayrı denetleniyor (06-zengin-metin design → karar 2).
//
// Belge biçimi editörün (TipTap/ProseMirror) ürettiği ağaçtır. İŞARETLER
// ADLI NESNELER hâlinde duruyor, serbest bir CSS dizesi olarak değil —
// editör seçiminin asıl sebebi buydu: serbest CSS'i Go'da doğrulamak
// CSS ayrıştırmak demek olurdu.

// Document, notun gövdesi.
type Document struct {
	Type    string `json:"type" bson:"type"`
	Content []Node `json:"content,omitempty" bson:"content,omitempty"`
}

// Node, belgedeki bir düğüm. Metin düğümünde `Text` dolu, blok
// düğümünde `Content` dolu.
type Node struct {
	Type string `json:"type" bson:"type"`
	Text string `json:"text,omitempty" bson:"text,omitempty"`
	// Attrs İŞARETÇİ: `omitempty` yapı tipinde çalışmıyor, yani
	// değer olsaydı niteliksiz her düğüm `"attrs":{}` taşırdı. Beş bin
	// metin düğümlü bir notta bu, her kayıtta ve her okumada onlarca
	// kilobaytlık saf gürültü demek — oto-kayıt belgenin tamamını
	// gönderdiği için bedeli sürekli ödenirdi.
	Attrs   *NodeAttrs `json:"attrs,omitempty" bson:"attrs,omitempty"`
	Marks   []Mark     `json:"marks,omitempty" bson:"marks,omitempty"`
	Content []Node     `json:"content,omitempty" bson:"content,omitempty"`
}

// NodeAttrs, düğümün nitelikleri. Hangisinin anlamlı olduğu düğümün
// tipine göre değişiyor; her biri ayrı doğrulanıyor.
//
// `Checked` İŞARETÇİ: yapılacak maddesinde `false` ile "nitelik yok"
// birbirinden ayrılmak zorunda, yoksa işaretlenmemiş madde işaretsiz
// bir paragrafa dönerdi.
type NodeAttrs struct {
	Level     int    `json:"level,omitempty" bson:"level,omitempty"`
	TextAlign string `json:"textAlign,omitempty" bson:"textAlign,omitempty"`
	Checked   *bool  `json:"checked,omitempty" bson:"checked,omitempty"`

	// Src ve Alt YALNIZ resim düğümünde anlamlı.
	//
	// `Width`/`Height`/`Style` YOK: boyut ekranda CSS ile veriliyor.
	// Nitelik olarak saklamak, kullanıcıya bir yeniden boyutlandırma
	// arayüzü borcu demekti (07 design → karar 16).
	Src string `json:"src,omitempty" bson:"src,omitempty"`
	Alt string `json:"alt,omitempty" bson:"alt,omitempty"`

	// Width, resmin genişliği YÜZDE olarak (10-100).
	//
	// PİKSEL DEĞİL YÜZDE: not gövdesinin genişliği ekrana göre
	// değişiyor. Piksel saklansaydı dar bir ekranda resim kolonu
	// taşardı ya da geniş ekranda minik kalırdı.
	//
	// Yükseklik YOK: oranı tarayıcı koruyor.
	Width int `json:"width,omitempty" bson:"width,omitempty"`
}

// Mark, bir metin parçasına takılan biçim.
type Mark struct {
	Type  string    `json:"type" bson:"type"`
	Attrs MarkAttrs `json:"attrs,omitempty" bson:"attrs,omitempty"`
}

// MarkAttrs, işaretin nitelikleri. Hepsi isteğe bağlı; hangisinin
// anlamlı olduğu işaretin tipine göre değişiyor.
type MarkAttrs struct {
	Color      string `json:"color,omitempty" bson:"color,omitempty"`
	FontFamily string `json:"fontFamily,omitempty" bson:"fontFamily,omitempty"`
	FontSize   string `json:"fontSize,omitempty" bson:"fontSize,omitempty"`
	Href       string `json:"href,omitempty" bson:"href,omitempty"`

	// SectionID, `sectionRef` işaretinin hedeflediği bölüm.
	//
	// AYRI BİR ALAN, `ID`'nin yeniden kullanılması DEĞİL: aynı alanı iki
	// işaret paylaşsaydı bozuk bir belgede açıklama kimliği bölüm
	// referansı gibi okunabilirdi. İki hedefin ayrı alanda durması
	// karışmayı yapıyla engelliyor.
	SectionID string `json:"sectionId,omitempty" bson:"sectionId,omitempty"`

	// ID, `annotation` işaretinin bağlı olduğu açıklama kaydı.
	//
	// Açıklamanın gövdeyle TEK bağı bu. Eski plan karakter aralığı
	// saklıyordu ve gövde düzenlenince yeniden hizalama gerekiyordu;
	// işaret metne yapışık yaşadığı için o kod hiç yazılmadı
	// (ADR-0032, 07 design → karar 12).
	ID string `json:"id,omitempty" bson:"id,omitempty"`
}

// markAnnotation, açıklama işaretinin tip adı. Sabit, çünkü üç yerde
// geçiyor ve dize olarak tekrarlanırsa birinde yazım hatası sessiz bir
// davranış değişikliği olur.
const markAnnotation = "annotation"

// markSectionRef, bölüm referansı işaretinin tip adı (ADR-0036).
//
// NEDEN `link` DEĞİL: iç referans var olan bağlantı işaretiyle
// taşınamaz. `link` yalnız `http`/`https` kabul ediyor (ADR-0032) ve
// uygulama içi bir adresi (`/notes/.../sections/...`) kullanıcının
// gövdesine yazmak, rota biçimini VERİ BİÇİMİNİN PARÇASI yapardı —
// rota değişince saklanmış notlar bozulurdu. Bölüm kimliği rota
// değişiminden etkilenmiyor (10 design → karar 5).
//
// NEDEN DÜĞÜM DEĞİL İŞARET: referans var olan metni sarıyor; "bir
// önceki bölümde" yazısı metnin kendisi. Düğüm olsaydı metne gömülemez,
// ayrı bir blok olurdu.
const markSectionRef = "sectionRef"

// İzinli düğüm tipleri.
//
// `doc` yalnız köktedir ve burada YOK: iç düğüm olarak gelirse atılıyor.
// Başlık seviyeleri, tablo ve kod bloğu bilinçli olarak dışarıda
// (proposal → Kapsam dışı).
var izinliDugumler = map[string]bool{
	"heading":     true,
	"codeBlock":   true,
	"blockquote":  true,
	"taskList":    true,
	"taskItem":    true,
	"paragraph":   true,
	"text":        true,
	"hardBreak":   true,
	"bulletList":  true,
	"orderedList": true,
	"listItem":    true,

	// RESİM (ADR-0033). `src` serbest adres KABUL ETMİYOR: yalnız
	// kendi dosya ucumuzun biçimi geçiyor, aşağıya bak.
	"image": true,
}

// İzinli işaret tipleri.
var izinliIsaretler = map[string]bool{
	"bold":      true,
	"italic":    true,
	"underline": true,
	"strike":    true,
	"textStyle": true,
	"code":      true,
	"highlight": true,
	"link":      true,

	// Açıklama işareti. Zemin BOYAMIYOR — zemin `highlight`'ın ve ikisi
	// aynı şeye benzerse kullanıcı ayırt edemiyor. Metnin altına noktalı
	// çizgi çiziliyor (07 design → karar 5).
	markAnnotation: true,

	// Bölüm referansı (ADR-0036). Aynı notun başka bir bölümüne
	// gidiyor; tek niteliği hedefin kimliği.
	markSectionRef: true,
}

// İzinli yazı tipleri. Sistemde kurulu olanları tarayıcıdan sormak
// mümkün değil; seçilmiş bir küme sunuluyor ve sunucu da onu tanıyor.
var izinliYaziTipleri = map[string]bool{
	// PAKETLE GELEN İKİ AİLE. Diğerleri işletim sisteminde kurulu
	// geliyor; bu ikisi uygulamanın kendi dosyalarından (`@fontsource`)
	// iniyor, yani dışarıya istek gitmiyor.
	"\"Literata Variable\", Georgia, serif":     true,
	"\"Inter Variable\", system-ui, sans-serif": true,

	"Georgia, serif":                      true,
	"\"Times New Roman\", serif":          true,
	"\"Palatino Linotype\", serif":        true,
	"\"Book Antiqua\", serif":             true,
	"system-ui, sans-serif":               true,
	"\"Segoe UI\", sans-serif":            true,
	"Arial, Helvetica, sans-serif":        true,
	"Verdana, sans-serif":                 true,
	"Tahoma, sans-serif":                  true,
	"\"Trebuchet MS\", sans-serif":        true,
	"ui-monospace, monospace":             true,
	"\"Courier New\", monospace":          true,
	"\"Comic Sans MS\", cursive":          true,
	"Impact, fantasy":                     true,
	"\"Lucida Sans Unicode\", sans-serif": true,
}

// Yazı boyutu SABİT LİSTE DEĞİL, ARALIK.
//
// Önce altı değerlik bir listeydi ve kullanıcıya dar geldi. Liste her
// genişlediğinde sunucu ve istemci birlikte değişmek zorundaydı; aralık
// bu bağı kesiyor ve yine de sınırlı kalıyor.
//
// Birim YALNIZ `px`: `em`, `%` ve `rem` kullanıcının göreli bir ölçüyle
// metni devasa yapmasına açık, `calc()` ve `var()` ise serbest CSS
// kapısı.
const (
	minYaziBoyutu = 8
	maxYaziBoyutu = 96
)

// gecerliBoyut, `<sayı>px` biçimini ve aralığı denetler.
func gecerliBoyut(s string) bool {
	if !strings.HasSuffix(s, "px") {
		return false
	}

	sayi := strings.TrimSuffix(s, "px")
	if sayi == "" {
		return false
	}
	for _, c := range sayi {
		if c < '0' || c > '9' {
			return false
		}
	}

	n, err := strconv.Atoi(sayi)
	if err != nil {
		return false
	}
	return n >= minYaziBoyutu && n <= maxYaziBoyutu
}

var (
	// ErrBodyNotADocument, gövdenin kök tipi `doc` değilse.
	ErrBodyNotADocument = errors.New("gövde bir belge değil")
)

// EmptyDocument, boş gövde.
func EmptyDocument() Document {
	return Document{Type: "doc"}
}

// SanitizeDocument, belgeyi beyaz listeye göre temizler.
//
// TANIMADIĞINI ATIYOR, HATA DÖNDÜRMÜYOR. Sebep: istemci sürümü
// ilerlediğinde sunucunun tanımadığı yeni bir tip gelebilir ve bütün
// kaydı reddetmek kullanıcının o ana kadar yazdığını kaybettirir.
//
// Tek hata hâli kökün `doc` olmaması: o zaman gelen şey belge değil,
// başka bir şey.
func SanitizeDocument(d Document) (Document, error) {
	if d.Type != "doc" {
		return Document{}, ErrBodyNotADocument
	}
	return Document{Type: "doc", Content: temizDugumler(d.Content)}, nil
}

func temizDugumler(in []Node) []Node {
	if len(in) == 0 {
		return nil
	}

	out := make([]Node, 0, len(in))
	for _, n := range in {
		// RESİM DÜĞÜMÜ, ADRESİ BİZİM DEĞİLSE TAMAMEN DÜŞÜYOR.
		//
		// Diğer düğümlerde çocuklar kurtarılıyor; resmin çocuğu yok ve
		// adresi olmayan bir resim ekranda kırık bir kutu demek.
		//
		// Bu satır beyaz listenin hotlink'e açılmasını engelliyor:
		// yapıştırılan sayfanın `<img src="https://...">` düğümleri
		// tam burada ölüyor (07 design → karar 14).
		if n.Type == "image" {
			if n.Attrs == nil || FileIDFromSrc(n.Attrs.Src) == "" {
				continue
			}
		}

		if !izinliDugumler[n.Type] {
			// Düğüm atılıyor ama ÇOCUKLARI KURTARILIYOR: tanınmayan bir
			// sarmalayıcı yüzünden içindeki metnin de gitmesi,
			// kullanıcının yazdığını kaybetmek olurdu.
			out = append(out, temizDugumler(n.Content)...)
			continue
		}

		out = append(out, Node{
			Type:    n.Type,
			Text:    n.Text,
			Attrs:   temizDugumNitelikleri(n.Type, n.Attrs),
			Marks:   temizIsaretler(n.Marks),
			Content: temizDugumler(n.Content),
		})
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func temizIsaretler(in []Mark) []Mark {
	if len(in) == 0 {
		return nil
	}

	out := make([]Mark, 0, len(in))
	for _, m := range in {
		if !izinliIsaretler[m.Type] {
			continue
		}
		attrs, tamam := temizNitelikler(m.Type, m.Attrs)
		if !tamam {
			continue
		}
		out = append(out, Mark{Type: m.Type, Attrs: attrs})
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// temizNitelikler, işaretin tipine göre niteliklerini doğrular.
//
// İkinci dönüş `false` ise işaretin KENDİSİ atılıyor: niteliği geçersiz
// bir bağlantıyı niteliksiz bırakmak, tıklandığında hiçbir yere gitmeyen
// bir bağlantı demek olurdu.
func temizNitelikler(tip string, a MarkAttrs) (MarkAttrs, bool) {
	switch tip {
	case "textStyle":
		out := MarkAttrs{}
		if a.Color != "" && gecerliRenk(a.Color) {
			out.Color = a.Color
		}
		if izinliYaziTipleri[a.FontFamily] {
			out.FontFamily = a.FontFamily
		}
		if gecerliBoyut(a.FontSize) {
			out.FontSize = a.FontSize
		}
		// Hiçbir niteliği kalmadıysa işaretin anlamı yok.
		if out == (MarkAttrs{}) {
			return MarkAttrs{}, false
		}
		return out, true

	case "highlight":
		if a.Color == "" || !gecerliRenk(a.Color) {
			return MarkAttrs{}, false
		}
		return MarkAttrs{Color: a.Color}, true

	case "link":
		// Şema listesi not açarkenki ile AYNI fonksiyondan geliyor:
		// ikinci bir liste tutmak, iki listenin zamanla ayrı düşmesi
		// demekti (ADR-0021).
		href, err := ValidateSourceURL(a.Href)
		if err != nil || href == "" {
			return MarkAttrs{}, false
		}
		return MarkAttrs{Href: href}, true

	case markAnnotation:
		// Kimliği bozuk bir açıklama işareti ATILIYOR, kimliksiz
		// bırakılmıyor: kimliksiz işaret noktalı çizgi çizer ama
		// tıklandığında açacak bir iplik bulamaz.
		if !ValidAnnotationID(a.ID) {
			return MarkAttrs{}, false
		}
		return MarkAttrs{ID: a.ID}, true

	case markSectionRef:
		// Biçimi bozuk referans ATILIYOR, kimliksiz bırakılmıyor:
		// kimliksiz bir referans tıklanabilir görünür ama gidecek yer
		// bulamaz.
		//
		// HEDEFİN VARLIĞI BURADA DOĞRULANMIYOR ve bu bilinçli
		// (10 design → karar 5): doğrulamak her gövde yazmasında ikinci
		// bir koleksiyona sorgu demekti ve gövde kendiliğinden
		// kaydediliyor. Domain ayrıca hiçbir şey import etmiyor, yani
		// buradan veritabanına bakılamaz (ADR-0005).
		//
		// Kırık referans ÇİZİMDE düz metne düşüyor — hata değil.
		if !ValidSectionID(a.SectionID) {
			return MarkAttrs{}, false
		}
		return MarkAttrs{SectionID: a.SectionID}, true

	default:
		// bold, italic, underline, strike: niteliği yok.
		return MarkAttrs{}, true
	}
}

// gecerliRenk, YALNIZ `#rrggbb` biçimini kabul eder.
//
// Serbest CSS rengi kabul edilseydi `url(...)`, `expression(...)` ve
// `var(--...)` aynı kapıdan girerdi.
func gecerliRenk(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	for i := 1; i < 7; i++ {
		c := s[i]
		onaltilik := (c >= '0' && c <= '9') ||
			(c >= 'a' && c <= 'f') ||
			(c >= 'A' && c <= 'F')
		if !onaltilik {
			return false
		}
	}
	return true
}

// PlainText, belgenin metin içeriğini döndürür.
//
// Uzunluk sınırı BUNUN üzerinden sayılıyor: kullanıcı yazdığı metni
// sayabiliyor, belgenin kendi ağırlığını sayamıyor. Biçim yüzünden
// "sınırı aştın" demek anlaşılmaz bir ret olurdu (design → karar 4).
//
// ARAMA İÇİN SAKLANIYOR (09). Bu yorum önce "saklanmıyor, türetiliyor"
// diyordu ve sebebi doğruydu: saklanan ikinci bir kopya belgeyle zamanla
// ayrı düşer. Ama arama o kopya olmadan kurulamıyor — veritabanı
// belgenin iç içe düğümlerinde bir söz dizisi arayamıyor (ADR-0035).
//
// Korkulan şeye karşı üç önlem var:
//   - Kopya `search` koleksiyonunda, bu fonksiyonun çıktısından
//     üretiliyor; ikinci bir hesap yolu yok.
//   - Yazma, gövdenin yazıldığı iki depo metoduna bağlı ve tek bir
//     tazeleme fonksiyonundan geçiyor.
//   - Ayrı düşerse `server -rebuild-search` baştan üretiyor.
//
// Uzunluk sınırı hâlâ BURADAN sayılıyor: kullanıcı yazdığı metni
// sayabiliyor, belgenin kendi ağırlığını sayamaz.
func PlainText(d Document) string {
	var b strings.Builder
	yaz(&b, d.Content)
	return b.String()
}

func yaz(b *strings.Builder, nodes []Node) {
	for _, n := range nodes {
		switch n.Type {
		case "text":
			b.WriteString(n.Text)
		case "hardBreak":
			b.WriteString("\n")
		default:
			yaz(b, n.Content)
			// Blok düğümlerin arası satır sonu: paragrafların uç uca
			// eklenmesi iki cümleyi tek kelime gibi gösterirdi.
			b.WriteString("\n")
		}
	}
}

// ValidateDocument, gövdeyi temizler ve uzunluk sınırını uygular.
func ValidateDocument(d Document) (Document, error) {
	temiz, err := SanitizeDocument(d)
	if err != nil {
		return Document{}, err
	}

	if utf8.RuneCountInString(PlainText(temiz)) > MaxBodyRunes {
		return Document{}, ErrBodyTooLong
	}
	return temiz, nil
}

// DocumentFromText, düz metni tek paragraflı bir belgeye sarar.
//
// 06 öncesinde gövdeler DİZE olarak saklanıyordu ve göç mekanizması yok
// (design → karar 5). Okuma yolu iki biçimi de kabul ediyor; bu
// fonksiyon eski kayıtların dönüştüğü yer.
func DocumentFromText(s string) Document {
	if s == "" {
		return EmptyDocument()
	}

	satirlar := strings.Split(s, "\n")
	content := make([]Node, 0, len(satirlar))
	for _, satir := range satirlar {
		p := Node{Type: "paragraph"}
		if satir != "" {
			p.Content = []Node{{Type: "text", Text: satir}}
		}
		content = append(content, p)
	}
	return Document{Type: "doc", Content: content}
}

// MaxBaslikSeviyesi, izin verilen en küçük başlık.
//
// Üçten ötesi yok: not zaten bir makale parçası, altı seviyelik bir
// hiyerarşi orada anlam taşımıyor ve çizimde de ayırt edilemiyor.
const MaxBaslikSeviyesi = 3

// Resmin genişlik aralığı, yüzde olarak.
//
// Alt sınır %10: daha küçüğü tıklanabilir bir hedef olmaktan
// çıkıyor. Üst sınır %100: gövdenin kolonundan taşan bir resim
// okuma genişliğini bozuyor.
const (
	MinImageWidth = 10
	MaxImageWidth = 100
)

// izinliHizalar, metin hizalaması.
//
// RESİMDE DE KULLANILIYOR: hizalama zaten her düğüm için
// doğrulanıyor ve resim için ayrı bir nitelik uydurmak, aynı şeyi
// iki ayrı yerde doğrulamak olurdu (07 design → karar 16).
var izinliHizalar = map[string]bool{
	"left":    true,
	"center":  true,
	"right":   true,
	"justify": true,
}

// temizDugumNitelikleri, düğümün tipine göre niteliklerini doğrular.
//
// Geçersiz nitelik düğümü DÜŞÜRMÜYOR, yalnız kendisi atılıyor:
// bozuk bir hizalama yüzünden paragrafın metnini kaybetmek olmaz.
// Seviyesi geçersiz bir başlık ise birinci seviyeye düşüyor —
// başlık olduğu bilgisi niteliğinden daha değerli.
func temizDugumNitelikleri(tip string, a *NodeAttrs) *NodeAttrs {
	if a == nil {
		a = &NodeAttrs{}
	}
	out := NodeAttrs{}

	if izinliHizalar[a.TextAlign] {
		out.TextAlign = a.TextAlign
	}

	switch tip {
	case "heading":
		if a.Level >= 1 && a.Level <= MaxBaslikSeviyesi {
			out.Level = a.Level
		} else {
			out.Level = 1
		}

	case "image":
		// Adres YUKARIDA doğrulandı; buraya ancak geçerliyse geliyor.
		out.Src = a.Src

		// Genişlik ARALIK dışındaysa nitelik hiç yazılmıyor ve resim
		// varsayılan boyutta çiziliyor. Kırpmak yerine düşürmek:
		// aralığın dışında bir değer gönderen istemci zaten bozuk,
		// onun sayısını "düzeltmek" uydurma bir boyut üretmek olurdu.
		if a.Width >= MinImageWidth && a.Width <= MaxImageWidth {
			out.Width = a.Width
		}

		// Alt metin kullanıcının yazdığı şey: uzunluğu sınırlanıyor ama
		// içeriğine karışılmıyor. Çizilirken metin olarak çiziliyor,
		// yani içindeki işaretler kod olmuyor.
		if len(a.Alt) > MaxAltRunes {
			out.Alt = a.Alt[:MaxAltRunes]
		} else {
			out.Alt = a.Alt
		}

	case "taskItem":
		// İşaretçi KOPYALANIYOR, paylaşılmıyor: gelen belgeyle
		// saklanan belge aynı değişkene bakmasın.
		isaretli := a.Checked != nil && *a.Checked
		out.Checked = &isaretli
	}

	if out == (NodeAttrs{}) {
		return nil
	}
	return &out
}
