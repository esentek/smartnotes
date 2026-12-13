// ROL:     INBOUND PORT
//          Not açan use case. Kayıt yazdığı için command/ altında
//          (ADR-0008).
// KALIP:   Command (GoF, davranışsal)

package command

import (
	"context"
	"strings"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
)

// CreateNoteRequest, not açma isteği.
//
// Kullanıcı kimliği ALANI YOK: kimlik context'ten okunuyor (ADR-0027
// kural 4).
//
// Gövde alanı da YOK. Not boş gövdeyle açılıyor; kullanıcı makaleyi not
// sayfasında yapıştırıyor (01-kullanici-akislari → 3, 4). Pencere ne kadar
// az şey sorarsa kullanıcı o kadar çabuk not açıyor.
type CreateNoteRequest struct {
	TopicID   string `json:"topicId"`
	Title     string `json:"title"`
	SourceURL string `json:"sourceUrl"`

	// Status, notun açılış okuma statüsü.
	//
	// BOŞ GELEBİLİR ve boşsa Okunacaklar sayılıyor. Eski istemci bu
	// alanı hiç göndermiyor ve göndermeyen her istek eskisi gibi
	// çalışmaya devam ediyor — göç gerekmiyor.
	//
	// Önce bu alan HİÇ YOKTU ve statü sunucuda sabitti. Gerekçesi
	// "istemciden gelseydi bir istemci hatası notu tanımsız bir
	// statüye düşürebilirdi" idi. O tehlike doğrulamayla kapanıyor:
	// gelen değer dört sabit değere karşı sınanıyor ve tanınmayan
	// değer REDDEDİLİYOR, sessizce düzeltilmiyor.
	//
	// Değişmesinin sebebi kullanılış: kullanıcıların bir kısmı notu
	// "okunmayacak" olarak açıyor ve her seferinde açıp statüsünü
	// değiştirmek zorunda kalıyordu.
	Status string `json:"status"`
}

// CreateNoteHandler, yeni not açar.
//
// İKİ depo alıyor: notu yazmak için not deposu, konu başlığının var olduğunu
// ve bu kullanıcıya ait olduğunu doğrulamak için konu başlığı deposu.
type CreateNoteHandler struct {
	notes  application.NoteRepository
	topics application.TopicRepository
}

func NewCreateNoteHandler(
	notes application.NoteRepository,
	topics application.TopicRepository,
) *CreateNoteHandler {
	return &CreateNoteHandler{notes: notes, topics: topics}
}

// Handle, notu açar.
//
// Sıra önemli:
//
//  1. kimlik         — yoksa hiçbir şey okumuyoruz
//  2. biçim          — veritabanına gitmeden reddediyoruz
//  3. konu başlığı   — varlığı VE sahipliği birlikte kontrol ediliyor
//  4. yazma
//
// Yeni not BOŞ gövdeyle başlıyor ve gövde istemciden gelmiyor.
//
// STATÜ ARTIK İSTEKTEN GELEBİLİYOR. Önce sunucuda sabitti; gerekçesi
// "istemci hatası notu tanımsız bir statüye düşürebilir" idi ve o
// tehlike doğrulamayla kapanıyor. Boş gelirse Okunacaklar.
func (h *CreateNoteHandler) Handle(
	ctx context.Context, req *CreateNoteRequest,
) (*application.NoteResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	if req.TopicID == "" {
		return nil, application.ErrTopicRequired()
	}

	title, err := domain.ValidateTitle(req.Title)
	if err != nil {
		return nil, application.FromNoteDomainError(err)
	}

	// Not açılırken TEK kaynak veriliyor ve listenin ilk öğesi
	// oluyor. İstek hâlâ `sourceUrl` taşıyor: not açma penceresinde
	// tek bir alan var ve orada liste yönetmek, en sık yapılan işi
	// ağırlaştırırdı. Gerisi kaynaklar bölümünden ekleniyor.
	var sources []domain.Source

	if strings.TrimSpace(req.SourceURL) != "" {
		s, err := domain.ValidateSource(req.SourceURL, "")
		if err != nil {
			return nil, application.FromNoteDomainError(err)
		}
		sources = []domain.Source{s}
	}

	// STATÜ DOĞRULANIYOR, olduğu gibi alınmıyor. Boşsa varsayılan
	// kullanılıyor; dolu ve tanınmıyorsa istek REDDEDİLİYOR —
	// düzeltilmiyor, çünkü sessizce başka bir statüye yazmak
	// kullanıcının istemediği yere not koymak olurdu.
	status := domain.StatusToRead
	if strings.TrimSpace(req.Status) != "" {
		candidate := domain.ReadingStatus(req.Status)
		if err := domain.ValidateStatus(candidate); err != nil {
			return nil, application.FromNoteDomainError(err)
		}
		status = candidate
	}

	if err := h.requireTopic(ctx, userID, req.TopicID); err != nil {
		return nil, err
	}

	note := domain.Note{
		UserID:  userID,
		TopicID: req.TopicID,
		Title:   title,
		Sources: sources,
		Body:    domain.EmptyDocument(),
		Status:  status,
	}

	id, err := h.notes.Create(ctx, note)
	if err != nil {
		return nil, err
	}

	note.ID = id
	return ptr(application.ToNoteResponse(note)), nil
}

// requireTopic, konu başlığının var olduğunu ve bu kullanıcıya ait
// olduğunu doğrular.
//
// Başka hesabın başlığı da buraya düşüyor: depo sahiplikle birlikte
// sorguluyor, dolayısıyla başkasının başlığı "yok" görünüyor. Yanıt o
// başlığın var olup olmadığını söylemiyor (ADR-0012).
func (h *CreateNoteHandler) requireTopic(
	ctx context.Context, userID, topicID string,
) error {
	if _, err := h.topics.FindByID(ctx, userID, topicID); err != nil {
		if apperr.IsNotFound(err) {
			return application.ErrParentNotFound()
		}
		return err
	}
	return nil
}

// ptr, değeri işaretçiye çevirir. Serve yanıt olarak işaretçi bekliyor.
func ptr(r application.NoteResponse) *application.NoteResponse { return &r }
