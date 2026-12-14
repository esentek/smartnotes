// ROL:     DRIVEN ADAPTER
//          application/user_repository.go'daki UserRepository outbound
//          port'unu MongoDB ile karşılar.
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"smartnots/modules/identity/internal/application"
	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
	"smartnots/pkg/mongodb"
)

// UsersCollection, kullanıcı koleksiyonunun adı.
const UsersCollection = "users"

// duplicateKeyCode, MongoDB'nin tekil index ihlali için döndürdüğü kod.
const duplicateKeyCode = 11000

// userDocument, kullanıcının veritabanındaki hâli.
//
// Domain tipinden AYRI: domain MongoDB'yi bilmiyor, bson etiketi taşımıyor.
// İki tip arasındaki çeviri bu dosyada (ADR-0005, ADR-0010).
type userDocument struct {
	ID           bson.ObjectID `bson:"_id,omitempty"`
	Email        string        `bson:"email"`
	DisplayName  string        `bson:"displayName"`
	PasswordHash string        `bson:"passwordHash"`
	CreatedAt    bson.DateTime `bson:"createdAt"`
}

func (d userDocument) toDomain() domain.User {
	return domain.User{
		ID:           d.ID.Hex(),
		Email:        d.Email,
		DisplayName:  d.DisplayName,
		PasswordHash: d.PasswordHash,
		CreatedAt:    d.CreatedAt.Time(),
	}
}

// UserRepository, kullanıcı kayıtlarının MongoDB uyarlaması.
type UserRepository struct {
	col *mongo.Collection
}

func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{col: db.Collection(UsersCollection)}
}

// Create, yeni kullanıcı yazar.
//
// "Önce var mı diye sor, sonra yaz" YAPILMIYOR. İki istek aynı anda gelirse
// o kontrol ikisini de geçirir ve aynı adrese iki hesap açılır. Tekillik
// veritabanının tekil index'ine bırakılıyor: tek atomik işlem, yarış yok.
func (r *UserRepository) Create(ctx context.Context, u domain.User) (string, error) {
	res, err := r.col.InsertOne(ctx, userDocument{
		Email:        u.Email,
		DisplayName:  u.DisplayName,
		PasswordHash: u.PasswordHash,
		CreatedAt:    bson.NewDateTimeFromTime(u.CreatedAt),
	})
	if err != nil {
		if isDuplicateKey(err) {
			return "", application.ErrEmailTaken()
		}
		// Hata sarılıyor ama e-posta ve özüt YAZILMIYOR
		// (ADR-0027 kural 24).
		return "", apperr.Unknown(fmt.Errorf("kullanıcı yazılamadı: %w", err))
	}

	id, ok := res.InsertedID.(bson.ObjectID)
	if !ok {
		return "", apperr.Unknown(errors.New("kullanıcı kimliği okunamadı"))
	}
	return id.Hex(), nil
}

// FindByEmail, normalize edilmiş adrese göre arar.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	var doc userDocument
	err := r.col.FindOne(ctx, bson.M{"email": email}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.User{}, errUserNotFound()
		}
		return domain.User{}, apperr.Unknown(
			fmt.Errorf("kullanıcı aranamadı: %w", err))
	}
	return doc.toDomain(), nil
}

// FindByID, kimliğe göre arar.
func (r *UserRepository) FindByID(ctx context.Context, id string) (domain.User, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		// Biçimi bozuk bir kimlik "bulunamadı" sayılıyor: istemciye
		// kimliğin nasıl göründüğü hakkında bilgi vermiyoruz.
		return domain.User{}, errUserNotFound()
	}

	var doc userDocument
	if err := r.col.FindOne(ctx, bson.M{"_id": oid}).Decode(&doc); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.User{}, errUserNotFound()
		}
		return domain.User{}, apperr.Unknown(
			fmt.Errorf("kullanıcı aranamadı: %w", err))
	}
	return doc.toDomain(), nil
}

// UpdateDisplayName, hesabın şifre özütünü değiştirir.
//
// ÖZÜT GELİYOR, şifre değil: depo kullanıcının şifresini hiç görmüyor
// (ADR-0027 kural 36).
// UpdateDisplayName, hesabın görünen adını değiştirir.
func (r *UserRepository) UpdateDisplayName(
	ctx context.Context, userID, displayName string,
) error {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return errUserNotFound()
	}

	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": oid},
		bson.M{"$set": bson.M{"displayName": displayName}},
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("ad güncellenemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		return errUserNotFound()
	}
	return nil
}

func (r *UserRepository) UpdatePassword(
	ctx context.Context, userID, passwordHash string,
) error {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return errUserNotFound()
	}

	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": oid},
		bson.M{"$set": bson.M{"passwordHash": passwordHash}},
	)
	if err != nil {
		// Özüt hataya YAZILMIYOR (ADR-0027 kural 24).
		return apperr.Unknown(fmt.Errorf("şifre güncellenemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		// Var olmayan hesap için sessizce başarılı dönmek, çağıranın
		// "değişti" sanmasına yol açardı.
		return errUserNotFound()
	}
	return nil
}

// UserIndexes, bu koleksiyonun index'leri.
//
// email ÜZERİNDE TEKİL index: aynı adrese iki hesap açılmasını engelleyen
// tek şey bu. Kodda yapılan kontrol yarışı engellemiyor, index engelliyor
// (ADR-0016).
func UserIndexes() mongodb.IndexSet {
	return mongodb.IndexSet{
		Collection: UsersCollection,
		Models: []mongo.IndexModel{
			{
				Keys:    bson.D{{Key: "email", Value: 1}},
				Options: options.Index().SetUnique(true).SetName("email_unique"),
			},
		},
	}
}

func errUserNotFound() error {
	return apperr.NotFound("user.not_found", "kullanıcı bulunamadı")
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
