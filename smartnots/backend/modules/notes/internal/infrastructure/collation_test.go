// ROL:     DRIVEN ADAPTER
//          Ad tekilliğinin Türkçe kurallarıyla çalıştığını doğrular.
//          Bu testler collation'lı tekil index'in bekçisi.
// KALIP:   -

package infrastructure_test

import (
	"context"
	"testing"

	"smartnots/modules/notes/internal/domain"
)

// TestSameNameUnderSameParentIsRejected, aynı üst altında aynı adın
// ikinci kez yazılamadığını doğrular.
//
// Engel KODDA DEĞİL, veritabanının tekil index'inde: kodda yapılan bir
// kontrol iki eşzamanlı isteği engellemez (design → karar 5).
func TestSameNameUnderSameParentIsRejected(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	yazilim := ekle(t, r, kullanici, "", "Yazılım")
	ekle(t, r, kullanici, yazilim, "Mimari", yazilim)

	_, err := r.Create(ctx, domain.Topic{
		UserID: kullanici, ParentID: yazilim, Name: "Mimari",
		Path: []string{yazilim},
	})
	wantCode(t, err, "topic.name_taken")
}

// TestTurkishUppercaseIsTheSameName, Türkçe büyük harfli yazımın aynı ad
// sayıldığını doğrular.
//
// BU TESTİN ASIL İŞİ BU. Karşılaştırma Go tarafında küçük harfe çevirerek
// yapılsaydı burada ÇİFT KAYIT oluşurdu:
//
//	strings.ToLower("MİMARİ") -> "mi̇mari̇"   (noktalı i korunuyor)
//	strings.ToLower("Mimari") -> "mimari"
//	                             EŞLEŞMEZ
//
// Türkçede İ->i ve I->ı; Unicode varsayılanı bunu bilmiyor. İşi
// veritabanının `tr` collation'ına bırakmak tuzağı kapatıyor.
//
// Index'in collation'ı yanlış kurulursa bu test kırmızıya düşer.
func TestTurkishUppercaseIsTheSameName(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	ekle(t, r, kullanici, "", "Mimari")

	_, err := r.Create(ctx, domain.Topic{
		UserID: kullanici, ParentID: "", Name: "MİMARİ", Path: []string{},
	})
	wantCode(t, err, "topic.name_taken")
}

// TestDotlessIAndCapitalIAreTheSameName, "Islak" ile "ISLAK" çiftini
// doğrular.
//
// İkinci Türkçe tuzak: `I` küçük harfe çevrildiğinde Türkçede `ı` olur,
// Unicode varsayılanında `i`. Yanlış yapılırsa "Islak" ve "ISLAK" ayrı
// adlar sayılır.
func TestDotlessIAndCapitalIAreTheSameName(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	ekle(t, r, kullanici, "", "Islak")

	_, err := r.Create(ctx, domain.Topic{
		UserID: kullanici, ParentID: "", Name: "ISLAK", Path: []string{},
	})
	wantCode(t, err, "topic.name_taken")
}

// TestCircumflexMakesADifferentName, şapkalı harfin AYRI bir ad
// sayıldığını doğrular.
//
// strength 2'nin sınırı burada: harf büyüklüğü yok sayılıyor ama şapka
// dikkate alınıyor. "Mimari" ile "MİMARİ" aynı yazımın iki hâli; "Mimari"
// ile "Mîmarî" farklı kelimeler ve kullanıcı ikisini ayrı konu başlığı olarak
// kurmak isteyebilir.
//
// strength 1 kullanılsaydı bu test kırmızıya düşerdi.
func TestCircumflexMakesADifferentName(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	ekle(t, r, kullanici, "", "Mimari")

	if _, err := r.Create(ctx, domain.Topic{
		UserID: kullanici, ParentID: "", Name: "Mîmarî", Path: []string{},
	}); err != nil {
		t.Errorf("şapkalı ad reddedildi: %v", err)
	}
}

// TestSameNameUnderDifferentParentsIsAllowed, farklı üstler altında aynı
// adın kabul edildiğini doğrular.
//
// Tekillik ÜST BAŞLIK BAŞINA: kullanıcı "Yazılım/Mimari" ve "Spor/Mimari"
// açabilmeli.
func TestSameNameUnderDifferentParentsIsAllowed(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	yazilim := ekle(t, r, kullanici, "", "Yazılım")
	spor := ekle(t, r, kullanici, "", "Spor")
	ekle(t, r, kullanici, yazilim, "Mimari", yazilim)

	if _, err := r.Create(ctx, domain.Topic{
		UserID: kullanici, ParentID: spor, Name: "Mimari",
		Path: []string{spor},
	}); err != nil {
		t.Errorf("farklı üst altında aynı ad reddedildi: %v", err)
	}
}

// TestDifferentAccountsMayUseTheSameName, iki hesabın aynı adı
// kullanabildiğini doğrular.
//
// Index `userId` ile başlıyor; başlamasaydı bir kullanıcının "Yazılım"
// konu başlığını diğerinin aynı adı açmasını engellerdi.
func TestDifferentAccountsMayUseTheSameName(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	ekle(t, r, kullanici, "", "Yazılım")

	if _, err := r.Create(ctx, domain.Topic{
		UserID: digeri, ParentID: "", Name: "Yazılım", Path: []string{},
	}); err != nil {
		t.Errorf("başka hesapta aynı ad reddedildi: %v", err)
	}
}

// TestRenameIntoAnExistingSiblingNameIsRejected, yeniden adlandırmanın da
// tekillik kuralına uyduğunu doğrular.
//
// Tekillik index'te olduğu için adlandırma da aynı engele çarpıyor —
// kodda ikinci bir kontrol yazmak gerekmiyor.
func TestRenameIntoAnExistingSiblingNameIsRejected(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	yazilim := ekle(t, r, kullanici, "", "Yazılım")
	ekle(t, r, kullanici, yazilim, "Mimari", yazilim)
	golang := ekle(t, r, kullanici, yazilim, "Go", yazilim)

	err := r.Rename(ctx, kullanici, golang, "Mimari")
	wantCode(t, err, "topic.name_taken")

	got, err := r.FindByID(ctx, kullanici, golang)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.Name != "Go" {
		t.Errorf("ad değişti: %q", got.Name)
	}
}

// TestRenameWithTurkishCaseIsAlsoRejected, adlandırmanın Türkçe harf
// çiftlerinde de engellendiğini doğrular.
func TestRenameWithTurkishCaseIsAlsoRejected(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	ekle(t, r, kullanici, "", "Mimari")
	spor := ekle(t, r, kullanici, "", "Spor")

	err := r.Rename(ctx, kullanici, spor, "MİMARİ")
	wantCode(t, err, "topic.name_taken")
}

// TestRenameToItsOwnNameIsAllowed, konu başlığının kendi adına yeniden
// adlandırılabildiğini doğrular.
//
// Tekil index konu başlığının kendi kaydını çakışma saymıyor; saysaydı kullanıcı
// adın başındaki boşluğu silmek için bile kaydı güncelleyemezdi.
func TestRenameToItsOwnNameIsAllowed(t *testing.T) {
	r, _ := depo(t)
	ctx := context.Background()

	id := ekle(t, r, kullanici, "", "Yazılım")

	if err := r.Rename(ctx, kullanici, id, "Yazılım"); err != nil {
		t.Errorf("kendi adına adlandırma reddedildi: %v", err)
	}
}
