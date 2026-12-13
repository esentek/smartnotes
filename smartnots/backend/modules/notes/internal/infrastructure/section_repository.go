// ROL:     DRIVEN ADAPTER
//          application/section_repository.go'daki SectionRepository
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

// SectionsCollection, bölüm koleksiyonunun adı.
const SectionsCollection = "sections"

// sectionDocument, bölümün veritabanındaki hâli — OKUMA biçimi.
//
// Domain tipinden AYRI: domain MongoDB'yi bilmiyor, bson etiketi
// taşımıyor (ADR-0005, ADR-0010).
type sectionDocument struct {
	ID     bson.ObjectID `bson:"_id,omitempty"`
	UserID string        `bson:"userId"`
	NoteID string        `bson:"noteId"`
	Order  int           `bson:"order"`
	Title  string        `bson:"title"`

	// Body HAM OKUNUYOR, `noteDocument` ile aynı kalıpta. Bölümün hiç
	// dize gövdesi olmadı — bölüm 06-zengin-metin'den SONRA doğdu — ama
	// ham okumanın ikinci bir faydası var: çözülemeyen değer boş belgeye
	// düşüyor, hata değil. Tek bozuk kayıt bütün listeyi okunamaz
	// yapmıyor.
	Body bson.RawValue `bson:"body"`

	// Annotations GÖMÜLÜ — bölümün KENDİ kaydının içinde.
	//
	// Açıklama, gövdesinin bulunduğu kaydın içinde durur (10 design →
	// karar 2). Bu yüzden açıklamada "hangi gövdeye bağlı" diye bir alan
	// yok: soru yapıyla cevaplanıyor.
	Annotations []domain.Annotation `bson:"annotations,omitempty"`
}

// sectionWrite, YAZMA biçimi. Okumadan ayrı, çünkü yazarken gövde her
// zaman belge; ham değer yalnız okuma tarafının derdi.
type sectionWrite struct {
	UserID string          `bson:"userId"`
	NoteID string          `bson:"noteId"`
	Order  int             `bson:"order"`
	Title  string          `bson:"title"`
	Body   domain.Document `bson:"body"`

	// Yeni bölüm açıklamasız doğuyor; alan `omitempty` ile hiç
	// yazılmıyor ve okuma tarafı `nil` diziyi boş olarak görüyor.
	Annotations []domain.Annotation `bson:"annotations,omitempty"`
}

func (d sectionDocument) toDomain() domain.Section {
	return domain.Section{
		ID:          d.ID.Hex(),
		UserID:      d.UserID,
		NoteID:      d.NoteID,
		Order:       d.Order,
		Title:       d.Title,
		Body:        d.body(),
		Annotations: d.Annotations,
	}
}

// govde, ham `body` alanını belgeye çevirir.
//
// Çözülemeyen değer BOŞ BELGEYE düşüyor, hata değil — `noteDocument`
// ile aynı gerekçe.
func (d sectionDocument) body() domain.Document {
	if d.Body.Type != bson.TypeEmbeddedDocument {
		return domain.EmptyDocument()
	}

	var doc domain.Document
	if err := d.Body.Unmarshal(&doc); err != nil {
		return domain.EmptyDocument()
	}
	if doc.Type == "" {
		return domain.EmptyDocument()
	}
	return doc
}

// SectionRepository, bölüm kayıtlarının MongoDB uyarlaması.
//
// İKİ KOLEKSİYON TUTUYOR. `notlar` yalnız SAHİPLİK YOKLAMASI için:
// bölüm notun dışında yaşamıyor, yani her yazma önce "bu not var mı ve
// bu kullanıcının mı" diye soruyor.
//
// Yoklamayı handler'a bırakmak da mümkündü, ama o zaman her yeni
// handler'ın onu hatırlaması gerekirdi — ADR-0027'nin en sık ihlal
// edilen kuralı tam bu (kayıt sahipliği). Garantiyi port'un söz verdiği
// yerde tutmak, unutulmasını yapıyla engelliyor.
type SectionRepository struct {
	col   *mongo.Collection
	notes *mongo.Collection

	// arama, bölümün arama satırlarını yazan dizin.
	//
	// `NoteRepository` da aynısını tutuyor. Ayrı bir adaptör, çünkü
	// yalnız OKUYAN tarafı (`Search`) not deposuna eklenseydi notu
	// yazan her taklit o metodu da taşımak zorunda kalırdı
	// (09 design → karar 7).
	search *SearchIndex
}

