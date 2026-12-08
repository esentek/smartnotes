// ROL:     COMPOSITION
//          Mimari kuralı gerçek ağaç üzerinde koşturur. Kuralın MANTIĞI
//          pkg/archcheck içinde; kuralın KENDİSİ burada — çünkü hangi katmanın
//          neyi import edemeyeceği bu projenin kararı, denetleyicinin değil
//          (ADR-0005).
// KALIP:   -

package modules_test

import (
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
