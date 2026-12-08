// ROL:     DRIVEN ADAPTER
//          application/token_issuer.go'daki TokenIssuer outbound port'unu
//          JWT ile karşılar. golang-jwt'yi import eden TEK dosya
//          (design → karar 5).
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"smartnots/modules/identity/internal/application"
)

// signingMethod, kabul edilen TEK imza algoritması.
//
// Algoritma jetonun KENDİ BAŞLIĞINDAN okunmuyor. Okunsaydı saldırgan
// `alg: none` yazarak imzayı tamamen atlayabilirdi — bu, JWT'nin en bilinen
// açığı. Doğrulamada beklenen algoritma dışarıdan dayatılıyor
// (ADR-0027 kural 31).
var signingMethod = jwt.SigningMethodHS256

// TokenIssuer, erişim jetonunu üretir ve doğrular.
type TokenIssuer struct {
	secret []byte
	ttl    time.Duration
}

// NewTokenIssuer, üreticiyi kurar.
//
// Anahtarın uzunluk denetimi pkg/config'de yapılıyor ve eksik ya da kısa
// anahtarla uygulama hiç açılmıyor (ADR-0027 kural 33). Burada ikinci bir
// savunma hattı var: yapıcı boş anahtarla kurulamıyor.
func NewTokenIssuer(secret string, ttl time.Duration) (*TokenIssuer, error) {
	if len(secret) < 32 {
		// Anahtarın KENDİSİ hataya yazılmıyor — sır (ADR-0027 kural 22).
		return nil, errors.New("jeton imza anahtarı en az 32 bayt olmalı")
	}
	if ttl <= 0 {
		return nil, errors.New("erişim jetonu ömrü sıfırdan büyük olmalı")
	}
	return &TokenIssuer{secret: []byte(secret), ttl: ttl}, nil
}

// Issue, kullanıcı için erişim jetonu üretir.
//
// Jetonun içine E-POSTA VE KULLANICI İSMİ YAZILMIYOR. JWT şifrelenmiş değil,
// yalnız imzalı: içeriğini jetonu eline geçiren herkes okur. Taşınan tek
// kişisel olmayan alan kullanıcı kimliği (ADR-0027 kural 32).
//
// jti (jeton kimliği) rastgele değil, kullanıcı + an birleşimi: iki jetonun
// ayırt edilebilmesi için yeterli ve ek bir rastgelelik kaynağına ihtiyaç
// bırakmıyor.
func (i *TokenIssuer) Issue(userID string, now time.Time) (string, time.Time, error) {
	expiresAt := now.Add(i.ttl)

	token := jwt.NewWithClaims(signingMethod, jwt.RegisteredClaims{
		Subject:   userID,
		ID:        fmt.Sprintf("%s.%d", userID, now.UnixNano()),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	})

	signed, err := token.SignedString(i.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("jeton imzalanamadı: %w", err)
	}
	return signed, expiresAt, nil
}

// Verify, jetonu doğrular ve içindeki kullanıcı kimliğini döner.
//
// İki hata AYRI: süresi geçmiş jeton için ErrTokenExpired, geçersiz jeton
// için ErrTokenInvalid. İstemci yalnız birincisinde yenileme deniyor; ikisi
// karışsaydı bozuk bir jeton sonsuz yenileme denemesi doğururdu
// (design → karar 13).
func (i *TokenIssuer) Verify(token string) (string, error) {
	var claims jwt.RegisteredClaims

	_, err := jwt.ParseWithClaims(token, &claims,
		func(t *jwt.Token) (any, error) {
			// Bu kontrol savunmanın ikinci katmanı. Asıl engel aşağıdaki
			// WithValidMethods; ikisi birden duruyor çünkü imza
			// algoritmasının sabitlenmesi bu modülün en kritik satırı.
			if t.Method.Alg() != signingMethod.Alg() {
				return nil, fmt.Errorf("beklenmeyen imza algoritması: %s",
					t.Method.Alg())
			}
			return i.secret, nil
		},
		// Algoritma jetonun başlığından OKUNMUYOR, burada dayatılıyor.
		jwt.WithValidMethods([]string{signingMethod.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return "", application.ErrTokenExpired
		}
		return "", application.ErrTokenInvalid
	}

	if claims.Subject == "" {
		return "", application.ErrTokenInvalid
	}
	return claims.Subject, nil
}