func NewSectionRepository(db *mongo.Database) *SectionRepository {
	return &SectionRepository{
		col:    db.Collection(SectionsCollection),
		notes:  db.Collection(NotesCollection),
		search: NewSearchIndex(db),
	}
}

// aramaTazele, bölümün bütün arama satırlarını bölümün O ANKİ hâlinden
// yeniden yazar.
//
// BÖLÜMÜ YENİDEN OKUYOR, `NoteRepository.aramaTazele` ile aynı gerekçe:
// yedi ayrı yazma yolu var ve her biri satırın metnini kendi elindeki
// parçadan hesaplasaydı yedi ayrı hesap olurdu — biri yanlış olduğunda
// arama sessizce eksik çalışırdı.
//
// NOT ADI SATIRI YAZILMIYOR. Bölümün adı arama satırı üretmiyor: "not
// adı" kapsamı `note-search` spec'inde "yalnız ada bakar" diye
// bağlanmış ve bölüm adları oraya karışırsa o kapsam başka bir şey
// bulur hâle gelir.
//
// HATA YUTULMUYOR: satır yazılamazsa çağıran hata görüyor; gövde o anda
// kaydedilmiş oluyor ve oto-kayıt bir sonraki geçişte satırı da yazıyor.
func (r *SectionRepository) refreshSearch(
	ctx context.Context, userID, noteID, sectionID string,
) error {
	s, err := r.FindByID(ctx, userID, noteID, sectionID)
	if err != nil {
		return err
	}

	if err := r.search.Put(ctx, domain.SearchRow{
		UserID:    userID,
		NoteID:    noteID,
		SectionID: sectionID,
		Kind:      domain.SearchKindBody,
		Text:      domain.PlainText(s.Body),
	}); err != nil {
		return err
	}

	remaining := make([]string, 0, len(s.Annotations))
	for _, a := range s.Annotations {
		remaining = append(remaining, a.ID)

		if err := r.search.Put(ctx, domain.SearchRow{
			UserID:       userID,
			NoteID:       noteID,
			SectionID:    sectionID,
			Kind:         domain.SearchKindAnnotation,
			AnnotationID: a.ID,
			Text:         domain.AnnotationSearchText(a),
		}); err != nil {
			return err
		}
	}

	// İşareti kalkan açıklamaların satırları gidiyor. Bölüm kapsamlı
	// budama: notun ve öbür bölümlerin satırlarına dokunmuyor.
	return r.search.PruneSectionAnnotations(
		ctx, userID, noteID, sectionID, remaining)
}

// notSahibiMi, notun var olduğunu ve bu kullanıcıya ait olduğunu
// doğrular.
//
// Filtre KULLANICIYI DA taşıyor. Yalnız `_id` ile sorgulanırsa başka
// hesabın notuna bölüm eklenebilirdi (ADR-0012).
func (r *SectionRepository) notSahibiMi(
	ctx context.Context, userID, noteID string,
) error {
	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		// Biçimi bozuk kimlik "bulunamadı" sayılıyor: istemciye kimliğin
		// nasıl göründüğü hakkında bilgi verilmiyor.
		return application.ErrNoteNotFound()
	}

	n, err := r.notes.CountDocuments(ctx,
		bson.M{"_id": oid, "userId": userID},
		options.Count().SetLimit(1))
	if err != nil {
		return apperr.Unknown(fmt.Errorf("not doğrulanamadı: %w", err))
	}
	if n == 0 {
		return application.ErrNoteNotFound()
	}
	return nil
}

