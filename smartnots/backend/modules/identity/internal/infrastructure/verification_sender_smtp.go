// ROL:     DRIVEN ADAPTER
//          application/verification_sender.go'daki VerificationSender
//          outbound port'unun ÜRETİM uyarlaması: kodu gerçek e-posta ile
//          gönderir (ADR-0030, ADR-0037).
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// NET/SMTP YALNIZ BU DOSYADA.
//
// ADR-0037 arka ucun tek bir posta sunucusuna çıkmasına izin veriyor ve o
// sınırın grep'lenebilir bir yerde durması gerekiyor. Bir test bu dosyanın
// tekliğini sınıyor; `net/smtp` başka bir dosyada geçerse kırmızıya düşer.

// smtpZamanAsimi, bağlantı ve gönderim için üst sınır.
//
// SABİT, yapılandırmadan gelmiyor: kurulum başına değişen bir değer değil ve
// ayar listesini uzatmanın karşılığı yok. Sınır OLMAK ZORUNDA — yanıt
// vermeyen bir posta sunucusu, zaman aşımı yoksa isteği süresiz bekletir ve
// kullanıcı boş ekrana bakar.
const smtpTimeout = 10 * time.Second

var (
	// ErrSMTPConnect, posta sunucusuna bağlanılamadı.
	ErrSMTPConnect = errors.New("posta sunucusuna bağlanılamadı")

	// ErrSMTPSend, posta gönderilemedi.
	ErrSMTPSend = errors.New("posta gönderilemedi")

	// ErrSMTPConfig, gönderici eksik ayarla kurulmaya çalışıldı.
	ErrSMTPConfig = errors.New("posta ayarları eksik")
)

// SMTPAyarlari, göndericinin ihtiyaç duyduğu her şey.
//
// HEPSİ YAPILANDIRMADAN gelir. İstekten gelen hiçbir değer buraya girmez;
// ADR-0037'nin "hedefi kullanıcı girdisi belirlemez" sınırı bu yüzden tip
// düzeyinde duruyor — `Send` yalnız alıcıyı ve kodu alıyor, sunucuyu değil.
type SMTPAyarlari struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

// SMTPVerificationSender, doğrulama kodunu gerçek e-posta ile gönderir.
type SMTPVerificationSender struct {
	settings SMTPAyarlari
	addr     string
	auth     smtp.Auth

	// zamanAsimi, bağlantı ve gönderim için üst sınır.
	//
	// Alan olmasının tek sebebi TEST: gerçek sınır on saniye ve onu
	// bekleyen bir test paketin süresini on saniye uzatırdı. Üretimde
	// her zaman `smtpZamanAsimi`.
	timeout time.Duration
}

// NewSMTPVerificationSender, göndericiyi kurar ve BAĞLANTIYI DENER.
//
// Bağlantı burada deneniyor, ilk gönderimde değil. Sebebi şu: alternatifinde
// uygulama açılır, kullanıcı kayıt olur, kod ister ve kod hiç gelmez. Sorun
// sunucudadır ama belirtisi kullanıcıdadır ve kimse sebebini bilmez.
// Açılışta patlamak hatayı onu düzeltebilecek kişinin önüne koyuyor
// (ADR-0016, ADR-0037).
func NewSMTPVerificationSender(a SMTPAyarlari) (*SMTPVerificationSender, error) {
	if strings.TrimSpace(a.Host) == "" ||
		strings.TrimSpace(a.From) == "" ||
		strings.TrimSpace(a.Username) == "" ||
		a.Password == "" {
		return nil, ErrSMTPConfig
	}
	if a.Port <= 0 || a.Port > 65535 {
		return nil, fmt.Errorf("%w: port %d geçersiz", ErrSMTPConfig, a.Port)
	}

	g := &SMTPVerificationSender{
		settings: a,
		addr:     net.JoinHostPort(a.Host, strconv.Itoa(a.Port)),
		auth:     smtp.PlainAuth("", a.Username, a.Password, a.Host),
		timeout:  smtpTimeout,
	}

	if err := g.Dogrula(); err != nil {
		return nil, err
	}
	return g, nil
}

// Dogrula, sunucuya bağlanıp kimlik doğrular ve bağlantıyı kapatır.
//
// Posta GÖNDERMİYOR: açılışta kimseye mesaj gitmemeli.
func (g *SMTPVerificationSender) Dogrula() error {
	istemci, err := g.baglan()
	if err != nil {
		return err
	}
	defer func() { _ = istemci.Close() }()

	return istemci.Quit()
}

