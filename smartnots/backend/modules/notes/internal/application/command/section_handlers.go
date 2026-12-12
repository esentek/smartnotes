// ROL:     INBOUND PORT
//          Bölümü adlandıran, gövdesini yazan, sırasını değiştiren ve
//          silen use case'ler. Dördü de kayıt değiştirdiği için
//          command/ altında (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// Ad, gövde, sıra ve silme AYRI uçlar — not tarafındaki tercihin aynısı
// (ADR-0022, "uç başına tek iş"). Tek bir "güncelle" ucu her istekte
// hangi alanın değiştiğini çözmek zorunda kalır ve dört ayrı kural
// kümesi tek yere girerdi.
//
// DÖRDÜ DE TEK DOSYADA, çünkü hepsi aynı kaydın tek bir alanına
// dokunuyor ve ortak bir ön adımı var: bölümü okuyup sahipliğini
// doğrulamak. Ayrı dosyalara bölünseydi o adım dört kere tekrarlanırdı.
// `source_handlers.go` da aynı gerekçeyle birlikte duruyor.

// --- Ad ---

// RenameSectionRequest, bölüm adı değiştirme isteği.
type RenameSectionRequest struct {
	NoteID string `uri:"id"`
	ID     string `uri:"sectionId"`
	Title  string `json:"title"`
}

// RenameSectionHandler, bölümün adını değiştirir.
type RenameSectionHandler struct {
	sections application.SectionRepository
}

func NewRenameSectionHandler(
	sections application.SectionRepository,
) *RenameSectionHandler {
	return &RenameSectionHandler{sections: sections}
}

// Handle, adı değiştirir.
//
// Bölüm önce OKUNUYOR: okuma sahipliği de kontrol ediyor ve var olmayan
// bir bölüm için net bir cevap veriyor. Doğrudan güncelleme yapılsaydı
// "bölüm yok" ile "yazma başarısız" ayırt edilemezdi.
func (h *RenameSectionHandler) Handle(
	ctx context.Context, req *RenameSectionRequest,
) (*application.SectionResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	title, err := domain.ValidateSectionTitle(req.Title)
	if err != nil {
		return nil, application.FromSectionDomainError(err)
	}

	current, err := h.sections.FindByID(ctx, userID, req.NoteID, req.ID)
	if err != nil {
		return nil, err
	}

	if err := h.sections.UpdateTitle(
		ctx, userID, req.NoteID, req.ID, title); err != nil {
		return nil, err
	}

	current.Title = title
	return sectionPtr(application.ToSectionResponse(current)), nil
}

// --- Gövde ---

// UpdateSectionBodyRequest, bölüm gövdesi yazma isteği.
//
// `RemovedAnnotationIDs` istemciden geliyor: gövdeden işareti kalkan
// açıklamaları o biliyor, çünkü işareti kaldıran taraf o. Sunucu iki
// gövdeyi karşılaştırarak da bulabilirdi ama o eski gövdeyi okumak ve
// işaretleri taramak demekti — oto-kayıt saniyede bir çalışıyor.
type UpdateSectionBodyRequest struct {
	NoteID               string          `uri:"id"`
	ID                   string          `uri:"sectionId"`
	Body                 domain.Document `json:"body"`
	RemovedAnnotationIDs []string        `json:"removedAnnotationIds"`
}

// UpdateSectionBodyHandler, bölümün gövdesini yazar.
type UpdateSectionBodyHandler struct {
	sections application.SectionRepository
}

func NewUpdateSectionBodyHandler(
	sections application.SectionRepository,
) *UpdateSectionBodyHandler {
	return &UpdateSectionBodyHandler{sections: sections}
}

// Handle, gövdeyi yazar.
//
// Gövde NOTUN gövdesiyle aynı doğrulamadan geçiyor: beyaz liste tek
// yerde (ADR-0032, ADR-0036 madde 5). Tanınmayan düğüm atılıyor, hata
// dönmüyor — kullanıcının yazdığı kaybolmuyor.
func (h *UpdateSectionBodyHandler) Handle(
	ctx context.Context, req *UpdateSectionBodyRequest,
) (*application.SectionResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	temiz, err := domain.ValidateSectionBody(req.Body)
	if err != nil {
		return nil, application.FromSectionDomainError(err)
	}

	// ÖN OKUMA YOK. Ad değiştirmede bölüm önce okunuyor, çünkü yanıt
	// için gereken diğer alanlar oradan geliyor. Burada gerekmiyor:
	// `UpdateBody` eşleşme bulamazsa ErrSectionNotFound döndürüyor,
	// yani sahiplik kontrolü yazmanın kendisinde.
	if err := h.sections.UpdateBody(
		ctx, userID, req.NoteID, req.ID, temiz, req.RemovedAnnotationIDs,
	); err != nil {
		return nil, err
	}

	// YANIT GERİ OKUNUYOR, elde kurulmuyor: `$pull` hangi açıklamaları
	// düşürdüğünü yalnız veritabanı biliyor. Elde hesaplanırsa istemci
	// silinmiş bir ipliği hâlâ görebilirdi.
	saved, err := h.sections.FindByID(ctx, userID, req.NoteID, req.ID)
	if err != nil {
		return nil, err
	}
	return sectionPtr(application.ToSectionResponse(saved)), nil
}

