// ROL:     DOMAIN
//          Açıklamanın kuralları: kesişme yasağı, halka sırası, etiket
//          biçimi ve gövdedeki işaretlerle kayıt arasındaki tutarlılık.
//          Hiçbir şey import etmiyor — üçüncü parti kütüphane ve context
//          yasak (ADR-0005).
// KALIP:   -

package domain

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// Halka türleri. Glossary'deki adlar: serbest halka · form halkası.
//
// Form halkası GRUP 8'de geliyor (skill formu). Tipi şimdi tanımlı ama
// doğrulama onu REDDEDİYOR: ayrıştırıcısı olmayan bir halka türünü kabul
// etmek, doğrulanmamış içerik saklamak demek olurdu.
const (
	TurnKindFree = "free"
	TurnKindForm = "form"
)

// Sınırlar.
//
// Hepsi gerekli: sınırsız bırakılan her alan tek bir istekle dokümanı
// 16 MB sınırına dayatabilir (ADR-0011) ve bu sessiz bir veri kaybı
// olurdu. Sayılar ADR-0011'in hesabından geliyor: yüz açıklama × üç
// halka ≈ 300 KB. Buradaki sınırlar o hesabın birkaç katı, yani
// gerçekçi kullanımı kesmiyor.
const (
	// MaxAnnotationsPerNote, bir notta en fazla kaç açıklama olabilir.
	MaxAnnotationsPerNote = 500

	// MaxTurnsPerAnnotation, bir iplikte en fazla kaç halka olabilir.
	MaxTurnsPerAnnotation = 50

	// MaxTurnRunes, bir halkanın metin içeriğinin KARAKTER sınırı.
	// Gövde sınırının onda biri: halka bir açıklama, bir makale değil.
	MaxTurnRunes = 10_000

	// MaxSelectedTextRunes, işaretlenen metnin saklanan uzunluğu.
	//
	// Akış "bir cümleyi seç" üzerine kurulu. Sınır olmazsa bütün gövde
	// seçilip ikinci bir kopyası olarak saklanabilirdi.
	MaxSelectedTextRunes = 2_000

	// MaxTagRunes, bir etiket adının karakter sınırı.
	MaxTagRunes = 50

	// MaxTagsPerAnnotation, bir açıklamaya takılabilecek etiket sayısı.
	MaxTagsPerAnnotation = 20
)

var (
	// ErrAnnotationOverlap, iki açıklama aynı metni paylaşıyor.
	ErrAnnotationOverlap = errors.New(
		"iki açıklama aynı metni paylaşamaz")

	// ErrAnnotationSplit, bir açıklamanın işareti gövdede ikiye
	// bölünmüş — aynı kimlik iki ayrı yerde duruyor.
	ErrAnnotationSplit = errors.New(
		"bir açıklamanın işareti gövdede tek parça olmalı")

	// ErrAnnotationIDInvalid, açıklama kimliğinin biçimi bozuk.
	ErrAnnotationIDInvalid = errors.New("açıklama kimliği tanınmıyor")

	// ErrSelectedTextEmpty, işaretlenecek metin boş.
	ErrSelectedTextEmpty = errors.New("işaretlenecek metin boş olamaz")

	// ErrSelectedTextTooLong, seçim saklanan uzunluğu aşıyor.
	ErrSelectedTextTooLong = errors.New("seçim çok uzun")

	// ErrTooManyAnnotations, not açıklama sınırını aşıyor.
	ErrTooManyAnnotations = errors.New("notun açıklama sınırı doldu")

	// ErrTooManyTurns, iplik halka sınırını aşıyor.
	ErrTooManyTurns = errors.New("açıklamanın halka sınırı doldu")

	// ErrTurnKindInvalid, halka türü tanınmıyor ya da henüz
	// desteklenmiyor.
	ErrTurnKindInvalid = errors.New("halka türü tanınmıyor")

	// ErrTurnTooLong, halka metin sınırını aşıyor.
	ErrTurnTooLong = errors.New("halka çok uzun")

	// ErrTurnEmpty, halka hiç metin taşımıyor.
	ErrTurnEmpty = errors.New("halka boş olamaz")

	// ErrTagEmpty, etiket adı boş ya da yalnız boşluktan oluşuyor.
	ErrTagEmpty = errors.New("etiket adı boş olamaz")

	// ErrTagTooLong, etiket adı sınırı aşıyor.
	ErrTagTooLong = errors.New("etiket adı çok uzun")

	// ErrTooManyTags, açıklama etiket sınırını aşıyor.
	ErrTooManyTags = errors.New("açıklamanın etiket sınırı doldu")

	// ErrAnnotationNotFound, aranan açıklama bu notta yok.
	ErrAnnotationNotFound = errors.New("açıklama bulunamadı")

	// ErrTurnNotFound, aranan halka bu iplikte yok.
	ErrTurnNotFound = errors.New("halka bulunamadı")
)

