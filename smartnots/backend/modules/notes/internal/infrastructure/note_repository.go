// ROL:     DRIVEN ADAPTER
//          application/note_repository.go'daki NoteRepository outbound
//          port'unu MongoDB ile karşılar.
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"strings"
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

	// Annotations GÖMÜLÜ (ADR-0011). Ayrı koleksiyon yok: not
	// açıldığında hepsi birlikte okunuyor ve not silinince birlikte
	// gidiyor — tek `deleteOne` yeterli, transaction gerekmiyor.
	Annotations []domain.Annotation `bson:"annotations,omitempty"`

	// Sources, notun kaynakları.
	//
	// ESKİ `sourceUrl` ALANI HÂLÂ OKUNUYOR (yukarıdaki alan): tek
	// alanlı sürümden kalan kayıtlar var ve onların kaynağı
	// kaybolmamalı. Okurken listeye çevriliyor; listeye ilk yazma
	// anında eski alan temizleniyor (07 design → karar 18).
	Sources []domain.Source `bson:"sources,omitempty"`
}

// noteWrite, yazma biçimi. Okumadan AYRI, çünkü yazarken gövde her
// zaman belge; ham değer yalnız okuma tarafının derdi.
type noteWrite struct {
	UserID  string          `bson:"userId"`
	TopicID string          `bson:"topicId"`
	Title   string          `bson:"title"`
	Body    domain.Document `bson:"body"`

	// Sources, notun kaynakları. Eski tek alanlı `sourceUrl` YENİ
	// kayda hiç yazılmıyor; okuma tarafı onu yalnız eski kayıtlar
	// için tanıyor (07 design → karar 18).
	Sources   []domain.Source `bson:"sources,omitempty"`
	Status    string          `bson:"status"`
	UpdatedAt time.Time       `bson:"updatedAt"`

	// Yeni not açıklamasız doğuyor; alan `omitempty` ile hiç
	// yazılmıyor ve okuma tarafı `nil` diziyi boş olarak görüyor.
	Annotations []domain.Annotation `bson:"annotations,omitempty"`
}

func (d noteDocument) toDomain() domain.Note {
	return domain.Note{
		ID:          d.ID.Hex(),
		UserID:      d.UserID,
		TopicID:     d.TopicID,
		Title:       d.Title,
		Sources:     domain.SourcesFromLegacy(d.Sources, d.SourceURL),
		Body:        d.body(),
		Status:      domain.ReadingStatus(d.Status),
		Annotations: d.Annotations,
	}
}

