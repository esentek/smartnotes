// ROL:     DRIVING ADAPTER
//          Sağlık kontrolü uçları. İstemci sözleşmesinin sürümlenen parçası
//          DEĞİL; /api/v1 grubunun dışında dururlar (ADR-0016).
// KALIP:   -

package httpserver

import (
	"github.com/gofiber/fiber/v3"
)

// ReadyCheck, "istek alabilir durumda mıyım" sorusunu cevaplayan kontrol.
// Hata dönerse uç 503 verir ve hatanın metni yanıta GİRMEZ — iç ayrıntı
// sızdırmamak için yalnız hangi bileşenin hazır olmadığı bildirilir.
type ReadyCheck func(fiber.Ctx) error

// registerHealth, iki ayrı sağlık ucunu bağlar.
//
// İkisi niçin ayrı: "ayakta ama hazır değil" gerçek bir durumdur — açılışta
// index'ler kurulurken süreç ayaktadır ama istek kabul etmemelidir. Tek uç bu
// iki durumu ayırt edemez (ADR-0016).
//
// Hiçbiri kimlik doğrulaması istemez: izleme aracının kimlik taşıması
// gerekirdi ve kimlik altyapısı bozulduğunda sağlık ucu da cevap vermez hâle
// gelirdi.
func registerHealth(app *fiber.App, version string, ready ReadyCheck) {
	// Canlılık: süreç ayakta mı. Veritabanına ya da başka bir dış servise
	// BAKMAZ — baksa, veritabanı düştüğünde süreç ölmüş sanılırdı.
	app.Get("/health/live", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ayakta",
			"version": version,
		})
	})

	// Hazırlık: istek alabilir durumda mı. Her istekte gerçekten kontrol eder.
	//
	// Açılışta kurulduğunu bir bayrakta tutmak daha ucuz olurdu ama bayrak
	// yalnız açılışı yansıtır; oysa soru "şu an istek alabilir miyim". Bağlantı
	// sonradan koparsa bayrak yalan söyler (design.md → karar 6).
	app.Get("/health/ready", func(c fiber.Ctx) error {
		if ready == nil {
			return c.JSON(fiber.Map{"status": "hazir"})
		}
		if err := ready(c); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "hazir-degil",
				"reason": "veritabani",
			})
		}
		return c.JSON(fiber.Map{"status": "hazir"})
	})
}
