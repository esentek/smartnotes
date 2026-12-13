// ROL:     INBOUND PORT
//          Oturumu açık kullanıcının şifresini değiştiren use case. Durum
//          değiştiriyor, bu yüzden command/ altında (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"
	"time"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
	"smartnots/pkg/authctx"
)

// ChangePasswordRequest, şifre değiştirme isteği.
//
// KULLANICI KİMLİĞİ YOK: kimlik context'ten, yani jetondan okunuyor.
// İstemciden gelen bir kimliğe güvenilseydi herkes başkasının şifresini
// değiştirebilirdi (ADR-0027 kural 4).
//
// ŞİFRE TEKRARI DA YOK: iki alanın eşitliği istemcide denetleniyor
// (`account-management` spec'i).
type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

// ChangePasswordHandler, mevcut şifreyi doğrulayıp yenisini yazar.
//
// MEVCUT ŞİFRE SORULUYOR. Oturum açık olması yetmez: açık bırakılmış bir
// bilgisayarın başına geçen biri şifreyi değiştirip hesabı tamamen ele
// geçirebilirdi. Mevcut şifre, o kişinin hesabın sahibi olduğunun ikinci
// kanıtı (ADR-0027 kural 13).
//
// DİĞER OTURUMLAR DÜŞÜYOR, bu oturum devam ediyor. Şifre değiştirmenin
// sebeplerinden biri "başka bir yerde oturumum açık kalmış" olabilir;
// düşmeseydi işlem o niyeti karşılamazdı. Ama kullanıcıyı kendi
// tarayıcısından atmak da gereksiz bir ceza olurdu.
//
// BUNU YAPMA BİÇİMİ: bütün oturumlar siliniyor, sonra bu istek için YENİ bir
// oturum açılıyor. "Şunu koru, ötekileri sil" diyebilmek, istek yapan
// oturumun kimliğini bilmeyi gerektirirdi; o kimlik yenileme jetonunun
// özütü ve yenileme çerezi SADECE /auth/refresh yoluna gidiyor, yani bu uca
// hiç ulaşmıyor (api/cookie.go). Çerezin yolunu genişletmek, on beş günlük
// bir jetonu her isteğe bindirmek demekti — ADR-0029'un tam olarak
// engellediği şey.
type ChangePasswordHandler struct {
	users    application.UserRepository
	sessions application.SessionRepository
	hasher   application.PasswordHasher
	start    sessionStarter
}

func NewChangePasswordHandler(
	users application.UserRepository,
	sessions application.SessionRepository,
	hasher application.PasswordHasher,
	issuer application.TokenIssuer,
	clock application.Clock,
	refreshTTL time.Duration,
) *ChangePasswordHandler {
	return &ChangePasswordHandler{
		users:    users,
		sessions: sessions,
		hasher:   hasher,
		start: sessionStarter{
			sessions:   sessions,
			issuer:     issuer,
			clock:      clock,
			refreshTTL: refreshTTL,
		},
	}
}

// Handle, şifreyi değiştirir ve isteği yapan oturumu yeniler.
func (h *ChangePasswordHandler) Handle(
	ctx context.Context, req *ChangePasswordRequest,
) (*application.SessionResponse, error) {
	userID, ok := authctx.UserID(ctx)
	if !ok {
		// Middleware kimliği koymamışsa oturum yok. İkinci savunma hattı:
		// koruma tablosundan bir uç kaçarsa handler yine de iş yapmıyor
		// (ADR-0027 kural 1).
		return nil, application.ErrNoSession()
	}

	// Yeni şifrenin biçimi mevcut şifre DOĞRULANMADAN önce denetleniyor:
	// bcrypt karşılaştırması pahalı ve biçimi bozuk bir istek için o
	// maliyeti ödemenin anlamı yok.
	if err := domain.ValidatePassword(req.NewPassword); err != nil {
		return nil, application.ErrInvalidPassword()
	}

	u, err := h.users.FindByID(ctx, userID)
	if err != nil {
		if apperr.IsNotFound(err) {
			// Jeton geçerli ama hesap silinmiş: oturum artık anlamsız.
			return nil, application.ErrNoSession()
		}
		return nil, err
	}

	if !h.hasher.Compare(u.PasswordHash, req.CurrentPassword) {
		return nil, application.ErrCurrentPasswordInvalid()
	}

	hash, err := h.hasher.Hash(req.NewPassword)
	if err != nil {
		return nil, apperr.Unknown(err)
	}
	if err := h.users.UpdatePassword(ctx, u.ID, hash); err != nil {
		return nil, err
	}

	// SIRA: şifre değiştikten SONRA oturumlar düşüyor. Tersi olsaydı
	// oturumlar düşer ama şifre değişmezdi ve kullanıcı eski şifresiyle
	// yeniden girerdi — hiçbir şey kazanılmazdı.
	if _, err := h.sessions.DeleteAllForUser(ctx, u.ID); err != nil {
		return nil, err
	}

	// İstek yapan tarayıcı için yeni oturum. Aile kimliği BOŞ geçiliyor:
	// eski aile de silindi, bu yeni bir zincirin başlangıcı.
	return h.start.start(ctx, u, "")
}
