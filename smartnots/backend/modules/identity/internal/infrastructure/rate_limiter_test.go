// ROL:     DRIVEN ADAPTER
//          infrastructure/rate_limiter.go testleri.
// KALIP:   -

package infrastructure_test

import (
	"sync"
	"testing"
	"time"

	"smartnots/modules/identity/internal/infrastructure"
)

// saat, sınırlayıcıya verilen ileri sarılabilir saat. Gerçek süre
// beklenmiyor: "altmış saniye sonra tekrar deneyebiliyor muyum" sorusunu
// cevaplamanın tek yolu altmış saniye beklemek olurdu.
type saat struct {
	mu  sync.Mutex
	now time.Time
}

func newSaat() *saat {
	return &saat{now: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
}

func (s *saat) Now() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.now
}

func (s *saat) advance(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.now = s.now.Add(d)
}

func TestLimiterRejectsWhenLimitIsExceeded(t *testing.T) {
	c := newSaat()
	// "Dakikada beş": iki isteğin arası 12 saniye, bir anda en çok beş.
	l := infrastructure.NewRateLimiter(
		infrastructure.Limit{Every: 12 * time.Second, Burst: 5}, c.Now)

	for i := 0; i < 5; i++ {
		if !l.Allow("omer@example.com") {
			t.Fatalf("%d. istek sınıra takıldı", i+1)
		}
	}
	if l.Allow("omer@example.com") {
		t.Error("altıncı istek kabul edildi — sınır uygulanmıyor")
	}
}

func TestLimiterRecoversOverTime(t *testing.T) {
	c := newSaat()
	l := infrastructure.NewRateLimiter(
		infrastructure.Limit{Every: 60 * time.Second, Burst: 1}, c.Now)

	if !l.Allow("omer@example.com") {
		t.Fatal("ilk istek reddedildi")
	}
	if l.Allow("omer@example.com") {
		t.Fatal("ikinci istek hemen kabul edildi")
	}

	// Sahte saati altmış saniye ileri sarıyoruz.
	c.advance(60 * time.Second)

	if !l.Allow("omer@example.com") {
		t.Error("süre geçtikten sonra istek hâlâ reddediliyor")
	}
}

func TestKeysAreIndependent(t *testing.T) {
	// Bir adresin sınıra takılması başka bir adresi engellememeli.
	c := newSaat()
	l := infrastructure.NewRateLimiter(
		infrastructure.Limit{Every: 60 * time.Second, Burst: 1}, c.Now)

	if !l.Allow("omer@example.com") {
		t.Fatal("birinci adres reddedildi")
	}
	if l.Allow("omer@example.com") {
		t.Fatal("birinci adres ikinci kez kabul edildi")
	}
	if !l.Allow("baskasi@example.com") {
		t.Error("ikinci adres birincinin sınırından etkilendi")
	}
}

func TestIdleKeysAreSweptAway(t *testing.T) {
	// Temizlik ŞART: her yeni adres yeni bir anahtar açıyor ve
	// temizlenmezse yapı sınırsız büyür. Saldırgan rastgele adreslerle
	// istek atarak belleği doldurabilirdi.
	c := newSaat()
	l := infrastructure.NewRateLimiter(
		infrastructure.Limit{Every: time.Second, Burst: 1}, c.Now)

	for _, k := range []string{"a@x.com", "b@x.com", "c@x.com"} {
		l.Allow(k)
	}
	if n := infrastructure.LimiterSize(l); n != 3 {
		t.Fatalf("anahtar sayısı %d, beklenen 3", n)
	}

	// Bir saatten fazla ileri sarıp yeni bir anahtarla tetikliyoruz;
	// temizlik her çağrıda koşuyor.
	c.advance(2 * time.Hour)
	l.Allow("yeni@x.com")

	if n := infrastructure.LimiterSize(l); n != 1 {
		t.Errorf("kullanılmayan anahtarlar temizlenmedi: %d kaldı", n)
	}
}

func TestActiveKeysAreNotSwept(t *testing.T) {
	c := newSaat()
	l := infrastructure.NewRateLimiter(
		infrastructure.Limit{Every: time.Second, Burst: 100}, c.Now)

	l.Allow("surekli@x.com")

	// Yarım saatte bir kullanılıyor: hiç temizlenmemeli.
	for i := 0; i < 5; i++ {
		c.advance(30 * time.Minute)
		l.Allow("surekli@x.com")
	}
	if n := infrastructure.LimiterSize(l); n != 1 {
		t.Errorf("etkin anahtar temizlendi ya da çoğaldı: %d", n)
	}
}

func TestConcurrentCallsDoNotRace(t *testing.T) {
	// Sınırlayıcı eşzamanlı isteklerden çağrılıyor; -race ile koşulduğunda
	// bu test yarışı yakalar.
	c := newSaat()
	l := infrastructure.NewRateLimiter(
		infrastructure.Limit{Every: time.Millisecond, Burst: 1000}, c.Now)

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			l.Allow("omer@example.com")
		}()
	}
	wg.Wait()
}
