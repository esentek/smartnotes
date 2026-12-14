// ROL:     INBOUND PORT
//          Modülün dışa dönen hataları. Her biri pkg/apperr üzerinden
//          kurulur; HTTP koduna çeviri pkg/httpserver'da (ADR-0014).
// KALIP:   -

package application

import (
	"errors"
	"fmt"

	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
)

// Hatalar FONKSİYON olarak duruyor, paket değişkeni olarak değil.
//
// Paket değişkeni olsaydı çağıran taraf onu yerinde değiştirebilirdi —
// bir yerde mesajı güncellemek bütün uygulamanın gördüğü hatayı bozardı.
// Her çağrı yeni bir hata üretiyor.

// ErrNoSession, istekte kullanıcı kimliği yok.
//
// Kod identity modülünün kullandığı kodun AYNISI (`auth.no_session`):
// istemci oturum kaybını tek yerde yakalıyor ve hangi modülden geldiğini
// bilmesi gerekmiyor. Kodun kendisi bir dizge olduğu için modüller
// arasında paylaşılması bağımlılık yaratmıyor.
func ErrNoSession() error {
	return apperr.Unauthorized("auth.no_session", "oturum bulunamadı")
}

// ErrTopicNotFound, konu başlığı yok ya da sahibi bu kullanıcı değil.
//
// İki durum AYIRT EDİLMİYOR. "Var ama senin değil" demek 403 dönmek
// olurdu ve bu kaydın varlığını söyler — bilgi sızıntısı (ADR-0012).
func ErrTopicNotFound() error {
	return apperr.NotFound("topic.not_found", "Konu başlığı bulunamadı.")
}

// ErrParentNotFound, verilen üst başlık yok ya da başka hesaba ait.
//
// Ayrı bir kod çünkü kullanıcıya gösterilecek mesaj farklı: silmeye
// çalıştığı konu başlığı değil, seçtiği üst başlık bulunamadı.
func ErrParentNotFound() error {
	return apperr.NotFound("topic.parent_not_found", "Üst başlık bulunamadı.")
}

// ErrNameTaken, aynı üst başlık altında bu ad zaten var.
//
// Conflict, Invalid değil: istek biçimsel olarak doğru, mevcut durumla
// çelişiyor.
func ErrNameTaken() error {
	return apperr.Conflict("topic.name_taken",
		"Bu adda bir başlık aynı üst başlığın altında zaten var.")
}

// ErrNameInvalid, ad biçim kurallarına uymuyor.
//
// Tek kod, değişken mesaj: istemcinin "boş" ile "çok uzun" arasında ayrım
// yapıp farklı davranmasına gerek yok, ikisinde de yapılacak şey adı
// düzeltmek. Ama kullanıcıya hangisi olduğu söylenmeli.
func ErrNameInvalid(message string) error {
	return apperr.Invalid("topic.name_invalid", message)
}

// ErrDepthExceeded, işlem ağacı derinlik sınırının ötesine taşıyor.
func ErrDepthExceeded() error {
	return apperr.Invalid("topic.depth_exceeded",
		"Konu ağacı en fazla 20 seviye derin olabilir. "+
			"Başlığı daha üst bir seviyeye taşı.")
}

// ErrCycle, bir konu başlığı kendi alt ağacına taşınmak isteniyor.
func ErrCycle() error {
	return apperr.Invalid("topic.cycle",
		"Bir başlık kendisinin ya da alt başlıklarının altına taşınamaz.")
}

// ErrNotEmpty, konu başlığı boş olmadığı için silinemiyor.
//
// Mesaj önce NEDENİ sonra NE YAPILACAĞINI söylüyor. Eski biçim
// ("konu başlığı boş değil; silmek için...") noktalı virgülle bağlanmış bir log
// satırı gibi okunuyordu ve kullanıcı ne yapacağını cümlenin ortasında
// arıyordu.
func ErrNotEmpty() error {
	return apperr.Conflict("topic.not_empty",
		"İçinde not ya da alt başlık var. Silmek için önce onları "+
			"başka bir başlığa taşı ya da sil.")
}

