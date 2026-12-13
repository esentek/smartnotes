// ROL:     DRIVEN ADAPTER
//          application/desk_summary.go'daki DeskSummaryReader outbound
//          port'unu MongoDB ile karşılar.
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"smartnots/modules/notes/internal/application"
	"smartnots/pkg/apperr"
)

// DeskSummary, defterin dört sayısını okur.
//
// ÜÇ KOLEKSİYONA BAKIYOR: notes, sections ve topics. Üçü de aynı adaptörde
// çünkü dönen şey TEK bir okuma modeli — dört sayı tek ekranda birlikte
// gösteriliyor. Üç ayrı port üç ayrı istek demekti.
type DeskSummary struct {
	notes    *mongo.Collection
	sections *mongo.Collection
	topics   *mongo.Collection
}

func NewDeskSummary(db *mongo.Database) *DeskSummary {
	return &DeskSummary{
		notes:    db.Collection(NotesCollection),
		sections: db.Collection(SectionsCollection),
		topics:   db.Collection(TopicsCollection),
	}
}

// Summary, kullanıcının defter özetini döner.
//
// İKİ SORGU: biri açıklama ve etiketleri topluyor (notes + sections),
// öteki not ve konu başlığı sayılarını. Tek sorguya sığdırmak mümkündü ama
// o boru hattı "say" ile "ayrı adları topla" adımlarını iç içe geçirirdi ve
// okunmaz olurdu.
//
// SÜZGEÇ HER SORGUDA İLK ADIMDA: index'ten yararlanmanın tek yolu bu ve
// başka hesabın kayıtlarına hiç dokunulmuyor (ADR-0012).
func (s *DeskSummary) Summary(
	ctx context.Context, userID string,
) (application.DeskSummary, error) {
	var out application.DeskSummary

	n, err := s.notes.CountDocuments(ctx, bson.D{{Key: "userId", Value: userID}})
	if err != nil {
		return out, apperr.Unknown(fmt.Errorf("not sayısı okunamadı: %w", err))
	}
	out.Notes = int(n)

	// KONU BAŞLIĞI SAYISI AĞACIN TAMAMI. Kayıtlar iç içe dizinler olarak
	// değil, yol taşıyan düz belgeler olarak duruyor (ADR-0011), yani
	// basit bir sayım ağacın derinliğinden bağımsız doğru sonucu veriyor.
	t, err := s.topics.CountDocuments(ctx, bson.D{{Key: "userId", Value: userID}})
	if err != nil {
		return out, apperr.Unknown(
			fmt.Errorf("konu başlığı sayısı okunamadı: %w", err))
	}
	out.Topics = int(t)

	ann, tags, err := s.annotationsAndTags(ctx, userID)
	if err != nil {
		return out, err
	}
	out.Annotations = ann
	out.Tags = tags

	return out, nil
}

// annotationsAndTags, açıklama sayısını ve farklı etiket adedini döner.
//
// İKİ KOLEKSİYON BİRDEN: notun gövdesindeki açıklamalar `notes`, bölüm
// sayfalarındakiler `sections` içinde yaşıyor (ADR-0036). Yalnız biri
// sayılsaydı kullanıcı bölümlere yazdığı açıklamaları özette göremez ve
// hata da almazdı — sessiz kayıp. Etiket indeksi ve arama da tam bu yüzden
// ikisini birden tarıyor.
//
// `$unionWith` TEK SORGUDA birleştiriyor; iki ayrı sorgu yapılsaydı
// "farklı etiket adedi" elde hesaplanırdı ve aynı ad iki koleksiyondan
// geldiğinde iki kez sayılma riski doğardı.
func (s *DeskSummary) annotationsAndTags(
	ctx context.Context, userID string,
) (int, int, error) {
	unwindStage := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{{Key: "userId", Value: userID}}}},
		{{Key: "$unwind", Value: "$annotations"}},

		// Yalnız etiket dizisi taşınıyor: birleştirmeden önce iki
		// koleksiyonun satırları aynı şekle getiriliyor.
		{{Key: "$project", Value: bson.D{
			{Key: "_id", Value: 0},
			{Key: "tags", Value: "$annotations.tags"},
		}}},
	}

	pipeline := append(mongo.Pipeline{}, unwindStage...)
	pipeline = append(pipeline,
		bson.D{{Key: "$unionWith", Value: bson.D{
			{Key: "coll", Value: SectionsCollection},
			{Key: "pipeline", Value: unwindStage},
		}}},

		// Bir satır = bir açıklama. Etiketler o satırın dizisinde duruyor;
		// `$addToSet` dizileri birleştirip AYNI ADI TEK sayıyor.
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: nil},
			{Key: "annotations", Value: bson.D{{Key: "$sum", Value: 1}}},
			{Key: "tags", Value: bson.D{{Key: "$addToSet", Value: "$tags"}}},
		}}},

		// Etiketler açıklama başına bir dizi hâlinde toplandı; iki kat
		// derinlik düzleştirilip ayrı ad sayılıyor.
		bson.D{{Key: "$project", Value: bson.D{
			{Key: "_id", Value: 0},
			{Key: "annotations", Value: 1},
			{Key: "tags", Value: bson.D{{Key: "$size", Value: bson.D{
				{Key: "$setUnion", Value: bson.A{
					bson.D{{Key: "$reduce", Value: bson.D{
						{Key: "input", Value: "$tags"},
						{Key: "initialValue", Value: bson.A{}},
						{Key: "in", Value: bson.D{{Key: "$setUnion", Value: bson.A{
							"$$value", bson.D{{Key: "$ifNull", Value: bson.A{
								"$$this", bson.A{},
							}}},
						}}}},
					}}},
					bson.A{},
				},
				}}}}},
		}}},
	)

	cur, err := s.notes.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, 0, apperr.Unknown(
			fmt.Errorf("açıklama sayısı okunamadı: %w", err))
	}
	defer func() { _ = cur.Close(ctx) }()

	var rows []struct {
		Annotations int `bson:"annotations"`
		Tags        int `bson:"tags"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return 0, 0, apperr.Unknown(
			fmt.Errorf("açıklama sayısı çözülemedi: %w", err))
	}

	// Hiç açıklaması olmayan kullanıcıda `$group` HİÇ SATIR üretmiyor —
	// hata değil, boş defter. Dört sıfır dönüyor.
	if len(rows) == 0 {
		return 0, 0, nil
	}
	return rows[0].Annotations, rows[0].Tags, nil
}