// Annotation, gövdedeki bir işarete bağlı kayıt.
//
// KARAKTER ARALIĞI TAŞIMIYOR. Eski plan `start` + `length` saklıyordu ve
// gövde düzenlenince aralıkları yeniden hizalamak gerekiyordu; ADR-0032
// ile editörün işaret sistemi geldi ve işaretler metne yapışık yaşıyor.
// Bağ artık gövdedeki `annotation` işaretinin `id` niteliği
// (07 design → karar 12).
//
// SelectedText'in işi GÖSTERİM: etiket sonuç sayfası "işaretli cümle"yi
// gösteriyor ve silme onayı kullanıcıya hangi açıklamanın gittiğini
// söylüyor. İkisi de gövdeyi ayrıştırmadan buradan okunuyor. Konum
// bulmaya YARAMIYOR — o iş işaretin kendisinde.
type Annotation struct {
	ID           string   `json:"id" bson:"id"`
	SelectedText string   `json:"selectedText" bson:"selectedText"`
	Tags         []string `json:"tags,omitempty" bson:"tags,omitempty"`
	Turns        []Turn   `json:"turns,omitempty" bson:"turns,omitempty"`
}

// Turn, ipliğin bir halkası.
//
// Seq SIRAYI TAŞIYOR ve dizideki konumdan bağımsız: ortadaki halka
// silindiğinde kalanların numarası değişmiyor, yani bir halkaya verilen
// numara ömrü boyunca aynı kalıyor.
//
// Payload şu an serbest halkanın biçimli metni. Form halkası grup 8'de
// gelecek ve şema alanlarını da taşıması gerekecek.
type Turn struct {
	ID      string   `json:"id" bson:"id"`
	Seq     int      `json:"seq" bson:"seq"`
	Kind    string   `json:"kind" bson:"kind"`
	Payload Document `json:"payload" bson:"payload"`
}

// ValidateSelectedText, işaretlenecek metni doğrular ve saklanacak
// hâlini döner.
//
// Kimlikten AYRI duruyor: kimliği veritabanı üretiyor (domain onun
// biçimini bilmiyor, `bson` import edemiyor) ve metin doğrulaması
// kimlik daha yokken yapılıyor.
func ValidateSelectedText(s string) (string, error) {
	kirpik := strings.TrimSpace(s)
	if kirpik == "" {
		return "", ErrSelectedTextEmpty
	}
	if utf8.RuneCountInString(kirpik) > MaxSelectedTextRunes {
		return "", ErrSelectedTextTooLong
	}
	return kirpik, nil
}

// NewAnnotation, kimliği BİLİNEN bir açıklama kaydı kurar.
func NewAnnotation(id, selectedText string) (Annotation, error) {
	if !ValidAnnotationID(id) {
		return Annotation{}, ErrAnnotationIDInvalid
	}

	kirpik, err := ValidateSelectedText(selectedText)
	if err != nil {
		return Annotation{}, err
	}

	return Annotation{ID: id, SelectedText: kirpik}, nil
}

// NextTurnSeq, bir ipliğe eklenecek halkanın sıra numarası.
//
// Dizinin uzunluğu DEĞİL, en büyük numaranın bir fazlası. Uzunluk
// kullanılsaydı ortadaki halka silindikten sonra yeni halka, silinenin
// numarasını alırdı ve numara bir halkayı tek başına işaret etmezdi.
func NextTurnSeq(a Annotation) int {
	enBuyuk := 0
	for _, t := range a.Turns {
		if t.Seq > enBuyuk {
			enBuyuk = t.Seq
		}
	}
	return enBuyuk + 1
}

// ValidAnnotationID, kimliğin biçimini doğrular.
//
// Kimliği SUNUCU üretiyor ve biçimi veritabanının kimlik biçimiyle aynı:
// 24 küçük harf onaltılık karakter. İstemci üretseydi aynı kimliği iki
// kere göndermesi ya da başka bir açıklamanın kimliğini tahmin etmesi
// mümkün olurdu.
//
// Biçim burada ELLE kontrol ediliyor, veritabanı sürücüsüyle değil:
// domain hiçbir şey import etmiyor (ADR-0005).
func ValidAnnotationID(s string) bool {
	if len(s) != 24 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') {
			continue
		}
		return false
	}
	return true
}

