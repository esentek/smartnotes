// ROL:     COMPOSITION
//          Yapılandırmayı config.yaml'dan ve ortam değişkenlerinden okuyan TEK
//          yer. Başka hiçbir paket ortam değişkeni okumaz
//          (ADR-0017, ADR-0029).
// KALIP:   -

// Bu dosya iki kaynağı tek bir struct'ta birleştiriyor:
//
//	config.yaml       davranış ayarları — sürüm kontrolünde yaşar
//	ortam değişkeni   sırlar + dosyadaki her ayarın ezilmesi
//
// main.go bunu bir kez çağırıyor; programın geri kalanı ayarlara hep dönen
// struct üzerinden erişiyor.

package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	// viper: ayar dosyasını okuyan, ortam değişkenlerini dinleyen ve ikisini
	// bir struct'a dolduran kütüphane (ADR-0029).
	"github.com/spf13/viper"
)

// ErrInvalid, yapılandırma hatalarının ortak kökü. Çağıran taraf
// errors.Is(err, config.ErrInvalid) ile ayırt edebilir.
var ErrInvalid = errors.New("yapılandırma geçersiz")

// Config, programın bütün ayarları.
//
// mapstructure etiketi viper'a hangi YAML bölümünün hangi alana dolacağını
// söylüyor. Secrets alanı `mapstructure:"-"` taşıyor: o bölüm dosyadan HİÇ
// okunmuyor. Bu bir anlaşma değil engel — yanlışlıkla config.yaml'a yazılan
// bir sır struct'a dolmaz (ADR-0029).
type Config struct {
	App      App      `mapstructure:"app"`
	Server   Server   `mapstructure:"server"`
	Database Database `mapstructure:"database"`
	Log      Log      `mapstructure:"log"`
	Secrets  Secrets  `mapstructure:"-"`
}

// App, uygulama kimliği.
type App struct {
	// Version, log'a ve /health/live yanıtına giren sürüm.
	Version string `mapstructure:"version"`
}

// Server, HTTP sunucusunun ayarları.
type Server struct {
	// Addr, dinlenen adres (":8080" gibi).
	Addr string `mapstructure:"addr"`

	// RequestTimeout, tek bir isteğin toplam süre sınırı.
	// pkg/httpserver.Serve bunu her handler'a context üzerinden geçirir.
	RequestTimeout time.Duration `mapstructure:"request_timeout"`

	// ShutdownTimeout, kapanışta çalışan isteklerin bitmesi için beklenen
	// süre. Dolunca süreç yine sonlanır (ADR-0016).
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
}

// Database, veritabanı ayarları.
//
// Bağlantı dizgisi burada YOK: şifre içerdiği için sır sayılıyor ve yalnız
// ortam değişkeninden okunuyor (ADR-0017, ADR-0027 kural 22).
type Database struct {
	// Name, kullanılacak veritabanı adı.
	Name string `mapstructure:"name"`
}

// Log, loglama ayarları.
type Log struct {
	// Level: debug · info · warn · error
	Level string `mapstructure:"level"`

	// Development true ise log insan okunur biçimde yazılır. Üretimde false
	// olmalı: satırların makine tarafından filtrelenebilmesi gerekiyor
	// (ADR-0018).
	Development bool `mapstructure:"development"`
}

// Secrets, sızdığında zarar veren ayarlar.
//
// config.yaml'dan OKUNMUYOR çünkü o dosya sürüm kontrolüne giriyor. Yalnız
// ortam değişkeninden (.env dosyasından) geliyor (ADR-0017).
type Secrets struct {
	// MongoURI, veritabanı bağlantı dizgisi. Şifre içeriyor; log'a yazılmaz.
	MongoURI string
}

