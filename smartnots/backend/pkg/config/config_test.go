// pkg/config testleri.

package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"smartnots/pkg/config"
)

// testJWTSecret, testlerde kullanılan imza anahtarı.
//
// Gerçek bir sır DEĞİL ve olmamalı: anlamsız olduğu okunduğunda anlaşılsın
// diye bu şekilde yazıldı. Uzunluğu 32 bayt sınırını geçiyor, çünkü kısa
// anahtar Load tarafından reddediliyor (ADR-0027 kural 33).
const testJWTSecret = "test-imza-anahtari-sadece-testlerde-kullanilir"

// setRequiredEnv, testlerin temiz başlangıç noktası: yalnız sır ve veritabanı
// adı verilir, geri kalan varsayılandan gelir.
func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("MONGO_URI", "mongodb://localhost:27017")
	t.Setenv("DATABASE_NAME", "smartnots_test")
	t.Setenv("AUTH_JWT_SECRET", testJWTSecret)
	t.Setenv("AUTH_DEV_CODE", "11111")
}

// writeConfigFile, geçici bir klasöre config.yaml yazar ve klasörü döner.
func writeConfigFile(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("config.yaml yazılamadı: %v", err)
	}
	return dir
}

func mustErr(t *testing.T, dir string) error {
	t.Helper()
	_, err := config.Load(dir)
	if err == nil {
		t.Fatal("hata beklenirken nil döndü")
	}
	if !errors.Is(err, config.ErrInvalid) {
		t.Errorf("hata ErrInvalid zincirinde değil: %v", err)
	}
	return err
}

// --- Zorunlu ayarlar ---

func TestMissingRequiredSettingPreventsStartup(t *testing.T) {
	t.Setenv("MONGO_URI", "")
	t.Setenv("DATABASE_NAME", "")

	err := mustErr(t, "")

	// Hangi ayarın eksik olduğu hatada yazmalı; yoksa kullanıcı neyi
	// düzelteceğini bilemez (ADR-0017).
	for _, name := range []string{"MONGO_URI", "database.name"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("hata %q adını içermiyor: %v", name, err)
		}
	}
}

func TestAllMissingSettingsReportedAtOnce(t *testing.T) {
	t.Setenv("MONGO_URI", "")
	t.Setenv("DATABASE_NAME", "")
	t.Setenv("LOG_LEVEL", "gurultu")

	err := mustErr(t, "")
	for _, name := range []string{"MONGO_URI", "database.name", "log.level"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("üç eksik birlikte bildirilmedi, %q yok: %v", name, err)
		}
	}
}

func TestWhitespaceOnlyRequiredSettingIsMissing(t *testing.T) {
	t.Setenv("MONGO_URI", "   ")
	t.Setenv("DATABASE_NAME", "smartnots")

	if err := mustErr(t, ""); !strings.Contains(err.Error(), "MONGO_URI") {
		t.Errorf("boşluk dolu ayar eksik sayılmadı: %v", err)
	}
}

// --- Geçersiz değerler ---

func TestInvalidDurationReturnsError(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("SERVER_REQUEST_TIMEOUT", "on saniye")

	// Viper çözemediği süreyi sıfır bırakıyor; doğrulama onu yakalıyor.
	if err := mustErr(t, ""); !strings.Contains(err.Error(), "request_timeout") {
		t.Errorf("hata request_timeout'u içermiyor: %v", err)
	}
}

func TestZeroShutdownTimeoutReturnsError(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("SERVER_SHUTDOWN_TIMEOUT", "0s")

	// Sıfır bekleme süresi graceful shutdown'ı anlamsız yapar (ADR-0016).
	if err := mustErr(t, ""); !strings.Contains(err.Error(), "shutdown_timeout") {
		t.Errorf("hata shutdown_timeout'u içermiyor: %v", err)
	}
}

func TestInvalidLogLevelReturnsError(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("LOG_LEVEL", "gurultu")

	if err := mustErr(t, ""); !strings.Contains(err.Error(), "log.level") {
		t.Errorf("hata log.level'ı içermiyor: %v", err)
	}
}

