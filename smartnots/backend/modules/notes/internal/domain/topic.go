// ROL:     DOMAIN
//          Konu başlığı ve ağacın kuralları: ad biçimi, derinlik sınırı, döngü
//          yasağı. Hiçbir şey import etmiyor — üçüncü parti kütüphane ve
//          context yasak (ADR-0005).
// KALIP:   -

package domain

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// MaxDepth, ağacın en fazla kaç seviye derin olabileceği.
//
// Kök konu başlığı BİRİNCİ seviyedir, yani yirmi seviyelik bir zincirde kökten
// sayılan on dokuz iniş var.
//
// Sayı neden var: ata zinciri her kayıtta saklanıyor, derinlik arttıkça o
// dizi uzuyor. Sınırsız bırakılsaydı bir betik binlerce seviye açıp
// dokümanları şişirebilir ve taşıma işlemini kilitleyebilirdi. Gerçek
// kullanım dört-beş seviye; yirmi onun dört katı.
const MaxDepth = 20

// MaxNameRunes, konu başlığı adının en fazla kaç KARAKTER olabileceği.
//
// Bayt değil karakter: Türkçe harfler UTF-8'de iki bayt tutuyor, bayt
// sayımı yapılsaydı "Çağrışımlar" gibi bir ad sınırı Türkçe olmayan bir
// addan daha çabuk doldurur ve sınır dile göre değişirdi.
const MaxNameRunes = 100

// MinNameRunes, kırpıldıktan sonra kalması gereken en az karakter.
const MinNameRunes = 1

var (
	// ErrNameEmpty, ad boş ya da yalnız boşluktan oluşuyor.
	ErrNameEmpty = errors.New("konu başlığı adı boş olamaz")

	// ErrNameTooLong, ad üst sınırı aşıyor.
	ErrNameTooLong = errors.New("konu başlığı adı çok uzun")

	// ErrDepthExceeded, işlem ağacı derinlik sınırının ötesine taşıyor.
	ErrDepthExceeded = errors.New("konu ağacı derinlik sınırına ulaştı")

	// ErrCycle, bir konu başlığı kendi alt ağacına taşınmak isteniyor.
	ErrCycle = errors.New("bir konu başlığı kendi altına taşınamaz")
)

// Topic, konu ağacındaki bir düğüm.
//
// Path, kökten BU konu başlığına kadarki ataların kimlikleri — kendisi dahil DEĞİL
// (ADR-0011). Kök konu başlığının Path'i boştur.
//
//	Yazılım                 Path: []
//	Yazılım/Mimari          Path: ["yazilim-id"]
//	Yazılım/Mimari/DDD      Path: ["yazilim-id", "mimari-id"]
type Topic struct {
	ID       string
	UserID   string
	ParentID string
	Name     string
	Path     []string
}

// Level, konu başlığının kaçıncı seviyede olduğunu döner. Kök 1'dir.
//
// Ata sayısı + 1: kökün atası yok (0 ata) ve birinci seviyede.
func (h Topic) Level() int { return len(h.Path) + 1 }

// IsRoot, konu başlığının kök olduğunu söyler.
//
// Ölçüt ParentID'nin boş olması; ayrı bir "kök" tipi yok (03-sozluk).
func (h Topic) IsRoot() bool { return h.ParentID == "" }

// NormalizeName, adı saklanacak hâline getirir.
//
// Yalnız baştaki ve sondaki boşluklar kırpılıyor; ortadaki boşluklara
// dokunulmuyor — "Clean Architecture" iki kelime ve arasındaki boşluk adın
// parçası.
func NormalizeName(name string) string { return strings.TrimSpace(name) }

// ValidateName, adın biçimini doğrular ve normalize edilmiş hâlini döner.
//
// Kırpma doğrulamadan ÖNCE yapılıyor: kullanıcı kazara boşlukla başlayan bir
// ad girdiğinde reddedilmek yerine düzeltiliyor. Ama kırpıldıktan sonra boş
// kalan ad reddediliyor — yalnız boşluktan oluşan bir ad, ad değildir.
func ValidateName(name string) (string, error) {
	normalized := NormalizeName(name)

	if utf8.RuneCountInString(normalized) < MinNameRunes {
		return "", ErrNameEmpty
	}
	if utf8.RuneCountInString(normalized) > MaxNameRunes {
		return "", ErrNameTooLong
	}
	return normalized, nil
}