// FromDomainError, domain katmanının hatasını dışa dönen hataya çevirir.
//
// Çeviri BURADA, domain'de değil: domain pkg/apperr'i bilmiyor ve HTTP
// kodundan haberi yok (ADR-0005). Domain yalnız "ad çok uzun" diyor;
// bunun 400 olduğunu application söylüyor.
//
// Tanınmayan bir domain hatası olduğu gibi dönüyor — apperr.Unknown'a
// sarmıyoruz, çünkü sarsak çağıran taraf errors.Is ile asıl hatayı
// sorgulayabilmeyi kaybetmezdi ama hatanın nereden geldiği kaybolurdu.
// Sarma kararı en dıştaki katmanın işi.
func FromDomainError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNameEmpty):
		return ErrNameInvalid("Başlık adı boş olamaz.")
	case errors.Is(err, domain.ErrNameTooLong):
		return ErrNameInvalid("Başlık adı en fazla 100 karakter olabilir.")
	case errors.Is(err, domain.ErrDepthExceeded):
		return ErrDepthExceeded()
	case errors.Is(err, domain.ErrCycle):
		return ErrCycle()
	default:
		return err
	}
}

// ErrNoteNotFound, not yok ya da başka hesaba ait.
//
// İki durum AYIRT EDİLMİYOR. "Var ama senin değil" demek kaydın
// varlığını söyler; yetkisiz yanıtı da aynı şeyi yapardı. Bu yüzden
// biçim bulunamadı (ADR-0012).
func ErrNoteNotFound() error {
	return apperr.NotFound("note.not_found", "Not bulunamadı.")
}

// ErrTopicRequired, not bir konu başlığı verilmeden oluşturulmak isteniyor.
func ErrTopicRequired() error {
	return apperr.Invalid("note.topic_required",
		"Not bir konu başlığının altında açılır. Önce bir başlık seç.")
}

// ErrTitleInvalid, not adı biçim kurallarına uymuyor.
//
// Tek kod, değişken mesaj: istemcinin "boş" ile "çok uzun" arasında ayrım
// yapıp farklı davranmasına gerek yok, ikisinde de yapılacak şey adı
// düzeltmek. Ama kullanıcıya hangisi olduğu söylenmeli.
func ErrTitleInvalid(message string) error {
	return apperr.Invalid("note.title_invalid", message)
}

// ErrBodyTooLong, gövde üst sınırı aşıyor.
func ErrBodyTooLong() error {
	return apperr.Invalid("note.body_too_long",
		"Gövde en fazla 100.000 karakter olabilir. Notu bölmen gerekiyor.")
}

// ErrBodyNotADocument, gövde belge biçiminde gelmedi.
//
// Tanınmayan düğüm ve işaretler ATILIYOR, reddedilmiyor; bu hata yalnız
// gelen şeyin kökünün belge olmadığı hâl için — yani bir biçim
// sorunu değil, yanlış türde bir gövde.
func ErrBodyNotADocument() error {
	return apperr.Invalid("note.body_invalid",
		"Gövde beklenen biçimde gelmedi. Sayfayı yenileyip tekrar dene.")
}

// ErrSourceURLInvalid, kaynak linki kabul edilmeyen bir şema taşıyor.
func ErrSourceURLInvalid() error {
	return apperr.Invalid("note.source_url_invalid",
		"Kaynak linki http:// ya da https:// ile başlamalı.")
}

// ErrStatusInvalid, verilen okuma statüsü dört değerden biri değil.
func ErrStatusInvalid() error {
	return apperr.Invalid("note.status_invalid",
		"Okuma statüsü tanınmıyor. Dört statüden birini seç.")
}

// --- Açıklama hataları ---

// ErrAnnotationOverlap, iki açıklama aynı metni paylaşıyor.
//
// Mesaj kullanıcıya NE YAPACAĞINI söylüyor. "Kesişiyor" demek yetmez;
// o kelime kullanıcının ekranda gördüğü bir şeye karşılık gelmiyor.
func ErrAnnotationOverlap() error {
	return apperr.Invalid("annotation.overlap",
		"Bu seçim var olan bir açıklamayla aynı metni paylaşıyor. "+
			"Seçimi kısaltıp tekrar dene.")
}

