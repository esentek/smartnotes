// ROL:     DRIVING ADAPTER
//          Modülün rota tablosu. Her uç pkg/httpserver.Serve ile bağlanıyor;
//          tekrar eden controller kodu yok (ADR-0007, ADR-0022).
// KALIP:   Adapter (GoF, yapısal)

package api

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/application/query"
	"smartnots/pkg/httpserver"
)

// Commands, durum değiştiren use case'ler.
type Commands struct {
	CreateTopic *command.CreateTopicHandler
	RenameTopic *command.RenameTopicHandler
	MoveTopic   *command.MoveTopicHandler
	DeleteTopic *command.DeleteTopicHandler

	CreateNote    *command.CreateNoteHandler
	RenameNote    *command.RenameNoteHandler
	UpdateBody    *command.UpdateBodyHandler
	UpdateSource  *command.UpdateSourceHandler
	SetNoteStatus *command.SetNoteStatusHandler
	MoveNote      *command.MoveNoteHandler
	DeleteNote    *command.DeleteNoteHandler
}

// Queries, yalnız okuyan use case'ler.
type Queries struct {
	ListTopics          *query.ListTopicsHandler
	GetSubtree          *query.GetSubtreeHandler
	ListReadingStatuses *query.ListReadingStatusesHandler

	ListNotes  *query.ListNotesHandler
	GetNote    *query.GetNoteHandler
	CountNotes *query.CountNotesHandler
}

// Handlers, modülün bütün use case'leri. module.go dolduruyor (ADR-0026).
type Handlers struct {
	Commands Commands
	Queries  Queries
}

// Options, rota tablosunun ihtiyaç duyduğu ayarlar.
type Options struct {
	Handlers       Handlers
	RequestTimeout time.Duration
}

// Register, modülün rotalarını verilen gruba kaydeder.
//
// Grup /api/v1 köküne bağlı (ADR-0022). Oturum KORUMASI burada DEĞİL,
// main.go'daki tabloda: yeni bir korunan önek eklenince korumanın da aynı
// yerde görünmesi için.
//
// Yeniden adlandırma ve taşıma AYRI uçlar. Tek bir PATCH /topics/:id
// ikisini de yapabilirdi, ama o zaman handler gelen alanlara bakıp hangi
// işi yapacağına karar ederdi ve iki farklı kural kümesi (ad tekilliği ·
// döngü + derinlik) tek yere girerdi. ADR-0022: uç başına tek iş.
//
// Kullanıcı kimliğini okuyan bir kabuk YOK: kimliği handler'ın kendisi
// context'ten alıyor, dolayısıyla Serve doğrudan kullanılıyor.
func Register(r fiber.Router, opts Options) {
	t := opts.RequestTimeout
	c := opts.Handlers.Commands
	q := opts.Handlers.Queries

	topics := r.Group("/topics")

	topics.Get("",
		httpserver.Serve(q.ListTopics, fiber.StatusOK, t))

	// 201: yeni bir kaynak doğuyor ve yanıt onun kimliğini taşıyor.
	topics.Post("",
		httpserver.Serve(c.CreateTopic, fiber.StatusCreated, t))

	// Alt ağaç ayrı bir uç, sorgu parametresi değil: "bu konu başlığı ve
	// altındakiler" ürünün ana kapsamı ve adreste görünmesi doğru.
	topics.Get("/:id/subtree",
		httpserver.Serve(q.GetSubtree, fiber.StatusOK, t))

	topics.Patch("/:id/name",
		httpserver.Serve(c.RenameTopic, fiber.StatusOK, t))

	topics.Patch("/:id/parent",
		httpserver.Serve(c.MoveTopic, fiber.StatusOK, t))

	// 204: silmenin döndürecek bir kaynağı yok.
	topics.Delete("/:id",
		httpserver.Serve(c.DeleteTopic, fiber.StatusNoContent, t))

	// Bir başlığın belirli statüdeki notları. /topics altında, çünkü soru
	// "bu başlığın notları" — kaynak başlığa bağlı. Statü sorgu
	// parametresinden geliyor: statü notun bir alanı, ayrı bir kaynak değil.
	topics.Get("/:id/notes",
		httpserver.Serve(q.ListNotes, fiber.StatusOK, t))

	notes := r.Group("/notes")

	// SIRA ÖNEMLİ: /notes/counts, /notes/:id'den ÖNCE kayıtlı. Fiber
	// rotaları kayıt sırasına göre eşliyor; sonra kaydedilseydi "counts"
	// bir not kimliği sanılır ve sayı ucu hiç çalışmazdı.
	notes.Get("/counts",
		httpserver.Serve(q.CountNotes, fiber.StatusOK, t))

	// 201: yeni bir kaynak doğuyor ve yanıt onun kimliğini taşıyor.
	notes.Post("",
		httpserver.Serve(c.CreateNote, fiber.StatusCreated, t))

	notes.Get("/:id",
		httpserver.Serve(q.GetNote, fiber.StatusOK, t))

	// Ad, gövde, statü ve başlık AYRI uçlar. Tek bir PATCH /notes/:id
	// dördünü de yapabilirdi ama o zaman handler her istekte hangi alanın
	// geldiğine bakıp karar verirdi ve dört ayrı kural kümesi tek yere
	// girerdi (ADR-0022: uç başına tek iş).
	notes.Patch("/:id/title",
		httpserver.Serve(c.RenameNote, fiber.StatusOK, t))

	notes.Patch("/:id/body",
		httpserver.Serve(c.UpdateBody, fiber.StatusOK, t))

	// Kaynak linki de AYRI uç: adın kuralı boş olamamak, linkin kuralı
	// şema listesi. İkisi tek PATCH içinde olsaydı handler hangi alanın
	// geldiğine bakıp hangi kuralı uygulayacağına karar ederdi.
	notes.Patch("/:id/source",
		httpserver.Serve(c.UpdateSource, fiber.StatusOK, t))

	notes.Patch("/:id/status",
		httpserver.Serve(c.SetNoteStatus, fiber.StatusOK, t))

	notes.Patch("/:id/topic",
		httpserver.Serve(c.MoveNote, fiber.StatusOK, t))

	// 204: silmenin döndürecek bir kaynağı yok.
	notes.Delete("/:id",
		httpserver.Serve(c.DeleteNote, fiber.StatusNoContent, t))

	// Dört statü /topics altında DEĞİL: konu başlığına bağlı bir kaynak değil,
	// uygulamanın sabiti. Konu başlığı kimliği gerektirmediği için ayrı kökte.
	r.Get("/reading-statuses",
		httpserver.Serve(q.ListReadingStatuses, fiber.StatusOK, t))
}