// Ayar anahtarları. Tek yerde durmaları, config.yaml ve .env.example ile
// karşılaştırmayı mümkün kılıyor.
//
// Ortam değişkeni adı yolun büyük harfli hâlidir; nokta alt çizgiye çevrilir:
// server.request_timeout -> SERVER_REQUEST_TIMEOUT (ADR-0029).
const (
	keyAppVersion            = "app.version"
	keyServerAddr            = "server.addr"
	keyServerRequestTimeout  = "server.request_timeout"
	keyServerShutdownTimeout = "server.shutdown_timeout"
	keyDatabaseName          = "database.name"
	keyLogLevel              = "log.level"
	keyLogDevelopment        = "log.development"

	// Sırların config.yaml'da karşılığı yok, dolayısıyla varsayılanı da yok.
	// Bu yüzden AutomaticEnv onları görmüyor ve adlarıyla açıkça bağlanıyorlar.
	keySecretsMongoURI = "secrets.mongo_uri"
	envMongoURI        = "MONGO_URI"

	// envConfigDir, config.yaml'ın arandığı klasör.
	envConfigDir = "CONFIG_DIR"
)

// Varsayılanlar YALNIZCA zararsız ayarlar için gerçek bir değer taşır.
// Bağlantı dizgisi ve veritabanı adının varsayılanı yok: eksiklerse uygulama
// açılmaz (ADR-0017).
//
// DİKKAT — viper tuzağı: AutomaticEnv, Unmarshal sırasında yalnız viper'ın
// BİLDİĞİ anahtarları ezer. Bir anahtar ne varsayılanda ne config.yaml'da
// yoksa viper onu hiç tanımaz ve ortam değişkeni sessizce görmezden gelinir.
//
// Bu yüzden database.name BOŞ DİZGE varsayılanıyla kaydediliyor: değer
// vermiyor, yalnız anahtarı viper'a tanıtıyor. Doğrulama boşluğu zaten
// yakalıyor. Buradan bir anahtar eksik kalırsa karşılığı olan ortam değişkeni
// çalışmaz hâle gelir.
func setDefaults(v *viper.Viper) {
	v.SetDefault(keyAppVersion, "0.3.0")
	v.SetDefault(keyServerAddr, ":8080")
	v.SetDefault(keyServerRequestTimeout, 10*time.Second)
	v.SetDefault(keyServerShutdownTimeout, 10*time.Second)
	v.SetDefault(keyLogLevel, "info")
	v.SetDefault(keyLogDevelopment, false)

	// Değer değil, yalnız anahtar kaydı — yukarıdaki nota bakın.
	v.SetDefault(keyDatabaseName, "")
}

