// ROL:     DOMAIN
//          Okuma statülerinin sabitliğini doğrular.
// KALIP:   -

package domain_test

import (
	"testing"

	"smartnots/modules/notes/internal/domain"
)

// TestFourStatusesInFixedOrder, dört statünün sabit sırayla döndüğünü
// doğrular. Sıra arayüzde görünüyor; değişirse kullanıcı her yenilemede
// farklı bir liste görür.
func TestFourStatusesInFixedOrder(t *testing.T) {
	got := domain.ReadingStatuses()

	want := []domain.ReadingStatus{
		domain.StatusToReread,
		domain.StatusToRead,
		domain.StatusRead,
		domain.StatusWontRead,
	}

	if len(got) != len(want) {
		t.Fatalf("statü sayısı %d, beklenen %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Value != want[i] {
			t.Errorf("%d. statü %q, beklenen %q", i, got[i].Value, want[i])
		}
	}
}

// TestStoredValuesMatchTheGlossary, saklanan değerlerin sözlükteki yazımla
// birebir aynı olduğunu doğrular.
//
// Bu test bilerek değerleri ELLE yazıyor: sabitleri kullansaydı sabitin
// kendisi değiştiğinde test de onunla birlikte değişir ve hiçbir şey
// yakalamazdı. İlk sürümde bu değerler Türkçeydi; dil kuralı gereği
// değişti ve bir daha dönmemesi gerekiyor.
func TestStoredValuesMatchTheGlossary(t *testing.T) {
	want := map[domain.ReadingStatus]string{
		domain.StatusToReread: "to-reread",
		domain.StatusToRead:   "to-read",
		domain.StatusRead:     "read",
		domain.StatusWontRead: "wont-read",
	}

	for status, text := range want {
		if string(status) != text {
			t.Errorf("statü %q, beklenen %q", string(status), text)
		}
	}
}

// TestEveryStatusHasALabel, her statünün kullanıcıya görünen bir adı
// olduğunu doğrular. Etiket sunucudan geliyor; biri boş kalırsa arayüzde
// adsız bir satır görünür.
func TestEveryStatusHasALabel(t *testing.T) {
	for _, info := range domain.ReadingStatuses() {
		if info.Label == "" {
			t.Errorf("%q statüsünün görünen adı boş", info.Value)
		}
	}
}

// TestReturnedSliceIsACopy, dönen dilimin değiştirilmesinin sonraki
// çağrıları etkilemediğini doğrular.
//
// Paylaşılan bir dilim döndürülseydi bir çağıran onu sıralayıp bütün
// uygulamanın gördüğü sırayı bozabilirdi.
func TestReturnedSliceIsACopy(t *testing.T) {
	first := domain.ReadingStatuses()
	first[0] = domain.ReadingStatusInfo{
		Value: "bozuk", Label: "bozuk",
	}

	second := domain.ReadingStatuses()
	if second[0].Value != domain.StatusToReread {
		t.Errorf("dönen dilim paylaşılıyor: ilk statü %q oldu",
			second[0].Value)
	}
}

// TestOnlyTheFourStatusesAreValid, dört değer dışındakilerin reddedildiğini
// doğrular.
func TestOnlyTheFourStatusesAreValid(t *testing.T) {
	for _, info := range domain.ReadingStatuses() {
		if !domain.IsValidReadingStatus(info.Value) {
			t.Errorf("%q geçerli sayılmadı", info.Value)
		}
	}

	for _, bad := range []domain.ReadingStatus{
		"", "okunacaklar", "to_read", "READ", "arsiv",
	} {
		if domain.IsValidReadingStatus(bad) {
			t.Errorf("%q geçerli sayıldı", bad)
		}
	}
}
