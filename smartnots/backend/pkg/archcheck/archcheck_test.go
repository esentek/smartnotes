// ROL:     COMPOSITION
//          pkg/archcheck testleri.
//
//          Bu testler kritik: hiç ihlal yakalamayan bir denetleyici, olmayan
//          denetleyiciden KÖTÜDÜR, çünkü güven verir. Burada bilerek bozulmuş
//          uydurma ağaçlar kurulup ihlalin yakalandığı kanıtlanıyor
//          (ADR-0005, ADR-0019).
// KALIP:   -

package archcheck_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smartnots/pkg/archcheck"
)

// buildTree, verilen yol→içerik eşlemesinden geçici bir dosya ağacı kurar.
func buildTree(t *testing.T, files map[string]string) string {
	t.Helper()

	root := t.TempDir()
	for path, content := range files {
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("klasör açılamadı: %v", err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("dosya yazılamadı: %v", err)
		}
	}
	return root
}

// testRules, MEKANİZMAYI sınamak için kurulmuş örnek kural kümesi.
//
// Projenin bağlayıcı kuralları burada DEĞİL, modules/arch_test.go içindedir;
// bu paket alan bilgisi taşımaz (ADR-0005). Buradaki kümenin işi, eşleştirme ve
// yasaklama mekanizmasının çalıştığını uydurma ağaçlar üzerinde kanıtlamak.
// Gerçek kuralların gerçek ağaçta geçtiğini modules/arch_test.go kanıtlıyor.
func testRules() []archcheck.LayerRule {
	return []archcheck.LayerRule{
		{
			Name:      "domain",
			Match:     archcheck.InLayer("domain"),
			Forbidden: archcheck.ForbidThirdParty("context"),
		},
		{
			Name:  "application",
			Match: archcheck.InLayer("application"),
			Forbidden: archcheck.ForbidPrefixes(map[string]string{
				"github.com/gofiber/fiber/v3":    "application katmanı web çerçevesi görmez",
				"go.mongodb.org/mongo-driver/v2": "application katmanı veritabanı sürücüsü görmez",
				"go.uber.org/zap":                "log kenarda yazılır, application'da değil",
			}),
		},
		{
			Name:  "api",
			Match: archcheck.InLayer("api"),
			Forbidden: archcheck.ForbidPrefixes(map[string]string{
				"go.mongodb.org/mongo-driver/v2": "api katmanı veritabanı sürücüsü görmez",
			}),
		},
	}
}

func TestCleanTreeHasNoViolations(t *testing.T) {
	root := buildTree(t, map[string]string{
		"notes/internal/domain/note.go": `package domain

import (
	"errors"
	"strings"
)

var _ = errors.New
var _ = strings.TrimSpace
`,
		"notes/internal/application/note_repository.go": `package application

import "context"

type NoteRepository interface{ Ping(context.Context) error }
`,
		"notes/internal/api/server.go": `package api

import "github.com/gofiber/fiber/v3"

var _ fiber.Router
`,
		"notes/internal/infrastructure/note_repository.go": `package infrastructure

import "go.mongodb.org/mongo-driver/v2/mongo"

var _ *mongo.Database
`,
	})

	res, err := archcheck.ScanDir(root, testRules())
	if err != nil {
		t.Fatalf("tarama başarısız: %v", err)
	}
	if res.ScannedFiles != 4 {
		t.Errorf("taranan dosya = %d, beklenen 4", res.ScannedFiles)
	}
	if len(res.Violations) != 0 {
		t.Errorf("temiz ağaçta ihlal bulundu: %v", res.Violations)
	}
}

func TestDomainCannotImportThirdParty(t *testing.T) {
	root := buildTree(t, map[string]string{
		"notes/internal/domain/note.go": `package domain

import "go.mongodb.org/mongo-driver/v2/bson"

var _ bson.M
`,
	})

	res, err := archcheck.ScanDir(root, testRules())
	if err != nil {
		t.Fatalf("tarama başarısız: %v", err)
	}
	if len(res.Violations) != 1 {
		t.Fatalf("ihlal sayısı = %d, beklenen 1 (%v)", len(res.Violations), res.Violations)
	}
	v := res.Violations[0]
	if v.Layer != "domain" {
		t.Errorf("katman = %q, beklenen domain", v.Layer)
	}
	if !strings.Contains(v.Import, "mongo-driver") {
		t.Errorf("import = %q", v.Import)
	}
}

func TestDomainCannotImportContext(t *testing.T) {
	// context standart kütüphane ama iptal ve zaman aşımı bir altyapı
	// kaygısıdır; domain'e girmez (ADR-0005).
	root := buildTree(t, map[string]string{
		"notes/internal/domain/note.go": `package domain

import "context"

var _ = context.Background
`,
	})

	res, err := archcheck.ScanDir(root, testRules())
	if err != nil {
		t.Fatalf("tarama başarısız: %v", err)
	}
	if len(res.Violations) != 1 {
		t.Fatalf("context ihlali yakalanmadı: %v", res.Violations)
	}
	if res.Violations[0].Import != "context" {
		t.Errorf("import = %q, beklenen context", res.Violations[0].Import)
	}
}

