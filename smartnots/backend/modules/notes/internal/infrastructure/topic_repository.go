// ROL:     DRIVEN ADAPTER
//          application/topic_repository.go'daki TopicRepository
//          outbound port'unu MongoDB ile karşılar.
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
	"smartnots/pkg/mongodb"
)

// TopicsCollection, konu başlığı koleksiyonunun adı.
const TopicsCollection = "topics"

// duplicateKeyCode, MongoDB'nin tekil index ihlali için döndürdüğü kod.
const duplicateKeyCode = 11000

// nameCollationLocale ve nameCollationStrength, ad tekilliğinin nasıl
// karşılaştırılacağını söyler.
//
// locale "tr": Türkçede İ->i ve I->ı. Go'nun strings.ToLower'ı Unicode
// varsayılanını kullanıyor ve bunu bilmiyor — "MİMARİ" onun elinde
// "mi̇mari̇" oluyor ve "mimari" ile eşleşmiyor. Karşılaştırmayı
// veritabanına bırakmak bu tuzağı ortadan kaldırıyor.
//
// strength 2: harf büyüklüğü yok sayılıyor, şapkalı harfler ayrı
// tutuluyor. "Mimari" ile "MİMARİ" aynı, "Mimari" ile "Mîmarî" ayrı —
// biri yazım tercihi, öteki farklı bir kelime (design → karar 5).
const (
	nameCollationLocale   = "tr"
	nameCollationStrength = 2
)

// topicDocument, konu başlığının veritabanındaki hâli.
//
// Domain tipinden AYRI: domain MongoDB'yi bilmiyor, bson etiketi
// taşımıyor. İki tip arasındaki çeviri bu dosyada (ADR-0005, ADR-0010).
type topicDocument struct {
	ID       bson.ObjectID `bson:"_id,omitempty"`
	UserID   string        `bson:"userId"`
	ParentID string        `bson:"parentId"`
	Name     string        `bson:"name"`

	// Path, kökten bu konu başlığına kadarki ataların kimlikleri — kendisi dahil
	// DEĞİL. Kök konu başlığında boş dizi (ADR-0011).
	Path []string `bson:"path"`
}

func (d topicDocument) toDomain() domain.Topic {
	path := d.Path
	if path == nil {
		// Veritabanından nil gelebilir (alan hiç yazılmamışsa). Domain
		// tarafı boş dilim bekliyor: nil bir dilim üzerinde döngü kurmak
		// sorun değil ama uzunluk hesapları ve kopyalama için boş dilim
		// daha öngörülebilir.
		path = []string{}
	}
	return domain.Topic{
		ID:       d.ID.Hex(),
		UserID:   d.UserID,
		ParentID: d.ParentID,
		Name:     d.Name,
		Path:     path,
	}
}

// TopicRepository, konu başlığı kayıtlarının MongoDB uyarlaması.
type TopicRepository struct {
	col *mongo.Collection
}

func NewTopicRepository(db *mongo.Database) *TopicRepository {
	return &TopicRepository{col: db.Collection(TopicsCollection)}
}

// Create, yeni konu başlığı yazar.
//
// "Önce aynı ad var mı diye sor, sonra yaz" YAPILMIYOR. İki istek aynı
// anda gelirse o kontrol ikisini de geçirir ve aynı üst altında iki aynı
// adlı konu başlığı oluşur. Tekillik veritabanının tekil index'ine bırakılıyor:
// tek atomik işlem, yarış yok (design → karar 5).
func (r *TopicRepository) Create(
	ctx context.Context, h domain.Topic,
) (string, error) {
	path := h.Path
	if path == nil {
		path = []string{}
	}

	res, err := r.col.InsertOne(ctx, topicDocument{
		UserID:   h.UserID,
		ParentID: h.ParentID,
		Name:     h.Name,
		Path:     path,
	})
	if err != nil {
		if isDuplicateKey(err) {
			return "", application.ErrNameTaken()
		}
		return "", apperr.Unknown(fmt.Errorf("konu başlığı yazılamadı: %w", err))
	}

	id, ok := res.InsertedID.(bson.ObjectID)
	if !ok {
		return "", apperr.Unknown(errors.New("konu başlığı kimliği okunamadı"))
	}
	return id.Hex(), nil
}