// --- Sıra ---

// ReorderSectionRequest, bölüm taşıma isteği.
//
// `Order` SIFIR TABANLI hedef konum. Görünen numara (1., 2.) istemcide
// sıradan hesaplanıyor; buraya o hesaplanmış numara gönderilseydi iki
// taraf aynı dönüşümü iki kere yapardı ve biri kayarsa sessizce yanlış
// bölüm taşınırdı.
type ReorderSectionRequest struct {
	NoteID string `uri:"id"`
	ID     string `uri:"sectionId"`
	Order  int    `json:"order"`
}

// ReorderSectionHandler, bölümü yeni bir sıraya taşır.
type ReorderSectionHandler struct {
	sections application.SectionRepository
}

func NewReorderSectionHandler(
	sections application.SectionRepository,
) *ReorderSectionHandler {
	return &ReorderSectionHandler{sections: sections}
}

// Handle, bölümü taşır.
//
// ARALIK KONTROLÜ DEPODA, burada değil: hedefin geçerliliği nottaki
// bölüm sayısına bağlı ve onu depo zaten sayıyor. Burada da sayılsaydı
// iki tur atılır ve ikisi arasında sayı değişebilirdi.
//
// Taşıma gövdeye ve açıklamalara DOKUNMUYOR.
func (h *ReorderSectionHandler) Handle(
	ctx context.Context, req *ReorderSectionRequest,
) (*application.SectionListResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.sections.Reorder(
		ctx, userID, req.NoteID, req.ID, req.Order); err != nil {
		return nil, err
	}

	// BÜTÜN LİSTE DÖNÜYOR, tek bölüm değil: taşıma aradaki bütün
	// bölümlerin sırasını değiştiriyor ve istemci tek kaydı alsa
	// diğerlerinin sırasını eski bilirdi. Liste gövdesiz olduğu için
	// ucuz (10 design → karar 4).
	liste, err := h.sections.ListByNote(ctx, userID, req.NoteID)
	if err != nil {
		return nil, err
	}
	return application.ToSectionListResponse(liste), nil
}

// --- Silme ---

// DeleteSectionRequest, bölüm silme isteği.
type DeleteSectionRequest struct {
	NoteID string `uri:"id"`
	ID     string `uri:"sectionId"`
}

// DeleteSectionHandler, bölümü siler.
type DeleteSectionHandler struct {
	sections application.SectionRepository
}

func NewDeleteSectionHandler(
	sections application.SectionRepository,
) *DeleteSectionHandler {
	return &DeleteSectionHandler{sections: sections}
}

// Handle, bölümü siler.
//
// İÇİ DOLUYKEN DE SİLİYOR (ADR-0036, 10 design → karar 6). Konu
// başlığının "yalnız içi boşken silinir" kuralı buraya TAŞINMIYOR: o
// kural altındaki başka kayıtları koruyor, bölümün altında başka kayıt
// yok — yalnız kendi metni.
//
// ONAY SUNUCUDA SORULMUYOR: ne gittiğini saymak ve onay istemek
// arayüzün işi (`note-sections` spec'i). Sunucu onay beklerse istemci
// iki tur atmak zorunda kalırdı.
// Yanıt tipi dolu ama DEĞER nil: rota 204 döndürüyor, yani gövde
// yazılmıyor. `DeleteNoteHandler` da aynı kalıpta — Serve[I,O] bir çıkış
// tipi istiyor, 204'ün gövdesi olmadığı için değeri boş kalıyor.
func (h *DeleteSectionHandler) Handle(
	ctx context.Context, req *DeleteSectionRequest,
) (*application.SectionResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	if err := h.sections.Delete(
		ctx, userID, req.NoteID, req.ID); err != nil {
		return nil, err
	}

	// REFERANSLAR SÖKÜLÜYOR (ADR-0036).
	//
	// Bu bölüme bağlanan metinler hedefsiz kalıyor. İlk çözüm onları
	// ÇİZİMDE düz metne düşürmekti: işaret belgede duruyor, kullanıcı
	// altı çizili bir metin görüyor, tıklıyor ve hiçbir şey olmuyordu
	// — neden çalışmadığını da bilmiyordu.
	//
	// Doğrusu işareti SÖKMEK. Metne dokunulmuyor: kullanıcının yazdığı
	// cümle yerinde kalıyor, yalnız tıklanabilirliği gidiyor.
	//
	// SİLMEDEN SONRA, önce değil: önce sökülseydi ve silme başarısız
	// olsaydı duran bir bölümün bağları kopmuş olurdu — görünür kayıp.
	// Bu sırada ise bölüm gitti, temizlik yarıda kalsa bile kalan
	// işaretler çizimde düz metne düşüyor.
	if err := h.sections.StripRefs(
		ctx, userID, req.NoteID, req.ID); err != nil {
		return nil, err
	}
	return nil, nil
}
