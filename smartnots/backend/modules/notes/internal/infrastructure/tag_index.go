// ROL:     DRIVEN ADAPTER
//          application/tag_index.go'daki TagIndex outbound port'unu
//          MongoDB ile karşılar.
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
	"smartnots/pkg/mongodb"
)

// TagIndex, etiketleri toplar.
type TagIndex struct {
	col *mongo.Collection
}

func NewTagIndex(db *mongo.Database) *TagIndex {
	return &TagIndex{col: db.Collection(NotesCollection)}
}

// ListTags, kullanıcının bütün etiketlerini eşleşme sayılarıyla döner.
//
// TEK SORGU, SIFIR DÖNGÜ. Önce alt ağaç kimliklerini çıkarıp sonra
// etiketleri toplayan iki adımlı bir plan vardı; etiket evrensel olunca
// o adım tamamen düştü (08 design → karar 3).
//
// Sayı, etiketin kaç AÇIKLAMADA geçtiği — kaç notta değil. Aynı notta
// iki ayrı cümleye takılmışsa iki sayılıyor, çünkü kullanıcıya
// gösterilen şey "bu etikete tıklarsam kaç şey göreceğim".
func (x *TagIndex) ListTags(
	ctx context.Context, userID string,
) ([]application.TagCount, error) {
	boru := mongo.Pipeline{
		// SÜZGEÇ İLK ADIMDA: index'ten yararlanmanın tek yolu bu ve
		// başka hesabın notlarına hiç dokunulmuyor (ADR-0012).
		{{Key: "$match", Value: bson.D{{Key: "userId", Value: userID}}}},

		{{Key: "$unwind", Value: "$annotations"}},
		{{Key: "$unwind", Value: "$annotations.tags"}},

		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$annotations.tags"},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},

		// Çok kullanılan önce; eşitlikte ada göre, yani sıra her
		// çağrıda AYNI. Sırasız dönseydi ray her çizimde karışırdı.
		{{Key: "$sort", Value: bson.D{
			{Key: "count", Value: -1},
			{Key: "_id", Value: 1},
		}}},
	}

	cur, err := x.col.Aggregate(ctx, boru)
	if err != nil {
		return nil, apperr.Unknown(fmt.Errorf("etiketler toplanamadı: %w", err))
	}
	defer func() { _ = cur.Close(ctx) }()

	var satirlar []struct {
		Tag   string `bson:"_id"`
		Count int    `bson:"count"`
	}
	if err := cur.All(ctx, &satirlar); err != nil {
		return nil, apperr.Unknown(fmt.Errorf("etiketler okunamadı: %w", err))
	}

	out := make([]application.TagCount, 0, len(satirlar))
	for _, s := range satirlar {
		out = append(out, application.TagCount{Tag: s.Tag, Count: s.Count})
	}
	return out, nil
}

// FindByTag, bir etiketin bütün eşleşmelerini döner.
//
// `$filter` NİÇİN VAR: `$match` eşleşen NOTU getiriyor, notun bütün
// açıklamalarıyla. Süzmeseydik etiketsiz açıklamalar da sonuç
// görünümüne düşerdi.
func (x *TagIndex) FindByTag(
	ctx context.Context, userID, tag string,
) ([]application.TagMatch, error) {
	boru := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{
			{Key: "userId", Value: userID},
			{Key: "annotations.tags", Value: tag},
		}}},

		{{Key: "$project", Value: bson.D{
			{Key: "title", Value: 1},
			{Key: "annotations", Value: bson.D{
				{Key: "$filter", Value: bson.D{
					{Key: "input", Value: "$annotations"},
					{Key: "as", Value: "a"},
					{Key: "cond", Value: bson.D{
						{Key: "$in", Value: bson.A{
							tag,
							// `$ifNull`: etiketi hiç olmayan açıklamada
							// alan YOK ve `$in` boş olmayan bir dizi
							// bekliyor.
							bson.D{{Key: "$ifNull", Value: bson.A{"$$a.tags", bson.A{}}}},
						}},
					}},
				}},
			}},
		}}},

		// En son dokunulan not önce: not listesinin sırasıyla aynı.
		{{Key: "$sort", Value: bson.D{{Key: "updatedAt", Value: -1}}}},
	}

	cur, err := x.col.Aggregate(ctx, boru)
	if err != nil {
		return nil, apperr.Unknown(fmt.Errorf("eşleşmeler aranamadı: %w", err))
	}
	defer func() { _ = cur.Close(ctx) }()

	var satirlar []struct {
		ID          bson.ObjectID       `bson:"_id"`
		Title       string              `bson:"title"`
		Annotations []domain.Annotation `bson:"annotations"`
	}
	if err := cur.All(ctx, &satirlar); err != nil {
		return nil, apperr.Unknown(fmt.Errorf("eşleşmeler okunamadı: %w", err))
	}

	// DÜZLEŞTİRİLİYOR: bir notta aynı etiketli iki cümle varsa ikisi de
	// ayrı eşleşme. Kullanıcının gördüğü birim CÜMLE, not değil.
	out := make([]application.TagMatch, 0, len(satirlar))
	for _, s := range satirlar {
		for _, a := range s.Annotations {
			out = append(out, application.TagMatch{
				NoteID:     s.ID.Hex(),
				NoteTitle:  s.Title,
				Annotation: a,
			})
		}
	}
	return out, nil
}

// TagIndexes, etiket sorgularının index'i.
//
// OLMADAN HER SORGU BÜTÜN NOTLARI TARAR (ADR-0016). Çok anahtarlı
// (multikey) bir index: `annotations.tags` bir dizi ve MongoDB her
// elemanı ayrı bir anahtar olarak yazıyor.
func TagIndexes() mongodb.IndexSet {
	return mongodb.IndexSet{
		Collection: NotesCollection,
		Models: []mongo.IndexModel{
			{
				// Sıra önemli: `userId` önce, çünkü her sorgu onunla
				// başlıyor ve tek başına da kullanılabiliyor.
				Keys: bson.D{
					{Key: "userId", Value: 1},
					{Key: "annotations.tags", Value: 1},
				},
				Options: options.Index().SetName("user_annotation_tags"),
			},
		},
	}
}

var _ application.TagIndex = (*TagIndex)(nil)