func TestEmptyListenAddressReturnsError(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("SERVER_ADDR", " ")

	if err := mustErr(t, ""); !strings.Contains(err.Error(), "server.addr") {
		t.Errorf("hata server.addr'ı içermiyor: %v", err)
	}
}

// --- config.yaml okuma ---

func TestSettingsAreReadFromFile(t *testing.T) {
	t.Setenv("MONGO_URI", "mongodb://localhost:27017")
	t.Setenv("AUTH_JWT_SECRET", testJWTSecret)
	t.Setenv("AUTH_DEV_CODE", "11111")

	dir := writeConfigFile(t, `
app:
  version: "9.9.9"
server:
  addr: ":7777"
  request_timeout: 3s
  shutdown_timeout: 4s
database:
  name: dosyadan_gelen
log:
  level: warn
  development: true
`)

	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("ayarlar okunamadı: %v", err)
	}

	if cfg.App.Version != "9.9.9" {
		t.Errorf("App.Version = %q", cfg.App.Version)
	}
	if cfg.Server.Addr != ":7777" {
		t.Errorf("Server.Addr = %q", cfg.Server.Addr)
	}
	if cfg.Server.RequestTimeout != 3*time.Second {
		t.Errorf("RequestTimeout = %v, beklenen 3s", cfg.Server.RequestTimeout)
	}
	if cfg.Server.ShutdownTimeout != 4*time.Second {
		t.Errorf("ShutdownTimeout = %v, beklenen 4s", cfg.Server.ShutdownTimeout)
	}
	if cfg.Database.Name != "dosyadan_gelen" {
		t.Errorf("Database.Name = %q", cfg.Database.Name)
	}
	if cfg.Log.Level != "warn" {
		t.Errorf("Log.Level = %q", cfg.Log.Level)
	}
	if !cfg.Log.Development {
		t.Error("Log.Development dosyadan okunmadı")
	}
}

func TestMissingFileIsNotAnError(t *testing.T) {
	setRequiredEnv(t)

	// Boş bir klasör: config.yaml yok. Ortam değişkeni ve varsayılanlar
	// yeterli olabilir (ADR-0017).
	cfg, err := config.Load(t.TempDir())
	if err != nil {
		t.Fatalf("dosya yokken hata döndü: %v", err)
	}
	if cfg.Server.Addr != ":8080" {
		t.Errorf("varsayılan adres kullanılmadı: %q", cfg.Server.Addr)
	}
}

func TestMalformedYAMLReturnsError(t *testing.T) {
	setRequiredEnv(t)

	// Dosya bulunup da okunamıyorsa hata döner — sessizce atlanması,
	// ayarların hiç uygulanmaması demek olurdu (ADR-0017).
	dir := writeConfigFile(t, "server:\n  addr: \":8080\"\n bozuk: [ girinti\n")

	err := mustErr(t, dir)
	if !strings.Contains(err.Error(), "config.yaml") {
		t.Errorf("hata config.yaml'dan söz etmiyor: %v", err)
	}
}

// --- Öncelik sırası ---

func TestEnvironmentOverridesFile(t *testing.T) {
	t.Setenv("MONGO_URI", "mongodb://localhost:27017")
	t.Setenv("AUTH_JWT_SECRET", testJWTSecret)
	t.Setenv("AUTH_DEV_CODE", "11111")
	t.Setenv("SERVER_ADDR", ":9999")
	t.Setenv("DATABASE_NAME", "ortamdan_gelen")

	dir := writeConfigFile(t, `
server:
  addr: ":7777"
database:
  name: dosyadan_gelen
`)

	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("ayarlar okunamadı: %v", err)
	}

	// Ortamın kazanması gerekiyor: konteyner kurulumunda tek müdahale yolu o
	// (ADR-0017).
	if cfg.Server.Addr != ":9999" {
		t.Errorf("Server.Addr = %q, beklenen :9999 (ortam dosyayı ezmeli)",
			cfg.Server.Addr)
	}
	if cfg.Database.Name != "ortamdan_gelen" {
		t.Errorf("Database.Name = %q, beklenen ortamdan_gelen", cfg.Database.Name)
	}
}

