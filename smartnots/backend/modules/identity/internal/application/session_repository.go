// ROL:     OUTBOUND PORT
//          Oturum kaydının saklanma sözleşmesi. Karşılayan taraf
//          infrastructure/session_repository.go (ADR-0006).
// KALIP:   Repository (PoEAA)

package application

import (
	"context"
	"time"

	"smartnots/modules/identity/internal/domain"
)

// SessionRepository, yenileme jetonu kayıtlarının saklanması.
type SessionRepository interface {
	// Create, yeni oturum kaydı yazar.
	Create(ctx context.Context, s domain.Session) error

	// FindByID, jeton özütüne göre arar. Kayıt yoksa apperr.NotFound döner.
	//
	// Süresi geçmiş kayıt da DÖNÜYOR, elenmiyor. Elenseydi süresi geçmiş bir
	// jeton ile hiç var olmamış bir jeton aynı cevaba düşerdi; oysa çağıran
	// taraf "süresi geçti" ile "yeniden kullanıldı" durumlarını ayırt etmek
	// zorunda (ADR-0029).
	FindByID(ctx context.Context, id string) (domain.Session, error)

	// MarkUsed, kaydı "kullanıldı" olarak işaretler.
	//
	// SİLMİYOR: silinseydi yeniden kullanılan bir jeton ile hiç var olmamış
	// bir jeton birbirinden ayırt edilemezdi. Hırsızlığı yakalayan şey tam bu
	// ayrım (ADR-0027 kural 34).
	MarkUsed(ctx context.Context, id string, at time.Time) error

	// Delete, tek bir oturum kaydını siler. Çıkış bunu çağırıyor.
	Delete(ctx context.Context, id string) error

	// DeleteAllForUser, bir kullanıcının bütün oturumlarını siler ve silinen
	// sayısını döner.
	//
	// İşaretli bir jeton yeniden kullanıldığında çağrılıyor: o durumun masum
	// bir açıklaması yok, jeton ya çalınmış ya kopyalanmış
	// (ADR-0027 kural 34).
	DeleteAllForUser(ctx context.Context, userID string) (int, error)
}
