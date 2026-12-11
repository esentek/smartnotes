// ROL:     INBOUND PORT
//          Etiket use case'lerinin testleri.
// KALIP:   -

package command_test

import (
	"strings"
	"testing"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/domain"
)

// etiketOrtam, bir not ve ona bağlı bir açıklama kurar.
func etiketOrtam(t *testing.T) (*notOrtam, string, string) {
	t.Helper()

	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	aid, err := e.notes.AddAnnotation(
		oturum(kullanici), kullanici, id, "Aggregate bir tutarlılık sınırıdır")
	if err != nil {
		t.Fatalf("test kurgusu: açıklama açılamadı: %v", err)
	}
	return e, id, aid
}

// etiketleri, bir açıklamanın etiketlerini döndürür.
func etiketleri(t *testing.T, n *application.NoteResponse, aid string) []string {
	t.Helper()

	for _, a := range n.Annotations {
		if a.ID == aid {
			return a.Tags
		}
	}
	t.Fatalf("açıklama %q yanıtta yok", aid)
	return nil
}

func TestTagIsAttachedToTheAnnotation(t *testing.T) {
	e, id, aid := etiketOrtam(t)

	got, err := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
		ID: id, AnnotationID: aid, Tag: "  aggregate  ",
	})
	if err != nil {
		t.Fatalf("takılamadı: %v", err)
	}

	tags := etiketleri(t, got, aid)
	if len(tags) != 1 || tags[0] != "aggregate" {
		t.Errorf("etiketler %v — kırpılmadı mı?", tags)
	}
}

func TestSecondTagJoinsTheFirst(t *testing.T) {
	e, id, aid := etiketOrtam(t)

	for _, ad := range []string{"aggregate", "ddd"} {
		if _, err := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
			ID: id, AnnotationID: aid, Tag: ad,
		}); err != nil {
			t.Fatalf("%q takılamadı: %v", ad, err)
		}
	}

	got, err := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
		ID: id, AnnotationID: aid, Tag: "tutarlılık",
	})
	if err != nil {
		t.Fatalf("takılamadı: %v", err)
	}

	if len(etiketleri(t, got, aid)) != 3 {
		t.Errorf("etiketler %v, beklenen 3 tane", etiketleri(t, got, aid))
	}
}

func TestSameTagIsNotAttachedTwice(t *testing.T) {
	// SESSİZ geçiyor: kullanıcının istediği sonuç zaten duruyor, hata
	// göstermek gereksiz bir engel olurdu.
	e, id, aid := etiketOrtam(t)

	for i := 0; i < 3; i++ {
		if _, err := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
			ID: id, AnnotationID: aid, Tag: "aggregate",
		}); err != nil {
			t.Fatalf("%d. deneme hata verdi: %v", i+1, err)
		}
	}

	got, _ := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
		ID: id, AnnotationID: aid, Tag: "ddd",
	})
	if len(etiketleri(t, got, aid)) != 2 {
		t.Errorf("etiketler %v, beklenen 2 tane", etiketleri(t, got, aid))
	}
}

func TestTagLimitIsEnforced(t *testing.T) {
	e, id, aid := etiketOrtam(t)

	for i := 0; i < domain.MaxTagsPerAnnotation; i++ {
		if _, err := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
			ID: id, AnnotationID: aid, Tag: "etiket-" + itoa(i),
		}); err != nil {
			t.Fatalf("%d. etiket takılamadı: %v", i, err)
		}
	}

	_, err := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
		ID: id, AnnotationID: aid, Tag: "bir-fazla",
	})
	wantCode(t, err, "annotation.too_many_tags")
}

func TestEmptyTagIsRefused(t *testing.T) {
	e, id, aid := etiketOrtam(t)

	for _, kotu := range []string{"", "   ", "\t\n"} {
		_, err := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
			ID: id, AnnotationID: aid, Tag: kotu,
		})
		wantCode(t, err, "annotation.tag_invalid")
	}
}

func TestTooLongTagIsRefused(t *testing.T) {
	e, id, aid := etiketOrtam(t)

	_, err := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
		ID: id, AnnotationID: aid,
		Tag: strings.Repeat("a", domain.MaxTagRunes+1),
	})
	wantCode(t, err, "annotation.tag_invalid")
}

func TestCaseIsKeptAsWritten(t *testing.T) {
	// BÜYÜK/KÜÇÜK HARF AYRIM SAYILIYOR (08 design → karar 9).
	//
	// Birleştirmek Türkçe'de elle yazılmış bir eşleme gerektiriyor:
	// `strings.ToLower` "I" harfini "i" yapıyor, Türkçe'de "ı" olması
	// gerekirken. Hatayı doğduğu yerde engellemek için istemci var olan
	// etiketleri öneriyor.
	e, id, aid := etiketOrtam(t)

	for _, ad := range []string{"Aggregate", "aggregate"} {
		if _, err := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
			ID: id, AnnotationID: aid, Tag: ad,
		}); err != nil {
			t.Fatalf("%q takılamadı: %v", ad, err)
		}
	}

	got, _ := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
		ID: id, AnnotationID: aid, Tag: "DDD",
	})

	tags := etiketleri(t, got, aid)
	if len(tags) != 3 {
		t.Fatalf("etiketler %v, beklenen 3 (iki yazım ayrı sayılmalı)", tags)
	}
}

