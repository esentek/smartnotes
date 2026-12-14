// command/register_handler.go testleri.

package command_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"smartnots/modules/identity/internal/application/command"
	"smartnots/modules/identity/internal/domain"
)

func TestRegistrationWithValidCodeOpensAccount(t *testing.T) {
	e := newEnv(true)

	resp := e.signUp(t, "omer@example.com", "gizlisifre123")

	if e.users.count() != 1 {
		t.Fatalf("hesap açılmadı: %d kayıt", e.users.count())
	}
	if resp.User.Email != "omer@example.com" {
		t.Errorf("yanıt yanlış adresi taşıyor: %q", resp.User.Email)
	}
	if resp.AccessToken == "" || resp.RefreshToken == "" {
		t.Error("kayıttan sonra oturum başlamadı")
	}
	if e.sessions.count() != 1 {
		t.Errorf("oturum kaydı yazılmadı: %d", e.sessions.count())
	}
	// Kod kullanıldı; kayıt silinmeli ki ikinci kez kullanılamasın.
	if e.verifications.count() != 0 {
		t.Error("kullanılmış doğrulama kaydı silinmedi")
	}
}

func TestPasswordIsNotStoredReadable(t *testing.T) {
	const password = "cok-gizli-sifre"
	e := newEnv(true)
	e.signUp(t, "omer@example.com", password)

	u := e.users.get(t, "omer@example.com")
	if u.PasswordHash == password {
		t.Error("şifre açık saklandı (ADR-0027 kural 8)")
	}
	if strings.Contains(u.PasswordHash, password) {
		// Burada sahte özütleyici kullanıldığı için bu kontrol zayıf;
		// gerçek bcrypt'in testi infrastructure tarafında.
		t.Log("sahte özütleyici girdiyi taşıyor — gerçek testi " +
			"infrastructure/password_hasher_test.go içinde")
	}
}

func TestWrongCodeOpensNoAccount(t *testing.T) {
	e := newEnv(true)
	e.askCode(t, "omer@example.com")

	_, err := e.register.Handle(context.Background(), &command.RegisterRequest{
		DisplayName: "Ömer",
		Email:       "omer@example.com",
		Password:    "gizlisifre123",
		Code:        "000000",
	})
	wantCode(t, err, "auth.code_invalid")

	if e.users.count() != 0 {
		t.Error("yanlış kodla hesap açıldı")
	}
}

func TestMissingCodeIsRejected(t *testing.T) {
	e := newEnv(true)
	e.askCode(t, "omer@example.com")

	_, err := e.register.Handle(context.Background(), &command.RegisterRequest{
		DisplayName: "Ömer",
		Email:       "omer@example.com",
		Password:    "gizlisifre123",
		Code:        "",
	})
	wantCode(t, err, "auth.code_invalid")

	if e.users.count() != 0 {
		t.Error("kodsuz istek hesap açtı")
	}
	// Kodsuz istek deneme sayacını ARTTIRMAMALI: hiç kod gelmemişse
	// denemeden sayılacak bir şey yok.
	v, err := e.verifications.Find(
		context.Background(), "omer@example.com", domain.PurposeRegister)
	if err != nil {
		t.Fatalf("doğrulama kaydı bulunamadı: %v", err)
	}
	if v.Attempts != 0 {
		t.Errorf("kodsuz istek deneme sayacını arttırdı: %d", v.Attempts)
	}
}

func TestExpiredCodeOpensNoAccount(t *testing.T) {
	e := newEnv(true)
	code := e.askCode(t, "omer@example.com")

	// Sahte saati on dakikanın ötesine sarıyoruz; gerçek süre beklenmiyor.
	e.clock.advance(testCodeTTL + time.Minute)

	_, err := e.register.Handle(context.Background(), &command.RegisterRequest{
		DisplayName: "Ömer",
		Email:       "omer@example.com",
		Password:    "gizlisifre123",
		Code:        code,
	})
	wantCode(t, err, "auth.code_expired")

	if e.users.count() != 0 {
		t.Error("süresi geçmiş kodla hesap açıldı")
	}
}

