// api/ testlerinin paylaştığı kurulum. Testler GERÇEK HTTP
// isteğiyle koşuyor: çerez başlıkları ve koruma davranışı ancak
// böyle sınanabilir (ADR-0019).

package api_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"smartnots/modules/identity/internal/api"
	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/application/command"
	"smartnots/modules/identity/internal/application/query"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
)

const (
	testTimeout    = 2 * time.Second
	testRefreshTTL = 360 * time.Hour
	testAccessTTL  = 15 * time.Minute
	testDevCode    = "11111"
)

// --- Sahteler ---
//
// ELLE yazılıyor (ADR-0019). Bu paketin testleri HTTP katmanını sınıyor;
// altındaki depoların gerçek olmasına gerek yok.

type clock struct {
	mu  sync.Mutex
	now time.Time
}

func newClock() *clock {
	return &clock{now: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

type userRepo struct {
	mu      sync.Mutex
	byID    map[string]domain.User
	byEmail map[string]string
	seq     int
}

func newUserRepo() *userRepo {
	return &userRepo{byID: map[string]domain.User{}, byEmail: map[string]string{}}
}

func (r *userRepo) Create(_ context.Context, u domain.User) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byEmail[u.Email]; ok {
		return "", apperr.Conflict("user.email_taken", "adres kayıtlı")
	}
	r.seq++
	id := "kullanici-" + itoa(r.seq)
	u.ID = id
	r.byID[id] = u
	r.byEmail[u.Email] = id
	return id, nil
}

func (r *userRepo) FindByEmail(_ context.Context, email string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id, ok := r.byEmail[email]
	if !ok {
		return domain.User{}, apperr.NotFound("user.not_found", "yok")
	}
	return r.byID[id], nil
}

func (r *userRepo) FindByID(_ context.Context, id string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byID[id]
	if !ok {
		return domain.User{}, apperr.NotFound("user.not_found", "yok")
	}
	return u, nil
}

// UpdateDisplayName, hesabın görünen adını değiştirir.
func (r *userRepo) UpdateDisplayName(_ context.Context, userID, name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byID[userID]
	if !ok {
		return apperr.NotFound("user.not_found", "yok")
	}
	u.DisplayName = name
	r.byID[userID] = u
	return nil
}

func (r *userRepo) UpdatePassword(_ context.Context, userID, hash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byID[userID]
	if !ok {
		return apperr.NotFound("user.not_found", "yok")
	}
	u.PasswordHash = hash
	r.byID[userID] = u
	return nil
}

type sessionRepo struct {
	mu   sync.Mutex
	rows map[string]domain.Session
}

func newSessionRepo() *sessionRepo {
	return &sessionRepo{rows: map[string]domain.Session{}}
}

func (r *sessionRepo) Create(_ context.Context, s domain.Session) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[s.ID] = s
	return nil
}

func (r *sessionRepo) FindByID(_ context.Context, id string) (domain.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.rows[id]
	if !ok {
		return domain.Session{}, apperr.NotFound("session.not_found", "yok")
	}
	return s, nil
}

func (r *sessionRepo) MarkUsed(_ context.Context, id string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.rows[id]
	if !ok {
		return apperr.NotFound("session.not_found", "yok")
	}
	an := at
	s.UsedAt = &an
	r.rows[id] = s
	return nil
}

func (r *sessionRepo) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.rows[id]; !ok {
		return apperr.NotFound("session.not_found", "yok")
	}
	delete(r.rows, id)
	return nil
}

func (r *sessionRepo) DeleteAllForUser(_ context.Context, userID string) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for id, s := range r.rows {
		if s.UserID == userID {
			delete(r.rows, id)
			n++
		}
	}
	return n, nil
}

func (r *sessionRepo) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.rows)
}

type verificationRepo struct {
	mu   sync.Mutex
	rows map[string]domain.Verification
}

func newVerificationRepo() *verificationRepo {
	return &verificationRepo{rows: map[string]domain.Verification{}}
}

