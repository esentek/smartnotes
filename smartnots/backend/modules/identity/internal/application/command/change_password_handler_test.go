// command/change_password_handler.go testleri.

package command_test

import (
	"context"
	"testing"

	"smartnots/modules/identity/internal/application/command"
	"smartnots/pkg/authctx"
)

// openAccount, bir hesap açar ve o hesabın kimliğini taşıyan context'i döner.
//
// KİMLİK CONTEXT'TEN geliyor, istek gövdesinden değil: gerçekte oraya
// middleware koyuyor ve test de aynı yoldan gidiyor.
func openAccount(t *testing.T, e *env, email string) context.Context {
	t.Helper()
	resp := e.signUp(t, email, oldPassword)
	return authctx.WithUserID(context.Background(), resp.User.ID)
}

func changePassword(
	ctx context.Context, e *env, current, updated string,
) error {
	_, err := e.changePass.Handle(ctx, &command.ChangePasswordRequest{
		CurrentPassword: current,
		NewPassword:     updated,
	})
	return err
}

func TestPasswordChanges(t *testing.T) {
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")

	if err := changePassword(ctx, e, oldPassword, newPassword); err != nil {
		t.Fatalf("şifre değiştirilemedi: %v", err)
	}

	// Yeni şifreyle giriş yapılabiliyor.
	if _, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email:    "omer@example.com",
		Password: newPassword,
	}); err != nil {
		t.Fatalf("yeni şifreyle giriş yapılamadı: %v", err)
	}
}

func TestOldPasswordStopsWorking(t *testing.T) {
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")

	if err := changePassword(ctx, e, oldPassword, newPassword); err != nil {
		t.Fatalf("şifre değiştirilemedi: %v", err)
	}

	_, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email:    "omer@example.com",
		Password: oldPassword,
	})
	wantCode(t, err, "auth.invalid_credentials")
}

func TestWrongCurrentPasswordChangesNothing(t *testing.T) {
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")

	err := changePassword(ctx, e, "bambaskasifre", newPassword)
	wantCode(t, err, "auth.current_password_invalid")

	// Şifre DEĞİŞMEDİ: eskisiyle giriş hâlâ çalışıyor.
	if _, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email:    "omer@example.com",
		Password: oldPassword,
	}); err != nil {
		t.Fatalf("eski şifreyle giriş yapılamadı: %v", err)
	}
}

func TestNewPasswordObeysFormatRules(t *testing.T) {
	// Yeni şifre kayıttaki kurallara tabi: on karakterden kısa olamaz.
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")

	err := changePassword(ctx, e, oldPassword, "kisa")
	wantCode(t, err, "user.invalid_password")
}

func TestFormatIsCheckedBeforeCurrentPassword(t *testing.T) {
	// Biçim denetimi mevcut şifre karşılaştırmasından ÖNCE: bcrypt
	// karşılaştırması pahalı ve biçimi bozuk bir istek için o maliyeti
	// ödemenin anlamı yok. İkisi de yanlışken dönen hata biçim hatası.
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")

	err := changePassword(ctx, e, "yanlismevcut", "kisa")
	wantCode(t, err, "user.invalid_password")
}

func TestOtherSessionsAreDropped(t *testing.T) {
	// İki tarayıcıda oturum açık; birinde şifre değişiyor.
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")

	second, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email:    "omer@example.com",
		Password: oldPassword,
	})
	if err != nil {
		t.Fatalf("ikinci oturum açılamadı: %v", err)
	}

	if err := changePassword(ctx, e, oldPassword, newPassword); err != nil {
		t.Fatalf("şifre değiştirilemedi: %v", err)
	}

	// İkinci tarayıcının yenileme jetonu artık çalışmıyor.
	_, err = e.refresh.Handle(context.Background(), &command.RefreshSessionRequest{
		RefreshToken: second.RefreshToken,
	})
	wantCode(t, err, "auth.refresh_invalid")

	// Geriye TEK oturum kaldı: işlemi yapan tarayıcı için açılan yenisi.
	if n := e.sessions.count(); n != 1 {
		t.Errorf("oturum sayısı %d, beklenen 1", n)
	}
}

func TestActingSessionKeepsWorking(t *testing.T) {
	// İşlemi yapan oturum devam ediyor: yanıttaki yeni jetonlarla
	// yenileme çalışıyor, yani kullanıcı yeniden giriş yapmak zorunda
	// kalmıyor.
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")

	resp, err := e.changePass.Handle(ctx, &command.ChangePasswordRequest{
		CurrentPassword: oldPassword,
		NewPassword:     newPassword,
	})
	if err != nil {
		t.Fatalf("şifre değiştirilemedi: %v", err)
	}

	if resp.AccessToken == "" || resp.RefreshToken == "" {
		t.Fatal("yanıt yeni jetonları taşımıyor: kullanıcı dışarı düşerdi")
	}

	if _, err := e.refresh.Handle(context.Background(),
		&command.RefreshSessionRequest{RefreshToken: resp.RefreshToken},
	); err != nil {
		t.Fatalf("yeni oturum yenilenemedi: %v", err)
	}
}

func TestAnotherAccountIsUntouched(t *testing.T) {
	// Kimlik YALNIZ jetondan okunuyor. İstek tipinde kullanıcı alanı yok,
	// dolayısıyla başkasının şifresini hedefleyecek bir yol da yok
	// (ADR-0027 kural 4).
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")
	e.signUp(t, "baskasi@example.com", oldPassword)

	if err := changePassword(ctx, e, oldPassword, newPassword); err != nil {
		t.Fatalf("şifre değiştirilemedi: %v", err)
	}

	// Öteki hesap eski şifresiyle giriş yapmaya devam ediyor.
	if _, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email:    "baskasi@example.com",
		Password: oldPassword,
	}); err != nil {
		t.Fatalf("öteki hesabın şifresi değişmiş: %v", err)
	}
}

func TestChangeWithoutSessionIsRefused(t *testing.T) {
	// Context'te kimlik yoksa handler iş yapmıyor. Koruma tablosundan bir
	// uç kaçarsa diye ikinci savunma hattı (ADR-0027 kural 1).
	e := newEnv(true)
	e.signUp(t, "omer@example.com", oldPassword)

	err := changePassword(context.Background(), e, oldPassword, newPassword)
	wantCode(t, err, "auth.no_session")
}

func TestDeletedAccountCannotChangePassword(t *testing.T) {
	// Jeton geçerli ama hesap yok: oturum artık anlamsız.
	e := newEnv(true)
	ctx := authctx.WithUserID(context.Background(), "silinmis-kullanici")

	err := changePassword(ctx, e, oldPassword, newPassword)
	wantCode(t, err, "auth.no_session")
}