func TestCodeDiesAfterAttemptLimit(t *testing.T) {
	e := newEnv(true)
	code := e.askCode(t, "omer@example.com")

	// Beş yanlış deneme.
	for i := 0; i < testMaxAttempts; i++ {
		_, err := e.register.Handle(context.Background(), &command.RegisterRequest{
			DisplayName: "Ömer",
			Email:       "omer@example.com",
			Password:    "gizlisifre123",
			Code:        "000000",
		})
		wantCode(t, err, "auth.code_invalid")
	}

	// Altıncı deneme DOĞRU kodla geliyor ve yine reddediliyor: sınır
	// aşıldığında kod ölüyor. Sınır olmazsa altı haneli bir kod kaba
	// kuvvetle bulunur (ADR-0027 kural 37).
	_, err := e.register.Handle(context.Background(), &command.RegisterRequest{
		DisplayName: "Ömer",
		Email:       "omer@example.com",
		Password:    "gizlisifre123",
		Code:        code,
	})
	wantCode(t, err, "auth.code_expired")

	if e.users.count() != 0 {
		t.Error("sınır aşıldıktan sonra hesap açıldı")
	}
	if e.verifications.count() != 0 {
		t.Error("ölü doğrulama kaydı silinmedi")
	}
}

func TestRegisteringTakenEmailLeavesExistingAccountUntouched(t *testing.T) {
	e := newEnv(true)
	e.signUp(t, "omer@example.com", "ilk-sifre-123")

	once := e.users.get(t, "omer@example.com")

	// Saldırgan posta kutusuna erişebiliyor olsa bile var olan hesabın
	// şifresini bu yolla DEĞİŞTİREMEMELİ.
	code := e.askCode(t, "omer@example.com")
	_, err := e.register.Handle(context.Background(), &command.RegisterRequest{
		DisplayName: "Baskasi",
		Email:       "omer@example.com",
		Password:    "yeni-sifre-9999",
		Code:        code,
	})
	wantCode(t, err, "auth.email_taken")

	after := e.users.get(t, "omer@example.com")
	if after.PasswordHash != once.PasswordHash {
		t.Error("var olan hesabın şifresi değişti")
	}
	if after.DisplayName != once.DisplayName {
		t.Error("var olan hesabın ismi değişti")
	}
	if e.users.count() != 1 {
		t.Errorf("ikinci hesap açıldı: %d", e.users.count())
	}
}

func TestInvalidFieldsAreRejectedBeforeCodeIsConsumed(t *testing.T) {
	cases := []struct {
		name     string
		req      command.RegisterRequest
		expected string
	}{
		{"kısa şifre", command.RegisterRequest{
			DisplayName: "Ömer", Email: "omer@example.com", Password: "kisa",
		}, "user.invalid_password"},
		{"uzun şifre", command.RegisterRequest{
			DisplayName: "Ömer", Email: "omer@example.com",
			Password: strings.Repeat("a", 73),
		}, "user.invalid_password"},
		{"geçersiz adres", command.RegisterRequest{
			DisplayName: "Ömer", Email: "gecersiz", Password: "gizlisifre123",
		}, "user.invalid_email"},
		{"kısa isim", command.RegisterRequest{
			DisplayName: "a", Email: "omer@example.com", Password: "gizlisifre123",
		}, "user.invalid_display_name"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(true)
			code := e.askCode(t, "omer@example.com")

			req := c.req
			req.Code = code

			_, err := e.register.Handle(context.Background(), &req)
			wantCode(t, err, c.expected)

			if e.users.count() != 0 {
				t.Error("hesap açıldı")
			}
			// Biçim hatası kodu TÜKETMEMELİ: kullanıcı şifresini düzeltip
			// aynı kodla devam edebilmeli.
			if e.verifications.count() != 1 {
				t.Error("biçim hatası doğrulama kaydını sildi")
			}
		})
	}
}

func TestLongPasswordIsRejectedNotTruncated(t *testing.T) {
	// 72 baytlık kısım kabul edilirken 73 baytlık hâli reddediliyor.
	// Kırpma yapılsaydı ikisi de geçerdi ve kullanıcı korunmasız kalırdı
	// (ADR-0027 kural 42).
	e := newEnv(true)
	long := strings.Repeat("a", 73)

	code := e.askCode(t, "omer@example.com")
	_, err := e.register.Handle(context.Background(), &command.RegisterRequest{
		DisplayName: "Ömer", Email: "omer@example.com",
		Password: long, Code: code,
	})
	wantCode(t, err, "user.invalid_password")

	_, err = e.register.Handle(context.Background(), &command.RegisterRequest{
		DisplayName: "Ömer", Email: "omer@example.com",
		Password: long[:72], Code: code,
	})
	if err != nil {
		t.Fatalf("72 baytlık şifre reddedildi: %v", err)
	}
}