// CanCreateUnder, verilen üst başlığın altına yeni bir konu başlığı açılabileceğini
// söyler.
//
// parent nil ise yeni konu başlığı kök olur ve kök her zaman sınırın içindedir.
//
// Hesap: yeni konu başlığının seviyesi, üst başlığın seviyesinden bir fazla, yani
// len(parent.Path) + 2. Bu sayı MaxDepth'i geçmemeli.
func CanCreateUnder(parent *Topic) error {
	if parent == nil {
		return nil
	}
	if parent.Level()+1 > MaxDepth {
		return ErrDepthExceeded
	}
	return nil
}

// SubtreeHeight, bir alt ağacın kaç kat aşağı indiğini döner.
//
// root'un kendisi 0 sayılır: altında hiçbir konu başlığı yoksa yükseklik 0.
// descendants, root'un bütün torunları (root'un kendisi listede olsa da
// sonucu değiştirmiyor).
//
// Taşımada gerekiyor: taşınan konu başlığının yeni yeri sınırın içinde olsa bile EN
// DERİN TORUNU dışarı taşabilir. Yalnız taşınanın seviyesine bakmak bu
// durumu kaçırırdı.
func SubtreeHeight(root Topic, descendants []Topic) int {
	height := 0
	for _, d := range descendants {
		if d.ID == root.ID {
			continue
		}
		if drop := d.Level() - root.Level(); drop > height {
			height = drop
		}
	}
	return height
}

// CanMoveUnder, bir konu başlığının verilen üst başlığın altına taşınabileceğini söyler.
//
// newParent nil ise konu başlığı köke taşınıyor; kök her zaman birinci seviye
// olduğu için derinlik kontrolü yalnız alt ağacın yüksekliğine bakar.
//
// İki ayrı kural birlikte kontrol ediliyor çünkü ikisi de aynı işlemi
// reddediyor ve çağıranın ikisini ayrı ayrı sormayı unutma riski var.
func CanMoveUnder(moved Topic, newParent *Topic, subtreeHeight int) error {
	if err := checkCycle(moved, newParent); err != nil {
		return err
	}
	return checkMoveDepth(newParent, subtreeHeight)
}

// checkCycle, taşımanın ağacı halkaya çevirmediğini doğrular.
//
// İki durum yasak:
//
//	hedef, taşınanın KENDİSİ      -> konu başlığı kendi altına giremez
//	hedefin ata zinciri taşınanı  -> hedef taşınanın bir torunu, yani
//	taşıyor                          taşıma ağacı ağaçtan koparırdı
//
// İkinci kontrol ata zinciri sayesinde TEK alan okumasıyla cevaplanıyor.
// Yalnız ParentID olsaydı hedeften köke doğru zincir yürümek gerekirdi ve
// her adım bir sorgu olurdu.
func checkCycle(moved Topic, newParent *Topic) error {
	if newParent == nil {
		return nil
	}
	if newParent.ID == moved.ID {
		return ErrCycle
	}
	for _, ancestor := range newParent.Path {
		if ancestor == moved.ID {
			return ErrCycle
		}
	}
	return nil
}

// checkMoveDepth, taşınan alt ağacın tamamının sınırın içinde kaldığını
// doğrular.
//
// Hesap: taşınan konu başlığının yeni seviyesi + alt ağacın yüksekliği. Köke taşımada
// yeni seviye 1.
func checkMoveDepth(newParent *Topic, subtreeHeight int) error {
	newLevel := 1
	if newParent != nil {
		newLevel = newParent.Level() + 1
	}
	if newLevel+subtreeHeight > MaxDepth {
		return ErrDepthExceeded
	}
	return nil
}

// ChildPath, verilen üst başlığın altındaki bir konu başlığının ata zincirini üretir.
//
// parent nil ise sonuç boş dilim — kök konu başlığının atası yok.
//
// Dönen dilim parent.Path ile belleği PAYLAŞMIYOR: append sonucu paylaşan bir
// dilim döndürülse, iki kardeş konu başlığı aynı diziyi kullanır ve birinin
// değişmesi diğerini bozardı.
func ChildPath(parent *Topic) []string {
	if parent == nil {
		return []string{}
	}
	out := make([]string, 0, len(parent.Path)+1)
	out = append(out, parent.Path...)
	return append(out, parent.ID)
}
