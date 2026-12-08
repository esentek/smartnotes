// ROL:     DRIVEN ADAPTER
//          Testlerin paketin iç durumunu okuyabilmesi için açılan tek
//          pencere. Dosya adı _test.go ile bittiği için ÜRETİM DERLEMESİNE
//          GİRMİYOR — Go'nun bu iş için önerdiği kalıp.
// KALIP:   -

package infrastructure

// LimiterSize, sınırlayıcının bellekte tuttuğu anahtar sayısını döner.
// Temizliğin çalıştığını doğrulayan test bunu kullanıyor.
func LimiterSize(l *RateLimiter) int { return l.size() }
