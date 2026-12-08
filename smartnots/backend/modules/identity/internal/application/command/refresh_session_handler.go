// ROL:     INBOUND PORT
//          Yenileme jetonunu çevirip yeni erişim jetonu veren use case
//          (ADR-0029).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"
	"time"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
)

// RefreshSessionRequest, yenileme isteği.
//
// Jeton istek GÖVDESİNDEN değil çerezden geliyor; api/ katmanı çerezi okuyup
// bu alana yazıyor. Alanda `json:"-"` var: gövdeden gelen bir değerin çerezi
// ezmesi engelleniyor — ezebilseydi SameSite korumasının anlamı kalmazdı.
type RefreshSessionRequest struct {
	RefreshToken string `json:"-"`
}

// RefreshSessionHandler, yenileme jetonunu döndürür.
type RefreshSessionHandler struct {
	users    application.UserRepository
	sessions application.SessionRepository
	clock    application.Clock

	starter sessionStarter
}

func NewRefreshSessionHandler(
	users application.UserRepository,
	sessions application.SessionRepository,
	issuer application.TokenIssuer,
	clock application.Clock,
	refreshTTL time.Duration,
) *RefreshSessionHandler {
	return &RefreshSessionHandler{
		users:    users,
		sessions: sessions,
		clock:    clock,
		starter: sessionStarter{
			sessions:   sessions,
			issuer:     issuer,
			clock:      clock,
			refreshTTL: refreshTTL,
		},
	}
}

// Handle, jetonu doğrular, eskisini işaretler ve yenisini verir.
//
// Akış:
//
//	jeton bulunamadi        -> refresh_invalid
//	jeton ISARETLI          -> HIRSIZLIK: butun oturumlar silinir
//	jeton suresi gecmis     -> refresh_invalid
//	jeton gecerli           -> isaretlenir, yenisi yazilir
//
// İşaretli jetonun ayrı bir dal olması bu tasarımın can damarı. Kullanılan
// kayıt SİLİNSEYDİ, yeniden kullanılan bir jeton ile hiç var olmamış bir
// jeton birbirinden ayırt edilemezdi — ikisi de "bulunamadı" olurdu ve
// hırsızlık hiç fark edilmezdi (ADR-0027 kural 34).
func (h *RefreshSessionHandler) Handle(
	ctx context.Context, req *RefreshSessionRequest,
) (*application.SessionResponse, error) {
	if req.RefreshToken == "" {
		return nil, application.ErrRefreshInvalid()
	}

	id := hashRefreshToken(req.RefreshToken)

	s, err := h.sessions.FindByID(ctx, id)
	if err != nil {
		if apperr.IsNotFound(err) {
			return nil, application.ErrRefreshInvalid()
		}
		return nil, err
	}

	if s.IsUsed() {
		// Bu durumun masum bir açıklaması yok: jeton ya çalınmış ya
		// kopyalanmış. Hangi kopyanın saldırgana ait olduğunu bilemediğimiz
		// için ikisini de düşürüyoruz; kullanıcı yeniden giriş yapar.
		if _, err := h.sessions.DeleteAllForUser(ctx, s.UserID); err != nil {
			return nil, err
		}
		return nil, application.ErrRefreshReused()
	}

	now := h.clock.Now()
	if s.IsExpired(now) {
		return nil, application.ErrRefreshInvalid()
	}

	u, err := h.users.FindByID(ctx, s.UserID)
	if err != nil {
		if apperr.IsNotFound(err) {
			// Kullanıcı silinmiş ama oturumu kalmış: yetim kayıt.
			return nil, application.ErrRefreshInvalid()
		}
		return nil, err
	}

	// Önce İŞARETLE, sonra yenisini yaz. Sıra önemli: tersi olsaydı ve
	// işaretleme başarısız olsaydı iki geçerli jeton ortada kalırdı.
	if err := h.sessions.MarkUsed(ctx, id, now); err != nil {
		return nil, err
	}

	// Aile devam ediyor: aynı girişin bütün rotasyonları aynı FamilyID'yi
	// taşıyor (design → karar 3).
	return h.starter.start(ctx, domain.User{
		ID:          u.ID,
		Email:       u.Email,
		DisplayName: u.DisplayName,
	}, s.FamilyID)
}
