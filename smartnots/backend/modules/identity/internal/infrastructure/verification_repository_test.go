// ROL:     DRIVEN ADAPTER
//          infrastructure/verification_repository.go testleri. Gerçek
//          MongoDB'ye karşı koşuyor.
// KALIP:   -

package infrastructure_test

import (
	"context"
	"testing"
	"time"

	"smartnots/modules/identity/internal/domain"
	"smartnots/modules/identity/internal/infrastructure"
	"smartnots/pkg/apperr"
)

func newVerificationRepo(t *testing.T) *infrastructure.VerificationRepository {
	t.Helper()
	db := veritabani(t)
	indexleriKur(t, db, infrastructure.VerificationIndexes())
	return infrastructure.NewVerificationRepository(db)
}

func ornekDogrulama(email, hash string) domain.Verification {
	return domain.Verification{
		Email:     email,
		CodeHash:  hash,
		Attempts:  0,
		ExpiresAt: testAni.Add(10 * time.Minute),
		CreatedAt: testAni,
	}
}

func TestVerificationRoundTrip(t *testing.T) {
	r := newVerificationRepo(t)
	ctx := context.Background()

	if err := r.Upsert(ctx, ornekDogrulama("omer@example.com", "ozut-1")); err != nil {
		t.Fatalf("kayıt yazılamadı: %v", err)
	}

	v, err := r.FindByEmail(ctx, "omer@example.com")
	if err != nil {
		t.Fatalf("kayıt bulunamadı: %v", err)
	}
	if v.CodeHash != "ozut-1" || v.Attempts != 0 {
		t.Errorf("alanlar kaybolmuş: %+v", v)
	}
	if v.Email != "omer@example.com" {
		t.Errorf("adres kaybolmuş: %q", v.Email)
	}
}

func TestOnlyOneRecordPerEmail(t *testing.T) {
	// Adres başına tek açık kod kuralı VERİ MODELİYLE zorlanıyor, kodla
	// değil: kaydın kimliği adresin kendisi, ikinci kod aynı satırın
	// üzerine yazıyor (ADR-0030).
	r := newVerificationRepo(t)
	ctx := context.Background()

	if err := r.Upsert(ctx, ornekDogrulama("omer@example.com", "ozut-1")); err != nil {
		t.Fatalf("birinci kayıt: %v", err)
	}
	if err := r.Upsert(ctx, ornekDogrulama("omer@example.com", "ozut-2")); err != nil {
		t.Fatalf("ikinci kayıt: %v", err)
	}

	n, err := paylasilanDB.Collection(infrastructure.VerificationsCollection).
		CountDocuments(ctx, map[string]any{})
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if n != 1 {
		t.Errorf("adres başına %d kayıt var, beklenen 1", n)
	}

	v, err := r.FindByEmail(ctx, "omer@example.com")
	if err != nil {
		t.Fatalf("kayıt bulunamadı: %v", err)
	}
	if v.CodeHash != "ozut-2" {
		t.Errorf("eski kod geçersiz kılınmadı: %q", v.CodeHash)
	}
}

func TestNewCodeResetsTheAttemptCounter(t *testing.T) {
	// Sıfırlanmasaydı beş yanlış deneme yapan kullanıcı yeni kod isteyince
	// de hemen kilitli kalırdı.
	r := newVerificationRepo(t)
	ctx := context.Background()

	if err := r.Upsert(ctx, ornekDogrulama("omer@example.com", "ozut-1")); err != nil {
		t.Fatalf("birinci kayıt: %v", err)
	}
	for i := 0; i < 3; i++ {
		if err := r.IncrementAttempts(ctx, "omer@example.com"); err != nil {
			t.Fatalf("sayaç arttırılamadı: %v", err)
		}
	}
	if err := r.Upsert(ctx, ornekDogrulama("omer@example.com", "ozut-2")); err != nil {
		t.Fatalf("ikinci kayıt: %v", err)
	}

	v, err := r.FindByEmail(ctx, "omer@example.com")
	if err != nil {
		t.Fatalf("kayıt bulunamadı: %v", err)
	}
	if v.Attempts != 0 {
		t.Errorf("yeni kod sayacı sıfırlamadı: %d", v.Attempts)
	}
}

