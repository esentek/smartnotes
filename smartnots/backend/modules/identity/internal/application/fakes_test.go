// ROL:     OUTBOUND PORT
//          Application testlerinin kullandığı SAHTE port karşılayıcıları ve
//          ileri sarılabilen sahte saat.
// KALIP:   Test Double (Meszaros)

// Sahteler ELLE yazılıyor, bir sahte (mock) kütüphanesiyle üretilmiyor
// (ADR-0019). Sebebi: üretilen sahteler "şu metot şu kadar kez çağrıldı"
// testlerine itiyor ve o testler davranışı değil uygulamayı sabitliyor —
// kod yeniden düzenlenince hiçbir şey bozulmasa da kırılıyorlar. Buradaki
// sahteler gerçek bir depo gibi davranıyor: yazılan okunuyor.

package application_test

import (
	"context"
	"sync"
	"time"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
)

// --- Saat ---

// fakeClock, ileri sarılabilen saat.
//
// Gerçek saat beklenmiyor: "on dakika sonra kod sönüyor mu" sorusunu
// cevaplamanın tek yolu on dakika beklemek olurdu (design → karar 10).
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newClock() *fakeClock {
	return &fakeClock{
		now: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC),
	}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// Advance, saati ileri sarar.
func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// --- Kullanıcı deposu ---

type fakeUserRepo struct {
	mu       sync.Mutex
	byID     map[string]domain.User
	byEmail  map[string]string // e-posta -> id
	nextID   int
	createEr error // ayarlanırsa Create bu hatayı döner
}

func newUserRepo() *fakeUserRepo {
	return &fakeUserRepo{
		byID:    map[string]domain.User{},
		byEmail: map[string]string{},
	}
}

func (r *fakeUserRepo) Create(_ context.Context, u domain.User) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.createEr != nil {
		return "", r.createEr
	}
	// Tekil index'in karşılığı: aynı adres ikinci kez gelirse çakışma.
	if _, ok := r.byEmail[u.Email]; ok {
		return "", application.ErrEmailTaken()
	}

	r.nextID++
	id := "kullanici-" + itoa(r.nextID)
	u.ID = id
	r.byID[id] = u
	r.byEmail[u.Email] = id
	return id, nil
}

func (r *fakeUserRepo) FindByEmail(_ context.Context, email string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	id, ok := r.byEmail[email]
	if !ok {
		return domain.User{}, apperr.NotFound("user.not_found", "kullanıcı bulunamadı")
	}
	return r.byID[id], nil
}

func (r *fakeUserRepo) FindByID(_ context.Context, id string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	u, ok := r.byID[id]
	if !ok {
		return domain.User{}, apperr.NotFound("user.not_found", "kullanıcı bulunamadı")
	}
	return u, nil
}

// count, testlerin "hesap oluştu mu" sorusunu sorma yolu.
func (r *fakeUserRepo) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.byID)
}

// --- Oturum deposu ---

type fakeSessionRepo struct {
	mu       sync.Mutex
	sessions map[string]domain.Session
}

func newSessionRepo() *fakeSessionRepo {
	return &fakeSessionRepo{sessions: map[string]domain.Session{}}
}

func (r *fakeSessionRepo) Create(_ context.Context, s domain.Session) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessions[s.ID] = s
	return nil
}

// FindByID, süresi geçmiş kaydı da DÖNER. Elenseydi süresi geçmiş bir jeton
// ile hiç var olmamış bir jeton aynı cevaba düşerdi; oysa çağıran taraf
// "süresi geçti" ile "yeniden kullanıldı" durumlarını ayırt etmek zorunda.
func (r *fakeSessionRepo) FindByID(_ context.Context, id string) (domain.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	s, ok := r.sessions[id]
	if !ok {
		return domain.Session{}, apperr.NotFound("session.not_found", "oturum bulunamadı")
	}
	return s, nil
}

func (r *fakeSessionRepo) MarkUsed(_ context.Context, id string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	s, ok := r.sessions[id]
	if !ok {
		return apperr.NotFound("session.not_found", "oturum bulunamadı")
	}
	kullanildi := at
	s.UsedAt = &kullanildi
	r.sessions[id] = s
	return nil
}

func (r *fakeSessionRepo) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.sessions, id)
	return nil
}

func (r *fakeSessionRepo) DeleteAllForUser(_ context.Context, userID string) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	n := 0
	for id, s := range r.sessions {
		if s.UserID == userID {
			delete(r.sessions, id)
			n++
		}
	}
	return n, nil
}