// ErrAnnotationSplit, bir açıklamanın işareti gövdede ikiye bölünmüş.
//
// Arayüzden normal kullanımda OLUŞMUYOR: yapıştırma işareti düşürüyor
// (07 design → karar 9). Bu hata elle kurulmuş bir istek için.
func ErrAnnotationSplit() error {
	return apperr.Invalid("annotation.split",
		"Bir açıklamanın işareti gövdede tek parça olmalı. "+
			"Sayfayı yenileyip tekrar dene.")
}

// ErrAnnotationIDInvalid, açıklama kimliğinin biçimi bozuk.
func ErrAnnotationIDInvalid() error {
	return apperr.Invalid("annotation.id_invalid",
		"Açıklama kimliği tanınmıyor. Sayfayı yenileyip tekrar dene.")
}

// ErrAnnotationNotFound, aranan açıklama bu notta yok.
//
// NotFound, Forbidden DEĞİL: açıklama notun içinde yaşıyor ve nota
// erişimi olmayan biri için "yok" ile "senin değil" ayrımı yapılmıyor
// (ADR-0012).
func ErrAnnotationNotFound() error {
	return apperr.NotFound("annotation.not_found",
		"Açıklama bulunamadı.")
}

// ErrTurnNotFound, aranan halka bu iplikte yok.
func ErrTurnNotFound() error {
	return apperr.NotFound("annotation.turn_not_found",
		"Halka bulunamadı.")
}

// ErrSelectedTextInvalid, işaretlenecek metin boş ya da çok uzun.
func ErrSelectedTextInvalid(message string) error {
	return apperr.Invalid("annotation.selected_text_invalid", message)
}

// ErrTooManyAnnotations, not açıklama sınırını aşıyor.
func ErrTooManyAnnotations() error {
	return apperr.Invalid("annotation.too_many",
		"Bu notta en fazla 500 açıklama olabilir.")
}

// ErrTooManyTurns, iplik halka sınırını aşıyor.
func ErrTooManyTurns() error {
	return apperr.Invalid("annotation.too_many_turns",
		"Bir açıklamada en fazla 50 halka olabilir.")
}

// ErrTurnKindInvalid, halka türü tanınmıyor.
//
// İki tür var: serbest halka ve dil notu. Üçüncü bir tür gelirse
// istemci yanlış değer göndermiştir.
func ErrTurnKindInvalid() error {
	return apperr.Invalid("annotation.turn_kind_invalid",
		"Halka türü tanınmıyor.")
}

// ErrTurnInvalid, halkanın içeriği boş ya da çok uzun.
func ErrTurnInvalid(message string) error {
	return apperr.Invalid("annotation.turn_invalid", message)
}

// ErrTagInvalid, etiket adı boş ya da çok uzun.
func ErrTagInvalid(message string) error {
	return apperr.Invalid("annotation.tag_invalid", message)
}

// ErrFormInvalid, dil notunun içeriği kurallara uymuyor.
func ErrFormInvalid(message string) error {
	return apperr.Invalid("annotation.form_invalid", message)
}

// ErrPasteUnrecognized, yapıştırılan metinde dil notu bulunamadı.
//
// MESAJ DOĞRU YOLU SÖYLÜYOR. Bu kutu yalnız dil notu için; kullanıcı
// serbest yazı yapıştırmış olabilir ve ona ne yapacağını söylemeden
// reddetmek, onu çıkmaza sokardı.
func ErrPasteUnrecognized() error {
	return apperr.Invalid("annotation.paste_unrecognized",
		"Yapıştırdığın metinde dil notu bulunamadı. Dil modelinin verdiği "+
			"JSON bloğunu olduğu gibi yapıştır; kendi yazın için "+
			"\"Açıklama ekle\"yi kullan.")
}

// ErrTooManyTags, açıklama etiket sınırını aşıyor.
func ErrTooManyTags() error {
	return apperr.Invalid("annotation.too_many_tags",
		"Bir açıklamaya en fazla 20 etiket takılabilir.")
}

