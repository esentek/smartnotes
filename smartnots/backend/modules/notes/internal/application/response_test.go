// ROL:     INBOUND PORT
//          Yanıt tiplerinin dışa ne sızdırdığını doğrular.
// KALIP:   -

package application_test

import (
	"encoding/json"
	"strings"
	"testing"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// TestPathNeverLeavesTheServer, ata zincirinin yanıta hiç girmediğini
// doğrular.
//
// Bu testin işi bir alanın YOKLUĞUNU korumak. Zincir bir saklama detayı;
// yanıta eklenirse istemci ona göre kod yazar ve saklama biçimini
// değiştirmek istemciyi de kırar.
//
// Kontrol serileştirilmiş JSON üzerinde yapılıyor, struct alanları
// üzerinde değil: biri yanıt tipine `Path` alanı eklerse bu test onu
// yakalar.
func TestPathNeverLeavesTheServer(t *testing.T) {
	h := domain.Topic{
		ID:       "mimari-id",
		UserID:   "kullanici-id",
		ParentID: "yazilim-id",
		Name:     "Mimari",
		Path:     []string{"yazilim-id"},
	}

	payload, err := json.Marshal(application.ToTopicResponse(h))
	if err != nil {
		t.Fatalf("yanıt serileştirilemedi: %v", err)
	}

	text := string(payload)
	for _, yasak := range []string{"path", "Path", "userId", "UserID"} {
		if strings.Contains(text, yasak) {
			t.Errorf("yanıtta %q alanı görünüyor: %s", yasak, text)
		}
	}
}

// TestTopicResponseCarriesWhatTheClientNeeds, istemcinin ağacı kurmak
// için ihtiyaç duyduğu üç alanın yanıtta olduğunu doğrular.
func TestTopicResponseCarriesWhatTheClientNeeds(t *testing.T) {
	got := application.ToTopicResponse(domain.Topic{
		ID:       "mimari-id",
		ParentID: "yazilim-id",
		Name:     "Mimari",
	})

	if got.ID != "mimari-id" {
		t.Errorf("kimlik %q", got.ID)
	}
	if got.ParentID != "yazilim-id" {
		t.Errorf("üst başlık %q", got.ParentID)
	}
	if got.Name != "Mimari" {
		t.Errorf("ad %q", got.Name)
	}
}

// TestRootTopicHasEmptyParentInJSON, kök konu başlığının üst başlığınin boş dizge
// olarak göründüğünü doğrular. İstemci bunu "kök" olarak okuyor.
func TestRootTopicHasEmptyParentInJSON(t *testing.T) {
	payload, err := json.Marshal(application.ToTopicResponse(
		domain.Topic{ID: "yazilim-id", Name: "Yazılım"}))
	if err != nil {
		t.Fatalf("yanıt serileştirilemedi: %v", err)
	}

	if !strings.Contains(string(payload), `"parentId":""`) {
		t.Errorf("kök konu başlığının üst başlığı boş dizge değil: %s", payload)
	}
}

// TestEmptyListSerializesAsArrayNotNull, boş listenin JSON'da `[]` olarak
// yazıldığını doğrular.
//
// nil bir dilim `null` olarak yazılır ve istemcinin üzerinde döngü kurması
// hata verir. Hiç konu başlığını olmayan yeni kullanıcı tam olarak bu durumda.
func TestEmptyListSerializesAsArrayNotNull(t *testing.T) {
	payload, err := json.Marshal(application.ToTopicListResponse(nil))
	if err != nil {
		t.Fatalf("yanıt serileştirilemedi: %v", err)
	}

	if strings.Contains(string(payload), "null") {
		t.Errorf("boş liste null olarak yazıldı: %s", payload)
	}
	if !strings.Contains(string(payload), `"topics":[]`) {
		t.Errorf("boş liste [] olarak yazılmadı: %s", payload)
	}
}

// TestListPreservesOrder, listenin geldiği sırayı koruduğunu doğrular.
// Sıralama deponun işi; çevirinin onu bozmaması gerekiyor.
func TestListPreservesOrder(t *testing.T) {
	in := []domain.Topic{
		{ID: "1", Name: "Go"},
		{ID: "2", Name: "Mimari"},
		{ID: "3", Name: "Yazılım"},
	}

	got := application.ToTopicListResponse(in)
	if len(got.Topics) != 3 {
		t.Fatalf("uzunluk %d", len(got.Topics))
	}
	for i := range in {
		if got.Topics[i].ID != in[i].ID {
			t.Errorf("%d. sırada %q, beklenen %q",
				i, got.Topics[i].ID, in[i].ID)
		}
	}
}

// TestStatusResponseCarriesValueAndLabel, statü yanıtının hem saklanan
// değeri hem görünen adı taşıdığını doğrular.
func TestStatusResponseCarriesValueAndLabel(t *testing.T) {
	got := application.ToReadingStatusListResponse(domain.ReadingStatuses())

	if len(got.Statuses) != 4 {
		t.Fatalf("statü sayısı %d, beklenen 4", len(got.Statuses))
	}
	if got.Statuses[0].Value != "to-reread" {
		t.Errorf("ilk statünün değeri %q", got.Statuses[0].Value)
	}
	if got.Statuses[0].Label != "Tekrar Okunacaklar" {
		t.Errorf("ilk statünün adı %q", got.Statuses[0].Label)
	}
}
