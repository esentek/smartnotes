// ROL:     INBOUND PORT
//          Şifresini unutan kullanıcı için sıfırlama kodu üreten use case.
//          Durum değiştiriyor (doğrulama kaydı yazıyor), bu yüzden command/
//          altında (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"
	"time"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
)

// RequestPasswordResetRequest, sıfırlama kodu isteme isteği.
type RequestPasswordResetRequest struct {
	Email string `json:"email"`
}

// RequestPasswordResetHandler, adres için sıfırlama kodu üretir.
//
// KAYIT KODUNDAN AYRI BİR KOD ÜRETİYOR: amaç `password-reset`. Kayıt kodu
// bu akışta kabul edilmiyor ve bu akışta üretilen kod kayıtta kabul
// edilmiyor (ADR-0030).
//
// GELİŞTİRME KİPİNDE KAPALI: kod sabit olduğu için kimse adresin sahibi
// olduğunu kanıtlamıyor. Kapalı olmasaydı `dev` kipinde çalışan bir kurulumda
// herkes herkesin şifresini sıfırlayabilirdi (ADR-0030).
type RequestPasswordResetHandler struct {
	users         application.UserRepository
	verifications application.VerificationRepository
	hasher        application.PasswordHasher
	sender        application.VerificationSender
	clock         application.Clock
	codeTTL       time.Duration
	devMode       bool
}

func NewRequestPasswordResetHandler(
	users application.UserRepository,
	verifications application.VerificationRepository,
	hasher application.PasswordHasher,
	sender application.VerificationSender,
	clock application.Clock,
	codeTTL time.Duration,
	devMode bool,
) *RequestPasswordResetHandler {
	return &RequestPasswordResetHandler{
		users:         users,
		verifications: verifications,
		hasher:        hasher,
		sender:        sender,
		clock:         clock,
		codeTTL:       codeTTL,
		devMode:       devMode,
	}
}

// Handle, sıfırlama kodunu üretir ve gönderir.
//
// YANIT ADRESİN KAYITLI OLUP OLMADIĞINI SÖYLEMİYOR: her iki durumda da aynı
// durum kodu ve aynı gövde dönüyor. Ayrım yapılsaydı bu uç bir adres listesi
// doğrulama aracına dönerdi (ADR-0027 kural 40).
//
// KAYITSIZ ADRESE POSTA GİTMİYOR. "Aynı davranmak" uğruna yabancı bir posta
// kutusuna mesaj atmak, kullanıcı olmayan birini uygulamanın spam'ine
// çevirmek olurdu.
//
// Yanıtın SÜRESİ ayrışıyor ve bu bilinçli bir sınır: kayıtlı adreste posta
// gönderimi bir ağ turu sürüyor. Eşitlemenin yolu gönderimi arka plana almak
// ve bu ilk sürümün dışında (11/12 design → riskler).
func (h *RequestPasswordResetHandler) Handle(
	ctx context.Context, req *RequestPasswordResetRequest,
) (*application.VerificationResponse, error) {
	if h.devMode {
		return nil, application.ErrPasswordResetUnavailable()
	}

	email := domain.NormalizeEmail(req.Email)
	if err := domain.ValidateEmail(email); err != nil {
		return nil, application.ErrInvalidEmail()
	}

	u, err := h.users.FindByEmail(ctx, email)
	if err != nil {
		if apperr.IsNotFound(err) {
			// Adres kayıtlı değil: posta gitmiyor ama yanıt AYNI.
			return &application.VerificationResponse{}, nil
		}
		return nil, err
	}
	_ = u

	code, err := generateCode(domain.CodeDigits)
	if err != nil {
		return nil, apperr.Unknown(err)
	}

	effective, _, err := h.sender.Send(ctx, email, code)
	if err != nil {
		return nil, err
	}

	// Kod AÇIK saklanmıyor, özütü saklanıyor (ADR-0027 kural 36).
	hash, err := h.hasher.Hash(effective)
	if err != nil {
		return nil, apperr.Unknown(err)
	}

	now := h.clock.Now()

	// Upsert: aynı adres ve AMAÇ için önceki kod geçersiz oluyor. Kayıt
	// kodu etkilenmiyor — ayrı kayıt (ADR-0030).
	if err := h.verifications.Upsert(ctx, domain.Verification{
		Email:     email,
		Purpose:   domain.PurposePasswordReset,
		CodeHash:  hash,
		Attempts:  0,
		ExpiresAt: now.Add(h.codeTTL),
		CreatedAt: now,
	}); err != nil {
		return nil, err
	}

	// devCode HER ZAMAN BOŞ: bu akış yalnız gerçek gönderim kipinde
	// çalışıyor, dolayısıyla kodun yanıtta dönmesi söz konusu değil.
	return &application.VerificationResponse{}, nil
}
