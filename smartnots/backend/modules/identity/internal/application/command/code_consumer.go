// ROL:     INBOUND PORT
//          İki use case'in (kayıt, şifre sıfırlama) PAYLAŞTIĞI doğrulama
//          kodu harcama adımı: bulma, sönme ve deneme sınırı denetimi,
//          karşılaştırma. Kendi başına bir use case değil, bu yüzden
//          handler değil ve dosya adı <uc>_handler.go kalıbını taşımıyor
//          (ADR-0008, ADR-0030).
// KALIP:   -

package command

import (
	"context"

	"smartnots/modules/identity/internal/application"
	"smartnots/pkg/apperr"
)

// codeConsumer, kodu doğrulayıp harcar.
//
// AYRI BİR TİP, çünkü iki akış aynı mantığı kullanıyor: kayıt ve şifre
// sıfırlama. Her handler'ın kendi kopyasını taşıması, birinde düzeltilen bir
// kuralın ötekinde eski kalması demekti — deneme sınırı gibi güvenlik
// kuralları için bu kabul edilemez.
//
// AMAÇ PARAMETRE: aynı mantık iki farklı kod havuzunda çalışıyor. Kayıt kodu
// şifre sıfırlamada kabul edilmiyor (ADR-0030).
type codeConsumer struct {
	verifications application.VerificationRepository
	hasher        application.PasswordHasher
	clock         application.Clock
	maxAttempts   int
}

// consume, kodu denetler ve doğruysa harcar.
//
// DOĞRU KODDA KAYIT SİLİNMİYOR: silme işi çağırana bırakılıyor, çünkü
// kayıt akışında kodun harcanması hesabın açılmasına bağlı. Hesap açılamazsa
// (adres zaten kayıtlıysa) kod ölmemeli — kullanıcı yeniden denemeli.
//
// Yanlış kodda deneme sayacı artıyor; sınır dolduğunda kayıt siliniyor, yani
// kod ÖLÜYOR. Sınır olmazsa altı haneli bir kod kaba kuvvetle bulunur
// (ADR-0027 kural 37).
func (c codeConsumer) consume(ctx context.Context, email, purpose, code string) error {
	v, err := c.verifications.Find(ctx, email, purpose)
	if err != nil {
		if apperr.IsNotFound(err) {
			// Hiç kod istenmemiş — ya da BAŞKA BİR AMAÇ için istenmiş.
			// "Kod yok" demek yerine "kod hatalı" diyoruz: hangi adres için
			// hangi amaçla kod istendiği bilgisi sızmasın.
			return application.ErrCodeInvalid()
		}
		return err
	}

	now := c.clock.Now()

	// Süresi geçmiş ya da deneme hakkı bitmiş kayıt: ikisi de aynı cevaba
	// düşüyor çünkü kullanıcının yapacağı şey aynı — yeni kod istemek.
	if !v.CanAttempt(now, c.maxAttempts) {
		if err := c.verifications.Delete(ctx, email, purpose); err != nil {
			return err
		}
		return application.ErrCodeExpired()
	}

	if !c.hasher.Compare(v.CodeHash, code) {
		if err := c.verifications.IncrementAttempts(ctx, email, purpose); err != nil {
			return err
		}
		return application.ErrCodeInvalid()
	}
	return nil
}