func TestTagIsRemoved(t *testing.T) {
	e, id, aid := etiketOrtam(t)

	for _, ad := range []string{"aggregate", "ddd"} {
		if _, err := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
			ID: id, AnnotationID: aid, Tag: ad,
		}); err != nil {
			t.Fatalf("takılamadı: %v", err)
		}
	}

	got, err := e.rmTag.Handle(oturum(kullanici), &command.RemoveTagRequest{
		ID: id, AnnotationID: aid, Tag: "aggregate",
	})
	if err != nil {
		t.Fatalf("çıkarılamadı: %v", err)
	}

	tags := etiketleri(t, got, aid)
	if len(tags) != 1 || tags[0] != "ddd" {
		t.Errorf("etiketler %v, beklenen yalnız ddd", tags)
	}
}

func TestRemovingATagOfAnotherAnnotationDoesNotTouchThisOne(t *testing.T) {
	// Etiket paylaşılan bir kayıt değil, her açıklamada ayrı duran bir ad.
	e, id, aid := etiketOrtam(t)

	ikinci, err := e.notes.AddAnnotation(
		oturum(kullanici), kullanici, id, "ikinci cümle")
	if err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}

	for _, a := range []string{aid, ikinci} {
		if _, err := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
			ID: id, AnnotationID: a, Tag: "aggregate",
		}); err != nil {
			t.Fatalf("takılamadı: %v", err)
		}
	}

	got, err := e.rmTag.Handle(oturum(kullanici), &command.RemoveTagRequest{
		ID: id, AnnotationID: ikinci, Tag: "aggregate",
	})
	if err != nil {
		t.Fatalf("çıkarılamadı: %v", err)
	}

	if len(etiketleri(t, got, aid)) != 1 {
		t.Error("birinci açıklamanın etiketi de gitti")
	}
	if len(etiketleri(t, got, ikinci)) != 0 {
		t.Error("ikinci açıklamanın etiketi gitmedi")
	}
}

func TestTagOnAnotherAccountsNoteIsNotFound(t *testing.T) {
	// Cevap kaydın varlığını SÖYLEMİYOR (ADR-0012).
	e, id, aid := etiketOrtam(t)

	_, err := e.addTag.Handle(oturum(digeri), &command.AddTagRequest{
		ID: id, AnnotationID: aid, Tag: "aggregate",
	})
	wantCode(t, err, "note.not_found")
}

func TestTagOnAnUnknownAnnotationIsNotFound(t *testing.T) {
	e, id, _ := etiketOrtam(t)

	_, err := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
		ID: id, AnnotationID: "6512a1b2c3d4e5f6a7b8c9d0", Tag: "aggregate",
	})
	wantCode(t, err, "annotation.not_found")
}

// TestATagOnlyAnnotationSurvivesABodySave, YALNIZ ETİKETLİ bir cümlenin
// yaşadığını doğrular.
//
// 08 design → karar 1: etiketli cümle ayrı bir kayıt değil, açıklaması
// olmayan bir açıklama. Uzlaştırma kaydın İÇERİĞİNE değil gövdedeki
// İŞARETE bakıyor — bakmasaydı yazısı olmayan açıklama ilk gövde
// kaydında düşer, kullanıcı etiketini kaybederdi.
func TestATagOnlyAnnotationSurvivesABodySave(t *testing.T) {
	e, id, aid := etiketOrtam(t)

	if _, err := e.addTag.Handle(oturum(kullanici), &command.AddTagRequest{
		ID: id, AnnotationID: aid, Tag: "aggregate",
	}); err != nil {
		t.Fatalf("takılamadı: %v", err)
	}

	// Gövde, o açıklamanın işaretiyle birlikte kaydediliyor.
	got, err := e.body.Handle(oturum(kullanici), &command.UpdateBodyRequest{
		ID:   id,
		Body: anGovde(domain.Node{Type: "text", Text: "cümle", Marks: []domain.Mark{anIsaret(aid)}}),
	})
	if err != nil {
		t.Fatalf("gövde kaydedilemedi: %v", err)
	}

	if len(got.Annotations) != 1 {
		t.Fatalf("%d açıklama kaldı, beklenen 1 — halkasız kayıt düştü",
			len(got.Annotations))
	}
	if len(got.Annotations[0].Tags) != 1 {
		t.Errorf("etiketler %v", got.Annotations[0].Tags)
	}
	if len(got.Annotations[0].Turns) != 0 {
		t.Errorf("halka doğmuş: %v", got.Annotations[0].Turns)
	}
}