// FromNoteDomainError, not domain hatasını dışa dönen hataya çevirir.
//
// Konu başlığı tarafındaki FromDomainError'dan ayrı duruyor: aynı
// fonksiyona konsaydı iki ayrı kavramın hataları tek bir switch'te
// birikir ve hangi kodun hangi kavrama ait olduğu okunmaz hâle gelirdi.
func FromNoteDomainError(err error) error {
	switch {
	case errors.Is(err, domain.ErrTitleEmpty):
		return ErrTitleInvalid("Not adı boş olamaz.")
	case errors.Is(err, domain.ErrTitleTooLong):
		return ErrTitleInvalid("Not adı en fazla 200 karakter olabilir.")
	case errors.Is(err, domain.ErrBodyNotADocument):
		return ErrBodyNotADocument()
	case errors.Is(err, domain.ErrBodyTooLong):
		return ErrBodyTooLong()
	case errors.Is(err, domain.ErrSourceURLScheme):
		return ErrSourceURLInvalid()
	case errors.Is(err, domain.ErrStatusInvalid):
		return ErrStatusInvalid()
	case errors.Is(err, domain.ErrTopicRequired):
		return ErrTopicRequired()

	// Açıklama tarafı.
	case errors.Is(err, domain.ErrAnnotationOverlap):
		return ErrAnnotationOverlap()
	case errors.Is(err, domain.ErrAnnotationSplit):
		return ErrAnnotationSplit()
	case errors.Is(err, domain.ErrTooManySources):
		return ErrTooManySources()
	case errors.Is(err, domain.ErrSourceLabelTooLong):
		return ErrSourceLabelTooLong()
	case errors.Is(err, domain.ErrSourceNotFound):
		// Kaynak yok: notun kendisi bulunamamış gibi değil, ayrı bir
		// cevap. Not bu kullanıcının (yukarıda doğrulandı), yani
		// sızdıracak bir şey yok.
		return ErrSourceNotFound()

	case errors.Is(err, domain.ErrFileNotFound):
		return ErrFileNotFound()
	case errors.Is(err, domain.ErrFileIDInvalid):
		// Biçimi bozuk kimlik de YOK sayılıyor: ayrı bir cevap, kaydın
		// varlığı hakkında bir şey söylemese de istemciye iki ayrı yol
		// açardı (ADR-0012).
		return ErrFileNotFound()
	case errors.Is(err, domain.ErrFileTypeNotAllowed):
		return ErrFileTypeNotAllowed()
	case errors.Is(err, domain.ErrFileEmpty):
		return ErrFileEmpty()
	case errors.Is(err, domain.ErrFileStoreUnavailable):
		return ErrFileStoreUnavailable()

	case errors.Is(err, domain.ErrAnnotationIDInvalid):
		return ErrAnnotationIDInvalid()
	case errors.Is(err, domain.ErrAnnotationNotFound):
		return ErrAnnotationNotFound()
	case errors.Is(err, domain.ErrTurnNotFound):
		return ErrTurnNotFound()
	case errors.Is(err, domain.ErrSelectedTextEmpty):
		return ErrSelectedTextInvalid("İşaretlenecek metin boş olamaz.")
	case errors.Is(err, domain.ErrSelectedTextTooLong):
		return ErrSelectedTextInvalid(
			"Seçim en fazla 2.000 karakter olabilir.")
	case errors.Is(err, domain.ErrTooManyAnnotations):
		return ErrTooManyAnnotations()
	case errors.Is(err, domain.ErrTooManyTurns):
		return ErrTooManyTurns()
	case errors.Is(err, domain.ErrTurnKindInvalid):
		return ErrTurnKindInvalid()
	case errors.Is(err, domain.ErrTurnEmpty):
		return ErrTurnInvalid("Halka boş olamaz.")
	case errors.Is(err, domain.ErrTurnTooLong):
		return ErrTurnInvalid("Halka en fazla 10.000 karakter olabilir.")
	case errors.Is(err, domain.ErrFormLabelTooLong):
		return ErrFormInvalid("Dil notunun adı en fazla 80 karakter olabilir.")
	case errors.Is(err, domain.ErrFormTooLong):
		return ErrFormInvalid("Dil notu en fazla 30.000 karakter olabilir.")
	case errors.Is(err, domain.ErrSchemaInvalid):
		return ErrFormInvalid("Skill şeması tanınmıyor.")
	case errors.Is(err, domain.ErrFormMissing):
		return ErrFormInvalid("Dil notunun içeriği boş.")
	case errors.Is(err, domain.ErrFormOnFreeTurn):
		return ErrFormInvalid("Serbest halka şema alanı taşıyamaz.")
	case errors.Is(err, domain.ErrTooManyEntries):
		return ErrFormInvalid("Dil notunda en fazla 100 kayıt olabilir.")
	case errors.Is(err, domain.ErrTooManyGroups):
		return ErrFormInvalid("Dil notunda en fazla 20 grup olabilir.")
	case errors.Is(err, domain.ErrPasteUnrecognized):
		return ErrPasteUnrecognized()
	case errors.Is(err, domain.ErrTagEmpty):
		return ErrTagInvalid("Etiket adı boş olamaz.")
	case errors.Is(err, domain.ErrTagTooLong):
		return ErrTagInvalid("Etiket adı en fazla 50 karakter olabilir.")
	case errors.Is(err, domain.ErrTooManyTags):
		return ErrTooManyTags()

	default:
		return err
	}
}

