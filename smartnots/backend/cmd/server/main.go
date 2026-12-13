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
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"smartnots/modules/identity"
	"smartnots/modules/notes"
	"smartnots/pkg/config"
	"smartnots/pkg/httpserver"
	"smartnots/pkg/logger"
	"smartnots/pkg/mongodb"
)

// connectTimeout, açılışta veritabanına bağlanmak için beklenen süre. Sınır
// olmazsa yanlış bir adres verildiğinde uygulama sessizce askıda kalır.
const connectTimeout = 10 * time.Second

// rebuildTimeout, arama satırlarını baştan üretmek için verilen süre.
//
// Açılış süresinden AYRI ve çok daha uzun: komut bütün notları tarıyor.
// Sınırsız bırakılmadı — veritabanı yanıt vermezse komut sessizce askıda
// kalırdı.
const rebuildTimeout = 30 * time.Minute

// rebuildSearch, "sunucuyu açma, arama satırlarını baştan üret ve çık".
//
// AYRI BİR BİNARY DEĞİL, aynı binary'ye bir bayrak: ADR-0028 arka ucun
// TEK çalıştırılabilir dosya olmasını söylüyor. Ayrıca düz metni üreten
// kod (PlainText, AnnotationSearchText) böylece tek yerde kalıyor —
// ayrı bir betik onu yeniden yazmak zorunda kalırdı ve iki uygulama
// zamanla ayrı düşerdi.
//
// Çalıştırma:  docker compose run --rm api -rebuild-search
var rebuildSearch = flag.Bool("rebuild-search", false,
	"arama satırlarını bütün notlardan baştan üret ve çık")

