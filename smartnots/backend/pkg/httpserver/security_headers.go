// ROL:     DRIVING ADAPTER
//          Her yanıta güvenlik başlıklarını koyan middleware.
// KALIP:   Chain of Responsibility (GoF, davranışsal)

package httpserver

import "github.com/gofiber/fiber/v3"

// securityHeaders, tarayıcıya "bu yanıtla ne YAPMA" diyen başlıklar.
//
// HİÇBİRİ SUNUCUDA BİR ŞEY ENGELLEMİYOR; hepsi tarayıcıya verilen
// talimatlar. Sunucu tarafındaki korumaların (sahiplik, oturum, beyaz
// liste) yerine geçmezler, onların üstüne ikinci bir kat koyarlar.
func securityHeaders() fiber.Handler {
	return func(c fiber.Ctx) error {
		// nosniff: tarayıcı Content-Type'ı TAHMİN ETMESİN.
		//
		// EN ÖNEMLİSİ BU. Kullanıcının yüklediği resimler aynı kaynaktan
		// servis ediliyor (ADR-0033). Tarayıcı içeriğe bakıp "bu aslında
		// HTML" derse, yüklenen bir dosya sayfa gibi çalışır ve oturum
		// çerezi onun elinde olur.
		c.Set("X-Content-Type-Options", "nosniff")

		// Uygulama bir çerçevenin içine konamaz: tıklama hırsızlığı
		// (clickjacking) kapanıyor. Saldırgan kendi sayfasında bizi
		// görünmez bir çerçeveye alıp kullanıcıya farkında olmadan
		// düğmelerimize bastıramıyor.
		c.Set("X-Frame-Options", "DENY")

		// Referrer: başka siteye gidilirken TAM ADRES sızmasın. Not
		// adresleri kimlik taşıyor (`/n/<id>`); dış bir bağlantıya
		// tıklandığında o kimliğin karşı tarafın günlüğüne düşmesi
		// gerekmiyor.
		c.Set("Referrer-Policy", "same-origin")

		// Tarayıcı yeteneklerini kapatıyoruz: uygulama kamera, mikrofon
		// ya da konum istemiyor. İstemeyen bir uygulamanın bunları
		// kapatması, bir gün bir açık üzerinden istenmesini engelliyor.
		c.Set("Permissions-Policy",
			"camera=(), microphone=(), geolocation=(), payment=()")

		// CSP: sayfanın hangi kaynaktan ne yükleyebileceği.
		//
		// `script-src 'self'`: satır içi script ÇALIŞMIYOR. Bir HTML
		// enjeksiyonu açığı bulunsa bile enjekte edilen script koşmuyor.
		// İstemci derlenmiş dosyalardan yükleniyor, satır içi script
		// kullanmıyor — bu yüzden 'unsafe-inline' gerekmiyor.
		//
		// `style-src` 'unsafe-inline' TAŞIYOR ve bu bilinçli bir taviz:
		// React satır içi stil yazıyor ve onu kaldırmak istemciyi baştan
		// yazmayı gerektirirdi. Stil enjeksiyonunun zararı script
		// enjeksiyonunun yanında küçük.
		//
		// `frame-ancestors 'none'`: X-Frame-Options'ın modern karşılığı.
		// İkisi birden yazılıyor çünkü eski tarayıcılar CSP'nin bu
		// maddesini tanımıyor.
		c.Set("Content-Security-Policy",
			"default-src 'self'; "+
				"script-src 'self'; "+
				"style-src 'self' 'unsafe-inline'; "+
				"img-src 'self' data: blob:; "+
				"font-src 'self'; "+
				"connect-src 'self'; "+
				"object-src 'none'; "+
				"base-uri 'self'; "+
				"form-action 'self'; "+
				"frame-ancestors 'none'")

		return c.Next()
	}
}