// ValidateTurn, bir halkanın kurallarını doğrular ve içeriğini temizler.
//
// Dönen Document TEMİZLENMİŞ hâli: beyaz liste dışındaki düğüm ve
// işaretler atılmış. Gövdeyle AYNI fonksiyondan geçiyor, çünkü halka da
// gövdeyle aynı araç çubuğunu kullanıyor (07 design → karar 11) ve iki
// ayrı beyaz liste zamanla birbirinden ayrı düşerdi.
func ValidateTurn(t Turn) (Turn, error) {
	if t.Kind == TurnKindForm {
		// Form halkası grup 8'de. Ayrıştırıcısı yokken kabul etmek,
		// doğrulanmamış içeriği saklamak olurdu.
		return Turn{}, ErrTurnKindInvalid
	}
	if t.Kind != TurnKindFree {
		return Turn{}, ErrTurnKindInvalid
	}

	temiz, err := SanitizeDocument(t.Payload)
	if err != nil {
		return Turn{}, err
	}
	metin := PlainText(temiz)

	if strings.TrimSpace(metin) == "" {
		return Turn{}, ErrTurnEmpty
	}
	if utf8.RuneCountInString(metin) > MaxTurnRunes {
		return Turn{}, ErrTurnTooLong
	}

	return Turn{ID: t.ID, Seq: t.Seq, Kind: t.Kind, Payload: temiz}, nil
}

