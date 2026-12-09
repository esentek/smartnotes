// ROL:     DRIVEN ADAPTER
//          application/note_repository.go'daki NoteRepository outbound
//          port'unu MongoDB ile karşılar.
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
	"smartnots/pkg/mongodb"
)

// noteDocument, notun veritabanındaki hâli.
//
// Domain tipinden AYRI: domain MongoDB'yi bilmiyor, bson etiketi
// taşımıyor (ADR-0005, ADR-0010).
//
// UpdatedAt yalnız BURADA var, domain tipinde yok: listenin sırasını
// belirleyen bir saklama detayı, notun bir kuralı değil.
type noteDocument struct {
	ID        bson.ObjectID `bson:"_id,omitempty"`
	UserID    string        `bson:"userId"`
	TopicID   string        `bson:"topicId"`
	Title     string        `bson:"title"`
	SourceURL string        `bson:"sourceUrl"`
	Status    string        `bson:"status"`
	UpdatedAt time.Time     `bson:"updatedAt"`

	// Body HAM OKUNUYOR çünkü İKİ BİÇİMİ de taşıyabiliyor: 06 öncesinde
	// yazılmış kayıtlarda dize, sonrasında belge (06-zengin-metin design
	// → karar 5).
	//
	// Göç mekanizması yok ve Mongo şemasız; açılışta hepsini
	// dönüştürmek, açılışı veri bütünlüğünden sorumlu hâle getirirdi.
	// Bunun yerine okuma iki biçimi de kabul ediyor, yazma HER ZAMAN
	// belge yazıyor — kullanıcı bir nota ilk dokunduğunda o not
	// dönüşüyor.
	Body bson.RawValue `bson:"body"`
}

// noteWrite, yazma biçimi. Okumadan AYRI, çünkü yazarken gövde her
// zaman belge; ham değer yalnız okuma tarafının derdi.
type noteWrite struct {
	UserID    string          `bson:"userId"`
	TopicID   string          `bson:"topicId"`
	Title     string          `bson:"title"`
	SourceURL string          `bson:"sourceUrl"`
	Body      domain.Document `bson:"body"`
	Status    string          `bson:"status"`
	UpdatedAt time.Time       `bson:"updatedAt"`
}

func (d noteDocument) toDomain() domain.Note {
	return domain.Note{
		ID:        d.ID.Hex(),
		UserID:    d.UserID,
		TopicID:   d.TopicID,
		Title:     d.Title,
		SourceURL: d.SourceURL,
		Body:      d.govde(),
		Status:    domain.ReadingStatus(d.Status),
	}
}

// govde, ham `body` alanını belgeye çevirir.
//
// Çözülemeyen değer BOŞ BELGEYE düşüyor, hata değil: tek bir bozuk
// kayıt yüzünden listenin tamamının okunamaması, kullanıcının bütün
// notlarını kaybetmesi gibi görünürdü.
func (d noteDocument) govde() domain.Document {
	switch d.Body.Type {
	case bson.TypeString:
		s, ok := d.Body.StringValueOK()
		if !ok {
			return domain.EmptyDocument()
		}
		return domain.DocumentFromText(s)

	case bson.TypeEmbeddedDocument:
		var doc domain.Document
		if err := d.Body.Unmarshal(&doc); err != nil {
			return domain.EmptyDocument()
		}
		if doc.Type == "" {
			return domain.EmptyDocument()
		}
		return doc

	default:
		// Alan hiç yok ya da beklenmeyen bir tipte.
		return domain.EmptyDocument()
	}
}

// NoteRepository, not kayıtlarının MongoDB uyarlaması.
//
// Koleksiyon adı NotesCollection sabitinden geliyor; aynı sabiti not
// sayacı da kullanıyor. İki yerde yazılsaydı biri değiştiğinde silme
// kuralı sessizce boş bir koleksiyona bakmaya başlardı.
type NoteRepository struct {
	col *mongo.Collection
	now func() time.Time
}

func NewNoteRepository(db *mongo.Database) *NoteRepository {
	return &NoteRepository{
		col: db.Collection(NotesCollection),
		now: time.Now,
	}
}

