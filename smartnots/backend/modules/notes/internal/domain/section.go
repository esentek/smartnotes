// ROL:     DOMAIN
//          Bölümün kuralları: ad biçimi, gövde sınırı, sıra ve bir nottaki
//          bölüm sayısı. Hiçbir şey import etmiyor — üçüncü parti kütüphane
//          ve context yasak (ADR-0005).
// KALIP:   -

package domain

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// MaxSectionsPerNote, bir notta en fazla kaç bölüm olabilir.
//
// Sayı var olan sınırların mantığından geliyor (ADR-0036, 10 design →
// karar 7): gerçekçi kullanımın bir basamak üstü. Uzun bir kitabın bölüm
// sayısı ~50; 100 kimseyi engellemiyor ama iki şeyi önlüyor — konu
// ağacındaki sayfa listesinin çizilemez hâle gelmesini ve gövdesiz liste
// sorgusunun sayfalanma ihtiyacı doğurmasını.
//
// Sınırsız bırakılamaz: bölümün kendi gövdesi var, yani sınırsız bölüm
// sınırsız gövde demek.
const MaxSectionsPerNote = 100

// MaxSectionTitleRunes, bölüm adının karakter sınırı.
//
// NOT ADIYLA AYNI ve bilinçli olarak aynı sabitten türüyor: `note-sections`
// spec'i "uzunluk sınırı not adıyla aynıdır" diyor. Ayrı bir sayı yazılsaydı
// ikisi zamanla ayrı düşerdi.
const MaxSectionTitleRunes = MaxTitleRunes

var (
	// ErrSectionTitleEmpty, bölüm adı boş ya da yalnız boşluktan oluşuyor.
	ErrSectionTitleEmpty = errors.New("bölüm adı boş olamaz")

	// ErrSectionTitleTooLong, bölüm adı üst sınırı aşıyor.
	ErrSectionTitleTooLong = errors.New("bölüm adı çok uzun")

	// ErrTooManySections, nottaki bölüm sayısı sınıra ulaşmış.
	ErrTooManySections = errors.New(
		"bir notta en fazla 100 bölüm olabilir")

	// ErrSectionNoteRequired, bölüm bir not olmadan oluşturulmak isteniyor.
	ErrSectionNoteRequired = errors.New("bölüm bir notun altında olmalı")

	// ErrSectionNesting, bölüm başka bir bölümün altına konulmak isteniyor.
	//
	// Bölümler DÜZ (ADR-0036 madde 3): bölüm bir sayfa demekse "sayfa
	// içindeki sayfa" diye bir şey yok. Derinlik sayfa içinde ara başlıkla
	// sağlanıyor.
	ErrSectionNesting = errors.New("bölümün alt bölümü olamaz")

	// ErrSectionOrderRange, verilen sıra nottaki bölüm aralığının dışında.
	ErrSectionOrderRange = errors.New("bölüm sırası aralığın dışında")
)

// Section, bir notun ayrı sayfası.
//
// Notun KENDİSİ birinci sayfadır ve onun için bir Section kaydı YOKTUR
// (ADR-0036 madde 2): birinci sayfanın adı notun adı, gövdesi notun
// gövdesidir. Bölümler ikinci sayfadan başlar.
//
// NEDEN NOTUN İÇİNDE GÖMÜLÜ DEĞİL: ADR-0011'in dört gömme ölçütünden ikisi
// bölüm için ters cevap veriyor — bir sayfa okunurken diğer sayfaların
// gövdesi gerekmiyor ve bir bölüme yazmak diğerine dokunmuyor. Gömülü
// olsaydı tek sayfayı çizmek bütün gövdeleri okumak, her otomatik kayıt da
// hepsini yeniden yazmak demekti (10 design → karar 1).
//
// ParentID ALANI YOK ve olmaması bilinçli: bölümler iç içe geçmiyor.
//
// TopicID ALANI YOK: bölüm notun konu başlığını devralıyor. Kopyalansaydı
// konu başlığı taşınınca ikinci bir güncelleme gerekirdi — ADR-0011 aynı
// kalıbı nota `headingPath` yazmak için reddetti (10 design → karar 11).
type Section struct {
	ID     string
	UserID string
	NoteID string

	// Order, bölümün not içindeki sırası. Tam sayı; sıra değiştiğinde
	// etkilenen aralık yeniden numaralanıyor (10 design → karar 10).
	//
	// GÖRÜNEN NUMARA BURADA YOK: "1." ya da "2.1" saklanmıyor, bu sıradan
	// hesaplanıyor (ADR-0036 madde 6). Saklansaydı her ekleme ve taşımada
	// bütün numaraların yeniden yazılması gerekirdi ve yarıda kalan bir
	// yazma numaraları sırayla uyuşmaz hâle getirirdi.
	Order int

	Title string

	// Body, bölümün gövdesi. Notun gövdesiyle AYNI tip ve aynı beyaz
	// listeden geçiyor (ADR-0036 madde 5): ikinci bir gövde biçimi yok.
	Body Document

	// Annotations, bölümün açıklamaları. Bölümün İÇİNDE yaşıyorlar —
	// notun açıklamalarının notun içinde yaşadığı gibi.
	//
	// Açıklama, gövdesinin bulunduğu kaydın içinde durur (10 design →
	// karar 2). Bu yüzden açıklamada "hangi gövdeye bağlı" diye bir alan
	// YOK: soru yapıyla cevaplanıyor. Alan olsaydı gövde bir dokümanda,
	// açıklaması başka dokümanda durabilirdi ve ADR-0011'in "birlikte
	// değişiyor" gerekçesi kırılırdı.
	Annotations []Annotation
}

