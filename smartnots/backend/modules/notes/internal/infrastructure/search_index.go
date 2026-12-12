// ROL:     DRIVEN ADAPTER
//          Aranabilir metinlerin durduğu koleksiyon ve onun metin
//          dizini. Arama sorgusunu ve satırların yazılmasını bu tip
//          karşılıyor.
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

// SearchCollection, aranabilir metinlerin koleksiyonu.
//
// NOT KOLEKSİYONUNDAN AYRI ve sebebi MongoDB'nin iki sınırı
// (design → karar 1):
//
//   - `$text` tek bir alana sınırlanamıyor: `{title: {$text: ...}}`
//     "unknown operator" diyor. Notun içine üç alan konsa arama üçünde
//     birden arardı ve "başlıkta mı gövdede mi bulundu" ayrılamazdı.
//   - Bir koleksiyonda tek metin dizini olabiliyor, yani "başlık için
//     ayrı dizin, gövde için ayrı dizin" de kurulamıyor.
//
// Ayrı koleksiyonda her metin ayrı bir SATIR ve türü bir alan; "yalnız
// gövdelerde ara" demek satır süzmeye dönüşüyor.
//
// Yan kazanç: not kaydı büyümüyor, not okuma yolu hiç etkilenmiyor.
const SearchCollection = "search"

// searchTextLanguage, metin dizininin dili.
//
// KATLAMAYI BU AYAR YAPIYOR. Go tarafında hiçbir küçültme yok
// (ADR-0034): `turkish` dili `I` harfini `ı`ya, `İ` harfini `i`ye
// indiriyor, yani Türkçe'nin kendi kuralını uyguluyor. Üstüne şapka ve
// noktalar önemsiz hâle geliyor — "cocuk" yazan "Çocuk"u buluyor.
//
// `collation` BURADA İŞE YARAMIYOR ve bu sessiz bir tuzak: `$text`
// sorgusuna collation verilebiliyor, hata vermiyor, UYGULAMIYOR da
// (ölçüldü, design → karar 3). Katlamanın tek kaynağı bu satır.
const searchTextLanguage = "turkish"

// searchDocument, bir arama satırının veritabanındaki hâli.
//
// Domain tipinden AYRI: domain MongoDB'yi bilmiyor, bson etiketi
// taşımıyor (ADR-0005, ADR-0010).
type searchDocument struct {
	ID     bson.ObjectID `bson:"_id,omitempty"`
	UserID string        `bson:"userId"`
	Kind   string        `bson:"kind"`

	// NoteID, OBJECTID olarak saklanıyor, hex dize olarak değil:
	// sonuç satırı notun adını ve konu başlığını göstermek zorunda ve
	// bu alan `notes` koleksiyonuna doğrudan bağlanıyor. Dize
	// saklansaydı her sorguda tipi çevirmek gerekirdi.
	NoteID bson.ObjectID `bson:"noteId"`

	// SectionID, satırın hangi sayfadan türediği (ADR-0036). BOŞSA
	// notun kendi gövdesi, yani birinci sayfa — ve boşsa ALAN HİÇ
	// YAZILMIYOR.
	//
	// `omitempty` burada bir tercih değil ZORUNLULUK: var olan
	// satırlarda bu alan yok ve Mongo'da `{sectionId: ""}` süzgeci
	// alanı OLMAYAN belgeyle eşleşmiyor. Boş değer yazılsaydı anahtar
	// süzgeci eski satırları bulamaz, her not gövdesi için ikinci bir
	// satır doğardı. Aynı sebeple `anahtar()` bu alanı yalnız doluysa
	// süzgece koyuyor — `annotationId` ile aynı kalıp.
	SectionID string `bson:"sectionId,omitempty"`

	// AnnotationID yalnız `annotation` satırlarında dolu; boşsa
	// yazılmıyor.
	AnnotationID string `bson:"annotationId,omitempty"`

	// Text, aranan düz metin. Harfleri DEĞİŞTİRİLMEDEN saklanıyor.
	Text string `bson:"text"`
}

// SearchIndex, arama satırlarını yazar ve arar.
type SearchIndex struct {
	col *mongo.Collection
}

