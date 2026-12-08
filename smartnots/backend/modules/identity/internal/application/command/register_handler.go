// ROL:     INBOUND PORT
//          Kaydın ikinci adımı: kodu doğrular, hesabı açar, oturum başlatır
//          (ADR-0030).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"
	"time"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
)

// RegisterRequest, kayıt isteği.
//
// ŞİFRE TEKRARI YOK ve olmamalı: iki alanın eşitliği bir istemci
// doğrulamasıdır, sunucuya taşınacak bir bilgi değil. Taşınsaydı şifre ağdan
// iki kez geçerdi (spec → "Şifre tekrarı sunucuya gönderilmez").
type RegisterRequest struct {
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	Code        string `json:"code"`
}

// RegisterHandler, doğrulanmış bir adres için hesap açar.
type RegisterHandler struct {
	users         application.UserRepository
	verifications application.VerificationRepository
	hasher        application.PasswordHasher
	clock         application.Clock
	maxAttempts   int

	starter sessionStarter
}

func NewRegisterHandler(
	users application.UserRepository,
	verifications application.VerificationRepository,
	sessions application.SessionRepository,
	hasher application.PasswordHasher,
	issuer application.TokenIssuer,
	clock application.Clock,
	maxAttempts int,
	refreshTTL time.Duration,
) *RegisterHandler {
	return &RegisterHandler{
		users:         users,
		verifications: verifications,
		hasher:        hasher,
		clock:         clock,
		maxAttempts:   maxAttempts,
		starter: sessionStarter{
			sessions:   sessions,
			issuer:     issuer,
			clock:      clock,
			refreshTTL: refreshTTL,
		},
	}
}

// Handle, kodu doğrular ve hesabı açar.
//
// SIRA ÖNEMLİ: önce kod doğrulanıyor, sonra adresin kayıtlı olup olmadığı
// söyleniyor. Tersi olsaydı bu uç da bir adres listesi doğrulama aracına
// dönerdi. Kodu doğru girebilen kişi o posta kutusuna erişebildiğini zaten
// göstermiş olur; ona adresin kayıtlı olduğunu söylemek bilgi sızdırmaz
// (ADR-0030).
func (h *RegisterHandler) Handle(
	ctx context.Context, req *RegisterRequest,
) (*application.SessionResponse, error) {
	email := domain.NormalizeEmail(req.Email)
	displayName := domain.NormalizeDisplayName(req.DisplayName)

	if err := domain.ValidateEmail(email); err != nil {
		return nil, application.ErrInvalidEmail()
	}
	if err := domain.ValidateDisplayName(displayName); err != nil {
		return nil, application.ErrInvalidDisplayName()
	}
	// 72 bayttan uzun şifre KIRPILMADAN reddediliyor (ADR-0027 kural 42).
	if err := domain.ValidatePassword(req.Password); err != nil {
		return nil, application.ErrInvalidPassword()
	}
	// Kodsuz istek, yanlış kodla aynı yola düşmüyor: hiç kod gelmemişse
	// deneme sayacını arttırmanın anlamı yok.
	if req.Code == "" {
		return nil, application.ErrCodeInvalid()
	}

	if err := h.consumeCode(ctx, email, req.Code); err != nil {
		return nil, err
	}

	hash, err := h.hasher.Hash(req.Password)
	if err != nil {
		return nil, apperr.Unknown(err)
	}

	now := h.clock.Now()
	id, err := h.users.Create(ctx, domain.User{
		Email:        email,
		DisplayName:  displayName,
		PasswordHash: hash,
		CreatedAt:    now,
	})
	if err != nil {
		// Adres zaten kayıtlıysa VAR OLAN HESAP DEĞİŞMİYOR: Create yazmıyor,
		// çakışma döndürüyor. Kod doğru girilmiş olsa bile başkasının
		// hesabının şifresi bu yolla değiştirilemez
		// (spec → "Zaten kayıtlı adresle kayıt denenir").
		if apperr.IsKind(err, apperr.KindConflict) {
			return nil, application.ErrEmailTaken()
		}
		return nil, err
	}

	// Kod kullanıldı; kayıt siliniyor ki ikinci kez kullanılamasın.
	if err := h.verifications.Delete(ctx, email); err != nil {
		return nil, err
	}

	return h.starter.start(ctx, domain.User{
		ID:          id,
		Email:       email,
		DisplayName: displayName,
	}, "")
}

// consumeCode, doğrulama kodunu denetler.
//
// Yanlış kodda deneme sayacı artıyor; sınır dolduğunda kayıt siliniyor, yani
// kod ÖLÜYOR. Sınır olmazsa altı haneli bir kod kaba kuvvetle bulunur
// (ADR-0027 kural 37).
func (h *RegisterHandler) consumeCode(ctx context.Context, email, code string) error {
	v, err := h.verifications.FindByEmail(ctx, email)
	if err != nil {
		if apperr.IsNotFound(err) {
			// Hiç kod istenmemiş. "Kod yok" demek yerine "kod hatalı"
			// diyoruz: hangi adres için kod istendiği bilgisi sızmasın.
			return application.ErrCodeInvalid()
		}
		return err
	}

	now := h.clock.Now()

	// Süresi geçmiş ya da deneme hakkı bitmiş kayıt: ikisi de aynı cevaba
	// düşüyor çünkü kullanıcının yapacağı şey aynı — yeni kod istemek.
	if !v.CanAttempt(now, h.maxAttempts) {
		if err := h.verifications.Delete(ctx, email); err != nil {
			return err
		}
		return application.ErrCodeExpired()
	}

	if !h.hasher.Compare(v.CodeHash, code) {
		if err := h.verifications.IncrementAttempts(ctx, email); err != nil {
			return err
		}
		return application.ErrCodeInvalid()
	}
	return nil
}