// govde, ham `body` alanını belgeye çevirir.
//
// Çözülemeyen değer BOŞ BELGEYE düşüyor, hata değil: tek bir bozuk
// kayıt yüzünden listenin tamamının okunamaması, kullanıcının bütün
// notlarını kaybetmesi gibi görünürdü.
func (d noteDocument) body() domain.Document {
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
//
// ARAMA SATIRLARI BURADAN YAZILIYOR, application katmanından değil
// (design → karar 7). Sebep: application bir gün yeni bir yazma yolu
// açarsa oradaki çağrıyı unutabilir; depo metodunun kendisi tek geçiş
// noktası.
type NoteRepository struct {
	col    *mongo.Collection
	search *SearchIndex
	now    func() time.Time
}

func NewNoteRepository(db *mongo.Database) *NoteRepository {
	return &NoteRepository{
		col:    db.Collection(NotesCollection),
		search: NewSearchIndex(db),
		now:    time.Now,
	}
}

// aramaTazele, notun bütün arama satırlarını notun O ANKİ hâlinden
// yeniden yazar.
//
// NOTU YENİDEN OKUYOR ve bu bilinçli. Yedi ayrı yazma yolu var (gövde,
// ad, açıklama ekleme, halka ekleme/değiştirme/silme, not oluşturma) ve
// her biri satırın metnini kendi elindeki parçadan hesaplasaydı yedi
// ayrı hesap olurdu — biri yanlış olduğunda arama sessizce eksik
// çalışırdı. Buradan geçince hesap tek.
//
// Bedeli bir fazladan okuma: tek belge, oto-kayıt başına bir kez. Ölçüsü
// kullanıcının yazmayı bırakmasından 1,2 saniye sonra bir kez, yani
// dakikada birkaç.
//
// HATA YUTULMUYOR. Satır yazılamazsa çağıran hata görüyor; gövde o anda
// kaydedilmiş oluyor ve oto-kayıt bir sonraki geçişte satırı da yazıyor
// (design → karar 13).
func (r *NoteRepository) refreshSearch(
	ctx context.Context, userID, id string,
) error {
	n, err := r.FindByID(ctx, userID, id)
	if err != nil {
		return err
	}
	return r.writeSearch(ctx, userID, id, n)
}

// aramaYaz, ELDEKİ nottan satırları yazar.
//
// `aramaTazele`'den ayrı: yeniden kurma betiği bütün notları tek
// imleçten okuyor ve her not için yeniden okuma yapmasının anlamı yok.
// İki çağıran da aynı gövdeyi kullanıyor, yani satırların nasıl
// üretildiği tek yerde (design → karar 14).
func (r *NoteRepository) writeSearch(
	ctx context.Context, userID, id string, n domain.Note,
) error {
	if err := r.search.Put(ctx, domain.SearchRow{
		UserID: userID,
		NoteID: id,
		Kind:   domain.SearchKindTitle,
		Text:   n.Title,
	}); err != nil {
		return err
	}

	if err := r.search.Put(ctx, domain.SearchRow{
		UserID: userID,
		NoteID: id,
		Kind:   domain.SearchKindBody,
		Text:   domain.PlainText(n.Body),
	}); err != nil {
		return err
	}

	remaining := make([]string, 0, len(n.Annotations))
	for _, a := range n.Annotations {
		remaining = append(remaining, a.ID)

		if err := r.search.Put(ctx, domain.SearchRow{
			UserID:       userID,
			NoteID:       id,
			Kind:         domain.SearchKindAnnotation,
			AnnotationID: a.ID,
			Text:         domain.AnnotationSearchText(a),
		}); err != nil {
			return err
		}
	}

	// İşareti kalkan açıklamaların satırları gidiyor. Liste boşsa
	// notun bütün açıklama satırları siliniyor — doğrusu da bu.
	return r.search.PruneAnnotations(ctx, userID, id, remaining)
}

// RebuildSearch, BÜTÜN notların arama satırlarını baştan üretir ve kaç
// satır yazdığını döner.
//
// İki işi var (design → karar 8):
//
//   - Geçiş: 09 öncesinde yazılmış notların hiç satırı yok, aramada
//     görünmezler. Bu komut onları bir kerede dolduruyor.
//   - Onarım: satırlar notlarla ayrı düşerse düzeltme yolu. Ayrı
//     koleksiyonun bedeli bu komutla ödeniyor.
//
// ÖNCE HEPSİNİ SİLİYOR, sonra yazıyor. Satır satır karşılaştırıp yalnız
// farkı yazmak daha zarif olurdu ama bu komut elle, bilerek çalışıyor;
// basit ve apaçık doğru olması, zarif olmasından önemli. Yan etkisi:
// komut koşarken arama eksik sonuç veriyor.
//
// Bütün HESAPLARI tarıyor — tek kullanıcılı kurulumda da birden fazla
// hesap olabiliyor ve biri atlanırsa o hesabın aramasını hiç
// çalışmıyor sanırdı.
func (r *NoteRepository) RebuildSearch(ctx context.Context) (int, error) {
	if _, err := r.search.col.DeleteMany(ctx, bson.M{}); err != nil {
		return 0, apperr.Unknown(
			fmt.Errorf("eski arama satırları silinemedi: %w", err))
	}

	cur, err := r.col.Find(ctx, bson.M{})
	if err != nil {
		return 0, apperr.Unknown(fmt.Errorf("notlar okunamadı: %w", err))
	}
	defer func() { _ = cur.Close(ctx) }()

	written := 0
	for cur.Next(ctx) {
		var doc noteDocument
		if err := cur.Decode(&doc); err != nil {
			return written, apperr.Unknown(
				fmt.Errorf("not çözülemedi: %w", err))
		}

		n := doc.toDomain()
		id := doc.ID.Hex()

		if err := r.writeSearch(ctx, doc.UserID, id, n); err != nil {
			return written, err
		}

		// Sayı SATIR sayısı, not sayısı değil: komutun çıktısı
		// "koleksiyonda ne var" sorusuna cevap vermeli.
		written += r.rowCount(n)
	}
	if err := cur.Err(); err != nil {
		return written, apperr.Unknown(
			fmt.Errorf("notlar taranamadı: %w", err))
	}
	return written, nil
}

// satirSayisi, bir nottan kaç satır doğduğunu söyler.
//
// Boş metinli satır YAZILMIYOR (SearchIndex.Put), bu yüzden sayım da
// boşları atlıyor — yoksa çıktı koleksiyondaki gerçek sayıdan fazla
// görünürdü.
func (r *NoteRepository) rowCount(n domain.Note) int {
	count := 0
	if strings.TrimSpace(n.Title) != "" {
		count++
	}
	if strings.TrimSpace(domain.PlainText(n.Body)) != "" {
		count++
	}
	for _, a := range n.Annotations {
		if strings.TrimSpace(domain.AnnotationSearchText(a)) != "" {
			count++
		}
	}
	return count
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
		Sources:   assignID(n.Sources),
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

	// Not YAZILDIKTAN sonra arama satırları. Önce satır yazılsaydı
	// henüz kimliği olmayan bir nota satır bağlanırdı.
	if err := r.refreshSearch(ctx, n.UserID, id.Hex()); err != nil {
		return "", err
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
	if err := r.set(ctx, userID, id, bson.M{"title": title}, "not adı"); err != nil {
		return err
	}
	return r.refreshSearch(ctx, userID, id)
}

// UpdateBody, notun gövdesini değiştirir.
// UpdateBody, gövdeyi yazar ve işareti kalkan açıklamaları çıkarır.
//
// TEK `updateOne`: `$set` gövdeyi, `$pull` giden açıklamaları. İkisi
// ayrı çağrı olsaydı araya bir hata girdiğinde gövde yeni, açıklamalar
// eski kalırdı ve bu projede transaction yok (ADR-0010, ADR-0011).
//
// `$pull` kullanılıyor, diziyi yeniden yazmak DEĞİL: oto-kayıt 1,2
// saniyede bir geçiyor ve bu çağrının okuduğu diziden sonra eklenen bir
// halka, geri yazılan eski diziyle silinirdi.
func (r *NoteRepository) UpdateBody(
	ctx context.Context, userID, id string,
	body domain.Document, removedAnnotationIDs []string,
) error {
	if len(removedAnnotationIDs) == 0 {
		if err := r.set(
			ctx, userID, id, bson.M{"body": body}, "not gövdesi",
		); err != nil {
			return err
		}
		return r.refreshSearch(ctx, userID, id)
	}

	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return application.ErrNoteNotFound()
	}

	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": oid, "userId": userID},
		bson.M{
			"$set":  bson.M{"body": body, "updatedAt": r.now().UTC()},
			"$pull": bson.M{"annotations": bson.M{"id": bson.M{"$in": removedAnnotationIDs}}},
		},
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("not gövdesi güncellenemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		return application.ErrNoteNotFound()
	}
	return r.refreshSearch(ctx, userID, id)
}

// UpdateSourceURL, notun kaynak linkini değiştirir.
//
// Boş dize geçerli bir değer: kullanıcı kaynağı tamamen kaldırabiliyor.
// AddSource, nota kaynak ekler.
//
// OKU-SONRA-YAZ. Tek bir `$push` daha kısa olurdu ama iki şey birden
// gerekiyor: sınırı kontrol etmek ve eski `sourceUrl` alanını listeye
// taşımak. İkisi de listenin o anki hâlini bilmeyi gerektiriyor.
//
// Eşzamanlı iki ekleme birini kaybedebilir; bu projede tek kullanıcı
// kendi notuna bakıyor ve kaynak ekleme saniyede bir geçen bir yol
// değil (ADR-0010).
func (r *NoteRepository) AddSource(
	ctx context.Context, userID, id string, s domain.Source,
) (domain.Source, error) {
	current, err := r.sources(ctx, userID, id)
	if err != nil {
		return domain.Source{}, err
	}

	if len(current) >= domain.MaxSources {
		return domain.Source{}, domain.ErrTooManySources
	}

	s.ID = bson.NewObjectID().Hex()
	updated := append(current, s)

	if err := r.writeSources(ctx, userID, id, updated); err != nil {
		return domain.Source{}, err
	}
	return s, nil
}

// RemoveSource, kaynağı listeden çıkarır.
func (r *NoteRepository) RemoveSource(
	ctx context.Context, userID, id, sourceID string,
) error {
	current, err := r.sources(ctx, userID, id)
	if err != nil {
		return err
	}

	rest := make([]domain.Source, 0, len(current))
	for _, s := range current {
		if s.ID != sourceID {
			rest = append(rest, s)
		}
	}

	if len(rest) == len(current) {
		return domain.ErrSourceNotFound
	}
	return r.writeSources(ctx, userID, id, rest)
}

// kaynaklar, notun o anki kaynak listesi.
//
// Eski tek alanlı `sourceUrl` burada listeye çevriliyor, yani
// çağıranlar onu hiç görmüyor.
func (r *NoteRepository) sources(
	ctx context.Context, userID, id string,
) ([]domain.Source, error) {
	n, err := r.FindByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	return n.Sources, nil
}

// kaynaklariYaz, listeyi yazar ve ESKİ ALANI TEMİZLER.
//
// `$unset` aynı güncellemede: eski alan kalsaydı okuma tarafındaki
// çevirici onu bir daha hiç kullanmayacak olsa da kayıtta iki ayrı
// doğru kaynak bilgisi dururdu.
func (r *NoteRepository) writeSources(
	ctx context.Context, userID, id string, rows []domain.Source,
) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return apperr.NotFound("note.not_found", "Not bulunamadı.")
	}

	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": oid, "userId": userID},
		bson.M{
			"$set":   bson.M{"sources": rows, "updatedAt": r.now().UTC()},
			"$unset": bson.M{"sourceUrl": ""},
		},
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("kaynaklar yazılamadı: %w", err))
	}
	if res.MatchedCount == 0 {
		return apperr.NotFound("note.not_found", "Not bulunamadı.")
	}
	return nil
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

	// Not gitti, aranabilir metni de gidiyor. Kalsaydı arama silinmiş
	// bir notu sonuç olarak gösterirdi.
	return r.search.DeleteByNote(ctx, userID, id)
}

