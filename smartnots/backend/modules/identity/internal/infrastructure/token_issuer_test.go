// ROL:     DRIVEN ADAPTER
//          infrastructure/token_issuer.go testleri.
// KALIP:   -

package infrastructure_test

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/infrastructure"
)

const testSecret = "test-imza-anahtari-sadece-testlerde-kullanilir"

var testNow = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

func newIssuer(t *testing.T) *infrastructure.TokenIssuer {
	t.Helper()
	i, err := infrastructure.NewTokenIssuer(testSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("üretici kurulamadı: %v", err)
	}
	return i
}

func TestIssuedTokenVerifiesBackToTheSameUser(t *testing.T) {
	i := newIssuer(t)

	// SON KULLANMA HESABI sabit bir anla sınanıyor: "15 dakika ekle"
	// doğruluğunun takvime bağlı olmaması gerekiyor.
	_, expiresAt, err := i.Issue("kullanici-1", testNow)
	if err != nil {
		t.Fatalf("jeton üretilemedi: %v", err)
	}
	if !expiresAt.Equal(testNow.Add(15 * time.Minute)) {
		t.Errorf("son kullanma anı %v, beklenen %v",
			expiresAt, testNow.Add(15*time.Minute))
	}

	// DOĞRULAMA ise gerçek saatle üretilmiş jetonla yapılıyor.
	//
	// `Verify` kendi saatini okuyor ve ona zaman enjekte edilemiyor.
	// Sabit `testNow` ile üretilen jeton o günün ertesinde süresi dolmuş
	// sayılıyor ve test takvim ilerledikçe kendiliğinden kırmızıya
	// dönüyordu. Geçerli bir jeton isteyen her test gerçek saati
	// kullanmak zorunda.
	token, _, err := i.Issue("kullanici-1", time.Now())
	if err != nil {
		t.Fatalf("jeton üretilemedi: %v", err)
	}

	userID, err := i.Verify(token)
	if err != nil {
		t.Fatalf("jeton doğrulanamadı: %v", err)
	}
	if userID != "kullanici-1" {
		t.Errorf("jeton %q taşıyor, beklenen kullanici-1", userID)
	}
}

func TestTokenCarriesNoPersonalData(t *testing.T) {
	// JWT ŞİFRELENMİŞ DEĞİL, yalnız imzalı: içeriğini jetonu eline geçiren
	// herkes okur. Bu yüzden e-posta ve kullanıcı ismi içine yazılmıyor
	// (ADR-0027 kural 32).
	i := newIssuer(t)

	token, _, err := i.Issue("kullanici-1", testNow)
	if err != nil {
		t.Fatalf("jeton üretilemedi: %v", err)
	}

	// Jetonun orta parçası (payload) base64; imzaya gerek olmadan okunuyor.
	parçalar := strings.Split(token, ".")
	if len(parçalar) != 3 {
		t.Fatalf("jeton üç parçalı değil: %d", len(parçalar))
	}
	raw, err := base64.RawURLEncoding.DecodeString(parçalar[1])
	if err != nil {
		t.Fatalf("yük çözülemedi: %v", err)
	}
	yük := string(raw)

	for _, yasak := range []string{"@", "example.com", "Ömer", "displayName", "email"} {
		if strings.Contains(yük, yasak) {
			t.Errorf("jeton %q içeriyor: %s", yasak, yük)
		}
	}
	if !strings.Contains(yük, "kullanici-1") {
		t.Errorf("jeton kullanıcı kimliğini taşımıyor: %s", yük)
	}
}

func TestExpiredTokenIsReportedSeparately(t *testing.T) {
	// Süresi geçmiş jeton ile geçersiz jeton AYRI: istemci yalnız
	// birincisinde yenileme deniyor. İkisi karışsaydı bozuk bir jeton
	// sonsuz yenileme denemesi doğururdu (design → karar 13).
	i, err := infrastructure.NewTokenIssuer(testSecret, time.Minute)
	if err != nil {
		t.Fatalf("üretici kurulamadı: %v", err)
	}

	// Geçmişte üretilmiş, ömrü çoktan dolmuş jeton.
	token, _, err := i.Issue("kullanici-1", time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("jeton üretilemedi: %v", err)
	}

	_, err = i.Verify(token)
	if !errors.Is(err, application.ErrTokenExpired) {
		t.Errorf("süresi geçmiş jeton için %v döndü, beklenen ErrTokenExpired", err)
	}
}

func TestUnexpectedAlgorithmIsRejected(t *testing.T) {
	// Algoritma jetonun KENDİ BAŞLIĞINDAN okunmuyor. Okunsaydı saldırgan
	// alg: none yazarak imzayı tamamen atlayabilirdi — JWT'nin en bilinen
	// açığı (ADR-0027 kural 31).
	i := newIssuer(t)

	// 1. "none" algoritması: imzasız jeton.
	imzasiz := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Subject:   "saldirgan",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	raw, err := imzasiz.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("imzasız jeton üretilemedi: %v", err)
	}
	if _, err := i.Verify(raw); !errors.Is(err, application.ErrTokenInvalid) {
		t.Errorf("imzasız jeton kabul edildi: %v", err)
	}

	// 2. Beklenenden farklı HMAC algoritması (HS512).
	hs512 := jwt.NewWithClaims(jwt.SigningMethodHS512, jwt.RegisteredClaims{
		Subject:   "saldirgan",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	raw, err = hs512.SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("HS512 jetonu üretilemedi: %v", err)
	}
	if _, err := i.Verify(raw); !errors.Is(err, application.ErrTokenInvalid) {
		t.Errorf("HS512 jetonu kabul edildi: %v", err)
	}
}

