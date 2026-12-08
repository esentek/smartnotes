// ROL:     OUTBOUND PORT
//          Bir konu başlığının altındaki not sayısını soran sözleşme. Karşılayan
//          taraf infrastructure/note_counter.go (ADR-0006).
// KALIP:   Repository (PoEAA)

package application

import "context"

// NoteCounter, bir konu başlığının altında kaç not olduğunu söyler.
//
// NEDEN AYRI BİR PORT:
//
// Konu başlığı silme koşulu iki kaynağa bakıyor — alt başlıklar ve notlar. Alt
// konu başlıkları TopicRepository'nin işi, notlar değil. Not bu fazda henüz
// yazılmadı; `notes` koleksiyonu da yok.
//
// Bunu TopicRepository'ye bir metot olarak eklemek, konu başlığı deposunu
// olmayan bir koleksiyona bağlardı. Ayrı port olunca not fazı geldiğinde
// gerçek not deposu bu arayüzü karşılıyor ve konu başlığı tarafında tek satır
// değişmiyor.
//
// Bu fazdaki uyarlaması olmayan koleksiyona sorgu atıyor ve sıfır dönüyor —
// MongoDB şemasız olduğu için bu hata değil (design → karar 8).
type NoteCounter interface {
	// CountByTopic, konu başlığının altındaki not sayısını döner.
	//
	// Kullanıcı kimliği şart: başka hesabın notları bu sayıya girmemeli,
	// yoksa bir kullanıcının notu başka bir kullanıcının boş konu başlığını
	// silinemez hâle getirebilirdi (ADR-0012).
	CountByTopic(ctx context.Context, userID, topicID string) (int, error)
}
