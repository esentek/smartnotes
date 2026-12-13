// ROL:     OUTBOUND PORT
//          Defterin büyüklüğünü dört sayıyla özetleyen sözleşme. Karşılayan
//          taraf infrastructure/desk_summary.go (ADR-0006).
// KALIP:   Repository (PoEAA)

package application

import "context"

// DeskSummary, defterin dört sayısı.
//
// Sayılar SAKLANMIYOR, her istekte hesaplanıyor — not sayılarıyla aynı
// gerekçe (count_notes_handler.go). Belgede tutulan bir sayaç her ekleme,
// silme ve taşımada güncellenmek zorunda kalırdı ve gerçekten kaydığında
// kullanıcıya düzeltecek yol kalmazdı.
type DeskSummary struct {
	// Notes, kullanıcının bütün notları — hangi konu başlığında ve hangi
	// okuma statüsünde oldukları fark etmiyor.
	Notes int

	// Topics, konu başlığı sayısı. Ağaç iç içe; sayı ağacın TAMAMINI
	// kapsıyor, yalnız kökleri değil.
	Topics int

	// Annotations, açıklama sayısı.
	//
	// NOTUN GÖVDESİNDEKİLER VE BÖLÜM SAYFALARINDAKİLER BİRLİKTE sayılıyor
	// (ADR-0036). Yalnız biri sayılsaydı kullanıcı bölümlere yazdığı
	// açıklamaları özette göremez ve hata da almazdı — sessiz kayıp;
	// etiket indeksi ve arama da tam bu yüzden iki koleksiyonu birden
	// tarıyor.
	Annotations int

	// Tags, FARKLI etiket adı sayısı — kullanım sayısı değil.
	//
	// Aynı ad iki açıklamada geçiyorsa bir sayılıyor: ADR-0011 etiketi bir
	// kayıt değil bir AD sayıyor ve kullanıcıya gösterilen şey "defterimde
	// kaç farklı etiket var".
	Tags int
}

// DeskSummaryReader, özeti okur.
//
// NoteRepository'den AYRI, TagIndex ve NoteCounter ile aynı sebeple: yalnız
// OKUYAN ve toplama yapan bir adaptör. Depo arayüzüne eklenseydi notu yazan
// her taklit bu metodu da taşımak zorunda kalırdı.
//
// TEK METOT, dört ayrı sayaç değil: dört sayı tek ekranda birlikte
// gösteriliyor ve dört ayrı port dört ayrı istek demekti.
type DeskSummaryReader interface {
	// Summary, kullanıcının defter özetini döner.
	//
	// Kullanıcı kimliği şart ve tek süzgeç: başka hesabın kayıtları bu
	// sayılara girmemeli (ADR-0012).
	//
	// Hiç kaydı olmayan kullanıcı için DÖRT SIFIR dönüyor, hata değil:
	// yeni hesabın defteri boş ve bu olağan.
	Summary(ctx context.Context, userID string) (DeskSummary, error)
}