// Create, nota yeni bölüm yazar.
//
// SIRAYI DEPO VERİYOR: yeni bölüm var olanların sonuna ekleniyor.
// Çağıran taraf sıra göndermiyor.
//
// Sayımla yazma arasında bir yarış var: iki istek aynı anda gelirse
// ikisi de aynı sırayı alabilir. KABUL EDİLDİ, çünkü tek kullanıcı
// kendi notuna bölüm ekliyor ve bu saniyede bir geçen bir yol değil
// (ADR-0010, aynı gerekçe `AddSource` için de yazılı). Sonucu da
// onarılabilir: iki bölüm aynı sırada görünür, kullanıcı birini taşır.
//
// Sınır kontrolü de aynı sayımdan geliyor; ayrı bir tur atılmıyor.
func (r *SectionRepository) Create(
	ctx context.Context, userID, noteID string, s domain.Section,
) (string, error) {
	if err := r.notSahibiMi(ctx, userID, noteID); err != nil {
		return "", err
	}

	current, err := r.CountByNote(ctx, userID, noteID)
	if err != nil {
		return "", err
	}
	if err := domain.ValidateSectionCount(current); err != nil {
		return "", application.ErrTooManySections()
	}

	res, err := r.col.InsertOne(ctx, sectionWrite{
		UserID: userID,
		NoteID: noteID,
		Order:  current,
		Title:  s.Title,
		Body:   s.Body,
	})
	if err != nil {
		return "", apperr.Unknown(fmt.Errorf("bölüm yazılamadı: %w", err))
	}

	id, ok := res.InsertedID.(bson.ObjectID)
	if !ok {
		return "", apperr.Unknown(errors.New("bölüm kimliği okunamadı"))
	}
	return id.Hex(), nil
}

// ListByNote, notun bölümlerini sıraya göre döner — GÖVDESİZ.
//
// Projeksiyon `body` ve `annotations` alanlarını DIŞARIDA bırakıyor
// (10 design → karar 4). Gövdeler getirilse on bölümlü bir notta tek
// sayfayı çizmek on gövdeyi okumak olurdu.
//
// Index `{ userId, noteId, order }` hem filtreyi hem sıralamayı
// karşılıyor; sıralama belleğe alınmıyor.
func (r *SectionRepository) ListByNote(
	ctx context.Context, userID, noteID string,
) ([]domain.Section, error) {
	cur, err := r.col.Find(ctx,
		bson.M{"userId": userID, "noteId": noteID},
		options.Find().
			// DAHİL ETME projeksiyonu, eleme değil.
			//
			// Önce `{body: 0, annotations: 0}` yazılıydı ve gövdeyi
			// doğru atıyordu — ama etiket rayı bölümlerin etiket
			// ADLARINA ihtiyaç duyuyor (`tag-index` spec'i: ray notun
			// bütün sayfalarını gösteriyor) ve o yol açıklamaları
			// tamamen düşürdüğü için adlar hep boş geliyordu.
			//
			// `annotations.tags` alt alanı: açıklama dizisi geliyor
			// ama içinde YALNIZ etiket adları var. Halkalar ve
			// işaretli cümleler gelmiyor, yani liste hâlâ ucuz.
			//
			// MongoDB dahil etme ve eleme projeksiyonunu karıştırmaya
			// izin vermiyor, o yüzden gereken her alan tek tek
			// yazılıyor. `_id` varsayılan olarak geliyor.
			SetProjection(bson.M{
				"userId":           1,
				"noteId":           1,
				"order":            1,
				"title":            1,
				"annotations.tags": 1,
			}).
			SetSort(bson.D{{Key: "order", Value: 1}}),
	)
	if err != nil {
		return nil, apperr.Unknown(fmt.Errorf("bölümler okunamadı: %w", err))
	}
	return decodeSections(ctx, cur)
}

// CountByNote, nottaki bölüm sayısını döner.
func (r *SectionRepository) CountByNote(
	ctx context.Context, userID, noteID string,
) (int, error) {
	n, err := r.col.CountDocuments(ctx,
		bson.M{"userId": userID, "noteId": noteID})
	if err != nil {
		return 0, apperr.Unknown(fmt.Errorf("bölüm sayılamadı: %w", err))
	}
	return int(n), nil
}

// FindByID, bölümü kimliğiyle arar — GÖVDELİ.
//
// Filtre ÜÇ alanı birden taşıyor: `_id`, `userId` ve `noteId`. Bölüm
// kimliği tek başına yetmez; `noteId` olmadan başka bir notun bölümü
// bu notun sayfası gibi açılabilirdi (ADR-0012).
func (r *SectionRepository) FindByID(
	ctx context.Context, userID, noteID, id string,
) (domain.Section, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return domain.Section{}, application.ErrSectionNotFound()
	}

	var doc sectionDocument
	err = r.col.FindOne(ctx, bson.M{
		"_id":    oid,
		"userId": userID,
		"noteId": noteID,
	}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Section{}, application.ErrSectionNotFound()
		}
		return domain.Section{}, apperr.Unknown(
			fmt.Errorf("bölüm aranamadı: %w", err))
	}
	return doc.toDomain(), nil
}

