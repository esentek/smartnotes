// ROL:     INBOUND PORT
//          Sıfırlama koduyla yeni şifre belirleyen use case. Durum
//          değiştiriyor, bu yüzden command/ altında (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
)

// ResetPasswordRequest, şifre sıfırlama isteği.
//
// ŞİFRE TEKRARI YOK: iki alanın eşitliği istemcide denetleniyor, sunucuya
// gönderilmiyor (`user-auth` spec'i).
type ResetPasswordRequest struct {
	Email    string `json:"email"`
	Code     string `json:"code"`
	Password string `json:"password"`
}

// ResetPasswordHandler, kodu doğrulayıp şifreyi değiştirir.
//
// BÜTÜN OTURUMLARI DÜŞÜRÜYOR. Bu akışın varlık sebebi "şifremi bilmiyorum"
// ya da "şifrem çalındı". İkincisinde hırsızın oturumu açık kalırsa
// sıfırlama hiçbir işe yaramaz (12 design → karar 5).
//
// YENİ OTURUM AÇMIYOR: kullanıcı yeni şifresiyle giriş yapıyor. Sıfırlamayı
// yapan kişinin o anda tarayıcıda olduğunun garantisi yok — kod posta
// kutusundan geldi ve posta kutusu başka bir cihazda olabilir.
type ResetPasswordHandler struct {
	users         application.UserRepository
	verifications application.VerificationRepository
	sessions      application.SessionRepository
	hasher        application.PasswordHasher
	codes         codeConsumer
	devMode       bool
}

func NewResetPasswordHandler(
	users application.UserRepository,
	verifications application.VerificationRepository,
	sessions application.SessionRepository,
	hasher application.PasswordHasher,
	clock application.Clock,
	maxAttempts int,
	devMode bool,
) *ResetPasswordHandler {
	return &ResetPasswordHandler{
		users:         users,
		verifications: verifications,
		sessions:      sessions,
		hasher:        hasher,
		codes: codeConsumer{
			verifications: verifications,
			hasher:        hasher,
			clock:         clock,
			maxAttempts:   maxAttempts,
		},
		devMode: devMode,
	}
}

// Handle, kodu doğrular, şifreyi değiştirir ve oturumları düşürür.
//
// SIRA ÖNEMLİ: önce kod doğrulanıyor, sonra adresin kayıtlı olup olmadığı
// anlaşılıyor. Kodu doğru girebilen kişi o posta kutusuna erişebildiğini
// zaten göstermiş olur; kayıt akışıyla aynı gerekçe (ADR-0030).
func (h *ResetPasswordHandler) Handle(
	ctx context.Context, req *ResetPasswordRequest,
) (*application.OKResponse, error) {
	if h.devMode {
		return nil, application.ErrPasswordResetUnavailable()
	}

	email := domain.NormalizeEmail(req.Email)
	if err := domain.ValidateEmail(email); err != nil {
		return nil, application.ErrInvalidEmail()
	}

	// Yeni şifre KAYITTAKİ kurallara tabi. Doğrulama koddan ÖNCE: biçimi
	// bozuk bir şifre yüzünden kodun harcanması, kullanıcıyı yeni kod
	// istemeye zorlardı.
	if err := domain.ValidatePassword(req.Password); err != nil {
		return nil, application.ErrInvalidPassword()
	}

	if err := h.codes.consume(
		ctx, email, domain.PurposePasswordReset, req.Code,
	); err != nil {
		return nil, err
	}

	u, err := h.users.FindByEmail(ctx, email)
	if err != nil {
		if apperr.IsNotFound(err) {
			// Kod doğru ama hesap yok: kayıt silinmişse olabilir.
			// Kodu harcıyoruz ki kalıntı kayıt bir deneme havuzuna
			// dönüşmesin.
			_ = h.verifications.Delete(ctx, email, domain.PurposePasswordReset)
			return nil, application.ErrCodeInvalid()
		}
		return nil, err
	}

	hash, err := h.hasher.Hash(req.Password)
	if err != nil {
		return nil, apperr.Unknown(err)
	}
	if err := h.users.UpdatePassword(ctx, u.ID, hash); err != nil {
		return nil, err
	}

	// Kod kullanıldı; kayıt siliniyor ki ikinci kez kullanılamasın.
	if err := h.verifications.Delete(
		ctx, email, domain.PurposePasswordReset,
	); err != nil {
		return nil, err
	}

	// SIRA: şifre değiştikten SONRA oturumlar düşüyor. Tersi olsaydı
	// oturumlar düşer ama şifre değişmezdi — kullanıcı eski şifresiyle
	// yeniden girer ve hiçbir şey kazanılmazdı.
	if _, err := h.sessions.DeleteAllForUser(ctx, u.ID); err != nil {
		return nil, err
	}

	return &application.OKResponse{OK: true}, nil
}