// ---- Kaynaklar ----

// ErrTooManySources, not kaynak sınırına ulaştı.
func ErrTooManySources() error {
	return apperr.Invalid("source.too_many",
		fmt.Sprintf("Bir notta en fazla %d kaynak olabilir.", domain.MaxSources))
}

// ErrSourceLabelTooLong, kaynak adı çok uzun.
func ErrSourceLabelTooLong() error {
	return apperr.Invalid("source.label_too_long",
		fmt.Sprintf("Kaynak adı en fazla %d karakter olabilir.",
			domain.MaxSourceLabelRunes))
}

// ErrSourceNotFound, kaynak bu notta yok.
func ErrSourceNotFound() error {
	return apperr.NotFound("source.not_found", "Kaynak bulunamadı.")
}

// ---- Resim dosyası (ADR-0033) ----

// ErrFileNotFound, dosya yok ya da bu kullanıcının değil.
//
// İKİSİ AYNI CEVAP: ayrım yapılsaydı cevabın kendisi kaydın varlığını
// söylerdi (ADR-0012).
func ErrFileNotFound() error {
	return apperr.NotFound("file.not_found", "Dosya bulunamadı.")
}

// ErrFileTypeNotAllowed, dosya izin verilen resim tiplerinden biri değil.
func ErrFileTypeNotAllowed() error {
	return apperr.Invalid("file.type_not_allowed",
		"Yalnız PNG, JPEG, GIF ve WEBP resimler yüklenebiliyor.")
}

// ErrFileEmpty, dosyada hiç bayt yok.
func ErrFileEmpty() error {
	return apperr.Invalid("file.empty", "Dosya boş.")
}

// ErrFileTooLarge, dosya boyut sınırını aşıyor.
func ErrFileTooLarge(limitMB int64) error {
	return apperr.Invalid("file.too_large",
		fmt.Sprintf("Dosya en fazla %d MB olabilir.", limitMB))
}

// ErrFileStoreUnavailable, depo yapılandırılmamış.
//
// Uygulama bu ayar olmadan da açılıyor; resim kullanmayan bir kurulumu
// kullanmadığı bir ayar yüzünden kapatmak yanlış olurdu. Hata AÇIK
// olmak zorunda, yoksa kullanıcı yüklemenin niye olmadığını anlamıyor.
func ErrFileStoreUnavailable() error {
	return apperr.Unavailable("file.store_unavailable",
		"Resim deposu yapılandırılmamış; yönetici ayarı eksik.")
}

// --- Bölüm (ADR-0036) ---

