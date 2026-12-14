// infrastructure/verification_repository.go testleri. Gerçek
// MongoDB'ye karşı koşuyor.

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
	db := database(t)
	ensureIndexes(t, db, infrastructure.VerificationIndexes())
	return infrastructure.NewVerificationRepository(db)
}

func sampleVerification(email, hash string) domain.Verification {
	return domain.Verification{
		Email:     email,
		Purpose:   domain.PurposeRegister,
		CodeHash:  hash,
		Attempts:  0,
		ExpiresAt: testAni.Add(10 * time.Minute),
		CreatedAt: testAni,
	}
}

func TestVerificationRoundTrip(t *testing.T) {
	r := newVerificationRepo(t)
	ctx := context.Background()

	if err := r.Upsert(ctx, sampleVerification("omer@example.com", "ozut-1")); err != nil {
		t.Fatalf("kayıt yazılamadı: %v", err)
	}

	v, err := r.Find(ctx, "omer@example.com", domain.PurposeRegister)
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

	if err := r.Upsert(ctx, sampleVerification("omer@example.com", "ozut-1")); err != nil {
		t.Fatalf("birinci kayıt: %v", err)
	}
	if err := r.Upsert(ctx, sampleVerification("omer@example.com", "ozut-2")); err != nil {
		t.Fatalf("ikinci kayıt: %v", err)
	}

	n, err := sharedDB.Collection(infrastructure.VerificationsCollection).
		CountDocuments(ctx, map[string]any{})
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if n != 1 {
		t.Errorf("adres başına %d kayıt var, beklenen 1", n)
	}

	v, err := r.Find(ctx, "omer@example.com", domain.PurposeRegister)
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

	if err := r.Upsert(ctx, sampleVerification("omer@example.com", "ozut-1")); err != nil {
		t.Fatalf("birinci kayıt: %v", err)
	}
	for i := 0; i < 3; i++ {
		if err := r.IncrementAttempts(ctx, "omer@example.com", domain.PurposeRegister); err != nil {
			t.Fatalf("sayaç arttırılamadı: %v", err)
		}
	}
	if err := r.Upsert(ctx, sampleVerification("omer@example.com", "ozut-2")); err != nil {
		t.Fatalf("ikinci kayıt: %v", err)
	}

	v, err := r.Find(ctx, "omer@example.com", domain.PurposeRegister)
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

	if err := r.Upsert(ctx, sampleVerification("omer@example.com", "ozut-1")); err != nil {
		t.Fatalf("kayıt yazılamadı: %v", err)
	}
	for i := 1; i <= 5; i++ {
		if err := r.IncrementAttempts(ctx, "omer@example.com", domain.PurposeRegister); err != nil {
			t.Fatalf("%d. arttırma: %v", i, err)
		}
		v, err := r.Find(ctx, "omer@example.com", domain.PurposeRegister)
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

	if err := r.Upsert(ctx, sampleVerification("omer@example.com", "ozut-1")); err != nil {
		t.Fatalf("kayıt yazılamadı: %v", err)
	}
	if err := r.Delete(ctx, "omer@example.com", domain.PurposeRegister); err != nil {
		t.Fatalf("silinemedi: %v", err)
	}
	if err := r.Delete(ctx, "omer@example.com", domain.PurposeRegister); err != nil {
		t.Errorf("ikinci silme hata döndürdü: %v", err)
	}
	if _, err := r.Find(ctx, "omer@example.com", domain.PurposeRegister); !apperr.IsNotFound(err) {
		t.Errorf("silinen kayıt bulunuyor: %v", err)
	}
}

func TestIncrementOnMissingRecordIsNotFound(t *testing.T) {
	r := newVerificationRepo(t)

	err := r.IncrementAttempts(context.Background(), "yok@example.com", domain.PurposeRegister)
	if !apperr.IsNotFound(err) {
		t.Errorf("olmayan kayıt arttırılırken NotFound dönmedi: %v", err)
	}
}

func TestVerificationTTLIndexIsCreated(t *testing.T) {
	db := database(t)
	ensureIndexes(t, db, infrastructure.VerificationIndexes())

	cur, err := db.Collection(infrastructure.VerificationsCollection).
		Indexes().List(context.Background())
	if err != nil {
		t.Fatalf("index listesi okunamadı: %v", err)
	}
	var entries []struct {
		Name               string `bson:"name"`
		ExpireAfterSeconds *int32 `bson:"expireAfterSeconds"`
	}
	if err := cur.All(context.Background(), &entries); err != nil {
		t.Fatalf("index listesi çözülemedi: %v", err)
	}

	for _, k := range entries {
		if k.Name == "expiresAt_ttl" {
			if k.ExpireAfterSeconds == nil || *k.ExpireAfterSeconds != 0 {
				t.Errorf("TTL index'i expireAfterSeconds taşımıyor: %+v", k)
			}
			return
		}
	}
	t.Errorf("TTL index'i kurulmadı: %+v", entries)
}

func TestExpiredVerificationIsStillReturned(t *testing.T) {
	// Süresi geçmiş kayıt da dönüyor; sönme kararını domain veriyor.
	// Böylece "süresi doldu" ile "hiç kod istenmemiş" ayrı kalıyor ve
	// kullanıcıya doğru şey söylenebiliyor.
	r := newVerificationRepo(t)
	ctx := context.Background()

	v := sampleVerification("omer@example.com", "ozut-1")
	v.ExpiresAt = testAni.Add(-time.Minute)
	if err := r.Upsert(ctx, v); err != nil {
		t.Fatalf("kayıt yazılamadı: %v", err)
	}

	found, err := r.Find(ctx, "omer@example.com", domain.PurposeRegister)
	if err != nil {
		t.Fatalf("süresi geçmiş kayıt depodan dönmedi: %v", err)
	}
	if found.CanAttempt(testAni, 5) {
		t.Error("süresi geçmiş kayıt deneme kabul etti")
	}
}

func TestPurposesDoNotShareARecord(t *testing.T) {
	// Kayıt kodu ile şifre sıfırlama kodu AYRI kayıtlar. Tek havuz
	// olsaydı biri ötekinin yerine geçer ve "yeni kod eskisini geçersiz
	// kılar" kuralı iki akışı birbirine bağlardı (ADR-0030).
	r := newVerificationRepo(t)
	ctx := context.Background()
	email := "amac@ornek.test"

	entry := sampleVerification(email, "kayit-ozutu")
	reset := sampleVerification(email, "sifirlama-ozutu")
	reset.Purpose = domain.PurposePasswordReset

	if err := r.Upsert(ctx, entry); err != nil {
		t.Fatalf("kayıt kodu yazılamadı: %v", err)
	}
	if err := r.Upsert(ctx, reset); err != nil {
		t.Fatalf("sıfırlama kodu yazılamadı: %v", err)
	}

	// İkisi de duruyor ve içerikleri karışmamış.
	k, err := r.Find(ctx, email, domain.PurposeRegister)
	if err != nil {
		t.Fatalf("kayıt kodu bulunamadı: %v", err)
	}
	if k.CodeHash != "kayit-ozutu" {
		t.Errorf("kayıt kodunun özütü: %q", k.CodeHash)
	}

	sf, err := r.Find(ctx, email, domain.PurposePasswordReset)
	if err != nil {
		t.Fatalf("sıfırlama kodu bulunamadı: %v", err)
	}
	if sf.CodeHash != "sifirlama-ozutu" {
		t.Errorf("sıfırlama kodunun özütü: %q", sf.CodeHash)
	}
}

func TestNewCodeOnlyKillsItsOwnPurpose(t *testing.T) {
	// "Yeni kod eskisini geçersiz kılar" kuralı AMAÇ BAŞINA işliyor.
	r := newVerificationRepo(t)
	ctx := context.Background()
	email := "amac2@ornek.test"

	reset := sampleVerification(email, "duran-sifirlama")
	reset.Purpose = domain.PurposePasswordReset
	if err := r.Upsert(ctx, reset); err != nil {
		t.Fatal(err)
	}

	// Aynı adres için KAYIT kodu isteniyor.
	if err := r.Upsert(ctx, sampleVerification(email, "yeni-kayit")); err != nil {
		t.Fatal(err)
	}

	sf, err := r.Find(ctx, email, domain.PurposePasswordReset)
	if err != nil {
		t.Fatalf("kayıt kodu istemek sıfırlama kodunu öldürdü: %v", err)
	}
	if sf.CodeHash != "duran-sifirlama" {
		t.Errorf("sıfırlama kodu değişti: %q", sf.CodeHash)
	}
}

func TestDeleteOnlyRemovesItsOwnPurpose(t *testing.T) {
	r := newVerificationRepo(t)
	ctx := context.Background()
	email := "amac3@ornek.test"

	reset := sampleVerification(email, "kalacak")
	reset.Purpose = domain.PurposePasswordReset
	if err := r.Upsert(ctx, reset); err != nil {
		t.Fatal(err)
	}
	if err := r.Upsert(ctx, sampleVerification(email, "gidecek")); err != nil {
		t.Fatal(err)
	}

	if err := r.Delete(ctx, email, domain.PurposeRegister); err != nil {
		t.Fatal(err)
	}

	if _, err := r.Find(ctx, email, domain.PurposeRegister); err == nil {
		t.Error("kayıt kodu silinmedi")
	}
	if _, err := r.Find(ctx, email, domain.PurposePasswordReset); err != nil {
		t.Errorf("sıfırlama kodu da silindi: %v", err)
	}
}