func TestDomainCanImportStandardLibrary(t *testing.T) {
	root := buildTree(t, map[string]string{
		"notes/internal/domain/note.go": `package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

var (
	_ = errors.New
	_ = fmt.Sprintf
	_ = strings.TrimSpace
	_ = time.Now
	_ = unicode.IsLetter
)
`,
	})

	res, err := archcheck.ScanDir(root, testRules())
	if err != nil {
		t.Fatalf("tarama başarısız: %v", err)
	}
	if len(res.Violations) != 0 {
		t.Errorf("stdlib import'u ihlal sayıldı: %v", res.Violations)
	}
}

func TestApplicationCannotImportFiberOrDriver(t *testing.T) {
	root := buildTree(t, map[string]string{
		"notes/internal/application/command/create_note_handler.go": `package command

import (
	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	_ fiber.Router
	_ *mongo.Database
)
`,
	})

	res, err := archcheck.ScanDir(root, testRules())
	if err != nil {
		t.Fatalf("tarama başarısız: %v", err)
	}
	if len(res.Violations) != 2 {
		t.Fatalf("ihlal sayısı = %d, beklenen 2 (%v)", len(res.Violations), res.Violations)
	}
	for _, v := range res.Violations {
		if v.Layer != "application" {
			t.Errorf("katman = %q, beklenen application", v.Layer)
		}
	}
}

func TestTestFilesAreNotScanned(t *testing.T) {
	// Testler httptest, testcontainers gibi yardımcıları kullanmak zorunda ve
	// bir test dosyasının import'u paketin üretim bağımlılığını değiştirmiyor.
	root := buildTree(t, map[string]string{
		"notes/internal/domain/note_test.go": `package domain_test

import "go.mongodb.org/mongo-driver/v2/bson"

var _ bson.M
`,
	})

	res, err := archcheck.ScanDir(root, testRules())
	if err != nil {
		t.Fatalf("tarama başarısız: %v", err)
	}
	if res.ScannedFiles != 0 {
		t.Errorf("test dosyası taranmış: %d", res.ScannedFiles)
	}
	if len(res.Violations) != 0 {
		t.Errorf("test dosyasında ihlal bildirildi: %v", res.Violations)
	}
}

func TestFileMatchingNoRuleIsNotChecked(t *testing.T) {
	// module.go hiçbir katmana ait değil; composition dosyası ve her şeyi
	// import etmesi gerekiyor (ADR-0026).
	root := buildTree(t, map[string]string{
		"notes/module.go": `package notes

import (
	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	_ fiber.Router
	_ *mongo.Database
)
`,
	})

	res, err := archcheck.ScanDir(root, testRules())
	if err != nil {
		t.Fatalf("tarama başarısız: %v", err)
	}
	if res.ScannedFiles != 1 {
		t.Errorf("taranan dosya = %d, beklenen 1", res.ScannedFiles)
	}
	if len(res.Violations) != 0 {
		t.Errorf("composition dosyasında ihlal bildirildi: %v", res.Violations)
	}
}

func TestViolationsAreSorted(t *testing.T) {
	// Sıralı olmaları, test çıktısının koşudan koşuya değişmemesi için.
	root := buildTree(t, map[string]string{
		"b/internal/domain/x.go": `package domain

import "go.uber.org/zap"

var _ *zap.Logger
`,
		"a/internal/domain/y.go": `package domain

import "go.uber.org/zap"

var _ *zap.Logger
`,
	})

	res, err := archcheck.ScanDir(root, testRules())
	if err != nil {
		t.Fatalf("tarama başarısız: %v", err)
	}
	if len(res.Violations) != 2 {
		t.Fatalf("ihlal sayısı = %d, beklenen 2", len(res.Violations))
	}
	if res.Violations[0].File > res.Violations[1].File {
		t.Errorf("ihlaller sıralı değil: %v", res.Violations)
	}
}

func TestMalformedGoFileReturnsError(t *testing.T) {
	// Çözümlenemeyen bir dosya sessizce atlanmamalı: atlanırsa o dosyadaki
	// ihlal görünmez olur.
	root := buildTree(t, map[string]string{
		"notes/internal/domain/bozuk.go": "bu gecerli go degil {{{",
	})

	if _, err := archcheck.ScanDir(root, testRules()); err == nil {
		t.Fatal("bozuk dosya için hata beklenirken nil döndü")
	}
}

func TestIsThirdParty(t *testing.T) {
	cases := map[string]bool{
		"strings":                        false,
		"errors":                         false,
		"net/http":                       false,
		"crypto/subtle":                  false,
		"github.com/gofiber/fiber/v3":    true,
		"go.uber.org/zap":                true,
		"go.mongodb.org/mongo-driver/v2": true,
		"golang.org/x/crypto/bcrypt":     true,
	}
	for path, expected := range cases {
		if got := archcheck.IsThirdParty(path); got != expected {
			t.Errorf("IsThirdParty(%q) = %v, beklenen %v", path, got, expected)
		}
	}
}

func TestForbidPrefixesMatchesExactAndSubPaths(t *testing.T) {
	f := archcheck.ForbidPrefixes(map[string]string{
		"net/http": "dışa ağ çağrısı yasak",
	})

	if _, yasak := f("net/http"); !yasak {
		t.Error("full eşleşme yakalanmadı")
	}
	if _, yasak := f("net/http/httptest"); !yasak {
		t.Error("alt path yakalanmadı")
	}
	// Önek benzeri ama farklı bir paket yanlışlıkla yakalanmamalı.
	if _, yasak := f("net/httpx"); yasak {
		t.Error("net/httpx yanlışlıkla yasaklandı")
	}
}