// FindByID, konu başlığını kimliğiyle arar.
//
// Filtre KULLANICIYI DA taşıyor. Yalnız `_id` ile sorgulanırsa başka
// hesabın konu başlığını döner — bu sorgunun tek satırlık hâli ADR-0012'nin en sık
// ihlal edilen yeri.
func (r *TopicRepository) FindByID(
	ctx context.Context, userID, id string,
) (domain.Topic, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		// Biçimi bozuk kimlik "bulunamadı" sayılıyor: istemciye kimliğin
		// nasıl göründüğü hakkında bilgi vermiyoruz.
		return domain.Topic{}, application.ErrTopicNotFound()
	}

	var doc topicDocument
	err = r.col.FindOne(ctx, bson.M{"_id": oid, "userId": userID}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Topic{}, application.ErrTopicNotFound()
		}
		return domain.Topic{}, apperr.Unknown(
			fmt.Errorf("konu başlığı aranamadı: %w", err))
	}
	return doc.toDomain(), nil
}

// ListByUser, kullanıcının bütün konu başlıklarını ada göre sıralı döner.
//
// Sıralama BURADA: istemcinin aynı ağacı her yüklemede aynı sırada
// görmesi gerekiyor ve sıralamayı veritabanına bırakmak istemcide
// tekrarlanan bir işten kurtarıyor.
func (r *TopicRepository) ListByUser(
	ctx context.Context, userID string,
) ([]domain.Topic, error) {
	cur, err := r.col.Find(ctx,
		bson.M{"userId": userID},
		options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		return nil, apperr.Unknown(fmt.Errorf("konu başlıkları okunamadı: %w", err))
	}
	return decodeTopics(ctx, cur)
}

// Subtree, verilen konu başlığını VE bütün torunlarını döner.
//
// Sorgu iki koşulun birleşimi:
//
//	_id = id     -> konu başlığının KENDİSİ
//	path içinde  -> bütün torunları
//	id geçiyor
//
// İkinci koşul ata zincirinin tek işi. Zincir olmasaydı her seviye için
// ayrı bir sorgu gerekirdi ve kaç sorgu gerektiği önceden bilinemezdi
// (design → karar 1).
//
// Konu başlığının kendisi sonuçta yoksa "bulunamadı" dönüyor: yok olan ya da
// başka hesaba ait bir konu başlığı için boş liste dönmek, kullanıcıya konu başlığının
// boş olduğunu söylerdi.
func (r *TopicRepository) Subtree(
	ctx context.Context, userID, id string,
) ([]domain.Topic, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, application.ErrTopicNotFound()
	}

	cur, err := r.col.Find(ctx,
		bson.M{
			"userId": userID,
			"$or": []bson.M{
				{"_id": oid},
				{"path": id},
			},
		},
		options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		return nil, apperr.Unknown(fmt.Errorf("alt ağaç okunamadı: %w", err))
	}

	rows, err := decodeTopics(ctx, cur)
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		if row.ID == id {
			return rows, nil
		}
	}
	return nil, application.ErrTopicNotFound()
}

