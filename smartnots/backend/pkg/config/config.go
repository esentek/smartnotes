// ROL:     COMPOSITION
//          Yapılandırmayı config.yaml'dan ve ortam değişkenlerinden okuyan TEK
//          yer. Başka hiçbir paket ortam değişkeni okumaz
//          (ADR-0017).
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
	// bir struct'a dolduran kütüphane (ADR-0017).
	"github.com/spf13/viper"
)

// ErrInvalid, yapılandırma hatalarının ortak kökü. Çağıran taraf
// errors.Is(err, config.ErrInvalid) ile ayırt edebilir.
var ErrInvalid = errors.New("yapılandırma geçersiz")

// EnvironmentProduction, app.environment ayarının üretim değeri.
//
// Bu değer seçilince bazı geliştirme kolaylıkları açılışta reddediliyor:
// doğrulama kodunu ekrana basan mod ve HTTPS istemeyen çerez
// (ADR-0030, ADR-0029).
const EnvironmentProduction = "production"

// EnvironmentDevelopment, app.environment ayarının geliştirme değeri.
const EnvironmentDevelopment = "development"

// VerificationModeDev, doğrulama kodunu e-posta YERİNE yanıtta dönen mod.
// Üretimde yasak (ADR-0030).
const VerificationModeDev = "dev"

// VerificationModeSMTP, gerçek e-posta gönderen mod. Posta yapılandırmadan
// gelen TEK sunucuya gidiyor; sunucuya açılışta bağlanılıyor ve
// kurulamıyorsa uygulama açılmıyor (ADR-0037).
const VerificationModeSMTP = "smtp"

// minJWTSecretLength, imza anahtarının en az uzunluğu (bayt).
//
// HS256 anahtarı özüt çıktısından kısa olmamalı: kısa anahtar kaba kuvvetle
// bulunabilir ve bulunan anahtarla herkesin adına jeton üretilebilir
// (ADR-0027 kural 33).
const minJWTSecretLength = 32

// Config, programın bütün ayarları.
//
// mapstructure etiketi viper'a hangi YAML bölümünün hangi alana dolacağını
// söylüyor. Secrets alanı `mapstructure:"-"` taşıyor: o bölüm dosyadan HİÇ
// okunmuyor. Bu bir anlaşma değil engel — yanlışlıkla config.yaml'a yazılan
// bir sır struct'a dolmaz (ADR-0017).
type Config struct {
	App      App      `mapstructure:"app"`
	Server   Server   `mapstructure:"server"`
	Database Database `mapstructure:"database"`
	Log      Log      `mapstructure:"log"`
	Auth     Auth     `mapstructure:"auth"`
	Files    Files    `mapstructure:"files"`
	Secrets  Secrets  `mapstructure:"-"`
}