// UpdateTitle, bölümün adını değiştirir.
func (r *SectionRepository) UpdateTitle(
	ctx context.Context, userID, noteID, id, title string,
) error {
	return r.set(ctx, userID, noteID, id, bson.M{"title": title}, "bölüm adı")
}

// UpdateBody, bölümün gövdesini yazar ve işareti kalkan açıklamaları
// kayıttan çıkarır.
//
// `NoteRepository.UpdateBody` ile aynı kalıp ve aynı gerekçe: ikisi tek
// güncellemede çünkü gövdeden bir işaret kalkınca karşılığı olan iplik
// de kalkıyor (07 design → karar 10).
//
// ARAMA SATIRI BURADA TAZELENMİYOR. Gövde yazıldığında arama satırının
// güncellenmesi grup 5'in işi (`note-search` delta spec'i): o iş
// yapılmadan bölüm gövdesindeki metin aramada çıkmıyor.
func (r *SectionRepository) UpdateBody(
	ctx context.Context, userID, noteID, id string,
	body domain.Document, removedAnnotationIDs []string,
) error {
	if len(removedAnnotationIDs) == 0 {
		if err := r.set(ctx, userID, noteID, id,
			bson.M{"body": body}, "bölüm gövdesi"); err != nil {
			return err
		}
		return r.refreshSearch(ctx, userID, noteID, id)
	}

	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return application.ErrSectionNotFound()
	}

	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": oid, "userId": userID, "noteId": noteID},
		bson.M{
			"$set": bson.M{"body": body},
			"$pull": bson.M{"annotations": bson.M{
				"id": bson.M{"$in": removedAnnotationIDs}}},
		},
	)
	if err != nil {
		return apperr.Unknown(
			fmt.Errorf("bölüm gövdesi güncellenemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		return application.ErrSectionNotFound()
	}
	return r.refreshSearch(ctx, userID, noteID, id)
}

// Reorder, bölümü yeni bir sıraya taşır.
//
// TAM SAYI SIRA, kesirli değil (10 design → karar 10). Kesirli sıra
// yazmayı tek kayda indirirdi ama tekrarlanan taşımalarda sayı
// hassasiyeti tükeniyor ve arada bir yine toplu yeniden numaralandırma
// gerekiyor — yani iki yol birden yazılacaktı. Bölüm sayısı 100 ile
// sınırlı olduğu için toplu yazma zaten ucuz.
//
// Gövdeye ve açıklamalara dokunmuyor: yalnız `order` alanı yazılıyor.
func (r *SectionRepository) Reorder(
	ctx context.Context, userID, noteID, id string, newOrder int,
) error {
	current, err := r.FindByID(ctx, userID, noteID, id)
	if err != nil {
		return err
	}

	total, err := r.CountByNote(ctx, userID, noteID)
	if err != nil {
		return err
	}
	if newOrder < 0 || newOrder >= total {
		return application.ErrSectionOrderInvalid()
	}

	previous := current.Order
	if previous == newOrder {
		// Hedef kendi yeri: yazma yapılmıyor. Yazılsaydı sonuç aynı
		// olurdu ama gereksiz bir tur atılırdı.
		return nil
	}

	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return application.ErrSectionNotFound()
	}

	// ARADAKİLER KAYIYOR, taşınan bölüm hedefine oturuyor.
	//
	//   asagi tasima (eski < yeni): (eski, yeni] araligi BIR AZALIYOR
	//   yukari tasima (eski > yeni): [yeni, eski) araligi BIR ARTIYOR
	//
	// İki durumun tek ifadeyle yazılması mümkündü ama okunmazdı; sınır
	// hatası da burada sessizce sıraları bozardı.
	var span bson.M
	var shift int
	if previous < newOrder {
		span = bson.M{"$gt": previous, "$lte": newOrder}
		shift = -1
	} else {
		span = bson.M{"$gte": newOrder, "$lt": previous}
		shift = 1
	}

	// TEK BULKWRITE, iki ayrı çağrı değil. Transaction yok (ADR-0010),
	// yani bulkWrite de atomik değil — ama iki yazma tek komutta gidiyor
	// ve aradaki pencere kapanıyor. İki tur atılsaydı o pencerede aynı
	// sırada iki bölüm görünebilirdi.
	//
	// SIRA ÖNEMLİ ve `SetOrdered(true)` varsayılanı korunuyor: önce
	// aradakiler kayıyor, sonra taşınan bölüm hedefine oturuyor. Ters
	// sırada taşınan bölüm hedefine oturur, sonra kaydırma onu da
	// yakalayıp bir daha kaydırırdı.
	res, err := r.col.BulkWrite(ctx, []mongo.WriteModel{
		mongo.NewUpdateManyModel().
			SetFilter(bson.M{
				"userId": userID,
				"noteId": noteID,
				"_id":    bson.M{"$ne": oid},
				"order":  span,
			}).
			SetUpdate(bson.M{"$inc": bson.M{"order": shift}}),

		mongo.NewUpdateOneModel().
			SetFilter(bson.M{
				"_id":    oid,
				"userId": userID,
				"noteId": noteID,
			}).
			SetUpdate(bson.M{"$set": bson.M{"order": newOrder}}),
	})
	if err != nil {
		return apperr.Unknown(fmt.Errorf("bölüm taşınamadı: %w", err))
	}
	// Taşınan bölüm eşleşmediyse kayıt aradan kaybolmuş. Kaydırma zaten
	// yapıldı ama bu zararsız: görünen numara sıradan hesaplanıyor
	// (ADR-0036 madde 6), boşluk kullanıcıya görünmüyor.
	if res.MatchedCount == 0 {
		return application.ErrSectionNotFound()
	}
	return nil
}

