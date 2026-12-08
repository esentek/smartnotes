// ROL:     INBOUND PORT
//          command/logout_handler.go testleri.
// KALIP:   -

package command_test

import (
	"context"
	"testing"

	"smartnots/modules/identity/internal/application/command"
)

func TestLogoutDeletesTheSessionRecord(t *testing.T) {
	// Çıkış GERÇEK çıkış: tarayıcı durumunu temizlemekle yetinmiyoruz,
	// sunucu tarafındaki kayıt siliniyor (ADR-0027 kural 11).
	e := newEnv(true)
	oturum := e.signUp(t, "omer@example.com", "gizlisifre123")

	if _, err := e.logout.Handle(context.Background(),
		&command.LogoutRequest{RefreshToken: oturum.RefreshToken}); err != nil {
		t.Fatalf("çıkış başarısız: %v", err)
	}

	if e.sessions.count() != 0 {
		t.Errorf("oturum kaydı silinmedi: %d", e.sessions.count())
	}
}

func TestRefreshFailsAfterLogout(t *testing.T) {
	e := newEnv(true)
	oturum := e.signUp(t, "omer@example.com", "gizlisifre123")

	if _, err := e.logout.Handle(context.Background(),
		&command.LogoutRequest{RefreshToken: oturum.RefreshToken}); err != nil {
		t.Fatalf("çıkış başarısız: %v", err)
	}

	_, err := e.refresh.Handle(context.Background(),
		&command.RefreshSessionRequest{RefreshToken: oturum.RefreshToken})
	wantCode(t, err, "auth.refresh_invalid")
}

func TestLogoutLeavesOtherDevicesAlone(t *testing.T) {
	// Çıkış yalnız O oturumu kapatıyor. Bütün oturumları düşüren tek şey
	// jeton hırsızlığı tespiti (ADR-0029).
	e := newEnv(true)
	birinci := e.signUp(t, "omer@example.com", "gizlisifre123")

	ikinci, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email: "omer@example.com", Password: "gizlisifre123",
	})
	if err != nil {
		t.Fatalf("ikinci giriş: %v", err)
	}

	if _, err := e.logout.Handle(context.Background(),
		&command.LogoutRequest{RefreshToken: birinci.RefreshToken}); err != nil {
		t.Fatalf("çıkış başarısız: %v", err)
	}

	if _, err := e.refresh.Handle(context.Background(),
		&command.RefreshSessionRequest{RefreshToken: ikinci.RefreshToken}); err != nil {
		t.Errorf("diğer cihazın oturumu da düştü: %v", err)
	}
}

func TestLogoutWithoutTokenSucceeds(t *testing.T) {
	// Çıkışın başarısız olması kullanıcıya yapabileceği bir şey sunmuyor,
	// ve "bu jeton yok" demek jetonun varlığı hakkında bilgi sızdırıyor.
	e := newEnv(true)

	if _, err := e.logout.Handle(context.Background(),
		&command.LogoutRequest{RefreshToken: ""}); err != nil {
		t.Errorf("jetonsuz çıkış hata döndürdü: %v", err)
	}
}

func TestLogoutWithUnknownTokenSucceeds(t *testing.T) {
	e := newEnv(true)
	e.signUp(t, "omer@example.com", "gizlisifre123")

	if _, err := e.logout.Handle(context.Background(),
		&command.LogoutRequest{RefreshToken: "uydurma"}); err != nil {
		t.Errorf("tanınmayan jetonla çıkış hata döndürdü: %v", err)
	}
	// Var olan oturuma dokunulmamalı.
	if e.sessions.count() != 1 {
		t.Errorf("uydurma jeton gerçek oturumu etkiledi: %d", e.sessions.count())
	}
}

func TestLogoutResponseCarriesNoTokens(t *testing.T) {
	e := newEnv(true)
	oturum := e.signUp(t, "omer@example.com", "gizlisifre123")

	resp, err := e.logout.Handle(context.Background(),
		&command.LogoutRequest{RefreshToken: oturum.RefreshToken})
	if err != nil {
		t.Fatalf("çıkış başarısız: %v", err)
	}
	if resp.AccessToken != "" || resp.RefreshToken != "" {
		t.Error("çıkış yanıtı jeton taşıyor")
	}
}
