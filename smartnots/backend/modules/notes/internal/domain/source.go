// ROL:     DOMAIN
//          Notun kaynak listesinin kuralları.
// KALIP:   -

package domain

import (
	"errors"
	"strings"
	"unicode/utf8"
)

const (
	// MaxSources, bir notun taşıyabileceği kaynak sayısı.
	//
	// Sınır var çünkü liste notun kaydının içinde duruyor ve belgenin
	// boyutuna ekleniyor. Elli kaynak bir okuma notu için zaten çok.
	MaxSources = 50

	// MaxSourceLabelRunes, kaynağın adının karakter sınırı.
	MaxSourceLabelRunes = 200
)

var (
	// ErrTooManySources, not kaynak sınırına ulaştı.
	ErrTooManySources = errors.New("kaynak sınırı doldu")

	// ErrSourceLabelTooLong, kaynak adı çok uzun.
	ErrSourceLabelTooLong = errors.New("kaynak adı çok uzun")

	// ErrSourceNotFound, kaynak bu notta yok.
	ErrSourceNotFound = errors.New("kaynak bulunamadı")
)

// Source, notun beslendiği bir adres.
//
// `Label` BOŞ OLABİLİR: kullanıcı adres yapıştırıp geçebiliyor. Boşsa
// ekranda adresin kendisi yazılıyor — zorunlu kılmak, her kaynak
// eklemeyi iki alanlık bir forma çevirirdi.
type Source struct {
	ID    string `json:"id" bson:"id"`
	URL   string `json:"url" bson:"url"`
	Label string `json:"label,omitempty" bson:"label,omitempty"`
}

// LegacySourceID, tek alanlı eski `sourceUrl`'den gelen kaynağın
// kimliği.
//
// SABİT bir dize ve bu bilinçli: eski kayıtta kimlik yok, yani bir
// yerden üretilmesi gerekiyor. Rastgele üretilseydi her okumada
// değişir ve kullanıcı o kaynağı silemezdi — silme isteği gönderdiği
// kimlik artık var olmazdı.
const LegacySourceID = "src-legacy"

// ValidateSource, kaynağı doğrular ve saklanacak hâlini döner.
//
// Adres kuralı tek alanlı `sourceUrl` ile AYNI: yalnız `http` ve
// `https`. Sebep de aynı — başka şema taşıyan bir adres tıklanabilir
// bağlantı olarak çizilirse o nota bakan kişinin tarayıcısında kod
// çalışabilir.
func ValidateSource(rawURL, rawLabel string) (Source, error) {
	url, err := ValidateSourceURL(rawURL)
	if err != nil {
		return Source{}, err
	}
	if url == "" {
		// Boş adres tek alanlı sürümde "kaynağı kaldır" demekti.
		// Listede kaldırmanın kendi yolu var, boş kaynak anlamsız.
		return Source{}, ErrSourceURLScheme
	}

	label := strings.TrimSpace(rawLabel)
	if utf8.RuneCountInString(label) > MaxSourceLabelRunes {
		return Source{}, ErrSourceLabelTooLong
	}

	return Source{URL: url, Label: label}, nil
}

// SourcesFromLegacy, eski tek alanlı kaynağı listeye çevirir.
//
// Liste doluysa eski alan GÖZ ARDI EDİLİYOR: ikisi birden doluysa
// doğru olan liste, çünkü listeye yazan kod eski alanı aynı anda
// temizliyor. Dolu bir listeyi eski alanla karıştırmak, kullanıcının
// sildiği kaynağı geri getirirdi.
func SourcesFromLegacy(sources []Source, legacyURL string) []Source {
	if len(sources) > 0 {
		return sources
	}
	if strings.TrimSpace(legacyURL) == "" {
		return nil
	}
	return []Source{{ID: LegacySourceID, URL: legacyURL}}
}