func (r *fakeSessionRepo) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.sessions)
}

// --- Doğrulama deposu ---

type fakeVerificationRepo struct {
	mu      sync.Mutex
	records map[string]domain.Verification
}

func newVerificationRepo() *fakeVerificationRepo {
	return &fakeVerificationRepo{records: map[string]domain.Verification{}}
}

// Upsert, aynı adrese ait kaydın ÜZERİNE yazar: bir adres için yeni kod
// istendiğinde eskisi geçersiz olur (ADR-0030).
func (r *fakeVerificationRepo) Upsert(_ context.Context, v domain.Verification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records[v.Email] = v
	return nil
}

func (r *fakeVerificationRepo) FindByEmail(_ context.Context, email string) (domain.Verification, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	v, ok := r.records[email]
	if !ok {
		return domain.Verification{}, apperr.NotFound("verification.not_found",
			"doğrulama kaydı bulunamadı")
	}
	return v, nil
}

func (r *fakeVerificationRepo) IncrementAttempts(_ context.Context, email string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	v, ok := r.records[email]
	if !ok {
		return apperr.NotFound("verification.not_found", "doğrulama kaydı bulunamadı")
	}
	v.Attempts++
	r.records[email] = v
	return nil
}

func (r *fakeVerificationRepo) Delete(_ context.Context, email string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.records, email)
	return nil
}

func (r *fakeVerificationRepo) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.records)
}

// --- Özütleyici ---

// fakeHasher, bcrypt'in yerine geçen SAHTE özütleyici.
//
// Gerçek bcrypt kullanılsaydı her test yüz milisaniyelerce sürerdi. Özüt
// "ozut:" öneki + girdinin kendisi: testin "özüt girdiyi içermiyor mu"
// sorusunu sormasına izin vermiyor — o soru gerçek bcrypt'in testinde,
// infrastructure tarafında soruluyor.
type fakeHasher struct {
	hashErr error
}

func (h fakeHasher) Hash(plain string) (string, error) {
	if h.hashErr != nil {
		return "", h.hashErr
	}
	return "ozut:" + plain, nil
}

func (h fakeHasher) Compare(hash, plain string) bool {
	return hash == "ozut:"+plain
}

// --- Jeton üreticisi ---

// fakeIssuer, JWT'nin yerine geçen SAHTE üretici.
//
// Jeton "erisim:<kullanıcı>:<sayac>" biçiminde — testin hangi kullanıcıya
// hangi jetonun verildiğini okuyabilmesi için.
type fakeIssuer struct {
	mu      sync.Mutex
	ttl     time.Duration
	counter int
	issued  map[string]string // jeton -> kullanıcı
	expired map[string]bool
}

func newIssuer(ttl time.Duration) *fakeIssuer {
	return &fakeIssuer{
		ttl:     ttl,
		issued:  map[string]string{},
		expired: map[string]bool{},
	}
}

func (i *fakeIssuer) Issue(userID string, now time.Time) (string, time.Time, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	i.counter++
	token := "erisim:" + userID + ":" + itoa(i.counter)
	i.issued[token] = userID
	return token, now.Add(i.ttl), nil
}

func (i *fakeIssuer) Verify(token string) (string, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	if i.expired[token] {
		return "", application.ErrTokenExpired
	}
	userID, ok := i.issued[token]
	if !ok {
		return "", application.ErrTokenInvalid
	}
	return userID, nil
}

// expire, bir jetonu süresi geçmiş olarak işaretler.
func (i *fakeIssuer) expire(token string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.expired[token] = true
}

// --- Gönderici ---

// fakeSender, e-posta GÖNDERMEYEN gönderici. Gönderilen kodu testin
// okuyabilmesi için saklıyor.
type fakeSender struct {
	mu       sync.Mutex
	sent     map[string]string // e-posta -> kod
	devMode  bool
	sendErr  error
	sendings int
}

func newSender(devMode bool) *fakeSender {
	return &fakeSender{sent: map[string]string{}, devMode: devMode}
}

func (s *fakeSender) Send(_ context.Context, email, code string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.sendErr != nil {
		return "", s.sendErr
	}
	s.sent[email] = code
	s.sendings++
	if s.devMode {
		return code, nil
	}
	return "", nil
}

func (s *fakeSender) lastCode(email string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sent[email]
}

// itoa, strconv.Itoa'nın yerel kopyası. strconv import etmemek için değil,
// sahtelerin bağımlılığını az tutmak için.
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
