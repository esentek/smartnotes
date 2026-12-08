// ROL:     DRIVEN ADAPTER
//          infrastructure/session_repository.go testleri. Gerçek MongoDB'ye
//          karşı koşuyor.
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

func newSessionRepo(t *testing.T) *infrastructure.SessionRepository {
	t.Helper()
	db := veritabani(t)
	indexleriKur(t, db, infrastructure.SessionIndexes())
	return infrastructure.NewSessionRepository(db)
}

func ornekOturum(id, userID string) domain.Session {
	return domain.Session{
		ID:        id,
		UserID:    userID,
		FamilyID:  "aile-1",
		ExpiresAt: testAni.Add(360 * time.Hour),
		CreatedAt: testAni,
	}
}

func TestSessionRoundTrip(t *testing.T) {
	r := newSessionRepo(t)
	ctx := context.Background()

	if err := r.Create(ctx, ornekOturum("ozut-1", "kullanici-1")); err != nil {
		t.Fatalf("oturum yazılamadı: %v", err)
	}

	s, err := r.FindByID(ctx, "ozut-1")
	if err != nil {
		t.Fatalf("oturum bulunamadı: %v", err)
	}
	if s.UserID != "kullanici-1" || s.FamilyID != "aile-1" {
		t.Errorf("alanlar kaybolmuş: %+v", s)
	}
	if s.IsUsed() {
		t.Error("yeni oturum işaretli geldi")
	}
	if !s.ExpiresAt.Equal(testAni.Add(360 * time.Hour)) {
		t.Errorf("son kullanma anı %v", s.ExpiresAt)
	}
}

func TestMarkUsedDoesNotDeleteTheRecord(t *testing.T) {
	// Bu tasarımın can damarı. Kayıt SİLİNSEYDİ, yeniden kullanılan bir
	// jeton ile hiç var olmamış bir jeton birbirinden ayırt edilemezdi —
	// ikisi de "bulunamadı" olurdu ve hırsızlık hiç fark edilmezdi
	// (ADR-0027 kural 34).
	r := newSessionRepo(t)
	ctx := context.Background()

	if err := r.Create(ctx, ornekOturum("ozut-1", "kullanici-1")); err != nil {
		t.Fatalf("oturum yazılamadı: %v", err)
	}

	an := testAni.Add(time.Minute)
	if err := r.MarkUsed(ctx, "ozut-1", an); err != nil {
		t.Fatalf("işaretlenemedi: %v", err)
	}

	s, err := r.FindByID(ctx, "ozut-1")
	if err != nil {
		t.Fatalf("işaretlenen kayıt kayboldu: %v", err)
	}
	if !s.IsUsed() {
		t.Fatal("kayıt işaretlenmedi")
	}
	if !s.UsedAt.Equal(an) {
		t.Errorf("işaretleme anı %v, beklenen %v", *s.UsedAt, an)
	}
}

func TestMarkUsedIsRefusedTheSecondTime(t *testing.T) {
	// Koşul usedAt: nil taşıyor; iki istek aynı anda gelirse yalnız biri
	// işaretleyebiliyor. Bu koşul olmasaydı iki eşzamanlı yenileme de
	// başarılı olurdu ve rotasyonun anlamı kalmazdı.
	r := newSessionRepo(t)
	ctx := context.Background()

	if err := r.Create(ctx, ornekOturum("ozut-1", "kullanici-1")); err != nil {
		t.Fatalf("oturum yazılamadı: %v", err)
	}
	if err := r.MarkUsed(ctx, "ozut-1", testAni); err != nil {
		t.Fatalf("birinci işaretleme: %v", err)
	}

	err := r.MarkUsed(ctx, "ozut-1", testAni.Add(time.Minute))
	if !apperr.IsNotFound(err) {
		t.Errorf("ikinci işaretleme kabul edildi: %v", err)
	}
}

func TestExpiredSessionIsStillReturnedByTheRepository(t *testing.T) {
	// Süresi geçmiş kayıt SORGUDA ELENMİYOR. Elenseydi süresi geçmiş bir
	// jeton ile hiç var olmamış bir jeton aynı cevaba düşerdi; oysa çağıran
	// taraf "süresi geçti" ile "yeniden kullanıldı" durumlarını ayırt etmek
	// zorunda. Sönme kararını domain veriyor (design → karar 14).
	r := newSessionRepo(t)
	ctx := context.Background()

	s := ornekOturum("ozut-1", "kullanici-1")
	s.ExpiresAt = testAni.Add(-time.Hour) // çoktan sönmüş
	if err := r.Create(ctx, s); err != nil {
		t.Fatalf("oturum yazılamadı: %v", err)
	}

	bulunan, err := r.FindByID(ctx, "ozut-1")
	if err != nil {
		t.Fatalf("süresi geçmiş kayıt depodan dönmedi: %v", err)
	}
	// Ama domain onu kullanılamaz sayıyor — TTL temizleyicisi beklenmeden.
	if bulunan.IsUsable(testAni) {
		t.Error("süresi geçmiş oturum kullanılabilir sayıldı")
	}
	if !bulunan.IsExpired(testAni) {
		t.Error("sönme kararı domain tarafında verilmedi")
	}
}

