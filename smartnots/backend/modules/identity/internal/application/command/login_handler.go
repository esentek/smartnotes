// ROL:     INBOUND PORT
//          E-posta ve şifreyle oturum başlatan use case. Oturum kaydı
//          yazdığı için command/ altında (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"
	"time"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
)

// LoginRequest, giriş isteği.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginHandler, kimlik bilgilerini doğrular ve oturum başlatır.
type LoginHandler struct {
	users  application.UserRepository
	hasher application.PasswordHasher

	starter sessionStarter
}

func NewLoginHandler(
	users application.UserRepository,
	sessions application.SessionRepository,
	hasher application.PasswordHasher,
	issuer application.TokenIssuer,
	clock application.Clock,
	refreshTTL time.Duration,
) *LoginHandler {
	return &LoginHandler{
		users:  users,
		hasher: hasher,
		starter: sessionStarter{
			sessions:   sessions,
			issuer:     issuer,
			clock:      clock,
			refreshTTL: refreshTTL,
		},
	}
}

// Handle, girişi doğrular.
//
// ÜÇ BAŞARISIZLIK AYNI HATAYI DÖNDÜRÜYOR: geçersiz biçimli adres, kayıtlı
// olmayan adres ve yanlış şifre. Ayrım yapılsaydı uç bir adres listesi
// doğrulama aracına dönerdi — saldırgan hangi adreslerin kayıtlı olduğunu
// tek tek öğrenebilirdi (ADR-0027 kural 12).
func (h *LoginHandler) Handle(
	ctx context.Context, req *LoginRequest,
) (*application.SessionResponse, error) {
	email := domain.NormalizeEmail(req.Email)

	if err := domain.ValidateEmail(email); err != nil {
		return nil, application.ErrInvalidCredentials()
	}

	u, err := h.users.FindByEmail(ctx, email)
	if err != nil {
		if apperr.IsNotFound(err) {
			// Kayıtsız adres, yanlış şifreyle AYNI cevaba düşüyor.
			//
			// Süre farkı üzerinden de ayrışmaması gerekir: kayıtsız adreste
			// özüt karşılaştırması hiç yapılmadığı için yanıt bir tık hızlı
			// dönüyor. Bu farkı kapatan şey hız sınırı — sınır olmadan
			// saldırgan yeterince ölçüm alıp farkı görebilirdi
			// (design → karar 8).
			return nil, application.ErrInvalidCredentials()
		}
		return nil, err
	}

	if !h.hasher.Compare(u.PasswordHash, req.Password) {
		return nil, application.ErrInvalidCredentials()
	}

	return h.starter.start(ctx, u, "")
}
