// ROL:     OUTBOUND PORT
//          Erişim jetonunun üretilme ve doğrulanma sözleşmesi. Karşılayan
//          taraf infrastructure/token_issuer.go.
// KALIP:   Strategy (GoF, davranışsal)

package application

import "time"

// TokenIssuer, erişim jetonunu üretir ve doğrular.
//
// Arayüz JWT'den HİÇ söz etmiyor ve bu bilinçli: "jeton nasıl üretiliyor"
// sorusunun cevabı tek dosyada, infrastructure'da kalıyor. golang-jwt bu
// katmana import edilemez; yasak mimari testiyle zorlanıyor
// (design → karar 5, ADR-0005).
type TokenIssuer interface {
	// Issue, kullanıcı için bir erişim jetonu üretir ve son kullanma anını
	// döner.
	//
	// now dışarıdan geliyor: handler'lar time.Now() çağırmıyor, saati Clock
	// üzerinden alıyor. Böylece jeton sönmesi sahte saatle test edilebiliyor
	// (design → karar 10).
	Issue(userID string, now time.Time) (token string, expiresAt time.Time, err error)

	// Verify, jetonu doğrular ve içindeki kullanıcı kimliğini döner.
	//
	// Süresi geçmiş jeton için ErrTokenExpired, geçersiz jeton için
	// ErrTokenInvalid döner. İki durum AYRI: istemci yalnız birincisinde
	// yenileme deniyor (design → karar 13).
	Verify(token string) (userID string, err error)
}
