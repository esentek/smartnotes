// ROL:     DRIVEN ADAPTER
//          application/verification_repository.go'daki
//          VerificationRepository outbound port'unu MongoDB ile karşılar.
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"smartnots/modules/identity/internal/domain"
	"smartnots/pkg/apperr"
	"smartnots/pkg/mongodb"
)

// VerificationsCollection, doğrulama koleksiyonunun adı.
const VerificationsCollection = "email_verifications"

// verificationDocument, doğrulama kaydının veritabanındaki hâli.
//
// _id ADRES VE AMAÇ BİRLİKTE. Bu bir tercih değil, kuralın zorlanma biçimi:
// "adres ve amaç başına tek açık kod" kuralı veri modeliyle sağlanıyor,
// kodla değil. Aynı adres ve amaç için ikinci kez kod istendiğinde aynı
// _id'ye yazılıyor ve eski kod kayboluyor; ÖTEKİ amacın kodu yerinde kalıyor
// (ADR-0030).
//
// Email ve Purpose AYRICA saklanıyor. _id'yi geri ayrıştırmak gerekmesin
// diye: ayrıştırma, adres içinde ayraç karakteri geçtiğinde sessizce yanlış
// sonuç verebilirdi.
type verificationDocument struct {
	ID        string        `bson:"_id"`
	Email     string        `bson:"email"`
	Purpose   string        `bson:"purpose"`
	CodeHash  string        `bson:"codeHash"`
	Attempts  int           `bson:"attempts"`
	ExpiresAt bson.DateTime `bson:"expiresAt"`
	CreatedAt bson.DateTime `bson:"createdAt"`
}

func (d verificationDocument) toDomain() domain.Verification {
	return domain.Verification{
		Email:     d.Email,
		Purpose:   d.Purpose,
		CodeHash:  d.CodeHash,
		Attempts:  d.Attempts,
		ExpiresAt: d.ExpiresAt.Time(),
		CreatedAt: d.CreatedAt.Time(),
	}
}

// verificationID, adres ve amaçtan kaydın kimliğini kurar.
//
// AMAÇ ÖNDE. Ayraç olarak iki nokta kullanılıyor ve amaç sabit bir kümeden
// geliyor, yani iki nokta içermiyor. Adres içinde iki nokta geçse bile
// kimlik yine tek ve kararlı: ayrıştırma yapılmıyor, yalnız anahtar
// üretiliyor.
func verificationID(email, purpose string) string {
	return purpose + ":" + email
}

// VerificationRepository, doğrulama kayıtlarının MongoDB uyarlaması.
type VerificationRepository struct {
	col *mongo.Collection
}

func NewVerificationRepository(db *mongo.Database) *VerificationRepository {
	return &VerificationRepository{col: db.Collection(VerificationsCollection)}
}

// Upsert, kaydı yazar; aynı adrese ait kayıt varsa üzerine yazar.
//
// Deneme sayacı da sıfırlanıyor: yeni kod yeni bir başlangıç. Sıfırlanmasaydı
// bir adres için beş yanlış deneme yapan kullanıcı yeni kod isteyince de
// hemen kilitli kalırdı.
func (r *VerificationRepository) Upsert(ctx context.Context, v domain.Verification) error {
	_, err := r.col.UpdateOne(ctx,
		bson.M{"_id": verificationID(v.Email, v.Purpose)},
		bson.M{"$set": bson.M{
			"email":     v.Email,
			"purpose":   v.Purpose,
			"codeHash":  v.CodeHash,
			"attempts":  v.Attempts,
			"expiresAt": bson.NewDateTimeFromTime(v.ExpiresAt),
			"createdAt": bson.NewDateTimeFromTime(v.CreatedAt),
		}},
		options.UpdateOne().SetUpsert(true),
	)
	if err != nil {
		// Kod özütü ve adres hataya YAZILMIYOR (ADR-0027 kural 24).
		return apperr.Unknown(fmt.Errorf("doğrulama kaydı yazılamadı: %w", err))
	}
	return nil
}

// Find, adres ve amaca göre arar.
//
// Süresi geçmiş kayıt da dönüyor; sönme kararını domain.Verification veriyor.
// Böylece "süresi doldu" ile "hiç kod istenmemiş" ayrı kalıyor ve kullanıcıya
// doğru şey söylenebiliyor.
func (r *VerificationRepository) Find(
	ctx context.Context, email, purpose string,
) (domain.Verification, error) {
	var doc verificationDocument
	filter := bson.M{"_id": verificationID(email, purpose)}
	if err := r.col.FindOne(ctx, filter).Decode(&doc); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Verification{}, errVerificationNotFound()
		}
		return domain.Verification{}, apperr.Unknown(
			fmt.Errorf("doğrulama kaydı aranamadı: %w", err))
	}
	return doc.toDomain(), nil
}

// IncrementAttempts, yanlış deneme sayacını bir arttırır.
//
// $inc kullanılıyor, "oku-arttır-yaz" değil: eşzamanlı denemeler sayacı
// kaçırmasın. Kaçırsaydı saldırgan paralel istekle beş sınırını aşabilirdi.
func (r *VerificationRepository) IncrementAttempts(
	ctx context.Context, email, purpose string,
) error {
	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": verificationID(email, purpose)},
		bson.M{"$inc": bson.M{"attempts": 1}},
	)
	if err != nil {
		return apperr.Unknown(
			fmt.Errorf("deneme sayacı arttırılamadı: %w", err))
	}
	if res.MatchedCount == 0 {
		return errVerificationNotFound()
	}
	return nil
}

// Delete, kaydı siler. Kayıt yoksa hata DEĞİL: silmenin amacı kaydın
// olmaması ve o sonuç zaten sağlanmış.
func (r *VerificationRepository) Delete(
	ctx context.Context, email, purpose string,
) error {
	filter := bson.M{"_id": verificationID(email, purpose)}
	if _, err := r.col.DeleteOne(ctx, filter); err != nil {
		return apperr.Unknown(fmt.Errorf("doğrulama kaydı silinemedi: %w", err))
	}
	return nil
}

// VerificationIndexes, bu koleksiyonun index'leri.
//
// TTL yalnız yer temizliyor; sönme kararı domain tarafında
// (design → karar 14).
func VerificationIndexes() mongodb.IndexSet {
	return mongodb.IndexSet{
		Collection: VerificationsCollection,
		Models: []mongo.IndexModel{
			{
				Keys: bson.D{{Key: "expiresAt", Value: 1}},
				Options: options.Index().
					SetExpireAfterSeconds(0).
					SetName("expiresAt_ttl"),
			},
		},
	}
}

func errVerificationNotFound() error {
	return apperr.NotFound("verification.not_found",
		"doğrulama kaydı bulunamadı")
}