func TestDuplicateDisplayNameIsAllowed(t *testing.T) {
	// İsim TEKİL DEĞİL: giriş e-posta ile yapıldığı için tekilliğe ihtiyaç
	// yok, ve tekillik zorlamak kullanıcıyı "omer_1987" gibi adlara iterdi.
	e := newEnv(true)
	e.signUp(t, "birinci@example.com", "gizlisifre123")
	e.signUp(t, "ikinci@example.com", "gizlisifre123")

	if e.users.count() != 2 {
		t.Errorf("aynı isimli ikinci hesap açılmadı: %d", e.users.count())
	}
}

func TestRegistrationNormalizesEmailAndName(t *testing.T) {
	e := newEnv(true)
	code := e.askCode(t, "  OMER@Example.COM  ")

	resp, err := e.register.Handle(context.Background(), &command.RegisterRequest{
		DisplayName: "  Ömer  ",
		Email:       "  OMER@Example.COM  ",
		Password:    "gizlisifre123",
		Code:        code,
	})
	if err != nil {
		t.Fatalf("kayıt tamamlanamadı: %v", err)
	}
	if resp.User.Email != "omer@example.com" {
		t.Errorf("adres normalize edilmedi: %q", resp.User.Email)
	}
	if resp.User.DisplayName != "Ömer" {
		t.Errorf("isim kırpılmadı: %q", resp.User.DisplayName)
	}
}

func TestRegisteredUserCanUseProtectedEndpoints(t *testing.T) {
	// Kayıttan sonra oturum BAŞLIYOR: kullanıcı yeniden giriş yapmak
	// zorunda kalmıyor (spec → "Kayıttan sonra ana sayfa").
	e := newEnv(true)
	resp := e.signUp(t, "omer@example.com", "gizlisifre123")

	userID, err := e.issuer.Verify(resp.AccessToken)
	if err != nil {
		t.Fatalf("kayıttan dönen erişim jetonu doğrulanamadı: %v", err)
	}
	if userID != resp.User.ID {
		t.Errorf("jeton başka kullanıcıyı taşıyor: %q", userID)
	}
}

func TestPasswordResetCodeIsNotAcceptedForRegistration(t *testing.T) {
	// Kayıt için üretilmiş kod ile şifre sıfırlama kodu BİRBİRİNİN YERİNE
	// GEÇMİYOR. Pratikte saldırganın yine posta kutusuna erişmesi
	// gerekiyor — yani açık değil. Ama iki akışın kodları birbirinin
	// yerine geçiyorsa, ileride birinin kuralı değişince ötekinin ne
	// olacağı belirsiz kalır (ADR-0030).
	e := newEnv(true)
	ctx := context.Background()
	email := "amac@example.com"

	// Yalnız ŞİFRE SIFIRLAMA kodu var; kayıt kodu hiç istenmemiş.
	// Sahte özütleyici "hash:" öneki koyuyor (support_test.go).
	hash := "ozut:123456"
	if err := e.verifications.Upsert(ctx, domain.Verification{
		Email:     email,
		Purpose:   domain.PurposePasswordReset,
		CodeHash:  hash,
		ExpiresAt: e.clock.Now().Add(10 * time.Minute),
		CreatedAt: e.clock.Now(),
	}); err != nil {
		t.Fatal(err)
	}

	_, err := e.register.Handle(ctx, &command.RegisterRequest{
		DisplayName: "Ömer",
		Email:       email,
		Password:    "cok-gizli-sifre",
		Code:        "123456",
	})
	if err == nil {
		t.Fatal("şifre sıfırlama kodu kayıtta kabul edildi")
	}

	// Sıfırlama kodu HARCANMADI: yanlış akışta kullanılması onu
	// öldürmemeli.
	if _, err := e.verifications.Find(
		ctx, email, domain.PurposePasswordReset,
	); err != nil {
		t.Errorf("sıfırlama kodu yanlış akışta harcandı: %v", err)
	}
}