// Create, yeni not yazar.
//
// Ad TEKİLLİĞİ YOK: konu başlığının aksine aynı başlık altında aynı ad
// serbest, bu yüzden tekil index de yok ve çift anahtar hatası beklenmiyor.
func (r *NoteRepository) Create(
	ctx context.Context, n domain.Note,
) (string, error) {
	res, err := r.col.InsertOne(ctx, noteWrite{
		UserID:    n.UserID,
		TopicID:   n.TopicID,
		Title:     n.Title,
		SourceURL: n.SourceURL,
		Body:      n.Body,
		Status:    string(n.Status),
		UpdatedAt: r.now().UTC(),
	})
	if err != nil {
		return "", apperr.Unknown(fmt.Errorf("not yazılamadı: %w", err))
	}

	id, ok := res.InsertedID.(bson.ObjectID)
	if !ok {
		return "", apperr.Unknown(errors.New("not kimliği okunamadı"))
	}
	return id.Hex(), nil
}

// FindByID, notu kimliğiyle arar.
//
// Filtre KULLANICIYI DA taşıyor. Yalnız `_id` ile sorgulanırsa başka
// hesabın notu dönerdi — ADR-0012'nin en sık ihlal edilen yeri.
func (r *NoteRepository) FindByID(
	ctx context.Context, userID, id string,
) (domain.Note, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		// Biçimi bozuk kimlik "bulunamadı" sayılıyor: istemciye kimliğin
		// nasıl göründüğü hakkında bilgi vermiyoruz.
		return domain.Note{}, application.ErrNoteNotFound()
	}

	var doc noteDocument
	err = r.col.FindOne(ctx, bson.M{"_id": oid, "userId": userID}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Note{}, application.ErrNoteNotFound()
		}
		return domain.Note{}, apperr.Unknown(fmt.Errorf("not aranamadı: %w", err))
	}
	return doc.toDomain(), nil
}

// ListByTopicAndStatus, bir konu başlığının belirli statüdeki notlarını
// döner.
//
// Sıra `updatedAt` AZALAN: en son dokunulan başta. Index'in son alanı da
// azalan tutuluyor, böylece sıralama bellekte yapılmıyor.
func (r *NoteRepository) ListByTopicAndStatus(
	ctx context.Context, userID, topicID string, status domain.ReadingStatus,
) ([]domain.Note, error) {
	filter := bson.M{
		"userId":  userID,
		"topicId": topicID,
		"status":  string(status),
	}
	opts := options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}})

	cur, err := r.col.Find(ctx, filter, opts)
	if err != nil {
		return nil, apperr.Unknown(fmt.Errorf("notlar okunamadı: %w", err))
	}
	defer func() { _ = cur.Close(ctx) }()

	out := make([]domain.Note, 0)
	for cur.Next(ctx) {
		var doc noteDocument
		if err := cur.Decode(&doc); err != nil {
			return nil, apperr.Unknown(fmt.Errorf("not çözülemedi: %w", err))
		}
		out = append(out, doc.toDomain())
	}
	if err := cur.Err(); err != nil {
		return nil, apperr.Unknown(fmt.Errorf("notlar okunamadı: %w", err))
	}
	return out, nil
}

