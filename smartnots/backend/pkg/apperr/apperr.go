// ROL:     COMPOSITION
//          Uygulamanın tek hata tipi. Her katman bu tipi üretir, yalnız
//          pkg/httpserver tarafı onu HTTP koduna çevirir (ADR-0014).
//          Alan bilgisi taşımaz.
// KALIP:   -

package apperr

import (
	"errors"
	"fmt"
)

// Kind, hatanın türünü söyler. HTTP kodu bu türden türetilir; çeviri
// pkg/httpserver içindedir, burada değil — bu paket HTTP bilmez.
type Kind int

const (
	// KindUnknown, beklenmeyen hata. İstemciye tek tip 500 döner ve log'a
	// yazılır. Sıfır değer olması bilinçli: Kind'ı belirtilmemiş bir hata
	// beklenmeyen sayılır.
	KindUnknown Kind = iota

	// KindInvalid, istek yanlış: eksik alan, çözülemeyen gövde, geçersiz değer.
	KindInvalid

	// KindUnauthorized, kimlik yok ya da geçersiz.
	KindUnauthorized

	// KindForbidden, kimlik var ama yetki yok.
	//
	// Dikkat: başkasının kaydına erişim denemesi bu tür DEĞİLDİR; o KindNotFound
	// döner, çünkü 403 kaydın var olduğunu söyler ve bu bile bilgi sızıntısıdır
	// (ADR-0012).
	KindForbidden

	// KindNotFound, kayıt yok — ya da sahibi değilsin.
	KindNotFound

	// KindConflict, istek mevcut durumla çelişiyor: aynı e-posta ikinci kez,
	// dolu bir konu başlığını silme denemesi.
	KindConflict

	// KindUnavailable, istek doğru ama SUNUCU o işi şu an yapamıyor:
	// bir ayar eksik, bir kaynak yapılandırılmamış.
	//
	// KindUnknown'dan ayrı duruyor çünkü beklenmeyen bir hata değil —
	// sebebi biliniyor ve kullanıcıya SÖYLENEBİLİR. Unknown'a
	// konsaydı istemci "beklenmeyen hata" görür, kurulumu yapan kişi
	// (ki bu projede aynı kişi) neyi düzelteceğini bilemezdi.
	KindUnavailable
)

func (k Kind) String() string {
	switch k {
	case KindInvalid:
		return "invalid"
	case KindUnauthorized:
		return "unauthorized"
	case KindForbidden:
		return "forbidden"
	case KindNotFound:
		return "not_found"
	case KindConflict:
		return "conflict"
	case KindUnavailable:
		return "unavailable"
	default:
		return "unknown"
	}
}

// Error, uygulamanın hata tipi.
//
// Code ile Message ayrı: Code'u makine okur (istemci ona göre davranır),
// Message'ı insan okur (kullanıcıya gösterilir). Bu yüzden Code İngilizce ve
// sabit, Message Türkçe (ADR-0024).
type Error struct {
	Kind    Kind
	Code    string
	Message string

	// err, sarılan asıl hata. Dışa açık değil; errors.Unwrap ile erişilir.
	err error
}

func (e *Error) Error() string {
	if e.err != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap, sarılan hatayı döner. errors.Is ve errors.As zincirde ilerleyebilsin
// diye var.
func (e *Error) Unwrap() error { return e.err }

// Wrap, mevcut bir apperr'e alt hata bağlar. Zinciri korumak için kullanılır:
// sürücü hatası yutulmaz, apperr'in altında taşınır.
func (e *Error) Wrap(err error) *Error {
	e.err = err
	return e
}

func newError(kind Kind, code, message string) *Error {
	return &Error{Kind: kind, Code: code, Message: message}
}

// Invalid, istek yanlış olduğunda kullanılır.
func Invalid(code, message string) *Error {
	return newError(KindInvalid, code, message)
}

// Unauthorized, kimlik yok ya da geçersiz olduğunda kullanılır.
func Unauthorized(code, message string) *Error {
	return newError(KindUnauthorized, code, message)
}

// Forbidden, kimlik var ama yetki yoksa kullanılır. Kayıt sahipliği için
// kullanılmaz — oraya NotFound gider (ADR-0012).
func Forbidden(code, message string) *Error {
	return newError(KindForbidden, code, message)
}

// NotFound, kayıt yoksa ya da isteyen kişi sahibi değilse kullanılır.
func NotFound(code, message string) *Error {
	return newError(KindNotFound, code, message)
}

// Conflict, istek mevcut durumla çelişiyorsa kullanılır.
func Conflict(code, message string) *Error {
	return newError(KindConflict, code, message)
}

// Unavailable, beklenmeyen bir hatayı apperr'e sarar. İstemciye tek tip 500 döner.
// Unavailable, sunucunun o işi şu an yapamadığı hata: eksik ayar,
// yapılandırılmamış kaynak. İstemci 503 görüyor ve mesaj okunuyor.
func Unavailable(code, message string) *Error {
	return newError(KindUnavailable, code, message)
}

func Unknown(err error) *Error {
	return (&Error{
		Kind:    KindUnknown,
		Code:    "internal.unexpected",
		Message: "beklenmeyen bir hata oluştu",
	}).Wrap(err)
}

// From, zincirde bir *Error varsa onu döner. Yoksa ikinci dönüş değeri false
// olur ve çağıran hatayı beklenmeyen sayar.
func From(err error) (*Error, bool) {
	var ae *Error
	if errors.As(err, &ae) {
		return ae, true
	}
	return nil, false
}

// IsKind, zincirdeki apperr'in türünü sorar.
func IsKind(err error, kind Kind) bool {
	ae, ok := From(err)
	return ok && ae.Kind == kind
}

// IsNotFound, en sık sorulan türün kısayolu: bir kaydın bulunamaması çağıran
// tarafta genelde hata değil, dallanma sebebidir.
func IsNotFound(err error) bool { return IsKind(err, KindNotFound) }
