// ROL:     COMPOSITION
//          Uygulamanın composition root'u. Açılış sırasını kurar, modüllere
//          yalnız veritabanı ve router verir, kapanışı yönetir
//          (ADR-0016, ADR-0026).
//
//          Modüllerin internal/ paketlerini IMPORT EDEMEZ — Go'nun internal
//          kuralı engelliyor. Handler'ları her modülün module.go dosyası kurar.
// KALIP:   -

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"smartnots/pkg/config"
	"smartnots/pkg/httpserver"
	"smartnots/pkg/logger"
	"smartnots/pkg/mongodb"
)

// connectTimeout, açılışta veritabanına bağlanmak için beklenen süre. Sınır
// olmazsa yanlış bir adres verildiğinde uygulama sessizce askıda kalır.
const connectTimeout = 10 * time.Second

func main() {
	// Asıl iş run() içinde: defer'lerin çalışması için main'de os.Exit
	// çağrılmadan önce run'ın dönmesi gerekiyor.
	if err := run(); err != nil {
		// Log henüz kurulmamış olabilir; bu yüzden stderr'e düz yazı.
		fmt.Fprintf(os.Stderr, "uygulama açılamadı: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// --- 1. Yapılandırma ---
	//
	// Zorunlu bir ayar eksikse burada duruyoruz. Sessiz varsayılana düşmek
	// yasak: ilk sürümde eksik bağlantı dizgisi uygulamayı bellek deposuyla
	// açıyordu ve kullanıcının notları kapanışta kayboluyordu (ADR-0017).
	cfg, err := config.Load(config.Dir())
	if err != nil {
		return fmt.Errorf("ayarlar okunamadı: %w", err)
	}

	// --- 2. Log ---
	lg, err := logger.New(cfg.Log.Level, cfg.App.Version, cfg.Log.Development)
	if err != nil {
		return err
	}
	// lg.Sync() ÇAĞRILMIYOR. Zap'in yaygın deyimi bu olsa da burada yanlış:
	// stderr yuvası tamponsuz, yazma anında geçiyor, dolayısıyla boşaltılacak
	// bir şey yok. Buna karşılık çıktı bir boruya yönlendirilmişse
	// (`go run ./cmd/server | more`, konteyner log'u) Windows'ta Fsync
	// SÜRESİZ BLOKLUYOR — kapanış hiç tamamlanmazdı. Tamponlu bir yuva
	// eklenirse bu karar yeniden ele alınır.

	lg.Info("acilis-basladi", zap.String("httpAddr", cfg.Server.Addr))

	// --- 3. Veritabanı ---
	//
	// Bağlantı dizgisi log'a YAZILMAZ: şifre içeriyor (ADR-0027 kural 24).
	connectCtx, connectCancel := context.WithTimeout(
		context.Background(), connectTimeout)
	defer connectCancel()

	store, err := mongodb.Connect(connectCtx, cfg.Secrets.MongoURI, cfg.Database.Name)
	if err != nil {
		lg.Error("veritabanina baglanilamadi", zap.Error(err))
		return err
	}
	lg.Info("veritabani-baglandi",
		zap.String("database", cfg.Database.Name))

	// --- 4. Index'ler ---
	//
	// MongoDB'de şema yok; index'ler PostgreSQL'deki migration'ın karşılığı.
	// Onlar kurulmadan istek kabul edilmez (ADR-0016).
	//
	// Liste şimdilik BOŞ: modül yok, dolayısıyla index de yok. Her modül kendi
	// index'lerini kendi fazında getirecek. Sayının log'a yazılması bilinçli —
	// boş geçtiği görünür olsun.
	indexSets := []mongodb.IndexSet{}

	count, err := mongodb.EnsureIndexes(
		connectCtx, store.DB(), indexSets)
	if err != nil {
		lg.Error("indexler-kurulamadi", zap.Error(err))
		return err
	}
	lg.Info("indexler-kuruldu", zap.Int("count", count))

	// --- 5. Modüller ---
	//
	// Henüz modül yok. identity ve notes kendi fazlarında burada kurulacak ve
	// rotalarını srv.API() grubuna kaydedecek (ADR-0026).

	// --- 6. HTTP sunucusu ---
	srv := httpserver.New(httpserver.Options{
		Log:     lg,
		Version: cfg.App.Version,
		Ready: func(c fiber.Ctx) error {
			return store.Ping(c.Context())
		},
	})

	// Sunucu goroutine'de dinler; hatası ayrı kanaldan ana akışa taşınır.
	// Taşınmazsa açılış hatası (adres kullanımda, port izni yok) sessizce
	// kaybolur ve uygulama ayakta sanılır.
	serverErr := make(chan error, 1)
	go func() {
		if err := srv.Start(cfg.Server.Addr); err != nil {
			serverErr <- err
		}
	}()

	lg.Info("api-hazir", zap.String("addr", cfg.Server.Addr))

	// --- 7. Sinyal bekle ---
	signalCtx, stopSignals := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	select {
	case err := <-serverErr:
		lg.Error("http-sunucusu-coktu", zap.Error(err))
		// Sunucu çöktüyse veritabanını yine düzgün kapatıyoruz.
		closeStore(lg, store, cfg.Server.ShutdownTimeout)
		return err

	case <-signalCtx.Done():
		lg.Info("kapanis-basladi")
	}

	// --- 8. Sıralı kapanış ---
	//
	// SIRA DEĞİŞTİRİLEMEZ: önce HTTP, sonra veritabanı. Tersi olursa çalışan
	// bir istek veritabanı altından çekilmiş hâlde patlar (ADR-0016).
	var shutdownErr error

	if err := srv.Shutdown(cfg.Server.ShutdownTimeout); err != nil {
		// Süre dolduğunda da buraya düşüyoruz. Hata uygulamayı başarısız
		// saymaya yetiyor ama kapanışın geri kalanı yine yürüyor.
		lg.Warn("http-sunucusu-suresinde-kapanmadi",
			zap.Duration("timeout", cfg.Server.ShutdownTimeout),
			zap.Error(err))
		shutdownErr = err
	} else {
		lg.Info("http-sunucusu-kapandi")
	}

	closeStore(lg, store, cfg.Server.ShutdownTimeout)

	if shutdownErr != nil {
		return shutdownErr
	}
	lg.Info("kapanis-tamam")
	return nil
}

// closeStore, veritabanı bağlantısını kapatır.
//
// Kendi context'ini kuruyor: kapanışa gelindiğinde ana context çoktan iptal
// olmuş oluyor, ondan türetilen bir context anında süresi geçmiş sayılır ve
// Disconnect hiç çalışmaz.
func closeStore(lg *zap.Logger, store *mongodb.Store, timeout time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := store.Close(ctx); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			lg.Warn("veritabani-suresinde-kapanmadi",
				zap.Duration("timeout", timeout))
			return
		}
		lg.Error("veritabani-kapatilamadi", zap.Error(err))
		return
	}
	lg.Info("veritabani-kapandi")
}
