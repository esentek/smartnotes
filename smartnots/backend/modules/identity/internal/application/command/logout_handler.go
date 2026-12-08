// ROL:     INBOUND PORT
//          Oturumu kapatan use case. Oturum kaydını sildiği için command/
//          altında (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/identity/internal/application"
	"smartnots/pkg/apperr"
)

// LogoutRequest, çıkış isteği. Jeton çerezden geliyor; `json:"-"` gövdeden
// gelen bir değerin çerezi ezmesini engelliyor.
type LogoutRequest struct {
	RefreshToken string `json:"-"`
}

// LogoutHandler, sunucudaki oturum kaydını siler.
//
// Çıkış GERÇEK çıkış: tarayıcı durumunu temizlemekle yetinmiyoruz, sunucu
// tarafındaki kayıt siliniyor ve aynı yenileme jetonu bir daha
// kullanılamıyor (ADR-0027 kural 11).
//
// Erişim jetonu kalan ömrü boyunca (en çok 15 dakika) teknik olarak geçerli
// kalıyor. Bu bilinçli bir bedel: alternatifi istek başına veritabanı
// sorgusu, yani JWT kullanmanın tek kazancından vazgeçmek (ADR-0029).
type LogoutHandler struct {
	sessions application.SessionRepository
}

func NewLogoutHandler(sessions application.SessionRepository) *LogoutHandler {
	return &LogoutHandler{sessions: sessions}
}

// Handle, oturumu kapatır.
//
// Jeton yoksa ya da tanınmıyorsa da BAŞARILI dönüyor. Sebebi: çıkışın
// başarısız olması kullanıcıya yapabileceği bir şey sunmuyor, ve "bu jeton
// yok" demek jetonun varlığı hakkında bilgi sızdırıyor. Çerezler her
// durumda boşaltılıyor (api/ katmanı).
func (h *LogoutHandler) Handle(
	ctx context.Context, req *LogoutRequest,
) (*application.SessionResponse, error) {
	if req.RefreshToken == "" {
		return &application.SessionResponse{}, nil
	}

	if err := h.sessions.Delete(ctx, hashRefreshToken(req.RefreshToken)); err != nil {
		if apperr.IsNotFound(err) {
			return &application.SessionResponse{}, nil
		}
		return nil, err
	}
	return &application.SessionResponse{}, nil
}
