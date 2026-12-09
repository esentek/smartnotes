// ROL:     COMPOSITION
//          notes modülünün composition root'u. Dışa açık TEK dosya:
//          main.go modülün internal/ ağacını Go'nun internal kuralı
//          yüzünden zaten import edemiyor (ADR-0004, ADR-0026).
// KALIP:   -

package notes

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"smartnots/modules/notes/internal/api"
	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/application/query"
	"smartnots/modules/notes/internal/infrastructure"
	"smartnots/pkg/mongodb"
)

// Options, modülün kurulumu için gereken her şey.
//
// main.go bunu dolduruyor ve modüle YALNIZ veritabanı, router ve ayarları
// veriyor; handler'ları modül kendisi kuruyor (ADR-0026).
type Options struct {
	DB     *mongo.Database
	Router fiber.Router

	RequestTimeout time.Duration
}

// Module, kurulmuş modül.
type Module struct {
	// Indexes, main.go'nun açılışta kuracağı index'ler. Modül onları
	// KENDİSİ kurmuyor: index kurulumu bütün modüller için tek yerde
	// koşuyor ve bitmeden istek kabul edilmiyor (ADR-0016).
	Indexes []mongodb.IndexSet
}

// New, modülü kurar ve rotalarını kaydeder.
//
// identity'nin aksine hata dönecek bir kurulum adımı yok: bu modülün
// hiçbir parçası yapılandırmadan gelen bir sırra ya da aralık kontrolü
// gerektiren bir sayıya dayanmıyor. İmza yine de hata döndürüyor, çünkü
// sonraki fazlar (not, açıklama, paylaşım) buraya böyle bir adım
// ekleyebilir ve o gün main.go'nun çağrı biçimi değişmesin.
func New(opts Options) (*Module, error) {
	topics := infrastructure.NewTopicRepository(opts.DB)
	noteCounts := infrastructure.NewNoteCounter(opts.DB)
	notes := infrastructure.NewNoteRepository(opts.DB)

	handlers := api.Handlers{
		Commands: api.Commands{
			CreateTopic: command.NewCreateTopicHandler(topics),
			RenameTopic: command.NewRenameTopicHandler(topics),
			MoveTopic:   command.NewMoveTopicHandler(topics),
			// Silme İKİ depo alıyor: koşul alt başlıklara ve notlara
			// birlikte bakıyor (design → karar 8).
			DeleteTopic: command.NewDeleteTopicHandler(topics, noteCounts),

			// Not açma ve taşıma İKİ depo alıyor: notu yazmak için not
			// deposu, hedef başlığın varlığını ve sahipliğini doğrulamak
			// için başlık deposu.
			CreateNote:    command.NewCreateNoteHandler(notes, topics),
			RenameNote:    command.NewRenameNoteHandler(notes),
			UpdateBody:    command.NewUpdateBodyHandler(notes),
			UpdateSource:  command.NewUpdateSourceHandler(notes),
			SetNoteStatus: command.NewSetNoteStatusHandler(notes),
			MoveNote:      command.NewMoveNoteHandler(notes, topics),
			DeleteNote:    command.NewDeleteNoteHandler(notes),
		},
		Queries: api.Queries{
			ListTopics: query.NewListTopicsHandler(topics),
			GetSubtree: query.NewGetSubtreeHandler(topics),
			// Statü listesi DEPO ALMIYOR: dört ad sabit ve kodda duruyor.
			ListReadingStatuses: query.NewListReadingStatusesHandler(),

			ListNotes:  query.NewListNotesHandler(notes, topics),
			GetNote:    query.NewGetNoteHandler(notes),
			CountNotes: query.NewCountNotesHandler(notes),
		},
	}

	api.Register(opts.Router, api.Options{
		Handlers:       handlers,
		RequestTimeout: opts.RequestTimeout,
	})

	return &Module{
		Indexes: []mongodb.IndexSet{
			infrastructure.TopicIndexes(),
			infrastructure.NoteIndexes(),
		},
	}, nil
}