func TestFileOverridesDefault(t *testing.T) {
	t.Setenv("MONGO_URI", "mongodb://localhost:27017")
	t.Setenv("AUTH_JWT_SECRET", testJWTSecret)
	t.Setenv("AUTH_DEV_CODE", "11111")
	t.Setenv("SERVER_ADDR", "")

	dir := writeConfigFile(t, `
server:
  addr: ":7777"
database:
  name: smartnots
`)

	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("ayarlar okunamadı: %v", err)
	}
	if cfg.Server.Addr != ":7777" {
		t.Errorf("Server.Addr = %q, beklenen :7777 (dosya varsayılanı ezmeli)",
			cfg.Server.Addr)
	}
}

func TestUnsetSettingFallsBackToDefault(t *testing.T) {
	setRequiredEnv(t)

	cfg, err := config.Load("")
	if err != nil {
		t.Fatalf("ayarlar okunamadı: %v", err)
	}
	if cfg.Server.Addr != ":8080" {
		t.Errorf("Server.Addr = %q, beklenen :8080", cfg.Server.Addr)
	}
	if cfg.Server.RequestTimeout != 10*time.Second {
		t.Errorf("RequestTimeout = %v, beklenen 10s", cfg.Server.RequestTimeout)
	}
	if cfg.Log.Level != "info" {
		t.Errorf("Log.Level = %q, beklenen info", cfg.Log.Level)
	}
	if cfg.Log.Development {
		t.Error("Log.Development varsayılanı true geldi, false olmalı")
	}
}

// --- Sır yalıtımı ---

func TestSecretIsNeverReadFromFile(t *testing.T) {
	t.Setenv("MONGO_URI", "mongodb://ortamdan:27017")
	t.Setenv("DATABASE_NAME", "smartnots")
	t.Setenv("AUTH_JWT_SECRET", testJWTSecret)
	t.Setenv("AUTH_DEV_CODE", "11111")

	// config.yaml'a kasten bir sır yazıyoruz. Secrets alanı mapstructure:"-"
	// taşıdığı için bu değer struct'a DOLMAMALI (ADR-0017).
	dir := writeConfigFile(t, `
secrets:
  mongo_uri: mongodb://DOSYADAN:27017
database:
  name: smartnots
`)

	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("ayarlar okunamadı: %v", err)
	}

	if strings.Contains(cfg.Secrets.MongoURI, "DOSYADAN") {
		t.Errorf("sır config.yaml'dan okundu: %q", cfg.Secrets.MongoURI)
	}
	if cfg.Secrets.MongoURI != "mongodb://ortamdan:27017" {
		t.Errorf("Secrets.MongoURI = %q, beklenen ortam değişkenindeki değer",
			cfg.Secrets.MongoURI)
	}
}

func TestSecretIsTrimmed(t *testing.T) {
	t.Setenv("MONGO_URI", "  mongodb://localhost:27017  ")
	t.Setenv("DATABASE_NAME", "smartnots")
	t.Setenv("AUTH_JWT_SECRET", testJWTSecret)
	t.Setenv("AUTH_DEV_CODE", "11111")

	cfg, err := config.Load("")
	if err != nil {
		t.Fatalf("ayarlar okunamadı: %v", err)
	}
	if cfg.Secrets.MongoURI != "mongodb://localhost:27017" {
		t.Errorf("MongoURI kırpılmadı: %q", cfg.Secrets.MongoURI)
	}
}

// --- Dir ---

func TestDirReadsConfigDirEnv(t *testing.T) {
	t.Setenv("CONFIG_DIR", "/etc/smartnots")
	if got := config.Dir(); got != "/etc/smartnots" {
		t.Errorf("Dir() = %q, beklenen /etc/smartnots", got)
	}
}

