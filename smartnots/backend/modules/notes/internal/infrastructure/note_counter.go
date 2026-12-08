// ROL:     DRIVEN ADAPTER
//          application/note_counter.go'daki NoteCounter outbound port'unu
//          MongoDB ile karşılar.
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"smartnots/pkg/apperr"
)

// NotesCollection, not koleksiyonunun adı.
//
// Koleksiyon bu fazda HENÜZ YOK — not sonraki fazda yazılıyor. Adı
// buradan geçiyor çünkü konu başlığı silme koşulu "altında not var mı" sorusuna
// cevap arıyor.
//
// MongoDB şemasız olduğu için var olmayan bir koleksiyona sorgu hata
// vermiyor, sıfır dönüyor. Yani kural bugün çalışıyor ve not fazı
// geldiğinde silme tarafına dönmek gerekmiyor (design → karar 8).
const NotesCollection = "notes"

// NoteCounter, bir konu başlığının altındaki not sayısını sayar.
type NoteCounter struct {
	col *mongo.Collection
}

func NewNoteCounter(db *mongo.Database) *NoteCounter {
	return &NoteCounter{col: db.Collection(NotesCollection)}
}

// CountByTopic, konu başlığının altındaki not sayısını döner.
//
// Filtre kullanıcıyı DA taşıyor. Taşımasaydı bir kullanıcının notu başka
// bir kullanıcının boş konu başlığını silinemez hâle getirebilirdi — iki
// hesabın konu başlığı kimlikleri çakışmaz ama filtre yine de sahipliği
// doğrulamak zorunda (ADR-0012).
//
// `topicId` alan adı sözlükten geliyor: "not | Note | Bir konu başlığı altında
// duran kayıt". Not fazı aynı adı kullanacak.
func (c *NoteCounter) CountByTopic(
	ctx context.Context, userID, topicID string,
) (int, error) {
	n, err := c.col.CountDocuments(ctx,
		bson.M{"userId": userID, "topicId": topicID})
	if err != nil {
		return 0, apperr.Unknown(fmt.Errorf("notlar sayılamadı: %w", err))
	}
	return int(n), nil
}
