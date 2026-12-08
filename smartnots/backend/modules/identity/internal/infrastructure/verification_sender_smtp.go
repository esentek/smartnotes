// ROL:     DRIVEN ADAPTER
//          application/verification_sender.go'daki VerificationSender
//          outbound port'unun ÜRETİM uyarlaması. Gövdesi bu fazda yazılmadı
//          (ADR-0030).
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"errors"
)

// ErrSMTPNotImplemented, gerçek e-posta göndericisinin henüz yazılmadığını
// söyler.
var ErrSMTPNotImplemented = errors.New(
	"gerçek e-posta gönderimi (smtp) henüz yazılmadı")

// SMTPVerificationSender, gerçek e-posta gönderen gönderici.
//
// Bu fazda YAPICISI HATA DÖNÜYOR. Sebebi önemli: "henüz yazılmadı" durumu
// AÇILIŞTA patlıyor, ilk kullanıcı kayıt olmaya çalıştığında değil. Yapıcı
// sessizce kurulsaydı uygulama ayağa kalkar, kullanıcı formu doldurur ve kod
// hiç gelmezdi — hata ancak o an anlaşılırdı (ADR-0030).
type SMTPVerificationSender struct{}

// NewSMTPVerificationSender, HER ZAMAN hata döner.
func NewSMTPVerificationSender() (*SMTPVerificationSender, error) {
	return nil, ErrSMTPNotImplemented
}

// Send, hata döner. Yapıcı zaten hata döndürdüğü için buraya hiç
// gelinmiyor; metot yalnız arayüzü karşılamak için duruyor.
func (*SMTPVerificationSender) Send(
	_ context.Context, _, _ string,
) (effective, devCode string, err error) {
	return "", "", ErrSMTPNotImplemented
}