// --- Açıklama ---
//
// Hepsi GÖMÜLÜ dizide çalışıyor: açıklama notun dokümanının içinde
// (ADR-0011). Her filtre `userId` TAŞIYOR — yalnız `_id` ile sorgulamak
// başka hesabın notuna yazmak demek olurdu (ADR-0012'nin en sık ihlal
// edilen yeri).
//
// Dizinin TAMAMI hiçbir yerde yeniden yazılmıyor; her işlem `$push`,
// `$pull` ya da konumsal `$set`. Diziyi yeniden yazmak, aynı anda
// geçen bir gövde kaydının ya da başka bir halka eklemenin sonucunu
// silerdi — oto-kayıt 1,2 saniyede bir çalıştığı için bu gerçek bir
// senaryo (07 design → karar 10).

// AddAnnotation, nota yeni bir açıklama kaydı ekler.
//
// Sınır `$expr` ile SUNUCUDA kontrol ediliyor, önce okuyup sonra
// yazarak değil: okuma ile yazma arasına ikinci bir ekleme girerse
// sınır aşılırdı.
func (r *NoteRepository) AddAnnotation(
	ctx context.Context, userID, noteID, selectedText string,
) (string, error) {
	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		return "", application.ErrNoteNotFound()
	}

	// Kimlik BURADA üretiliyor: biçimi veritabanının kimlik biçimi ve
	// domain onu bilmiyor (ADR-0005).
	a := domain.Annotation{
		ID:           bson.NewObjectID().Hex(),
		SelectedText: selectedText,
	}

	res, err := r.col.UpdateOne(ctx,
		bson.M{
			"_id":    oid,
			"userId": userID,
			"$expr": bson.M{"$lt": bson.A{
				bson.M{"$size": bson.M{"$ifNull": bson.A{"$annotations", bson.A{}}}},
				domain.MaxAnnotationsPerNote,
			}},
		},
		bson.M{
			"$push": bson.M{"annotations": a},
			"$set":  bson.M{"updatedAt": r.now().UTC()},
		},
	)
	if err != nil {
		return "", apperr.Unknown(fmt.Errorf("açıklama eklenemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		// İki sebep olabilir: not yok/başkasının, ya da sınır dolu.
		// AYIRT ETMEK İÇİN okuyoruz — ama yalnız hata yolunda, yani
		// mutlu yolda fazladan sorgu yok.
		return "", r.addAnnotationNedeni(ctx, userID, noteID)
	}

	// Yalnız işaretli cümlesi olan, hiç halkası olmayan açıklama da
	// aranabilir: kullanıcı bir cümleyi işaretlemiş ve o cümle
	// aramada bulunmalı.
	if err := r.refreshSearch(ctx, userID, noteID); err != nil {
		return "", err
	}
	return a.ID, nil
}

// addAnnotationNedeni, eklemenin neden tutmadığını söyler.
func (r *NoteRepository) addAnnotationNedeni(
	ctx context.Context, userID, noteID string,
) error {
	n, err := r.FindByID(ctx, userID, noteID)
	if err != nil {
		// Not yok ya da başkasının: olduğu gibi dönüyor (404).
		return err
	}
	if len(n.Annotations) >= domain.MaxAnnotationsPerNote {
		return application.ErrTooManyAnnotations()
	}
	// Buraya düşmek beklenmez; sessiz başarı dönmek yerine görünür
	// olsun.
	return apperr.Unknown(errors.New("açıklama eklenemedi: sebep bilinmiyor"))
}

// HALKA İŞLEMLERİ ÖNCE OKUYOR, sonra yazıyor. Sebebi deneyle bulundu:
// gerçek MongoDB'ye karşı koşan testler iki şeyi gösterdi.
//
//  1. `ModifiedCount` BİLGİ TAŞIMIYOR. Her yazma `updatedAt` alanını da
//     değiştiriyor, yani dizide hiçbir şey olmasa bile sayı 1 dönüyor.
//     "Halka bulunamadı" ve "sınır doldu" kontrolleri bu sayıya
//     dayanıyordu ve HİÇ çalışmıyorlardı.
//
//  2. Boş diziye konumsal yazma HATA veriyor: "The path
//     'annotations.0.turns' must exist in the document in order to
//     apply array updates."
//
// Okuma ayrıca `FindByID`'nin sahiplik filtresini ve 404 davranışını
// hazır getiriyor, ve hangi şeyin bulunamadığını (not · açıklama ·
// halka) kesin söylüyor.
//
// Bedeli işlem başına bir fazladan sorgu. Kabul edilebilir: bunlar
// kullanıcının tek tek yaptığı işler, oto-kayıt gibi saniyede bir
// geçen bir yol değil.
//
// Yazma yine KONUMSAL (`arrayFilters`): dizinin tamamı yeniden
// yazılmıyor, yoksa araya giren bir gövde kaydının sonucu silinirdi
// (07 design → karar 10).

// aciklamaBul, notu okur ve açıklamayı bulur.
func (r *NoteRepository) findAnnotation(
	ctx context.Context, userID, noteID, annotationID string,
) (domain.Annotation, error) {
	n, err := r.FindByID(ctx, userID, noteID)
	if err != nil {
		return domain.Annotation{}, err
	}
	for _, a := range n.Annotations {
		if a.ID == annotationID {
			return a, nil
		}
	}
	return domain.Annotation{}, application.ErrAnnotationNotFound()
}

// AddTag, açıklamaya etiket takar.
//
// OKU-SONRA-YAZ. `$addToSet` tek işlemde hem tekilliği hem eklemeyi
// yapardı ama sınırı kontrol edemezdi: dizinin o anki uzunluğunu
// bilmek gerekiyor.
//
// Eşzamanlı iki ekleme birini kaybedebilir; bu projede tek kullanıcı
// kendi notuna bakıyor ve etiket takmak saniyede bir geçen bir yol
// değil (ADR-0010).
func (r *NoteRepository) AddTag(
	ctx context.Context, userID, noteID, annotationID, tag string,
) error {
	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		return application.ErrNoteNotFound()
	}

	a, err := r.findAnnotation(ctx, userID, noteID, annotationID)
	if err != nil {
		return err
	}

	// ZATEN TAKILIYSA SESSİZCE ÇIKILIYOR: kullanıcının istediği sonuç
	// zaten duruyor, hata göstermek gereksiz bir engel olurdu.
	for _, current := range a.Tags {
		if current == tag {
			return nil
		}
	}

	if len(a.Tags) >= domain.MaxTagsPerAnnotation {
		return application.ErrTooManyTags()
	}

	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": oid, "userId": userID, "annotations.id": annotationID},
		bson.M{
			"$push": bson.M{"annotations.$[a].tags": tag},
			"$set":  bson.M{"updatedAt": r.now().UTC()},
		},
		options.UpdateOne().SetArrayFilters([]any{bson.M{"a.id": annotationID}}),
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("etiket takılamadı: %w", err))
	}
	if res.MatchedCount == 0 {
		return application.ErrAnnotationNotFound()
	}
	return nil
}