// ErrSectionNotFound, bölüm yok, başka hesaba ait ya da verilen notun
// bölümü değil.
//
// ÜÇ durum da AYIRT EDİLMİYOR. "Var ama senin değil" ya da "var ama
// başka notta" demek kaydın varlığını sızdırır (ADR-0012).
func ErrSectionNotFound() error {
	return apperr.NotFound("section.not_found", "Bölüm bulunamadı.")
}

// ErrSectionTitleInvalid, bölüm adı biçim kurallarına uymuyor.
//
// Tek kod, değişken mesaj — not adıyla aynı kalıp: istemcinin "boş" ile
// "çok uzun" arasında ayrım yapıp farklı davranmasına gerek yok, ikisinde
// de yapılacak şey adı düzeltmek. Ama kullanıcıya hangisi olduğu
// söylenmeli.
func ErrSectionTitleInvalid(message string) error {
	return apperr.Invalid("section.title_invalid", message)
}

// ErrTooManySections, nottaki bölüm sayısı sınıra ulaşmış.
//
// Conflict, Invalid değil: istek biçimsel olarak doğru, mevcut durumla
// çatışıyor. Sebebi kullanıcıya yazılıyor — sessizce atlamak eklediğini
// kaybettirirdi.
func ErrTooManySections() error {
	return apperr.Conflict("section.too_many",
		"Bir notta en fazla 100 bölüm olabilir.")
}

// ErrSectionOrderInvalid, verilen sıra nottaki bölüm aralığının dışında.
func ErrSectionOrderInvalid() error {
	return apperr.Invalid("section.order_invalid",
		"Bölüm sırası geçersiz.")
}

// ErrSectionNesting, bölüm başka bir bölümün altına konulmak isteniyor.
//
// Bölümler DÜZ (ADR-0036 madde 3). İstek biçimsel olarak doğru ama
// modelde karşılığı yok; derinlik sayfa içinde ara başlıkla sağlanıyor.
func ErrSectionNesting() error {
	return apperr.Invalid("section.nesting_unsupported",
		"Bölümün alt bölümü olamaz. Sayfa içinde ara başlık kullanılır.")
}

// FromSectionDomainError, bölüm domain hatasını dışa dönen hataya
// çevirir.
//
// BÖLÜME ÖZEL olanları kendisi eşliyor, GERİ KALANI
// `FromNoteDomainError`'a DEVREDİYOR.
//
// İlk yazımda bütün dallar burada kopyalanmıştı ve iki eşleyici
// arasında kayma oluştu: halka ve etiket hataları buraya yazılmamıştı,
// dolayısıyla boş bir halka 400 yerine 500 dönüyordu. Hata rota
// testinde çıktı.
//
// Devretmenin doğru olmasının sebebi şu: bölümün gövdesi, açıklaması,
// halkası ve etiketi notunkiyle AYNI kurallara tabi (ADR-0036 madde 5)
// ve kullanıcıya gösterilecek mesaj da aynı. Farklı olan yalnız
// bölümün kendi hataları — ad, sıra, sayı sınırı, iç içelik.
func FromSectionDomainError(err error) error {
	switch {
	case errors.Is(err, domain.ErrSectionTitleEmpty):
		return ErrSectionTitleInvalid("Bölüm adı boş olamaz.")
	case errors.Is(err, domain.ErrSectionTitleTooLong):
		return ErrSectionTitleInvalid(
			"Bölüm adı en fazla 200 karakter olabilir.")
	case errors.Is(err, domain.ErrTooManySections):
		return ErrTooManySections()
	case errors.Is(err, domain.ErrSectionOrderRange):
		return ErrSectionOrderInvalid()
	case errors.Is(err, domain.ErrSectionNesting):
		return ErrSectionNesting()
	case errors.Is(err, domain.ErrSectionNoteRequired):
		return ErrNoteNotFound()

	default:
		// Gövde, açıklama, halka ve etiket hataları NOTUN eşleyicisinden
		// geliyor. Burada tekrarlanmıyor: tekrarlanınca biri eksik
		// kaldı ve ham domain hatası 500'e düştü.
		return FromNoteDomainError(err)
	}
}
