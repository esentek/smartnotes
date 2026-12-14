// Şifremi unuttum akışının testleri: kod isteme, sıfırlama,
// oturum düşürme ve geliştirme kipinde kapalı olması.

package command_test

import (
	"context"
	"errors"
	"testing"

	"smartnots/modules/identity/internal/application/command"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
)

const (
	oldPassword = "eski-sifre-uzun"
	newPassword = "yeni-sifre-uzun"
)

func TestForgottenPasswordCanBeReset(t *testing.T) {
	e := newEnv(false)
	ctx := context.Background()
	email := "unutan@example.com"

	e.signUp(t, email, oldPassword)
	code := e.askResetCode(t, email)

	if _, err := e.resetPass.Handle(ctx, &command.ResetPasswordRequest{
		Email: email, Code: code, Password: newPassword,
	}); err != nil {
		t.Fatalf("şifre sıfırlanamadı: %v", err)
	}

	// Yeni şifreyle giriş yapılabiliyor.
	if _, err := e.login.Handle(ctx, &command.LoginRequest{
		Email: email, Password: newPassword,
	}); err != nil {
		t.Errorf("yeni şifreyle giriş yapılamadı: %v", err)
	}
}

func TestOldPasswordStopsWorkingAfterReset(t *testing.T) {
	e := newEnv(false)
	ctx := context.Background()
	email := "eski@example.com"

	e.signUp(t, email, oldPassword)
	code := e.askResetCode(t, email)

	if _, err := e.resetPass.Handle(ctx, &command.ResetPasswordRequest{
		Email: email, Code: code, Password: newPassword,
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := e.login.Handle(ctx, &command.LoginRequest{
		Email: email, Password: oldPassword,
	}); err == nil {
		t.Error("eski şifreyle giriş yapılabildi")
	}
}

func TestResetDropsEveryOpenSession(t *testing.T) {
	// Bu akışın varlık sebebi "şifremi bilmiyorum" ya da "şifrem çalındı".
	// İkincisinde hırsızın oturumu açık kalırsa sıfırlama hiçbir işe
	// yaramaz (12 design → karar 5).
	e := newEnv(false)
	ctx := context.Background()
	email := "oturum@example.com"

	e.signUp(t, email, oldPassword)
	// İkinci bir cihazdan giriş.
	if _, err := e.login.Handle(ctx, &command.LoginRequest{
		Email: email, Password: oldPassword,
	}); err != nil {
		t.Fatal(err)
	}
	if e.sessions.count() == 0 {
		t.Fatal("test kurgusu: açık oturum yok")
	}

	code := e.askResetCode(t, email)
	if _, err := e.resetPass.Handle(ctx, &command.ResetPasswordRequest{
		Email: email, Code: code, Password: newPassword,
	}); err != nil {
		t.Fatal(err)
	}

	if e.sessions.count() != 0 {
		t.Errorf("sıfırlamadan sonra %d oturum açık kaldı", e.sessions.count())
	}
}

func TestResetCodeIsSpentAndCannotBeReused(t *testing.T) {
	e := newEnv(false)
	ctx := context.Background()
	email := "tekrar@example.com"

	e.signUp(t, email, oldPassword)
	code := e.askResetCode(t, email)

	if _, err := e.resetPass.Handle(ctx, &command.ResetPasswordRequest{
		Email: email, Code: code, Password: newPassword,
	}); err != nil {
		t.Fatal(err)
	}

	// Aynı kod ikinci kez: kayıt silindiği için kabul edilmiyor.
	if _, err := e.resetPass.Handle(ctx, &command.ResetPasswordRequest{
		Email: email, Code: code, Password: "baska-sifre-uzun",
	}); err == nil {
		t.Error("kullanılmış sıfırlama kodu ikinci kez kabul edildi")
	}
}

func TestRegistrationCodeIsNotAcceptedForReset(t *testing.T) {
	// Kayıt kodu ile sıfırlama kodu BİRBİRİNİN YERİNE GEÇMİYOR
	// (ADR-0030).
	e := newEnv(false)
	ctx := context.Background()
	email := "karisik@example.com"

	e.signUp(t, email, oldPassword)
	registerCode := e.askCode(t, email)

	if _, err := e.resetPass.Handle(ctx, &command.ResetPasswordRequest{
		Email: email, Code: registerCode, Password: newPassword,
	}); err == nil {
		t.Error("kayıt kodu şifre sıfırlamada kabul edildi")
	}

	// Eski şifre duruyor.
	if _, err := e.login.Handle(ctx, &command.LoginRequest{
		Email: email, Password: oldPassword,
	}); err != nil {
		t.Errorf("şifre yanlışlıkla değişti: %v", err)
	}
}

func TestResetRequestDoesNotRevealWhetherTheAddressIsRegistered(t *testing.T) {
	// Ayrım yapılsaydı bu uç bir adres listesi doğrulama aracına dönerdi
	// (ADR-0027 kural 40).
	e := newEnv(false)
	ctx := context.Background()

	e.signUp(t, "kayitli@example.com", oldPassword)

	stored, err1 := e.requestReset.Handle(ctx,
		&command.RequestPasswordResetRequest{Email: "kayitli@example.com"})
	unregistered, err2 := e.requestReset.Handle(ctx,
		&command.RequestPasswordResetRequest{Email: "yok@example.com"})

	if err1 != nil || err2 != nil {
		t.Fatalf("beklenmeyen hata: %v / %v", err1, err2)
	}
	if (stored == nil) != (unregistered == nil) {
		t.Error("yanıtlar ayrışıyor")
	}
	if stored.DevCode != "" || unregistered.DevCode != "" {
		t.Error("gerçek gönderim kipinde kod yanıtta döndü")
	}
}

func TestNoMailIsSentToAnUnregisteredAddress(t *testing.T) {
	// "Aynı davranmak" uğruna yabancı bir posta kutusuna mesaj atmak,
	// kullanıcı olmayan birini uygulamanın spam'ine çevirmek olurdu.
	e := newEnv(false)
	ctx := context.Background()

	if _, err := e.requestReset.Handle(ctx,
		&command.RequestPasswordResetRequest{Email: "yabanci@example.com"},
	); err != nil {
		t.Fatal(err)
	}

	if e.sender.code("yabanci@example.com") != "" {
		t.Error("kayıtlı olmayan adrese posta gönderildi")
	}
}

func TestPasswordResetIsClosedInDevelopmentMode(t *testing.T) {
	// Kod sabit olduğu için kimse adresin sahibi olduğunu kanıtlamıyor;
	// akış açık olsaydı herkes herkesin şifresini sıfırlayabilirdi
	// (ADR-0030).
	e := newEnv(true)
	ctx := context.Background()
	email := "dev@example.com"

	e.signUp(t, email, oldPassword)

	_, err := e.requestReset.Handle(ctx,
		&command.RequestPasswordResetRequest{Email: email})
	if err == nil {
		t.Error("geliştirme kipinde sıfırlama kodu istenebildi")
	}

	_, err = e.resetPass.Handle(ctx, &command.ResetPasswordRequest{
		Email: email, Code: "11111", Password: newPassword,
	})
	if err == nil {
		t.Error("geliştirme kipinde şifre sıfırlanabildi")
	}
}

func TestShortNewPasswordIsRefusedBeforeTheCodeIsSpent(t *testing.T) {
	// Biçimi bozuk bir şifre yüzünden kodun harcanması, kullanıcıyı yeni
	// kod istemeye zorlardı.
	e := newEnv(false)
	ctx := context.Background()
	email := "kisa@example.com"

	e.signUp(t, email, oldPassword)
	code := e.askResetCode(t, email)

	_, err := e.resetPass.Handle(ctx, &command.ResetPasswordRequest{
		Email: email, Code: code, Password: "kisa",
	})
	if err == nil {
		t.Fatal("çok kısa şifre kabul edildi")
	}
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Code != "user.invalid_password" {
		t.Errorf("beklenmeyen hata kodu: %v", err)
	}

	// Kod HARCANMADI: aynı kodla geçerli bir şifre belirlenebiliyor.
	if _, err := e.resetPass.Handle(ctx, &command.ResetPasswordRequest{
		Email: email, Code: code, Password: newPassword,
	}); err != nil {
		t.Errorf("kod boşa harcandı: %v", err)
	}
}

func TestResetRecordAndRegistrationRecordAreSeparate(t *testing.T) {
	e := newEnv(false)
	ctx := context.Background()
	email := "ayri@example.com"

	e.signUp(t, email, oldPassword)

	// Önce sıfırlama kodu, sonra kayıt kodu isteniyor.
	e.askResetCode(t, email)
	e.askCode(t, email)

	// Sıfırlama kaydı hâlâ duruyor: kayıt kodu onu öldürmedi.
	if _, err := e.verifications.Find(
		ctx, email, domain.PurposePasswordReset,
	); err != nil {
		t.Errorf("kayıt kodu istemek sıfırlama kodunu öldürdü: %v", err)
	}
}