// NewSearchIndex, arama koleksiyonuna bağlı bir SearchIndex döner.
func NewSearchIndex(db *mongo.Database) *SearchIndex {
	return &SearchIndex{col: db.Collection(SearchCollection)}
}

// Search, bir türde arar; eşleşmeleri ve toplam sayıyı döner.
//
// SÜZGEÇ ÜÇ PARÇA ve sırası dizinin anahtar sırasıyla aynı: hesap, tür,
// metin. İlk ikisi verilmezse MongoDB sorguyu REDDEDİYOR — kayıt
// sahipliği kuralını veritabanı zorluyor (design → karar 2).
//
// TEK TUR: eşleşmeler, notun adı, konu başlığının adı ve toplam sayı
// aynı boru hattından geliyor. Ayrı sorgular olsaydı sekiz sonuç için
// on yedi tur atılırdı.
//
// SIRA ALAKA PUANINA GÖRE: MongoDB metin aramasında her eşleşmeye bir
// puan veriyor ve bu bedava geliyor. Kendi sıramızı uydurmak (kimliğe
// ya da tarihe göre) kullanıcı için anlamsız bir sıra üretirdi; puan
// hem anlamlı hem her çağrıda aynı.
func (x *SearchIndex) Search(
	ctx context.Context,
	userID string,
	kind domain.SearchKind,
	query string,
	limit int,
) ([]application.SearchHit, int, error) {
	if !domain.IsValidSearchKind(kind) {
		return nil, 0, apperr.Unknown(
			fmt.Errorf("arama türü tanınmıyor: %q", kind))
	}

	boru := mongo.Pipeline{
		// SÜZGEÇ İLK ADIMDA ve `$text` zorunlu olarak ilk adımda
		// olmak durumunda. Başka hesabın satırlarına hiç dokunulmuyor.
		{{Key: "$match", Value: bson.D{
			{Key: "userId", Value: userID},
			{Key: "kind", Value: string(kind)},
			{Key: "$text", Value: bson.D{{Key: "$search", Value: query}}},
		}}},

		// PUAN ÖNCE ALAN OLUYOR, sonra ona göre sıralanıyor.
		// `$sort` içinde doğrudan `$meta` yazmak `$facet` ile birlikte
		// çalışmıyor: MongoDB sıralama anahtarına `$computed0` adını
		// veriyor ve facet o adı kabul etmiyor.
		{{Key: "$addFields", Value: bson.D{
			{Key: "score", Value: bson.D{{Key: "$meta", Value: "textScore"}}},
		}}},

		// Sıralama FACET'TEN ÖNCE: alaka puanı `$match` sonrasında
		// okunabiliyor, facet'in alt boruları içinde okunamıyor.
		{{Key: "$sort", Value: bson.D{{Key: "score", Value: -1}}}},

		// NOTA BAĞLANMA FACET'TEN ÖNCE ve bu bir hata düzeltmesi.
		//
		// İlk yazımda bağlanma `rows` alt borusunun İÇİNDEydi, yani
		// yalnız gösterilecek satırlar nota bağlanıyordu ve `total`
		// bağlanamayan satırları da sayıyordu. Sonuç: "1 sonuç" yazıp
		// hiçbir satır göstermemek. Canlı kontrolde tam bu yaşandı —
		// eski biçimde yazılmış satırlar nota bağlanamıyordu.
		//
		// Şimdi notu olmayan satır sayıya da girmiyor. Bedeli:
		// bağlanma bütün eşleşmeler için koşuyor, yalnız ilk sekizi
		// için değil. Tek kullanıcılı bir defterde eşleşme sayısı
		// küçük; doğru sayı o bedele değer.
		bson.D{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: NotesCollection},
			{Key: "localField", Value: "noteId"},
			{Key: "foreignField", Value: "_id"},
			{Key: "as", Value: "note"},
		}}},

		// Notu olmayan satır DÜŞÜYOR. Olmaması gereken bir durum
		// (not silinince satırları da siliniyor) ama olursa kullanıcıya
		// adsız bir sonuç göstermekten ve yanlış sayı yazmaktan iyidir.
		// Yeniden kurma komutu bu satırları temizliyor.
		{{Key: "$unwind", Value: "$note"}},

		// NOTTAKİ `topicId` HEX DİZE, konu başlığının `_id`'si
		// ObjectID. Çevrilmeden bağlanırsa eşleşme hiç olmuyor ve
		// başlık adı sessizce boş kalıyor.
		//
		// `$convert` ... `onError: null` kullanılıyor, `$toObjectId`
		// değil: 09 öncesinde yazılmış ya da elle bozulmuş bir kayıtta
		// kimlik geçersiz olabilir ve `$toObjectId` o satırda bütün
		// sorguyu düşürürdü.
		{{Key: "$addFields", Value: bson.D{
			{Key: "topicOid", Value: bson.D{
				{Key: "$convert", Value: bson.D{
					{Key: "input", Value: "$note.topicId"},
					{Key: "to", Value: "objectId"},
					{Key: "onError", Value: nil},
					{Key: "onNull", Value: nil},
				}},
			}},
		}}},

		{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: TopicsCollection},
			{Key: "localField", Value: "topicOid"},
			{Key: "foreignField", Value: "_id"},
			{Key: "as", Value: "topic"},
		}}},

		// Konu başlığı BULUNAMAZSA satır düşmüyor: başlık adı bir süs,
		// notun kendisi sonucun aslı.
		{{Key: "$unwind", Value: bson.D{
			{Key: "path", Value: "$topic"},
			{Key: "preserveNullAndEmptyArrays", Value: true},
		}}},

		// BÖLÜME BAĞLANMA (ADR-0036).
		//
		// `sectionId` HEX DİZE olarak saklanıyor (bölümün kendi `_id`si
		// ObjectID), o yüzden `topicId` ile aynı çevrim gerekiyor.
		// `onError: null` kullanılıyor: elle bozulmuş bir kayıtta
		// kimlik geçersiz olabilir ve `$toObjectId` o satırda bütün
		// sorguyu düşürürdü.
		{{Key: "$addFields", Value: bson.D{
			{Key: "sectionOid", Value: bson.D{
				{Key: "$convert", Value: bson.D{
					{Key: "input", Value: "$sectionId"},
					{Key: "to", Value: "objectId"},
					{Key: "onError", Value: nil},
					{Key: "onNull", Value: nil},
				}},
			}},
		}}},

		{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: SectionsCollection},
			{Key: "localField", Value: "sectionOid"},
			{Key: "foreignField", Value: "_id"},
			{Key: "as", Value: "section"},
		}}},

		// BÖLÜM BULUNAMAZSA SATIR DÜŞMÜYOR — `preserveNullAndEmpty
		// Arrays` açık. İki sebeple:
		//
		//   1. Birinci sayfanın satırlarında `sectionId` hiç yok, yani
		//      bağlanacak bölüm de yok. Düşerse notun kendi gövdesi
		//      ARAMADA HİÇ ÇIKMAZ.
		//   2. Silinmiş bir bölümün satırı kalmışsa kullanıcıya adsız
		//      bir sonuç göstermek, hiç göstermemekten iyi değil ama
		//      sayıyı bozmak da istemiyoruz; sonuç satırı bölüm adını
		//      boş yazıyor ve tıklanınca bulunamadı cevabı geliyor.
		{{Key: "$unwind", Value: bson.D{
			{Key: "path", Value: "$section"},
			{Key: "preserveNullAndEmptyArrays", Value: true},
		}}},

		// İKİ ÇIKTI BİR SORGUDA: gösterilecek satırlar ve toplam sayı.
		// Toplam, limitten ÖNCEKİ sayı — "yirmi sonucun tümünü gör"
		// yazısı ona dayanıyor.
		{{Key: "$facet", Value: bson.D{
			{Key: "rows", Value: bson.A{
				bson.D{{Key: "$limit", Value: limit}},
				bson.D{{Key: "$project", Value: bson.D{
					// `_id` DIŞINDA hiçbir alan "0" ile elenmiyor:
					// MongoDB dahil etme ve eleme projeksiyonunu
					// karıştırmaya izin vermiyor. Listelenmeyen her
					// alan (puan dahil) zaten düşüyor.
					{Key: "_id", Value: 0},
					{Key: "noteId", Value: 1},
					{Key: "sectionId", Value: 1},
					{Key: "annotationId", Value: 1},
					{Key: "text", Value: 1},
					{Key: "noteTitle", Value: "$note.title"},
					{Key: "topicName", Value: "$topic.name"},
					{Key: "sectionTitle", Value: "$section.title"},
				}}},
			}},
			{Key: "total", Value: bson.A{
				bson.D{{Key: "$count", Value: "n"}},
			}},
		}}},
	}

	cur, err := x.col.Aggregate(ctx, boru)
	if err != nil {
		return nil, 0, apperr.Unknown(fmt.Errorf("arama yapılamadı: %w", err))
	}
	defer func() { _ = cur.Close(ctx) }()

	var kutular []struct {
		Rows []struct {
			NoteID       bson.ObjectID `bson:"noteId"`
			SectionID    string        `bson:"sectionId"`
			AnnotationID string        `bson:"annotationId"`
			Text         string        `bson:"text"`
			NoteTitle    string        `bson:"noteTitle"`
			TopicName    string        `bson:"topicName"`
			SectionTitle string        `bson:"sectionTitle"`
		} `bson:"rows"`
		Total []struct {
			N int `bson:"n"`
		} `bson:"total"`
	}
	if err := cur.All(ctx, &kutular); err != nil {
		return nil, 0, apperr.Unknown(fmt.Errorf("sonuç okunamadı: %w", err))
	}
	if len(kutular) == 0 {
		return []application.SearchHit{}, 0, nil
	}

	kutu := kutular[0]

	toplam := 0
	if len(kutu.Total) > 0 {
		toplam = kutu.Total[0].N
	}

	out := make([]application.SearchHit, 0, len(kutu.Rows))
	for _, r := range kutu.Rows {
		out = append(out, application.SearchHit{
			NoteID:       r.NoteID.Hex(),
			NoteTitle:    r.NoteTitle,
			TopicName:    r.TopicName,
			SectionID:    r.SectionID,
			SectionTitle: r.SectionTitle,
			AnnotationID: r.AnnotationID,
			Snippet:      application.Snippet(r.Text, query),
		})
	}
	return out, toplam, nil
}