// Load, ayarları okur ve doğrular.
//
// dir, config.yaml'ın arandığı klasör. Boş geçilirse dosya hiç okunmaz ve
// yalnız ortam değişkeni + varsayılanlar kullanılır — testler bunu kullanıyor.
//
// Öncelik sırası: ortam değişkeni > config.yaml > kodda yazılı varsayılan.
// Ortamın kazanması gerekiyor çünkü konteyner kurulumunda tek müdahale yolu o
// (ADR-0017).
//
// Dosya BULUNAMAZSA hata değil; ortam değişkenleri yeterli olabilir. Ama dosya
// bulunup da OKUNAMIYORSA (bozuk YAML) hata döner — yanlış yazılmış bir
// dosyanın sessizce atlanması, ayarların hiç uygulanmaması demek olurdu.
//
// Zorunlu bir ayar eksikse ya da bir değer geçersizse hata döner ve uygulama
// açılmaz. Sessiz varsayılana düşmek yasak: ilk sürümde eksik bağlantı dizgisi
// uygulamayı bellek deposuyla açıyordu ve kullanıcının notları kapanışta
// kayboluyordu.
func Load(dir string) (Config, error) {
	v := viper.New()

	setDefaults(v)

	// Ortam değişkenlerini dinle. Önek yok: SERVER_ADDR doğrudan okunuyor.
	// Replacer noktayı alt çizgiye çeviriyor, AutomaticEnv her okumada ortama
	// da bakıyor.
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Sırlar açıkça bağlanıyor: config.yaml'da karşılıkları olmadığı için
	// AutomaticEnv onları görmüyor.
	if err := v.BindEnv(keySecretsMongoURI, envMongoURI); err != nil {
		return Config{}, fmt.Errorf("%w: %s bağlanamadı: %w",
			ErrInvalid, envMongoURI, err)
	}

	if dir != "" {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(dir)

		if err := v.ReadInConfig(); err != nil {
			var notFound viper.ConfigFileNotFoundError
			if !errors.As(err, &notFound) {
				return Config{}, fmt.Errorf("%w: config.yaml okunamadı: %w",
					ErrInvalid, err)
			}
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("%w: alanlar çözümlenemedi: %w",
			ErrInvalid, err)
	}

	// Sırlar struct'a elle yazılıyor: Secrets alanı mapstructure:"-" taşıdığı
	// için Unmarshal ona dokunmuyor — tam olarak istediğimiz şey.
	cfg.Secrets = Secrets{
		MongoURI: strings.TrimSpace(v.GetString(keySecretsMongoURI)),
	}

	// Viper değerleri okuyor; "zorunlu mu", "aralıkta mı" sorularını biz
	// cevaplıyoruz (ADR-0029).
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Dir, config.yaml'ın aranacağı klasörü döner: CONFIG_DIR tanımlıysa o, değilse
// çalışma klasörü.
//
// Konteynerde config.yaml imaja kopyalanıyor ve CONFIG_DIR onu gösteriyor
// (ADR-0028, ADR-0029).
//
// Bu fonksiyon pkg/config içinde, çünkü ortam değişkenini okuyan tek yer burası
// olmak zorunda (ADR-0017). main.go bunu Load'a parametre olarak geçiyor —
// böylece testler Load'u kendi klasörleriyle çağırabiliyor.
func Dir() string {
	if dir := strings.TrimSpace(os.Getenv(envConfigDir)); dir != "" {
		return dir
	}
	return "."
}

// validate, ayarların mantıklı olup olmadığını denetler.
//
// Bütün hatalar BİRDEN bildiriliyor: kullanıcı tek tek düzeltip yeniden
// başlatmak yerine eksiklerin tamamını bir seferde görsün.
func (c Config) validate() error {
	var problems []error

	if c.Secrets.MongoURI == "" {
		problems = append(problems, fmt.Errorf(
			"%s zorunlu (ortam değişkeni, sır)", envMongoURI))
	}
	if strings.TrimSpace(c.Database.Name) == "" {
		problems = append(problems, fmt.Errorf(
			"%s zorunlu (config.yaml ya da DATABASE_NAME)", keyDatabaseName))
	}
	if strings.TrimSpace(c.Server.Addr) == "" {
		problems = append(problems, fmt.Errorf("%s boş olamaz", keyServerAddr))
	}

	if c.Server.RequestTimeout <= 0 {
		problems = append(problems, fmt.Errorf(
			"%s sıfır ya da negatif olamaz (örnek: 10s)",
			keyServerRequestTimeout))
	}
	if c.Server.ShutdownTimeout <= 0 {
		// Sıfır bekleme süresi graceful shutdown'ı anlamsız yapar (ADR-0016).
		problems = append(problems, fmt.Errorf(
			"%s sıfır ya da negatif olamaz (örnek: 10s)",
			keyServerShutdownTimeout))
	}

	if !isValidLogLevel(c.Log.Level) {
		problems = append(problems, fmt.Errorf(
			"%s geçersiz: %q (debug, info, warn, error olabilir)",
			keyLogLevel, c.Log.Level))
	}

	if len(problems) > 0 {
		return fmt.Errorf("%w: %w", ErrInvalid, errors.Join(problems...))
	}
	return nil
}

func isValidLogLevel(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug", "info", "warn", "warning", "error":
		return true
	default:
		return false
	}
}