// Rename, konu başlığının adını değiştirir.
//
// Yalnız `name` alanına dokunuyor: üst başlık ve ata zinciri olduğu gibi
// kalıyor.
func (r *TopicRepository) Rename(
	ctx context.Context, userID, id, name string,
) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return application.ErrTopicNotFound()
	}

	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": oid, "userId": userID},
		bson.M{"$set": bson.M{"name": name}})
	if err != nil {
		if isDuplicateKey(err) {
			return application.ErrNameTaken()
		}
		return apperr.Unknown(fmt.Errorf("konu başlığı adı değiştirilemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		return application.ErrTopicNotFound()
	}
	return nil
}

// Move, konu başlığını alt ağacıyla birlikte taşır.
//
// TEK çağrı hem taşınan konu başlığını hem bütün torunlarını güncelliyor
// (ADR-0011, design → karar 3). Transaction yok, dolayısıyla işlemin
// bölünmemesi şart: bölünse bazı torunların zinciri yeni, bazılarının
// eski kalır ve ağaç tutarsız olur.
//
// Filtre taşınanı ve torunlarını birlikte seçiyor. Güncelleme bir
// aggregation pipeline, çünkü her kaydın yeni zinciri KENDİ eski
// zincirinden hesaplanıyor — sabit bir değer atanamıyor.
//
// Torunun yeni zinciri üç parçanın birleşimi:
//
//	newPath          taşınanın yeni ata zinciri
//	+ [movedID]      taşınanın kendisi
//	+ eski zincirin  taşınandan SONRAKİ kısmı — ara konu başlıkları
//	  kalanı
//
// Örnek: Mimari, Go'nun altına taşınıyor.
//
//	DDD once:  [yazilim, mimari]
//	DDD sonra: [yazilim, go] + [mimari] + []  =  [yazilim, go, mimari]
//
//	Aggregate once:  [yazilim, mimari, ddd]
//	Aggregate sonra: [yazilim, go] + [mimari] + [ddd]
func (r *TopicRepository) Move(
	ctx context.Context,
	userID string,
	moved domain.Topic,
	newParentID string,
	newPath []string,
) error {
	oid, err := bson.ObjectIDFromHex(moved.ID)
	if err != nil {
		return application.ErrTopicNotFound()
	}

	if newPath == nil {
		newPath = []string{}
	}

	// movedID'nin eski zincirdeki konumundan BİR SONRASI: taşınandan
	// sonraki ara konu başlıkları buradan başlıyor.
	kalanBaslangic := bson.M{
		"$add": bson.A{
			bson.M{"$indexOfArray": bson.A{"$path", moved.ID}},
			1,
		},
	}

	tasinanMi := bson.M{"$eq": bson.A{"$_id", oid}}

	res, err := r.col.UpdateMany(ctx,
		bson.M{
			"userId": userID,
			"$or": []bson.M{
				{"_id": oid},
				{"path": moved.ID},
			},
		},
		// Pipeline biçimli güncelleme: dilimler alan [{...}] olduğu için
		// sürücü bunu $set operatörü değil pipeline olarak gönderiyor.
		mongo.Pipeline{
			{{Key: "$set", Value: bson.M{
				// Üst başlık yalnız TAŞINAN kayıtta değişiyor; torunların
				// üstü aynı kalıyor — DDD hâlâ Mimari'nin altında.
				"parentId": bson.M{"$cond": bson.A{
					tasinanMi, newParentID, "$parentId",
				}},
				"path": bson.M{"$cond": bson.A{
					tasinanMi,
					newPath,
					bson.M{"$concatArrays": bson.A{
						newPath,
						bson.A{moved.ID},
						bson.M{"$slice": bson.A{
							"$path",
							kalanBaslangic,
							// Kalan eleman sayısı bilinmiyor; zincirin
							// tamamı kadar istemek yeterli — $slice
							// sonu aşan isteği kırpıyor.
							bson.M{"$size": "$path"},
						}},
					}},
				}},
			}}},
		})
	if err != nil {
		return apperr.Unknown(fmt.Errorf("konu başlığı taşınamadı: %w", err))
	}
	if res.MatchedCount == 0 {
		return application.ErrTopicNotFound()
	}
	return nil
}

// Delete, konu başlığını siler.
//
// Doluluk kontrolü BURADA DEĞİL, use case'te: koşul iki ayrı kaynağa
// bakıyor ve ikincisi başka bir port.
func (r *TopicRepository) Delete(ctx context.Context, userID, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return application.ErrTopicNotFound()
	}

	res, err := r.col.DeleteOne(ctx, bson.M{"_id": oid, "userId": userID})
	if err != nil {
		return apperr.Unknown(fmt.Errorf("konu başlığı silinemedi: %w", err))
	}
	if res.DeletedCount == 0 {
		return application.ErrTopicNotFound()
	}
	return nil
}

