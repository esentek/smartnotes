// ROL:     OUTBOUND PORT
//          Konu başlığı kayıtlarının saklanma sözleşmesi. Karşılayan taraf
//          infrastructure/topic_repository.go (ADR-0006).
// KALIP:   Repository (PoEAA)

package application

import (
	"context"

	"smartnots/modules/notes/internal/domain"
)

// TopicRepository, konu başlığı kayıtlarının saklanması.
//
// HER metot kullanıcı kimliği alıyor ve bu bir tercih değil kural: hiçbir
// sorgu yalnız kayıt kimliğiyle çalışmaz (ADR-0012). Kimliği parametre
// olarak taşımak, unutulduğunda derleme hatası veriyor — bir filtreyi
// atlamak ise sessizce başka hesabın verisini döndürürdü.
type TopicRepository interface {
	// Create, yeni konu başlığı yazar ve atanan kimliği döner.
	//
	// Aynı üst başlık altında aynı ad ikinci kez gelirse ErrNameTaken döner.
	// Bu kontrol veritabanının tekil index'ine bırakılıyor, önce "var mı"
	// diye sorup sonra yazmaya DEĞİL: iki istek aynı anda gelirse o kontrol
	// ikisini de geçirir ve iki kayıt oluşur (design → karar 5).
	Create(ctx context.Context, h domain.Topic) (id string, err error)

	// FindByID, konu başlığını kimliğiyle arar.
	//
	// Kayıt yoksa ya da sahibi bu kullanıcı değilse ErrTopicNotFound
	// döner. İki durum AYIRT EDİLMİYOR: "var ama senin değil" demek
	// kaydın varlığını sızdırır (ADR-0012).
	FindByID(ctx context.Context, userID, id string) (domain.Topic, error)

	// ListByUser, kullanıcının bütün konu başlıklarını döner.
	//
	// Ağacın tamamı tek sorguda geliyor; istemci ağacı bu düz listeden
	// kuruyor (design → karar 9). Hiç konu başlığı yoksa boş dilim döner, hata
	// değil.
	ListByUser(ctx context.Context, userID string) ([]domain.Topic, error)

	// Subtree, verilen konu başlığını VE bütün torunlarını döner.
	//
	// Sonuç konu başlığının kendisini de içeriyor. Kayıt yoksa ya da sahibi bu
	// kullanıcı değilse ErrTopicNotFound döner.
	Subtree(ctx context.Context, userID, id string) ([]domain.Topic, error)

	// Rename, konu başlığının adını değiştirir.
	//
	// Yalnız adı değiştiriyor: üst başlık ve ata zinciri olduğu gibi kalıyor.
	// Yeni ad aynı üst altında zaten varsa ErrNameTaken döner.
	Rename(ctx context.Context, userID, id, name string) error

	// Move, konu başlığını yeni üst başlığın altına taşır.
	//
	// moved, taşınan konu başlığının TAŞIMADAN ÖNCEKİ hâli — eski ata zinciriyle.
	// newParentID boşsa konu başlığı köke taşınıyor. newPath, taşınan konu başlığının yeni
	// ata zinciri.
	//
	// Tek çağrı hem taşınan konu başlığını hem BÜTÜN alt ağacını güncelliyor:
	// torunların ata zincirleri de taşınanın yeni yerine göre yeniden
	// yazılıyor. Bölünmüş bir güncelleme yarı yolda kalabilir ve
	// transaction yok (ADR-0010, design → karar 3).
	Move(
		ctx context.Context,
		userID string,
		moved domain.Topic,
		newParentID string,
		newPath []string,
	) error

	// Delete, konu başlığını siler.
	//
	// Doluluk kontrolü BURADA DEĞİL, use case'te: silme koşulu iki ayrı
	// kaynağa bakıyor (alt başlıklar ve notlar) ve ikincisi başka bir port.
	Delete(ctx context.Context, userID, id string) error

	// CountChildren, konu başlığının DOĞRUDAN alt başlıklarının sayısını döner.
	//
	// Bütün alt ağaç değil, bir seviye: silme koşulu "altında bir şey var
	// mı" sorusuna cevap arıyor ve bunun için en yakın seviye yeterli.
	CountChildren(ctx context.Context, userID, parentID string) (int, error)
}
