// ROL:     DRIVEN ADAPTER
//          infrastructure/verification_sender_dev.go ve
//          verification_sender_smtp.go testleri.
// KALIP:   -

package infrastructure_test

import (
	"context"
	"errors"
	"testing"

	"smartnots/modules/identity/internal/infrastructure"
)

func TestDevSenderReturnsTheConfiguredCode(t *testing.T) {
	s, err := infrastructure.NewDevVerificationSender("11111")
	if err != nil {
		t.Fatalf("gönderici kurulamadı: %v", err)
	}

	// Çağıranın ürettiği rastgele kod yerine sabit kod dönüyor.
	effective, devCode, err := s.Send(
		context.Background(), "omer@example.com", "483921")
	if err != nil {
		t.Fatalf("gönderim başarısız: %v", err)
	}

	// İKİ DEĞER AYNI OLMALI: saklanan özüt kullanıcıya söylenen kodun özütü
	// olmak zorunda. Farklı olsalardı kullanıcıya "11111 gir" denip rastgele
	// kodun özütü saklanırdı ve hiçbir kod kabul edilmezdi.
	if effective != "11111" {
		t.Errorf("saklanacak kod %q, beklenen 11111", effective)
	}
	if devCode != "11111" {
		t.Errorf("bildirilen kod %q, beklenen 11111", devCode)
	}
	if effective != devCode {
		t.Error("saklanan kod ile bildirilen kod ayrıştı")
	}
}

func TestDevSenderWithoutCodeIsRefused(t *testing.T) {
	// Kod koda GÖMÜLÜ DEĞİL, yapılandırmadan geliyor; eksikse gönderici
	// kurulmuyor ve uygulama açılmıyor (ADR-0030).
	if _, err := infrastructure.NewDevVerificationSender(""); err == nil {
		t.Error("kodsuz geliştirme göndericisi kuruldu")
	}
}

func TestSMTPSenderRefusesToStart(t *testing.T) {
	// "Henüz yazılmadı" durumu AÇILIŞTA patlıyor, ilk kullanıcı kayıt
	// olmaya çalıştığında değil. Yapıcı sessizce kurulsaydı uygulama ayağa
	// kalkar, kullanıcı formu doldurur ve kod hiç gelmezdi (ADR-0030).
	s, err := infrastructure.NewSMTPVerificationSender()
	if err == nil {
		t.Fatal("smtp göndericisi kuruldu — açılışta patlaması gerekiyordu")
	}
	if !errors.Is(err, infrastructure.ErrSMTPNotImplemented) {
		t.Errorf("beklenmeyen hata: %v", err)
	}
	if s != nil {
		t.Error("hata dönerken gönderici de döndü")
	}
}
