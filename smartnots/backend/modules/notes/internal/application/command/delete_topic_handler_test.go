// ROL:     INBOUND PORT
//          Silme use case'inin testleri.
// KALIP:   -

package command_test

import (
	"context"
	"errors"
	"testing"

	"smartnots/modules/notes/internal/application/command"
)

// TestEmptyTopicIsDeleted, boş konu başlığının silindiğini doğrular.
func TestEmptyTopicIsDeleted(t *testing.T) {
	e := kur()

	id := e.baslikEkle(t, kullanici, "", "Yazılım")

	got, err := e.delete.Handle(oturum(kullanici),
		&command.DeleteTopicRequest{ID: id})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	// Silmenin döndürecek bir kaynağı yok; nil yanıt 204 olarak yazılıyor.
	if got != nil {
		t.Errorf("silme yanıt döndürdü: %+v", got)
	}

	if _, duruyor := e.topics.rows[id]; duruyor {
		t.Error("konu başlığı silinmedi")
	}
}

// TestTopicWithChildIsNotDeleted, altında alt başlık olan konu başlığının
// silinmediğini doğrular.
func TestTopicWithChildIsNotDeleted(t *testing.T) {
	e := kur()

	yazilim := e.baslikEkle(t, kullanici, "", "Yazılım")
	e.baslikEkle(t, kullanici, yazilim, "Mimari", yazilim)

	_, err := e.delete.Handle(oturum(kullanici),
		&command.DeleteTopicRequest{ID: yazilim})
	wantCode(t, err, "topic.not_empty")

	if _, duruyor := e.topics.rows[yazilim]; !duruyor {
		t.Error("dolu konu başlığı silindi")
	}
}

// TestTopicWithNoteIsNotDeleted, altında not olan konu başlığının silinmediğini
// doğrular.
//
// Not bu fazda yazılmadı; sayım ayrı bir port üzerinden geliyor ve test
// o porta sayı veriyor. Not fazı geldiğinde gerçek depo aynı arayüzü
// karşılayacak ve bu kural kendiliğinden çalışacak (design → karar 8).
func TestTopicWithNoteIsNotDeleted(t *testing.T) {
	e := kur()

	id := e.baslikEkle(t, kullanici, "", "Yazılım")
	e.notes.sayilar[kullanici+"/"+id] = 1

	_, err := e.delete.Handle(oturum(kullanici),
		&command.DeleteTopicRequest{ID: id})
	wantCode(t, err, "topic.not_empty")

	if _, duruyor := e.topics.rows[id]; !duruyor {
		t.Error("notu olan konu başlığı silindi")
	}
}

// TestAnotherAccountsNoteDoesNotBlockDeletion, başka hesabın notunun bu
// kullanıcının konu başlığını kilitlemediğini doğrular.
//
// Sayım kullanıcı kimliğiyle yapılmasaydı bir kullanıcının notu başka bir
// kullanıcının boş konu başlığını silinemez hâle getirebilirdi.
func TestAnotherAccountsNoteDoesNotBlockDeletion(t *testing.T) {
	e := kur()

	id := e.baslikEkle(t, kullanici, "", "Yazılım")
	e.notes.sayilar[digeri+"/"+id] = 3

	if _, err := e.delete.Handle(oturum(kullanici),
		&command.DeleteTopicRequest{ID: id}); err != nil {
		t.Errorf("başka hesabın notu silmeyi engelledi: %v", err)
	}
}

// TestDeletingDoesNotCascade, silmenin altındaki hiçbir kaydı
// götürmediğini doğrular.
//
// Konu başlığı boşken siliniyor, dolayısıyla zincirleme silme hiç devreye
// girmiyor. Bu test o garantiyi koruyor: bir gün "kolaylık olsun" diye
// zincirleme silme eklenirse kırmızıya düşer.
func TestDeletingDoesNotCascade(t *testing.T) {
	e := kur()

	yazilim := e.baslikEkle(t, kullanici, "", "Yazılım")
	mimari := e.baslikEkle(t, kullanici, yazilim, "Mimari", yazilim)

	// Dolu konu başlığını silmeye çalış: reddedilmeli ve alt başlık yerinde kalmalı.
	_, _ = e.delete.Handle(oturum(kullanici),
		&command.DeleteTopicRequest{ID: yazilim})

	if _, duruyor := e.topics.rows[mimari]; !duruyor {
		t.Error("alt başlık silindi")
	}
	if _, duruyor := e.topics.rows[yazilim]; !duruyor {
		t.Error("üst başlık silindi")
	}
}

// TestDeleteOfAnotherAccountIsRejected, başka hesabın konu başlığının
// silinemediğini doğrular.
func TestDeleteOfAnotherAccountIsRejected(t *testing.T) {
	e := kur()

	baskasinin := e.baslikEkle(t, digeri, "", "Yazılım")

	_, err := e.delete.Handle(oturum(kullanici),
		&command.DeleteTopicRequest{ID: baskasinin})
	wantCode(t, err, "topic.not_found")

	if _, duruyor := e.topics.rows[baskasinin]; !duruyor {
		t.Error("başka hesabın konu başlığını silindi")
	}
}

// TestDeleteOfMissingTopicIsRejected, var olmayan konu başlığının silinmesinin
// reddedildiğini doğrular.
func TestDeleteOfMissingTopicIsRejected(t *testing.T) {
	e := kur()

	_, err := e.delete.Handle(oturum(kullanici),
		&command.DeleteTopicRequest{ID: "olmayan"})
	wantCode(t, err, "topic.not_found")
}

// TestNoteCounterFailureStopsDeletion, not sayımı başarısız olursa
// silmenin yapılmadığını doğrular.
//
// Sayım hatası "not yok" sayılsaydı bir veritabanı arızası sırasında dolu
// konu başlıkları silinebilirdi.
func TestNoteCounterFailureStopsDeletion(t *testing.T) {
	e := kur()

	id := e.baslikEkle(t, kullanici, "", "Yazılım")
	e.notes.hata = errors.New("veritabanı yanıt vermiyor")

	if _, err := e.delete.Handle(oturum(kullanici),
		&command.DeleteTopicRequest{ID: id}); err == nil {
		t.Error("sayım hatasına rağmen silme başarılı döndü")
	}

	if _, duruyor := e.topics.rows[id]; !duruyor {
		t.Error("sayım hatasına rağmen konu başlığı silindi")
	}
}

// TestDeleteWithoutSessionIsRejected, oturumsuz isteğin reddedildiğini
// doğrular.
func TestDeleteWithoutSessionIsRejected(t *testing.T) {
	e := kur()

	id := e.baslikEkle(t, kullanici, "", "Yazılım")

	_, err := e.delete.Handle(context.Background(),
		&command.DeleteTopicRequest{ID: id})
	wantCode(t, err, "auth.no_session")

	if _, duruyor := e.topics.rows[id]; !duruyor {
		t.Error("oturumsuz istek konu başlığını sildi")
	}
}
