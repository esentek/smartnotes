// ROL:     COMPOSITION
//          pkg/apperr testleri.
// KALIP:   -

package apperr_test

import (
	"errors"
	"fmt"
	"testing"

	"smartnots/pkg/apperr"
)

func TestWrappedErrorIsUnwrappedFromChain(t *testing.T) {
	rootCause := errors.New("mongo: bağlantı yok")
	ae := apperr.NotFound("note.not_found", "Not bulunamadı").Wrap(rootCause)

	// Hata iki kez sarılıyor: gerçek kodda böyle oluyor — adapter apperr üretir,
	// handler fmt.Errorf ile bağlam ekler.
	wrapped := fmt.Errorf("not okunamadı: %w", ae)

	got, ok := apperr.From(wrapped)
	if !ok {
		t.Fatal("zincirden *apperr.Error çıkarılamadı")
	}
	if got.Code != "note.not_found" {
		t.Errorf("Code = %q, beklenen %q", got.Code, "note.not_found")
	}
	if got.Kind != apperr.KindNotFound {
		t.Errorf("Kind = %v, beklenen KindNotFound", got.Kind)
	}
	if !errors.Is(wrapped, rootCause) {
		t.Error("kök hata zincirde kayboldu")
	}
}

func TestErrorWithoutApperrIsUnexpected(t *testing.T) {
	plain := errors.New("düz hata")

	if _, ok := apperr.From(plain); ok {
		t.Error("apperr taşımayan hata için From true döndü")
	}
	if apperr.IsNotFound(plain) {
		t.Error("düz hata için IsNotFound true döndü")
	}
}

func TestIsNotFoundMatchesOnlyItsOwnKind(t *testing.T) {
	cases := map[string]struct {
		err  error
		want bool
	}{
		"not found":   {apperr.NotFound("x.not_found", "yok"), true},
		"invalid":     {apperr.Invalid("x.invalid", "geçersiz"), false},
		"conflict":    {apperr.Conflict("x.conflict", "çelişki"), false},
		"forbidden":   {apperr.Forbidden("x.forbidden", "yasak"), false},
		"beklenmeyen": {apperr.Unknown(errors.New("patladı")), false},
	}

	for name, c := range cases {
		if got := apperr.IsNotFound(c.err); got != c.want {
			t.Errorf("%s: IsNotFound = %v, beklenen %v", name, got, c.want)
		}
	}
}

func TestZeroValueKindIsUnexpected(t *testing.T) {
	// Kind belirtilmemiş bir hata beklenmeyen sayılmalı — yoksa unutulan bir
	// Kind sessizce 400 döner.
	var zero apperr.Error
	if zero.Kind != apperr.KindUnknown {
		t.Errorf("sıfır değer Kind = %v, beklenen KindUnknown", zero.Kind)
	}
}

func TestErrorMessageContainsCodeAndDescription(t *testing.T) {
	ae := apperr.Invalid("request.invalid_body", "istek gövdesi okunamadı")

	got := ae.Error()
	if got != "request.invalid_body: istek gövdesi okunamadı" {
		t.Errorf("Error() = %q", got)
	}
}
