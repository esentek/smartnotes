// ROL:     DOMAIN
//          domain/verification.go testleri.
// KALIP:   -

package domain_test

import (
	"testing"
	"time"

	"smartnots/modules/identity/internal/domain"
)

const maxDeneme = 5

func acikKayit() domain.Verification {
	return domain.Verification{
		Email:     "omer@example.com",
		CodeHash:  "ozut",
		ExpiresAt: simdi.Add(10 * time.Minute),
		CreatedAt: simdi,
	}
}

func TestFreshVerificationAcceptsAttempt(t *testing.T) {
	if !acikKayit().CanAttempt(simdi, maxDeneme) {
		t.Error("yeni kayıt deneme kabul etmedi")
	}
}

func TestExpiredVerificationRejectsAttempt(t *testing.T) {
	v := acikKayit()
	sonra := simdi.Add(11 * time.Minute)

	if !v.IsExpired(sonra) {
		t.Error("süresi geçmiş kod geçerli sayıldı")
	}
	if v.CanAttempt(sonra, maxDeneme) {
		t.Error("süresi geçmiş kod deneme kabul etti")
	}
}

func TestVerificationRejectsAttemptAfterLimit(t *testing.T) {
	v := acikKayit()

	// Sınırın bir altı hâlâ kabul ediyor.
	v.Attempts = maxDeneme - 1
	if !v.CanAttempt(simdi, maxDeneme) {
		t.Error("sınırın altındaki deneme reddedildi")
	}

	// Sınıra gelindiğinde kod ölüyor: doğru kod bile olsa kabul edilmiyor.
	// Sınır olmazsa altı haneli bir kod kaba kuvvetle bulunur
	// (ADR-0027 kural 37).
	v.Attempts = maxDeneme
	if v.CanAttempt(simdi, maxDeneme) {
		t.Error("beş denemeden sonra kod hâlâ deneme kabul etti")
	}
}

func TestAttemptLimitComesFromConfigurationNotDomain(t *testing.T) {
	// Domain sabit bir sayı dayatmıyor; sınır yapılandırmadan geliyor.
	v := acikKayit()
	v.Attempts = 2

	if v.CanAttempt(simdi, 2) {
		t.Error("sınır 2 iken ikinci denemeden sonra kabul edildi")
	}
	if !v.CanAttempt(simdi, 3) {
		t.Error("sınır 3 iken üçüncü deneme reddedildi")
	}
}
