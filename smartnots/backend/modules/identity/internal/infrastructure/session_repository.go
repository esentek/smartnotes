// ROL:     DRIVEN ADAPTER
//          application/session_repository.go'daki SessionRepository outbound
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

	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
	"smartnots/pkg/mongodb"
)

// SessionsCollection, oturum koleksiyonunun adı.
const SessionsCollection = "sessions"

// sessionDocument, oturumun veritabanındaki hâli.
//
// _id doğrudan jetonun SHA-256 özütü. Böylece arama birincil index üzerinden
// gidiyor ve ayrı bir index gerekmiyor (design → karar 2).
type sessionDocument struct {
	ID        string         `bson:"_id"`
	UserID    string         `bson:"userId"`
	FamilyID  string         `bson:"familyId"`
	UsedAt    *bson.DateTime `bson:"usedAt"`
	ExpiresAt bson.DateTime  `bson:"expiresAt"`
	CreatedAt bson.DateTime  `bson:"createdAt"`
}

func (d sessionDocument) toDomain() domain.Session {
	s := domain.Session{
		ID:        d.ID,
		UserID:    d.UserID,
		FamilyID:  d.FamilyID,
		ExpiresAt: d.ExpiresAt.Time(),
		CreatedAt: d.CreatedAt.Time(),
	}
	if d.UsedAt != nil {
		an := d.UsedAt.Time()
		s.UsedAt = &an
	}
	return s
}

// SessionRepository, oturum kayıtlarının MongoDB uyarlaması.
type SessionRepository struct {
	col *mongo.Collection
}

func NewSessionRepository(db *mongo.Database) *SessionRepository {
	return &SessionRepository{col: db.Collection(SessionsCollection)}
}

func (r *SessionRepository) Create(ctx context.Context, s domain.Session) error {
	doc := sessionDocument{
		ID:        s.ID,
		UserID:    s.UserID,
		FamilyID:  s.FamilyID,
		ExpiresAt: bson.NewDateTimeFromTime(s.ExpiresAt),
		CreatedAt: bson.NewDateTimeFromTime(s.CreatedAt),
	}
	if s.UsedAt != nil {
		an := bson.NewDateTimeFromTime(*s.UsedAt)
		doc.UsedAt = &an
	}

	if _, err := r.col.InsertOne(ctx, doc); err != nil {
		// Jeton özütü hataya YAZILMIYOR (ADR-0027 kural 24).
		return apperr.Unknown(fmt.Errorf("oturum yazılamadı: %w", err))
	}
	return nil
}

// FindByID, jeton özütüne göre arar.
//
// SÜRESİ GEÇMİŞ KAYIT DA DÖNÜYOR, sorguda elenmiyor. Elenseydi süresi geçmiş
// bir jeton ile hiç var olmamış bir jeton aynı cevaba düşerdi; oysa çağıran
// taraf "süresi geçti" ile "yeniden kullanıldı" durumlarını ayırt etmek
// zorunda — ikincisi hırsızlık işareti ve bütün oturumları düşürüyor
// (ADR-0029). Sönme kararını domain.Session.IsExpired veriyor.
func (r *SessionRepository) FindByID(ctx context.Context, id string) (domain.Session, error) {
	var doc sessionDocument
	if err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&doc); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Session{}, errSessionNotFound()
		}
		return domain.Session{}, apperr.Unknown(
			fmt.Errorf("oturum aranamadı: %w", err))
	}
	return doc.toDomain(), nil
}

// MarkUsed, kaydı "kullanıldı" olarak işaretler.
//
// Koşul `usedAt: nil` taşıyor: iki istek aynı anda gelirse yalnız biri
// işaretleyebiliyor, ikincisi "bulunamadı" alıyor. Bu koşul olmasaydı iki
// eşzamanlı yenileme de başarılı olurdu ve rotasyonun anlamı kalmazdı.
func (r *SessionRepository) MarkUsed(ctx context.Context, id string, at time.Time) error {
	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": id, "usedAt": nil},
		bson.M{"$set": bson.M{"usedAt": bson.NewDateTimeFromTime(at)}},
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("oturum işaretlenemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		return errSessionNotFound()
	}
	return nil
}

func (r *SessionRepository) Delete(ctx context.Context, id string) error {
	res, err := r.col.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return apperr.Unknown(fmt.Errorf("oturum silinemedi: %w", err))
	}
	if res.DeletedCount == 0 {
		return errSessionNotFound()
	}
	return nil
}

// DeleteAllForUser, bir kullanıcının bütün oturumlarını siler.
//
// Jeton hırsızlığı tespit edildiğinde çağrılıyor. Sorgu userId ile çalışıyor;
// hangi kayıtların silineceğine istemci karar vermiyor (ADR-0012).
func (r *SessionRepository) DeleteAllForUser(ctx context.Context, userID string) (int, error) {
	res, err := r.col.DeleteMany(ctx, bson.M{"userId": userID})
	if err != nil {
		return 0, apperr.Unknown(fmt.Errorf("oturumlar silinemedi: %w", err))
	}
	return int(res.DeletedCount), nil
}

// SessionIndexes, bu koleksiyonun index'leri.
//
// TTL index YALNIZ YER TEMİZLİYOR, sönmeyi o sağlamıyor. MongoDB'nin
// temizleyicisi yaklaşık altmış saniyede bir koşuyor; sönme ona bırakılsaydı
// süresi geçmiş bir oturum o aralıkta geçerli kalırdı. Sönme kararı
// domain.Session.IsExpired'da, sahte saatle test edilebilir yerde
// (design → karar 14).
func SessionIndexes() mongodb.IndexSet {
	return mongodb.IndexSet{
		Collection: SessionsCollection,
		Models: []mongo.IndexModel{
			{
				Keys: bson.D{{Key: "expiresAt", Value: 1}},
				Options: options.Index().
					SetExpireAfterSeconds(0).
					SetName("expiresAt_ttl"),
			},
			{
				// Hırsızlık tespitinde bütün oturumları silen sorgu bunu
				// kullanıyor.
				Keys:    bson.D{{Key: "userId", Value: 1}},
				Options: options.Index().SetName("userId"),
			},
		},
	}
}

func errSessionNotFound() error {
	return apperr.NotFound("session.not_found", "oturum bulunamadı")
}
