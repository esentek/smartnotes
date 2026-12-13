// ROL:     OUTBOUND PORT
//          Bölüm kayıtlarının saklanma sözleşmesi. Karşılayan taraf
//          infrastructure/section_repository.go (ADR-0006).
// KALIP:   Repository (PoEAA)

package application

import (
	"context"

	"smartnots/modules/notes/internal/domain"
)

// SectionRepository, bölüm kayıtlarının saklanması.
//
// AYRI BİR PORT, `NoteRepository`'ye eklenmiş metotlar DEĞİL. Bölüm notun
// içine gömülü değil, ayrı koleksiyonda (10 design → karar 1) — ADR-0006
// outbound port'u karşıladığı koleksiyona göre ayırıyor. `NoteRepository`
// zaten on iki metotla büyük (ADR-0011 → Bedeli); bölümün sekiz metodu da
// oraya eklenirse okunamaz hâle geliyor.
//
// HER metot kullanıcı kimliği VE not kimliği alıyor; bu bir tercih değil
// kural. Bölüm kimliği tek başına yetmez: kimlik doğru bilinse bile başka
// hesabın notuna ait bir bölüme erişilemiyor (ADR-0012).
type SectionRepository interface {
	// Create, nota yeni bölüm yazar ve atanan kimliği döner.
	//
	// SIRAYI DEPO VERİYOR: yeni bölüm var olanların sonuna ekleniyor.
	// Çağıran taraf sıra göndermiyor — gönderse iki istek aynı sırayı
	// verebilirdi.
	//
	// Kimliği de depo üretiyor, `NoteRepository.Create` ile aynı kalıpta:
	// biçimi veritabanının kimlik biçimi ve domain onu bilmiyor
	// (ADR-0005).
	//
	// Not yoksa ya da sahibi bu kullanıcı değilse ErrNoteNotFound döner.
	Create(
		ctx context.Context, userID, noteID string, s domain.Section,
	) (id string, err error)

	// ListByNote, notun bölümlerini sıraya göre döner — GÖVDESİZ.
	//
	// Dönen kayıtlarda `Body` ve `Annotations` BOŞ. Sebep şekil kararının
	// kendisi: sol ray ve "Bölümler" kutusu yalnız ad ve sıra istiyor,
	// gövdeler getirilse on bölümlü bir notta tek sayfayı çizmek on
	// gövdeyi okumak olurdu (10 design → karar 4).
	//
	// Gövdeli tek kayıt için FindByID çağrılıyor. Yani bir sayfa iki
	// sorgu: biri liste, biri o sayfanın gövdesi.
	//
	// Hiç bölüm yoksa boş dilim döner, hata değil: bölümsüz not tek
	// sayfalı bir nottur.
	ListByNote(
		ctx context.Context, userID, noteID string,
	) ([]domain.Section, error)

	// CountByNote, nottaki bölüm sayısını döner.
	//
	// Ekleme sınırı için gerekiyor (domain.ValidateSectionCount). Liste
	// çağrılıp uzunluğu sayılabilirdi ama o bütün adları getirmek demek;
	// sayı için yeterli olan tek bir sayım.
	CountByNote(ctx context.Context, userID, noteID string) (int, error)

	// FindByID, bölümü kimliğiyle arar — GÖVDELİ.
	//
	// Kayıt yoksa, sahibi bu kullanıcı değilse ya da verilen notun bölümü
	// değilse ErrSectionNotFound döner. Üç durum AYIRT EDİLMİYOR: "var
	// ama senin değil" demek kaydın varlığını sızdırır (ADR-0012).
	FindByID(
		ctx context.Context, userID, noteID, id string,
	) (domain.Section, error)

	// UpdateTitle, bölümün adını değiştirir.
	//
	// Gövdeye, açıklamalara ve sıraya DOKUNMUYOR.
	UpdateTitle(ctx context.Context, userID, noteID, id, title string) error

	// UpdateBody, bölümün gövdesini yazar ve işareti kalkan açıklamaları
	// kayıttan ÇIKARIR.
	//
	// İmza `NoteRepository.UpdateBody` ile birebir aynı kalıpta ve aynı
	// sebeple: gövdeden bir işaret kalkınca karşılığı olan iplik de
	// kalkıyor, ikisi ayrı çağrı olsaydı araya giren bir hata gövdeyi
	// yeni, açıklamaları eski bırakabilirdi (07 design → karar 10).
	//
	// `removedAnnotationIDs` bir SİLME LİSTESİ; kalan açıklamalar
	// gönderilmiyor — oto-kayıt saniyede bir çalışıyor ve kalanların
	// tamamı yazılsaydı araya eklenen bir halka geri yazılan eski diziyle
	// silinirdi.
	UpdateBody(
		ctx context.Context, userID, noteID, id string,
		body domain.Document, removedAnnotationIDs []string,
	) error

	// Reorder, bölümü notun bölümleri arasında yeni bir sıraya taşır.
	//
	// `newOrder` SIFIR TABANLI hedef konum. Etkilenen aralıktaki bütün
	// bölümlerin sırası tek bir toplu yazmada yeniden numaralanıyor
	// (10 design → karar 10): kesirli sıra elendi, çünkü tekrarlanan
	// taşımalarda hassasiyet tükenince yine toplu numaralandırma
	// gerekiyordu, yani iki yol birden yazılacaktı.
	//
	// Gövdeye ve açıklamalara DOKUNMUYOR.
	//
	// Aralığın dışında bir hedef ErrSectionOrderInvalid döner.
	Reorder(ctx context.Context, userID, noteID, id string, newOrder int) error

	// Delete, bölümü siler ve kalan sıraları boşluk bırakmadan kaydırır.
	//
	// İÇİ DOLUYKEN DE SİLİYOR. Konu başlığının "yalnız içi boşken
	// silinir" kuralı buraya taşınmıyor: o kural altındaki BAŞKA
	// kayıtları koruyor, bölümün altında başka kayıt yok — yalnız kendi
	// metni (ADR-0036, 10 design → karar 6). Ne gittiğini kullanıcıya
	// saymak arayüzün işi.
	//
	// Açıklamaları için AYRI silme yok: bölümün kaydının içinde
	// yaşıyorlar.
	Delete(ctx context.Context, userID, noteID, id string) error

	// DeleteByNote, bir notun BÜTÜN bölümlerini siler.
	//
	// Not silinirken çağrılıyor ve sıra ÖNEMLİ: önce not, sonra bölümler
	// (10 design → karar 3). Bu projede transaction yok (ADR-0010), yani
	// iki koleksiyona yazma yarıda kalabilir:
	//
	//   once bolumler, sonra not  -> not silme basarisiz olursa kullanici
	//                                notu aciyor, BOLUMLERI YOK. Gorunur
	//                                veri kaybi.
	//   once not, sonra bolumler  -> bolum silme basarisiz olursa olu
	//                                notun bolumleri yetim kaliyor.
	//                                Kimse olu bir notun bolumlerini
	//                                sormuyor; yalniz yer kapliyor.
	//
	// ADR-0011 paylaşım için TERS sırayı seçmişti, çünkü yetim paylaşım
	// alıcının listesinde GÖRÜNÜYORDU. Ölçüt aynı — görünür olan ne —
	// cevabı farklı.
	DeleteByNote(ctx context.Context, userID, noteID string) error

	// FindReferrers, bu bölüme referans veren SAYFALARI döner.
	//
	// NİÇİN VAR: bölüm silinince ona bağlanan referanslar hedefsiz
	// kalıyor. Kullanıcıya silmeden ÖNCE nerede olduğu söyleniyor —
	// "bu işlem geri alınamaz" demek yetmiyor, NE gideceğini de
	// söylemek gerekiyor (`reading-notes`'un silme onayı kuralıyla
	// aynı mantık).
	//
	// NOTUN KENDİ GÖVDESİ DE TARANIYOR: birinci sayfa da referans
	// verebiliyor ve dönen kayıtta `SectionID` boş geliyor.
	//
	// Bölümün KENDİ gövdesi dışarıda: silinen sayfanın kendi içindeki
	// referans kullanıcıyı ilgilendirmiyor, o da gidiyor.
	FindReferrers(
		ctx context.Context, userID, noteID, sectionID string,
	) ([]SectionReferrer, error)

	// StripRefs, bu bölüme ait referans işaretlerini notun BÜTÜN
	// sayfalarından söker.
	//
	// Bölüm silindikten SONRA çağrılıyor. Metne dokunmuyor: yalnız
	// işaret kalkıyor, kullanıcının yazdığı cümle yerinde kalıyor.
	//
	// Hata YUTULMUYOR: temizlik tamamlanmazsa çağıran bunu biliyor.
	// Bölüm zaten silinmiş oluyor ve kalan işaretler çizimde düz
	// metne düşüyor — görünür bir kayıp yok.
	StripRefs(ctx context.Context, userID, noteID, sectionID string) error
}

