// ROL:     INBOUND PORT
//          Üç use case'in (kayıt, giriş, yenileme) PAYLAŞTIĞI oturum
//          başlatma adımı. Kendi başına bir use case değil, bu yüzden
//          handler değil ve dosya adı <uc>_handler.go kalıbını taşımıyor
//          (ADR-0008).
// KALIP:   -

// Neden ayrı bir dosya: üç handler da aynı üç şeyi yapıyor — erişim jetonu
// üret, yenileme jetonu üret, oturum kaydını yaz. Üçünde tekrarlansaydı
// jetonun ömrü ya da özütleme biçimi değiştiğinde üç yer birden
// güncellenmesi gerekirdi ve biri unutulurdu.

package command

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
)

// refreshTokenBytes, yenileme jetonunun uzunluğu.
//
// 32 bayt rastgele = 256 bit. Bu kadar entropiyle jeton tahmin edilemez;
// bu yüzden özütü için bcrypt'e gerek yok, SHA-256 yetiyor. Bcrypt'in
// yavaşlığı DÜŞÜK entropili girdileri (şifre, altı haneli kod) korumak için
// var (ADR-0029, ADR-0027 kural 35).
const refreshTokenBytes = 32

// sessionStarter, oturum başlatma adımını taşıyan ortak parça.
type sessionStarter struct {
	sessions   application.SessionRepository
	issuer     application.TokenIssuer
	clock      application.Clock
	refreshTTL time.Duration
}

// start, bir kullanıcı için yeni oturum açar ve istemciye dönecek yanıtı
// kurar.
//
// familyID boş geçilirse yeni bir aile başlatılıyor (giriş ve kayıt);
// doluysa mevcut ailenin devamı yazılıyor (yenileme). Aile şu an yalnız
// teşhis için tutuluyor — iptal UserID üzerinden yapılıyor çünkü ADR-0029
// "bütün oturumlar" diyor.
func (s sessionStarter) start(
	ctx context.Context, u domain.User, familyID string,
) (*application.SessionResponse, error) {
	now := s.clock.Now()

	accessToken, accessExpires, err := s.issuer.Issue(u.ID, now)
	if err != nil {
		return nil, apperr.Unknown(err)
	}

	refreshToken, err := generateRefreshToken()
	if err != nil {
		return nil, apperr.Unknown(err)
	}

	if familyID == "" {
		familyID, err = generateRefreshToken()
		if err != nil {
			return nil, apperr.Unknown(err)
		}
	}

	refreshExpires := now.Add(s.refreshTTL)

	// Veritabanına jetonun KENDİSİ değil özütü yazılıyor: veritabanını
	// okuyabilen biri herkesin oturumunu ele geçirebilirdi
	// (ADR-0027 kural 35).
	if err := s.sessions.Create(ctx, domain.Session{
		ID:        hashRefreshToken(refreshToken),
		UserID:    u.ID,
		FamilyID:  familyID,
		UsedAt:    nil,
		ExpiresAt: refreshExpires,
		CreatedAt: now,
	}); err != nil {
		return nil, err
	}

	return &application.SessionResponse{
		AccessToken:      accessToken,
		AccessExpiresAt:  accessExpires,
		RefreshToken:     refreshToken,
		RefreshExpiresAt: refreshExpires,
		User: application.UserResponse{
			ID:          u.ID,
			Email:       u.Email,
			DisplayName: u.DisplayName,
		},
	}, nil
}

// generateRefreshToken, yenileme jetonu üretir.
//
// crypto/rand kullanılıyor (ADR-0027 kural 9). URL güvenli base64: jeton
// çerez değerine giriyor ve çerez değeri bazı karakterleri kabul etmiyor.
func generateRefreshToken() (string, error) {
	buf := make([]byte, refreshTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("yenileme jetonu üretilemedi: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// hashRefreshToken, jetonun SHA-256 özütünü onaltılık olarak döner.
//
// Bu özüt doğrudan oturum kaydının _id'si oluyor; böylece arama birincil
// index üzerinden gidiyor ve ayrı bir index gerekmiyor (design → karar 2).
func hashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