func TestDirDefaultsToWorkingDirectory(t *testing.T) {
	t.Setenv("CONFIG_DIR", "")
	if got := config.Dir(); got != "." {
		t.Errorf("Dir() = %q, beklenen .", got)
	}
}

// --- Depodaki gerçek config.yaml ---

func TestRepositoryConfigYAMLIsValid(t *testing.T) {
	// Depodaki dosya bozulursa uygulama açılmaz; bunu testte yakalamak
	// konteyneri kurmaktan hızlı.
	t.Setenv("MONGO_URI", "mongodb://localhost:27017")
	t.Setenv("AUTH_JWT_SECRET", testJWTSecret)
	t.Setenv("AUTH_DEV_CODE", "11111")

	cfg, err := config.Load("../..")
	if err != nil {
		t.Fatalf("depodaki config.yaml okunamadı: %v", err)
	}
	if cfg.Database.Name == "" {
		t.Error("depodaki config.yaml database.name taşımıyor")
	}
	if cfg.Secrets.MongoURI == "" {
		t.Error("sır okunamadı")
	}
}

func TestRepositoryConfigYAMLHasNoSecrets(t *testing.T) {
	// config.yaml sürüm kontrolüne giriyor; içinde sır bulunmamalı
	// (ADR-0027 kural 22).
	raw, err := os.ReadFile(filepath.Join("..", "..", "config.yaml"))
	if err != nil {
		t.Fatalf("config.yaml okunamadı: %v", err)
	}

	text := strings.ToLower(string(raw))
	for _, banned := range []string{"password", "parola", "sifre", "secret", "mongodb://"} {
		// Yorum satırlarında geçebilir; yalnız ayar satırlarına bakıyoruz.
		for _, line := range strings.Split(text, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "#") || trimmed == "" {
				continue
			}
			if strings.Contains(trimmed, banned) {
				t.Errorf("config.yaml sır içeriyor olabilir — %q satırında %q",
					line, banned)
			}
		}
	}
}

