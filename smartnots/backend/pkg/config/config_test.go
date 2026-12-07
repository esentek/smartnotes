// ROL:     COMPOSITION
//          pkg/config testleri.
// KALIP:   -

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

// setRequiredEnv, testlerin temiz başlangıç noktası: yalnız sır ve veritabanı
// adı verilir, geri kalan varsayılandan gelir.
func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("MONGO_URI", "mongodb://localhost:27017")
	t.Setenv("DATABASE_NAME", "smartnots_test")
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
	// yeterli olabilir (ADR-0029).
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
	// ayarların hiç uygulanmaması demek olurdu (ADR-0029).
	dir := writeConfigFile(t, "server:\n  addr: \":8080\"\n bozuk: [ girinti\n")

	err := mustErr(t, dir)
	if !strings.Contains(err.Error(), "config.yaml") {
		t.Errorf("hata config.yaml'dan söz etmiyor: %v", err)
	}
}

// --- Öncelik sırası ---

func TestEnvironmentOverridesFile(t *testing.T) {
	t.Setenv("MONGO_URI", "mongodb://localhost:27017")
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

	// config.yaml'a kasten bir sır yazıyoruz. Secrets alanı mapstructure:"-"
	// taşıdığı için bu değer struct'a DOLMAMALI (ADR-0029).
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
	t.Setenv("APP_VERSION", "1.2.3")
	t.Setenv("SERVER_ADDR", ":7001")
	t.Setenv("SERVER_REQUEST_TIMEOUT", "7s")
	t.Setenv("SERVER_SHUTDOWN_TIMEOUT", "8s")
	t.Setenv("DATABASE_NAME", "ezilen_ad")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_DEVELOPMENT", "true")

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
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s ezilemedi: %v, beklenen %v", c.name, c.got, c.want)
		}
	}
}