// Delete, bölümü siler ve kalan sıraları boşluk bırakmadan kaydırır.
//
// İÇİ DOLUYKEN DE SİLİYOR (10 design → karar 6). Konu başlığının
// "yalnız içi boşken silinir" kuralı buraya taşınmıyor: o kural
// altındaki BAŞKA kayıtları koruyor, bölümün altında başka kayıt yok.
//
// SIRA ÖNEMLİ: önce silme, sonra kaydırma. Tersi olsaydı kaydırma
// silinecek bölümün sırasını da değiştirir ve silme onu bulamazdı.
//
// Kaydırma başarısız olursa sıralarda bir boşluk kalıyor (0,1,3).
// Zararsız: görünen numara sıradan HESAPLANIYOR, saklanmıyor
// (ADR-0036 madde 6) — kullanıcı yine 1,2,3 görüyor.
func (r *SectionRepository) Delete(
	ctx context.Context, userID, noteID, id string,
) error {
	current, err := r.FindByID(ctx, userID, noteID, id)
	if err != nil {
		return err
	}

	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return application.ErrSectionNotFound()
	}

	res, err := r.col.DeleteOne(ctx,
		bson.M{"_id": oid, "userId": userID, "noteId": noteID})
	if err != nil {
		return apperr.Unknown(fmt.Errorf("bölüm silinemedi: %w", err))
	}
	if res.DeletedCount == 0 {
		return application.ErrSectionNotFound()
	}

	_, err = r.col.UpdateMany(ctx,
		bson.M{
			"userId": userID,
			"noteId": noteID,
			"order":  bson.M{"$gt": current.Order},
		},
		bson.M{"$inc": bson.M{"order": -1}},
	)
	if err != nil {
		return apperr.Unknown(
			fmt.Errorf("bölüm sıraları kaydırılamadı: %w", err))
	}

	// ARAMA SATIRLARI SİLME SONRASINDA gidiyor. Önce silinseydi ve
	// bölüm silme başarısız olsaydı, duran bir bölüm aramada
	// bulunamaz hâle gelirdi — görünür bir kayıp. Bu sırada ise
	// silinmiş bölümün satırı kalabilir ve tıklanınca bulunamadı
	// cevabı gelir; `note-search` spec'i o davranışı yazıyor.
	return r.search.DeleteBySection(ctx, userID, noteID, id)
}

// DeleteByNote, bir notun bütün bölümlerini siler.
//
// NOT SİLİNDİKTEN SONRA çağrılıyor, önce değil (10 design → karar 3).
// Transaction yok (ADR-0010), yani iki koleksiyona yazma yarıda
// kalabilir ve sıra hangi hatanın görünür olduğunu belirliyor:
//
//	once bolumler, sonra not  -> not silme basarisiz olursa kullanici
//	                             notu aciyor, BOLUMLERI YOK. Gorunur
//	                             veri kaybi.
//	once not, sonra bolumler  -> bolum silme basarisiz olursa olu notun
//	                             bolumleri yetim kaliyor. Kimse olu bir
//	                             notun bolumlerini sormuyor.
//
// ADR-0011 paylaşım için TERS sırayı seçti, çünkü yetim paylaşım
// alıcının listesinde görünüyordu. Ölçüt aynı, cevabı farklı.
//
// SAHİPLİK YOKLAMASI YAPILMIYOR: not çağrıdan önce silindiği için
// yoklama her zaman başarısız olurdu. Filtre `userId` taşıyor, yani
// başka hesabın bölümlerine dokunulmuyor.
func (r *SectionRepository) DeleteByNote(
	ctx context.Context, userID, noteID string,
) error {
	_, err := r.col.DeleteMany(ctx,
		bson.M{"userId": userID, "noteId": noteID})
	if err != nil {
		return apperr.Unknown(
			fmt.Errorf("notun bölümleri silinemedi: %w", err))
	}
	// Silinen sayı KONTROL EDİLMİYOR: bölümsüz bir notun silinmesi
	// normal ve hata değil.
	return nil
}

