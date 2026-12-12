// ROL:     INBOUND PORT
//          Notu silen use case.
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
)

// DeleteNoteRequest, silme isteği.
type DeleteNoteRequest struct {
	ID string `uri:"id"`
}

// DeleteNoteHandler, notu ve bölümlerini siler.
//
// Konu başlığı silmenin aksine KOŞUL YOK: not içi doluyken de siliniyor.
//
// Açıklamalar için ayrı silme YOK: notun dokümanının içinde yaşıyorlar,
// tek `deleteOne` hepsini götürüyor (ADR-0011). BÖLÜMLER İÇİN VAR,
// çünkü onlar ayrı koleksiyonda (ADR-0036, 10 design → karar 1).
//
// İKİ DEPO ALIYOR ve bu bir tercih değil zorunluluk: iki koleksiyona
// dokunan bir iş ve bu projede transaction yok (ADR-0010). Sırayı
// `Handle` anlatıyor.
//
// Onay istemci tarafında soruluyor: geri alınamaz bir iş ve çöp kutusu
// yok.
type DeleteNoteHandler struct {
	notes    application.NoteRepository
	sections application.SectionRepository
}

func NewDeleteNoteHandler(
	notes application.NoteRepository,
	sections application.SectionRepository,
) *DeleteNoteHandler {
	return &DeleteNoteHandler{notes: notes, sections: sections}
}

// Handle, notu ve bölümlerini siler.
//
// SIRA: ÖNCE NOT, SONRA BÖLÜMLER (10 design → karar 3).
//
// Transaction yok, yani ikinci silme yarıda kalabilir. Sıra hangi
// hatanın GÖRÜNÜR olduğunu belirliyor:
//
//	once bolumler, sonra not  -> not silme basarisiz olursa kullanici
//	                             notu aciyor, BOLUMLERI YOK. Gorunur
//	                             veri kaybi.
//	once not, sonra bolumler  -> bolum silme basarisiz olursa olu notun
//	                             bolumleri yetim kaliyor. Kimse olu bir
//	                             notun bolumlerini sormuyor.
//
// ADR-0011 paylaşım için TERS sırayı seçti, çünkü yetim paylaşım
// alıcının listesinde görünüyordu. Ölçüt aynı, cevabı farklı.
//
// BÖLÜM SİLME HATASI YUKARI ÇIKIYOR, yutulmuyor: not gitti ama
// temizlik tamamlanmadı ve kullanıcı bunu bilmeli. Notun silinmiş
// olması değişmiyor — istek yeniden denenirse bölümler de gider.
//
// Yanıt YOK: 204 dönüyor ve gövdesi boş.
func (h *DeleteNoteHandler) Handle(
	ctx context.Context, req *DeleteNoteRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.notes.Delete(ctx, userID, req.ID); err != nil {
		return nil, err
	}

	if err := h.sections.DeleteByNote(ctx, userID, req.ID); err != nil {
		return nil, err
	}
	return nil, nil
}
