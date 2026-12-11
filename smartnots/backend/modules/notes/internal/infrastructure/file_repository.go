// ROL:     DRIVEN ADAPTER
//          application/file_repository.go'daki FileRepository outbound
//          port'unu MongoDB ile karşılar (ADR-0033).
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
	"smartnots/pkg/mongodb"
)

// FilesCollection, dosya künyelerinin koleksiyonu.
//
// BAYTLAR BURADA DEĞİL, diskte. Burada yalnız künye duruyor: kim, hangi
// not, hangi tip, kaç bayt (ADR-0033).
const FilesCollection = "files"

// fileDocument, künyenin veritabanındaki hâli.
type fileDocument struct {
	ID        bson.ObjectID `bson:"_id,omitempty"`
	UserID    string        `bson:"userId"`
	NoteID    string        `bson:"noteId"`
	Mime      string        `bson:"mime"`
	Size      int64         `bson:"size"`
	CreatedAt time.Time     `bson:"createdAt"`
}

// FileRepository, dosya künyelerinin MongoDB karşılığı.
type FileRepository struct {
	col *mongo.Collection
	now func() time.Time
}

func NewFileRepository(db *mongo.Database) *FileRepository {
	return &FileRepository{
		col: db.Collection(FilesCollection),
		now: time.Now,
	}
}

// NewID, yeni bir dosya kimliği üretir.
//
// ObjectID'nin onaltılık yazımı 24 karakter ve domain'in beklediği biçim
// bu. Kimliği SUNUCU üretiyor: istemci üretseydi başkasının kimliğini
// tahmin edip kendi kaydına yazabilirdi.
func (r *FileRepository) NewID() string {
	return bson.NewObjectID().Hex()
}

// Create, künyeyi yazar.
func (r *FileRepository) Create(ctx context.Context, f application.StoredFile) error {
	id, err := bson.ObjectIDFromHex(f.ID)
	if err != nil {
		return domain.ErrFileIDInvalid
	}

	_, err = r.col.InsertOne(ctx, fileDocument{
		ID:        id,
		UserID:    f.UserID,
		NoteID:    f.NoteID,
		Mime:      f.Mime,
		Size:      f.Size,
		CreatedAt: r.now().UTC(),
	})
	if err != nil {
		return fmt.Errorf("dosya künyesi yazılamadı: %w", err)
	}
	return nil
}

// FindByID, künyeyi getirir.
//
// SORGU KULLANICI KİMLİĞİYLE: yalnız `_id` ile arasaydı, kimliği tahmin
// eden biri başkasının resmini indirirdi (ADR-0012).
//
// Bulunamayan kayıt ile başkasının kaydı AYNI hatayı veriyor.
func (r *FileRepository) FindByID(
	ctx context.Context, userID, id string,
) (application.StoredFile, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		// Biçimi bozuk kimlik de "yok" sayılıyor: ayrı bir hata, kaydın
		// var olup olmadığı hakkında bir şey söylemese de istemciye iki
		// ayrı yol açardı.
		return application.StoredFile{}, domain.ErrFileNotFound
	}

	var d fileDocument
	err = r.col.FindOne(ctx, bson.M{"_id": oid, "userId": userID}).Decode(&d)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return application.StoredFile{}, domain.ErrFileNotFound
		}
		return application.StoredFile{}, fmt.Errorf("dosya künyesi okunamadı: %w", err)
	}

	return application.StoredFile{
		ID:        d.ID.Hex(),
		UserID:    d.UserID,
		NoteID:    d.NoteID,
		Mime:      d.Mime,
		Size:      d.Size,
		CreatedAt: d.CreatedAt,
	}, nil
}

// FileIndexes, koleksiyonun index'leri.
func FileIndexes() mongodb.IndexSet {
	return mongodb.IndexSet{
		Collection: FilesCollection,
		Models: []mongo.IndexModel{
			{
				// Sahiplik sorgusu her okumada koşuyor. `_id` tek başına
				// yeterli görünüyor ama sorgu HER ZAMAN kullanıcıyla
				// birlikte gidiyor ve bu index onu karşılıyor.
				Keys: bson.D{
					{Key: "userId", Value: 1},
					{Key: "noteId", Value: 1},
				},
				Options: options.Index().SetName("user_note"),
			},
		},
	}
}

var _ application.FileRepository = (*FileRepository)(nil)