// CountChildren, konu başlığının doğrudan alt başlık sayısını döner.
func (r *TopicRepository) CountChildren(
	ctx context.Context, userID, parentID string,
) (int, error) {
	n, err := r.col.CountDocuments(ctx,
		bson.M{"userId": userID, "parentId": parentID})
	if err != nil {
		return 0, apperr.Unknown(
			fmt.Errorf("alt başlıklar sayılamadı: %w", err))
	}
	return int(n), nil
}

// TopicIndexes, bu koleksiyonun index'leri.
//
// Üçü de `userId` ile BAŞLIYOR: her sorgu kullanıcı kimliğiyle çalıştığı
// için index'in ilk alanı da o olmalı, yoksa index kullanılamaz
// (ADR-0012).
func TopicIndexes() mongodb.IndexSet {
	return mongodb.IndexSet{
		Collection: TopicsCollection,
		Models: []mongo.IndexModel{
			{
				// Kardeş listesi ve alt başlık sayımı.
				Keys: bson.D{
					{Key: "userId", Value: 1},
					{Key: "parentId", Value: 1},
				},
				Options: options.Index().SetName("user_parent"),
			},
			{
				// Alt ağaç sorgusu. `path` bir dizi olduğu için bu bir
				// çoklu anahtar (multikey) index — Mongo konu başlığının her
				// elemanı için giriş tutuyor.
				Keys: bson.D{
					{Key: "userId", Value: 1},
					{Key: "path", Value: 1},
				},
				Options: options.Index().SetName("user_path"),
			},
			{
				// Ad tekilliği. Aynı üst başlık altında aynı adı engelleyen
				// TEK şey bu index: kodda yapılan bir kontrol yarışı
				// engellemiyor.
				Keys: bson.D{
					{Key: "userId", Value: 1},
					{Key: "parentId", Value: 1},
					{Key: "name", Value: 1},
				},
				Options: options.Index().
					SetUnique(true).
					SetName("user_parent_name_unique").
					SetCollation(&options.Collation{
						Locale:   nameCollationLocale,
						Strength: nameCollationStrength,
					}),
			},
		},
	}
}

// decodeTopics, imleci domain tiplerine çevirir.
//
// Boş sonuç için boş DİLİM dönüyor, nil değil: yanıt katmanı nil'i
// JSON'da `null` olarak yazardı.
func decodeTopics(
	ctx context.Context, cur *mongo.Cursor,
) ([]domain.Topic, error) {
	defer func() { _ = cur.Close(ctx) }()

	out := []domain.Topic{}
	for cur.Next(ctx) {
		var doc topicDocument
		if err := cur.Decode(&doc); err != nil {
			return nil, apperr.Unknown(
				fmt.Errorf("konu başlığı kaydı çözülemedi: %w", err))
		}
		out = append(out, doc.toDomain())
	}
	if err := cur.Err(); err != nil {
		return nil, apperr.Unknown(
			fmt.Errorf("konu başlıkları okunurken hata: %w", err))
	}
	return out, nil
}

// isDuplicateKey, hatanın tekil index ihlali olduğunu söyler.
func isDuplicateKey(err error) bool {
	var we mongo.WriteException
	if errors.As(err, &we) {
		for _, e := range we.WriteErrors {
			if e.Code == duplicateKeyCode {
				return true
			}
		}
	}
	var be mongo.BulkWriteException
	if errors.As(err, &be) {
		for _, e := range be.WriteErrors {
			if e.Code == duplicateKeyCode {
				return true
			}
		}
	}
	return false
}
