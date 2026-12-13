// module.go testleri: doğrulama göndericisinin kipe göre
// seçilmesi ve smtp kipinde açılışın bağlantıya bağlı olması.

package identity_test

import (
	"net"
	"strings"
	"testing"
	"time"

	"smartnots/modules/identity"
)

// testJetonAnahtari, modülün açılış doğrulamasını geçmeye yeten anahtar.
//
// Jeton üreticisi göndericiden ÖNCE kuruluyor; anahtar geçersizse testler
// gönderici kontrolüne hiç ulaşamıyor.
const testJetonAnahtari = "bu-bir-test-anahtari-en-az-otuz-iki-bayt-olmali"

// temelSecenekler, göndericiye GELENE KADAR olan doğrulamaları geçen en
// küçük seçenek kümesi.
//
// Jeton üreticisi göndericiden önce kuruluyor; eksik bir jeton ayarı
// testleri gönderici kontrolüne hiç ulaştırmıyor ve test yanlış sebepten
// yeşil ya da kırmızı oluyordu.
func baseOptions() identity.Options {
	return identity.Options{
		JWTSecret:       testJetonAnahtari,
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 360 * time.Hour,
		BcryptCost:      4,
	}
}

// kapaliLiman, hiçbir şeyin dinlemediği bir liman numarası döner.
func closedPort(t *testing.T) int {
	t.Helper()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("liman alınamadı: %v", err)
	}
	liman := l.Addr().(*net.TCPAddr).Port
	_ = l.Close()
	return liman
}

func TestSMTPModeRefusesToStartWhenTheServerIsUnreachable(t *testing.T) {
	// ESKİDEN bu kip "henüz yazılmadı" diye açılmıyordu. Şimdi yazıldı ve
	// açılmama sebebi değişti: posta sunucusuna bağlanılamıyorsa.
	//
	// Sebep aynı kaldı — alternatifi şuydu: uygulama açılır, kullanıcı
	// kayıt olur, kod ister ve kod hiç gelmez. Sorun sunucudadır ama
	// belirtisi kullanıcıdadır (ADR-0037).
	opts := baseOptions()
	opts.VerificationMode = identity.VerificationModeSMTP
	opts.SMTPHost = "127.0.0.1"
	opts.SMTPPort = closedPort(t)
	opts.SMTPUsername = "kullanici"
	opts.SMTPPassword = "gizli-sifre"
	opts.SMTPFrom = "defter@ornek.test"

	_, err := identity.New(opts)
	if err == nil {
		t.Fatal("erişilemeyen posta sunucusuyla modül kuruldu")
	}
	if !strings.Contains(err.Error(), "gönderici") {
		t.Errorf("hata göndericiden söz etmiyor: %v", err)
	}

	// Kimlik bilgisi açılış hatasına sızmamalı: bu hata log'a yazılıyor
	// (ADR-0027 kural 22).
	for _, sir := range []string{"kullanici", "gizli-sifre"} {
		if strings.Contains(err.Error(), sir) {
			t.Errorf("kimlik bilgisi açılış hatasına yazıldı: %v", err)
		}
	}
}

func TestSMTPModeRefusesToStartWithMissingSettings(t *testing.T) {
	opts := baseOptions()
	opts.VerificationMode = identity.VerificationModeSMTP
	// Hiçbir posta ayarı verilmedi.

	_, err := identity.New(opts)
	if err == nil {
		t.Fatal("ayarsız smtp kipiyle modül kuruldu")
	}
}

func TestUnknownVerificationModeRefusesToStart(t *testing.T) {
	opts := baseOptions()
	opts.VerificationMode = "uydurma"

	_, err := identity.New(opts)
	if err == nil {
		t.Fatal("tanınmayan kiple modül kuruldu")
	}
	if !strings.Contains(err.Error(), "uydurma") {
		t.Errorf("hata kipin adını söylemiyor: %v", err)
	}
}

func TestDevModeRefusesToStartWithoutACode(t *testing.T) {
	// dev kipinde kod yapılandırmadan geliyor; yoksa kullanıcıya
	// söylenecek bir şey yok (ADR-0030).
	opts := baseOptions()
	opts.VerificationMode = identity.VerificationModeDev
	opts.DevCode = ""

	_, err := identity.New(opts)
	if err == nil {
		t.Fatal("kodsuz dev kipiyle modül kuruldu")
	}
}
