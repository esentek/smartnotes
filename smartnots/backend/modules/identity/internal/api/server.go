// ROL:     DRIVING ADAPTER
//          Modülün rota tablosu. Okuma ucu pkg/httpserver.Serve ile, jeton
//          döndüren uçlar Serve'ü saran ince bir çerez kabuğuyla bağlanıyor
//          (ADR-0007, design → karar 6).
// KALIP:   Adapter (GoF, yapısal)

package api

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/application/command"
	"smartnots/modules/identity/internal/application/query"
	"smartnots/pkg/apperr"
	"smartnots/pkg/httpserver"
)

// Commands, durum değiştiren use case'ler.
type Commands struct {
	RequestVerificationCode *command.RequestVerificationCodeHandler
	RequestPasswordReset    *command.RequestPasswordResetHandler
	ResetPassword           *command.ResetPasswordHandler
	Register                *command.RegisterHandler
	Login                   *command.LoginHandler
	RefreshSession          *command.RefreshSessionHandler
	Logout                  *command.LogoutHandler
	ChangePassword          *command.ChangePasswordHandler
	ChangeDisplayName       *command.ChangeDisplayNameHandler
}

// Queries, yalnız okuyan use case'ler.
type Queries struct {
	GetCurrentUser *query.GetCurrentUserHandler
}

// Handlers, modülün bütün use case'leri. module.go dolduruyor (ADR-0026).
type Handlers struct {
	Commands Commands
	Queries  Queries
}

// Options, rota tablosunun ihtiyaç duyduğu ayarlar.
type Options struct {
	Handlers       Handlers
	RequestTimeout time.Duration

	// CookieSecure, oturum çerezinin Secure bayrağı (ADR-0029).
	CookieSecure bool

	// Limits, giriş ve kod isteme uçlarının hız sınırı. Sıfır değer sınır
	// uygulamıyor; yalnız testler böyle çağırıyor.
	Limits Limiters
}

// Register, modülün rotalarını verilen gruba kaydeder.
//
// Grup /api/v1 köküne bağlı (ADR-0022). Oturum KORUMASI burada DEĞİL,
// main.go'daki tabloda: yeni bir korunan önek eklenince korumanın da aynı
// yerde görünmesi için (design → karar 1).
func Register(r fiber.Router, opts Options) {
	w := cookieWriter{secure: opts.CookieSecure}
	t := opts.RequestTimeout

	auth := r.Group("/auth")

	// Kod isteme ve giriş HIZ SINIRLI: şifre tahminini ve özüt maliyetinin
	// işlemciyi doldurmasını engelliyor (ADR-0027 kural 39).
	auth.Post("/verification-codes",
		opts.Limits.CodeRequests.middleware(),
		httpserver.Serve(opts.Handlers.Commands.RequestVerificationCode,
			fiber.StatusOK, t))

	// ŞİFREMİ UNUTTUM: iki adım, ikisi de oturum İSTEMİYOR — kullanıcının
	// oturumu zaten yok, şifresini bilmiyor.
	//
	// İkisi de kod isteme uçlarıyla AYNI hız sınırını kullanıyor: ikisi de
	// e-posta gönderiyor ve ikisi de özüt hesaplıyor, yani kötüye
	// kullanımın maliyeti aynı (ADR-0027 kural 39).
	auth.Post("/password-reset-codes",
		opts.Limits.CodeRequests.middleware(),
		httpserver.Serve(opts.Handlers.Commands.RequestPasswordReset,
			fiber.StatusOK, t))

	// Kod DOĞRULAMA ucu giriş sınırını kullanıyor: burada denenen şey bir
	// koddur ve kaba kuvvet riski girişinkiyle aynı.
	auth.Post("/password-reset",
		opts.Limits.Logins.middleware(),
		httpserver.Serve(opts.Handlers.Commands.ResetPassword,
			fiber.StatusOK, t))

	// Üç uç da jeton döndürüyor; üçü de çerez kabuğuyla bağlanıyor.
	auth.Post("/register",
		withCookies(opts.Handlers.Commands.Register, w, t, nil))

	auth.Post("/login",
		opts.Limits.Logins.middleware(),
		withCookies(opts.Handlers.Commands.Login, w, t, nil))

	// refresh ve logout erişim jetonu İSTEMİYOR: ikisi de erişim jetonunun
	// süresi dolmuşken çalışmak zorunda (design → karar 1). Jetonu çerezden
	// okuyup istek tipine koyan şey aşağıdaki fill fonksiyonları.
	auth.Post("/refresh", withCookies(opts.Handlers.Commands.RefreshSession, w, t,
		func(c fiber.Ctx, req *command.RefreshSessionRequest) {
			req.RefreshToken = readRefreshToken(c)
		}))

	auth.Post("/logout", withCookies(opts.Handlers.Commands.Logout, w, t,
		func(c fiber.Ctx, req *command.LogoutRequest) {
			req.RefreshToken = readRefreshToken(c)
		}))

	// ŞİFRE DEĞİŞTİRME /auth ALTINDA DEĞİL, /account altında — ve bu
	// bilinçli. main.go'daki koruma tablosu /api/v1/auth önekini KOMPLE
	// serbest bırakıyor, çünkü altındaki uçların hepsi oturumsuz çalışmak
	// zorunda. Bu uç oraya konsaydı tabloya bir istisna satırı girmesi
	// gerekirdi ve bir sonraki okuyan "auth serbest" kuralına bakıp ucun
	// korumasız olduğunu sanırdı. /account öneki tablonun VARSAYILAN
	// korumalı dalına düşüyor; yeni hesap uçları da oraya eklenecek.
	//
	// Çerez kabuğuyla bağlı çünkü işlem BÜTÜN oturumları silip isteği yapan
	// tarayıcı için yenisini açıyor: yeni jetonların çereze yazılması şart,
	// yoksa kullanıcı kendi işleminden sonra dışarı düşerdi.
	//
	// Giriş hız sınırını kullanıyor: burada da bir şifre deneniyor
	// (ADR-0027 kural 39).
	r.Post("/account/password",
		opts.Limits.Logins.middleware(),
		withCookies(opts.Handlers.Commands.ChangePassword, w, t, nil))

	// AD DEĞİŞTİRME de /account altında ve korumalı.
	//
	// Hız sınırı YOK, şifre uçlarından farklı olarak: burada denenen bir
	// sır değil. Sınır koymak kullanıcıyı adını düzeltirken engellerdi.
	r.Patch("/account/display-name",
		httpserver.Serve(opts.Handlers.Commands.ChangeDisplayName,
			fiber.StatusOK, t))

	// Korunan uçlar. Koruma main.go'daki tabloda kuruluyor.
	r.Get("/me", httpserver.Serve(
		opts.Handlers.Queries.GetCurrentUser, fiber.StatusOK, t))
}