// CountByUser, kullanıcının notlarının konu başlığı ve statü kırılımındaki
// sayısını döner.
//
// TEK aggregation: `userId` ile süzülüyor, `topicId + status` ile
// gruplanıyor. Konu başlığı başına sorgu yapılsaydı yirmi başlıklı bir
// ağaçta seksen sorgu olurdu (design → karar 2).
//
// Sıfır olan çiftler SONUÇTA YOK: var olmayan bir grup sayılamaz. İstemci
// eksik çifti sıfır sayıyor — bu, boş statülerin ayrıca yazılmasından
// hem ucuz hem doğru.
func (r *NoteRepository) CountByUser(
	ctx context.Context, userID string,
) ([]application.NoteCount, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"userId": userID}}},
		{{Key: "$group", Value: bson.M{
			"_id": bson.M{
				"topicId": "$topicId",
				"status":  "$status",
			},
			"count": bson.M{"$sum": 1},
		}}},
	}

	cur, err := r.col.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, apperr.Unknown(fmt.Errorf("not sayıları okunamadı: %w", err))
	}
	defer func() { _ = cur.Close(ctx) }()

	var rows []struct {
		ID struct {
			TopicID string `bson:"topicId"`
			Status  string `bson:"status"`
		} `bson:"_id"`
		Count int `bson:"count"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, apperr.Unknown(fmt.Errorf("not sayıları çözülemedi: %w", err))
	}

	out := make([]application.NoteCount, 0, len(rows))
	for _, row := range rows {
		out = append(out, application.NoteCount{
			TopicID: row.ID.TopicID,
			Status:  domain.ReadingStatus(row.ID.Status),
			Count:   row.Count,
		})
	}
	return out, nil
}

// UpdateTitle, notun adını değiştirir.
func (r *NoteRepository) UpdateTitle(
	ctx context.Context, userID, id, title string,
) error {
	return r.set(ctx, userID, id, bson.M{"title": title}, "not adı")
}

// UpdateBody, notun gövdesini değiştirir.
func (r *NoteRepository) UpdateBody(
	ctx context.Context, userID, id string, body domain.Document,
) error {
	return r.set(ctx, userID, id, bson.M{"body": body}, "not gövdesi")
}

// UpdateSourceURL, notun kaynak linkini değiştirir.
//
// Boş dize geçerli bir değer: kullanıcı kaynağı tamamen kaldırabiliyor.
func (r *NoteRepository) UpdateSourceURL(
	ctx context.Context, userID, id, sourceURL string,
) error {
	return r.set(ctx, userID, id, bson.M{"sourceUrl": sourceURL}, "kaynak linki")
}

// UpdateStatus, notun okuma statüsünü değiştirir.
func (r *NoteRepository) UpdateStatus(
	ctx context.Context, userID, id string, status domain.ReadingStatus,
) error {
	return r.set(ctx, userID, id, bson.M{"status": string(status)}, "not statüsü")
}

// UpdateTopic, notu başka bir konu başlığının altına taşır.
//
// YALNIZ `topicId` değişiyor. `status` alanına hiç dokunulmuyor: taşıma
// statüyü değiştirmez ve bu kuralı tek bir alan listesi koruyor.
func (r *NoteRepository) UpdateTopic(
	ctx context.Context, userID, id, topicID string,
) error {
	return r.set(ctx, userID, id, bson.M{"topicId": topicID}, "notun başlığı")
}

// set, bir notun verilen alanlarını günceller ve `updatedAt`'i tazeler.
//
// `updatedAt` yalnız İÇERİK değişince tazeleniyor; bu fonksiyon da yalnız
// güncelleme yollarından çağrılıyor. Okuma sırayı bozsaydı kullanıcı
// baktığı notu bir daha bulamazdı (design → karar 3).
//
// Filtre kullanıcıyı taşıyor: eşleşme yoksa not yok ya da başka hesaba
// ait demektir ve ikisi de "bulunamadı".
func (r *NoteRepository) set(
	ctx context.Context, userID, id string, fields bson.M, what string,
) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return application.ErrNoteNotFound()
	}

	fields["updatedAt"] = r.now().UTC()

	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": oid, "userId": userID},
		bson.M{"$set": fields},
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("%s güncellenemedi: %w", what, err))
	}
	if res.MatchedCount == 0 {
		return application.ErrNoteNotFound()
	}
	return nil
}

// Delete, notu siler.
func (r *NoteRepository) Delete(ctx context.Context, userID, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return application.ErrNoteNotFound()
	}

	res, err := r.col.DeleteOne(ctx, bson.M{"_id": oid, "userId": userID})
	if err != nil {
		return apperr.Unknown(fmt.Errorf("not silinemedi: %w", err))
	}
	if res.DeletedCount == 0 {
		return application.ErrNoteNotFound()
	}
	return nil
}

// NoteIndexes, not koleksiyonunun index'leri.
func NoteIndexes() mongodb.IndexSet {
	return mongodb.IndexSet{
		Collection: NotesCollection,
		Models: []mongo.IndexModel{
			{
				// Liste sorgusu: başlık + statü süzgeci ve `updatedAt`
				// sıralaması. Son alan AZALAN tutuluyor ki sıralama
				// index'ten gelsin, belleğe alınmasın.
				Keys: bson.D{
					{Key: "userId", Value: 1},
					{Key: "topicId", Value: 1},
					{Key: "status", Value: 1},
					{Key: "updatedAt", Value: -1},
				},
				Options: options.Index().SetName("user_topic_status_updated"),
			},
			{
				// Konu başlığı silme koşulu: "bu başlığın altında not var
				// mı". Yukarıdaki index'in öneki de bu işi görürdü ama
				// statü süzgeci olmadan tarama yapardı.
				Keys: bson.D{
					{Key: "userId", Value: 1},
					{Key: "topicId", Value: 1},
				},
				Options: options.Index().SetName("user_topic"),
			},
		},
	}
}
