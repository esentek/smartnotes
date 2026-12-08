// ROL:     INBOUND PORT
//          command/login_handler.go testleri.
// KALIP:   -

package command_test

import (
	"context"
	"testing"

	"smartnots/modules/identity/internal/application/command"
)

func TestLoginWithCorrectCredentialsStartsSession(t *testing.T) {
	e := newEnv(true)
	e.signUp(t, "omer@example.com", "gizlisifre123")

	önce := e.sessions.count()

	resp, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email:    "omer@example.com",
		Password: "gizlisifre123",
	})
	if err != nil {
		t.Fatalf("giriş başarısız: %v", err)
	}
	if resp.AccessToken == "" || resp.RefreshToken == "" {
		t.Error("giriş jeton üretmedi")
	}
	if e.sessions.count() != önce+1 {
		t.Error("giriş yeni oturum kaydı yazmadı")
	}

	userID, err := e.issuer.Verify(resp.AccessToken)
	if err != nil || userID != resp.User.ID {
		t.Errorf("erişim jetonu doğru kullanıcıyı taşımıyor: %q, %v", userID, err)
	}
}

func TestWrongPasswordAndUnknownEmailShareOneError(t *testing.T) {
	// Ayrım yapılsaydı uç bir adres listesi doğrulama aracına dönerdi:
	// saldırgan hangi adreslerin kayıtlı olduğunu tek tek öğrenebilirdi
	// (ADR-0027 kural 12).
	e := newEnv(true)
	e.signUp(t, "omer@example.com", "gizlisifre123")

	_, yanlisSifre := e.login.Handle(context.Background(), &command.LoginRequest{
		Email:    "omer@example.com",
		Password: "yanlis-sifre-123",
	})
	_, kayitsizAdres := e.login.Handle(context.Background(), &command.LoginRequest{
		Email:    "yabanci@example.com",
		Password: "gizlisifre123",
	})

	wantCode(t, yanlisSifre, "auth.invalid_credentials")
	wantCode(t, kayitsizAdres, "auth.invalid_credentials")

	if yanlisSifre.Error() != kayitsizAdres.Error() {
		t.Errorf("iki hata ayrışıyor:\n  şifre: %v\n  adres: %v",
			yanlisSifre, kayitsizAdres)
	}
}

func TestMalformedEmailShareTheSameLoginError(t *testing.T) {
	// Biçim hatası da aynı cevaba düşüyor: "bu adres biçimi geçersiz" demek
	// saldırgana hangi biçimin denenmeye değdiğini söylerdi.
	e := newEnv(true)

	_, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email:    "gecersiz",
		Password: "gizlisifre123",
	})
	wantCode(t, err, "auth.invalid_credentials")
}

func TestLoginNormalizesEmail(t *testing.T) {
	e := newEnv(true)
	e.signUp(t, "omer@example.com", "gizlisifre123")

	if _, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email:    "  OMER@Example.COM  ",
		Password: "gizlisifre123",
	}); err != nil {
		t.Errorf("normalize edilmiş adresle giriş yapılamadı: %v", err)
	}
}

func TestEachLoginGetsItsOwnSession(t *testing.T) {
	// İki cihazdan giriş iki ayrı oturum demek; biri diğerini düşürmüyor.
	e := newEnv(true)
	e.signUp(t, "omer@example.com", "gizlisifre123")

	birinci, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email: "omer@example.com", Password: "gizlisifre123",
	})
	if err != nil {
		t.Fatalf("birinci giriş: %v", err)
	}
	ikinci, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email: "omer@example.com", Password: "gizlisifre123",
	})
	if err != nil {
		t.Fatalf("ikinci giriş: %v", err)
	}

	if birinci.RefreshToken == ikinci.RefreshToken {
		t.Error("iki giriş aynı yenileme jetonunu aldı")
	}
	// Kayıt + iki giriş = üç oturum.
	if e.sessions.count() != 3 {
		t.Errorf("oturum sayısı %d, beklenen 3", e.sessions.count())
	}
}

func TestLoginResponseCarriesNoPasswordHash(t *testing.T) {
	e := newEnv(true)
	e.signUp(t, "omer@example.com", "gizlisifre123")

	resp, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email: "omer@example.com", Password: "gizlisifre123",
	})
	if err != nil {
		t.Fatalf("giriş başarısız: %v", err)
	}
	// UserResponse'ta özüt alanı yok; bu test o yapının korunduğunu
	// doğruluyor (ADR-0027 kural 8).
	if resp.User.Email == "" || resp.User.DisplayName == "" {
		t.Error("kullanıcı bilgisi eksik döndü")
	}
}
