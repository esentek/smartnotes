// Mimari kuralı gerçek ağaç üzerinde koşturur. Kuralın MANTIĞI
// pkg/archcheck içinde; kuralın KENDİSİ burada — çünkü hangi katmanın
// neyi import edemeyeceği bu projenin kararı, denetleyicinin değil
// (ADR-0005).

package modules_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smartnots/pkg/archcheck"
)

// layerRules, projenin BAĞLAYICI import kuralları.
//
// Sıra önemli: eşleşen ilk kural uygulanır, dolayısıyla daha özel kural daha
// genelinden önce gelir.
//
// Hiçbir kurala girmeyen dosya denetlenmez; module.go gibi composition
// dosyaları bilerek dışarıda (ADR-0026).
func layerRules() []archcheck.LayerRule {
	return []archcheck.LayerRule{
		{
			// domain/ HİÇBİR ŞEY import etmez: üçüncü parti kütüphane yasak,
			// context de yasak — iptal ve zaman aşımı bir altyapı kaygısıdır,
			// iş kuralı değil (ADR-0005).
			Name:      "domain",
			Match:     archcheck.InLayer("domain"),
			Forbidden: archcheck.ForbidThirdParty("context"),
		},
		{
			// application/ dış dünyayı arayüzle görür: web çerçevesi,
			// veritabanı sürücüsü ve log buraya girmez (ADR-0005, ADR-0018).
			Name:  "application",
			Match: archcheck.InLayer("application"),
			Forbidden: archcheck.Combine(
				archcheck.ForbidPrefixes(map[string]string{
					"github.com/gofiber/fiber/v3":    "application katmanı web çerçevesi görmez",
					"go.mongodb.org/mongo-driver/v2": "application katmanı veritabanı sürücüsü görmez",
					"go.uber.org/zap":                "log kenarda yazılır, application'da değil",
					"smartnots/pkg/httpserver":       "inbound port örtük karşılanır, import edilmez",
					"smartnots/pkg/logger":           "application log yazmaz",
					"smartnots/pkg/mongodb":          "application veritabanı paketini görmez",

					// Jetonun NASIL üretildiği ve şifrenin NASIL özütlendiği
					// application'ın işi değil: o katman yalnız arayüzü
					// görüyor. Yasak olmasaydı imza algoritmasını sabitleyen
					// kod birden çok yere dağılabilir ve biri gözden kaçabilirdi
					// (ADR-0029, ADR-0027 kural 31).
					"github.com/golang-jwt/jwt/v5": "jeton üretimi infrastructure katmanında kalır",
					"golang.org/x/crypto":          "şifre özütü infrastructure katmanında kalır",
				}),
				forbidOutboundNetwork(),
			),
		},
		{
			// api/ HTTP'yi bilir ama veritabanını bilmez.
			Name:  "api",
			Match: archcheck.InLayer("api"),
			Forbidden: archcheck.Combine(
				archcheck.ForbidPrefixes(map[string]string{
					"go.mongodb.org/mongo-driver/v2": "api katmanı veritabanı sürücüsü görmez",
					"smartnots/pkg/mongodb":          "api katmanı veritabanı paketini görmez",
				}),
				forbidOutboundNetwork(),
			),
		},
		{
			// infrastructure/ sürücüyü kullanır; yasağı yalnız dışa ağ
			// çağrısı.
			Name:      "infrastructure",
			Match:     archcheck.InLayer("infrastructure"),
			Forbidden: forbidOutboundNetwork(),
		},
	}
}

// forbidOutboundNetwork, arka ucun internete çıkmasını engeller.
//
// Bu yasak ADR-0020'nin yaptırımı. İlk sürümde kullanıcının verdiği adrese
// sunucu gidiyordu (sayfa başlığı çekmek için) ve bu bir SSRF açığıydı. Özellik
// kaldırıldı; bir daha girmemesi için kural testle konuyor.
//
// net/http yasak: hem istemci hem sunucu bu pakette. Sunucu tarafı için Fiber
// kullanılıyor, dolayısıyla modules/ ağacında net/http'ye hiç ihtiyaç yok.
func forbidOutboundNetwork() func(string) (string, bool) {
	return archcheck.ForbidPrefixes(map[string]string{
		"net/http": "arka uç internete çıkmaz (ADR-0020); " +
			"sunucu tarafı için Fiber kullanılır",
		"net/url": "dışa ağ çağrısı yasak olduğu için adres çözümlemeye " +
			"ihtiyaç yok (ADR-0020)",
	})
}

// TestLayerRules, modules/ ağacındaki her dosyanın katman kurallarına
// uyduğunu doğrular (ADR-0005).
//
// Bu test ağaçta ne varsa onu denetler. Modül klasörü henüz açılmamışsa taranan
// dosya sayısı sıfır olur ve test boş geçer — bu yüzden sayı log'a yazılıyor,
// boş geçtiği GÖRÜNÜR olsun diye. Kuralın kendisinin çalıştığı
// pkg/archcheck testlerinde kanıtlanıyor.
func TestLayerRules(t *testing.T) {
	res, err := archcheck.ScanDir(".", layerRules())
	if err != nil {
		t.Fatalf("modules/ ağacı taranamadı: %v", err)
	}

	t.Logf("%d dosya tarandı", res.ScannedFiles)

	for _, v := range res.Violations {
		t.Errorf("mimari kural ihlali — %s", v)
	}
}

// smtpAllowedFile, `net/smtp` import etmesine izin verilen TEK dosya.
const smtpAllowedFile = "identity/internal/infrastructure/verification_sender_smtp.go"

// TestSMTPLivesInExactlyOneFile, ADR-0037'nin "tek hedef" sınırının
// nöbetçisi.
//
// ADR-0037 arka ucun TEK bir posta sunucusuna çıkmasına izin verdi.
// O izin, gönderimin tek bir yerde toplanmasına dayanıyor: ikinci bir dosya
// `net/smtp` import ederse "tek hedef" güvencesi okuyarak doğrulanamaz hâle
// gelir ve sınır sessizce genişler.
//
// `forbidOutboundNetwork` bunu yakalayamaz: o `net/http` ve `net/url` arıyor,
// `net/smtp` ikisi de değil.
func TestSMTPLivesInExactlyOneFile(t *testing.T) {
	var violations []string

	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		if strings.HasSuffix(path, "_test.go") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !strings.Contains(string(content), `"net/smtp"`) {
			return nil
		}

		if filepath.ToSlash(path) != smtpAllowedFile {
			violations = append(violations, filepath.ToSlash(path))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("ağaç taranamadı: %v", err)
	}

	if len(violations) > 0 {
		t.Errorf("net/smtp yalnız %s içinde geçmeli; ihlal: %v\n"+
			"ADR-0037 tek bir posta sunucusuna izin verdi ve o güvence "+
			"gönderimin tek dosyada toplanmasına dayanıyor.",
			smtpAllowedFile, violations)
	}

	// Dosyanın KENDİSİ hâlâ orada mı: taşınırsa ya da adı değişirse test
	// sessizce boş geçerdi ve nöbetçi görevini bırakırdı.
	if _, err := os.Stat(filepath.FromSlash(smtpAllowedFile)); err != nil {
		t.Errorf("izinli dosya bulunamadı (%s): %v — taşındıysa sabit "+
			"güncellenmeli", smtpAllowedFile, err)
	}
}
