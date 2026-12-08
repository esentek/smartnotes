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
}

// Queries, yalnız okuyan use case'ler.
type Queries struct {
	ListTopics          *query.ListTopicsHandler
	GetSubtree          *query.GetSubtreeHandler
	ListReadingStatuses *query.ListReadingStatusesHandler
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

	// Dört statü /topics altında DEĞİL: konu başlığına bağlı bir kaynak değil,
	// uygulamanın sabiti. Konu başlığı kimliği gerektirmediği için ayrı kökte.
	r.Get("/reading-statuses",
		httpserver.Serve(q.ListReadingStatuses, fiber.StatusOK, t))
}