// RemoveTag, etiketi açıklamadan çıkarır.
//
// `$pull` TEK İŞLEMDE yapıyor: diziyi yeniden yazmak, aynı anda
// eklenen bir etiketi kaybetmek demekti.
//
// Takılı olmayan bir etiketi çıkarmak HATA DEĞİL: istenen sonuç
// (etiket orada olmasın) zaten sağlanmış.
func (r *NoteRepository) RemoveTag(
	ctx context.Context, userID, noteID, annotationID, tag string,
) error {
	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		return application.ErrNoteNotFound()
	}

	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": oid, "userId": userID, "annotations.id": annotationID},
		bson.M{
			"$pull": bson.M{"annotations.$[a].tags": tag},
			"$set":  bson.M{"updatedAt": r.now().UTC()},
		},
		options.UpdateOne().SetArrayFilters([]any{bson.M{"a.id": annotationID}}),
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("etiket çıkarılamadı: %w", err))
	}
	if res.MatchedCount == 0 {
		return application.ErrAnnotationNotFound()
	}
	return nil
}

// AddTurn, bir ipliğin sonuna halka ekler.
func (r *NoteRepository) AddTurn(
	ctx context.Context, userID, noteID, annotationID string,
	payload domain.Document,
) (string, error) {
	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		return "", application.ErrNoteNotFound()
	}

	a, err := r.findAnnotation(ctx, userID, noteID, annotationID)
	if err != nil {
		return "", err
	}
	if len(a.Turns) >= domain.MaxTurnsPerAnnotation {
		return "", application.ErrTooManyTurns()
	}

	// Kimlik ve sıra numarası BURADA. Numara dizinin uzunluğu değil, en
	// büyüğün bir fazlası: ortadaki halka silindikten sonra yeni halka
	// silinenin numarasını alırsa numara bir halkayı tek başına
	// işaret etmez.
	t := domain.Turn{
		ID:      bson.NewObjectID().Hex(),
		Seq:     domain.NextTurnSeq(a),
		Kind:    domain.TurnKindFree,
		Payload: payload,
	}

	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": oid, "userId": userID, "annotations.id": annotationID},
		bson.M{
			"$push": bson.M{"annotations.$[a].turns": t},
			"$set":  bson.M{"updatedAt": r.now().UTC()},
		},
		options.UpdateOne().SetArrayFilters([]any{bson.M{"a.id": annotationID}}),
	)
	if err != nil {
		return "", apperr.Unknown(fmt.Errorf("halka eklenemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		return "", application.ErrAnnotationNotFound()
	}

	if err := r.refreshSearch(ctx, userID, noteID); err != nil {
		return "", err
	}
	return t.ID, nil
}

// UpdateTurn, tek bir halkanın içeriğini değiştirir.
func (r *NoteRepository) UpdateTurn(
	ctx context.Context, userID, noteID, annotationID, turnID string,
	payload domain.Document,
) error {
	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		return application.ErrNoteNotFound()
	}

	// Halkanın VARLIĞI önce doğrulanıyor. Doğrulanmazsa konumsal yazma
	// ya sessizce hiçbir şey yapıyor ya da dizi hiç yoksa hata veriyor.
	a, err := r.findAnnotation(ctx, userID, noteID, annotationID)
	if err != nil {
		return err
	}
	if !hasTurn(a, turnID) {
		return application.ErrTurnNotFound()
	}

	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": oid, "userId": userID, "annotations.id": annotationID},
		bson.M{"$set": bson.M{
			"annotations.$[a].turns.$[t].payload": payload,
			"updatedAt":                           r.now().UTC(),
		}},
		options.UpdateOne().SetArrayFilters([]any{
			bson.M{"a.id": annotationID},
			bson.M{"t.id": turnID},
		}),
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("halka güncellenemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		return application.ErrAnnotationNotFound()
	}
	return r.refreshSearch(ctx, userID, noteID)
}

