// ROL:     DOMAIN
//          E-posta doğrulama kaydı ve deneme kuralı. Kodun KENDİSİ burada
//          yok — yalnız özütü ve sayaç (ADR-0030).
// KALIP:   -

package domain

import "time"

// CodeDigits, doğrulama kodunun hane sayısı.
//
// Altı hane bir milyon olasılık demek. Tek başına az; güvenliği sağlayan şey
// kodun on dakikalık ömrü, beş deneme sınırı ve hız sınırının birleşimi
// (ADR-0030).
const CodeDigits = 6

// Doğrulama kodunun AMACI.
//
// Tek bir kod havuzu olsaydı kayıt için istenen bir kod şifre sıfırlamada
// kullanılabilirdi. Pratikte saldırganın yine posta kutusuna erişmesi
// gerekiyor — yani açık değil. Ama iki akışın kodları birbirinin yerine
// geçiyorsa, ileride birinin kuralı değişince (ömür, deneme sayısı, hız
// sınırı) ötekinin ne olacağı belirsiz kalır. Alan bir satır, belirsizlik
// kalıcı.
const (
	// PurposeRegister, hesap açmak için istenen kod.
	PurposeRegister = "register"

	// PurposePasswordReset, şifre sıfırlamak için istenen kod.
	PurposePasswordReset = "password-reset"
)

// ValidPurpose, amacın tanınıp tanınmadığı.
func ValidPurpose(s string) bool {
	return s == PurposeRegister || s == PurposePasswordReset
}

// Verification, bir e-posta adresi için açılmış doğrulama kaydı.
//
// HESAP DEĞİL: hesap kod doğrulandıktan sonra açılıyor. Böylece hiç
// doğrulanmamış adreslerden kullanıcı kaydı birikmiyor ve kimse başkasının
// adresini "rezerve" edemiyor (ADR-0027 kural 38).
type Verification struct {
	// Email, normalize edilmiş adres.
	Email string

	// Purpose, kodun ne için istendiği: kayıt ya da şifre sıfırlama.
	//
	// EMAIL İLE BİRLİKTE kaydın kimliğini kuruyor: "adres başına tek açık
	// kod" kuralı "adres ve amaç başına tek açık kod"a dönüştü ve yine
	// veri modeliyle zorlanıyor, kodla değil.
	//
	// Pratikteki sonucu şu: kayıt kodu istemek, duran bir şifre sıfırlama
	// kodunu öldürmüyor.
	Purpose string

	// CodeHash, kodun bcrypt özütü. Kod açık saklanmıyor
	// (ADR-0027 kural 36).
	//
	// Burada bcrypt kullanılıyor, SHA-256 değil: kod yalnız bir milyon
	// olasılıklı, yani düşük entropili. Bcrypt'in yavaşlığı tam olarak düşük
	// entropili girdiyi korumak için var.
	CodeHash string

	// Attempts, yapılmış yanlış deneme sayısı.
	Attempts int

	ExpiresAt time.Time
	CreatedAt time.Time
}

// IsExpired, kodun süresinin geçtiğini söyler.
func (v Verification) IsExpired(now time.Time) bool {
	return !now.Before(v.ExpiresAt)
}

// CanAttempt, bu kayıt üzerinde yeni bir deneme yapılabileceğini söyler.
//
// maxAttempts yapılandırmadan geliyor; domain sabit bir sayı dayatmıyor.
// Sınır aşılınca kod ölüyor: devam etmek için yeni kod isteniyor. Sınır
// olmazsa altı haneli bir kod kaba kuvvetle bulunur (ADR-0027 kural 37).
func (v Verification) CanAttempt(now time.Time, maxAttempts int) bool {
	return !v.IsExpired(now) && v.Attempts < maxAttempts
}
