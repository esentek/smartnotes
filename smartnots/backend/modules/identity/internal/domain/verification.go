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

// Verification, bir e-posta adresi için açılmış doğrulama kaydı.
//
// HESAP DEĞİL: hesap kod doğrulandıktan sonra açılıyor. Böylece hiç
// doğrulanmamış adreslerden kullanıcı kaydı birikmiyor ve kimse başkasının
// adresini "rezerve" edemiyor (ADR-0027 kural 38).
type Verification struct {
	// Email, normalize edilmiş adres. Aynı zamanda kaydın kimliği: adres
	// başına tek açık kod kuralı veri modeliyle zorlanıyor, kodla değil.
	Email string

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
