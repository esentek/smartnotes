// ROL:     DOMAIN
//          domain/session.go testleri.
// KALIP:   -

package domain_test

import (
	"testing"
	"time"

	"smartnots/modules/identity/internal/domain"
)

// simdi, testlerin sabit başlangıç anı. Gerçek saat kullanılmıyor: zamana
// bağlı bir test gerçek saatle ya yavaş ya kırılgan olur (ADR-0019).
var simdi = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

func aktifOturum() domain.Session {
	return domain.Session{
		ID:        "ozut",
		UserID:    "kullanici-1",
		FamilyID:  "aile-1",
		ExpiresAt: simdi.Add(time.Hour),
		CreatedAt: simdi,
	}
}

func TestFreshSessionIsUsable(t *testing.T) {
	if !aktifOturum().IsUsable(simdi) {
		t.Error("yeni oturum kullanılamaz sayıldı")
	}
}

func TestExpiredSessionIsNotUsable(t *testing.T) {
	s := aktifOturum()

	// Sahte saati ileri sarıyoruz; gerçek süre beklenmiyor.
	sonra := simdi.Add(2 * time.Hour)

	if !s.IsExpired(sonra) {
		t.Error("süresi geçmiş oturum geçerli sayıldı")
	}
	if s.IsUsable(sonra) {
		t.Error("süresi geçmiş oturum kullanılabilir sayıldı")
	}
}

func TestSessionExpiresExactlyAtDeadline(t *testing.T) {
	s := aktifOturum()

	// Sınır anı: ExpiresAt'in KENDİSİ geçmiş sayılıyor. Aksi hâlde jeton
	// sınırda bir an daha yaşardı.
	if !s.IsExpired(s.ExpiresAt) {
		t.Error("son kullanma anında oturum hâlâ geçerli sayıldı")
	}
	if s.IsExpired(s.ExpiresAt.Add(-time.Nanosecond)) {
		t.Error("son kullanma anından önce oturum geçersiz sayıldı")
	}
}

func TestUsedSessionIsNotUsable(t *testing.T) {
	s := aktifOturum()
	kullanildi := simdi.Add(time.Minute)
	s.UsedAt = &kullanildi

	if !s.IsUsed() {
		t.Error("işaretli oturum kullanılmamış sayıldı")
	}
	if s.IsUsable(simdi.Add(2 * time.Minute)) {
		t.Error("işaretli oturum kullanılabilir sayıldı")
	}
}

func TestUsedAndExpiredAreSeparateQuestions(t *testing.T) {
	// Ayrım kritik: süresi geçmiş jeton sıradan bir sönme, KULLANILMIŞ jeton
	// ise hırsızlık işareti ve bütün oturumları düşürüyor (ADR-0029). İki
	// durumun aynı cevaba karışması, hırsızlığı sıradan sönme gibi
	// göstermek demek olurdu.
	sureGecmis := aktifOturum()
	sonra := sureGecmis.ExpiresAt.Add(time.Minute)

	if sureGecmis.IsUsed() {
		t.Error("yalnız süresi geçmiş oturum kullanılmış sayıldı")
	}

	kullanilmis := aktifOturum()
	an := simdi
	kullanilmis.UsedAt = &an

	if kullanilmis.IsExpired(simdi) {
		t.Error("yalnız kullanılmış oturum süresi geçmiş sayıldı")
	}

	// İkisi de kullanılamaz, ama farklı sebeplerle.
	if sureGecmis.IsUsable(sonra) || kullanilmis.IsUsable(simdi) {
		t.Error("iki durumdan biri kullanılabilir sayıldı")
	}
}