// DeleteTurn, bir ipliğin tek halkasını siler.
//
// Kalan halkaların `seq` değerlerine DOKUNULMUYOR: `$pull` yalnız o
// öğeyi çıkarıyor.
func (r *NoteRepository) DeleteTurn(
	ctx context.Context, userID, noteID, annotationID, turnID string,
) error {
	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		return application.ErrNoteNotFound()
	}

	a, err := r.findAnnotation(ctx, userID, noteID, annotationID)
	if err != nil {
		return err
	}
	if !hasTurn(a, turnID) {
		return application.ErrTurnNotFound()
	}

	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": oid, "userId": userID, "annotations.id": annotationID},
		bson.M{
			"$pull": bson.M{"annotations.$[a].turns": bson.M{"id": turnID}},
			"$set":  bson.M{"updatedAt": r.now().UTC()},
		},
		options.UpdateOne().SetArrayFilters([]any{bson.M{"a.id": annotationID}}),
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("halka silinemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		return application.ErrAnnotationNotFound()
	}

	// Son halkası silinen açıklama yalnız işaretli cümlesiyle kalıyor;
	// satır da o hâle dönüyor, silinmiyor.
	return r.refreshSearch(ctx, userID, noteID)
}

func hasTurn(a domain.Annotation, turnID string) bool {
	for _, t := range a.Turns {
		if t.ID == turnID {
			return true
		}
	}
	return false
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

// kimlikVer, kimliği olmayan kaynaklara kimlik üretir.
//
// KİMLİK ÜRETİMİ BURADA, domain'de değil: domain hiçbir şey import
// etmiyor ve kimliğin biçimi veritabanının seçimiyle geliyor
// (ADR-0005).
func assignID(in []domain.Source) []domain.Source {
	if len(in) == 0 {
		return nil
	}

	out := make([]domain.Source, 0, len(in))
	for _, s := range in {
		if s.ID == "" {
			s.ID = bson.NewObjectID().Hex()
		}
		out = append(out, s)
	}
	return out
}

// SetFormTurn, ipliğin dil notunu yazar: yoksa ekler, varsa tazeler.
//
// TAZELEME VAR OLAN HALKANIN ÜSTÜNE YAZIYOR, yenisini eklemiyor.
// Sebebi kullanıcının akışı: üç cevap sonra yapıştırıp sohbete devam
// edebiliyor, beş cevap sonra tekrar yapıştırabiliyor. Her yapıştırma
// yeni halka olsaydı aynı içerik iplikte iki kez dururdu.
//
// Halkanın KİMLİĞİ VE SIRA NUMARASI tazelemede değişmiyor: `seq` bir
// halkayı tek başına işaret eden kimlik ve kullanıcı ipliğin sırasını
// kendi düzenlemiş olabilir.
func (r *NoteRepository) SetFormTurn(
	ctx context.Context, userID, noteID, annotationID string,
	form domain.Form,
) (string, error) {
	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		return "", application.ErrNoteNotFound()
	}

	a, err := r.findAnnotation(ctx, userID, noteID, annotationID)
	if err != nil {
		return "", err
	}

	filtre := bson.M{"_id": oid, "userId": userID, "annotations.id": annotationID}

	if current := domain.FormTurn(a); current != nil {
		res, err := r.col.UpdateOne(ctx, filtre,
			bson.M{"$set": bson.M{
				"annotations.$[a].turns.$[t].form": form,
				"updatedAt":                        r.now().UTC(),
			}},
			options.UpdateOne().SetArrayFilters([]any{
				bson.M{"a.id": annotationID},
				bson.M{"t.id": current.ID},
			}),
		)
		if err != nil {
			return "", apperr.Unknown(fmt.Errorf("dil notu tazelenemedi: %w", err))
		}
		if res.MatchedCount == 0 {
			return "", application.ErrAnnotationNotFound()
		}
		if err := r.refreshSearch(ctx, userID, noteID); err != nil {
			return "", err
		}
		return current.ID, nil
	}

	if len(a.Turns) >= domain.MaxTurnsPerAnnotation {
		return "", application.ErrTooManyTurns()
	}

	t := domain.Turn{
		ID:   bson.NewObjectID().Hex(),
		Seq:  domain.NextTurnSeq(a),
		Kind: domain.TurnKindForm,
		Form: &form,
	}

	res, err := r.col.UpdateOne(ctx, filtre,
		bson.M{
			"$push": bson.M{"annotations.$[a].turns": t},
			"$set":  bson.M{"updatedAt": r.now().UTC()},
		},
		options.UpdateOne().SetArrayFilters([]any{bson.M{"a.id": annotationID}}),
	)
	if err != nil {
		return "", apperr.Unknown(fmt.Errorf("dil notu eklenemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		return "", application.ErrAnnotationNotFound()
	}

	if err := r.refreshSearch(ctx, userID, noteID); err != nil {
		return "", err
	}
	return t.ID, nil
}

// SetPartOrder, ipliğin parça sırasını yazar.
//
// ARAMA SATIRI TAZELENMİYOR: parça sırası bir düzen bilgisi, aranabilir
// metnin içeriği değişmiyor.
func (r *NoteRepository) SetPartOrder(
	ctx context.Context, userID, noteID, annotationID string,
	order []string,
) error {
	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		return application.ErrNoteNotFound()
	}

	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": oid, "userId": userID, "annotations.id": annotationID},
		bson.M{"$set": bson.M{
			"annotations.$[a].partOrder": order,
			"updatedAt":                  r.now().UTC(),
		}},
		options.UpdateOne().SetArrayFilters([]any{bson.M{"a.id": annotationID}}),
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("parça sırası yazılamadı: %w", err))
	}
	if res.MatchedCount == 0 {
		return application.ErrAnnotationNotFound()
	}
	return nil
}
