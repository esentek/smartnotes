// ROL:     COMPOSITION
//          Katman kuralını bir dosya ağacı üzerinde koşturan denetleyici.
//          ALAN BİLGİSİ TAŞIMAZ: hangi katmanın neyi import edemeyeceğini
//          kural olarak dışarıdan alır. Kuralı modules/arch_test.go verir
//          (ADR-0005).
// KALIP:   Strategy (GoF, davranışsal)

package archcheck

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// LayerRule, bir katmanın import kuralı.
//
// Match, bir dosyanın bu katmana ait olup olmadığını söyler. Forbidden, o
// katmanda yasaklı bir import yolu görürse gerekçeyi döner.
type LayerRule struct {
	// Name, insan okunur katman adı. İhlal mesajında görünür.
	Name string

	// Match, dosya yolunun bu katmana ait olup olmadığını söyler. Yol eğik
	// çizgiyle normalize edilmiş ve tarama köküne göreli olarak verilir.
	Match func(relPath string) bool

	// Forbidden, import yolu yasaklıysa gerekçeyi ve true döner.
	Forbidden func(importPath string) (reason string, forbidden bool)
}

// Violation, tek bir kural ihlali.
type Violation struct {
	File   string
	Layer  string
	Import string
	Reason string
}

func (v Violation) String() string {
	return fmt.Sprintf("%s (%s katmanı) %q import ediyor: %s",
		v.File, v.Layer, v.Import, v.Reason)
}

// Result, bir taramanın sonucu.
type Result struct {
	// ScannedFiles, incelenen dosya sayısı. Çağıran tarafın bunu log'a
	// yazması bekleniyor: sıfır dosya tarayan bir denetleyici hiçbir şeyi
	// denetlemiyor demektir ve bunun görünür olması gerekir.
	ScannedFiles int

	// Violations, bulunan ihlaller. Dosya adına göre sıralı.
	Violations []Violation
}

// ScanDir, root altındaki Go dosyalarını tarar ve verilen kurallara aykırı
// import'ları bulur.
//
// Test dosyaları (_test.go) taranmaz. Kural üretim kodunun bağımlılık yönüyle
// ilgili; testler httptest, testcontainers gibi yardımcıları kullanmak zorunda
// ve bir test dosyasının import'u paketin kendi bağımlılığını değiştirmiyor.
//
// vendor/ ve nokta ile başlayan klasörler atlanır.
func ScanDir(root string, rules []LayerRule) (Result, error) {
	var res Result

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == "vendor" || (strings.HasPrefix(name, ".") && name != "." && name != "..") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		rel, relPathErr := filepath.Rel(root, path)
		if relPathErr != nil {
			return fmt.Errorf("%s için göreli path bulunamadı: %w", path, relPathErr)
		}
		rel = filepath.ToSlash(rel)

		rule, matched := matchRule(rel, rules)
		res.ScannedFiles++
		if !matched {
			// Hiçbir kurala girmeyen dosya denetlenmez; module.go ve
			// arch_test.go gibi composition dosyaları böyle.
			return nil
		}

		imports, importErr := importsOf(path)
		if importErr != nil {
			return importErr
		}
		for _, path := range imports {
			if reason, forbidden := rule.Forbidden(path); forbidden {
				res.Violations = append(res.Violations, Violation{
					File:   rel,
					Layer:  rule.Name,
					Import: path,
					Reason: reason,
				})
			}
		}
		return nil
	})
	if err != nil {
		return Result{}, err
	}

	sort.Slice(res.Violations, func(i, j int) bool {
		if res.Violations[i].File != res.Violations[j].File {
			return res.Violations[i].File < res.Violations[j].File
		}
		return res.Violations[i].Import < res.Violations[j].Import
	})
	return res, nil
}

// matchRule, dosyaya uyan İLK kuralı döner. Sıra önemli: daha özel kural daha
// genelinden önce verilmelidir.
func matchRule(relPath string, rules []LayerRule) (LayerRule, bool) {
	for _, k := range rules {
		if k.Match != nil && k.Match(relPath) {
			return k, true
		}
	}
	return LayerRule{}, false
}

