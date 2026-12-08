// ROL:     DOMAIN
//          Kullanıcı ve ona bağlı iş kuralları: e-posta normalizasyonu,
//          şifre ve isim biçim kuralları. Hiçbir şey import etmez —
//          üçüncü parti kütüphane ve context yasak (ADR-0005, ADR-0009).
// KALIP:   -

package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// Şifre uzunluk sınırları — BAYT cinsinden, karakter değil.
//
// Üst sınır bir tercih değil, bcrypt'in kendi sınırı: 72 bayttan uzun girdinin
// fazlasını SESSİZCE atıyor. Kırpılmış bir şifre kabul edilseydi, 80 baytlık
// bir şifre yazan kullanıcı ilk 72 baytını bilen birine karşı korunmasız
// kalırdı ve bunu hiç öğrenemezdi. Bu yüzden kırpmak yerine reddediyoruz
// (ADR-0030, ADR-0027 kural 42).
const (
	MinPasswordBytes = 10
	MaxPasswordBytes = 72
)

// Kullanıcı ismi uzunluk sınırları — KARAKTER cinsinden.
//
// Bayt değil karakter: "Ömer" dört karakter ama beş bayt. Kullanıcı gördüğü
// harfi sayar, baytı değil.
const (
	MinDisplayNameRunes = 2
	MaxDisplayNameRunes = 50
)

// maxEmailLength, e-posta adresinin üst sınırı. RFC 5321'in sınırı bu;
// sınırsız bir alan veritabanına istediği kadar veri yazdırmanın yolu olur.
const maxEmailLength = 254

// İş kuralı hataları.
//
// Bunlar apperr DEĞİL: domain katmanı HTTP ve hata taksonomisi bilmez
// (ADR-0005). Application katmanı bunları apperr'e çeviriyor.
var (
	ErrEmailInvalid       = errors.New("e-posta adresi geçersiz")
	ErrPasswordTooShort   = errors.New("şifre çok kısa")
	ErrPasswordTooLong    = errors.New("şifre çok uzun")
	ErrDisplayNameInvalid = errors.New("kullanıcı ismi geçersiz")
)

// User, sisteme kayıtlı bir kullanıcı.
//
// Şifrenin kendisi burada YOK, yalnız özütü var. Şifre hiçbir yerde
// saklanmıyor, log'a yazılmıyor, hata mesajına konmuyor
// (ADR-0027 kural 8).
type User struct {
	ID           string
	Email        string
	DisplayName  string
	PasswordHash string
	CreatedAt    time.Time
}

// NormalizeEmail, e-posta adresini karşılaştırılabilir hâle getirir: baştaki
// ve sondaki boşluklar atılır, tamamı küçük harfe çevrilir.
//
// Normalizasyon tek yerde olmak zorunda. Olmasaydı "Omer@x.com" ile
// "omer@x.com" veritabanında iki ayrı kayıt olurdu ve tekil index ikisini de
// kabul ederdi — aynı posta kutusu iki hesap demek.
//
// Küçük harfe çevirme yerel ayara bağlı DEĞİL: Türkçe'de "I" küçük harfi
// noktasız "ı"dır ve yerel ayara duyarlı bir çevirme aynı adresi makineye
// göre farklı normalleştirirdi.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidateEmail, adresin biçim kurallarını denetler.
//
// Tam RFC doğrulaması YAPILMIYOR ve yapılmamalı: RFC 5322'nin izin verdiği
// biçimler pratikte kimsenin kullanmadığı kadar geniş, onu kodlamaya çalışan
// düzenli ifadeler ünlü birer hata kaynağı. Burada yalnız "açıkça yanlış
// olanı" eliyoruz; adresin gerçekten çalıştığını doğrulayan tek şey oraya
// gönderilen doğrulama kodu (ADR-0030).
func ValidateEmail(email string) error {
	if email == "" {
		return ErrEmailInvalid
	}
	if len(email) > maxEmailLength {
		return ErrEmailInvalid
	}
	// Boşluk içeren adres yok.
	if strings.ContainsAny(email, " \t\r\n") {
		return ErrEmailInvalid
	}

	// TAM OLARAK bir @ olmalı. strings.Cut ilkini alır; ikinci bir @ kalırsa
	// adres geçersiz.
	local, domain, found := strings.Cut(email, "@")
	if !found || local == "" || domain == "" {
		return ErrEmailInvalid
	}
	if strings.Contains(domain, "@") {
		return ErrEmailInvalid
	}

	// Alan adı en az bir nokta taşımalı ve nokta kenarda olmamalı:
	// "a@b" ve "a@.com" ile "a@b." elenir.
	if !strings.Contains(domain, ".") ||
		strings.HasPrefix(domain, ".") ||
		strings.HasSuffix(domain, ".") ||
		strings.Contains(domain, "..") {
		return ErrEmailInvalid
	}
	return nil
}

// ValidatePassword, şifrenin uzunluk kurallarını denetler.
//
// Şifrenin KENDİSİ hata mesajına girmez; dönen hata yalnız kuralı söyler
// (ADR-0027 kural 22).
//
// Karmaşıklık kuralı (büyük harf, rakam, sembol) BİLEREK yok: uzunluk
// karmaşıklıktan daha çok koruyor ve karmaşıklık kuralı insanları
// "Sifre123!" gibi tahmin edilebilir kalıplara itiyor.
func ValidatePassword(password string) error {
	// len() bayt sayar — bcrypt'in saydığı birim de bu.
	switch n := len(password); {
	case n < MinPasswordBytes:
		return ErrPasswordTooShort
	case n > MaxPasswordBytes:
		return ErrPasswordTooLong
	default:
		return nil
	}
}

// ValidateDisplayName, kullanıcı isminin biçim kurallarını denetler.
//
// İsim TEKİL DEĞİL: iki kişi aynı ismi taşıyabilir. Giriş e-posta ile
// yapıldığı için ismin tekilliğine ihtiyaç yok, ve tekillik zorlamak
// kullanıcıyı "omer_1987" gibi adlara iterdi.
func ValidateDisplayName(name string) error {
	trimmed := strings.TrimSpace(name)
	if n := utf8.RuneCountInString(trimmed); n < MinDisplayNameRunes ||
		n > MaxDisplayNameRunes {
		return ErrDisplayNameInvalid
	}
	// Satır sonu ve sekme isimde yer almaz: log satırını bölüyor ve arayüzde
	// yerleşimi bozuyor.
	if strings.ContainsAny(trimmed, "\r\n\t") {
		return ErrDisplayNameInvalid
	}
	return nil
}

// NormalizeDisplayName, ismin kenar boşluklarını atar.
func NormalizeDisplayName(name string) string {
	return strings.TrimSpace(name)
}
