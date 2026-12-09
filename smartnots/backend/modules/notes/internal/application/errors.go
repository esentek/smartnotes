// ROL:     INBOUND PORT
//          Modülün dışa dönen hataları. Her biri pkg/apperr üzerinden
//          kurulur; HTTP koduna çeviri pkg/httpserver'da (ADR-0014).
// KALIP:   -

package application

import (
	"errors"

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
	default:
		return err
	}
}