// Upsert, aynı adres VE AMACA ait kaydın ÜZERİNE yazar: yeni kod o amaca
// ait eskisini geçersiz kılıyor, ötekini etkilemiyor (ADR-0030).
func (r *verificationRepo) Upsert(_ context.Context, v domain.Verification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[v.Purpose+":"+v.Email] = v
	return nil
}

func (r *verificationRepo) Find(
	_ context.Context, email, purpose string,
) (domain.Verification, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.rows[purpose+":"+email]
	if !ok {
		return domain.Verification{}, apperr.NotFound("verification.not_found", "yok")
	}
	return v, nil
}

func (r *verificationRepo) IncrementAttempts(
	_ context.Context, email, purpose string,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := purpose + ":" + email
	v, ok := r.rows[key]
	if !ok {
		return apperr.NotFound("verification.not_found", "yok")
	}
	v.Attempts++
	r.rows[key] = v
	return nil
}

func (r *verificationRepo) Delete(_ context.Context, email, purpose string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.rows, purpose+":"+email)
	return nil
}

type hasher struct{}

func (hasher) Hash(plain string) (string, error) { return "ozut:" + plain, nil }
func (hasher) Compare(hash, plain string) bool   { return hash == "ozut:"+plain }

// issuer, jetonu açık metin olarak üreten sahte üretici.
//
// Jeton "erisim:<kullanıcı>" biçiminde — testin çerezdeki değeri okuyup
// hangi kullanıcıya ait olduğunu görebilmesi için.
type issuer struct {
	mu      sync.Mutex
	expired map[string]bool
	invalid map[string]bool
}

func newIssuer() *issuer {
	return &issuer{expired: map[string]bool{}, invalid: map[string]bool{}}
}

func (i *issuer) Issue(userID string, now time.Time) (string, time.Time, error) {
	return "erisim:" + userID, now.Add(testAccessTTL), nil
}

func (i *issuer) Verify(token string) (string, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.expired[token] {
		return "", application.ErrTokenExpired
	}
	if i.invalid[token] || !strings.HasPrefix(token, "erisim:") {
		return "", application.ErrTokenInvalid
	}
	return strings.TrimPrefix(token, "erisim:"), nil
}

func (i *issuer) expire(token string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.expired[token] = true
}

// sender, geliştirme göndericisinin taklidi: kodu sabit koda çeviriyor.
type sender struct{}

func (sender) Send(_ context.Context, _, _ string) (string, string, error) {
	return testDevCode, testDevCode, nil
}

// alwaysDeny, her isteği reddeden sınırlayıcı.
type alwaysDeny struct{}

func (alwaysDeny) Allow(string) bool { return false }

// --- Uygulama kurulumu ---

type testApp struct {
	app           *fiber.App
	users         *userRepo
	sessions      *sessionRepo
	issuer        *issuer
	verifications *verificationRepo
	clock         *clock
}

// newApp, modülün rotalarını gerçek bir Fiber uygulamasına bağlar.
//
// Koruma main.go'daki tabloda kuruluyor; burada onun küçük bir kopyası var
// (design → karar 1). Kopyanın kendisi main_test.go'da ayrıca sınanıyor.
func newApp(t *testing.T, limits api.Limiters) *testApp {
	t.Helper()
	return newAppWithSecure(t, limits, true)
}

