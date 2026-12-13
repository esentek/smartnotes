// ROL:     DRIVING ADAPTER
//          Fiber uygulamasını kurar: merkezi hata yakalayıcı, panik koruması
//          ve API grubu. Rota tablosu burada DEĞİL — her modülün api/
//          katmanında (ADR-0007, ADR-0016).
// KALIP:   Facade (GoF, yapısal)

package httpserver

import (
	"errors"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"go.uber.org/zap"
)

// APIBasePath, sürümlenen istemci sözleşmesinin kökü (ADR-0022).
//
// Sağlık uçları bu grubun DIŞINDA: onlar sözleşmenin sürümlenen parçası değil
// (ADR-0016).
const APIBasePath = "/api/v1"

// Options, sunucunun kurulum ayarları.
type Options struct {
	Log     *zap.Logger
	Version string

	// Ready, /health/ready ucunun çağırdığı kontrol. nil ise uç yalnız
	// sürecin ayakta olduğunu bildirir — bu durumda hazırlık kontrolü
	// anlamsız olacağından main.go her zaman bir kontrol verir.
	Ready ReadyCheck
}

// Server, çalışan HTTP sunucusu.
type Server struct {
	app *fiber.App
	log *zap.Logger
}

// New, Fiber uygulamasını kurar ve sağlık uçlarını bağlar.
func New(opts Options) *Server {
	s := &Server{log: opts.Log}

	s.app = fiber.New(fiber.Config{
		// ErrorHandler, Serve'ün geri döndürdüğü BEKLENMEYEN hataları
		// karşılar. Beklenen hatalar WriteError içinde yazıldığı için buraya
		// hiç gelmez; dolayısıyla buraya gelen her şey log'a yazılmayı hak
		// ediyor (ADR-0014).
		ErrorHandler: s.errorHandler,

		// Sunucu kendini tanıtmaz: sürüm ve çerçeve bilgisi saldırgana yardım
		// eder, kullanıcıya bir şey katmaz.
		ServerHeader: "",
	})

	// recover, panikleyen bir handler'ın süreci düşürmesini engeller. Panik
	// ErrorHandler'a hata olarak gelir, oradan log'a ve 500'e dönüşür
	// (ADR-0016).
	s.app.Use(recover.New())

	// Güvenlik başlıkları HER yanıta konuyor, yalnız /api/v1'e değil:
	// sağlık uçları da bu uygulamadan çıkıyor.
	s.app.Use(securityHeaders())

	registerHealth(s.app, opts.Version, opts.Ready)

	return s
}

// API, modüllerin rotalarını kaydedeceği sürümlenmiş grup.
func (s *Server) API() fiber.Router { return s.app.Group(APIBasePath) }

// Start, dinlemeye başlar. Bloklar; çağıran taraf goroutine içinde çalıştırır
// ve hatayı kanalla ana akışa taşır (ADR-0016).
func (s *Server) Start(addr string) error {
	if err := s.app.Listen(addr, fiber.ListenConfig{
		DisableStartupMessage: true,
	}); err != nil {
		return fmt.Errorf("http sunucusu dinlemeyi bırakti: %w", err)
	}
	return nil
}

// Shutdown, yeni istek almayı bırakır ve çalışan istekleri bitirmesi için
// timeout kadar bekler.
//
// Süre sınırı zorunlu: sınır olmazsa sonsuza kadar bekleyen bir istek süreci
// hiç kapatmaz ve Docker bir süre sonra zaten sert öldürür — o zaman graceful
// olmanın anlamı kalmaz (ADR-0016).
func (s *Server) Shutdown(timeout time.Duration) error {
	if err := s.app.ShutdownWithTimeout(timeout); err != nil {
		return fmt.Errorf("http sunucusu düzgün kapanmadı: %w", err)
	}
	return nil
}

// errorHandler, BEKLENMEYEN hataları karşılar: log'a yazar ve istemciye tek tip
// 500 döner.
//
// İç ayrıntı istemciye sızmaz: yığın izi, sorgu metni ve dosya yolu yanıta
// girmez (ADR-0027 kural 25).
func (s *Server) errorHandler(c fiber.Ctx, err error) error {
	// Fiber'ın kendi hataları (404 gibi) kendi kodlarıyla döner; onları 500
	// yapmak yanlış olurdu.
	var fe *fiber.Error
	if errors.As(err, &fe) {
		return c.Status(fe.Code).JSON(fiber.Map{
			"code":    "request.failed",
			"message": fe.Message,
		})
	}

	s.log.Error("beklenmeyen hata",
		zap.String("method", c.Method()),
		zap.String("path", c.Path()),
		zap.Error(err),
	)

	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		"code":    "internal.unexpected",
		"message": "beklenmeyen bir hata oluştu",
	})
}