// Put, bir arama satırını yazar ya da var olanı günceller.
//
// METİN BOŞSA SATIR SİLİNİYOR, boş satır yazılmıyor. Gövdesi temizlenen
// bir not ya da son halkası silinen bir açıklama aranacak bir şey
// bırakmıyor; boş satır tutmak koleksiyonu şişirir ve hiçbir sorguya
// cevap vermez.
//
// Tek geçiş noktası BURASI (design → karar 7): bütün çağıranlar bu
// metottan geçiyor, dolayısıyla "boş metin ne olacak" kararı yedi ayrı
// yerde tekrarlanmıyor.
func (x *SearchIndex) Put(ctx context.Context, r domain.SearchRow) error {
	temiz, err := domain.ValidateSearchRow(r)

	if errors.Is(err, domain.ErrSearchRowEmpty) {
		return x.sil(ctx, r)
	}
	if err != nil {
		return apperr.Unknown(fmt.Errorf("arama satırı doğrulanamadı: %w", err))
	}

	filtre, err := x.anahtar(temiz)
	if err != nil {
		return err
	}

	if _, err := x.col.UpdateOne(ctx,
		filtre,
		bson.M{"$set": bson.M{"text": temiz.Text}},
		options.UpdateOne().SetUpsert(true),
	); err != nil {
		return apperr.Unknown(fmt.Errorf("arama satırı yazılamadı: %w", err))
	}
	return nil
}