// NormalizeTag, etiket adını saklanacak hâle getirir.
//
// Baştaki ve sondaki boşluk atılıyor, İÇ boşluklar tek boşluğa
// indiriliyor. Sebebi spec'teki kural: "aynı yazımdaki etiket adı tek
// etiket sayılır". `"Aggregate "` ile `"Aggregate"` aynı yazım sayılmazsa
// listede iki kere görünürler ve kullanıcı farkı göremez.
//
// Büyük/küçük harf DEĞİŞTİRİLMİYOR: "aggregate" ile "Aggregate" ayrı
// etiketler. Kullanıcının yazdığı hâli korumak, onun seçimine karışmamak
// demek — ve Türkçe'de harf küçültme dile bağlı (I/ı, İ/i), yani
// otomatik birleştirme yanlış birleştirmeler üretirdi.
func NormalizeTag(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// ValidateTag, etiket adını doğrular ve normalleştirilmiş hâlini döner.
func ValidateTag(s string) (string, error) {
	ad := NormalizeTag(s)
	if ad == "" {
		return "", ErrTagEmpty
	}
	if utf8.RuneCountInString(ad) > MaxTagRunes {
		return "", ErrTagTooLong
	}
	return ad, nil
}

// AnnotationIDsInBody, gövdedeki `annotation` işaretlerinin kimliklerini
// GÖRÜLME SIRASINA göre, tekrarsız olarak döner.
//
// Sıra önemli: kesişme ve bölünme kontrolleri buna dayanıyor.
func AnnotationIDsInBody(d Document) []string {
	var sira []string
	gorulen := map[string]bool{}

	var gez func(nodes []Node)
	gez = func(nodes []Node) {
		for _, n := range nodes {
			for _, id := range annotationIDsOfNode(n) {
				if !gorulen[id] {
					gorulen[id] = true
					sira = append(sira, id)
				}
			}
			gez(n.Content)
		}
	}
	gez(d.Content)

	return sira
}

// annotationIDsOfNode, tek bir düğümün taşıdığı açıklama kimlikleri.
func annotationIDsOfNode(n Node) []string {
	var out []string
	for _, m := range n.Marks {
		if m.Type == markAnnotation && m.Attrs.ID != "" {
			out = append(out, m.Attrs.ID)
		}
	}
	return out
}

// ValidateAnnotationMarks, gövdedeki açıklama işaretlerinin iki kuralını
// doğrular.
//
//	KESISME   bir metin parcasi IKI acıklama kimligi tasiyamaz
//	BOLUNME   bir kimligin isaretleri TEK PARCA olmali
//
// Kesişme, spec'in doğrudan kuralı: iki açıklama aynı metni paylaşırsa o
// metne tıklandığında hangi ipliğin açılacağı belirsiz kalıyor.
//
// Bölünme, kopyala-yapıştırın arka kapısı. İstemci yapıştırırken işareti
// düşürüyor (07 design → karar 9), ama o istemci tarafı bir kural; elle
// kurulmuş bir istek aynı kimliği iki ayrı yere koyabilirdi ve iki
// noktalı çizgi aynı ipliği açardı.
//
// Bölünme kontrolü METİN DÜĞÜMLERİNİN sırasına bakıyor, blok sınırlarına
// değil: iki paragrafa yayılan bir seçimin metin düğümleri yine arka
// arkaya geliyor, satır sonu (`hardBreak`) ise işaret taşımadığı için
// araya girmiyor.
func ValidateAnnotationMarks(d Document) error {
	// kapali[id], o kimliğin işaret dizisinin bittiği anlamına geliyor:
	// bir kere görülüp sonra işaretsiz bir metin düğümü geçilmiş.
	acik := map[string]bool{}
	kapali := map[string]bool{}
	var hata error

	var gez func(nodes []Node)
	gez = func(nodes []Node) {
		for _, n := range nodes {
			if hata != nil {
				return
			}

			if n.Type == "text" {
				ids := annotationIDsOfNode(n)
				if len(ids) > 1 {
					hata = ErrAnnotationOverlap
					return
				}

				var bu string
				if len(ids) == 1 {
					bu = ids[0]
					if kapali[bu] {
						hata = ErrAnnotationSplit
						return
					}
					acik[bu] = true
				}

				// Bu düğümün taşımadığı her açık kimlik KAPANIYOR:
				// dizisi burada bitti, bir daha açılamaz.
				for id := range acik {
					if id != bu {
						delete(acik, id)
						kapali[id] = true
					}
				}
			}

			gez(n.Content)
		}
	}
	gez(d.Content)

	return hata
}

// ReconcileAnnotations, gövde ile açıklama kayıtlarını uzlaştırır:
// GÖVDE KAZANIR (07 design → karar 10).
//
//	govdede isareti OLMAYAN iplik   -> atiliyor
//	ipligi OLMAYAN isaret           -> govdeden siliniyor
//
// Tek kural ve kendi kendini onarıyor: açıklama iki yerde yaşadığı için
// (gövdedeki işaret, kayıttaki iplik) ikisinin ayrı düşmesi kaçınılmaz.
// Hangisinin doğru olduğu her kayıtta yeniden kararlaştırılırsa yetim
// kayıt imkânsız hâle geliyor.
//
// Bu, kullanıcının emeğini sessizce silmiyor: işaretin gitmesi zaten
// istemcide onay istiyor (07 design → karar 8). Burada temizlenen şey
// onaylanmış silmenin kalıntısı.
//
// Dönen sıra GÖVDEDEKİ görülme sırası. Kayıttaki eski sıra korunmuyor,
// çünkü iki sıra arasında fark olduğunda hangisinin doğru olduğu yine
// belirsiz kalırdı.
//
// Üçüncü dönüş GİDEN kimlikler ve asıl iş o. Depo, kalan dizinin
// tamamını YAZMIYOR; yalnız bu kimlikleri çıkarıyor. Sebebi bir yarış:
// oto-kayıt 1,2 saniyede bir çalışıyor, yani kullanıcı halka eklerken
// arada bir gövde kaydı geçmesi normal. Kayıt diziyi okuyup tamamını
// geri yazsaydı, okumasından sonra eklenen halkayı silerdi.
func ReconcileAnnotations(
	d Document, kayitli []Annotation,
) (temizGovde Document, kalan []Annotation, giden []string) {
	indeks := make(map[string]Annotation, len(kayitli))
	for _, a := range kayitli {
		indeks[a.ID] = a
	}

	// Gövdedeki hangi kimliklerin kaydı var.
	tutulan := map[string]bool{}
	for _, id := range AnnotationIDsInBody(d) {
		a, varMi := indeks[id]
		if !varMi {
			continue
		}
		tutulan[id] = true
		kalan = append(kalan, a)
	}

	// Kayıtta olup gövdede işareti kalmayanlar. Sıra KAYITTAKİ sıra:
	// dönen dilim bir silme listesi, gösterilecek bir şey değil.
	for _, a := range kayitli {
		if !tutulan[a.ID] {
			giden = append(giden, a.ID)
		}
	}

	return dropUnknownAnnotationMarks(d, tutulan), kalan, giden
}

// dropUnknownAnnotationMarks, kaydı olmayan açıklama işaretlerini
// gövdeden siler. Metin İÇERİĞİ korunuyor — atılan şey yalnız işaret.
func dropUnknownAnnotationMarks(d Document, tutulan map[string]bool) Document {
	var temizle func(nodes []Node) []Node
	temizle = func(nodes []Node) []Node {
		if len(nodes) == 0 {
			return nil
		}
		out := make([]Node, 0, len(nodes))
		for _, n := range nodes {
			n.Marks = filterAnnotationMarks(n.Marks, tutulan)
			n.Content = temizle(n.Content)
			out = append(out, n)
		}
		return out
	}

	return Document{Type: d.Type, Content: temizle(d.Content)}
}

func filterAnnotationMarks(in []Mark, tutulan map[string]bool) []Mark {
	if len(in) == 0 {
		return nil
	}
	out := make([]Mark, 0, len(in))
	for _, m := range in {
		if m.Type == markAnnotation && !tutulan[m.Attrs.ID] {
			continue
		}
		out = append(out, m)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
