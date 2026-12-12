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

		// Yalnız etiket adı taşınıyor: birleştirmeden önce iki
		// koleksiyonun satırları aynı şekle getiriliyor.
		{{Key: "$project", Value: bson.D{
			{Key: "_id", Value: 0},
			{Key: "tag", Value: "$annotations.tags"},
		}}},

		// BÖLÜMLERİN AÇIKLAMALARI DA TARANIYOR (ADR-0036,
		// 10 design → karar 11).
		//
		// Bu adım olmadan kullanıcı bir bölüm açıklamasına etiket
		// takar, etiket sayfasında bulamaz ve HATA DA ALMAZ — sessiz
		// kayıp. Spec bu yüzden taramanın ikisini de kapsamasını
		// istiyor.
		//
		// `$unionWith` TEK SORGUDA birleştiriyor. İki ayrı sorgu
		// yapıp Go'da birleştirmek de mümkündü ama o zaman sayma ve
		// sıralama elde yapılırdı; burada ikisi de veritabanında.
		//
		// BİRLEŞTİRME AD ÜZERİNDEN: aşağıdaki `$group` adı anahtar
		// alıyor. ADR-0011 etiketi bir kayıt değil bir AD sayıyor ve
		// aynı yazımdaki etiket tek etiket — iki koleksiyondan gelen
		// aynı ad tek satır oluyor, sayısı toplanıyor.
		{{Key: "$unionWith", Value: bson.D{
			{Key: "coll", Value: SectionsCollection},
			{Key: "pipeline", Value: mongo.Pipeline{
				{{Key: "$match", Value: bson.D{
					{Key: "userId", Value: userID},
				}}},
				{{Key: "$unwind", Value: "$annotations"}},
				{{Key: "$unwind", Value: "$annotations.tags"}},
				{{Key: "$project", Value: bson.D{
					{Key: "_id", Value: 0},
					{Key: "tag", Value: "$annotations.tags"},
				}}},
			}},
		}}},

		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$tag"},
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
	// suzgec, etiketi taşıyan açıklamaları ayıklayan ifade.
	//
	// İKİ KOLEKSİYONDA AYNI: notun ve bölümün açıklama dizisi aynı
	// şekle sahip, dolayısıyla süzgeç tek yerde yazılıp iki yerde
	// kullanılıyor. İki kere yazılsaydı biri değiştiğinde öteki sessizce
	// eski kalırdı.
	suzgec := bson.D{
		{Key: "$filter", Value: bson.D{
			{Key: "input", Value: "$annotations"},
			{Key: "as", Value: "a"},
			{Key: "cond", Value: bson.D{
				{Key: "$in", Value: bson.A{
					tag,
					// `$ifNull`: etiketi hiç olmayan açıklamada alan
					// YOK ve `$in` boş olmayan bir dizi bekliyor.
					bson.D{{Key: "$ifNull", Value: bson.A{
						"$$a.tags", bson.A{},
					}}},
				}},
			}},
		}},
	}

	boru := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{
			{Key: "userId", Value: userID},
			{Key: "annotations.tags", Value: tag},
		}}},

		{{Key: "$project", Value: bson.D{
			{Key: "noteId", Value: "$_id"},
			{Key: "noteTitle", Value: "$title"},
			{Key: "updatedAt", Value: 1},

			// Birinci sayfanın eşleşmesi: bölüm bilgisi BOŞ.
			{Key: "sectionId", Value: ""},
			{Key: "sectionTitle", Value: ""},

			{Key: "annotations", Value: suzgec},
		}}},

		// BÖLÜMLERİN EŞLEŞMELERİ DE GELİYOR (10 design → karar 11).
		//
		// Bölümün kaydında notun ADI yok, yalnız `noteId` var — o
		// yüzden burada nota bağlanıyor. `noteId` HEX DİZE olarak
		// saklanıyor, notun `_id`si ObjectID: çevrilmeden bağlanırsa
		// eşleşme hiç olmaz ve not adı sessizce boş kalır.
		{{Key: "$unionWith", Value: bson.D{
			{Key: "coll", Value: SectionsCollection},
			{Key: "pipeline", Value: mongo.Pipeline{
				{{Key: "$match", Value: bson.D{
					{Key: "userId", Value: userID},
					{Key: "annotations.tags", Value: tag},
				}}},

				{{Key: "$addFields", Value: bson.D{
					{Key: "noteOid", Value: bson.D{
						{Key: "$convert", Value: bson.D{
							{Key: "input", Value: "$noteId"},
							{Key: "to", Value: "objectId"},
							{Key: "onError", Value: nil},
							{Key: "onNull", Value: nil},
						}},
					}},
				}}},

				{{Key: "$lookup", Value: bson.D{
					{Key: "from", Value: NotesCollection},
					{Key: "localField", Value: "noteOid"},
					{Key: "foreignField", Value: "_id"},
					{Key: "as", Value: "note"},
				}}},

				// Notu bulunamayan bölüm DÜŞÜYOR: yetim bölüm
				// (10 design → karar 3) kullanıcıya adsız bir eşleşme
				// olarak görünmemeli.
				{{Key: "$unwind", Value: "$note"}},

				{{Key: "$project", Value: bson.D{
					{Key: "noteId", Value: "$noteOid"},
					{Key: "noteTitle", Value: "$note.title"},
					{Key: "updatedAt", Value: "$note.updatedAt"},
					{Key: "sectionId", Value: bson.D{
						{Key: "$toString", Value: "$_id"},
					}},
					{Key: "sectionTitle", Value: "$title"},
					{Key: "annotations", Value: suzgec},
				}}},
			}},
		}}},

		// En son dokunulan not önce: not listesinin sırasıyla aynı.
		// Bölümün eşleşmesi notun `updatedAt`ini devralıyor, yani
		// bölümler notunun yanında kalıyor.
		{{Key: "$sort", Value: bson.D{{Key: "updatedAt", Value: -1}}}},
	}

	cur, err := x.col.Aggregate(ctx, boru)
	if err != nil {
		return nil, apperr.Unknown(fmt.Errorf("eşleşmeler aranamadı: %w", err))
	}
	defer func() { _ = cur.Close(ctx) }()

	var satirlar []struct {
		NoteID       bson.ObjectID       `bson:"noteId"`
		NoteTitle    string              `bson:"noteTitle"`
		SectionID    string              `bson:"sectionId"`
		SectionTitle string              `bson:"sectionTitle"`
		Annotations  []domain.Annotation `bson:"annotations"`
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
				NoteID:       s.NoteID.Hex(),
				NoteTitle:    s.NoteTitle,
				SectionID:    s.SectionID,
				SectionTitle: s.SectionTitle,
				Annotation:   a,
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

// SectionTagIndexes, bölümlerin etiket sorgusunun index'i.
//
// AYRI SET, çünkü ayrı KOLEKSİYON: `mongodb.IndexSet` koleksiyon başına
// bir tanım taşıyor. Olmadan etiket sorgusunun `$unionWith` adımı bütün
// bölümleri tarar.
func SectionTagIndexes() mongodb.IndexSet {
	return mongodb.IndexSet{
		Collection: SectionsCollection,
		Models: []mongo.IndexModel{
			{
				Keys: bson.D{
					{Key: "userId", Value: 1},
					{Key: "annotations.tags", Value: 1},
				},
				Options: options.Index().
					SetName("user_section_annotation_tags"),
			},
		},
	}
}

var _ application.TagIndex = (*TagIndex)(nil)
