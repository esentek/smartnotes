// ROL:     DRIVEN ADAPTER
//          application/verification_sender.go'daki VerificationSender
//          outbound port'unun GELİŞTİRME uyarlaması: e-posta göndermez,
//          kodu yanıtta döner (ADR-0030).
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"errors"
)

// DevVerificationSender, kodu kullanıcıya YANIT ÜZERİNDEN bildiren gönderici.
//
// Bu uyarlamanın üretime kaçması uygulamayı herkesin herhangi bir adresle
// hesap açabildiği bir şeye çevirir. Engel burada DEĞİL, pkg/config
// doğrulamasında: app.environment üretim değeri taşırken
// auth.verification_mode dev seçilirse uygulama hiç açılmıyor. Engelin orada
// olmasının sebebi, orasının uygulamanın hiç açılmadığı tek nokta olması
// (ADR-0030).
type DevVerificationSender struct {
	// code, yapılandırmadan gelen sabit kod.
	//
	// Koda GÖMÜLÜ DEĞİL. Gömülü olsaydı üretime kaçtığında kimse fark
	// etmeden herkes herhangi bir adresle hesap açabilirdi; yapılandırmadan
	// gelince en azından dosyada görünür oluyor.
	code string
}

// NewDevVerificationSender, geliştirme göndericisini kurar.
func NewDevVerificationSender(code string) (*DevVerificationSender, error) {
	if code == "" {
		return nil, errors.New("geliştirme modunda auth.dev_code zorunlu")
	}
	return &DevVerificationSender{code: code}, nil
}

// Send, e-posta GÖNDERMEZ ve yapılandırmadaki sabit kodu döner.
//
// Çağıranın ürettiği rastgele kod BİLEREK kullanılmıyor: geliştirici her
// seferinde kayıtlara bakmak zorunda kalmasın diye sabit kod dönüyor.
//
// İlk dönüş değeri SAKLANACAK kod. İkisinin aynı olması şart — saklanan özüt
// ile kullanıcıya söylenen kodun aynı şey olduğunun güvencesi bu. Farklı
// olsalardı kullanıcıya "11111 gir" denip rastgele kodun özütü saklanırdı ve
// hiçbir kod kabul edilmezdi.
//
// Akışın geri kalanı üretimdekiyle AYNI yoldan geçiyor: özüt alınıyor, süre
// işliyor, deneme sınırı işliyor. Tek fark kodun değerinin biliniyor olması.
func (s *DevVerificationSender) Send(
	_ context.Context, _, _ string,
) (effective, devCode string, err error) {
	return s.code, s.code, nil
}
