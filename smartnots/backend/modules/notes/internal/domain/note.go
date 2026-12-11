// ROL:     DOMAIN
//          Notun kuralları: ad biçimi, gövde sınırı, kaynak linkinin
//          şeması. Hiçbir şey import etmiyor — üçüncü parti kütüphane ve
//          context yasak (ADR-0005).
// KALIP:   -

package domain

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// MaxTitleRunes, not adının en fazla kaç KARAKTER olabileceği.
//
// Konu başlığında sınır 100; notta 200. Fark bilinçli: konu başlığı bir
// gezinme adı ("Mimari"), not adı ise bir makalenin başlığı ve alt
// başlığıyla birlikte kopyalandığında 100'ü rahat geçiyor.
//
// Bayt değil karakter: Türkçe harfler UTF-8'de iki bayt tutuyor, bayt
// sayımı sınırı Türkçe adlar için sessizce yarıya indirirdi.
const MaxTitleRunes = 200

// MaxBodyRunes, gövdenin en fazla kaç karakter olabileceği.
//
// Yaklaşık on beş bin kelime — çok uzun bir makale bile rahat sığıyor.
// Sınırsız bırakılsaydı tek bir not sayfayı yavaşlatır, açıklama
// konumlarının yeniden hesabını (sonraki faz) ağırlaştırır ve bir kullanıcı
// veritabanını hızla şişirebilirdi.
const MaxBodyRunes = 100_000

// İzin verilen şemalar. Liste BEYAZ: tanımadığımız her şey reddediliyor.
// Kara liste yapılsaydı bir şema atlandığında açık kalırdı.
const (
	schemeHTTP  = "http://"
	schemeHTTPS = "https://"
)

var (
	// ErrTitleEmpty, not adı boş ya da yalnız boşluktan oluşuyor.
	ErrTitleEmpty = errors.New("not adı boş olamaz")

	// ErrTitleTooLong, not adı üst sınırı aşıyor.
	ErrTitleTooLong = errors.New("not adı çok uzun")

	// ErrBodyTooLong, gövde üst sınırı aşıyor.
	ErrBodyTooLong = errors.New("not gövdesi çok uzun")

	// ErrSourceURLScheme, kaynak linki izin verilen şemalardan birini
	// taşımıyor.
	ErrSourceURLScheme = errors.New("kaynak linki şeması kabul edilmiyor")

	// ErrTopicRequired, not bir konu başlığı olmadan oluşturulmak isteniyor.
	ErrTopicRequired = errors.New("not bir konu başlığı altında olmalı")

	// ErrStatusInvalid, verilen değer dört statüden biri değil.
	ErrStatusInvalid = errors.New("okuma statüsü tanınmıyor")
)

// Note, bir konu başlığının altında duran okuma notu.
//
// UpdatedAt BURADA YOK ve bu bilinçli: zaman damgası bir saklama detayı.
// Listenin "en son dokunulan üstte" sıralanmasını sağlıyor, notun
// kurallarıyla ilgisi yok. Ata zinciri (Topic.Path) de aynı sebeple
// yanıtın dışında tutulmuştu.
type Note struct {
	ID      string
	UserID  string
	TopicID string
	Title   string
	// Sources, notun beslendiği adresler.
	//
	// Tek alanlı `SourceURL` BURADA YOK: bir not birden çok kaynaktan
	// besleniyor ve iki yerde aynı bilgiyi tutmak ikisinin zamanla ayrı
	// düşmesi demekti (07 design → karar 18). Eski kayıtlar okunurken
	// listeye çevriliyor.
	Sources []Source
	Body    Document
	Status  ReadingStatus

	// Annotations, notun açıklamaları. Notun İÇİNDE yaşıyorlar
	// (ADR-0011): ayrı koleksiyon yok, çünkü not açıldığında hepsi
	// birlikte okunuyor, not silinince birlikte gidiyor ve gövdeyle
	// birlikte değişiyorlar.
	//
	// Gövdeyle BAĞLARI işaretler üzerinden: her açıklamanın kimliği
	// gövdedeki bir `annotation` işaretinin `id` niteliğinde duruyor.
	// İkisi ayrı düştüğünde gövde kazanıyor (07 design → karar 10).
	Annotations []Annotation
}

