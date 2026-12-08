// ROL:     INBOUND PORT
//          Konu başlığını başka bir üst başlığın altına taşıyan use case. Kayıt
//          güncellediği için command/ altında (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
)

// MoveTopicRequest, taşıma isteği.
//
// ParentID boşsa konu başlığı köke taşınıyor.
type MoveTopicRequest struct {
	ID       string `uri:"id"`
	ParentID string `json:"parentId"`
}

// MoveTopicHandler, konu başlığını alt ağacıyla birlikte taşır.
//
// İki kural birlikte kontrol ediliyor ve ikisi de taşımayı reddediyor:
//
//	DÖNGÜ      — konu başlığı kendisinin ya da bir torununun altına taşınamaz;
//	             taşınsaydı o dal ağaçtan kopar ve bir daha erişilemezdi
//	DERİNLİK   — taşınan konu başlığının EN DERİN TORUNU da sınırın içinde kalmalı
//
// İkincisi kolay kaçan taraf: taşınan konu başlığının kendisi sınıra sığsa bile
// üç kat altındaki bir torunu taşabilir.
type MoveTopicHandler struct {
	topics application.TopicRepository
}

func NewMoveTopicHandler(
	topics application.TopicRepository,
) *MoveTopicHandler {
	return &MoveTopicHandler{topics: topics}
}

// Handle, konu başlığını taşır.
//
// Alt ağaç kontrol için OKUNUYOR ve aynı okumadan yükseklik hesaplanıyor —
// ikinci bir sorgu yok.
func (h *MoveTopicHandler) Handle(
	ctx context.Context, req *MoveTopicRequest,
) (*application.TopicResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	moved, err := h.topics.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}

	// Aynı yere taşıma: hiçbir şey yapmadan mevcut hâli dönüyoruz.
	// Veritabanına gitmenin anlamı yok ve istemcinin bu durumu önceden
	// bilmesi gerekmiyor.
	if moved.ParentID == req.ParentID {
		return &application.TopicResponse{
			ID:       moved.ID,
			ParentID: moved.ParentID,
			Name:     moved.Name,
		}, nil
	}

	subtree, err := h.topics.Subtree(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	height := domain.SubtreeHeight(moved, subtree)

	newParent, err := h.loadNewParent(ctx, userID, req.ParentID)
	if err != nil {
		return nil, err
	}

	if err := domain.CanMoveUnder(moved, newParent, height); err != nil {
		return nil, application.FromDomainError(err)
	}

	// Taşınan konu başlığı ve BÜTÜN alt ağacı tek çağrıda güncelleniyor:
	// torunların ata zincirleri de yeni yere göre yeniden yazılıyor.
	// Bölünmüş bir güncelleme yarı yolda kalabilir ve transaction yok
	// (design → karar 3).
	if err := h.topics.Move(
		ctx, userID, moved, req.ParentID, domain.ChildPath(newParent),
	); err != nil {
		return nil, err
	}

	return &application.TopicResponse{
		ID:       moved.ID,
		ParentID: req.ParentID,
		Name:     moved.Name,
	}, nil
}

// loadNewParent, hedef üst başlığı okur. Boş kimlik köke taşımayı anlatıyor.
func (h *MoveTopicHandler) loadNewParent(
	ctx context.Context, userID, parentID string,
) (*domain.Topic, error) {
	if parentID == "" {
		return nil, nil
	}

	parent, err := h.topics.FindByID(ctx, userID, parentID)
	if err != nil {
		if apperr.IsNotFound(err) {
			return nil, application.ErrParentNotFound()
		}
		return nil, err
	}
	return &parent, nil
}
