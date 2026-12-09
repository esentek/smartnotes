// ROL:     OUTBOUND PORT
//          Not kayıtlarının saklanma sözleşmesi. Karşılayan taraf
//          infrastructure/note_repository.go (ADR-0006).
// KALIP:   Repository (PoEAA)

package application

import (
	"context"

	"smartnots/modules/notes/internal/domain"
)

// NoteCount, bir konu başlığı ve statü çiftindeki not sayısı.
//
// Sayı HESAPLANAN bir şey, saklanan değil. Sayacı konu başlığı belgesinde
// tutmak da mümkündü ama her ekleme, silme, taşıma ve statü değişikliğinde
// güncellenmesi gerekirdi; sayaç gerçekten kayarsa kullanıcı yanlış sayı
// görür ve bunu düzeltecek bir yol olmazdı (design → karar 2).
type NoteCount struct {
	TopicID string
	Status  domain.ReadingStatus
	Count   int
}

// NoteRepository, not kayıtlarının saklanması.
//
// HER metot kullanıcı kimliği alıyor ve bu bir tercih değil kural: hiçbir
// sorgu yalnız kayıt kimliğiyle çalışmaz (ADR-0012).
type NoteRepository interface {
	// Create, yeni not yazar ve atanan kimliği döner.
	Create(ctx context.Context, n domain.Note) (id string, err error)

	// FindByID, notu kimliğiyle arar.
	//
	// Kayıt yoksa ya da sahibi bu kullanıcı değilse ErrNoteNotFound döner.
	// İki durum AYIRT EDİLMİYOR: "var ama senin değil" demek kaydın
	// varlığını sızdırır (ADR-0012).
	FindByID(ctx context.Context, userID, id string) (domain.Note, error)

	// ListByTopicAndStatus, bir konu başlığının belirli statüdeki notlarını
	// döner.
	//
	// Sıra: EN SON GÜNCELLENEN ÖNCE. Okuma akışında üzerinde çalışılan not
	// elin altında olmalı (design → karar 3).
	//
	// Yalnız o konu başlığının DOĞRUDAN notları dönüyor; alt başlıkların
	// notları girmiyor. Alt ağaç toplaması istenirse ayrı bir iş.
	ListByTopicAndStatus(
		ctx context.Context, userID, topicID string, status domain.ReadingStatus,
	) ([]domain.Note, error)

	// CountByUser, kullanıcının bütün notlarının konu başlığı ve statü
	// kırılımındaki sayısını döner.
	//
	// TEK sorgu. Konu başlığı başına ayrı sorgu yapılsaydı yirmi başlıklı bir
	// ağaçta seksen sorgu olurdu ve ağaç her açılışta onları yenilerdi.
	//
	// Hiç not yoksa boş dilim döner, hata değil.
	CountByUser(ctx context.Context, userID string) ([]NoteCount, error)

	// UpdateTitle, notun adını değiştirir.
	UpdateTitle(ctx context.Context, userID, id, title string) error

	// UpdateSourceURL, notun kaynak linkini değiştirir.
	//
	// Link YALNIZ künye: sunucu o adrese istek atmıyor (ADR-0020).
	// Değiştirilmesi bu yüzden hiçbir dış çağrıyı tetiklemiyor.
	UpdateSourceURL(ctx context.Context, userID, id, sourceURL string) error

	// UpdateBody, notun gövdesini değiştirir.
	UpdateBody(ctx context.Context, userID, id string, body domain.Document) error

	// UpdateStatus, notun okuma statüsünü değiştirir.
	UpdateStatus(
		ctx context.Context, userID, id string, status domain.ReadingStatus,
	) error

	// UpdateTopic, notu başka bir konu başlığının altına taşır.
	//
	// Statüye DOKUNMUYOR: taşıma statüyü değiştirmez (01-kullanici-akislari
	// → 8). Tek metodun hem başlığı hem statüyü değiştirmesi, bu kuralın
	// kazara bozulmasına açık olurdu.
	UpdateTopic(ctx context.Context, userID, id, topicID string) error

	// Delete, notu siler.
	Delete(ctx context.Context, userID, id string) error
}