// DeleteByNote, bir notun BÜTÜN arama satırlarını siler.
//
// Not silinince çağrılıyor. Süzgeç hesabı da taşıyor: yalnız `noteId`
// ile silmek, başka bir hesapta aynı kimlikli bir kayıt olsaydı onu da
// silerdi (ADR-0027 → kayıt sahipliği).
func (x *SearchIndex) DeleteByNote(
	ctx context.Context, userID, noteID string,
) error {
	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		// Biçimi bozuk kimliğin satırı da yok; silinecek bir şey
		// olmadığı için hata değil.
		return nil
	}

	_, err = x.col.DeleteMany(ctx, bson.M{
		"userId": userID,
		"noteId": oid,
	})
	if err != nil {
		return apperr.Unknown(
			fmt.Errorf("notun arama satırları silinemedi: %w", err))
	}
	return nil
}

// DeleteAnnotation, bir açıklamanın satırını siler.
//
// Açıklama gövdeden kaldırıldığında çağrılıyor. Notun öbür
// açıklamalarına ve gövde satırına dokunmuyor.
func (x *SearchIndex) DeleteAnnotation(
	ctx context.Context, userID, noteID, annotationID string,
) error {
	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		return nil
	}

	_, err = x.col.DeleteOne(ctx, bson.M{
		"userId": userID,
		"noteId": oid,
		"kind":   string(domain.SearchKindAnnotation),
		// NOTUN KENDİ açıklaması, bölümünkü değil (ADR-0036).
		// Süzgeç bu şartı taşımasa bölümün aynı kimlikli bir
		// açıklaması varsa onun satırı da silinirdi.
		"sectionId":    bson.M{"$exists": false},
		"annotationId": annotationID,
	})
	if err != nil {
		return apperr.Unknown(
			fmt.Errorf("açıklamanın arama satırı silinemedi: %w", err))
	}
	return nil
}