// set, tek alanlı güncellemelerin ortak gövdesi.
func (r *SectionRepository) set(
	ctx context.Context, userID, noteID, id string,
	fields bson.M, ne string,
) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return application.ErrSectionNotFound()
	}

	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": oid, "userId": userID, "noteId": noteID},
		bson.M{"$set": fields},
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("%s güncellenemedi: %w", ne, err))
	}
	if res.MatchedCount == 0 {
		return application.ErrSectionNotFound()
	}
	return nil
}

// SectionIndexes, bölüm koleksiyonunun index'leri.
func SectionIndexes() mongodb.IndexSet {
	return mongodb.IndexSet{
		Collection: SectionsCollection,
		Models: []mongo.IndexModel{
			{
				// Liste sorgusu: not süzgeci ve `order` sıralaması.
				//
				// `userId` İLE BAŞLIYOR ve bu bir tercih değil kural:
				// her index kullanıcı kimliğiyle başlar (ADR-0012).
				// Index'in öneki sorgunun filtresiyle aynı olduğu için
				// sıralama da index'ten geliyor, belleğe alınmıyor.
				Keys: bson.D{
					{Key: "userId", Value: 1},
					{Key: "noteId", Value: 1},
					{Key: "order", Value: 1},
				},
				Options: options.Index().SetName("user_note_order"),
			},
		},
	}
}

// decodeSections, imleci domain tiplerine çevirir.
func decodeSections(
	ctx context.Context, cur *mongo.Cursor,
) ([]domain.Section, error) {
	defer func() { _ = cur.Close(ctx) }()

	// BOŞ DİLİM, nil değil: bölümsüz not tek sayfalı bir nottur ve
	// yanıtta `null` değil `[]` görünmesi gerekiyor.
	out := []domain.Section{}
	for cur.Next(ctx) {
		var doc sectionDocument
		if err := cur.Decode(&doc); err != nil {
			return nil, apperr.Unknown(fmt.Errorf("bölüm çözülemedi: %w", err))
		}
		out = append(out, doc.toDomain())
	}
	if err := cur.Err(); err != nil {
		return nil, apperr.Unknown(fmt.Errorf("bölümler okunamadı: %w", err))
	}
	return out, nil
}

// Arayüzün TAM karşılandığı derleme anında doğrulanıyor. Bir metot
// eksik kalırsa hata burada çıkıyor, çağıran yerde değil.
//
// `SectionAnnotations` doğrulaması `section_annotations.go`'nun
// sonunda: o arayüzün metotları orada yazılı ve doğrulama metotların
// yanında duruyor.
var _ application.SectionRepository = (*SectionRepository)(nil)

