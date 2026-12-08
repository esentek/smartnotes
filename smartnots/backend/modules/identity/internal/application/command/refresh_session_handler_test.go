// ROL:     INBOUND PORT
//          command/refresh_session_handler.go testleri.
// KALIP:   -

package command_test

import (
	"context"
	"testing"
	"time"

	"smartnots/modules/identity/internal/application/command"
)

func TestRefreshRotatesTokenAndIssuesNewAccessToken(t *testing.T) {
	e := newEnv(true)
	oturum := e.signUp(t, "omer@example.com", "gizlisifre123")

	yeni, err := e.refresh.Handle(context.Background(),
		&command.RefreshSessionRequest{RefreshToken: oturum.RefreshToken})
	if err != nil {
		t.Fatalf("yenileme başarısız: %v", err)
	}

	if yeni.AccessToken == oturum.AccessToken {
		t.Error("yenileme aynı erişim jetonunu döndürdü")
	}
	if yeni.RefreshToken == oturum.RefreshToken {
		t.Error("yenileme jetonu DÖNMEDİ — rotasyon çalışmıyor")
	}
	if yeni.User.ID != oturum.User.ID {
		t.Error("yenileme başka kullanıcıya oturum verdi")
	}
}

func TestUsedRefreshTokenIsRejected(t *testing.T) {
	e := newEnv(true)
	oturum := e.signUp(t, "omer@example.com", "gizlisifre123")

	if _, err := e.refresh.Handle(context.Background(),
		&command.RefreshSessionRequest{RefreshToken: oturum.RefreshToken}); err != nil {
		t.Fatalf("ilk yenileme başarısız: %v", err)
	}

	// Aynı jeton ikinci kez.
	_, err := e.refresh.Handle(context.Background(),
		&command.RefreshSessionRequest{RefreshToken: oturum.RefreshToken})
	wantCode(t, err, "auth.refresh_reused")
}

func TestReuseDropsEverySessionOfTheAccount(t *testing.T) {
	// İşaretli bir jetonun ikinci kez gelmesinin masum bir açıklaması yok:
	// jeton ya çalınmış ya kopyalanmış. Hangi kopyanın saldırgana ait
	// olduğunu bilemediğimiz için ikisini de düşürüyoruz
	// (ADR-0027 kural 34).
	e := newEnv(true)
	oturum := e.signUp(t, "omer@example.com", "gizlisifre123")

	// Kullanıcının ikinci bir cihazdan girişi.
	ikinciCihaz, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email: "omer@example.com", Password: "gizlisifre123",
	})
	if err != nil {
		t.Fatalf("ikinci giriş: %v", err)
	}
	if e.sessions.count() != 2 {
		t.Fatalf("test kurgusu bozuk: %d oturum", e.sessions.count())
	}

	// Birinci jeton bir kez kullanılıyor.
	if _, err := e.refresh.Handle(context.Background(),
		&command.RefreshSessionRequest{RefreshToken: oturum.RefreshToken}); err != nil {
		t.Fatalf("ilk yenileme: %v", err)
	}

	// Ve çalınmış kopyasıyla ikinci kez.
	_, err = e.refresh.Handle(context.Background(),
		&command.RefreshSessionRequest{RefreshToken: oturum.RefreshToken})
	wantCode(t, err, "auth.refresh_reused")

	if e.sessions.count() != 0 {
		t.Errorf("hesabın oturumları düşmedi: %d kaldı", e.sessions.count())
	}

	// İkinci cihazın jetonu da artık çalışmıyor — kullanıcı yeniden giriş
	// yapar.
	_, err = e.refresh.Handle(context.Background(),
		&command.RefreshSessionRequest{RefreshToken: ikinciCihaz.RefreshToken})
	wantCode(t, err, "auth.refresh_invalid")
}

func TestUsedRecordIsMarkedNotDeleted(t *testing.T) {
	// Bu tasarımın can damarı. Kullanılan kayıt SİLİNSEYDİ, yeniden
	// kullanılan bir jeton ile hiç var olmamış bir jeton birbirinden ayırt
	// edilemezdi — ikisi de "bulunamadı" olurdu ve hırsızlık hiç fark
	// edilmezdi (ADR-0029).
	e := newEnv(true)
	oturum := e.signUp(t, "omer@example.com", "gizlisifre123")

	if _, err := e.refresh.Handle(context.Background(),
		&command.RefreshSessionRequest{RefreshToken: oturum.RefreshToken}); err != nil {
		t.Fatalf("yenileme: %v", err)
	}

	// Eski kayıt hâlâ duruyor (işaretli) + yeni kayıt = iki kayıt.
	if e.sessions.count() != 2 {
		t.Errorf("kullanılan kayıt silindi: %d kayıt var, beklenen 2",
			e.sessions.count())
	}

	var isaretli int
	for _, s := range e.sessions.rows {
		if s.IsUsed() {
			isaretli++
		}
	}
	if isaretli != 1 {
		t.Errorf("işaretli kayıt sayısı %d, beklenen 1", isaretli)
	}
}

