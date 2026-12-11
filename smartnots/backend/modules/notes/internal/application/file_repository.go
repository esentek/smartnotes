// ROL:     OUTBOUND PORT
//          Resim dosyalarının kaydı ve baytları. İki ayrı port, çünkü
//          iki ayrı saklama yeri var: Mongo ve disk (ADR-0033).
// KALIP:   Repository (PoEAA) + Gateway

package application

import (
	"context"
	"io"
	"time"
)

// StoredFile, bir dosyanın künyesi. Baytlar burada DEĞİL.
type StoredFile struct {
	ID     string
	UserID string
	NoteID string
	Mime   string
	Size   int64

	CreatedAt time.Time
}

// FileRepository, dosya künyelerinin saklandığı yer.
//
// SAHİPLİK HER SORGUDA: hiçbir metot yalnız `id` ile çalışmıyor
// (ADR-0012). Yoksa kimliği tahmin eden biri başkasının resmini
// görürdü.
type FileRepository interface {
	// NewID, yeni bir dosya kimliği üretir.
	//
	// KİMLİK ÜRETİMİ INFRASTRUCTURE'IN İŞİ: domain hiçbir şey import
	// etmiyor ve kimliğin biçimi veritabanının seçimiyle geliyor.
	NewID() string

	// Create, künyeyi kaydeder.
	Create(ctx context.Context, f StoredFile) error

	// FindByID, künyeyi getirir. Bulunamazsa ya da sahibi başkasıysa
	// AYNI hatayı döndürüyor.
	FindByID(ctx context.Context, userID, id string) (StoredFile, error)
}

// FileStore, dosyaların baytlarının yazıldığı yer.
//
// Mongo DEĞİL disk: veritabanını blob deposu olarak kullanmak yedekleme,
// boyut ve bellek davranışını değiştirirdi (ADR-0033).
type FileStore interface {
	// Available, deponun yapılandırılmış olup olmadığı.
	//
	// Yapılandırılmamış kurulumda uygulama AÇILIYOR; resim kullanmayan
	// birinin uygulamasını kullanmadığı bir ayar yüzünden kapatmak
	// yanlış olurdu. Yükleme ucu bunu sorup açık bir hata döndürüyor.
	Available() bool

	// Write, baytları yazar ve yazılan bayt sayısını döndürür.
	//
	// YOL BURADA ÜRETİLİYOR ve kullanıcının yazdığı hiçbir dize ona
	// girmiyor: `<kök>/<userID>/<fileID><uzantı>`. Not başlığı klasör
	// adı olsaydı yol aşımının klasik kapısı açılırdı (ADR-0033).
	Write(ctx context.Context, userID, fileID, uzanti string, r io.Reader) (int64, error)

	// Open, baytları okumak için açar. Kapatmak ÇAĞIRANIN işi.
	Open(ctx context.Context, userID, fileID, uzanti string) (io.ReadCloser, error)

	// Remove, dosyayı siler. Künye kaydı yazılamadığında çağrılıyor;
	// başarısız olursa diskte öksüz bir dosya kalıyor ve bu kabul
	// edilmiş bir bedel (ADR-0033).
	Remove(ctx context.Context, userID, fileID, uzanti string) error
}