// newAppWithSecure, çerez Secure bayrağı verilen değerde olan uygulama kurar.
func newAppWithSecure(t *testing.T, limits api.Limiters, secure bool) *testApp {
	t.Helper()

	harness := &testApp{
		users:         newUserRepo(),
		sessions:      newSessionRepo(),
		verifications: newVerificationRepo(),
		issuer:        newIssuer(),
		clock:         newClock(),
	}
	h := hasher{}

	handlers := api.Handlers{
		Commands: api.Commands{
			RequestVerificationCode: command.NewRequestVerificationCodeHandler(
				harness.verifications, h, sender{}, harness.clock, 10*time.Minute),

			// devMode=false: bu testler akışın AÇIK hâlini sınıyor.
			RequestPasswordReset: command.NewRequestPasswordResetHandler(
				harness.users, harness.verifications, h, sender{}, harness.clock,
				10*time.Minute, false),
			ResetPassword: command.NewResetPasswordHandler(
				harness.users, harness.verifications, harness.sessions, h, harness.clock,
				5, false),
			Register: command.NewRegisterHandler(
				harness.users, harness.verifications, harness.sessions, h, harness.issuer,
				harness.clock, 5, testRefreshTTL),
			Login: command.NewLoginHandler(
				harness.users, harness.sessions, h, harness.issuer, harness.clock, testRefreshTTL),
			RefreshSession: command.NewRefreshSessionHandler(
				harness.users, harness.sessions, harness.issuer, harness.clock, testRefreshTTL),
			Logout:            command.NewLogoutHandler(harness.sessions),
			ChangeDisplayName: command.NewChangeDisplayNameHandler(harness.users),
			ChangePassword: command.NewChangePasswordHandler(
				harness.users, harness.sessions, h, harness.issuer, harness.clock,
				testRefreshTTL),
		},
		Queries: api.Queries{
			GetCurrentUser: query.NewGetCurrentUserHandler(harness.users),
		},
	}

	harness.app = fiber.New()
	v1 := harness.app.Group("/api/v1")

	// Koruma tablosu: /api/v1/auth serbest, geri kalanı oturum ister.
	v1.Use(func(c fiber.Ctx) error {
		if strings.HasPrefix(c.Path(), "/api/v1/auth") {
			return c.Next()
		}
		return api.RequireSession(harness.issuer)(c)
	})

	api.Register(v1, api.Options{
		Handlers:       handlers,
		RequestTimeout: testTimeout,
		CookieSecure:   secure,
		Limits:         limits,
	})
	return harness
}

// --- İstek yardımcıları ---

// do, bir istek gönderir ve yanıtı döner.
func (harness *testApp) do(t *testing.T, method, path, body string, cookies ...*http.Cookie) *http.Response {
	t.Helper()

	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	}
	for _, c := range cookies {
		r.AddCookie(c)
	}

	res, err := harness.app.Test(r, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("istek başarısız: %v", err)
	}
	return res
}

// bodyOf, yanıt gövdesini dizge olarak döner.
func bodyOf(t *testing.T, res *http.Response) string {
	t.Helper()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("gövde okunamadı: %v", err)
	}
	_ = res.Body.Close()
	return string(raw)
}

// errorCode, hata yanıtındaki kodu döner.
func errorCode(t *testing.T, res *http.Response) string {
	t.Helper()
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal([]byte(bodyOf(t, res)), &payload); err != nil {
		t.Fatalf("hata gövdesi çözülemedi: %v", err)
	}
	return payload.Code
}

// cookieNamed, yanıttaki çerezi adıyla bulur.
func cookieNamed(res *http.Response, name string) *http.Cookie {
	for _, c := range res.Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// signUp, kod isteyip kaydı tamamlar ve oturum çerezlerini döner.
func (harness *testApp) signUp(t *testing.T, email, password string) []*http.Cookie {
	t.Helper()

	res := harness.do(t, http.MethodPost, "/api/v1/auth/verification-codes",
		`{"email":"`+email+`"}`)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("kod istenemedi: %d %s", res.StatusCode, bodyOf(t, res))
	}

	res = harness.do(t, http.MethodPost, "/api/v1/auth/register",
		`{"displayName":"Ömer","email":"`+email+
			`","password":"`+password+`","code":"`+testDevCode+`"}`)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("kayıt tamamlanamadı: %d %s", res.StatusCode, bodyOf(t, res))
	}
	return res.Cookies()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// cookieNamed2, çerez dilimi içinden yolu verilen çerezi bulur.
func cookieNamed2(cookies []*http.Cookie, path string) *http.Cookie {
	for _, c := range cookies {
		if c.Path == path {
			return c
		}
	}
	return nil
}

// newRequest, başlık ekleyebilmek için ham istek üretir.
func newRequest(method, path, body string) *http.Request {
	if body == "" {
		return httptest.NewRequest(method, path, nil)
	}
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	return r
}

func contains(s, sub string) bool { return strings.Contains(s, sub) }
