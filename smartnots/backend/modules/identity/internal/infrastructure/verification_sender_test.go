// infrastructure/verification_sender_dev.go ve
// verification_sender_smtp.go testleri.

package infrastructure_test

import (
	"bufio"
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"smartnots/modules/identity/internal/infrastructure"
)

func TestDevSenderReturnsTheConfiguredCode(t *testing.T) {
	s, err := infrastructure.NewDevVerificationSender("11111")
	if err != nil {
		t.Fatalf("gönderici kurulamadı: %v", err)
	}

	// Çağıranın ürettiği rastgele kod yerine sabit kod dönüyor.
	effective, devCode, err := s.Send(
		context.Background(), "omer@example.com", "483921")
	if err != nil {
		t.Fatalf("gönderim başarısız: %v", err)
	}

	// İKİ DEĞER AYNI OLMALI: saklanan özüt kullanıcıya söylenen kodun özütü
	// olmak zorunda. Farklı olsalardı kullanıcıya "11111 gir" denip rastgele
	// kodun özütü saklanırdı ve hiçbir kod kabul edilmezdi.
	if effective != "11111" {
		t.Errorf("saklanacak kod %q, beklenen 11111", effective)
	}
	if devCode != "11111" {
		t.Errorf("bildirilen kod %q, beklenen 11111", devCode)
	}
	if effective != devCode {
		t.Error("saklanan kod ile bildirilen kod ayrıştı")
	}
}

func TestDevSenderWithoutCodeIsRefused(t *testing.T) {
	// Kod koda GÖMÜLÜ DEĞİL, yapılandırmadan geliyor; eksikse gönderici
	// kurulmuyor ve uygulama açılmıyor (ADR-0030).
	if _, err := infrastructure.NewDevVerificationSender(""); err == nil {
		t.Error("kodsuz geliştirme göndericisi kuruldu")
	}
}

func TestSMTPSenderRefusesIncompleteSettings(t *testing.T) {
	// Eksik ayar AÇILIŞTA patlıyor, ilk kullanıcı kod isterken değil
	// (ADR-0037).
	exact := infrastructure.SMTPSettings{
		Host: "127.0.0.1", Port: 25, Username: "u", Password: "p",
		From: "a@b.test",
	}

	for name, corrupt := range map[string]func(*infrastructure.SMTPSettings){
		"host yok":      func(a *infrastructure.SMTPSettings) { a.Host = "" },
		"from yok":      func(a *infrastructure.SMTPSettings) { a.From = "" },
		"kullanici yok": func(a *infrastructure.SMTPSettings) { a.Username = "" },
		"sifre yok":     func(a *infrastructure.SMTPSettings) { a.Password = "" },
		"port sifir":    func(a *infrastructure.SMTPSettings) { a.Port = 0 },
		"port buyuk":    func(a *infrastructure.SMTPSettings) { a.Port = 70000 },
	} {
		settings := exact
		corrupt(&settings)

		g, err := infrastructure.NewSMTPVerificationSender(settings)
		if err == nil {
			t.Errorf("%s: gönderici kuruldu", name)
		}
		if !errors.Is(err, infrastructure.ErrSMTPConfig) {
			t.Errorf("%s: beklenmeyen hata: %v", name, err)
		}
		if g != nil {
			t.Errorf("%s: hata dönerken gönderici de döndü", name)
		}
	}
}

func TestSMTPSenderRefusesWhenServerIsUnreachable(t *testing.T) {
	// Bağlantı yapıcıda deneniyor: kurulamıyorsa uygulama açılmıyor.
	// Alternatifi şuydu — uygulama açılır, kullanıcı kod ister, kod hiç
	// gelmez ve kimse sebebini bilmez (ADR-0037).
	port := closedPort(t)

	g, err := infrastructure.NewSMTPVerificationSender(
		infrastructure.SMTPSettings{
			Host: "127.0.0.1", Port: port,
			Username: "kullanici", Password: "gizli-sifre",
			From: "a@b.test",
		})
	if err == nil {
		t.Fatal("erişilemeyen sunucuyla gönderici kuruldu")
	}
	if !errors.Is(err, infrastructure.ErrSMTPConnect) {
		t.Errorf("beklenmeyen hata: %v", err)
	}
	if g != nil {
		t.Error("hata dönerken gönderici de döndü")
	}
}

func TestSMTPErrorDoesNotLeakCredentials(t *testing.T) {
	// Kimlik bilgisi sızarsa gönderim hakkı başkasının eline geçer
	// (ADR-0027 kural 22). `net/smtp` hataları sunucunun yanıtını taşıyor
	// ve o yanıt kullanıcı adını içerebiliyor — bu yüzden sarmalanmıyor.
	port := closedPort(t)

	_, err := infrastructure.NewSMTPVerificationSender(
		infrastructure.SMTPSettings{
			Host: "127.0.0.1", Port: port,
			Username: "gizli-kullanici", Password: "cok-gizli-sifre",
			From: "a@b.test",
		})
	if err == nil {
		t.Fatal("hata beklenmişti")
	}
	for _, secret := range []string{"gizli-kullanici", "cok-gizli-sifre"} {
		if strings.Contains(err.Error(), secret) {
			t.Errorf("kimlik bilgisi hataya yazıldı: %v", err)
		}
	}
}

