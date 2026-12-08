// ROL:     DRIVEN ADAPTER
//          application/clock.go'daki Clock outbound port'unu gerçek saatle
//          karşılar.
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import "time"

// Clock, time.Now'u saran gerçek saat.
//
// Üretimde kullanılan tek uyarlama bu; testler sahte bir saatle ileri sarıyor
// (design → karar 10).
type Clock struct{}

func NewClock() Clock { return Clock{} }

// Now, şimdiki anı UTC olarak döner.
//
// UTC bilinçli: yerel saat yaz saati geçişinde bir saat geri gidiyor ve o
// anda üretilen jetonların son kullanma hesabı bozuluyor.
func (Clock) Now() time.Time { return time.Now().UTC() }
