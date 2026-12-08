// ROL:     OUTBOUND PORT
//          Zamanın okunma sözleşmesi. Karşılayan taraf
//          infrastructure/clock.go.
// KALIP:   Strategy (GoF, davranışsal)

package application

import "time"

// Clock, şimdiki anı döner.
//
// Neden bir arayüz: jeton sönmesi, kod sönmesi ve hız sınırı zaman bağımlı.
// Handler'lar time.Now() çağırsaydı, "on dakika sonra ne oluyor" sorusunu
// test etmenin tek yolu on dakika beklemek olurdu. Sahte bir saatle ileri
// sarılabiliyor (design → karar 10, ADR-0019).
type Clock interface {
	Now() time.Time
}