// FindReferrers, bu bölüme referans veren sayfaları döner.
//
// GÖVDELERİ OKUMAK ZORUNDA ve bu liste sorgusunun aksine PAHALI:
// referans gövdenin içinde yaşıyor, yani onu bulmanın başka yolu yok.
//
// Kabul edilmesinin sebebi çağrı sıklığı: bu sorgu yalnız SİLME ONAYI
// açılırken koşuyor, oto-kayıtta değil. Bir notun bütün sayfaları en
// fazla 101 belge (ADR-0036 → MaxSectionsPerNote) ve tek kullanıcı
// kendi notuna bakıyor.
//
// SİLİNECEK BÖLÜMÜN KENDİSİ DIŞARIDA: kendi içindeki referans
// kullanıcıyı ilgilendirmiyor, o da bölümle birlikte gidiyor.
func (r *SectionRepository) FindReferrers(
	ctx context.Context, userID, noteID, sectionID string,
) ([]application.SectionReferrer, error) {
	out := []application.SectionReferrer{}

	// BİRİNCİ SAYFA: notun kendi gövdesi.
	n, err := r.readNote(ctx, userID, noteID)
	if err != nil {
		return nil, err
	}
	if count := domain.CountSectionRefs(n.Body, sectionID); count > 0 {
		out = append(out, application.SectionReferrer{
			SectionID: "",
			Title:     n.Title,
			Count:     count,
		})
	}

	// BÖLÜMLER: gövdeleriyle birlikte okunuyor.
	cur, err := r.col.Find(ctx,
		bson.M{"userId": userID, "noteId": noteID},
		options.Find().SetSort(bson.D{{Key: "order", Value: 1}}),
	)
	if err != nil {
		return nil, apperr.Unknown(
			fmt.Errorf("referanslar aranamadı: %w", err))
	}

	sections, err := decodeSections(ctx, cur)
	if err != nil {
		return nil, err
	}

	for _, s := range sections {
		if s.ID == sectionID {
			continue
		}
		if n := domain.CountSectionRefs(s.Body, sectionID); n > 0 {
			out = append(out, application.SectionReferrer{
				SectionID: s.ID,
				Title:     s.Title,
				Count:     n,
			})
		}
	}
	return out, nil
}

// StripRefs, bu bölüme ait referans işaretlerini notun bütün
// sayfalarından söker.
//
// YALNIZ DEĞİŞEN BELGE YAZILIYOR: referansı olmayan sayfaya
// dokunulmuyor. Hepsi yazılsaydı her silme bütün sayfaların arama
// satırlarını da tazelerdi.
//
// ARAMA SATIRI TAZELENMİYOR ve bu bilinçli: sökülen şey bir İŞARET,
// metin değişmiyor. Arama satırı düz metinden türüyor (`PlainText`),
// yani içeriği aynı kalıyor.
func (r *SectionRepository) StripRefs(
	ctx context.Context, userID, noteID, sectionID string,
) error {
	// BİRİNCİ SAYFA.
	n, err := r.readNote(ctx, userID, noteID)
	if err != nil {
		return err
	}
	if clean, changed := domain.StripSectionRefs(n.Body, sectionID); changed {
		oid, err := bson.ObjectIDFromHex(noteID)
		if err != nil {
			return application.ErrNoteNotFound()
		}
		if _, err := r.notes.UpdateOne(ctx,
			bson.M{"_id": oid, "userId": userID},
			bson.M{"$set": bson.M{"body": clean}},
		); err != nil {
			return apperr.Unknown(
				fmt.Errorf("notun referansları sökülemedi: %w", err))
		}
	}

	// BÖLÜMLER.
	cur, err := r.col.Find(ctx, bson.M{"userId": userID, "noteId": noteID})
	if err != nil {
		return apperr.Unknown(
			fmt.Errorf("bölümler okunamadı: %w", err))
	}

	sections, err := decodeSections(ctx, cur)
	if err != nil {
		return err
	}

	for _, s := range sections {
		clean, changed := domain.StripSectionRefs(s.Body, sectionID)
		if !changed {
			continue
		}

		oid, err := bson.ObjectIDFromHex(s.ID)
		if err != nil {
			continue
		}
		if _, err := r.col.UpdateOne(ctx,
			bson.M{"_id": oid, "userId": userID, "noteId": noteID},
			bson.M{"$set": bson.M{"body": clean}},
		); err != nil {
			return apperr.Unknown(
				fmt.Errorf("bölümün referansları sökülemedi: %w", err))
		}
	}
	return nil
}

// notuOku, notun gövdesini ve adını döner.
//
// `NoteRepository`'ye gitmiyor: bu adaptör zaten `notlar`
// koleksiyonunu tutuyor (sahiplik yoklaması için) ve ikinci bir depo
// bağımlılığı eklemek bu dosyayı not deposunun şekline de bağlardı.
func (r *SectionRepository) readNote(
	ctx context.Context, userID, noteID string,
) (domain.Note, error) {
	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		return domain.Note{}, application.ErrNoteNotFound()
	}

	var doc noteDocument
	err = r.notes.FindOne(ctx,
		bson.M{"_id": oid, "userId": userID}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Note{}, application.ErrNoteNotFound()
		}
		return domain.Note{}, apperr.Unknown(
			fmt.Errorf("not okunamadı: %w", err))
	}
	return doc.toDomain(), nil
}
