// ROL:     DOMAIN
//          Resim dosyasının kuralları: hangi tip kabul ediliyor, kimliği
//          neye benziyor, gövdedeki adresi nasıl yazılıyor.
// KALIP:   -

package domain

import (
	"bytes"
	"errors"
)

// Resim tipleri. Dördü dışında hiçbir şey kabul edilmiyor (ADR-0033).
//
// SVG BİLEREK YOK: SVG bir resim değil, içinde betik çalıştırabilen bir
// belge. Beyaz listeye girseydi, yüklenen her dosya tarayıcıda kod
// çalıştırma ihtimali taşırdı.
const (
	MimePNG  = "image/png"
	MimeJPEG = "image/jpeg"
	MimeGIF  = "image/gif"
	MimeWEBP = "image/webp"
)

// MaxImageSniff, tipi anlamak için okunması yeten bayt sayısı.
//
// WEBP imzası 12. bayta kadar gidiyor; gerisi fazladan okuma olurdu.
const MaxImageSniff = 16

// FileIDLength, dosya kimliğinin uzunluğu (24 onaltılık karakter).
const FileIDLength = 24

var (
	// ErrFileTypeNotAllowed, dosya izin verilen resim tiplerinden biri
	// değil.
	ErrFileTypeNotAllowed = errors.New("dosya tipi kabul edilmiyor")

	// ErrFileEmpty, dosyada hiç bayt yok.
	ErrFileEmpty = errors.New("dosya boş")

	// ErrFileTooLarge, dosya boyut sınırını aşıyor.
	ErrFileTooLarge = errors.New("dosya çok büyük")

	// ErrFileIDInvalid, kimlik biçimi bozuk.
	ErrFileIDInvalid = errors.New("dosya kimliği geçersiz")

	// ErrFileNotFound, dosya yok ya da bu kullanıcının değil. İKİSİ AYNI
	// hata: ayrım yapılsaydı cevabın kendisi kaydın varlığını söylerdi
	// (ADR-0012).
	ErrFileNotFound = errors.New("dosya bulunamadı")

	// ErrFileStoreUnavailable, depo yapılandırılmamış.
	ErrFileStoreUnavailable = errors.New("dosya deposu yapılandırılmamış")
)

// SniffImageMime, dosyanın İÇERİĞİNDEN tipini okur.
//
// İSTEMCİNİN SÖYLEDİĞİNE BAKILMIYOR. `Content-Type` başlığı ve dosya
// adı istemciden geliyor; ikisi de serbestçe yazılabiliyor. Bir betik
// dosyası `image/png` diye gönderilip diske yazılabilirdi.
//
// Baytların başındaki imza (magic number) dosyanın kendi söylediği şey
// ve istemci onu değiştiremiyor — değiştirirse zaten o tipte bir dosya
// olmaktan çıkıyor.
//
// Tanınmayan imza için boş dize dönüyor.
func SniffImageMime(head []byte) string {
	switch {
	case bytes.HasPrefix(head, []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}):
		return MimePNG

	case bytes.HasPrefix(head, []byte{0xFF, 0xD8, 0xFF}):
		return MimeJPEG

	case bytes.HasPrefix(head, []byte("GIF87a")),
		bytes.HasPrefix(head, []byte("GIF89a")):
		return MimeGIF

	// WEBP: "RIFF" + dört baytlık uzunluk + "WEBP".
	case len(head) >= 12 &&
		bytes.HasPrefix(head, []byte("RIFF")) &&
		bytes.Equal(head[8:12], []byte("WEBP")):
		return MimeWEBP
	}

	return ""
}

// ExtensionFor, tipin dosya uzantısı.
//
// Uzantı İSTEMCİDEN GELEN DOSYA ADINDAN alınmıyor, tipten üretiliyor:
// dosya adı kullanıcı girdisi ve yola girmesi yasak.
func ExtensionFor(mime string) string {
	switch mime {
	case MimePNG:
		return ".png"
	case MimeJPEG:
		return ".jpg"
	case MimeGIF:
		return ".gif"
	case MimeWEBP:
		return ".webp"
	}
	return ""
}

// ValidFileID, kimliğin biçimini doğrular: 24 küçük harf onaltılık.
//
// Elle yazılıyor çünkü `domain` hiçbir şey import etmiyor — düzenli
// ifade paketi de dahil (ADR-0005).
func ValidFileID(s string) bool {
	if len(s) != FileIDLength {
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

// fileSrcPrefix, gövdedeki resim adresinin değişmeyen başı.
//
// `pkg/httpserver.APIBasePath` ile aynı olmak zorunda ama ORADAN
// okunmuyor: domain hiçbir şey import etmiyor. Bir test aynılığı
// sınıyor.
const fileSrcPrefix = "/api/v1/files/"

// FileSrc, dosyanın gövdeye yazılan adresi.
func FileSrc(id string) string {
	return fileSrcPrefix + id
}

// FileIDFromSrc, adresin içindeki kimliği çıkarır.
//
// Adres BİZİM ucumuzun biçiminde değilse boş dize dönüyor. Serbest
// adres kabul edilseydi beyaz liste hotlink'e açılırdı: sunucu
// `<img src="https://baskasite/takip.gif">` taşıyan bir gövdeyi kabul
// eder ve her not açılışında o siteye istek giderdi (ADR-0020,
// 07 design → karar 16).
func FileIDFromSrc(src string) string {
	if len(src) != len(fileSrcPrefix)+FileIDLength {
		return ""
	}
	if src[:len(fileSrcPrefix)] != fileSrcPrefix {
		return ""
	}

	id := src[len(fileSrcPrefix):]
	if !ValidFileID(id) {
		return ""
	}
	return id
}

// MaxAltRunes, resmin alt metninin bayt sınırı.
//
// Alt metin kullanıcının yazdığı şey ve belgede saklanıyor; sınırsız
// olsaydı gövde sınırını dolaşmanın bir yolu olurdu.
const MaxAltRunes = 500
