// ROL:     DRIVEN ADAPTER
//          Not sayacının testleri. Asıl soru: henüz var olmayan bir
//          koleksiyona sorgu atmak güvenli mi?
// KALIP:   -

package infrastructure_test

import (
	"context"
	"testing"
)

// TestCountingInAMissingCollectionReturnsZero, var olmayan koleksiyona
// yapılan sorgunun hata değil sıfır döndürdüğünü doğrular.
//
// BU TESTİN ASIL İŞİ BU. `notes` koleksiyonu bu fazda yazılmadı. Sorgu
// hata döndürseydi konu başlığı silme hiç çalışmazdı: handler sayımı
// başarısız sayar ve her silme isteği 500 ile düşerdi.
//
// MongoDB şemasız olduğu için olmayan koleksiyon boş bir koleksiyon gibi
// davranıyor. Bu, kuralı bugün yazıp not fazında silme tarafına hiç
// dönmememizi sağlıyor (design → karar 8).
func TestCountingInAMissingCollectionReturnsZero(t *testing.T) {
	_, c := depo(t)

	n, err := c.CountByTopic(context.Background(), kullanici, "herhangi-bir-id")
	if err != nil {
		t.Fatalf("olmayan koleksiyonda sayım hata verdi: %v", err)
	}
	if n != 0 {
		t.Errorf("sayı %d, beklenen 0", n)
	}
}

// TestNotesUnderATopicAreCounted, konu başlığına bağlı notların sayıldığını
// doğrular.
//
// Test `notes` koleksiyonuna ELLE kayıt yazıyor: not fazı gelmeden
// kuralın çalıştığını göstermenin tek yolu bu.
func TestNotesUnderATopicAreCounted(t *testing.T) {
	r, c := depo(t)
	ctx := context.Background()

	id := ekle(t, r, kullanici, "", "Yazılım")

	not(t, kullanici, id)
	not(t, kullanici, id)

	n, err := c.CountByTopic(ctx, kullanici, id)
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if n != 2 {
		t.Errorf("sayı %d, beklenen 2", n)
	}
}

// TestNotesOfAnotherTopicAreNotCounted, başka konu başlığının notlarının
// sayılmadığını doğrular.
func TestNotesOfAnotherTopicAreNotCounted(t *testing.T) {
	r, c := depo(t)
	ctx := context.Background()

	yazilim := ekle(t, r, kullanici, "", "Yazılım")
	spor := ekle(t, r, kullanici, "", "Spor")

	not(t, kullanici, yazilim)

	n, err := c.CountByTopic(ctx, kullanici, spor)
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if n != 0 {
		t.Errorf("boş konu başlığının not sayısı %d", n)
	}
}

// TestNotesOfAnotherAccountAreNotCounted, başka hesabın notlarının
// sayılmadığını doğrular.
//
// Sayım kullanıcı kimliğiyle yapılmasaydı bir kullanıcının notu başka bir
// kullanıcının boş konu başlığını silinemez hâle getirebilirdi (ADR-0012).
func TestNotesOfAnotherAccountAreNotCounted(t *testing.T) {
	r, c := depo(t)
	ctx := context.Background()

	id := ekle(t, r, kullanici, "", "Yazılım")

	// Diğer hesap, AYNI konu başlığı kimliğine not yazıyor. Gerçekte olmaz ama
	// filtrenin sahipliği gerçekten kontrol ettiğini göstermenin en net
	// yolu bu.
	not(t, digeri, id)

	n, err := c.CountByTopic(ctx, kullanici, id)
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if n != 0 {
		t.Errorf("başka hesabın notu sayıldı: %d", n)
	}
}
