// ROL:     INBOUND PORT
//          Notun kaynak listesini değiştiren use case'ler.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// AddSourceRequest, kaynak ekleme isteği.
//
// `Label` İSTEĞE BAĞLI: kullanıcı adres yapıştırıp geçebiliyor. Boşsa
// ekranda adresin kendisi yazılıyor (07 design → karar 19).
type AddSourceRequest struct {
	ID    string `uri:"id"`
	URL   string `json:"url"`
	Label string `json:"label"`
}

// AddSourceHandler, nota kaynak ekler.
//
// TEK ALANLI `sourceUrl` UCU KALKTI. Bir not birden çok kaynaktan
// besleniyor: makale, onun atıf verdiği ikinci makale, bir video. Tek
// alan bunların hepsini tek satıra sığdırmayı ya da birini seçmeyi
// gerektiriyordu (07 design → karar 18).
type AddSourceHandler struct {
	notes application.NoteRepository
}

func NewAddSourceHandler(notes application.NoteRepository) *AddSourceHandler {
	return &AddSourceHandler{notes: notes}
}

// Handle, kaynağı ekler ve notun güncel hâlini döner.
func (h *AddSourceHandler) Handle(
	ctx context.Context, req *AddSourceRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	s, err := domain.ValidateSource(req.URL, req.Label)
	if err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	if _, err := h.notes.AddSource(ctx, userID, req.ID, s); err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	// NOTUN TAMAMI dönüyor: istemci listeyi yeniden çiziyor ve kimliği
	// sunucudan geliyor.
	n, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	return ptr(application.ToNoteResponse(n)), nil
}

// RemoveSourceRequest, kaynak silme isteği.
type RemoveSourceRequest struct {
	ID       string `uri:"id"`
	SourceID string `uri:"sourceId"`
}

// RemoveSourceHandler, kaynağı listeden çıkarır.
//
// ONAY YOK: giden şey bir adres, yazılmış bir metin değil. Kullanıcı
// yanlışlıkla silerse yeniden yapıştırıyor. Onay penceresi gövdedeki
// AÇIKLAMA silmede var — orada kaybolan şey ipliğin tamamı.
type RemoveSourceHandler struct {
	notes application.NoteRepository
}

func NewRemoveSourceHandler(notes application.NoteRepository) *RemoveSourceHandler {
	return &RemoveSourceHandler{notes: notes}
}

// Handle, kaynağı siler ve notun güncel hâlini döner.
func (h *RemoveSourceHandler) Handle(
	ctx context.Context, req *RemoveSourceRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.notes.RemoveSource(ctx, userID, req.ID, req.SourceID); err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	n, err := h.notes.FindByID(ctx, userID, req.ID)
	if err != nil {
		return nil, err
	}
	return ptr(application.ToNoteResponse(n)), nil
}