// Send, kodu e-posta ile gönderir.
//
// devCode BOŞ dönüyor: kod yalnızca posta kutusuna gidiyor. Yanıtta da
// dönseydi kod ağ üzerinden görünür olurdu ve posta kutusuna erişimi olmayan
// biri de öğrenirdi — doğrulamanın tamamı anlamını yitirirdi (ADR-0037).
func (g *SMTPVerificationSender) Send(
	ctx context.Context, email, code string,
) (effective, devCode string, err error) {
	if err := ctx.Err(); err != nil {
		return "", "", err
	}

	istemci, err := g.baglan()
	if err != nil {
		return "", "", err
	}
	defer func() { _ = istemci.Close() }()

	if err := istemci.Mail(g.settings.From); err != nil {
		return "", "", withoutDetails(ErrSMTPSend, err)
	}
	if err := istemci.Rcpt(email); err != nil {
		return "", "", withoutDetails(ErrSMTPSend, err)
	}

	yazici, err := istemci.Data()
	if err != nil {
		return "", "", withoutDetails(ErrSMTPSend, err)
	}
	if _, err := yazici.Write([]byte(g.message(email, code))); err != nil {
		_ = yazici.Close()
		return "", "", withoutDetails(ErrSMTPSend, err)
	}
	if err := yazici.Close(); err != nil {
		return "", "", withoutDetails(ErrSMTPSend, err)
	}

	_ = istemci.Quit()

	// effective = code: kullanıcının gireceği kod, gönderilenin aynısı.
	return code, "", nil
}

// baglan, sunucuya bağlanır, TLS kurar ve kimlik doğrular.
func (g *SMTPVerificationSender) baglan() (*smtp.Client, error) {
	baglanti, err := net.DialTimeout("tcp", g.addr, g.timeout)
	if err != nil {
		return nil, withoutDetails(ErrSMTPConnect, err)
	}

	// Okuma ve yazmaya da süre sınırı: bağlantı kurulup sonra sessizleşen
	// bir sunucu, yalnız DialTimeout varken isteği süresiz bekletir.
	if err := baglanti.SetDeadline(time.Now().Add(g.timeout)); err != nil {
		_ = baglanti.Close()
		return nil, withoutDetails(ErrSMTPConnect, err)
	}

	istemci, err := smtp.NewClient(baglanti, g.settings.Host)
	if err != nil {
		_ = baglanti.Close()
		return nil, withoutDetails(ErrSMTPConnect, err)
	}

	// STARTTLS ZORUNLU. Şifresiz bağlantıda kimlik bilgisi ve kod düz metin
	// olarak ağdan geçer. Sunucu desteklemiyorsa gönderim yapılmıyor —
	// şifresiz göndermektense hiç göndermemek doğru (ADR-0027).
	if destek, _ := istemci.Extension("STARTTLS"); !destek {
		_ = istemci.Close()
		return nil, fmt.Errorf("%w: sunucu STARTTLS desteklemiyor",
			ErrSMTPConnect)
	}
	if err := istemci.StartTLS(&tls.Config{
		ServerName: g.settings.Host,
		MinVersion: tls.VersionTLS12,
	}); err != nil {
		_ = istemci.Close()
		return nil, withoutDetails(ErrSMTPConnect, err)
	}

	if err := istemci.Auth(g.auth); err != nil {
		_ = istemci.Close()
		return nil, withoutDetails(ErrSMTPConnect, err)
	}
	return istemci, nil
}

// mesaj, gönderilecek postanın tamamı: başlıklar ve gövde.
//
// DÜZ METİN. HTML gövde yazmanın karşılığı yok: mesaj bir koddan ve iki
// cümleden ibaret.
func (g *SMTPVerificationSender) message(email, code string) string {
	var b strings.Builder
	b.WriteString("From: " + g.settings.From + "\r\n")
	b.WriteString("To: " + email + "\r\n")
	b.WriteString("Subject: SmartNots dogrulama kodu\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("\r\n")
	b.WriteString("Doğrulama kodun: " + code + "\r\n\r\n")
	b.WriteString("Kod on dakika geçerli.\r\n\r\n")
	b.WriteString("Bu isteği sen yapmadıysan bu postayı yok sayabilirsin; " +
		"hesabında hiçbir şey değişmedi.\r\n")
	return b.String()
}

// gizle, alttaki hatayı SARMALAMADAN üst hataya çevirir.
//
// `%w` ile sarmalamıyor ve bu bilinçli: `net/smtp` hataları sunucunun
// yanıtını taşıyor ve o yanıt kimlik doğrulama adımında kullanıcı adını
// içerebiliyor. Hata zinciri yukarı çıkarken log'a ve kullanıcıya ulaşıyor,
// yani sır sızma yolu tam burası (ADR-0027 kural 22, ADR-0037).
//
// Hata ayıklamak için kaybedilen ayrıntının karşılığı: sunucu adresi ve
// adımın adı duruyor, sırlar durmuyor.
func withoutDetails(ust, _ error) error {
	return ust
}
