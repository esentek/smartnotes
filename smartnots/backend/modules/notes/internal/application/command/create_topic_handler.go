// ROL:     INBOUND PORT
//          Konu başlığı açan use case. Kayıt yazdığı için command/ altında
//          (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
)

// CreateTopicRequest, konu başlığı açma isteği.
//
// Kullanıcı kimliği ALANI YOK: kimlik context'ten okunuyor. İstemcinin
// verdiği bir kimliğe güvenilmez (ADR-0027 kural 4).
//
// ParentID boşsa konu başlığı kök olur. Ayrı bir "kök mü" bayrağı yok: boş üst
// konu başlığı zaten kökü anlatıyor ve iki alan birbiriyle çelişebilirdi.
type CreateTopicRequest struct {
	Name     string `json:"name"`
	ParentID string `json:"parentId"`
}

// CreateTopicHandler, yeni konu başlığı açar.
type CreateTopicHandler struct {
	topics application.TopicRepository
}

func NewCreateTopicHandler(
	topics application.TopicRepository,
) *CreateTopicHandler {
	return &CreateTopicHandler{topics: topics}
}

// Handle, konu başlığını açar.
//
// Sıra önemli:
//
//  1. kimlik      — yoksa hiçbir şey okumuyoruz
//  2. ad biçimi   — veritabanına gitmeden reddediyoruz
//  3. üst başlık   — varlığı VE sahipliği birlikte kontrol ediliyor
//  4. derinlik    — üst başlık okunduktan sonra hesaplanabiliyor
//  5. yazma       — ad tekilliği veritabanının tekil index'ine bırakılıyor
//
// Ad tekilliği BURADA kontrol edilmiyor. "Önce var mı diye sor, sonra yaz"
// yapılsaydı iki istek aynı anda gelince kontrolü ikisi de geçer ve iki
// kayıt oluşurdu (design → karar 5).
func (h *CreateTopicHandler) Handle(
	ctx context.Context, req *CreateTopicRequest,
) (*application.TopicResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	name, err := domain.ValidateName(req.Name)
	if err != nil {
		return nil, application.FromDomainError(err)
	}

	parent, err := h.loadParent(ctx, userID, req.ParentID)
	if err != nil {
		return nil, err
	}

	if err := domain.CanCreateUnder(parent); err != nil {
		return nil, application.FromDomainError(err)
	}

	id, err := h.topics.Create(ctx, domain.Topic{
		UserID:   userID,
		ParentID: req.ParentID,
		Name:     name,
		Path:     domain.ChildPath(parent),
	})
	if err != nil {
		return nil, err
	}

	return &application.TopicResponse{
		ID:       id,
		ParentID: req.ParentID,
		Name:     name,
	}, nil
}

// loadParent, verilen üst başlığı okur. Boş kimlik için nil döner — konu başlığı
// kök olacak.
//
// Bulunamama hatası ErrParentNotFound'a ÇEVRİLİYOR: kullanıcıya "konu başlığı
// bulunamadı" demek kafa karıştırırdı, bulunamayan şey seçtiği üst başlık.
//
// Başka hesaba ait bir üst başlık de buraya düşüyor: depo sahiplikle
// birlikte sorguluyor, dolayısıyla başkasının konu başlığını "yok" görünüyor
// (ADR-0012).
func (h *CreateTopicHandler) loadParent(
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
