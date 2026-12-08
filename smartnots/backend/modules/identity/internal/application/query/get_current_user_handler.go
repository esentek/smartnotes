// ROL:     INBOUND PORT
//          Oturum sahibini dönen use case. Yalnız OKUYOR, bu yüzden query/
//          altında (ADR-0008).
// KALIP:   Query (CQRS'in okuma tarafı)

package query

import (
	"context"

	"smartnots/modules/identity/internal/application"
	"smartnots/pkg/apperr"
	"smartnots/pkg/authctx"
)

// GetCurrentUserRequest, oturum sahibi isteği.
//
// ALAN YOK ve olmamalı: kullanıcı kimliği context'ten okunuyor, istek
// tipinden değil. İstek tipi istemciden geliyor; istemcinin verdiği bir
// kimliğe güvenilmez — güvenilseydi herkes başkasının kimliğini yazıp onun
// bilgilerini okuyabilirdi (ADR-0027 kural 4, design → karar 7).
type GetCurrentUserRequest struct{}

// GetCurrentUserHandler, context'teki kimlikten kullanıcıyı döner.
//
// İstemci açılışta kim olduğunu buradan soruyor. Kullanıcı bilgisi tarayıcıda
// saklanmıyor: orada tutulan kopya yalan söyleyebiliyor — oturum sunucuda
// silinmişse kopyada hâlâ "girişli" yazıyor olur (spec).
type GetCurrentUserHandler struct {
	users application.UserRepository
}

func NewGetCurrentUserHandler(users application.UserRepository) *GetCurrentUserHandler {
	return &GetCurrentUserHandler{users: users}
}

// Handle, oturum sahibini döner.
func (h *GetCurrentUserHandler) Handle(
	ctx context.Context, _ *GetCurrentUserRequest,
) (*application.UserResponse, error) {
	userID, ok := authctx.UserID(ctx)
	if !ok {
		// Middleware kimliği koymamışsa oturum yok demektir. Burada ikinci
		// bir savunma hattı kuruyoruz: koruma tablosundan bir uç kaçarsa
		// handler yine de veri döndürmüyor (ADR-0027 kural 1).
		return nil, application.ErrNoSession()
	}

	u, err := h.users.FindByID(ctx, userID)
	if err != nil {
		if apperr.IsNotFound(err) {
			// Jeton geçerli ama kullanıcı silinmiş: oturum artık anlamsız.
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