func TestEverySettingCanBeOverriddenByEnvironment(t *testing.T) {
	// Bu test viper tuzağının nöbetçisi: AutomaticEnv yalnız viper'ın BİLDİĞİ
	// anahtarları ezer. setDefaults'tan bir anahtar düşerse karşılığı olan
	// ortam değişkeni sessizce çalışmaz hâle gelir — bu test onu yakalar.
	t.Setenv("MONGO_URI", "mongodb://localhost:27017")
	t.Setenv("AUTH_JWT_SECRET", testJWTSecret)
	t.Setenv("AUTH_DEV_CODE", "11111")
	t.Setenv("APP_VERSION", "1.2.3")
	t.Setenv("SERVER_ADDR", ":7001")
	t.Setenv("SERVER_REQUEST_TIMEOUT", "7s")
	t.Setenv("SERVER_SHUTDOWN_TIMEOUT", "8s")
	t.Setenv("DATABASE_NAME", "ezilen_ad")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_DEVELOPMENT", "true")
	t.Setenv("APP_ENVIRONMENT", "production")
	t.Setenv("AUTH_ACCESS_TOKEN_TTL", "3m")
	t.Setenv("AUTH_REFRESH_TOKEN_TTL", "48h")
	t.Setenv("AUTH_VERIFICATION_CODE_TTL", "4m")
	t.Setenv("AUTH_VERIFICATION_MAX_ATTEMPTS", "7")
	t.Setenv("AUTH_VERIFICATION_MODE", "smtp")
	t.Setenv("AUTH_DEV_CODE", "22222")
	t.Setenv("AUTH_COOKIE_SECURE", "true")
	t.Setenv("AUTH_BCRYPT_COST", "6")

	// smtp kipi seçildiği için posta ayarları da zorunlu (ADR-0037).
	t.Setenv("AUTH_SMTP_HOST", "smtp.ornek.test")
	t.Setenv("AUTH_SMTP_PORT", "2525")
	t.Setenv("AUTH_SMTP_FROM", "defter@ornek.test")
	t.Setenv("AUTH_SMTP_USERNAME", "kullanici")
	t.Setenv("AUTH_SMTP_PASSWORD", "abcd efgh ijkl mnop")

	cfg, err := config.Load("")
	if err != nil {
		t.Fatalf("ayarlar okunamadı: %v", err)
	}

	checks := []struct {
		name      string
		got, want any
	}{
		{"APP_VERSION", cfg.App.Version, "1.2.3"},
		{"SERVER_ADDR", cfg.Server.Addr, ":7001"},
		{"SERVER_REQUEST_TIMEOUT", cfg.Server.RequestTimeout, 7 * time.Second},
		{"SERVER_SHUTDOWN_TIMEOUT", cfg.Server.ShutdownTimeout, 8 * time.Second},
		{"DATABASE_NAME", cfg.Database.Name, "ezilen_ad"},
		{"LOG_LEVEL", cfg.Log.Level, "debug"},
		{"LOG_DEVELOPMENT", cfg.Log.Development, true},
		{"APP_ENVIRONMENT", cfg.App.Environment, "production"},
		{"AUTH_ACCESS_TOKEN_TTL", cfg.Auth.AccessTokenTTL, 3 * time.Minute},
		{"AUTH_REFRESH_TOKEN_TTL", cfg.Auth.RefreshTokenTTL, 48 * time.Hour},
		{"AUTH_VERIFICATION_CODE_TTL", cfg.Auth.VerificationCodeTTL, 4 * time.Minute},
		{"AUTH_VERIFICATION_MAX_ATTEMPTS", cfg.Auth.VerificationMaxAttempts, 7},
		{"AUTH_VERIFICATION_MODE", cfg.Auth.VerificationMode, "smtp"},
		{"AUTH_DEV_CODE", cfg.Auth.DevCode, "22222"},
		{"AUTH_COOKIE_SECURE", cfg.Auth.CookieSecure, true},
		{"AUTH_BCRYPT_COST", cfg.Auth.BcryptCost, 6},
		{"AUTH_SMTP_HOST", cfg.Auth.SMTPHost, "smtp.ornek.test"},
		{"AUTH_SMTP_PORT", cfg.Auth.SMTPPort, 2525},
		{"AUTH_SMTP_FROM", cfg.Auth.SMTPFrom, "defter@ornek.test"},
		{"AUTH_SMTP_USERNAME", cfg.Secrets.SMTPUsername, "kullanici"},

		// ŞİFRE KIRPILMADAN geliyor: uygulama şifreleri boşluk taşıyor.
		{"AUTH_SMTP_PASSWORD", cfg.Secrets.SMTPPassword, "abcd efgh ijkl mnop"},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s ezilemedi: %v, beklenen %v", c.name, c.got, c.want)
		}
	}
}

// --- Oturum ayarları (ADR-0029, ADR-0030) ---

func TestJWTSecretIsNeverReadFromFile(t *testing.T) {
	t.Setenv("MONGO_URI", "mongodb://localhost:27017")
	t.Setenv("DATABASE_NAME", "smartnots")
	t.Setenv("AUTH_JWT_SECRET", testJWTSecret)
	t.Setenv("AUTH_DEV_CODE", "11111")

	// config.yaml'a kasten bir imza anahtarı yazıyoruz. Secrets alanı
	// mapstructure:"-" taşıdığı için bu değer struct'a DOLMAMALI (ADR-0017).
	dir := writeConfigFile(t, `
secrets:
  auth_jwt_secret: DOSYADAN-GELEN-ANAHTAR-32-BAYTTAN-UZUN
auth:
  jwt_secret: DOSYADAN-GELEN-ANAHTAR-32-BAYTTAN-UZUN
database:
  name: smartnots
`)

	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("ayarlar okunamadı: %v", err)
	}

	if strings.Contains(cfg.Secrets.JWTSecret, "DOSYADAN") {
		t.Error("imza anahtarı config.yaml'dan okundu")
	}
	if cfg.Secrets.JWTSecret != testJWTSecret {
		t.Error("imza anahtarı ortam değişkeninden okunmadı")
	}
}