// withCookies, jeton döndüren bir handler'ı çerez yazarak bağlar.
//
// Serve'ün KENDİSİNE dokunulmuyor: o bütün projenin ortak parçası ve tek bir
// modülün ihtiyacı için genişletilmesi onu kirletirdi (ADR-0007). Bunun
// yerine aynı işi yapan ince bir kabuk var — ve bu kabuk uç başına değil,
// DÖRT UÇ İÇİN BİR KEZ yazılıyor; ADR-0007'nin engellemek istediği şey
// uç başına tekrarlanan controller koduydu.
//
// Kabuğun Serve'den tek farkı iki satır: yanıt dönmeden önce çerezleri
// yazıyor ve istek tipine çerezden gelen jetonu koyabiliyor.
//
// fill, çerezden okunan değeri istek tipine yerleştiren isteğe bağlı adım.
// Gövdeden SONRA koşuyor: gövdeden gelen bir değer çerezi EZEMESİN diye.
// Ezebilseydi SameSite korumasının anlamı kalmazdı.
func withCookies[I any](
	h httpserver.Handler[I, application.SessionResponse],
	w cookieWriter,
	timeout time.Duration,
	fill func(fiber.Ctx, *I),
) fiber.Handler {
	return func(c fiber.Ctx) error {
		var req I

		// Gövde YALNIZCA varsa okunuyor: Fiber v3 gövdesiz bir istekte
		// Bind().Body() üzerinden hata döndürebiliyor.
		if len(c.Body()) > 0 {
			if err := c.Bind().Body(&req); err != nil {
				return httpserver.WriteError(c, apperr.Invalid(
					"request.invalid_body", "istek gövdesi okunamadı"))
			}
		}
		if fill != nil {
			fill(c, &req)
		}

		ctx, cancel := context.WithTimeout(c.Context(), timeout)
		defer cancel()

		resp, err := h.Handle(ctx, &req)
		if err != nil {
			return httpserver.WriteError(c, err)
		}

		if resp.AccessToken == "" && resp.RefreshToken == "" {
			// Çıkış: jeton yok, çerezler boşaltılıyor.
			w.clearSession(c)
		} else {
			w.writeSession(c,
				resp.AccessToken, resp.AccessExpiresAt,
				resp.RefreshToken, resp.RefreshExpiresAt)
		}

		// Jeton gövdeye DÜŞMÜYOR: SessionResponse'un jeton alanları
		// `json:"-"` taşıyor (ADR-0027 kural 30).
		return c.Status(fiber.StatusOK).JSON(resp)
	}
}
