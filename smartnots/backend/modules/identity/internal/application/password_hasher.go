// ROL:     OUTBOUND PORT
//          Şifre özütünün alınma ve karşılaştırılma sözleşmesi. Karşılayan
//          taraf infrastructure/password_hasher.go.
// KALIP:   Strategy (GoF, davranışsal)

package application

// PasswordHasher, şifre ve doğrulama kodu özütlerini üretir ve karşılaştırır.
//
// Arayüz bcrypt'ten söz etmiyor; golang.org/x/crypto bu katmana import
// edilemez (design → karar 5).
//
// Aynı arayüz hem şifre hem doğrulama kodu için kullanılıyor: ikisi de düşük
// entropili girdi, ikisi de yavaş bir özüt istiyor. Yenileme jetonu bu
// arayüzü KULLANMIYOR — o 32 bayt rastgele, yani tahmin edilemez, ve
// bcrypt'in yavaşlığına ihtiyacı yok (ADR-0029).
type PasswordHasher interface {
	// Hash, girdinin özütünü döner.
	Hash(plain string) (string, error)

	// Compare, girdinin özütle eşleştiğini söyler.
	//
	// Eşleşme sabit sürede karşılaştırılıyor: süre farkı üzerinden bilgi
	// sızdırmamak için. Bunu bcrypt kendisi yapıyor.
	Compare(hash, plain string) bool
}
