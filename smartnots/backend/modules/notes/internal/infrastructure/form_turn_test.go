// SetFormTurn ve SetPartOrder'ın MongoDB karşılığının testleri.
// En riskli yer tazeleme: dizi filtresi yanlışsa ya hiçbir şey
// yazılmıyor ya da yanlış halka yazılıyor.

package infrastructure_test

import (
	"context"
	"strings"
	"testing"

	"smartnots/modules/notes/internal/domain"
)

// sampleForm, cümle şemasında geçerli bir dil notu.
func sampleForm(annotation string, questions ...string) domain.Form {
	f := domain.Form{
		SchemaID:    domain.SchemaSentence,
		Text:        "aggregate is a cluster of domain objects",
		Translation: "alan nesnelerinin bir kümesidir",
		Meaning:     annotation,
	}
	for _, s := range questions {
		f.Entries = append(f.Entries, domain.Entry{
			Question: s, Answer: "cevap: " + s,
		})
	}
	return f
}

func TestFormTurnRoundTrip(t *testing.T) {
	notes, topics := noteStore(t)
	ctx := context.Background()
	id, anotID := annotatedNote(t, notes, topics, "u-form-1")

	form, err := domain.ValidateForm(sampleForm("ilk hâli", "neden of alıyor"))
	if err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}

	turnID, err := notes.SetFormTurn(ctx, "u-form-1", id, anotID, form)
	if err != nil {
		t.Fatalf("dil notu yazılamadı: %v", err)
	}

	got, _ := notes.FindByID(ctx, "u-form-1", id)
	turn := domain.FormTurn(got.Annotations[0])
	if turn == nil {
		t.Fatal("dil notu geri okunamadı")
	}
	if turn.ID != turnID {
		t.Errorf("kimlik %q, beklenen %q", turn.ID, turnID)
	}
	if turn.Kind != domain.TurnKindForm {
		t.Errorf("halka türü %q", turn.Kind)
	}
	if turn.Form == nil {
		t.Fatal("form alanı boş döndü")
	}
	if turn.Form.Meaning != "ilk hâli" {
		t.Errorf("açıklama: %q", turn.Form.Meaning)
	}
	if len(turn.Form.Entries) != 1 ||
		turn.Form.Entries[0].Question != "neden of alıyor" {
		t.Errorf("kayıtlar bozuldu: %+v", turn.Form.Entries)
	}
	if len(turn.Form.FieldOrder) != 3 {
		t.Errorf("alan sırası yazılmadı: %v", turn.Form.FieldOrder)
	}
}

func TestSecondSetFormTurnRefreshesTheSameTurn(t *testing.T) {
	// Dizi filtresinin asıl sınavı: ikinci yazma var olan halkanın
	// ÜSTÜNE yazmalı, yenisini eklememeli.
	notes, topics := noteStore(t)
	ctx := context.Background()
	id, anotID := annotatedNote(t, notes, topics, "u-form-2")

	first, _ := domain.ValidateForm(sampleForm("ilk", "birinci soru"))
	turnID, err := notes.SetFormTurn(ctx, "u-form-2", id, anotID, first)
	if err != nil {
		t.Fatal(err)
	}

	second, _ := domain.ValidateForm(
		sampleForm("tazelendi", "birinci soru", "ikinci soru"))
	secondID, err := notes.SetFormTurn(ctx, "u-form-2", id, anotID, second)
	if err != nil {
		t.Fatal(err)
	}
	if secondID != turnID {
		t.Errorf("tazeleme yeni halka açtı: %q -> %q", turnID, secondID)
	}

	got, _ := notes.FindByID(ctx, "u-form-2", id)
	turns := got.Annotations[0].Turns

	var formCount int
	for _, tr := range turns {
		if tr.Kind == domain.TurnKindForm {
			formCount++
		}
	}
	if formCount != 1 {
		t.Fatalf("iplikte %d dil notu var, beklenen 1: %+v", formCount, turns)
	}

	turn := domain.FormTurn(got.Annotations[0])
	if turn.Form.Meaning != "tazelendi" {
		t.Errorf("içerik tazelenmedi: %q", turn.Form.Meaning)
	}
	if len(turn.Form.Entries) != 2 {
		t.Errorf("kayıt sayısı: %d", len(turn.Form.Entries))
	}
	if turn.Seq != 1 {
		t.Errorf("sıra numarası değişti: %d", turn.Seq)
	}
}

