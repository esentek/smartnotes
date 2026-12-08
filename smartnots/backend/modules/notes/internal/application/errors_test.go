// ROL:     INBOUND PORT
//          Hataların doğru HTTP sınıfına düştüğünü doğrular.
// KALIP:   -

package application_test

import (
	"errors"
	"testing"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
)

// TestEachErrorHasTheRightKind, her hatanın doğru sınıfa düştüğünü
// doğrular.
//
// Sınıf HTTP koduna çevriliyor, dolayısıyla yanlış sınıf yanlış durum kodu
// demek. En kritik ikisi:
//
//	not_found  -> 404, çünkü başkasının kaydı için 403 dönmek kaydın var
//	              olduğunu söyler (ADR-0012)
//	not_empty  -> 409, çünkü istek biçimsel olarak doğru ve mevcut durumla
//	              çelişiyor
func TestEachErrorHasTheRightKind(t *testing.T) {
	cases := []struct {
		name string
		err  error
		kind apperr.Kind
		code string
	}{
		{"konu başlığı yok", application.ErrTopicNotFound(),
			apperr.KindNotFound, "topic.not_found"},
		{"üst başlık yok", application.ErrParentNotFound(),
			apperr.KindNotFound, "topic.parent_not_found"},
		{"ad alınmış", application.ErrNameTaken(),
			apperr.KindConflict, "topic.name_taken"},
		{"ad geçersiz", application.ErrNameInvalid("boş"),
			apperr.KindInvalid, "topic.name_invalid"},
		{"derinlik aşımı", application.ErrDepthExceeded(),
			apperr.KindInvalid, "topic.depth_exceeded"},
		{"döngü", application.ErrCycle(),
			apperr.KindInvalid, "topic.cycle"},
		{"dolu konu başlığı", application.ErrNotEmpty(),
			apperr.KindConflict, "topic.not_empty"},
	}

	for _, c := range cases {
		ae, ok := apperr.From(c.err)
		if !ok {
			t.Errorf("%s: apperr değil", c.name)
			continue
		}
		if ae.Kind != c.kind {
			t.Errorf("%s: sınıf %v, beklenen %v", c.name, ae.Kind, c.kind)
		}
		if ae.Code != c.code {
			t.Errorf("%s: kod %q, beklenen %q", c.name, ae.Code, c.code)
		}
		if ae.Message == "" {
			t.Errorf("%s: kullanıcıya dönen mesaj boş", c.name)
		}
	}
}

// TestOwnershipFailureIsNotFoundNotForbidden, sahiplik hatasının 403
// değil 404 sınıfına düştüğünü doğrular.
//
// Ayrı bir test çünkü bu ADR-0012'nin en kolay ihlal edilen maddesi:
// "senin değil" demek doğal geliyor, ama o cevap kaydın var olduğunu
// söylüyor.
func TestOwnershipFailureIsNotFoundNotForbidden(t *testing.T) {
	err := application.ErrTopicNotFound()

	if apperr.IsKind(err, apperr.KindForbidden) {
		t.Error("sahiplik hatası Forbidden sınıfında — kaydın varlığını sızdırır")
	}
	if !apperr.IsNotFound(err) {
		t.Error("sahiplik hatası NotFound sınıfında değil")
	}
}

// TestDomainErrorsAreTranslated, domain hatalarının dışa dönen hataya
// çevrildiğini doğrular.
//
// Domain pkg/apperr'i bilmiyor; çeviri application'ın işi. Çevrilmeyen bir
// domain hatası dışarıya 500 olarak düşerdi — kullanıcının düzeltebileceği
// bir şey sunucu hatası gibi görünürdü.
func TestDomainErrorsAreTranslated(t *testing.T) {
	cases := []struct {
		name string
		in   error
		kind apperr.Kind
		code string
	}{
		{"boş ad", domain.ErrNameEmpty,
			apperr.KindInvalid, "topic.name_invalid"},
		{"uzun ad", domain.ErrNameTooLong,
			apperr.KindInvalid, "topic.name_invalid"},
		{"derinlik", domain.ErrDepthExceeded,
			apperr.KindInvalid, "topic.depth_exceeded"},
		{"döngü", domain.ErrCycle,
			apperr.KindInvalid, "topic.cycle"},
	}

	for _, c := range cases {
		got := application.FromDomainError(c.in)

		ae, ok := apperr.From(got)
		if !ok {
			t.Errorf("%s: çeviri apperr üretmedi", c.name)
			continue
		}
		if ae.Kind != c.kind {
			t.Errorf("%s: sınıf %v, beklenen %v", c.name, ae.Kind, c.kind)
		}
		if ae.Code != c.code {
			t.Errorf("%s: kod %q, beklenen %q", c.name, ae.Code, c.code)
		}
	}
}

// TestEmptyAndTooLongNameGiveDifferentMessages, iki ad hatasının aynı kodu
// taşıdığını ama farklı mesaj verdiğini doğrular.
//
// Kod tek çünkü istemcinin ikisini ayırt edip farklı davranmasına gerek
// yok. Mesaj farklı çünkü kullanıcıya hangisi olduğu söylenmeli.
func TestEmptyAndTooLongNameGiveDifferentMessages(t *testing.T) {
	bos, _ := apperr.From(application.FromDomainError(domain.ErrNameEmpty))
	uzun, _ := apperr.From(application.FromDomainError(domain.ErrNameTooLong))

	if bos.Message == uzun.Message {
		t.Errorf("iki ad hatası aynı mesajı veriyor: %q", bos.Message)
	}
}

// TestUnknownDomainErrorPassesThrough, tanınmayan bir hatanın olduğu gibi
// döndüğünü doğrular. Sarılsaydı hatanın nereden geldiği kaybolurdu.
func TestUnknownDomainErrorPassesThrough(t *testing.T) {
	ozel := errors.New("başka bir şey")

	if got := application.FromDomainError(ozel); !errors.Is(got, ozel) {
		t.Errorf("tanınmayan hata değişti: %v", got)
	}
}

// TestErrorsAreFreshEachCall, her çağrının yeni bir hata ürettiğini
// doğrular.
//
// Paket değişkeni olsaydı çağıran taraf mesajı yerinde değiştirip bütün
// uygulamanın gördüğü hatayı bozabilirdi.
func TestErrorsAreFreshEachCall(t *testing.T) {
	first, _ := apperr.From(application.ErrNotEmpty())
	second, _ := apperr.From(application.ErrNotEmpty())

	if first == second {
		t.Error("iki çağrı aynı hata nesnesini döndürdü")
	}

	first.Message = "bozuk"
	if second.Message == "bozuk" {
		t.Error("hatalar paylaşılıyor")
	}
}
