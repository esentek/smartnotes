// ROL:     OUTBOUND PORT
//          Not kayıtlarının saklanma sözleşmesi. Karşılayan taraf
//          infrastructure/note_repository.go (ADR-0006).
// KALIP:   Repository (PoEAA)

package application

import (
	"context"

	"smartnots/modules/notes/internal/domain"
)

// NoteCount, bir konu başlığı ve statü çiftindeki not sayısı.
//
// Sayı HESAPLANAN bir şey, saklanan değil. Sayacı konu başlığı belgesinde
// tutmak da mümkündü ama her ekleme, silme, taşıma ve statü değişikliğinde
// güncellenmesi gerekirdi; sayaç gerçekten kayarsa kullanıcı yanlış sayı
// görür ve bunu düzeltecek bir yol olmazdı (design → karar 2).
type NoteCount struct {
	TopicID string
	Status  domain.ReadingStatus
	Count   int
}

// NoteRepository, not kayıtlarının saklanması.
//
// HER metot kullanıcı kimliği alıyor ve bu bir tercih değil kural: hiçbir
// sorgu yalnız kayıt kimliğiyle çalışmaz (ADR-0012).
type NoteRepository interface {
	// Create, yeni not yazar ve atanan kimliği döner.
	Create(ctx context.Context, n domain.Note) (id string, err error)

	// FindByID, notu kimliğiyle arar.
	//
	// Kayıt yoksa ya da sahibi bu kullanıcı değilse ErrNoteNotFound döner.
	// İki durum AYIRT EDİLMİYOR: "var ama senin değil" demek kaydın
	// varlığını sızdırır (ADR-0012).
	FindByID(ctx context.Context, userID, id string) (domain.Note, error)

	// ListByTopicAndStatus, bir konu başlığının belirli statüdeki notlarını
	// döner.
	//
	// Sıra: EN SON GÜNCELLENEN ÖNCE. Okuma akışında üzerinde çalışılan not
	// elin altında olmalı (design → karar 3).
	//
	// Yalnız o konu başlığının DOĞRUDAN notları dönüyor; alt başlıkların
	// notları girmiyor. Alt ağaç toplaması istenirse ayrı bir iş.
	ListByTopicAndStatus(
		ctx context.Context, userID, topicID string, status domain.ReadingStatus,
	) ([]domain.Note, error)

	// CountByUser, kullanıcının bütün notlarının konu başlığı ve statü
	// kırılımındaki sayısını döner.
	//
	// TEK sorgu. Konu başlığı başına ayrı sorgu yapılsaydı yirmi başlıklı bir
	// ağaçta seksen sorgu olurdu ve ağaç her açılışta onları yenilerdi.
	//
	// Hiç not yoksa boş dilim döner, hata değil.
	CountByUser(ctx context.Context, userID string) ([]NoteCount, error)

	// UpdateTitle, notun adını değiştirir.
	UpdateTitle(ctx context.Context, userID, id, title string) error

	// AddSource, nota kaynak ekler ve eklenen kaydı döner.
	//
	// KİMLİĞİ DEPO ÜRETİYOR: istemci üretseydi aynı kimliği iki kere
	// gönderebilirdi.
	//
	// Eski tek alanlı `sourceUrl` taşıyan bir kayda yazarken o alan
	// listeye taşınıyor ve temizleniyor (07 design → karar 18).
	AddSource(ctx context.Context, userID, id string, s domain.Source) (domain.Source, error)

	// RemoveSource, kaynağı listeden çıkarır.
	RemoveSource(ctx context.Context, userID, id, sourceID string) error

	// UpdateBody, notun gövdesini yazar ve işareti kalkan açıklamaları
	// kayıttan ÇIKARIR.
	//
	// İkisi AYNI çağrıda çünkü birbirine bağlı: gövdeden bir işaret
	// kalkınca karşılığı olan iplik de kalkıyor (07 design → karar 10).
	// Ayrı çağrılar olsaydı araya bir hata girdiğinde gövde yeni,
	// açıklamalar eski kalabilirdi — ADR-0011 gömmeyi tam bu yüzden
	// seçti ve bu projede transaction yok.
	//
	// `removedAnnotationIDs` bir SİLME LİSTESİ; kalan açıklamalar
	// gönderilmiyor. Kalanların tamamı yazılsaydı bir yarış açılırdı:
	// oto-kayıt 1,2 saniyede bir çalışıyor ve bu çağrının okuduğu diziden
	// sonra eklenen bir halka, geri yazılan eski diziyle silinirdi.
	UpdateBody(
		ctx context.Context, userID, id string,
		body domain.Document, removedAnnotationIDs []string,
	) error

	// UpdateStatus, notun okuma statüsünü değiştirir.
	UpdateStatus(
		ctx context.Context, userID, id string, status domain.ReadingStatus,
	) error

	// UpdateTopic, notu başka bir konu başlığının altına taşır.
	//
	// Statüye DOKUNMUYOR: taşıma statüyü değiştirmez (01-kullanici-akislari
	// → 8). Tek metodun hem başlığı hem statüyü değiştirmesi, bu kuralın
	// kazara bozulmasına açık olurdu.
	UpdateTopic(ctx context.Context, userID, id, topicID string) error

	// Delete, notu siler.
	//
	// Açıklamaları ve halkaları için AYRI silme yok: notun dokümanının
	// içinde yaşıyorlar, tek `deleteOne` hepsini götürüyor (ADR-0011).
	Delete(ctx context.Context, userID, id string) error

	// --- Açıklama ---
	//
	// AÇIKLAMA SİLME METODU YOK ve bu bilinçli: istemci gövdeden işareti
	// kaldırıyor, gövde kaydı da karşılığı olmayan ipliği düşürüyor
	// (07 design → karar 13). Ayrı bir silme metodu iki yere dokunurdu
	// ve bu projede transaction yok.

	// AddAnnotation, nota yeni bir açıklama kaydı ekler ve ATANAN
	// kimliği döner.
	//
	// Kimliği DEPO üretiyor, `Create` ile aynı kalıpta: biçimi
	// veritabanının kimlik biçimi ve domain onu bilmiyor (ADR-0005).
	// İstemci üretseydi aynı kimliği iki kere gönderebilir ya da başka
	// bir açıklamanın kimliğini tahmin edebilirdi.
	//
	// Gövdedeki işareti İSTEMCİ koyuyor ve ilk oto-kayıtla geliyor. Sıra
	// bu yönde olmak zorunda: işaretin taşıdığı kimliği sunucu üretiyor,
	// yani kayıt önce doğmalı.
	//
	// Arada kalan pencerede kayıt var, işaret yok. Zararsız: gövde
	// kaydı işareti olmayan ipliği atar, kullanıcı da yeniden ekler.
	// Tersi olsaydı (işaret önce) tıklanınca açılmayan bir çizgi
	// kalırdı.
	AddAnnotation(
		ctx context.Context, userID, noteID, selectedText string,
	) (id string, err error)

	// AddTurn, bir ipliğin SONUNA halka ekler ve atanan kimliği döner.
	//
	// Sıra numarasını da depo veriyor: var olan en büyük numaranın bir
	// fazlası. İstemci veremez, çünkü ipliğin o anki hâlini bilmiyor.
	AddTurn(
		ctx context.Context, userID, noteID, annotationID string,
		payload domain.Document,
	) (turnID string, err error)

	// UpdateTurn, tek bir halkanın içeriğini değiştirir.
	//
	// YALNIZ o halka yazılıyor, iplik yeniden yazılmıyor: aynı anda
	// başka bir halka eklenirse onu kaybetmemek için.
	UpdateTurn(
		ctx context.Context, userID, noteID, annotationID, turnID string,
		payload domain.Document,
	) error

	// DeleteTurn, bir ipliğin tek halkasını siler.
	//
	// Kalan halkaların `seq` değerleri DEĞİŞMİYOR: bir halkaya verilen
	// numara ömrü boyunca aynı kalıyor, yoksa açık bir ipliğin
	// numaraları kullanıcının gözü önünde kayardı.
	DeleteTurn(
		ctx context.Context, userID, noteID, annotationID, turnID string,
	) error

	// SetFormTurn, ipliğin DİL NOTUNU yazar: yoksa ekler, varsa tazeler.
	//
	// TEK METOT İKİ İŞ, çünkü bir açıklamada en fazla bir dil notu
	// bulunuyor. Ayrı `AddForm` ve `UpdateForm` olsaydı çağıran önce
	// "var mı" diye sormak zorunda kalırdı ve iki istek arasında
	// ipliğin değişmediğini varsayardı.
	//
	// ALAN SIRASI VE GRUPLARI DA BU METOT YAZIYOR: ikisi de dil notunun
	// içinde duruyor ve tazelemede korunmaları gerekiyor. Çağıran
	// (handler) var olan hâli okuyup taşıyarak gönderiyor.
	SetFormTurn(
		ctx context.Context, userID, noteID, annotationID string,
		form domain.Form,
	) (turnID string, err error)

	// SetPartOrder, ipliğin PARÇA sırasını yazar.
	//
	// Parça: Etiketler · Açıklamalar · Dil notu. Halkaların `seq`
	// değerlerine DOKUNMUYOR — parça sırası ayrı bir alan, çünkü `seq`
	// bir halkayı tek başına işaret eden kimlik ve ömrü boyunca aynı
	// kalmak zorunda.
	SetPartOrder(
		ctx context.Context, userID, noteID, annotationID string,
		order []string,
	) error

	// AddTag, açıklamaya etiket takar.
	//
	// ETİKET AYRI BİR KAYIT DEĞİL, bir ad. Açıklamanın içinde bir dizi
	// olarak yaşıyor (ADR-0011): ayrı koleksiyon olsaydı her açıklama
	// okumasında ikinci bir sorgu gerekirdi ve etiketin tek başına bir
	// ömrü yok — takılı olduğu açıklama gidince o da gidiyor.
	//
	// Aynı ad ikinci kere takılamıyor ve bu SESSİZ: kullanıcı zaten
	// takılı olanı tekrar takmaya çalıştığında hata görmesi gereksiz,
	// istediği sonuç zaten duruyor.
	AddTag(ctx context.Context, userID, noteID, annotationID, tag string) error

	// RemoveTag, etiketi açıklamadan çıkarır.
	//
	// Aynı adın BAŞKA açıklamalardaki kullanımları etkilenmiyor: etiket
	// paylaşılan bir kayıt değil, her açıklamada ayrı duran bir ad.
	RemoveTag(ctx context.Context, userID, noteID, annotationID, tag string) error
}
