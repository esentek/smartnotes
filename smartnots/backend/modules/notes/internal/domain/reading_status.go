// ROL:     DOMAIN
//          Okuma statüleri. Dört ad sabit ve kullanıcı bu listeyi
//          değiştiremez; bu yüzden değerler kodda duruyor, veritabanında
//          bir "statüler" koleksiyonu yok.
// KALIP:   -

package domain

// ReadingStatus, bir notun okuma statüsü.
//
// Tip string'in kendisi DEĞİL, ondan türetilmiş ayrı bir tip: böylece
// gelişigüzel bir dizge statü yerine geçemiyor ve derleyici karışıklığı
// yakalıyor.
type ReadingStatus string

// Dört statü. Saklanan değerler İngilizce ve kısa çizgili; ilk sürümde
// Türkçe saklanıyordu ve dil kuralı gereği değişti (03-sozluk).
const (
	StatusToReread ReadingStatus = "to-reread"
	StatusToRead   ReadingStatus = "to-read"
	StatusRead     ReadingStatus = "read"
	StatusWontRead ReadingStatus = "wont-read"
)

// ReadingStatusInfo, bir statünün saklanan değeri ve kullanıcıya görünen adı.
//
// Görünen ad sunucudan geliyor, istemcide sabit yazılmıyor: iki yerde
// yazılsaydı iki doğruluk kaynağı olurdu ve biri değişince diğeri bozulurdu
// (design → karar 7).
type ReadingStatusInfo struct {
	Value ReadingStatus
	Label string
}

// readingStatuses, statülerin SABİT sırası.
//
// Sıra kullanıcının zihnindeki akışı izliyor: önce tekrar okunacaklar, sonra
// okunacaklar, sonra okunanlar, en sonda okunmayacaklar. Alfabetik ya da
// rastgele bir sıra arayüzde her yenilemede farklı görünebilirdi.
//
// Dizi değişkende değil fonksiyonda dönüyor (aşağıda): paket düzeyinde bir
// dilim dışa açılsa çağıran taraf onu yerinde değiştirebilirdi.
var readingStatuses = []ReadingStatusInfo{
	{Value: StatusToReread, Label: "Tekrar Okunacaklar"},
	{Value: StatusToRead, Label: "Okunacaklar"},
	{Value: StatusRead, Label: "Okunanlar"},
	{Value: StatusWontRead, Label: "Okunmayacaklar"},
}

// ReadingStatuses, dört statüyü sabit sırayla döner.
//
// Her çağrıda KOPYA dönüyor. Aynı dilim paylaşılsaydı bir çağıran onu
// sıralayıp ya da bir elemanını değiştirip bütün uygulamanın gördüğü listeyi
// bozabilirdi.
func ReadingStatuses() []ReadingStatusInfo {
	out := make([]ReadingStatusInfo, len(readingStatuses))
	copy(out, readingStatuses)
	return out
}

// IsValidReadingStatus, verilen değerin dört statüden biri olduğunu söyler.
//
// Not fazı bunu kullanacak: istemciden gelen bir statü değeri doğrulanmadan
// kaydedilmemeli.
func IsValidReadingStatus(s ReadingStatus) bool {
	for _, info := range readingStatuses {
		if info.Value == s {
			return true
		}
	}
	return false
}
