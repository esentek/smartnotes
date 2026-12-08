// ROL:     DOMAIN
//          Oturum kaydı ve kullanılabilirlik kuralı. Jetonun KENDİSİ burada
//          yok — yalnız özütü ve durumu (ADR-0029).
// KALIP:   -

package domain

import "time"

// Session, bir yenileme jetonunun sunucu tarafındaki kaydı.
//
// Erişim jetonunun kaydı YOK ve olmamalı: JWT'nin tek kazancı istek başına
// veritabanına gitmemek, bir kayıt tutulsaydı o kazanç ödenirdi (ADR-0029).
type Session struct {
	// ID, yenileme jetonunun SHA-256 özütü (onaltılık).
	//
	// Jetonun kendisi veritabanında DURMAZ: veritabanını okuyabilen biri
	// herkesin oturumunu ele geçirebilirdi (ADR-0027 kural 35).
	//
	// Özüt doğrudan _id olarak kullanılıyor; böylece arama birincil index
	// üzerinden gidiyor ve ayrı bir index gerekmiyor.
	ID string

	// UserID, oturumun sahibi.
	UserID string

	// FamilyID, bir girişin bütün rotasyonlarında aynı kalır.
	//
	// Şu an yalnız teşhis için tutuluyor; iptal UserID üzerinden yapılıyor
	// çünkü ADR-0029 "bütün oturumlar" diyor. Alan şimdi eklenmezse ileride
	// "yalnız bu aileyi düşür" davranışı veri olmadan yazılamaz.
	FamilyID string

	// UsedAt, jetonun yenilemede kullanıldığı an. nil ise kayıt aktif.
	//
	// Kullanılan kayıt SİLİNMİYOR, işaretleniyor. İşaretlemek şart: kayıt
	// silinseydi yeniden kullanılan bir jeton ile hiç var olmamış bir jeton
	// birbirinden ayırt edilemezdi, ikisi de "bulunamadı" olurdu. Hırsızlığı
	// yakalayan şey tam bu ayrım (ADR-0029).
	UsedAt *time.Time

	ExpiresAt time.Time
	CreatedAt time.Time
}

// IsExpired, oturumun süresinin geçtiğini söyler.
func (s Session) IsExpired(now time.Time) bool {
	return !now.Before(s.ExpiresAt)
}

// IsUsed, jetonun daha önce yenilemede kullanıldığını söyler.
func (s Session) IsUsed() bool { return s.UsedAt != nil }

// IsUsable, bu yenileme jetonunun kabul edilebileceğini söyler.
//
// İki koşul: süresi geçmemiş olacak ve daha önce kullanılmamış olacak.
// Çağıran taraf iki durumu AYIRT ETMEK zorunda — süresi geçmiş jeton sıradan
// bir sönme, kullanılmış jeton ise hırsızlık işaretidir ve bütün oturumları
// düşürür (ADR-0029).
func (s Session) IsUsable(now time.Time) bool {
	return !s.IsExpired(now) && !s.IsUsed()
}