// importsOf, bir Go dosyasının import yollarını döner.
//
// Yalnız import bloğu okunur (parser.ImportsOnly): gövdeyi çözümlemeye gerek
// yok ve bu tarama hızlı tutuyor.
func importsOf(path string) ([]string, error) {
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		return nil, fmt.Errorf("%s çözümlenemedi: %w", path, err)
	}

	paths := make([]string, 0, len(parsed.Imports))
	for _, imp := range parsed.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return nil, fmt.Errorf("%s içindeki import yolu okunamadı: %w", path, err)
		}
		paths = append(paths, path)
	}
	return paths, nil
}

// --- Kural yazarken işe yarayan yardımcılar ---

// InLayer, yol içinde /<name>/ geçen dosyaları eşleştiren bir Match üretir.
//
// Örnek: InLayer("domain") → "notes/internal/domain/note.go" eşleşir.
func InLayer(name string) func(string) bool {
	segment := "/" + name + "/"
	return func(relPath string) bool {
		return strings.Contains("/"+relPath, segment)
	}
}

// IsThirdParty, bir import yolunun üçüncü parti olup olmadığını söyler.
//
// Ölçüt Go'nun kendi kuralı: standart kütüphane paketlerinin ilk yol
// parçasında nokta YOKTUR (strings, errors, net/http), üçüncü parti
// paketlerinde vardır (github.com/..., go.uber.org/...).
//
// Bu tek ölçüt sayesinde domain/ için beyaz liste tutmak gerekmiyor: yeni bir
// standart kütüphane paketi kullanıldığında listeye ekleme yapılması
// gerekmiyor (design.md → karar 2).
func IsThirdParty(importPath string) bool {
	first := importPath
	if i := strings.Index(importPath, "/"); i >= 0 {
		first = importPath[:i]
	}
	return strings.Contains(first, ".")
}

// ForbidThirdParty, üçüncü parti her paketi ve ek olarak verilen standart
// kütüphane paketlerini yasaklayan bir Forbidden üretir.
//
// domain/ katmanı için kullanılır: hiçbir dış kütüphane, artı "context" gibi
// altyapı kaygısı taşıyan stdlib paketleri.
func ForbidThirdParty(alsoForbidden ...string) func(string) (string, bool) {
	extra := make(map[string]struct{}, len(alsoForbidden))
	for _, p := range alsoForbidden {
		extra[p] = struct{}{}
	}
	return func(importPath string) (string, bool) {
		if IsThirdParty(importPath) {
			return "bu katman üçüncü parti kütüphane import edemez", true
		}
		if _, ok := extra[importPath]; ok {
			return "bu katman bu standart kütüphane paketini import edemez", true
		}
		return "", false
	}
}

// ForbidPrefixes, verilen önekle başlayan import'ları yasaklayan bir Forbidden
// üretir. Her önek için ayrı gerekçe verilir.
func ForbidPrefixes(prefixes map[string]string) func(string) (string, bool) {
	// Haritada gezinme sırası rastgele olduğu için önekleri sıralıyoruz:
	// aynı import iki öneke uyarsa hep aynı gerekçe dönsün.
	prefixList := make([]string, 0, len(prefixes))
	for p := range prefixes {
		prefixList = append(prefixList, p)
	}
	sort.Strings(prefixList)

	return func(importPath string) (string, bool) {
		for _, prefix := range prefixList {
			if importPath == prefix || strings.HasPrefix(importPath, prefix+"/") {
				return prefixes[prefix], true
			}
		}
		return "", false
	}
}

// Combine, birden fazla Forbidden'ı sırayla dener. İlk yasak kazanır.
func Combine(fs ...func(string) (string, bool)) func(string) (string, bool) {
	return func(importPath string) (string, bool) {
		for _, f := range fs {
			if reason, forbidden := f(importPath); forbidden {
				return reason, true
			}
		}
		return "", false
	}
}
