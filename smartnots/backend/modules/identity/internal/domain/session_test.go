// domain/session.go testleri.

package domain_test

import (
	"testing"
	"time"

	"smartnots/modules/identity/internal/domain"
)

// now, testlerin sabit başlangıç anı. Gerçek saat kullanılmıyor: zamana
// bağlı bir test gerçek saatle ya yavaş ya kırılgan olur (ADR-0019).
var now = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

func activeSession() domain.Session {
	return domain.Session{
		ID:        "ozut",
		UserID:    "kullanici-1",
		FamilyID:  "aile-1",
		ExpiresAt: now.Add(time.Hour),
		CreatedAt: now,
	}
}

func TestFreshSessionIsUsable(t *testing.T) {
	if !activeSession().IsUsable(now) {
		t.Error("yeni oturum kullanılamaz sayıldı")
	}
}

func TestExpiredSessionIsNotUsable(t *testing.T) {
	s := activeSession()

	// Sahte saati ileri sarıyoruz; gerçek süre beklenmiyor.
	after := now.Add(2 * time.Hour)

	if !s.IsExpired(after) {
		t.Error("süresi geçmiş oturum geçerli sayıldı")
	}
	if s.IsUsable(after) {
		t.Error("süresi geçmiş oturum kullanılabilir sayıldı")
	}
}

func TestSessionExpiresExactlyAtDeadline(t *testing.T) {
	s := activeSession()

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
	s := activeSession()
	used := now.Add(time.Minute)
	s.UsedAt = &used

	if !s.IsUsed() {
		t.Error("işaretli oturum kullanılmamış sayıldı")
	}
	if s.IsUsable(now.Add(2 * time.Minute)) {
		t.Error("işaretli oturum kullanılabilir sayıldı")
	}
}

func TestUsedAndExpiredAreSeparateQuestions(t *testing.T) {
	// Ayrım kritik: süresi geçmiş jeton sıradan bir sönme, KULLANILMIŞ jeton
	// ise hırsızlık işareti ve bütün oturumları düşürüyor (ADR-0029). İki
	// durumun aynı cevaba karışması, hırsızlığı sıradan sönme gibi
	// göstermek demek olurdu.
	expired := activeSession()
	after := expired.ExpiresAt.Add(time.Minute)

	if expired.IsUsed() {
		t.Error("yalnız süresi geçmiş oturum kullanılmış sayıldı")
	}

	alreadyUsed := activeSession()
	an := now
	alreadyUsed.UsedAt = &an

	if alreadyUsed.IsExpired(now) {
		t.Error("yalnız kullanılmış oturum süresi geçmiş sayıldı")
	}

	// İkisi de kullanılamaz, ama farklı sebeplerle.
	if expired.IsUsable(after) || alreadyUsed.IsUsable(now) {
		t.Error("iki durumdan biri kullanılabilir sayıldı")
	}
}