// App, uygulama kimliği.
type App struct {
	// Version, log'a ve /health/live yanıtına giren sürüm.
	Version string `mapstructure:"version"`

	// Environment: development · production
	//
	// Bu alan bir etiket değil, bir kilit: üretim değerini taşıdığında
	// geliştirme kolaylıkları açılışta reddediliyor (ADR-0030).
	Environment string `mapstructure:"environment"`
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

// Auth, oturum ve kayıt ayarları (ADR-0029, ADR-0030).
type Auth struct {
	// AccessTokenTTL, erişim jetonunun ömrü. Kısa olması bilinçli: jeton
	// iptal edilemiyor, dolayısıyla çalındığında geçerli kalacağı pencere
	// bu süre kadar (ADR-0029).
	AccessTokenTTL time.Duration `mapstructure:"access_token_ttl"`

	// RefreshTokenTTL, yenileme jetonunun ömrü.
	RefreshTokenTTL time.Duration `mapstructure:"refresh_token_ttl"`

	// VerificationCodeTTL, doğrulama kodunun ömrü.
	VerificationCodeTTL time.Duration `mapstructure:"verification_code_ttl"`

	// VerificationMaxAttempts, bir kod için kabul edilen yanlış deneme sayısı.
	// Aşılınca kod ölüyor; devam etmek için yeni kod isteniyor (ADR-0030).
	VerificationMaxAttempts int `mapstructure:"verification_max_attempts"`

	// VerificationMode: dev · smtp
	VerificationMode string `mapstructure:"verification_mode"`

	// DevCode, dev modda kullanıcıya bildirilen kod. Koda gömülü DEĞİL,
	// buradan okunuyor: gömülü olsaydı üretime kaçtığında herkes herhangi
	// bir adresle hesap açabilirdi (ADR-0030).
	DevCode string `mapstructure:"dev_code"`

	// CookieSecure, oturum çerezinin Secure bayrağı. Secure çerez yalnız
	// HTTPS üzerinden gidiyor; geliştirme http://localhost'ta koştuğu için
	// orada false olmak zorunda. Üretimde true (ADR-0029).
	CookieSecure bool `mapstructure:"cookie_secure"`

	// BcryptCost, şifre özütünün maliyeti. Testlerde düşük tutuluyor; yoksa
	// test paketi dakikalarca sürer.
	BcryptCost int `mapstructure:"bcrypt_cost"`

	// SMTPHost ve SMTPPort, postanın gönderileceği TEK sunucu.
	//
	// Yapılandırmadan geliyor ve istekten gelen hiçbir değer burayı
	// etkilemiyor — ADR-0037'nin "tek hedef" sınırı bu iki alanda yaşıyor.
	SMTPHost string `mapstructure:"smtp_host"`
	SMTPPort int    `mapstructure:"smtp_port"`

	// SMTPFrom, gönderen adresi. Sır değil; sağlayıcıda doğrulanmış adres.
	SMTPFrom string `mapstructure:"smtp_from"`
}

// Secrets, sızdığında zarar veren ayarlar.
//
// config.yaml'dan OKUNMUYOR çünkü o dosya sürüm kontrolüne giriyor. Yalnız
// ortam değişkeninden (.env dosyasından) geliyor (ADR-0017).
// Files, resim deposunun ayarları (ADR-0033).
type Files struct {
	// Root, dosyaların yazıldığı kök klasör.
	//
	// BOŞ OLABİLİR ve uygulama yine açılır: resim kullanmayan bir
	// kurulumu, kullanmadığı bir ayar yüzünden kapatmak yanlış olurdu.
	// Boşken yükleme ucu açık bir hata döndürüyor.
	//
	// Konteynerin İÇİNDE olmamalı: konteyner her derlemede siliniyor,
	// içerideki dosyalar da giderdi. docker-compose bind mount ile
	// dışarı bağlıyor.
	Root string `mapstructure:"root"`

	// MaxBytes, tek bir dosyanın boyut sınırı.
	MaxBytes int64 `mapstructure:"max_bytes"`
}

type Secrets struct {
	// MongoURI, veritabanı bağlantı dizgisi. Şifre içeriyor; log'a yazılmaz.
	MongoURI string

	// JWTSecret, erişim jetonunun imza anahtarı. Sızarsa herkesin adına
	// jeton üretilebilir (ADR-0027 kural 33).
	JWTSecret string

	// SMTPUsername ve SMTPPassword, posta sunucusunun kimlik bilgisi.
	//
	// Sır: sızarsa gönderim hakkı başkasının eline geçer. Log'a yazılmaz,
	// hata mesajında geçmez (ADR-0037).
	SMTPUsername string
	SMTPPassword string
}

// Ayar anahtarları. Tek yerde durmaları, config.yaml ve .env.example ile
// karşılaştırmayı mümkün kılıyor.
//
// Ortam değişkeni adı yolun büyük harfli hâlidir; nokta alt çizgiye çevrilir:
// server.request_timeout -> SERVER_REQUEST_TIMEOUT (ADR-0017).
const (
	keyAppVersion            = "app.version"
	keyAppEnvironment        = "app.environment"
	keyServerAddr            = "server.addr"
	keyServerRequestTimeout  = "server.request_timeout"
	keyServerShutdownTimeout = "server.shutdown_timeout"
	keyDatabaseName          = "database.name"
	keyLogLevel              = "log.level"
	keyLogDevelopment        = "log.development"

	keyAuthAccessTokenTTL          = "auth.access_token_ttl"
	keyAuthRefreshTokenTTL         = "auth.refresh_token_ttl"
	keyAuthVerificationCodeTTL     = "auth.verification_code_ttl"
	keyAuthVerificationMaxAttempts = "auth.verification_max_attempts"
	keyAuthVerificationMode        = "auth.verification_mode"
	keyAuthDevCode                 = "auth.dev_code"
	keyAuthCookieSecure            = "auth.cookie_secure"
	keyAuthBcryptCost              = "auth.bcrypt_cost"
	keyAuthSMTPHost                = "auth.smtp_host"
	keyAuthSMTPPort                = "auth.smtp_port"
	keyAuthSMTPFrom                = "auth.smtp_from"

	keyFilesRoot     = "files.root"
	keyFilesMaxBytes = "files.max_bytes"

	// Sırların config.yaml'da karşılığı yok, dolayısıyla varsayılanı da yok.
	// Bu yüzden AutomaticEnv onları görmüyor ve adlarıyla açıkça bağlanıyorlar.
	keySecretsMongoURI  = "secrets.mongo_uri"
	envMongoURI         = "MONGO_URI"
	keySecretsJWTSecret = "secrets.auth_jwt_secret"
	envJWTSecret        = "AUTH_JWT_SECRET"

	keySecretsSMTPUsername = "secrets.auth_smtp_username"
	envSMTPUsername        = "AUTH_SMTP_USERNAME"
	keySecretsSMTPPassword = "secrets.auth_smtp_password"
	envSMTPPassword        = "AUTH_SMTP_PASSWORD"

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
	v.SetDefault(keyAppVersion, "1.0.0")
	v.SetDefault(keyAppEnvironment, EnvironmentDevelopment)
	v.SetDefault(keyServerAddr, ":8080")
	v.SetDefault(keyServerRequestTimeout, 10*time.Second)
	v.SetDefault(keyServerShutdownTimeout, 10*time.Second)
	v.SetDefault(keyLogLevel, "info")
	v.SetDefault(keyLogDevelopment, false)

	v.SetDefault(keyAuthAccessTokenTTL, 15*time.Minute)
	v.SetDefault(keyAuthRefreshTokenTTL, 360*time.Hour)
	v.SetDefault(keyAuthVerificationCodeTTL, 10*time.Minute)
	v.SetDefault(keyAuthVerificationMaxAttempts, 5)
	v.SetDefault(keyAuthVerificationMode, VerificationModeDev)
	v.SetDefault(keyAuthDevCode, "")
	v.SetDefault(keyAuthCookieSecure, false)
	v.SetDefault(keyAuthBcryptCost, 10)

	// Değer değil, yalnız anahtar kaydı — yukarıdaki viper tuzağı.
	// Varsayılan port 587: STARTTLS'in standart portu.
	v.SetDefault(keyAuthSMTPHost, "")
	v.SetDefault(keyAuthSMTPPort, 587)
	v.SetDefault(keyAuthSMTPFrom, "")

	// Kök BOŞ DİZGE ile kaydediliyor: değer vermiyor, yalnız anahtarı
	// viper'a tanıtıyor (yukarıdaki tuzak).
	v.SetDefault(keyFilesRoot, "")
	v.SetDefault(keyFilesMaxBytes, 10*1024*1024)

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
	for key, env := range map[string]string{
		keySecretsMongoURI:     envMongoURI,
		keySecretsJWTSecret:    envJWTSecret,
		keySecretsSMTPUsername: envSMTPUsername,
		keySecretsSMTPPassword: envSMTPPassword,
	} {
		if err := v.BindEnv(key, env); err != nil {
			return Config{}, fmt.Errorf("%w: %s bağlanamadı: %w",
				ErrInvalid, env, err)
		}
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
		MongoURI:     strings.TrimSpace(v.GetString(keySecretsMongoURI)),
		JWTSecret:    strings.TrimSpace(v.GetString(keySecretsJWTSecret)),
		SMTPUsername: strings.TrimSpace(v.GetString(keySecretsSMTPUsername)),

		// ŞİFRE KIRPILMIYOR. Uygulama şifreleri boşluk taşıyabiliyor
		// (Gmail onaltı haneli kodu dörderli gruplar hâlinde gösteriyor)
		// ve kırpmak sessizce yanlış şifre üretirdi.
		SMTPPassword: v.GetString(keySecretsSMTPPassword),
	}

	// Viper değerleri okuyor; "zorunlu mu", "aralıkta mı" sorularını biz
	// cevaplıyoruz (ADR-0017).
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Dir, config.yaml'ın aranacağı klasörü döner: CONFIG_DIR tanımlıysa o, değilse
// çalışma klasörü.
//
// Konteynerde config.yaml imaja kopyalanıyor ve CONFIG_DIR onu gösteriyor
// (ADR-0028, ADR-0017).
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

// IsProduction, uygulamanın üretim ortamında koştuğunu söyler.
func (c Config) IsProduction() bool {
	return strings.ToLower(strings.TrimSpace(c.App.Environment)) ==
		EnvironmentProduction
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

	// files.root BOŞ OLABİLİR — bak: Files.Root. Sınır ise anlamlı
	// olmak zorunda: sıfır sınır her yüklemeyi reddederdi ve sebebi
	// ekranda "dosya çok büyük" diye görünürdü.
	if c.Files.MaxBytes <= 0 {
		problems = append(problems, fmt.Errorf(
			"%s sıfır ya da negatif olamaz (örnek: 10485760)",
			keyFilesMaxBytes))
	}

	problems = append(problems, c.validateAuth()...)

	if len(problems) > 0 {
		return fmt.Errorf("%w: %w", ErrInvalid, errors.Join(problems...))
	}
	return nil
}

// validateAuth, oturum ve kayıt ayarlarını denetler.
//
// Üç kural mekanik engeldir, dikkat çağrısı değil: imza anahtarının varlığı,
// dev modun üretimde yasak olması ve üretimde Secure çerez zorunluluğu. Üçü de
// uygulamanın HİÇ açılmadığı tek noktada, burada duruyor (ADR-0030, ADR-0029).
func (c Config) validateAuth() []error {
	var problems []error

	if len(c.Secrets.JWTSecret) < minJWTSecretLength {
		// Anahtarın kendisi hataya YAZILMAZ — sır (ADR-0027 kural 22).
		problems = append(problems, fmt.Errorf(
			"%s zorunlu ve en az %d bayt olmalı (ortam değişkeni, sır)",
			envJWTSecret, minJWTSecretLength))
	}

	if !isValidEnvironment(c.App.Environment) {
		problems = append(problems, fmt.Errorf(
			"%s geçersiz: %q (%s, %s olabilir)",
			keyAppEnvironment, c.App.Environment,
			EnvironmentDevelopment, EnvironmentProduction))
	}

	mode := strings.ToLower(strings.TrimSpace(c.Auth.VerificationMode))
	switch mode {
	case VerificationModeDev:
		if strings.TrimSpace(c.Auth.DevCode) == "" {
			problems = append(problems, fmt.Errorf(
				"%s zorunlu: %s modunda kullanıcıya bildirilecek kod bu",
				keyAuthDevCode, VerificationModeDev))
		}
		if c.IsProduction() {
			// Açılmayan bir uygulama, herkesin herhangi bir adresle hesap
			// açabildiği bir uygulamadan iyidir (ADR-0030).
			problems = append(problems, fmt.Errorf(
				"%s=%s üretim ortamında kullanılamaz: doğrulama kodu "+
					"e-posta yerine yanıtta dönüyor",
				keyAuthVerificationMode, VerificationModeDev))
		}
	case VerificationModeSMTP:
		// Beş alanın hepsi zorunlu. Eksik biri, kodun hiç gitmemesi
		// demek — ve bu ancak kullanıcı kod beklerken anlaşılırdı
		// (ADR-0037).
		//
		// KİMLİK BİLGİSİNİN KENDİSİ hata mesajına YAZILMIYOR, yalnız
		// hangi ayarın eksik olduğu söyleniyor (ADR-0027 kural 22).
		for _, missing := range []struct {
			name  string
			value string
		}{
			{keyAuthSMTPHost, c.Auth.SMTPHost},
			{keyAuthSMTPFrom, c.Auth.SMTPFrom},
			{envSMTPUsername, c.Secrets.SMTPUsername},
			{envSMTPPassword, c.Secrets.SMTPPassword},
		} {
			if strings.TrimSpace(missing.value) == "" {
				problems = append(problems, fmt.Errorf(
					"%s zorunlu: %s kipinde posta gönderimi bunsuz çalışmaz",
					missing.name, VerificationModeSMTP))
			}
		}
		if c.Auth.SMTPPort <= 0 || c.Auth.SMTPPort > 65535 {
			problems = append(problems, fmt.Errorf(
				"%s geçersiz: %d (1-65535 arası olmalı)",
				keyAuthSMTPPort, c.Auth.SMTPPort))
		}
	default:
		problems = append(problems, fmt.Errorf(
			"%s geçersiz: %q (%s, %s olabilir)",
			keyAuthVerificationMode, c.Auth.VerificationMode,
			VerificationModeDev, VerificationModeSMTP))
	}

	if c.IsProduction() && !c.Auth.CookieSecure {
		// Secure taşımayan çerez şifresiz bağlantıdan da gidiyor; ortadaki
		// biri oturumu okur (ADR-0029).
		problems = append(problems, fmt.Errorf(
			"%s üretim ortamında true olmalı: oturum çerezi yalnız HTTPS "+
				"üzerinden gitmeli", keyAuthCookieSecure))
	}

	if c.Auth.AccessTokenTTL <= 0 {
		problems = append(problems, fmt.Errorf(
			"%s sıfır ya da negatif olamaz (örnek: 15m)",
			keyAuthAccessTokenTTL))
	}
	if c.Auth.RefreshTokenTTL <= 0 {
		problems = append(problems, fmt.Errorf(
			"%s sıfır ya da negatif olamaz (örnek: 360h)",
			keyAuthRefreshTokenTTL))
	}
	if c.Auth.VerificationCodeTTL <= 0 {
		problems = append(problems, fmt.Errorf(
			"%s sıfır ya da negatif olamaz (örnek: 10m)",
			keyAuthVerificationCodeTTL))
	}
	if c.Auth.VerificationMaxAttempts <= 0 {
		problems = append(problems, fmt.Errorf(
			"%s sıfırdan büyük olmalı (örnek: 5)",
			keyAuthVerificationMaxAttempts))
	}
	// bcrypt'in kendi aralığı 4–31. Dışına çıkan değer çalışma anında hata
	// veriyor; açılışta yakalamak daha iyi.
	if c.Auth.BcryptCost < 4 || c.Auth.BcryptCost > 31 {
		problems = append(problems, fmt.Errorf(
			"%s 4 ile 31 arasında olmalı (örnek: 10)", keyAuthBcryptCost))
	}

	return problems
}

func isValidLogLevel(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug", "info", "warn", "warning", "error":
		return true
	default:
		return false
	}
}

func isValidEnvironment(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case EnvironmentDevelopment, EnvironmentProduction:
		return true
	default:
		return false
	}
}
