// ROL:     COMPOSITION
//          identity modülünün composition root'u. Dışa açık TEK dosya:
//          main.go modülün internal/ ağacını Go'nun internal kuralı
//          yüzünden zaten import edemiyor (ADR-0004, ADR-0026).
// KALIP:   -

package identity

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"smartnots/modules/identity/internal/api"
	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/application/command"
	"smartnots/modules/identity/internal/application/query"
	"smartnots/modules/identity/internal/infrastructure"
	"smartnots/pkg/mongodb"
)

// Doğrulama gönderim modları (pkg/config'deki değerlerle aynı).
const (
	VerificationModeDev  = "dev"
	VerificationModeSMTP = "smtp"
)

// Hız sınırları (design → karar 8).
//
// Değerler burada SABİT, yapılandırmadan gelmiyor: her birinin ayrı bir
// ayara çevrilmesi sekiz ayar demek olurdu ve hiçbiri kurulum başına
// değişmiyor. Değişmesi gerektiğinde burası değişir ve karar görünür kalır.
var (
	// Kod isteme: aynı adrese 60 saniyede bir, günde beş.
	//
	// Günlük sınır ayrı bir sınırlayıcıyla değil, bu kovanın kapasitesiyle
	// yaklaşık olarak sağlanıyor: beş jetonluk kova, jetonlar 60 saniyede
	// bir doluyor. Tam "günde beş" değil ama amaç aynı — sınırsız gönderimi
	// engellemek.
	codeRequestPerEmail = infrastructure.Limit{Every: 60 * time.Second, Burst: 5}
	codeRequestPerAddr  = infrastructure.Limit{Every: 6 * time.Second, Burst: 10}

	// Giriş: adrese dakikada beş, kaynak adrese dakikada yirmi.
	loginPerEmail = infrastructure.Limit{Every: 12 * time.Second, Burst: 5}
	loginPerAddr  = infrastructure.Limit{Every: 3 * time.Second, Burst: 20}
)

// Options, modülün kurulumu için gereken her şey.
//
// main.go bunu dolduruyor ve modüle YALNIZ veritabanı, router ve ayarları
// veriyor; handler'ları modül kendisi kuruyor (ADR-0026).
type Options struct {
	DB     *mongo.Database
	Router fiber.Router

	RequestTimeout time.Duration

	AccessTokenTTL          time.Duration
	RefreshTokenTTL         time.Duration
	VerificationCodeTTL     time.Duration
	VerificationMaxAttempts int
	VerificationMode        string
	DevCode                 string

	// SMTP*, gerçek gönderim kipinin ayarları (ADR-0037).
	//
	// SMTPUsername ve SMTPPassword SIR: log'a yazılmaz, hata mesajında
	// geçmez (ADR-0027 kural 22).
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string
	CookieSecure bool
	BcryptCost   int

	// JWTSecret, erişim jetonunun imza anahtarı. SIR: log'a yazılmaz
	// (ADR-0027 kural 22).
	JWTSecret string
}

// Module, kurulmuş modül.
type Module struct {
	// Indexes, main.go'nun açılışta kuracağı index'ler. Modül onları
	// KENDİSİ kurmuyor: index kurulumu bütün modüller için tek yerde
	// koşuyor ve bitmeden istek kabul edilmiyor (ADR-0016).
	Indexes []mongodb.IndexSet

	// RequireSession, korunan uçların önüne konan middleware. main.go'daki
	// koruma tablosu bunu kullanıyor (design → karar 1).
	RequireSession fiber.Handler
}

