// ROL:     DRIVING ADAPTER
//          Erişim jetonunu okuyup doğrulayan ve kullanıcı kimliğini isteğin
//          context'ine koyan middleware. Jetonu gören TEK yer burası; notes
//          modülü jetonu hiç görmüyor (ADR-0013, design → karar 7).
// KALIP:   Chain of Responsibility (GoF, davranışsal)

package api

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"smartnots/modules/identity/internal/application"
	"smartnots/pkg/authctx"
	"smartnots/pkg/httpserver"
)

// RequireSession, oturum isteyen uçların önüne konan middleware.
//
// Kimliği context'e koyan taraf burası; sahiplik kontrolü onu context'ten
// okuyor. SIRA DEĞİŞTİRİLEMEZ: önce kimlik doğrulama, sonra sahiplik
// (ADR-0027 kural 4).
//
// Jeton başına VERİTABANINA GİDİLMİYOR: JWT'nin tek kazancı bu ve burada
// gerçekten alınıyor. Bedeli, çıkış yapmış bir kullanıcının elindeki erişim
// jetonunun kalan ömrü boyunca (en çok 15 dakika) geçerli kalması
// (ADR-0029).
func RequireSession(issuer application.TokenIssuer) fiber.Handler {
	return func(c fiber.Ctx) error {
		token := readAccessToken(c)
		if token == "" {
			return httpserver.WriteError(c, application.ErrNoSession())
		}

		userID, err := issuer.Verify(token)
		if err != nil {
			// İki hata AYRI dönüyor: istemci yalnız session_expired
			// görünce yenileme deniyor. Bozuk bir jeton da "süresi doldu"
			// deseydi istemci sonsuz yenileme denemesine girerdi
			// (design → karar 13).
			if errors.Is(err, application.ErrTokenExpired) {
				return httpserver.WriteError(c, application.ErrSessionExpired())
			}
			return httpserver.WriteError(c, application.ErrNoSession())
		}

		// Kimlik context'e konuyor. Handler'lar onu buradan okuyor, istek
		// gövdesinden DEĞİL — istemcinin verdiği bir kimliğe güvenilmez.
		c.SetContext(authctx.WithUserID(c.Context(), userID))
		return c.Next()
	}
}