// SectionReferrer, bir bölüme referans veren sayfa.
type SectionReferrer struct {
	// SectionID boşsa referans NOTUN KENDİ gövdesinde, yani birinci
	// sayfada (ADR-0036 madde 2).
	SectionID string

	// Title, sayfanın adı. Birinci sayfada notun adı.
	Title string

	// Count, o sayfadaki referans SAYISI — işaret sayısı değil.
	// Bitişik metin düğümleri tek referans sayılıyor.
	Count int
}

// SectionAnnotations, bölümün açıklamalarının saklanması.
//
// AYRI ARAYÜZ, `SectionRepository`'nin içinde DEĞİL. İkisi aynı
// koleksiyona ve aynı adaptöre gidiyor; ayrılmalarının sebebi arayüz
// ayrımı (ADR-0006): bölümün yaşam döngüsünü kullanan handler'lar
// (oluştur, adlandır, sırala, sil) açıklama metotlarını hiç çağırmıyor.
//
// `NoteRepository` bu ayrımı yapmadı ve ADR-0011 bunun bedelini kendi
// "Bedeli" bölümünde yazıyor: yaklaşık on iki metot aynı arayüzde.
// Burada aynı hata tekrarlanmıyor.
//
// AÇIKLAMA SİLME METODU YOK, `NoteRepository` ile aynı sebeple:
// istemci gövdeden işareti kaldırıyor, gövde kaydı da karşılığı
// olmayan ipliği düşürüyor (07 design → karar 13).
type SectionAnnotations interface {
	// AddAnnotation, bölüme yeni bir açıklama kaydı ekler ve ATANAN
	// kimliği döner.
	//
	// Kimliği DEPO üretiyor, notunkiyle aynı kalıpta: biçimi
	// veritabanının kimlik biçimi ve domain onu bilmiyor (ADR-0005).
	// İstemci üretseydi aynı kimliği iki kere gönderebilir ya da başka
	// bir açıklamanın kimliğini tahmin edebilirdi.
	AddAnnotation(
		ctx context.Context, userID, noteID, sectionID, selectedText string,
	) (id string, err error)

	// AddTurn, bölümdeki bir ipliğin SONUNA halka ekler ve atanan
	// kimliği döner.
	//
	// `payload` alıyor, hazır bir `domain.Turn` DEĞİL — notunkiyle aynı
	// imza. Kimlik, sıra numarası ve halka türünü depo belirliyor;
	// çağıran taraf onları gönderseydi iki istek aynı sıra numarasını
	// verebilirdi.
	AddTurn(
		ctx context.Context, userID, noteID, sectionID, annotationID string,
		payload domain.Document,
	) (id string, err error)

	// UpdateTurn, bir halkanın içeriğini değiştirir.
	UpdateTurn(
		ctx context.Context, userID, noteID, sectionID, annotationID,
		turnID string, payload domain.Document,
	) error

	// SetFormTurn, bölümdeki ipliğin dil notunu yazar: yoksa ekler,
	// varsa tazeler. Davranış not tarafıyla aynı.
	SetFormTurn(
		ctx context.Context, userID, noteID, sectionID, annotationID string,
		form domain.Form,
	) (turnID string, err error)

	// SetPartOrder, bölümdeki ipliğin parça sırasını yazar.
	SetPartOrder(
		ctx context.Context, userID, noteID, sectionID, annotationID string,
		order []string,
	) error

	// DeleteTurn, bir halkayı ipliğinden çıkarır.
	DeleteTurn(
		ctx context.Context, userID, noteID, sectionID, annotationID,
		turnID string,
	) error

	// AddTag, açıklamaya etiket takar.
	//
	// TEK TEK ekleme/çıkarma, bütün listeyi yazmak DEĞİL — notunkiyle
	// aynı kalıp. Bütün liste yazılsaydı oto-kayıt sırasında araya giren
	// bir etiket geri yazılan eski listeyle silinirdi.
	AddTag(
		ctx context.Context, userID, noteID, sectionID, annotationID,
		tag string,
	) error

	// RemoveTag, etiketi açıklamadan çıkarır.
	RemoveTag(
		ctx context.Context, userID, noteID, sectionID, annotationID,
		tag string,
	) error
}