func main() {
	// Bayraklar HER ŞEYDEN ÖNCE: ayarlar okunmadan hangi işi yapacağımız
	// belli olmalı. Docker'da hiç bayrak verilmiyor ve varsayılan hâl
	// normal sunucu.
	flag.Parse()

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

	// --- 4. HTTP sunucusu ---
	//
	// Rota tablosu burada DEĞİL: her modülün kendi api/ katmanında
	// (ADR-0007). Burada yalnız kabuk kuruluyor.
	srv := httpserver.New(httpserver.Options{
		Log:     lg,
		Version: cfg.App.Version,
		Ready: func(c fiber.Ctx) error {
			return store.Ping(c.Context())
		},
	})

	// --- 5. Koruma tablosu ---
	//
	// SIRA KRİTİK: koruma, rotalar kaydedilmeden ÖNCE kuruluyor. Fiber
	// middleware'leri kayıt sırasına göre çalıştırıyor; tablo modülden sonra
	// kurulsaydı rota handler'ı önce koşar ve koruma hiç devreye girmezdi.
	// Uç o zaman SESSİZCE korumasız kalırdı.
	//
	// Tablo bilinçli olarak main.go'da: yeni bir korunan önek eklenince
	// korumanın da aynı yerde görünmesi gerekiyor. Modülün kendi içinde
	// kalsaydı, ikinci modül eklendiğinde korumasız bir önek sessizce
	// açılabilirdi (design → karar 1).
	//
	// Sıra ayrıca ADR-0027 kural 4: önce kimlik doğrulama, sonra sahiplik
	// kontrolü. Sahiplik kontrolü kullanıcıyı context'ten okuyor, oraya
	// koyan da bu middleware.
	//
	// Sağlık uçları /api/v1 grubunun DIŞINDA olduğu için kapsam dışı
	// (ADR-0016).
	//
	// requireSession önce BOŞ: modül henüz kurulmadı. Aşağıda doldurulup
	// kapanış (closure) üzerinden okunuyor. Modül kurulumu hata dönerse
	// uygulama zaten açılmıyor, dolayısıyla boş hâliyle hiç çağrılmıyor.
	apiGroup := srv.API()
	var requireSession fiber.Handler

	apiGroup.Use(func(c fiber.Ctx) error {
		// /api/v1/auth serbest: giriş yapmak için giriş yapmış olmak
		// gerekmiyor. refresh ve logout da burada, çünkü ikisi de erişim
		// jetonunun süresi dolmuşken çalışmak zorunda.
		if strings.HasPrefix(c.Path(), httpserver.APIBasePath+"/auth") {
			return c.Next()
		}
		if requireSession == nil {
			// Buraya düşmek bir kurulum hatası demek. Açık dönmektense
			// isteği reddediyoruz.
			return fiber.ErrServiceUnavailable
		}
		return requireSession(c)
	})

	// --- 6. Modüller ---
	//
	// Modüle yalnız veritabanı, router ve ayarlar veriliyor; handler'ları
	// modülün kendi module.go dosyası kuruyor (ADR-0026).
	//
	// Modül kurulumu INDEX'LERDEN ÖNCE: hangi index'lerin kurulacağını
	// modüller söylüyor ve listeyi bu adım üretiyor.

	identityModule, err := identity.New(identity.Options{
		DB:     store.DB(),
		Router: apiGroup,

		RequestTimeout: cfg.Server.RequestTimeout,

		AccessTokenTTL:          cfg.Auth.AccessTokenTTL,
		RefreshTokenTTL:         cfg.Auth.RefreshTokenTTL,
		VerificationCodeTTL:     cfg.Auth.VerificationCodeTTL,
		VerificationMaxAttempts: cfg.Auth.VerificationMaxAttempts,
		VerificationMode:        cfg.Auth.VerificationMode,
		DevCode:                 cfg.Auth.DevCode,

		// Posta ayarları. Kullanıcı adı ve şifre SIR: ortam
		// değişkeninden geliyor ve log'a hiç girmiyor (ADR-0037).
		SMTPHost:     cfg.Auth.SMTPHost,
		SMTPPort:     cfg.Auth.SMTPPort,
		SMTPFrom:     cfg.Auth.SMTPFrom,
		SMTPUsername: cfg.Secrets.SMTPUsername,
		SMTPPassword: cfg.Secrets.SMTPPassword,
		CookieSecure: cfg.Auth.CookieSecure,
		BcryptCost:   cfg.Auth.BcryptCost,

		// SIR — log'a YAZILMIYOR (ADR-0027 kural 22).
		JWTSecret: cfg.Secrets.JWTSecret,
	})
	if err != nil {
		lg.Error("identity-modulu-kurulamadi", zap.Error(err))
		return err
	}
	// Koruma tablosu artık gerçek kontrolü çağırabiliyor.
	requireSession = identityModule.RequireSession

	lg.Info("identity-modulu-kuruldu",
		zap.String("verificationMode", cfg.Auth.VerificationMode))

	// notes modülü: konu ağacı, not, açıklama, etiket ve paylaşım bu
	// modülde yaşayacak (ADR-0004). Bu fazda yalnız konu ağacı var.
	//
	// Modül identity'den SONRA kuruluyor ama sıra burada kritik değil:
	// ikisi birbirinin rotasını ya da handler'ını kullanmıyor. Tek bağ
	// kullanıcı kimliğinin context'te taşınması ve onu koruma tablosu
	// hallediyor (pkg/authctx).
	notesModule, err := notes.New(notes.Options{
		DB:     store.DB(),
		Router: apiGroup,

		RequestTimeout: cfg.Server.RequestTimeout,

		// Resim deposu (ADR-0033). Kök BOŞ olabilir: uygulama yine
		// açılıyor ve yalnız yükleme ucu hata veriyor.
		FilesRoot:     cfg.Files.Root,
		FilesMaxBytes: cfg.Files.MaxBytes,
	})
	if err != nil {
		lg.Error("notes-modulu-kurulamadi", zap.Error(err))
		return err
	}

	lg.Info("notes-modulu-kuruldu")

	// Geliştirme modu üretime kaçarsa uygulama zaten AÇILMIYOR: engel
	// pkg/config doğrulamasında (ADR-0030). Buradaki uyarı, geliştirmede de
	// durumun görünür olması için.
	if cfg.Auth.VerificationMode == identity.VerificationModeDev {
		lg.Warn("dogrulama-gelistirme-modunda",
			zap.String("uyari",
				"dogrulama kodu e-posta yerine yanitta donuyor; "+
					"uretimde bu mod uygulamayi actirmaz"))
	}

	// --- 7. Index'ler ---
	//
	// MongoDB'de şema yok; index'ler PostgreSQL'deki migration'ın
	// karşılığı. Onlar kurulmadan istek kabul edilmez (ADR-0016).
	// Her modül kendi index'lerini bildiriyor; liste burada birleşiyor.
	// Yeni bir modül eklendiğinde index'lerinin de bu listeye girmesi
	// gerekiyor — yoksa koleksiyonu index'siz açılır ve tekil kısıtları
	// sessizce çalışmaz.
	indexSets := append(identityModule.Indexes, notesModule.Indexes...)

	count, err := mongodb.EnsureIndexes(
		connectCtx, store.DB(), indexSets)
	if err != nil {
		lg.Error("indexler-kurulamadi", zap.Error(err))
		return err
	}
	lg.Info("indexler-kuruldu", zap.Int("count", count))

	// --- 7b. Bakım yolu ---
	//
	// INDEX'LERDEN SONRA, sunucudan ÖNCE: satırlar index'siz bir
	// koleksiyona yazılsaydı arama onları bulamazdı. Sunucu hiç
	// açılmıyor — bu komut istek kabul etmek için değil.
	if *rebuildSearch {
		rebuildCtx, cancel := context.WithTimeout(
			context.Background(), rebuildTimeout)
		defer cancel()

		lg.Info("arama-satirlari-yeniden-kuruluyor")

		written, err := notesModule.RebuildSearch(rebuildCtx)
		if err != nil {
			lg.Error("arama-satirlari-kurulamadi", zap.Error(err))
			return err
		}

		lg.Info("arama-satirlari-kuruldu", zap.Int("rows", written))
		return nil
	}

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

	// --- 8. Sinyal bekle ---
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

	// --- 9. Sıralı kapanış ---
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
