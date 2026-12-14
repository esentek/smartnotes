// command/request_verification_code_handler.go testleri.

package command_test

import (
	"context"
	"testing"

	"smartnots/modules/identity/internal/application/command"
	"smartnots/modules/identity/internal/domain"
)

func TestRequestingCodeCreatesNoAccount(t *testing.T) {
	// Hesap YALNIZCA ikinci adımda açılıyor. Burada açılsaydı hiç
	// doğrulanmamış adreslerden kullanıcı kaydı birikirdi ve kimse
	// başkasının adresini "rezerve" edebilirdi (ADR-0027 kural 38).
	e := newEnv(true)

	resp, err := e.requestCode.Handle(context.Background(),
		&command.RequestVerificationCodeRequest{Email: "omer@example.com"})
	if err != nil {
		t.Fatalf("kod istenemedi: %v", err)
	}

	if e.users.count() != 0 {
		t.Errorf("kod isteyince hesap oluştu: %d kayıt", e.users.count())
	}
	if e.verifications.count() != 1 {
		t.Errorf("doğrulama kaydı yazılmadı: %d kayıt", e.verifications.count())
	}
	if resp.DevCode == "" {
		t.Error("dev modda kod yanıtta dönmedi")
	}
}

func TestVerificationCodeIsNotStoredReadable(t *testing.T) {
	e := newEnv(true)
	code := e.askCode(t, "omer@example.com")

	v, err := e.verifications.Find(
		context.Background(), "omer@example.com", domain.PurposeRegister)
	if err != nil {
		t.Fatalf("doğrulama kaydı bulunamadı: %v", err)
	}
	if v.CodeHash == code {
		t.Error("kod veritabanında açık duruyor (ADR-0027 kural 36)")
	}
	if v.CodeHash == "" {
		t.Error("özüt yazılmadı")
	}
}

func TestGeneratedCodeHasExpectedShape(t *testing.T) {
	e := newEnv(true)
	code := e.askCode(t, "omer@example.com")

	if len(code) != 6 {
		t.Errorf("kod %d haneli, beklenen 6: %q", len(code), code)
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			t.Errorf("kod rakam dışı karakter taşıyor: %q", code)
			break
		}
	}
}

func TestGeneratedCodesDiffer(t *testing.T) {
	// Kod sabit olsaydı herkes herhangi bir adresle hesap açabilirdi.
	e := newEnv(true)

	seen := map[string]bool{}
	for i := 0; i < 20; i++ {
		seen[e.askCode(t, "omer@example.com")] = true
	}
	if len(seen) < 2 {
		t.Error("yirmi istekte hep aynı kod üretildi")
	}
}

func TestCodeEndpointDoesNotRevealRegistration(t *testing.T) {
	// Yanıt, adresin kayıtlı olup olmadığına göre DEĞİŞMEMELİ. Ayrım
	// yapılsaydı bu uç bir adres listesi doğrulama aracına dönerdi
	// (ADR-0027 kural 40).
	e := newEnv(true)
	e.signUp(t, "kayitli@example.com", "gizlisifre123")

	stored, err := e.requestCode.Handle(context.Background(),
		&command.RequestVerificationCodeRequest{Email: "kayitli@example.com"})
	if err != nil {
		t.Fatalf("kayıtlı adres için kod istenemedi: %v", err)
	}

	unregistered, err := e.requestCode.Handle(context.Background(),
		&command.RequestVerificationCodeRequest{Email: "yabanci@example.com"})
	if err != nil {
		t.Fatalf("kayıtsız adres için kod istenemedi: %v", err)
	}

	// Tek fark kodun kendisi; yapı aynı olmalı.
	if (stored.DevCode == "") != (unregistered.DevCode == "") {
		t.Error("yanıt adresin kayıtlı olup olmamasına göre değişti")
	}
}

func TestSecondCodeInvalidatesFirst(t *testing.T) {
	// Bir adres için yeni kod istendiğinde eskisi geçersiz oluyor. Kayıt
	// adresin kendisiyle anahtarlandığı için bu kural veri modeliyle
	// zorlanıyor (ADR-0030).
	e := newEnv(true)
	first := e.askCode(t, "omer@example.com")
	second := e.askCode(t, "omer@example.com")

	if first == second {
		t.Skip("iki kod tesadüfen aynı çıktı")
	}
	if e.verifications.count() != 1 {
		t.Errorf("adres başına tek kayıt olmalı: %d", e.verifications.count())
	}

	_, err := e.register.Handle(context.Background(), &command.RegisterRequest{
		DisplayName: "Ömer",
		Email:       "omer@example.com",
		Password:    "gizlisifre123",
		Code:        first,
	})
	wantCode(t, err, "auth.code_invalid")

	if e.users.count() != 0 {
		t.Error("eski kodla hesap açıldı")
	}
}

func TestInvalidEmailIsRejectedBeforeAnyWrite(t *testing.T) {
	e := newEnv(true)

	_, err := e.requestCode.Handle(context.Background(),
		&command.RequestVerificationCodeRequest{Email: "gecersiz"})
	wantCode(t, err, "user.invalid_email")

	if e.verifications.count() != 0 {
		t.Error("geçersiz adres için kayıt yazıldı")
	}
}

func TestEmailIsNormalizedBeforeStoring(t *testing.T) {
	e := newEnv(true)
	e.askCode(t, "  OMER@Example.COM  ")

	if _, err := e.verifications.Find(
		context.Background(), "omer@example.com", domain.PurposeRegister,
	); err != nil {
		t.Errorf("adres normalize edilmeden saklandı: %v", err)
	}
}

func TestProductionResponseCarriesNoCode(t *testing.T) {
	// Üretim modunda kod yanıtta DÖNMÜYOR; kullanıcıya e-posta ile gidecek.
	e := newEnv(false)

	resp, err := e.requestCode.Handle(context.Background(),
		&command.RequestVerificationCodeRequest{Email: "omer@example.com"})
	if err != nil {
		t.Fatalf("kod istenemedi: %v", err)
	}
	if resp.DevCode != "" {
		t.Error("üretim modunda kod yanıtta döndü")
	}
}

func TestStoredHashBelongsToTheCodeTheUserIsTold(t *testing.T) {
	// Bu testin nöbetçilik ettiği hata: gönderici kodu değiştirebiliyor
	// (dev modda sabit koda çeviriyor) ama saklanan özüt ÜRETİLEN koddan
	// alınsaydı, kullanıcıya "11111 gir" denip başka bir kodun özütü
	// saklanırdı ve hiçbir kod kabul edilmezdi.
	e := newEnv(true)
	e.sender.fixed = "11111"

	resp, err := e.requestCode.Handle(context.Background(),
		&command.RequestVerificationCodeRequest{Email: "omer@example.com"})
	if err != nil {
		t.Fatalf("kod istenemedi: %v", err)
	}
	if resp.DevCode != "11111" {
		t.Fatalf("kullanıcıya bildirilen kod %q, beklenen 11111", resp.DevCode)
	}

	// Kullanıcıya söylenen kodla kayıt TAMAMLANABİLMELİ.
	if _, err := e.register.Handle(context.Background(), &command.RegisterRequest{
		DisplayName: "Ömer",
		Email:       "omer@example.com",
		Password:    "gizlisifre123",
		Code:        resp.DevCode,
	}); err != nil {
		t.Fatalf("bildirilen kodla kayıt tamamlanamadı: %v", err)
	}
	if e.users.count() != 1 {
		t.Error("hesap açılmadı")
	}
}
