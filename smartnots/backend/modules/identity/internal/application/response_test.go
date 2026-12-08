// ROL:     INBOUND PORT
//          application/response.go testleri.
// KALIP:   -

package application_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"smartnots/modules/identity/internal/application"
)

func TestSessionResponseNeverSerializesTokens(t *testing.T) {
	// Jenerik Serve yanıtı OLDUĞU GİBİ serileştiriyor. `json:"-"` etiketi
	// olmasaydı jeton gövdeye düşerdi ve JavaScript onu okuyabilir hâle
	// gelirdi — HttpOnly çerezin bütün kazancı kaybolurdu
	// (ADR-0027 kural 30).
	resp := application.SessionResponse{
		AccessToken:      "ERISIM-JETONU-GOVDEDE-GORUNMEMELI",
		AccessExpiresAt:  time.Now().Add(time.Minute),
		RefreshToken:     "YENILEME-JETONU-GOVDEDE-GORUNMEMELI",
		RefreshExpiresAt: time.Now().Add(time.Hour),
		User: application.UserResponse{
			ID: "1", Email: "omer@example.com", DisplayName: "Ömer",
		},
	}

	raw, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("serileştirilemedi: %v", err)
	}
	gövde := string(raw)

	for _, yasak := range []string{
		"ERISIM-JETONU-GOVDEDE-GORUNMEMELI",
		"YENILEME-JETONU-GOVDEDE-GORUNMEMELI",
		"accessToken", "AccessToken",
		"refreshToken", "RefreshToken",
		"expiresAt", "ExpiresAt",
	} {
		if strings.Contains(gövde, yasak) {
			t.Errorf("yanıt gövdesi %q içeriyor: %s", yasak, gövde)
		}
	}

	// Kullanıcı bilgisi ise gövdede OLMALI: istemci kim olduğunu buradan
	// öğreniyor.
	if !strings.Contains(gövde, "omer@example.com") {
		t.Errorf("kullanıcı bilgisi gövdede yok: %s", gövde)
	}
}

func TestUserResponseCarriesNoPasswordHash(t *testing.T) {
	// UserResponse'ta özüt alanı YOK. Olsaydı kaba kuvvet saldırısı
	// çevrimdışı yapılabilir hâle gelirdi (ADR-0027 kural 8).
	raw, err := json.Marshal(application.UserResponse{
		ID: "1", Email: "omer@example.com", DisplayName: "Ömer",
	})
	if err != nil {
		t.Fatalf("serileştirilemedi: %v", err)
	}

	var alanlar map[string]any
	if err := json.Unmarshal(raw, &alanlar); err != nil {
		t.Fatalf("çözümlenemedi: %v", err)
	}

	for _, yasak := range []string{"password", "passwordHash", "hash"} {
		if _, ok := alanlar[yasak]; ok {
			t.Errorf("yanıtta %q alanı var", yasak)
		}
	}
	if len(alanlar) != 3 {
		t.Errorf("beklenmeyen alan sayısı %d: %v", len(alanlar), alanlar)
	}
}

func TestVerificationResponseOmitsDevCodeWhenEmpty(t *testing.T) {
	// Üretimde devCode boş kalıyor ve `omitempty` sayesinde alan yanıta HİÇ
	// girmiyor. İstemci alanın varlığına bakarak uyarıyı gösteriyor
	// (ADR-0030).
	raw, err := json.Marshal(application.VerificationResponse{})
	if err != nil {
		t.Fatalf("serileştirilemedi: %v", err)
	}
	if strings.Contains(string(raw), "devCode") {
		t.Errorf("boş devCode yanıta girdi: %s", raw)
	}

	raw, err = json.Marshal(application.VerificationResponse{DevCode: "11111"})
	if err != nil {
		t.Fatalf("serileştirilemedi: %v", err)
	}
	if !strings.Contains(string(raw), "11111") {
		t.Errorf("dev modda kod yanıta girmedi: %s", raw)
	}
}
