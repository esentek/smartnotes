// command/ testlerinin paylaştığı kurulum. Sahteler
// application paketinin testlerinde değil burada kuruluyor, çünkü
// test edilen taraf bu paket.

package command_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/application/command"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
)

const (
	testMaxAttempts = 5
	testCodeTTL     = 10 * time.Minute
	testAccessTTL   = 15 * time.Minute
	testRefreshTTL  = 360 * time.Hour
)

// --- Sahte saat ---

// clock, ileri sarılabilen saat. Gerçek saat beklenmiyor: "on dakika sonra
// kod sönüyor mu" sorusunu cevaplamanın tek yolu on dakika beklemek olurdu
// (design → karar 10, ADR-0019).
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

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// --- Sahte depolar ---
//
// ELLE yazılıyor, bir sahte kütüphanesiyle üretilmiyor (ADR-0019). Üretilen
// sahteler "şu metot şu kadar kez çağrıldı" testlerine itiyor; o testler
// davranışı değil uygulamayı sabitliyor ve kod yeniden düzenlenince hiçbir
// şey bozulmasa da kırılıyorlar.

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

	// Tekil index'in karşılığı.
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

// UpdatePassword, hesabın şifre özütünü değiştirir.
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

func (r *userRepo) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.byID)
}

func (r *userRepo) get(t *testing.T, email string) domain.User {
	t.Helper()
	u, err := r.FindByEmail(context.Background(), email)
	if err != nil {
		t.Fatalf("kullanıcı bulunamadı %q: %v", email, err)
	}
	return u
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

// FindByID, süresi geçmiş kaydı DA döner. Elenseydi süresi geçmiş bir jeton
// ile hiç var olmamış bir jeton aynı cevaba düşerdi ve "yeniden kullanıldı"
// durumu ayırt edilemezdi.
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

func (r *verificationRepo) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.rows)
}

// --- Sahte özütleyici ---
//
// Gerçek bcrypt kullanılsaydı her test yüz milisaniyelerce sürerdi. "Özüt
// girdiyi içermiyor mu" sorusu burada değil, gerçek bcrypt'in testinde
// (infrastructure) soruluyor.
type hasher struct{}

func (hasher) Hash(plain string) (string, error) { return "ozut:" + plain, nil }
func (hasher) Compare(hash, plain string) bool   { return hash == "ozut:"+plain }

// --- Sahte jeton üreticisi ---

type issuer struct {
	mu     sync.Mutex
	seq    int
	tokens map[string]string
}

func newIssuer() *issuer {
	return &issuer{tokens: map[string]string{}}
}

func (i *issuer) Issue(userID string, now time.Time) (string, time.Time, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.seq++
	token := "erisim:" + userID + ":" + itoa(i.seq)
	i.tokens[token] = userID
	return token, now.Add(testAccessTTL), nil
}

func (i *issuer) Verify(token string) (string, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	id, ok := i.tokens[token]
	if !ok {
		return "", application.ErrTokenInvalid
	}
	return id, nil
}

// --- Sahte gönderici ---

type sender struct {
	mu      sync.Mutex
	codes   map[string]string
	devMode bool
	fixed   string // boş değilse üretilen kodun yerine bu geçer
	calls   int
}

func newSender(devMode bool) *sender {
	return &sender{codes: map[string]string{}, devMode: devMode}
}

func (s *sender) Send(_ context.Context, email, code string) (string, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Geliştirme uyarlaması kodu kendi sabit koduyla DEĞİŞTİRİYOR; sahte
	// gönderici de bunu taklit ediyor ki akış gerçekteki gibi sınansın.
	effective := code
	if s.fixed != "" {
		effective = s.fixed
	}
	s.codes[email] = effective
	s.calls++
	if s.devMode {
		return effective, effective, nil
	}
	return effective, "", nil
}

func (s *sender) code(email string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.codes[email]
}

// --- Ortak kurulum ---

