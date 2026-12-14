// command/change_display_name_handler.go testleri.

package command_test

import (
	"context"
	"strings"
	"testing"

	"smartnots/modules/identity/internal/application/command"
	"smartnots/pkg/authctx"
)

func changeName(ctx context.Context, e *env, name string) (string, error) {
	resp, err := e.changeName.Handle(ctx,
		&command.ChangeDisplayNameRequest{DisplayName: name})
	if err != nil {
		return "", err
	}
	return resp.DisplayName, nil
}

func TestDisplayNameChanges(t *testing.T) {
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")

	name, err := changeName(ctx, e, "Ömer Yıldız")
	if err != nil {
		t.Fatalf("ad değiştirilemedi: %v", err)
	}
	if name != "Ömer Yıldız" {
		t.Errorf("dönen ad %q", name)
	}

	// Kalıcı: /me de yeni adı görüyor.
	u := e.users.get(t, "omer@example.com")
	if u.DisplayName != "Ömer Yıldız" {
		t.Errorf("kayıttaki ad %q", u.DisplayName)
	}
}

func TestDisplayNameIsNormalized(t *testing.T) {
	// Kenar boşlukları atılıyor ve YANIT normalize edilmiş hâli taşıyor.
	// Yanıt kullanıcının yazdığını döndürseydi istemci ekranına boşluklu
	// hâli koyar, sayfa yenilenince değer değişirdi.
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")

	name, err := changeName(ctx, e, "   Ömer Yıldız   ")
	if err != nil {
		t.Fatalf("ad değiştirilemedi: %v", err)
	}
	if name != "Ömer Yıldız" {
		t.Errorf("ad normalize edilmemiş: %q", name)
	}
}

func TestShortDisplayNameIsRefused(t *testing.T) {
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")

	_, err := changeName(ctx, e, "A")
	wantCode(t, err, "user.invalid_display_name")
}

func TestLongDisplayNameIsRefused(t *testing.T) {
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")

	_, err := changeName(ctx, e, strings.Repeat("a", 51))
	wantCode(t, err, "user.invalid_display_name")
}

func TestBlankDisplayNameIsRefused(t *testing.T) {
	// Yalnız boşluktan oluşan ad, normalize edildikten sonra boş kalıyor.
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")

	_, err := changeName(ctx, e, "     ")
	wantCode(t, err, "user.invalid_display_name")
}

func TestDisplayNameWithNewlineIsRefused(t *testing.T) {
	// Satır sonu log satırını bölüyor ve arayüzde yerleşimi bozuyor.
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")

	_, err := changeName(ctx, e, "Ömer\nYıldız")
	wantCode(t, err, "user.invalid_display_name")
}

func TestDisplayNameChangeKeepsTheSession(t *testing.T) {
	// Şifre değiştirmeden FARKLI: ad bir kimlik doğrulama bilgisi değil,
	// bir etiket. Oturumları düşürmek gereksiz bir ceza olurdu.
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")

	before := e.sessions.count()
	if _, err := changeName(ctx, e, "Ömer Yıldız"); err != nil {
		t.Fatalf("ad değiştirilemedi: %v", err)
	}

	if after2 := e.sessions.count(); after2 != before {
		t.Errorf("oturum sayısı %d -> %d; ad değişimi oturumu düşürmemeli",
			before, after2)
	}
}

func TestAnotherAccountsNameIsUntouched(t *testing.T) {
	// Kimlik YALNIZ jetondan okunuyor; istek tipinde kullanıcı alanı yok.
	e := newEnv(true)
	ctx := openAccount(t, e, "omer@example.com")
	e.signUp(t, "baskasi@example.com", oldPassword)

	if _, err := changeName(ctx, e, "Ömer Yıldız"); err != nil {
		t.Fatalf("ad değiştirilemedi: %v", err)
	}

	other := e.users.get(t, "baskasi@example.com")
	if other.DisplayName == "Ömer Yıldız" {
		t.Error("öteki hesabın adı değişmiş")
	}
}

func TestNameChangeWithoutASessionIsRefused(t *testing.T) {
	e := newEnv(true)
	e.signUp(t, "omer@example.com", oldPassword)

	_, err := changeName(context.Background(), e, "Ömer Yıldız")
	wantCode(t, err, "auth.no_session")
}

func TestDeletedAccountCannotChangeItsName(t *testing.T) {
	e := newEnv(true)
	ctx := authctx.WithUserID(context.Background(), "silinmis-kullanici")

	_, err := changeName(ctx, e, "Ömer Yıldız")
	wantCode(t, err, "auth.no_session")
}