func TestRefreshDoesNotTouchFreeTurns(t *testing.T) {
	notes, topics := noteStore(t)
	ctx := context.Background()
	id, anotID := annotatedNote(t, notes, topics, "u-form-3")

	free := addTurn(t, notes, "u-form-3", id, anotID, "kendi notum")

	form, _ := domain.ValidateForm(sampleForm("ilk"))
	if _, err := notes.SetFormTurn(ctx, "u-form-3", id, anotID, form); err != nil {
		t.Fatal(err)
	}

	refreshed, _ := domain.ValidateForm(sampleForm("tazelendi", "yeni soru"))
	if _, err := notes.SetFormTurn(
		ctx, "u-form-3", id, anotID, refreshed); err != nil {
		t.Fatal(err)
	}

	got, _ := notes.FindByID(ctx, "u-form-3", id)
	var found bool
	for _, tr := range got.Annotations[0].Turns {
		if tr.ID != free {
			continue
		}
		found = true
		// `PlainText` sonda satır sonu bırakıyor; karşılaştırma
		// kırpılmadan yapılırsa test içerik bozulmadığı hâlde kırmızıya
		// düşüyor.
		if strings.TrimSpace(domain.PlainText(tr.Payload)) != "kendi notum" {
			t.Errorf("serbest halkanın içeriği bozuldu: %q",
				domain.PlainText(tr.Payload))
		}
	}
	if !found {
		t.Error("tazeleme serbest halkayı sildi")
	}
}

func TestFormTurnTextBecomesSearchable(t *testing.T) {
	// `PlainText` dil notunu boş görüyor; arama satırı onun alanlarını
	// ayrıca gezmezse içerik sessizce aranamaz olurdu.
	//
	// `aramaliNotDepo` KULLANILIYOR, `notDepo` değil: `$text` sorgusu
	// metin dizini olmadan hiç çalışmıyor ve dizinsiz bir testte bütün
	// aramalar hata verir.
	notes, topics := searchableNoteStore(t)
	ctx := context.Background()
	id, anotID := annotatedNote(t, notes, topics, "u-form-4")
	_ = anotID

	form, _ := domain.ValidateForm(
		sampleForm("bir sınır içinde tutulan nesneler", "neden of alıyor"))
	if _, err := notes.SetFormTurn(ctx, "u-form-4", id, anotID, form); err != nil {
		t.Fatal(err)
	}

	// Var olan arama yardımcısıyla sınanıyor: metin dizini üzerinden
	// gerçekten bulunuyor mu, yoksa yalnız kayda mı yazıldı.
	for _, wanted := range []string{"nesneler", "alıyor"} {
		found(t, "u-form-4", domain.SearchKindAnnotation, wanted, id)
	}
}

func TestFormTurnOnAnotherAccountsNoteIsNotFound(t *testing.T) {
	notes, topics := noteStore(t)
	ctx := context.Background()
	id, anotID := annotatedNote(t, notes, topics, "u-form-5")

	form, _ := domain.ValidateForm(sampleForm("başkasının yazdığı"))
	if _, err := notes.SetFormTurn(ctx, "baska-hesap", id, anotID, form); err == nil {
		t.Error("başka hesabın notuna dil notu yazıldı")
	}
}

func TestPartOrderRoundTrip(t *testing.T) {
	notes, topics := noteStore(t)
	ctx := context.Background()
	id, anotID := annotatedNote(t, notes, topics, "u-form-6")

	order := domain.NormalizePartOrder([]string{domain.PartForm, domain.PartTags})
	if err := notes.SetPartOrder(ctx, "u-form-6", id, anotID, order); err != nil {
		t.Fatalf("parça sırası yazılamadı: %v", err)
	}

	got, _ := notes.FindByID(ctx, "u-form-6", id)
	read := got.Annotations[0].PartOrder
	if len(read) != 3 {
		t.Fatalf("parça sırası: %v", read)
	}
	if read[0] != domain.PartForm || read[2] != domain.PartFree {
		t.Errorf("sıra bozuldu: %v", read)
	}
}

func TestPartOrderOnUnknownAnnotationIsNotFound(t *testing.T) {
	notes, topics := noteStore(t)
	ctx := context.Background()
	id, _ := annotatedNote(t, notes, topics, "u-form-7")

	err := notes.SetPartOrder(ctx, "u-form-7", id, "yok-boyle-bir-aciklama",
		domain.DefaultPartOrder())
	if err == nil {
		t.Error("olmayan açıklamaya parça sırası yazıldı")
	}
}
