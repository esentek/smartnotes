// ROL:     DRIVEN ADAPTER
//          infrastructure/password_hasher.go testleri.
// KALIP:   -

package infrastructure_test

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"smartnots/modules/identity/internal/infrastructure"
)

// testCost, testlerde kullanılan bcrypt maliyeti.
//
// En düşük değer BİLEREK seçildi: üretim maliyetiyle (10) koşulsaydı bu
// dosyadaki testler dakikalarca sürerdi. Maliyetin yapılandırmadan gelmesinin
// sebebi tam olarak bu (design → karar 11).
const testCost = bcrypt.MinCost

func newHasher(t *testing.T) *infrastructure.PasswordHasher {
	t.Helper()
	h, err := infrastructure.NewPasswordHasher(testCost)
	if err != nil {
		t.Fatalf("özütleyici kurulamadı: %v", err)
	}
	return h
}

func TestHashedPasswordComparesBack(t *testing.T) {
	h := newHasher(t)
	const sifre = "gizli-sifre-123"

	hash, err := h.Hash(sifre)
	if err != nil {
		t.Fatalf("özüt alınamadı: %v", err)
	}
	if !h.Compare(hash, sifre) {
		t.Error("doğru şifre eşleşmedi")
	}
	if h.Compare(hash, "yanlis-sifre-123") {
		t.Error("yanlış şifre eşleşti")
	}
}

func TestHashDoesNotContainThePassword(t *testing.T) {
	// Özüt şifreyi İÇERMEMELİ: içerseydi veritabanını okuyan biri şifreyi
	// doğrudan görürdü (ADR-0027 kural 8).
	h := newHasher(t)
	const sifre = "cok-ozel-bir-sifre"

	hash, err := h.Hash(sifre)
	if err != nil {
		t.Fatalf("özüt alınamadı: %v", err)
	}
	if strings.Contains(hash, sifre) {
		t.Errorf("özüt şifreyi içeriyor: %q", hash)
	}
	// Parçalarını da içermemeli.
	if strings.Contains(hash, "ozel") || strings.Contains(hash, "sifre") {
		t.Errorf("özüt şifrenin parçasını içeriyor: %q", hash)
	}
}

func TestSamePasswordProducesDifferentHashes(t *testing.T) {
	// bcrypt her özüte rastgele bir tuz (salt) ekliyor. Tuz olmasaydı aynı
	// şifreyi kullanan iki kullanıcı veritabanında aynı satırı taşırdı ve
	// bir kez kırılan şifre ikisini birden açardı.
	h := newHasher(t)
	const sifre = "gizli-sifre-123"

	a, err := h.Hash(sifre)
	if err != nil {
		t.Fatalf("birinci özüt: %v", err)
	}
	b, err := h.Hash(sifre)
	if err != nil {
		t.Fatalf("ikinci özüt: %v", err)
	}

	if a == b {
		t.Error("aynı şifre iki kez aynı özütü verdi — tuz eklenmiyor")
	}
	// Yine de ikisi de doğrulanmalı.
	if !h.Compare(a, sifre) || !h.Compare(b, sifre) {
		t.Error("tuzlu özütler doğrulanmadı")
	}
}

func TestCostComesFromConfiguration(t *testing.T) {
	// Maliyet özütün içine yazılıyor; oradan okunabiliyor.
	h := newHasher(t)

	hash, err := h.Hash("gizli-sifre-123")
	if err != nil {
		t.Fatalf("özüt alınamadı: %v", err)
	}

	cost, err := bcrypt.Cost([]byte(hash))
	if err != nil {
		t.Fatalf("maliyet okunamadı: %v", err)
	}
	if cost != testCost {
		t.Errorf("maliyet %d, beklenen %d — yapılandırmadan gelmiyor",
			cost, testCost)
	}

	// Farklı bir maliyetle kurulan özütleyici farklı maliyet yazmalı.
	h2, err := infrastructure.NewPasswordHasher(testCost + 1)
	if err != nil {
		t.Fatalf("ikinci özütleyici: %v", err)
	}
	hash2, err := h2.Hash("gizli-sifre-123")
	if err != nil {
		t.Fatalf("ikinci özüt: %v", err)
	}
	cost2, err := bcrypt.Cost([]byte(hash2))
	if err != nil {
		t.Fatalf("ikinci maliyet: %v", err)
	}
	if cost2 != testCost+1 {
		t.Errorf("ikinci maliyet %d, beklenen %d", cost2, testCost+1)
	}
}

func TestOutOfRangeCostIsRefused(t *testing.T) {
	if _, err := infrastructure.NewPasswordHasher(99); err == nil {
		t.Error("aralık dışı maliyetle özütleyici kuruldu")
	}
	if _, err := infrastructure.NewPasswordHasher(0); err == nil {
		t.Error("sıfır maliyetle özütleyici kuruldu")
	}
}

func TestBrokenHashDoesNotMatch(t *testing.T) {
	// Bozuk özüt ile yanlış şifre AYNI cevaba düşüyor. Ayrılsaydı hangi
	// kaydın özütünün bozuk olduğu bilgisi sızardı.
	h := newHasher(t)

	for _, bozuk := range []string{"", "ozut-degil", "$2a$bozuk"} {
		if h.Compare(bozuk, "gizli-sifre-123") {
			t.Errorf("bozuk özüt eşleşti: %q", bozuk)
		}
	}
}

func TestOverlongInputIsRejectedNotTruncated(t *testing.T) {
	// Domain katmanı 72 bayt sınırını zaten uyguluyor ve istekler oraya
	// uğramadan buraya gelmiyor. Yine de o kontrol bir gün atlanırsa
	// SESSİZ KIRPMA yerine hata dönmeli (ADR-0027 kural 42).
	h := newHasher(t)

	if _, err := h.Hash(strings.Repeat("a", 73)); err == nil {
		t.Error("73 baytlık girdi sessizce kabul edildi")
	}
}

func TestVerificationCodeUsesTheSameHasher(t *testing.T) {
	// Altı haneli kod da düşük entropili bir girdi; aynı yavaş özüt onu da
	// koruyor (ADR-0027 kural 36).
	h := newHasher(t)

	hash, err := h.Hash("483921")
	if err != nil {
		t.Fatalf("kod özütü alınamadı: %v", err)
	}
	if strings.Contains(hash, "483921") {
		t.Errorf("özüt kodu içeriyor: %q", hash)
	}
	if !h.Compare(hash, "483921") {
		t.Error("doğru kod eşleşmedi")
	}
	if h.Compare(hash, "000000") {
		t.Error("yanlış kod eşleşti")
	}
}
