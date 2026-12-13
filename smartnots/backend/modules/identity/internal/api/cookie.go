// ROL:     DRIVING ADAPTER
//          Oturum jetonlarını çereze yazan ve çerezi boşaltan yardımcılar.
//          Jeton bu dosyadan sonra HTTP'ye geçiyor; application katmanı çerez
//          diye bir şey bilmiyor (design → karar 6).
// KALIP:   -

package api

import (
	"time"

	"github.com/gofiber/fiber/v3"
)

// Çerez adları.
//
// Önek yok ve kısa: çerez adı her istekte ağdan geçiyor.
const (
	accessCookieName  = "snt_access"
	refreshCookieName = "snt_refresh"
)

// RefreshPath, yenileme ucunun TAM yolu.
//
// Yenileme çerezi YALNIZ bu yolda gönderiliyor. Sebebi: sıradan bir istekle
// birlikte ağa çıkmaması. Çıksaydı her isteğin günlüğünde, her ara
// sunucuda, her hata raporunda on beş günlük bir jeton dolaşırdı
// (ADR-0029).
const RefreshPath = "/api/v1/auth/refresh"

// cookieWriter, çerez ayarlarını taşıyan yazıcı.
type cookieWriter struct {
	// secure, çerezin Secure bayrağı. Yapılandırmadan geliyor çünkü Secure
	// çerez yalnız HTTPS üzerinden gidiyor ve geliştirme http://localhost'ta
	// koşuyor. Üretimde false olması pkg/config tarafından reddediliyor
	// (ADR-0029).
	secure bool
}

// writeSession, iki oturum çerezini de yazar.
//
// Üç bayrağın üçü de ZORUNLU:
//
//	HttpOnly          JavaScript jetona erişemiyor. Bir HTML enjeksiyonu
//	                  açığı oturumu çalamıyor (ADR-0027 kural 30).
//	Secure            Çerez şifresiz bağlantıdan gitmiyor.
//	SameSite=Strict   Başka bir siteden tetiklenen istek çerezi taşımıyor;
//	                  CSRF bu bayrakla kapanıyor.
func (w cookieWriter) writeSession(
	c fiber.Ctx,
	accessToken string, accessExpires time.Time,
	refreshToken string, refreshExpires time.Time,
) {
	c.Cookie(&fiber.Cookie{
		Name:     accessCookieName,
		Value:    accessToken,
		Path:     "/",
		Expires:  accessExpires,
		HTTPOnly: true,
		Secure:   w.secure,
		SameSite: fiber.CookieSameSiteStrictMode,
	})

	c.Cookie(&fiber.Cookie{
		Name:  refreshCookieName,
		Value: refreshToken,
		// Yol kısıtı: çerez yalnız yenileme ucuna gidiyor.
		Path:     RefreshPath,
		Expires:  refreshExpires,
		HTTPOnly: true,
		Secure:   w.secure,
		SameSite: fiber.CookieSameSiteStrictMode,
	})
}

// clearSession, iki çerezi de boşaltır.
//
// Boşaltmak, tarayıcıya "bu çerezin süresi geçmiş" demek: değer boş ve
// Expires geçmişte. Path'lerin yazarkenkiyle AYNI olması şart — farklı bir
// yolla gönderilen silme isteği tarayıcıda başka bir çereze karşılık gelir
// ve asıl çerez yerinde kalır.
func (w cookieWriter) clearSession(c fiber.Ctx) {
	past := time.Now().Add(-time.Hour)

	for name, path := range map[string]string{
		accessCookieName:  "/",
		refreshCookieName: RefreshPath,
	} {
		c.Cookie(&fiber.Cookie{
			Name:     name,
			Value:    "",
			Path:     path,
			Expires:  past,
			MaxAge:   -1,
			HTTPOnly: true,
			Secure:   w.secure,
			SameSite: fiber.CookieSameSiteStrictMode,
		})
	}
}

// readRefreshToken, yenileme jetonunu çerezden okur.
func readRefreshToken(c fiber.Ctx) string { return c.Cookies(refreshCookieName) }

// readAccessToken, erişim jetonunu önce çerezden, yoksa Authorization
// başlığından okur.
//
// SIRA ÖNEMLİ ve çerez önce geliyor. Tarayıcı çerezi kendisi ekliyor;
// başlığı ise sayfadaki JavaScript ekleyebilir. Başlık önce okunsaydı, bir
// HTML enjeksiyonu açığı kendi jetonunu başlığa koyup çerezdeki gerçek
// oturumu geçersiz kılabilirdi (spec → "İkisi birden geldiğinde").
func readAccessToken(c fiber.Ctx) string {
	if token := c.Cookies(accessCookieName); token != "" {
		return token
	}

	// Tarayıcı dışı istemciler için ikinci yol: masaüstü ve mobil istemci
	// çerez yönetmek zorunda kalmıyor (ADR-0029).
	const prefix = "Bearer "
	h := c.Get(fiber.HeaderAuthorization)
	if len(h) > len(prefix) && h[:len(prefix)] == prefix {
		return h[len(prefix):]
	}
	return ""
}
