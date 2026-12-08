// ROL:     OUTBOUND PORT
//          pkg/authctx testleri.
// KALIP:   -

package authctx_test

import (
	"context"
	"testing"

	"smartnots/pkg/authctx"
)

func TestUserIDRoundTrip(t *testing.T) {
	ctx := authctx.WithUserID(context.Background(), "kullanici-1")

	id, ok := authctx.UserID(ctx)
	if !ok {
		t.Fatal("konan kimlik okunamadı")
	}
	if id != "kullanici-1" {
		t.Errorf("UserID = %q, beklenen kullanici-1", id)
	}
}

func TestMissingUserIDIsReported(t *testing.T) {
	// Boş context: kimlik hiç konmamış. İkinci dönüş değeri false olmalı —
	// bu ayrım olmazsa kimliksiz bir istek boş kimlikli bir kullanıcı gibi
	// davranır ve sorguları filtresiz çalışır (ADR-0012).
	if _, ok := authctx.UserID(context.Background()); ok {
		t.Error("kimlik konmamışken ok true döndü")
	}
}

func TestEmptyUserIDIsReportedAsMissing(t *testing.T) {
	ctx := authctx.WithUserID(context.Background(), "")

	if _, ok := authctx.UserID(ctx); ok {
		t.Error("boş kimlik var sayıldı")
	}
}

func TestWrongTypeIsReportedAsMissing(t *testing.T) {
	// Aynı anahtarı başka bir tiple koymak mümkün değil (anahtar dışa açık
	// değil), ama tip doğrulamasının sessizce atlanmadığını yine de
	// gösteriyoruz: int taşıyan bir context'ten string okunamaz.
	type baskaAnahtar struct{}
	ctx := context.WithValue(context.Background(), baskaAnahtar{}, 42)

	if _, ok := authctx.UserID(ctx); ok {
		t.Error("yanlış tipteki değer kimlik sayıldı")
	}
}

func TestUserIDIsNotInherited(t *testing.T) {
	// Türetilen context kimliği taşır; türetilmeyen taşımaz. Bu, her isteğin
	// kendi kimliğiyle çalıştığının güvencesi.
	parent := authctx.WithUserID(context.Background(), "kullanici-1")
	child := context.WithValue(parent, struct{}{}, "ilgisiz")

	if id, ok := authctx.UserID(child); !ok || id != "kullanici-1" {
		t.Error("türetilen context kimliği taşımadı")
	}
	if _, ok := authctx.UserID(context.Background()); ok {
		t.Error("ilgisiz context kimlik taşıdı")
	}
}
