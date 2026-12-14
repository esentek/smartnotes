// domain/verification.go testleri.

package domain_test

import (
	"testing"
	"time"

	"smartnots/modules/identity/internal/domain"
)

const maxAttempts = 5

func openRecord() domain.Verification {
	return domain.Verification{
		Email:     "omer@example.com",
		CodeHash:  "ozut",
		ExpiresAt: now.Add(10 * time.Minute),
		CreatedAt: now,
	}
}

func TestFreshVerificationAcceptsAttempt(t *testing.T) {
	if !openRecord().CanAttempt(now, maxAttempts) {
		t.Error("yeni kayıt deneme kabul etmedi")
	}
}

func TestExpiredVerificationRejectsAttempt(t *testing.T) {
	v := openRecord()
	after := now.Add(11 * time.Minute)

	if !v.IsExpired(after) {
		t.Error("süresi geçmiş kod geçerli sayıldı")
	}
	if v.CanAttempt(after, maxAttempts) {
		t.Error("süresi geçmiş kod deneme kabul etti")
	}
}

func TestVerificationRejectsAttemptAfterLimit(t *testing.T) {
	v := openRecord()

	// Sınırın bir altı hâlâ kabul ediyor.
	v.Attempts = maxAttempts - 1
	if !v.CanAttempt(now, maxAttempts) {
		t.Error("sınırın altındaki deneme reddedildi")
	}

	// Sınıra gelindiğinde kod ölüyor: doğru kod bile olsa kabul edilmiyor.
	// Sınır olmazsa altı haneli bir kod kaba kuvvetle bulunur
	// (ADR-0027 kural 37).
	v.Attempts = maxAttempts
	if v.CanAttempt(now, maxAttempts) {
		t.Error("beş denemeden sonra kod hâlâ deneme kabul etti")
	}
}

func TestAttemptLimitComesFromConfigurationNotDomain(t *testing.T) {
	// Domain sabit bir sayı dayatmıyor; sınır yapılandırmadan geliyor.
	v := openRecord()
	v.Attempts = 2

	if v.CanAttempt(now, 2) {
		t.Error("sınır 2 iken ikinci denemeden sonra kabul edildi")
	}
	if !v.CanAttempt(now, 3) {
		t.Error("sınır 3 iken üçüncü deneme reddedildi")
	}
}
