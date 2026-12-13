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
//
// HER METOT ADRESİ VE AMACI BİRLİKTE ALIYOR. İkisi birlikte kaydın kimliği:
// "adres ve amaç başına tek açık kod" kuralı veri modeliyle zorlanıyor,
// kodla değil (ADR-0030).
//
// Amaç parametresi eklenmeseydi kayıt kodu şifre sıfırlamada kabul edilirdi
// ve iki akışın kuralları birbirine karışırdı.
type VerificationRepository interface {
	// Upsert, kaydı yazar; aynı adres ve amaca ait kayıt varsa ÜZERİNE
	// yazar.
	//
	// Üzerine yazmak kuralın kendisi: bir adres için yeni kod istendiğinde
	// o AMACA ait eskisi geçersiz olur. Öteki amacın kodu etkilenmiyor.
	Upsert(ctx context.Context, v domain.Verification) error

	// Find, adres ve amaca göre arar. Kayıt yoksa apperr.NotFound döner.
	Find(ctx context.Context, email, purpose string) (domain.Verification, error)

	// IncrementAttempts, yanlış deneme sayacını bir arttırır.
	IncrementAttempts(ctx context.Context, email, purpose string) error

	// Delete, kaydı siler. Kod kullanıldıktan ya da deneme hakkı bittikten
	// sonra çağrılıyor.
	Delete(ctx context.Context, email, purpose string) error
}
