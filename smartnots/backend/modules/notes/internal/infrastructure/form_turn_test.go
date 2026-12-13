// ROL:     DRIVEN ADAPTER
//          SetFormTurn ve SetPartOrder'ın MongoDB karşılığının testleri.
//          En riskli yer tazeleme: dizi filtresi yanlışsa ya hiçbir şey
//          yazılmıyor ya da yanlış halka yazılıyor.
// KALIP:   -

package infrastructure_test

import (
	"context"
	"strings"
	"testing"

	"smartnots/modules/notes/internal/domain"
)

// ornekForm, cümle şemasında geçerli bir dil notu.
func ornekForm(aciklama string, sorular ...string) domain.Form {
	f := domain.Form{
		SchemaID:    domain.SchemaSentence,
		Text:        "aggregate is a cluster of domain objects",
		Translation: "alan nesnelerinin bir kümesidir",
		Meaning:     aciklama,
	}
	for _, s := range sorular {
		f.Entries = append(f.Entries, domain.Entry{
			Question: s, Answer: "cevap: " + s,
		})
	}
	return f
}

func TestFormTurnRoundTrip(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	id, anotID := aciklamaliNot(t, notes, topics, "u-form-1")

	form, err := domain.ValidateForm(ornekForm("ilk hâli", "neden of alıyor"))
	if err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}

	turnID, err := notes.SetFormTurn(ctx, "u-form-1", id, anotID, form)
	if err != nil {
		t.Fatalf("dil notu yazılamadı: %v", err)
	}

	got, _ := notes.FindByID(ctx, "u-form-1", id)
	tur := domain.FormTurn(got.Annotations[0])
	if tur == nil {
		t.Fatal("dil notu geri okunamadı")
	}
	if tur.ID != turnID {
		t.Errorf("kimlik %q, beklenen %q", tur.ID, turnID)
	}
	if tur.Kind != domain.TurnKindForm {
		t.Errorf("halka türü %q", tur.Kind)
	}
	if tur.Form == nil {
		t.Fatal("form alanı boş döndü")
	}
	if tur.Form.Meaning != "ilk hâli" {
		t.Errorf("açıklama: %q", tur.Form.Meaning)
	}
	if len(tur.Form.Entries) != 1 ||
		tur.Form.Entries[0].Question != "neden of alıyor" {
		t.Errorf("kayıtlar bozuldu: %+v", tur.Form.Entries)
	}
	if len(tur.Form.FieldOrder) != 3 {
		t.Errorf("alan sırası yazılmadı: %v", tur.Form.FieldOrder)
	}
}

func TestSecondSetFormTurnRefreshesTheSameTurn(t *testing.T) {
	// Dizi filtresinin asıl sınavı: ikinci yazma var olan halkanın
	// ÜSTÜNE yazmalı, yenisini eklememeli.
	notes, topics := notDepo(t)
	ctx := context.Background()
	id, anotID := aciklamaliNot(t, notes, topics, "u-form-2")

	ilk, _ := domain.ValidateForm(ornekForm("ilk", "birinci soru"))
	turnID, err := notes.SetFormTurn(ctx, "u-form-2", id, anotID, ilk)
	if err != nil {
		t.Fatal(err)
	}

	ikinci, _ := domain.ValidateForm(
		ornekForm("tazelendi", "birinci soru", "ikinci soru"))
	ikinciID, err := notes.SetFormTurn(ctx, "u-form-2", id, anotID, ikinci)
	if err != nil {
		t.Fatal(err)
	}
	if ikinciID != turnID {
		t.Errorf("tazeleme yeni halka açtı: %q -> %q", turnID, ikinciID)
	}

	got, _ := notes.FindByID(ctx, "u-form-2", id)
	turns := got.Annotations[0].Turns

	var formSayisi int
	for _, tr := range turns {
		if tr.Kind == domain.TurnKindForm {
			formSayisi++
		}
	}
	if formSayisi != 1 {
		t.Fatalf("iplikte %d dil notu var, beklenen 1: %+v", formSayisi, turns)
	}

	tur := domain.FormTurn(got.Annotations[0])
	if tur.Form.Meaning != "tazelendi" {
		t.Errorf("içerik tazelenmedi: %q", tur.Form.Meaning)
	}
	if len(tur.Form.Entries) != 2 {
		t.Errorf("kayıt sayısı: %d", len(tur.Form.Entries))
	}
	if tur.Seq != 1 {
		t.Errorf("sıra numarası değişti: %d", tur.Seq)
	}
}

