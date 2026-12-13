// ROL:     INBOUND PORT
//          Kullanıcının görünen adını değiştiren use case. Durum
//          değiştiriyor, bu yüzden command/ altında (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
	"smartnots/pkg/authctx"
)

// ChangeDisplayNameRequest, ad değiştirme isteği.
//
// KULLANICI KİMLİĞİ YOK: kimlik context'ten, yani jetondan okunuyor
// (ADR-0027 kural 4).
type ChangeDisplayNameRequest struct {
	DisplayName string `json:"displayName"`
}

// ChangeDisplayNameHandler, görünen adı değiştirir.
//
// MEVCUT ŞİFRE SORULMUYOR — şifre değiştirmeden farklı olarak. Sebebi
// zararın büyüklüğü: adı değiştirmek hesabı ele geçirmiyor, kullanıcı ekranda
// görüyor ve geri alabiliyor. Şifre değiştirmek ise sahibi dışarıda bırakıyor,
// o yüzden orada ikinci bir kanıt isteniyor.
//
// OTURUMLAR DA DÜŞMÜYOR, aynı gerekçeyle: ad bir kimlik doğrulama bilgisi
// değil, bir etiket.
type ChangeDisplayNameHandler struct {
	users application.UserRepository
}

func NewChangeDisplayNameHandler(
	users application.UserRepository,
) *ChangeDisplayNameHandler {
	return &ChangeDisplayNameHandler{users: users}
}

// Handle, adı değiştirir ve hesabın güncel hâlini döner.
//
// Yanıt GÜNCEL KULLANICIYI taşıyor: istemci yazdığı değeri kendi ekranına
// koymuyor, sunucunun döndüğünü koyuyor. Kendi yazdığını koysaydı
// normalizasyon (kenar boşluklarının atılması) ekranda görünmezdi ve
// kullanıcı sayfayı yenileyene kadar farklı bir değer görürdü.
func (h *ChangeDisplayNameHandler) Handle(
	ctx context.Context, req *ChangeDisplayNameRequest,
) (*application.UserResponse, error) {
	userID, ok := authctx.UserID(ctx)
	if !ok {
		// Koruma tablosundan bir uç kaçarsa diye ikinci savunma hattı
		// (ADR-0027 kural 1).
		return nil, application.ErrNoSession()
	}

	name := domain.NormalizeDisplayName(req.DisplayName)
	if err := domain.ValidateDisplayName(name); err != nil {
		return nil, application.ErrInvalidDisplayName()
	}

	if err := h.users.UpdateDisplayName(ctx, userID, name); err != nil {
		if apperr.IsNotFound(err) {
			// Jeton geçerli ama hesap silinmiş: oturum artık anlamsız.
			return nil, application.ErrNoSession()
		}
		return nil, err
	}

	u, err := h.users.FindByID(ctx, userID)
	if err != nil {
		if apperr.IsNotFound(err) {
			return nil, application.ErrNoSession()
		}
		return nil, err
	}

	return &application.UserResponse{
		ID:          u.ID,
		Email:       u.Email,
		DisplayName: u.DisplayName,
	}, nil
}