func TestAttemptCounterIncrementsAtomically(t *testing.T) {
	// $inc kullanılıyor, "oku-arttır-yaz" değil. Olsaydı saldırgan paralel
	// istekle beş sınırını aşabilirdi.
	r := newVerificationRepo(t)
	ctx := context.Background()

	if err := r.Upsert(ctx, ornekDogrulama("omer@example.com", "ozut-1")); err != nil {
		t.Fatalf("kayıt yazılamadı: %v", err)
	}
	for i := 1; i <= 5; i++ {
		if err := r.IncrementAttempts(ctx, "omer@example.com"); err != nil {
			t.Fatalf("%d. arttırma: %v", i, err)
		}
		v, err := r.FindByEmail(ctx, "omer@example.com")
		if err != nil {
			t.Fatalf("kayıt bulunamadı: %v", err)
		}
		if v.Attempts != i {
			t.Fatalf("sayaç %d, beklenen %d", v.Attempts, i)
		}
	}
}

func TestVerificationDeleteIsIdempotent(t *testing.T) {
	// Kayıt yoksa hata DEĞİL: silmenin amacı kaydın olmaması ve o sonuç
	// zaten sağlanmış.
	r := newVerificationRepo(t)
	ctx := context.Background()

	if err := r.Upsert(ctx, ornekDogrulama("omer@example.com", "ozut-1")); err != nil {
		t.Fatalf("kayıt yazılamadı: %v", err)
	}
	if err := r.Delete(ctx, "omer@example.com"); err != nil {
		t.Fatalf("silinemedi: %v", err)
	}
	if err := r.Delete(ctx, "omer@example.com"); err != nil {
		t.Errorf("ikinci silme hata döndürdü: %v", err)
	}
	if _, err := r.FindByEmail(ctx, "omer@example.com"); !apperr.IsNotFound(err) {
		t.Errorf("silinen kayıt bulunuyor: %v", err)
	}
}

func TestIncrementOnMissingRecordIsNotFound(t *testing.T) {
	r := newVerificationRepo(t)

	err := r.IncrementAttempts(context.Background(), "yok@example.com")
	if !apperr.IsNotFound(err) {
		t.Errorf("olmayan kayıt arttırılırken NotFound dönmedi: %v", err)
	}
}

func TestVerificationTTLIndexIsCreated(t *testing.T) {
	db := veritabani(t)
	indexleriKur(t, db, infrastructure.VerificationIndexes())

	cur, err := db.Collection(infrastructure.VerificationsCollection).
		Indexes().List(context.Background())
	if err != nil {
		t.Fatalf("index listesi okunamadı: %v", err)
	}
	var kayitlar []struct {
		Name               string `bson:"name"`
		ExpireAfterSeconds *int32 `bson:"expireAfterSeconds"`
	}
	if err := cur.All(context.Background(), &kayitlar); err != nil {
		t.Fatalf("index listesi çözülemedi: %v", err)
	}

	for _, k := range kayitlar {
		if k.Name == "expiresAt_ttl" {
			if k.ExpireAfterSeconds == nil || *k.ExpireAfterSeconds != 0 {
				t.Errorf("TTL index'i expireAfterSeconds taşımıyor: %+v", k)
			}
			return
		}
	}
	t.Errorf("TTL index'i kurulmadı: %+v", kayitlar)
}

func TestExpiredVerificationIsStillReturned(t *testing.T) {
	// Süresi geçmiş kayıt da dönüyor; sönme kararını domain veriyor.
	// Böylece "süresi doldu" ile "hiç kod istenmemiş" ayrı kalıyor ve
	// kullanıcıya doğru şey söylenebiliyor.
	r := newVerificationRepo(t)
	ctx := context.Background()

	v := ornekDogrulama("omer@example.com", "ozut-1")
	v.ExpiresAt = testAni.Add(-time.Minute)
	if err := r.Upsert(ctx, v); err != nil {
		t.Fatalf("kayıt yazılamadı: %v", err)
	}

	bulunan, err := r.FindByEmail(ctx, "omer@example.com")
	if err != nil {
		t.Fatalf("süresi geçmiş kayıt depodan dönmedi: %v", err)
	}
	if bulunan.CanAttempt(testAni, 5) {
		t.Error("süresi geçmiş kayıt deneme kabul etti")
	}
}