func TestRefreshDoesNotTouchFreeTurns(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	id, anotID := aciklamaliNot(t, notes, topics, "u-form-3")

	serbest := halkaEkle(t, notes, "u-form-3", id, anotID, "kendi notum")

	form, _ := domain.ValidateForm(ornekForm("ilk"))
	if _, err := notes.SetFormTurn(ctx, "u-form-3", id, anotID, form); err != nil {
		t.Fatal(err)
	}

	tazelenmis, _ := domain.ValidateForm(ornekForm("tazelendi", "yeni soru"))
	if _, err := notes.SetFormTurn(
		ctx, "u-form-3", id, anotID, tazelenmis); err != nil {
		t.Fatal(err)
	}

	got, _ := notes.FindByID(ctx, "u-form-3", id)
	var bulundu bool
	for _, tr := range got.Annotations[0].Turns {
		if tr.ID != serbest {
			continue
		}
		bulundu = true
		// `PlainText` sonda satır sonu bırakıyor; karşılaştırma
		// kırpılmadan yapılırsa test içerik bozulmadığı hâlde kırmızıya
		// düşüyor.
		if strings.TrimSpace(domain.PlainText(tr.Payload)) != "kendi notum" {
			t.Errorf("serbest halkanın içeriği bozuldu: %q",
				domain.PlainText(tr.Payload))
		}
	}
	if !bulundu {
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
	notes, topics := aramaliNotDepo(t)
	ctx := context.Background()
	id, anotID := aciklamaliNot(t, notes, topics, "u-form-4")
	_ = anotID

	form, _ := domain.ValidateForm(
		ornekForm("bir sınır içinde tutulan nesneler", "neden of alıyor"))
	if _, err := notes.SetFormTurn(ctx, "u-form-4", id, anotID, form); err != nil {
		t.Fatal(err)
	}

	// Var olan arama yardımcısıyla sınanıyor: metin dizini üzerinden
	// gerçekten bulunuyor mu, yoksa yalnız kayda mı yazıldı.
	for _, aranan := range []string{"nesneler", "alıyor"} {
		bulundu(t, "u-form-4", domain.SearchKindAnnotation, aranan, id)
	}
}

func TestFormTurnOnAnotherAccountsNoteIsNotFound(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	id, anotID := aciklamaliNot(t, notes, topics, "u-form-5")

	form, _ := domain.ValidateForm(ornekForm("başkasının yazdığı"))
	if _, err := notes.SetFormTurn(ctx, "baska-hesap", id, anotID, form); err == nil {
		t.Error("başka hesabın notuna dil notu yazıldı")
	}
}

func TestPartOrderRoundTrip(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	id, anotID := aciklamaliNot(t, notes, topics, "u-form-6")

	sira := domain.NormalizePartOrder([]string{domain.PartForm, domain.PartTags})
	if err := notes.SetPartOrder(ctx, "u-form-6", id, anotID, sira); err != nil {
		t.Fatalf("parça sırası yazılamadı: %v", err)
	}

	got, _ := notes.FindByID(ctx, "u-form-6", id)
	okunan := got.Annotations[0].PartOrder
	if len(okunan) != 3 {
		t.Fatalf("parça sırası: %v", okunan)
	}
	if okunan[0] != domain.PartForm || okunan[2] != domain.PartFree {
		t.Errorf("sıra bozuldu: %v", okunan)
	}
}

func TestPartOrderOnUnknownAnnotationIsNotFound(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	id, _ := aciklamaliNot(t, notes, topics, "u-form-7")

	err := notes.SetPartOrder(ctx, "u-form-7", id, "yok-boyle-bir-aciklama",
		domain.DefaultPartOrder())
	if err == nil {
		t.Error("olmayan açıklamaya parça sırası yazıldı")
	}
}