// ValidateTitle, not adının biçimini doğrular ve saklanacak hâlini döner.
//
// Kırpma doğrulamadan ÖNCE: kullanıcı kazara boşlukla başlayan bir ad
// girdiğinde reddedilmek yerine düzeltiliyor. Kırpıldıktan sonra boş kalan
// ad reddediliyor.
//
// TEKİLLİK KONTROLÜ YOK. Konu başlığında aynı üst altında aynı ad
// yasaktı; notta serbest. Sebep: başlık bir gezinme aracı, not bir
// içerik — iki ayrı makalenin adı aynı olabilir ve kullanıcıyı ad
// uydurmaya zorlamak işine engel olur.
func ValidateTitle(title string) (string, error) {
	normalized := strings.TrimSpace(title)

	if utf8.RuneCountInString(normalized) < 1 {
		return "", ErrTitleEmpty
	}
	if utf8.RuneCountInString(normalized) > MaxTitleRunes {
		return "", ErrTitleTooLong
	}
	return normalized, nil
}

// ValidateBody, DÜZ METİN gövdeyi doğrular.
//
// 06-zengin-metin ile gövde belgeye döndü; bu fonksiyon YALNIZ eski
// kayıtların okunduğu yolda kullanılıyor (design → karar 5). Yeni yazma
// yolu `ValidateDocument` çağırıyor.
//
// Boş gövde geçerli: not boş gövdeyle açılıyor, kullanıcı makaleyi sonra
// yapıştırıyor.
//
// Gövde KIRPILMIYOR. Ad kırpılıyor çünkü baştaki boşluk orada kazadır;
// gövdede ise girinti metnin parçası olabilir.
func ValidateBody(body string) (string, error) {
	if utf8.RuneCountInString(body) > MaxBodyRunes {
		return "", ErrBodyTooLong
	}
	return body, nil
}

// ValidateSourceURL, kaynak linkini doğrular ve saklanacak hâlini döner.
//
// Boş değer geçerli: kaynak linki isteğe bağlı.
//
// Yalnız `http://` ve `https://` kabul ediliyor. Sebep somut: başka şema
// taşıyan bir adres not sayfasında tıklanabilir bağlantı olarak çizilirse,
// o nota bakan kişinin tarayıcısında kod çalışabilir. Paylaşım yeteneği
// geldiğinde bu BAŞKASININ tarayıcısı demek.
//
// Kontrol `net/url` ile DEĞİL dizge üzerinden yapılıyor: `modules/` ağacında
// `net/url` ve `net/http` yasak ve bu yasak testle zorlanıyor (ADR-0020).
// Yasağın sebebi, bu modülden dışarı bir ağ çağrısının kazara doğmaması.
func ValidateSourceURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}

	for _, scheme := range []string{schemeHTTPS, schemeHTTP} {
		if !hasPrefixFold(trimmed, scheme) {
			continue
		}
		// Şemadan sonra en az bir karakter olmalı: "https://" tek başına
		// bir adres değil ve tıklanabilir bir bağlantı olarak çizilmemeli.
		if len(trimmed) == len(scheme) {
			return "", ErrSourceURLScheme
		}
		return trimmed, nil
	}
	return "", ErrSourceURLScheme
}

// hasPrefixFold, büyük-küçük harf farkını yok sayarak önek karşılaştırır.
//
// strings.ToLower KULLANILMIYOR: o Unicode varsayılanını uyguluyor ve
// Türkçede "I" harfini yanlış çeviriyor. Burada yalnız ASCII bir şema
// karşılaştırılıyor, ama alışkanlık olarak doğru araç kullanılıyor —
// aynı hata konu başlığı ad tekilliğinde gerçek bir soruna yol açmıştı.
func hasPrefixFold(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	return strings.EqualFold(s[:len(prefix)], prefix)
}

// ValidateStatus, verilen değerin dört statüden biri olduğunu doğrular.
func ValidateStatus(s ReadingStatus) error {
	if !IsValidReadingStatus(s) {
		return ErrStatusInvalid
	}
	return nil
}