func TestTokenSignedWithAnotherKeyIsRejected(t *testing.T) {
	i := newIssuer(t)

	baskasi, err := infrastructure.NewTokenIssuer(
		"baska-bir-imza-anahtari-32-bayttan-uzun", 15*time.Minute)
	if err != nil {
		t.Fatalf("ikinci üretici kurulamadı: %v", err)
	}

	token, _, err := baskasi.Issue("saldirgan", testNow)
	if err != nil {
		t.Fatalf("jeton üretilemedi: %v", err)
	}
	if _, err := i.Verify(token); !errors.Is(err, application.ErrTokenInvalid) {
		t.Errorf("başka anahtarla imzalanmış jeton kabul edildi: %v", err)
	}
}

func TestTamperedTokenIsRejected(t *testing.T) {
	i := newIssuer(t)

	token, _, err := i.Issue("kullanici-1", testNow)
	if err != nil {
		t.Fatalf("jeton üretilemedi: %v", err)
	}

	parçalar := strings.Split(token, ".")
	if len(parçalar) != 3 {
		t.Fatalf("jeton üç parçalı değil: %d", len(parçalar))
	}

	// Yükü BAŞKA bir kullanıcıyla değiştiriyoruz, imzaya dokunmuyoruz.
	// Saldırganın yapacağı şey tam olarak bu: jetonu açıp içindeki kimliği
	// değiştirmek. İmza bunu yakalamalı.
	sahteYük := base64.RawURLEncoding.EncodeToString([]byte(
		`{"sub":"saldirgan","exp":99999999999}`))
	bozuk := parçalar[0] + "." + sahteYük + "." + parçalar[2]

	if _, err := i.Verify(bozuk); !errors.Is(err, application.ErrTokenInvalid) {
		t.Errorf("yükü değiştirilmiş jeton kabul edildi: %v", err)
	}

	// İmzanın kendisi bozulduğunda da reddedilmeli.
	bozukImza := parçalar[0] + "." + parçalar[1] + ".AAAAAAAAAAAAAAAAAAAAAAAAAAA"
	if _, err := i.Verify(bozukImza); !errors.Is(err, application.ErrTokenInvalid) {
		t.Errorf("imzası bozulmuş jeton kabul edildi: %v", err)
	}
}

func TestGarbageTokenIsRejected(t *testing.T) {
	i := newIssuer(t)

	for _, s := range []string{"", "jeton-degil", "a.b.c", "..."} {
		if _, err := i.Verify(s); !errors.Is(err, application.ErrTokenInvalid) {
			t.Errorf("çöp jeton kabul edildi %q: %v", s, err)
		}
	}
}

func TestTokenWithoutExpiryIsRejected(t *testing.T) {
	// Son kullanma taşımayan jeton sonsuza kadar geçerli olurdu.
	i := newIssuer(t)

	omursuz := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject: "kullanici-1",
	})
	raw, err := omursuz.SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("jeton üretilemedi: %v", err)
	}
	if _, err := i.Verify(raw); !errors.Is(err, application.ErrTokenInvalid) {
		t.Errorf("son kullanma taşımayan jeton kabul edildi: %v", err)
	}
}

func TestShortSecretIsRefused(t *testing.T) {
	// pkg/config bunu zaten yakalıyor; burada ikinci savunma hattı
	// (ADR-0027 kural 33).
	if _, err := infrastructure.NewTokenIssuer("kisa", time.Minute); err == nil {
		t.Error("kısa anahtarla üretici kuruldu")
	}
	if _, err := infrastructure.NewTokenIssuer(testSecret, 0); err == nil {
		t.Error("sıfır ömürle üretici kuruldu")
	}
}

func TestSecretIsNotLeakedIntoError(t *testing.T) {
	const gizli = "cok-gizli-anahtar"
	_, err := infrastructure.NewTokenIssuer(gizli, time.Minute)
	if err == nil {
		t.Fatal("hata beklenirken nil döndü")
	}
	if strings.Contains(err.Error(), gizli) {
		t.Error("imza anahtarı hata mesajına yazıldı (ADR-0027 kural 22)")
	}
}

func TestTwoTokensForTheSameUserDiffer(t *testing.T) {
	// jti farklı olduğu için iki jeton ayırt edilebiliyor.
	i := newIssuer(t)

	a, _, err := i.Issue("kullanici-1", testNow)
	if err != nil {
		t.Fatalf("birinci jeton: %v", err)
	}
	b, _, err := i.Issue("kullanici-1", testNow.Add(time.Second))
	if err != nil {
		t.Fatalf("ikinci jeton: %v", err)
	}
	if a == b {
		t.Error("aynı kullanıcı için üretilen iki jeton özdeş")
	}
}
