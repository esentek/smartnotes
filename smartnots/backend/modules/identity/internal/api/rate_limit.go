// ROL:     DRIVING ADAPTER
//          Hız sınırını HTTP isteğine bağlayan middleware. Sınırın MANTIĞI
//          infrastructure/rate_limiter.go içinde; burada yalnız anahtarın
//          istekten nasıl çıkarıldığı var (design → karar 8).
// KALIP:   Chain of Responsibility (GoF, davranışsal)

package api

import (
	"encoding/json"

	"github.com/gofiber/fiber/v3"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/httpserver"
)

// Limiter, bir anahtar için izin verip vermediğini söyleyen şey.
//
// Arayüz BURADA tanımlı çünkü onu kullanan taraf burası; infrastructure
// tarafı onu import etmiyor, yalnız aynı imzaya sahip olduğu için örtük
// karşılıyor (ADR-0005).
type Limiter interface {
	Allow(key string) bool
}

// LimitPair, bir ucun iki sınırlayıcısı.
//
// E-POSTA VE KAYNAK ADRES BİRLİKTE gerekiyor: yalnız e-posta ile
// sınırlansaydı saldırgan her denemede farklı adres yazarak sınırı geçerdi;
// yalnız kaynak adresle sınırlansaydı ortak ağ arkasındaki masum
// kullanıcılar birbirini engellerdi (design → karar 8).
type LimitPair struct {
	ByEmail Limiter
	ByAddr  Limiter
}

// Limiters, hız sınırlı uçların sınırlayıcıları.
type Limiters struct {
	CodeRequests LimitPair
	Logins       LimitPair
}

// middleware, sınırı uygulayan fiber middleware'ini döner.
//
// İkisi de nil ise sınır uygulanmıyor ve istek doğrudan geçiyor — yalnız
// testler böyle kuruluyor. Üretimde module.go ikisini de dolduruyor.
func (p LimitPair) middleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		if p.ByAddr != nil && !p.ByAddr.Allow(c.IP()) {
			return httpserver.WriteError(c, application.ErrRateLimited())
		}
		if p.ByEmail != nil {
			if email := emailFromBody(c); email != "" {
				if !p.ByEmail.Allow(email) {
					return httpserver.WriteError(c, application.ErrRateLimited())
				}
			}
		}
		return c.Next()
	}
}

// emailFromBody, istek gövdesinden normalize edilmiş e-postayı okur.
//
// Gövde burada bir kez daha çözülüyor; Serve onu sonra yeniden çözecek.
// İki kez çözmek küçük bir bedel ama alternatifi, çözülmüş isteği
// middleware'den handler'a taşıyan bir mekanizma kurmaktı — hız sınırı için
// o karmaşıklığa değmez.
//
// Adres NORMALIZE ediliyor: "Omer@x.com" ile "omer@x.com" aynı sınıra
// düşmeli, yoksa saldırgan harf büyüklüğünü değiştirerek sınırı geçerdi.
func emailFromBody(c fiber.Ctx) string {
	body := c.Body()
	if len(body) == 0 {
		return ""
	}
	var payload struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		// Çözülemeyen gövde sınırlanmıyor; isteği Serve zaten reddedecek.
		return ""
	}
	return domain.NormalizeEmail(payload.Email)
}