func TestSMTPSenderRefusesServerWithoutSTARTTLS(t *testing.T) {
	// Şifresiz bağlantıda kimlik bilgisi ve kod düz metin olarak ağdan
	// geçer. Şifresiz göndermektense hiç göndermemek doğru (ADR-0027).
	addr := fakeServer(t, false)
	host, portText, _ := net.SplitHostPort(addr)
	port, _ := strconv.Atoi(portText)

	_, err := infrastructure.NewSMTPVerificationSender(
		infrastructure.SMTPSettings{
			Host: host, Port: port,
			Username: "u", Password: "p", From: "a@b.test",
		})
	if err == nil {
		t.Fatal("STARTTLS desteklemeyen sunucuya bağlanıldı")
	}
	if !strings.Contains(err.Error(), "STARTTLS") {
		t.Errorf("hata STARTTLS'ten söz etmiyor: %v", err)
	}
}

func TestSMTPMessageCarriesTheCode(t *testing.T) {
	g := infrastructure.NewSMTPSenderWithoutDialing(
		infrastructure.SMTPSettings{From: "defter@ornek.test"})

	message := infrastructure.SMTPMessage(g, "kisi@ornek.test", "483920")

	for _, wanted := range []string{
		"From: defter@ornek.test",
		"To: kisi@ornek.test",
		"charset=UTF-8",
		"483920",
		"on dakika",
	} {
		if !strings.Contains(message, wanted) {
			t.Errorf("mesajda yok: %q", wanted)
		}
	}

	// Başlıklar ile gövdeyi ayıran BOŞ SATIR olmazsa posta sunucusu
	// gövdeyi başlık sanıyor ve mesaj bozuk gidiyor.
	if !strings.Contains(message, "\r\n\r\n") {
		t.Error("başlık ile gövde arasında boş satır yok")
	}
}

func TestSMTPGivesUpOnASilentServer(t *testing.T) {
	// Bağlantı kurulup sonra SESSİZLEŞEN sunucu, en sinsi durum:
	// `DialTimeout` başarılı dönüyor ve sınır yoksa istek süresiz
	// bekliyor — kullanıcı boş ekrana bakıyor.
	//
	// Sunucu selam bile vermiyor; istemci 220 bekliyor ve okuma
	// süresine takılıyor.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("dinleyici açılamadı: %v", err)
	}
	t.Cleanup(func() { _ = l.Close() })

	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			// Kabul ediyor, hiçbir şey yazmıyor, kapatmıyor.
			t.Cleanup(func() { _ = c.Close() })
		}
	}()

	host, portText, _ := net.SplitHostPort(l.Addr().String())
	port, _ := strconv.Atoi(portText)

	g := infrastructure.NewSMTPSenderWithoutDialing(
		infrastructure.SMTPSettings{
			Host: host, Port: port,
			Username: "u", Password: "p", From: "a@b.test",
		})
	infrastructure.SetSMTPTimeout(g, 200*time.Millisecond)

	started := time.Now()
	err = g.Verify()
	elapsed := time.Since(started)

	if err == nil {
		t.Fatal("sessiz sunucuda hata beklenmişti")
	}
	if elapsed > 3*time.Second {
		t.Errorf("zaman aşımı işlemedi: %v bekledi", elapsed)
	}
}

func TestSMTPSenderNeverReturnsTheCodeInTheResponse(t *testing.T) {
	// devCode BOŞ dönmek ZORUNDA. Dönseydi kod ağ üzerinden görünür
	// olurdu ve posta kutusuna erişimi olmayan biri de öğrenirdi —
	// doğrulamanın tamamı anlamını yitirirdi (ADR-0037).
	//
	// Gönderim yolu TLS gerektirdiği için burada ulaşılamayan bir sunucu
	// kullanılıyor: önemli olan BAŞARILI yolda bile devCode'un
	// doldurulmaması ve bunun tek kaynağı `Send`'in son satırı.
	g := infrastructure.NewSMTPSenderWithoutDialing(
		infrastructure.SMTPSettings{
			Host: "127.0.0.1", Port: closedPort(t),
			Username: "u", Password: "p", From: "a@b.test",
		})

	_, devCode, err := g.Send(context.Background(), "kisi@ornek.test", "483920")
	if err == nil {
		t.Fatal("erişilemeyen sunucuda hata beklenmişti")
	}
	if devCode != "" {
		t.Errorf("kod yanıtta döndü: %q", devCode)
	}
}

// closedPort, hiçbir şeyin dinlemediği bir liman numarası döner.
func closedPort(t *testing.T) int {
	t.Helper()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("liman alınamadı: %v", err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	_ = l.Close()
	return port
}

// fakeServer, en küçük SMTP sunucusu: selamlıyor, yeteneklerini sayıyor.
//
// TLS KURMUYOR. Amacı yalnız "STARTTLS yoksa ne oluyor" sorusunu
// cevaplamak; gerçek gönderim yolu TLS gerektiriyor ve o 8.4'te gerçek
// Gmail hesabıyla sınanıyor.
func fakeServer(t *testing.T, starttls bool) string {
	t.Helper()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("sahte sunucu açılamadı: %v", err)
	}
	t.Cleanup(func() { _ = l.Close() })

	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer func() { _ = c.Close() }()
				_, _ = c.Write([]byte("220 sahte SMTP\r\n"))

				reader := bufio.NewReader(c)
				for {
					line, err := reader.ReadString('\n')
					if err != nil {
						return
					}
					switch {
					case strings.HasPrefix(line, "EHLO"),
						strings.HasPrefix(line, "HELO"):
						if starttls {
							_, _ = c.Write([]byte("250-sahte\r\n250 STARTTLS\r\n"))
						} else {
							_, _ = c.Write([]byte("250 sahte\r\n"))
						}
					case strings.HasPrefix(line, "QUIT"):
						_, _ = c.Write([]byte("221 hosca kal\r\n"))
						return
					default:
						_, _ = c.Write([]byte("250 tamam\r\n"))
					}
				}
			}()
		}
	}()

	return l.Addr().String()
}