func TestDeleteAllForUserDropsOnlyThatUser(t *testing.T) {
	r := newSessionRepo(t)
	ctx := context.Background()

	for _, s := range []domain.Session{
		ornekOturum("ozut-1", "kullanici-1"),
		ornekOturum("ozut-2", "kullanici-1"),
		ornekOturum("ozut-3", "baskasi"),
	} {
		if err := r.Create(ctx, s); err != nil {
			t.Fatalf("oturum yazılamadı: %v", err)
		}
	}

	n, err := r.DeleteAllForUser(ctx, "kullanici-1")
	if err != nil {
		t.Fatalf("oturumlar silinemedi: %v", err)
	}
	if n != 2 {
		t.Errorf("silinen sayı %d, beklenen 2", n)
	}

	// Başkasının oturumuna dokunulmamalı (ADR-0012).
	if _, err := r.FindByID(ctx, "ozut-3"); err != nil {
		t.Errorf("başka kullanıcının oturumu silindi: %v", err)
	}
	if _, err := r.FindByID(ctx, "ozut-1"); !apperr.IsNotFound(err) {
		t.Errorf("kullanıcının oturumu silinmedi: %v", err)
	}
}

func TestDeleteRemovesASingleSession(t *testing.T) {
	r := newSessionRepo(t)
	ctx := context.Background()

	if err := r.Create(ctx, ornekOturum("ozut-1", "kullanici-1")); err != nil {
		t.Fatalf("oturum yazılamadı: %v", err)
	}
	if err := r.Delete(ctx, "ozut-1"); err != nil {
		t.Fatalf("silinemedi: %v", err)
	}
	if _, err := r.FindByID(ctx, "ozut-1"); !apperr.IsNotFound(err) {
		t.Errorf("silinen kayıt hâlâ bulunuyor: %v", err)
	}
	// İkinci silme "bulunamadı" demeli.
	if err := r.Delete(ctx, "ozut-1"); !apperr.IsNotFound(err) {
		t.Errorf("olmayan kayıt silinirken hata dönmedi: %v", err)
	}
}

func TestSessionTTLIndexIsCreated(t *testing.T) {
	// TTL'in GERÇEKTEN sildiğini beklemek dakikalar sürüyor: MongoDB'nin
	// temizleyicisi yaklaşık altmış saniyede bir koşuyor. Bu yüzden burada
	// index'in KURULDUĞU doğrulanıyor; sönme davranışı ise yukarıdaki
	// testte sorgu seviyesinde sınanıyor (design → karar 14).
	db := veritabani(t)
	indexleriKur(t, db, infrastructure.SessionIndexes())

	cur, err := db.Collection(infrastructure.SessionsCollection).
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

	var ttl, userID bool
	for _, k := range kayitlar {
		switch k.Name {
		case "expiresAt_ttl":
			ttl = true
			if k.ExpireAfterSeconds == nil || *k.ExpireAfterSeconds != 0 {
				t.Errorf("TTL index'i expireAfterSeconds taşımıyor: %+v", k)
			}
		case "userId":
			userID = true
		}
	}
	if !ttl {
		t.Errorf("TTL index'i kurulmadı: %+v", kayitlar)
	}
	if !userID {
		// Hırsızlık tespitinde bütün oturumları silen sorgu bunu kullanıyor.
		t.Errorf("userId index'i kurulmadı: %+v", kayitlar)
	}
}

func TestMissingSessionIsReportedAsNotFound(t *testing.T) {
	r := newSessionRepo(t)

	if _, err := r.FindByID(context.Background(), "yok"); !apperr.IsNotFound(err) {
		t.Errorf("olmayan oturum için NotFound dönmedi: %v", err)
	}
	if err := r.MarkUsed(context.Background(), "yok", testAni); !apperr.IsNotFound(err) {
		t.Errorf("olmayan oturum işaretlenirken NotFound dönmedi: %v", err)
	}
}