// ValidateSectionTitle, bölüm adının biçimini doğrular ve saklanacak hâlini
// döner.
//
// Kırpma doğrulamadan ÖNCE, not adında olduğu gibi: baştaki boşluk kazadır,
// reddetmek yerine düzeltiliyor.
//
// TEKİLLİK KONTROLÜ YOK. Aynı notun iki bölümü aynı adı taşıyabilir
// (`note-sections` spec'i): bölüm sırayla anılıyor, adıyla adreslenmiyor.
// Konu başlığında aynı üst altında ad tekildi; orada ad bir gezinme
// anahtarıydı.
func ValidateSectionTitle(title string) (string, error) {
	normalized := strings.TrimSpace(title)

	if utf8.RuneCountInString(normalized) < 1 {
		return "", ErrSectionTitleEmpty
	}
	if utf8.RuneCountInString(normalized) > MaxSectionTitleRunes {
		return "", ErrSectionTitleTooLong
	}
	return normalized, nil
}

// ValidateSectionBody, bölümün gövdesini doğrular ve temizlenmiş hâlini
// döner.
//
// Notun gövdesiyle AYNI fonksiyondan geçiyor. İkinci bir gövde yolu
// YAZILMIYOR: beyaz liste tek yerde kalsın (ADR-0032). Burada ayrı bir
// doğrulama olsaydı istemci bir tipi birinde yazıp diğerinde
// kaybedebilirdi.
//
// Tanınmayan düğüm atılıyor, hata DÖNMÜYOR ve çocukları kurtarılıyor —
// davranış ADR-0032'den geliyor.
func ValidateSectionBody(d Document) (Document, error) {
	return ValidateDocument(d)
}

// ValidateSectionCount, yeni bir bölüm eklenebilir mi diye bakar.
//
// `current` eklemeden ÖNCEki bölüm sayısı. Sınıra ulaşıldığında hata
// dönüyor ve sebebi kullanıcıya yazılıyor — sessizce atlamak kullanıcının
// eklediğini kaybettirirdi.
func ValidateSectionCount(current int) error {
	if current >= MaxSectionsPerNote {
		return ErrTooManySections
	}
	return nil
}

// ValidateSectionAnnotationCount, bölüme yeni bir açıklama eklenebilir mi
// diye bakar.
//
// Sınır notunkiyle AYNI (MaxAnnotationsPerNote): bölümün gövdesi notun
// gövdesiyle aynı tip ve aynı araç çubuğunu kullanıyor, açıklama davranışı
// da aynı olmalı.
func ValidateSectionAnnotationCount(current int) error {
	if current >= MaxAnnotationsPerNote {
		return ErrTooManyAnnotations
	}
	return nil
}

// ValidSectionID, bölüm kimliğinin biçimini doğrular.
//
// Açıklama kimliğiyle aynı biçim: 24 küçük harf onaltılık karakter.
// Biçim ELLE kontrol ediliyor, veritabanı sürücüsüyle değil — domain
// hiçbir şey import etmiyor (ADR-0005).
//
// Bölüm referansının (`sectionRef`) niteliği de bu kontrolden geçiyor.
func ValidSectionID(s string) bool {
	return ValidAnnotationID(s)
}

// ValidateSectionOwner, bölümün istenen nota ve hesaba ait olduğunu
// doğrular.
//
// Hiçbir sorgu yalnız bölüm kimliğiyle çalışmaz (ADR-0012): kimlik doğru
// bilinse bile başka hesabın notuna ait bir bölüme erişilemiyor. Bu kontrol
// depo katmanının sorgusunu DEĞİŞTİRMİYOR, ona ek olarak duruyor — sorgu da
// `userId` ve `noteId` taşıyor.
func ValidateSectionOwner(s Section, userID, noteID string) bool {
	if s.UserID == "" || s.NoteID == "" {
		return false
	}
	return s.UserID == userID && s.NoteID == noteID
}
