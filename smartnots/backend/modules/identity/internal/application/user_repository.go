// ROL:     OUTBOUND PORT
//          Kullanıcı kaydının saklanma sözleşmesi. Karşılayan taraf
//          infrastructure/user_repository.go (ADR-0006).
// KALIP:   Repository (PoEAA)

package application

import (
	"context"

	"smartnots/modules/identity/internal/domain"
)

// UserRepository, kullanıcı kayıtlarının saklanması.
//
// Arayüz BURADA, uygulaması infrastructure'da: bağımlılık oku içeri bakıyor,
// application katmanı MongoDB'yi hiç görmüyor (ADR-0005).
type UserRepository interface {
	// Create, yeni kullanıcı yazar ve atanan kimliği döner.
	//
	// Aynı e-posta ikinci kez gelirse apperr.Conflict döner — bu kontrol
	// veritabanının tekil index'ine bırakılıyor, önce "var mı" diye sorup
	// sonra yazmaya DEĞİL: iki istek aynı anda gelirse o kontrol ikisini de
	// geçirir ve iki kayıt oluşur.
	Create(ctx context.Context, u domain.User) (id string, err error)

	// FindByEmail, normalize edilmiş adrese göre arar.
	// Kayıt yoksa apperr.NotFound döner.
	FindByEmail(ctx context.Context, email string) (domain.User, error)

	// FindByID, kimliğe göre arar. Kayıt yoksa apperr.NotFound döner.
	//
	// Bu, yalnız `id` ile çalışan tek sorgudur ve istisna değil: aranan kayıt
	// kullanıcının KENDİSİ, yani kimliğin sahibi zaten o. ADR-0012'nin konusu
	// kullanıcıya ait İÇERİK; bu sorgu içerik getirmiyor.
	FindByID(ctx context.Context, id string) (domain.User, error)
}