// PruneAnnotations, verilen listede OLMAYAN açıklama satırlarını siler.
//
// İşareti gövdeden kalkan açıklamanın satırı böyle gidiyor. Liste boş
// gelirse notun bütün açıklama satırları siliniyor — notta açıklama
// kalmadığı anlamına gelir.
//
// Satırları silip baştan yazmak daha kısa olurdu ama oto-kayıt 1,2
// saniyede bir geçiyor: her geçişte silmek, aramanın o aralıkta
// notu bulamadığı bir pencere açardı.
func (x *SearchIndex) PruneAnnotations(
	ctx context.Context, userID, noteID string, keep []string,
) error {
	if keep == nil {
		keep = []string{}
	}

	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		return nil
	}

	_, err = x.col.DeleteMany(ctx, bson.M{
		"userId": userID,
		"noteId": oid,
		"kind":   string(domain.SearchKindAnnotation),
		// YALNIZ NOTUN KENDİ açıklama satırları (ADR-0036).
		//
		// Bu şart olmadan notun gövdesini kaydetmek, o notun BÜTÜN
		// bölümlerinin açıklama satırlarını silerdi: `keep` listesi
		// yalnız notun kendi açıklamalarını taşıyor ve bölümünkiler
		// `$nin` süzgecine takılırdı. Arama sessizce eksik çalışırdı.
		"sectionId":    bson.M{"$exists": false},
		"annotationId": bson.M{"$nin": keep},
	})
	if err != nil {
		return apperr.Unknown(
			fmt.Errorf("kalkan açıklamaların satırları silinemedi: %w", err))
	}
	return nil
}

// DeleteBySection, bir bölümün BÜTÜN arama satırlarını siler.
//
// Bölüm silinince çağrılıyor. Notun kendi satırlarına ve öbür
// bölümlerin satırlarına dokunmuyor: süzgeç bölüm kimliğini taşıyor.
func (x *SearchIndex) DeleteBySection(
	ctx context.Context, userID, noteID, sectionID string,
) error {
	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		return nil
	}

	_, err = x.col.DeleteMany(ctx, bson.M{
		"userId":    userID,
		"noteId":    oid,
		"sectionId": sectionID,
	})
	if err != nil {
		return apperr.Unknown(
			fmt.Errorf("bölümün arama satırları silinemedi: %w", err))
	}
	return nil
}

// PruneSectionAnnotations, bir bölümde verilen listede OLMAYAN açıklama
// satırlarını siler.
//
// `PruneAnnotations`'ın bölüm karşılığı. Ayrı metot, çünkü süzgeç
// bölüm kimliğini taşımak zorunda: tek metot olsaydı ya notun ya
// bölümün satırları yanlışlıkla silinirdi.
func (x *SearchIndex) PruneSectionAnnotations(
	ctx context.Context, userID, noteID, sectionID string, keep []string,
) error {
	if keep == nil {
		keep = []string{}
	}

	oid, err := bson.ObjectIDFromHex(noteID)
	if err != nil {
		return nil
	}

	_, err = x.col.DeleteMany(ctx, bson.M{
		"userId":       userID,
		"noteId":       oid,
		"kind":         string(domain.SearchKindAnnotation),
		"sectionId":    sectionID,
		"annotationId": bson.M{"$nin": keep},
	})
	if err != nil {
		return apperr.Unknown(fmt.Errorf(
			"bölümün kalkan açıklama satırları silinemedi: %w", err))
	}
	return nil
}