// New, modülü kurar ve rotalarını kaydeder.
//
// Hata dönerse uygulama AÇILMIYOR. Yazılmamış bir gönderim modu, kısa bir
// imza anahtarı ya da aralık dışı bir özüt maliyeti burada patlıyor — ilk
// kullanıcı kayıt olmaya çalıştığında değil (ADR-0030, ADR-0016).
func New(opts Options) (*Module, error) {
	issuer, err := infrastructure.NewTokenIssuer(
		opts.JWTSecret, opts.AccessTokenTTL)
	if err != nil {
		return nil, fmt.Errorf("identity: jeton üreticisi kurulamadı: %w", err)
	}

	hasher, err := infrastructure.NewPasswordHasher(opts.BcryptCost)
	if err != nil {
		return nil, fmt.Errorf("identity: şifre özütleyicisi kurulamadı: %w", err)
	}

	sender, err := newSender(opts)
	if err != nil {
		return nil, fmt.Errorf("identity: doğrulama göndericisi kurulamadı: %w", err)
	}

	clock := infrastructure.NewClock()

	users := infrastructure.NewUserRepository(opts.DB)
	sessions := infrastructure.NewSessionRepository(opts.DB)
	verifications := infrastructure.NewVerificationRepository(opts.DB)

	handlers := api.Handlers{
		Commands: api.Commands{
			RequestVerificationCode: command.NewRequestVerificationCodeHandler(
				verifications, hasher, sender, clock, opts.VerificationCodeTTL),

			// ŞİFREMİ UNUTTUM iki handler'a devMode bayrağı veriyor:
			// akış geliştirme kipinde KAPALI, çünkü kod sabit olduğu için
			// kimse adresin sahibi olduğunu kanıtlamıyor (ADR-0030).
			RequestPasswordReset: command.NewRequestPasswordResetHandler(
				users, verifications, hasher, sender, clock,
				opts.VerificationCodeTTL,
				opts.VerificationMode == VerificationModeDev),

			ResetPassword: command.NewResetPasswordHandler(
				users, verifications, sessions, hasher, clock,
				opts.VerificationMaxAttempts,
				opts.VerificationMode == VerificationModeDev),
			Register: command.NewRegisterHandler(
				users, verifications, sessions, hasher, issuer, clock,
				opts.VerificationMaxAttempts, opts.RefreshTokenTTL),
			Login: command.NewLoginHandler(
				users, sessions, hasher, issuer, clock, opts.RefreshTokenTTL),
			RefreshSession: command.NewRefreshSessionHandler(
				users, sessions, issuer, clock, opts.RefreshTokenTTL),
			Logout: command.NewLogoutHandler(sessions),

			// ŞİFRE DEĞİŞTİRME oturum isteyen tek command. Koruması
			// main.go'daki tabloda: /auth öneki oturumsuz uçlar da
			// taşıdığı için koruma uç bazında kuruluyor.
			ChangeDisplayName: command.NewChangeDisplayNameHandler(users),

			ChangePassword: command.NewChangePasswordHandler(
				users, sessions, hasher, issuer, clock,
				opts.RefreshTokenTTL),
		},
		Queries: api.Queries{
			GetCurrentUser: query.NewGetCurrentUserHandler(users),
		},
	}

	api.Register(opts.Router, api.Options{
		Handlers:       handlers,
		RequestTimeout: opts.RequestTimeout,
		CookieSecure:   opts.CookieSecure,
		Limits:         newLimiters(clock),
	})

	return &Module{
		Indexes: []mongodb.IndexSet{
			infrastructure.UserIndexes(),
			infrastructure.SessionIndexes(),
			infrastructure.VerificationIndexes(),
		},
		RequireSession: api.RequireSession(issuer),
	}, nil
}

// newSender, yapılandırmadaki kipe göre göndericiyi seçer.
//
// KİP BURADA SEÇİLİYOR, use case'lerin içinde değil. Her yeni posta gönderen
// akışın aynı `if` ile başlaması gerekmesin diye (ADR-0030).
//
// smtp kipinde yapıcı BAĞLANTIYI DENİYOR ve kurulamıyorsa uygulama açılmıyor
// (ADR-0037).
func newSender(opts Options) (application.VerificationSender, error) {
	switch opts.VerificationMode {
	case VerificationModeDev:
		return infrastructure.NewDevVerificationSender(opts.DevCode)
	case VerificationModeSMTP:
		// Yapıcı BAĞLANTIYI DENİYOR: kurulamıyorsa burada hata dönüyor ve
		// uygulama açılmıyor (ADR-0037).
		return infrastructure.NewSMTPVerificationSender(
			infrastructure.SMTPAyarlari{
				Host:     opts.SMTPHost,
				Port:     opts.SMTPPort,
				Username: opts.SMTPUsername,
				Password: opts.SMTPPassword,
				From:     opts.SMTPFrom,
			})
	default:
		return nil, fmt.Errorf("bilinmeyen doğrulama modu: %q",
			opts.VerificationMode)
	}
}

// newLimiters, hız sınırlayıcılarını kurar.
func newLimiters(clock infrastructure.Clock) api.Limiters {
	return api.Limiters{
		CodeRequests: api.LimitPair{
			ByEmail: infrastructure.NewRateLimiter(codeRequestPerEmail, clock.Now),
			ByAddr:  infrastructure.NewRateLimiter(codeRequestPerAddr, clock.Now),
		},
		Logins: api.LimitPair{
			ByEmail: infrastructure.NewRateLimiter(loginPerEmail, clock.Now),
			ByAddr:  infrastructure.NewRateLimiter(loginPerAddr, clock.Now),
		},
	}
}
