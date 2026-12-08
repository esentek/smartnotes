// ROL:     DRIVEN ADAPTER
//          application/password_hasher.go'daki PasswordHasher outbound
//          port'unu bcrypt ile karşılar. golang.org/x/crypto'yu import eden
//          TEK dosya (design → karar 5).
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// PasswordHasher, şifre ve doğrulama kodu özütlerini üretir.
//
// Neden bcrypt: kasten YAVAŞ. Hızlı bir özüt (SHA-256 gibi) kullanılsaydı
// sızan bir veritabanındaki şifreler saniyede milyarlarca deneme ile
// kırılabilirdi. Bcrypt her denemeyi maliyetli yaparak bunu pratikte
// imkânsız hâle getiriyor (ADR-0027 kural 8).
//
// Aynı yapı doğrulama kodu için de kullanılıyor: altı haneli kod da düşük
// entropili bir girdi. Yenileme jetonu ise 32 bayt rastgele, yani tahmin
// edilemez — onun özütü için SHA-256 yeterli ve bcrypt gereksiz yavaşlık
// olurdu (ADR-0029).
type PasswordHasher struct {
	cost int
}

// NewPasswordHasher, özütleyiciyi kurar.
//
// Maliyet YAPILANDIRMADAN geliyor, koda gömülü değil: üretimde yüksek
// tutulurken testlerde düşürülebilmesi gerekiyor, yoksa test paketi
// dakikalarca sürer.
func NewPasswordHasher(cost int) (*PasswordHasher, error) {
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		return nil, fmt.Errorf("bcrypt maliyeti %d ile %d arasında olmalı",
			bcrypt.MinCost, bcrypt.MaxCost)
	}
	return &PasswordHasher{cost: cost}, nil
}

// Hash, girdinin özütünü döner.
//
// 72 bayttan uzun girdi BURADA reddedilmiyor; o kontrol domain katmanında
// ve istekler oraya uğramadan buraya gelmiyor. Yine de bcrypt'in kendi
// hatası sarılıyor: kontrol bir gün atlanırsa sessiz kırpma yerine hata
// dönsün (ADR-0027 kural 42).
func (h *PasswordHasher) Hash(plain string) (string, error) {
	sum, err := bcrypt.GenerateFromPassword([]byte(plain), h.cost)
	if err != nil {
		// Girdinin KENDİSİ hataya yazılmıyor (ADR-0027 kural 22).
		return "", fmt.Errorf("özüt alınamadı: %w", err)
	}
	return string(sum), nil
}

// Compare, girdinin özütle eşleştiğini söyler.
//
// Karşılaştırma SABİT SÜREDE yapılıyor — bunu bcrypt kendisi hallediyor.
// Sıradan bir dizge karşılaştırması ilk farklı baytta durur ve geçen süre
// kaç baytın doğru olduğunu ele verirdi.
func (h *PasswordHasher) Compare(hash, plain string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
	if err != nil {
		// Eşleşmeme ile bozuk özüt ayrılmıyor: ikisi de "hayır".
		// Ayrılsaydı hangi kaydın özütünün bozuk olduğu bilgisi sızardı.
		if !errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return false
		}
		return false
	}
	return true
}