// sil, Put'un boş metinle çağrıldığı yolda satırı kaldırır.
func (x *SearchIndex) sil(ctx context.Context, r domain.SearchRow) error {
	filtre, err := x.anahtar(r)
	if err != nil {
		return err
	}

	if _, err := x.col.DeleteOne(ctx, filtre); err != nil {
		return apperr.Unknown(fmt.Errorf("arama satırı silinemedi: %w", err))
	}
	return nil
}

// anahtar, bir satırı TEK BAŞINA belirleyen süzgeç.
//
// `title` ve `body` için not başına bir satır var, `annotation` için
// açıklama başına. Açıklama kimliği süzgece girmezse aynı notun bütün
// açıklamaları tek satıra yazılır ve birbirini ezer.
func (x *SearchIndex) anahtar(r domain.SearchRow) (bson.M, error) {
	oid, err := bson.ObjectIDFromHex(r.NoteID)
	if err != nil {
		return nil, apperr.Unknown(
			fmt.Errorf("arama satırının not kimliği bozuk: %q", r.NoteID))
	}

	f := bson.M{
		"userId": r.UserID,
		"noteId": oid,
		"kind":   string(r.Kind),
	}

	// BÖLÜM KİMLİĞİ YALNIZ DOLUYSA süzgece giriyor (ADR-0036).
	//
	// Girmezse bir bölümün gövde satırı notun gövde satırını EZER:
	// ikisinin de `kind` değeri "body" ve `noteId` aynı. Boş değerle
	// girerse de eski satırlar bulunamaz, çünkü onlarda alan hiç yok.
	if r.SectionID != "" {
		f["sectionId"] = r.SectionID
	}

	if r.Kind == domain.SearchKindAnnotation {
		f["annotationId"] = r.AnnotationID
	}
	return f, nil
}

// SearchIndexes, arama koleksiyonunun index'leri.
func SearchIndexes() mongodb.IndexSet {
	return mongodb.IndexSet{
		Collection: SearchCollection,
		Models: []mongo.IndexModel{
			{
				// ARAMA DİZİNİ. Anahtar sırası önemli ve bu tasarımın
				// en değerli parçası (design → karar 2).
				//
				// `userId` ve `kind` metin anahtarından ÖNCE duruyor.
				// MongoDB bileşik metin dizininde önek anahtarları için
				// EŞİTLİK şartı istiyor; vermeyen sorgu çalışmıyor:
				//
				//   "failed to use text index to satisfy $text query
				//    (if text index is compound, are equality
				//    predicates given for all prefix fields?)"
				//
				// Yani hesap kimliğini unutan bir arama sessizce
				// başkasının notunu döndürmüyor, HATA veriyor. Kayıt
				// sahipliği kuralını (ADR-0027) kodun dikkatine
				// bırakmak yerine veritabanı zorluyor.
				//
				// `{text: "text"}` tek anahtarlı bir dizin de çalışırdı
				// ama o güvenceyi vermezdi.
				Keys: bson.D{
					{Key: "userId", Value: 1},
					{Key: "kind", Value: 1},
					{Key: "text", Value: "text"},
				},
				Options: options.Index().
					SetName("user_kind_text").
					SetDefaultLanguage(searchTextLanguage),
			},
			{
				// Bir notun satırlarını topluca silmek ve yeniden
				// yazmak için: not silinince, gövdesi değişince ya da
				// yeniden kurma betiği koşarken.
				//
				// Metin dizini bu işi görmüyor: `$text` olmadan
				// kullanılamıyor.
				Keys: bson.D{
					{Key: "userId", Value: 1},
					{Key: "noteId", Value: 1},
					{Key: "kind", Value: 1},
				},
				Options: options.Index().SetName("user_note_kind"),
			},
		},
	}
}