func TestMissingJWTSecretPreventsStartup(t *testing.T) {
	t.Setenv("MONGO_URI", "mongodb://localhost:27017")
	t.Setenv("DATABASE_NAME", "smartnots")
	t.Setenv("AUTH_JWT_SECRET", "")

	err := mustErr(t, "")
	if !strings.Contains(err.Error(), "AUTH_JWT_SECRET") {
		t.Errorf("hata AUTH_JWT_SECRET'tan söz etmiyor: %v", err)
	}
}

func TestShortJWTSecretPreventsStartup(t *testing.T) {
	t.Setenv("MONGO_URI", "mongodb://localhost:27017")
	t.Setenv("DATABASE_NAME", "smartnots")
	// 31 bayt — sınırın bir altı.
	t.Setenv("AUTH_JWT_SECRET", strings.Repeat("k", 31))

	err := mustErr(t, "")
	if !strings.Contains(err.Error(), "AUTH_JWT_SECRET") {
		t.Errorf("kısa anahtar reddedilmedi: %v", err)
	}
}

func TestJWTSecretIsNotLeakedIntoError(t *testing.T) {
	t.Setenv("MONGO_URI", "mongodb://localhost:27017")
	t.Setenv("DATABASE_NAME", "")
	t.Setenv("AUTH_JWT_SECRET", strings.Repeat("g", 31))

	// Hata mesajı sırrın KENDİSİNİ taşımamalı (ADR-0027 kural 22).
	err := mustErr(t, "")
	if strings.Contains(err.Error(), strings.Repeat("g", 31)) {
		t.Error("imza anahtarı hata mesajına yazıldı")
	}
}

// smtpEnv, smtp kipinin zorunlu kıldığı beş ayarı verir (ADR-0037).
func smtpEnv(t *testing.T) {
	t.Helper()
	t.Setenv("AUTH_SMTP_HOST", "smtp.ornek.test")
	t.Setenv("AUTH_SMTP_PORT", "587")
	t.Setenv("AUTH_SMTP_FROM", "defter@ornek.test")
	t.Setenv("AUTH_SMTP_USERNAME", "kullanici")
	t.Setenv("AUTH_SMTP_PASSWORD", "gizli")
}

func TestSMTPModeRequiresItsSettings(t *testing.T) {
	// Eksik bir ayar, kodun hiç gitmemesi demek — ve bu ancak kullanıcı
	// kod beklerken anlaşılırdı. Açılışta patlıyor (ADR-0037).
	setRequiredEnv(t)
	t.Setenv("AUTH_VERIFICATION_MODE", "smtp")

	err := mustErr(t, "")
	for _, wanted := range []string{
		"auth.smtp_host", "auth.smtp_from",
		"AUTH_SMTP_USERNAME", "AUTH_SMTP_PASSWORD",
	} {
		if !strings.Contains(err.Error(), wanted) {
			t.Errorf("hata %s'den söz etmiyor: %v", wanted, err)
		}
	}
}

func TestSMTPCredentialsAreNotWrittenToTheError(t *testing.T) {
	// Kimlik bilgisi sızmamalı: hata yalnız HANGİ ayarın eksik olduğunu
	// söyler, değerini değil (ADR-0027 kural 22).
	setRequiredEnv(t)
	t.Setenv("AUTH_VERIFICATION_MODE", "smtp")
	t.Setenv("AUTH_SMTP_HOST", "smtp.ornek.test")
	t.Setenv("AUTH_SMTP_USERNAME", "gizli-kullanici")
	t.Setenv("AUTH_SMTP_PASSWORD", "gizli-sifre")
	// FROM eksik: hata bundan doğuyor.

	err := mustErr(t, "")
	for _, secret := range []string{"gizli-kullanici", "gizli-sifre"} {
		if strings.Contains(err.Error(), secret) {
			t.Errorf("kimlik bilgisi hata mesajına yazıldı: %v", err)
		}
	}
}

