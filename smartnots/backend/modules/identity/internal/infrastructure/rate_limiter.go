// ROL:     DRIVEN ADAPTER
//          Bellekte duran hız sınırı. x/time/rate üzerine kurulu
//          (design → karar 8).
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// Limit, bir sınırın tanımı.
//
// Every, iki isteğin arasında geçmesi gereken süre; Burst, bir anda kaç
// isteğe izin verildiği. İkisi birlikte "dakikada beş" gibi bir kuralı
// anlatıyor: Every = 12s, Burst = 5.
type Limit struct {
	Every time.Duration
	Burst int
}

// idleTTL, kullanılmayan bir anahtarın bellekte tutulma süresi.
//
// Temizlik ŞART: her yeni e-posta adresi yeni bir anahtar açıyor ve
// temizlenmezse yapı sınırsız büyür. Saldırgan rastgele adreslerle istek
// atarak belleği doldurabilirdi.
const idleTTL = time.Hour

// RateLimiter, anahtar başına hız sınırı tutar.
//
// Durum BELLEKTE: tek kurulum olduğu için yeterli. İki kopya çalıştırılırsa
// sınır kopya başına uygulanır; o gün sınırın ortak bir yere taşınması
// gerekir. Yeniden başlatma sınırı sıfırlıyor — bu da kabul edilen bedel
// (ADR-0030).
type RateLimiter struct {
	mu      sync.Mutex
	limit   Limit
	buckets map[string]*bucket
	now     func() time.Time
}

type bucket struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// NewRateLimiter, verilen sınırla bir sınırlayıcı kurar.
//
// now dışarıdan geliyor: testler gerçek süre beklemeden ileri sarabilsin
// (design → karar 10).
func NewRateLimiter(limit Limit, now func() time.Time) *RateLimiter {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &RateLimiter{
		limit:   limit,
		buckets: map[string]*bucket{},
		now:     now,
	}
}

// Allow, bu anahtar için bir isteğe izin verilip verilmediğini söyler.
//
// Çağıran taraf hem e-posta hem kaynak adres için AYRI sınırlayıcı
// kullanıyor. İkisi birlikte gerekiyor: yalnız e-posta ile sınırlansaydı
// saldırgan her denemede farklı adres yazarak sınırı geçerdi; yalnız kaynak
// adresle sınırlansaydı ortak ağ arkasındaki masum kullanıcılar birbirini
// engellerdi (design → karar 8).
func (l *RateLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweep(now)

	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{
			limiter: rate.NewLimiter(rate.Every(l.limit.Every), l.limit.Burst),
		}
		l.buckets[key] = b
	}
	b.lastSeen = now

	// AllowN gerçek saati değil verilen anı kullanıyor; sahte saatle ileri
	// sarıldığında jeton kovası da ilerliyor.
	return b.limiter.AllowN(now, 1)
}

// sweep, uzun süredir kullanılmayan anahtarları siler.
//
// Her çağrıda koşuyor ve ayrı bir goroutine açmıyor: arka planda koşan bir
// temizleyici kapanışta durdurulmak zorunda kalırdı ve bu küçük yapı için
// o karmaşıklığa değmez.
func (l *RateLimiter) sweep(now time.Time) {
	for key, b := range l.buckets {
		if now.Sub(b.lastSeen) > idleTTL {
			delete(l.buckets, key)
		}
	}
}

// size, bellekte tutulan anahtar sayısı. Testler temizliğin çalıştığını
// bununla doğruluyor.
func (l *RateLimiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}
