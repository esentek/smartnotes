// ROL:     DRIVEN ADAPTER
//          infrastructure/user_repository.go testleri. Gerçek MongoDB'ye
//          karşı koşuyor.
// KALIP:   -

package infrastructure_test

import (
	"context"
	"testing"

	"smartnots/modules/identity/internal/domain"
	"smartnots/modules/identity/internal/infrastructure"
	"smartnots/pkg/apperr"
)

func newUserRepo(t *testing.T) *infrastructure.UserRepository {
	t.Helper()
	db := veritabani(t)
	indexleriKur(t, db, infrastructure.UserIndexes())
	return infrastructure.NewUserRepository(db)
}

func ornekKullanici(email string) domain.User {
	return domain.User{
		Email:        email,
		DisplayName:  "Ömer",
		PasswordHash: "$2a$04$ornek-ozut",
		CreatedAt:    testAni,
	}
}

func TestUserRoundTrip(t *testing.T) {
	r := newUserRepo(t)
	ctx := context.Background()

	id, err := r.Create(ctx, ornekKullanici("omer@example.com"))
	if err != nil {
		t.Fatalf("kullanıcı yazılamadı: %v", err)
	}
	if id == "" {
		t.Fatal("kimlik dönmedi")
	}

	byEmail, err := r.FindByEmail(ctx, "omer@example.com")
	if err != nil {
		t.Fatalf("adrese göre bulunamadı: %v", err)
	}
	byID, err := r.FindByID(ctx, id)
	if err != nil {
		t.Fatalf("kimliğe göre bulunamadı: %v", err)
	}

	if byEmail.ID != id || byID.ID != id {
		t.Errorf("kimlikler tutmuyor: %q / %q / %q", id, byEmail.ID, byID.ID)
	}
	if byID.DisplayName != "Ömer" || byID.PasswordHash != "$2a$04$ornek-ozut" {
		t.Errorf("alanlar kaybolmuş: %+v", byID)
	}
	if !byID.CreatedAt.Equal(testAni) {
		t.Errorf("oluşturma anı %v, beklenen %v", byID.CreatedAt, testAni)
	}
}

func TestUniqueEmailIndexRejectsTheSecondRecord(t *testing.T) {
	// "Önce var mı diye sor, sonra yaz" YAPILMIYOR: iki istek aynı anda
	// gelirse o kontrol ikisini de geçirir. Tekilliği sağlayan tek şey bu
	// index.
	r := newUserRepo(t)
	ctx := context.Background()

	if _, err := r.Create(ctx, ornekKullanici("omer@example.com")); err != nil {
		t.Fatalf("birinci kayıt: %v", err)
	}

	_, err := r.Create(ctx, ornekKullanici("omer@example.com"))
	if err == nil {
		t.Fatal("aynı adrese ikinci hesap açıldı")
	}
	ae, ok := apperr.From(err)
	if !ok || ae.Kind != apperr.KindConflict {
		t.Errorf("beklenen çakışma hatası gelmedi: %v", err)
	}
	if ae.Code != "auth.email_taken" {
		t.Errorf("hata kodu %q, beklenen auth.email_taken", ae.Code)
	}
}

func TestUserIndexIsActuallyCreated(t *testing.T) {
	db := veritabani(t)
	n := indexleriKur(t, db, infrastructure.UserIndexes())

	// EnsureIndexes'in boş geçmediğinin kanıtı.
	if n == 0 {
		t.Fatal("hiç index kurulmadı")
	}

	cur, err := db.Collection(infrastructure.UsersCollection).
		Indexes().List(context.Background())
	if err != nil {
		t.Fatalf("index listesi okunamadı: %v", err)
	}
	var kayitlar []struct {
		Name   string `bson:"name"`
		Unique bool   `bson:"unique"`
	}
	if err := cur.All(context.Background(), &kayitlar); err != nil {
		t.Fatalf("index listesi çözülemedi: %v", err)
	}

	var bulundu bool
	for _, k := range kayitlar {
		if k.Name == "email_unique" {
			bulundu = true
			if !k.Unique {
				t.Error("email index'i tekil değil")
			}
		}
	}
	if !bulundu {
		t.Errorf("email_unique index'i kurulmadı: %+v", kayitlar)
	}
}

func TestMissingUserIsReportedAsNotFound(t *testing.T) {
	r := newUserRepo(t)
	ctx := context.Background()

	if _, err := r.FindByEmail(ctx, "yok@example.com"); !apperr.IsNotFound(err) {
		t.Errorf("kayıtsız adres için NotFound dönmedi: %v", err)
	}
	// Geçerli biçimli ama var olmayan kimlik.
	if _, err := r.FindByID(ctx, "507f1f77bcf86cd799439011"); !apperr.IsNotFound(err) {
		t.Errorf("var olmayan kimlik için NotFound dönmedi: %v", err)
	}
}

func TestMalformedIDIsReportedAsNotFound(t *testing.T) {
	// Biçimi bozuk kimlik "bulunamadı" sayılıyor: istemciye kimliğin nasıl
	// göründüğü hakkında bilgi vermiyoruz.
	r := newUserRepo(t)

	if _, err := r.FindByID(context.Background(), "kimlik-degil"); !apperr.IsNotFound(err) {
		t.Errorf("bozuk kimlik için NotFound dönmedi: %v", err)
	}
}

func TestDifferentEmailsCoexist(t *testing.T) {
	r := newUserRepo(t)
	ctx := context.Background()

	for _, email := range []string{"a@example.com", "b@example.com"} {
		if _, err := r.Create(ctx, ornekKullanici(email)); err != nil {
			t.Fatalf("%q yazılamadı: %v", email, err)
		}
	}

	n, err := paylasilanDB.Collection(infrastructure.UsersCollection).
		CountDocuments(ctx, map[string]any{})
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if n != 2 {
		t.Errorf("kayıt sayısı %d, beklenen 2", n)
	}
}