// env, bir testin ihtiyaç duyduğu bütün parçaları bir arada tutar.
type env struct {
	users         *userRepo
	sessions      *sessionRepo
	verifications *verificationRepo
	issuer        *issuer
	sender        *sender
	clock         *clock

	requestCode  *command.RequestVerificationCodeHandler
	requestReset *command.RequestPasswordResetHandler
	resetPass    *command.ResetPasswordHandler
	register     *command.RegisterHandler
	login        *command.LoginHandler
	refresh      *command.RefreshSessionHandler
	logout       *command.LogoutHandler
	changePass   *command.ChangePasswordHandler
	changeName   *command.ChangeDisplayNameHandler
}

func newEnv(devMode bool) *env {
	e := &env{
		users:         newUserRepo(),
		sessions:      newSessionRepo(),
		verifications: newVerificationRepo(),
		issuer:        newIssuer(),
		sender:        newSender(devMode),
		clock:         newClock(),
	}
	h := hasher{}

	e.requestCode = command.NewRequestVerificationCodeHandler(
		e.verifications, h, e.sender, e.clock, testCodeTTL)
	e.register = command.NewRegisterHandler(
		e.users, e.verifications, e.sessions, h, e.issuer, e.clock,
		testMaxAttempts, testRefreshTTL)
	e.login = command.NewLoginHandler(
		e.users, e.sessions, h, e.issuer, e.clock, testRefreshTTL)
	e.refresh = command.NewRefreshSessionHandler(
		e.users, e.sessions, e.issuer, e.clock, testRefreshTTL)
	e.logout = command.NewLogoutHandler(e.sessions)
	e.changePass = command.NewChangePasswordHandler(
		e.users, e.sessions, h, e.issuer, e.clock, testRefreshTTL)
	e.changeName = command.NewChangeDisplayNameHandler(e.users)

	// ŞİFREMİ UNUTTUM: devMode bayrağı akışı kapatıyor.
	e.requestReset = command.NewRequestPasswordResetHandler(
		e.users, e.verifications, h, e.sender, e.clock, testCodeTTL, devMode)
	e.resetPass = command.NewResetPasswordHandler(
		e.users, e.verifications, e.sessions, h, e.clock,
		testMaxAttempts, devMode)
	return e
}

// askResetCode, şifre sıfırlama kodu ister ve gönderilen kodu döner.
func (e *env) askResetCode(t *testing.T, email string) string {
	t.Helper()
	if _, err := e.requestReset.Handle(context.Background(),
		&command.RequestPasswordResetRequest{Email: email}); err != nil {
		t.Fatalf("sıfırlama kodu istenemedi: %v", err)
	}
	return e.sender.code(domain.NormalizeEmail(email))
}

// askCode, adres için kod ister ve gönderilen kodu döner.
func (e *env) askCode(t *testing.T, email string) string {
	t.Helper()
	if _, err := e.requestCode.Handle(context.Background(),
		&command.RequestVerificationCodeRequest{Email: email}); err != nil {
		t.Fatalf("kod istenemedi: %v", err)
	}
	return e.sender.code(domain.NormalizeEmail(email))
}

// signUp, kod isteyip kaydı tamamlar.
func (e *env) signUp(t *testing.T, email, password string) *application.SessionResponse {
	t.Helper()
	code := e.askCode(t, email)

	resp, err := e.register.Handle(context.Background(), &command.RegisterRequest{
		DisplayName: "Ömer",
		Email:       email,
		Password:    password,
		Code:        code,
	})
	if err != nil {
		t.Fatalf("kayıt tamamlanamadı: %v", err)
	}
	return resp
}

// wantCode, hatanın beklenen apperr kodunu taşıdığını doğrular.
func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("hata beklenirken nil döndü (beklenen %s)", code)
	}
	ae, ok := apperr.From(err)
	if !ok {
		t.Fatalf("hata apperr değil: %v", err)
	}
	if ae.Code != code {
		t.Errorf("hata kodu %q, beklenen %q", ae.Code, code)
	}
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