func TestExpiredRefreshTokenIsRejectedAsInvalidNotReused(t *testing.T) {
	// Süresi geçmiş jeton sıradan bir sönme; hırsızlık sayılıp bütün
	// oturumları düşürmemeli.
	e := newEnv(true)
	oturum := e.signUp(t, "omer@example.com", "gizlisifre123")

	ikinci, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email: "omer@example.com", Password: "gizlisifre123",
	})
	if err != nil {
		t.Fatalf("ikinci giriş: %v", err)
	}

	// Sahte saati on beş günün ötesine sarıyoruz.
	e.clock.advance(testRefreshTTL + time.Hour)

	_, err = e.refresh.Handle(context.Background(),
		&command.RefreshSessionRequest{RefreshToken: oturum.RefreshToken})
	wantCode(t, err, "auth.refresh_invalid")

	// Diğer oturum SİLİNMEMELİ: sönme hırsızlık değil.
	if _, ok := e.sessions.rows[hashFor(ikinci.RefreshToken)]; !ok {
		t.Error("süresi geçmiş jeton diğer oturumları da düşürdü")
	}
}

func TestRefreshWithoutTokenIsRejected(t *testing.T) {
	e := newEnv(true)

	_, err := e.refresh.Handle(context.Background(),
		&command.RefreshSessionRequest{RefreshToken: ""})
	wantCode(t, err, "auth.refresh_invalid")
}

func TestUnknownRefreshTokenIsRejected(t *testing.T) {
	e := newEnv(true)
	e.signUp(t, "omer@example.com", "gizlisifre123")

	_, err := e.refresh.Handle(context.Background(),
		&command.RefreshSessionRequest{RefreshToken: "uydurma-jeton"})
	wantCode(t, err, "auth.refresh_invalid")

	// Uydurma bir jeton hesabın oturumlarını düşürmemeli; yoksa herkes
	// rastgele jeton göndererek başkasını attırabilirdi.
	if e.sessions.count() != 1 {
		t.Errorf("uydurma jeton oturumları etkiledi: %d", e.sessions.count())
	}
}

func TestRotationKeepsTheSameFamily(t *testing.T) {
	// Aynı girişin bütün rotasyonları aynı FamilyID'yi taşıyor
	// (design → karar 3). Alan şimdi tutulmazsa ileride "yalnız bu aileyi
	// düşür" davranışı veri olmadan yazılamaz.
	e := newEnv(true)
	oturum := e.signUp(t, "omer@example.com", "gizlisifre123")

	ilkAile := e.sessions.rows[hashFor(oturum.RefreshToken)].FamilyID
	if ilkAile == "" {
		t.Fatal("girişte aile kimliği atanmadı")
	}

	yeni, err := e.refresh.Handle(context.Background(),
		&command.RefreshSessionRequest{RefreshToken: oturum.RefreshToken})
	if err != nil {
		t.Fatalf("yenileme: %v", err)
	}

	if got := e.sessions.rows[hashFor(yeni.RefreshToken)].FamilyID; got != ilkAile {
		t.Errorf("rotasyon aile kimliğini değiştirdi: %q -> %q", ilkAile, got)
	}
}

func TestEachLoginStartsANewFamily(t *testing.T) {
	e := newEnv(true)
	birinci := e.signUp(t, "omer@example.com", "gizlisifre123")

	ikinci, err := e.login.Handle(context.Background(), &command.LoginRequest{
		Email: "omer@example.com", Password: "gizlisifre123",
	})
	if err != nil {
		t.Fatalf("ikinci giriş: %v", err)
	}

	a := e.sessions.rows[hashFor(birinci.RefreshToken)].FamilyID
	b := e.sessions.rows[hashFor(ikinci.RefreshToken)].FamilyID
	if a == b {
		t.Error("iki ayrı giriş aynı aileyi paylaştı")
	}
}

func TestRefreshTokenIsNotStoredReadable(t *testing.T) {
	// Veritabanına jetonun KENDİSİ değil özütü yazılıyor: veritabanını
	// okuyabilen biri herkesin oturumunu ele geçirebilirdi
	// (ADR-0027 kural 35).
	e := newEnv(true)
	oturum := e.signUp(t, "omer@example.com", "gizlisifre123")

	for id := range e.sessions.rows {
		if id == oturum.RefreshToken {
			t.Error("yenileme jetonu veritabanında açık duruyor")
		}
	}
	if _, ok := e.sessions.rows[hashFor(oturum.RefreshToken)]; !ok {
		t.Error("özüt anahtarıyla kayıt bulunamadı")
	}
}