func TestDevVerificationModeIsRefusedInProduction(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("APP_ENVIRONMENT", "production")
	t.Setenv("AUTH_VERIFICATION_MODE", "dev")
	t.Setenv("AUTH_COOKIE_SECURE", "true")

	// Açılmayan bir uygulama, herkesin herhangi bir adresle hesap açabildiği
	// bir uygulamadan iyidir (ADR-0030).
	err := mustErr(t, "")
	if !strings.Contains(err.Error(), "auth.verification_mode") {
		t.Errorf("hata auth.verification_mode'dan söz etmiyor: %v", err)
	}
}

func TestInsecureCookieIsRefusedInProduction(t *testing.T) {
	setRequiredEnv(t)
	smtpEnv(t)
	t.Setenv("APP_ENVIRONMENT", "production")
	t.Setenv("AUTH_VERIFICATION_MODE", "smtp")
	t.Setenv("AUTH_COOKIE_SECURE", "false")

	err := mustErr(t, "")
	if !strings.Contains(err.Error(), "auth.cookie_secure") {
		t.Errorf("hata auth.cookie_secure'dan söz etmiyor: %v", err)
	}
}

func TestDevVerificationModeIsAllowedInDevelopment(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("APP_ENVIRONMENT", "development")
	t.Setenv("AUTH_VERIFICATION_MODE", "dev")
	t.Setenv("AUTH_DEV_CODE", "11111")

	cfg, err := config.Load("")
	if err != nil {
		t.Fatalf("geliştirme ortamında dev modu reddedildi: %v", err)
	}
	if cfg.IsProduction() {
		t.Error("IsProduction geliştirme ortamında true döndü")
	}
}

func TestDevModeWithoutCodePreventsStartup(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("AUTH_VERIFICATION_MODE", "dev")
	t.Setenv("AUTH_DEV_CODE", "")

	// Kod koda gömülü olmadığı için yapılandırmadan gelmek ZORUNDA
	// (ADR-0030).
	err := mustErr(t, "")
	if !strings.Contains(err.Error(), "auth.dev_code") {
		t.Errorf("hata auth.dev_code'dan söz etmiyor: %v", err)
	}
}

func TestInvalidEnvironmentReturnsError(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("APP_ENVIRONMENT", "canli")

	err := mustErr(t, "")
	if !strings.Contains(err.Error(), "app.environment") {
		t.Errorf("hata app.environment'tan söz etmiyor: %v", err)
	}
}

func TestInvalidVerificationModeReturnsError(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("AUTH_VERIFICATION_MODE", "guvercin")

	err := mustErr(t, "")
	if !strings.Contains(err.Error(), "auth.verification_mode") {
		t.Errorf("hata auth.verification_mode'dan söz etmiyor: %v", err)
	}
}

func TestOutOfRangeBcryptCostReturnsError(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("AUTH_BCRYPT_COST", "99")

	// bcrypt'in kendi aralığı 4–31; dışına çıkan değer çalışma anında hata
	// veriyor. Açılışta yakalamak daha iyi.
	err := mustErr(t, "")
	if !strings.Contains(err.Error(), "auth.bcrypt_cost") {
		t.Errorf("hata auth.bcrypt_cost'tan söz etmiyor: %v", err)
	}
}

func TestZeroAuthDurationReturnsError(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("AUTH_ACCESS_TOKEN_TTL", "0s")
	t.Setenv("AUTH_REFRESH_TOKEN_TTL", "0s")
	t.Setenv("AUTH_VERIFICATION_CODE_TTL", "0s")
	t.Setenv("AUTH_VERIFICATION_MAX_ATTEMPTS", "0")

	err := mustErr(t, "")
	for _, name := range []string{
		"auth.access_token_ttl",
		"auth.refresh_token_ttl",
		"auth.verification_code_ttl",
		"auth.verification_max_attempts",
	} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("hata %q adını içermiyor: %v", name, err)
		}
	}
}
