// ROL:     OUTBOUND PORT
//          E-posta doğrulama kaydının saklanma sözleşmesi. Karşılayan taraf
//          infrastructure/verification_repository.go (ADR-0006).
// KALIP:   Repository (PoEAA)

package application

import (
	"context"

	"smartnots/modules/identity/internal/domain"
)

// VerificationRepository, doğrulama kodu kayıtlarının saklanması.
type VerificationRepository interface {
	// Upsert, adres için kaydı yazar; aynı adrese ait kayıt varsa ÜZERİNE
	// yazar.
	//
	// Üzerine yazmak kuralın kendisi: bir adres için yeni kod istendiğinde
	// eskisi geçersiz olur. Kayıt adresin kendisiyle anahtarlandığı için bu
	// kural veri modeliyle zorlanıyor, kodla değil (ADR-0030).
	Upsert(ctx context.Context, v domain.Verification) error

	// FindByEmail, adrese göre arar. Kayıt yoksa apperr.NotFound döner.
	FindByEmail(ctx context.Context, email string) (domain.Verification, error)

	// IncrementAttempts, yanlış deneme sayacını bir arttırır.
	IncrementAttempts(ctx context.Context, email string) error

	// Delete, kaydı siler. Kod kullanıldıktan ya da deneme hakkı bittikten
	// sonra çağrılıyor.
	Delete(ctx context.Context, email string) error
}
