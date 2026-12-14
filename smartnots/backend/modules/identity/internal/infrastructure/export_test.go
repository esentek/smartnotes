// Testlerin paketin iç durumunu okuyabilmesi için açılan tek
// pencere. Dosya adı _test.go ile bittiği için ÜRETİM DERLEMESİNE
// GİRMİYOR — Go'nun bu iş için önerdiği kalıp.

package infrastructure

import "time"

// LimiterSize, sınırlayıcının bellekte tuttuğu anahtar sayısını döner.
// Temizliğin çalıştığını doğrulayan test bunu kullanıyor.
func LimiterSize(l *RateLimiter) int { return l.size() }

// SMTPMessage, göndericinin kuracağı postanın tamamını döner.
//
// Gövdeyi sınamanın tek yolu bu: gerçek gönderim TLS ve kimlik doğrulama
// gerektiriyor, mesajın içeriği ise onlardan bağımsız.
func SMTPMessage(g *SMTPVerificationSender, email, code string) string {
	return g.message(email, code)
}

// NewSMTPSenderWithoutDialing, bağlantı DENEMEDEN gönderici kurar.
//
// Yalnız test için: gerçek yapıcı açılışta bağlanıyor ve o davranışın
// kendisi ayrıca sınanıyor. Mesaj gövdesini sınamak için sunucuya ihtiyaç
// yok.
func NewSMTPSenderWithoutDialing(a SMTPSettings) *SMTPVerificationSender {
	return &SMTPVerificationSender{settings: a, timeout: smtpTimeout}
}

// SetSMTPTimeout, göndericinin zaman aşımını testte kısaltır.
//
// Gerçek sınır on saniye; onu bekleyen bir test paketin süresini on saniye
// uzatırdı.
func SetSMTPTimeout(g *SMTPVerificationSender, d time.Duration) {
	g.timeout = d
}
