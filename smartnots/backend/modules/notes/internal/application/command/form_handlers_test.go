// ROL:     INBOUND PORT
//          Dil notu use case'lerinin testleri: yapıştırmadan form
//          yazma, tazelemenin tek halka tutması ve kullanıcının
//          düzenini koruması, formun düzeni ve ipliğin parça sırası.
// KALIP:   -

package command_test

import (
	"context"
	"testing"

	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/domain"
)

// yapistirma, dil modelinin verdiği cevabın gerçekçi hâli.
func yapistirma(kayitlar string) string {
	return "Şöyle açıklayayım, sonra JSON'u veriyorum:\n\n" +
		"```json\n" +
		`{"schemaId":"sentence",` +
		`"text":"aggregate is a cluster of domain objects",` +
		`"translation":"aggregate, alan nesnelerinin bir kümesidir",` +
		`"meaning":"Bir sınır içinde tutulan nesneler bütünü.",` +
		`"entries":[` + kayitlar + `]}` +
		"\n```\n"
}

func kayitJSON(soru, cevap string) string {
	return `{"title":"baslik","question":"` + soru + `","answer":"` + cevap + `"}`
}

// formOrtami, dil notu testleri için not ve açıklama hazırlar.
func formOrtami(t *testing.T) (*notOrtam, string, string) {
	t.Helper()

	e := notKur()
	baslikID := e.baslik(t, kullanici, "Yazılım")
	notID := e.not(t, kullanici, baslikID, "Aggregate nedir", domain.StatusToRead)

	aciklamaID, err := e.notes.AddAnnotation(
		context.Background(), kullanici, notID, "aggregate is a cluster")
	if err != nil {
		t.Fatalf("test kurgusu: açıklama açılamadı: %v", err)
	}
	return e, notID, aciklamaID
}

// dilNotu, notun ipliğindeki dil notunu bulur.
func dilNotu(t *testing.T, e *notOrtam, notID, aciklamaID string) domain.Turn {
	t.Helper()

	n, err := e.notes.FindByID(context.Background(), kullanici, notID)
	if err != nil {
		t.Fatalf("not okunamadı: %v", err)
	}
	for _, a := range n.Annotations {
		if a.ID != aciklamaID {
			continue
		}
		if f := domain.FormTurn(a); f != nil {
			return *f
		}
		t.Fatal("iplikte dil notu yok")
	}
	t.Fatal("açıklama bulunamadı")
	return domain.Turn{}
}

// --- Yapıştırmadan dil notu ---

func TestPastedAnswerBecomesALanguageNote(t *testing.T) {
	e, notID, aciklamaID := formOrtami(t)

	_, err := e.setForm.Handle(oturum(kullanici), &command.SetFormRequest{
		ID:           notID,
		AnnotationID: aciklamaID,
		SchemaID:     domain.SchemaSentence,
		Pasted:       yapistirma(kayitJSON("neden of alıyor", "ilgi kurar")),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	tur := dilNotu(t, e, notID, aciklamaID)
	if tur.Kind != domain.TurnKindForm {
		t.Errorf("halka türü %q", tur.Kind)
	}
	if tur.Form.Text != "aggregate is a cluster of domain objects" {
		t.Errorf("İngilizce metin: %q", tur.Form.Text)
	}
	if len(tur.Form.Entries) != 1 {
		t.Fatalf("kayıt sayısı: %d", len(tur.Form.Entries))
	}
	if tur.Form.Entries[0].Answer != "ilgi kurar" {
		t.Errorf("kayıt cevabı: %q", tur.Form.Entries[0].Answer)
	}
}

func TestUnrecognizedPasteIsRejectedAndNothingIsStored(t *testing.T) {
	// Bu kutu yalnız dil notu için: tanınmayan metin SESSİZCE serbest
	// halkaya düşmüyor, çünkü kullanıcı yanlış kutuya yapıştırmış olur
	// ve istemediği yere kayıt açılırdı.
	e, notID, aciklamaID := formOrtami(t)

	_, err := e.setForm.Handle(oturum(kullanici), &command.SetFormRequest{
		ID:           notID,
		AnnotationID: aciklamaID,
		SchemaID:     domain.SchemaSentence,
		Pasted:       "Bu cümle şu anlama geliyor, gramer olarak da özne yüklem.",
	})
	if err == nil {
		t.Fatal("tanınmayan yapıştırma kabul edildi")
	}

	n, _ := e.notes.FindByID(context.Background(), kullanici, notID)
	for _, a := range n.Annotations {
		if a.ID == aciklamaID && len(a.Turns) != 0 {
			t.Errorf("reddedilen yapıştırma kayıt açtı: %v", a.Turns)
		}
	}
}

func TestLanguageNoteOnAnotherAccountsNoteIsRejected(t *testing.T) {
	e, notID, aciklamaID := formOrtami(t)

	_, err := e.setForm.Handle(oturum(digeri), &command.SetFormRequest{
		ID:           notID,
		AnnotationID: aciklamaID,
		SchemaID:     domain.SchemaSentence,
		Pasted:       yapistirma(""),
	})
	if err == nil {
		t.Error("başka hesabın notuna dil notu yazıldı")
	}
}

// --- Tazeleme ---

func TestSecondPasteRefreshesInsteadOfAdding(t *testing.T) {
	e, notID, aciklamaID := formOrtami(t)
	oturumu := oturum(kullanici)

	ilk := &command.SetFormRequest{
		ID: notID, AnnotationID: aciklamaID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(kayitJSON("birinci soru", "birinci cevap")),
	}
	if _, err := e.setForm.Handle(oturumu, ilk); err != nil {
		t.Fatal(err)
	}
	ilkHalka := dilNotu(t, e, notID, aciklamaID)

	ikinci := &command.SetFormRequest{
		ID: notID, AnnotationID: aciklamaID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(
			kayitJSON("birinci soru", "birinci cevap") + "," +
				kayitJSON("ikinci soru", "ikinci cevap")),
	}
	got, err := e.setForm.Handle(oturumu, ikinci)
	if err != nil {
		t.Fatal(err)
	}

	// Tek dil notu kalmalı.
	var formSayisi int
	for _, a := range got.Annotations {
		if a.ID != aciklamaID {
			continue
		}
		for _, tur := range a.Turns {
			if tur.Kind == domain.TurnKindForm {
				formSayisi++
			}
		}
	}
	if formSayisi != 1 {
		t.Fatalf("iplikte %d dil notu var, beklenen 1", formSayisi)
	}

	son := dilNotu(t, e, notID, aciklamaID)
	if son.ID != ilkHalka.ID {
		t.Errorf("tazeleme yeni halka açtı: %q -> %q", ilkHalka.ID, son.ID)
	}
	if son.Seq != ilkHalka.Seq {
		t.Errorf("tazeleme sıra numarasını değiştirdi: %d -> %d",
			ilkHalka.Seq, son.Seq)
	}
	if len(son.Form.Entries) != 2 {
		t.Errorf("kayıt sayısı: %d", len(son.Form.Entries))
	}
}

func TestRefreshKeepsFreeTurns(t *testing.T) {
	// Kullanıcının kendi yazısı AYRI serbest halkada yaşıyor; tazeleme
	// onu silmemeli (design → karar 8).
	e, notID, aciklamaID := formOrtami(t)
	oturumu := oturum(kullanici)

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: aciklamaID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(""),
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := e.addTurn.Handle(oturumu, &command.AddTurnRequest{
		ID: notID, AnnotationID: aciklamaID,
		Payload: anGovde(anYazi("ben cluster'ı fiil sanıyordum")),
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: aciklamaID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(kayitJSON("yeni soru", "yeni cevap")),
	}); err != nil {
		t.Fatal(err)
	}

	n, _ := e.notes.FindByID(context.Background(), kullanici, notID)
	var serbest int
	for _, a := range n.Annotations {
		if a.ID != aciklamaID {
			continue
		}
		for _, tur := range a.Turns {
			if tur.Kind == domain.TurnKindFree {
				serbest++
				if domain.PlainText(tur.Payload) == "" {
					t.Error("serbest halkanın içeriği boşaldı")
				}
			}
		}
	}
	if serbest != 1 {
		t.Errorf("serbest halka sayısı %d, beklenen 1", serbest)
	}
}

func TestRefreshKeepsFieldOrderAndGroups(t *testing.T) {
	// Tazelemenin asıl sınavı: alan sırası ve gruplama kullanıcının
	// kendi işi, dil modeli onları üretmiyor.
	e, notID, aciklamaID := formOrtami(t)
	oturumu := oturum(kullanici)

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: aciklamaID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(kayitJSON("duran soru", "cevap")),
	}); err != nil {
		t.Fatal(err)
	}
	halka := dilNotu(t, e, notID, aciklamaID)

	if _, err := e.setLayout.Handle(oturumu, &command.SetFormLayoutRequest{
		ID: notID, AnnotationID: aciklamaID, TurnID: halka.ID,
		FieldOrder: []string{domain.FieldMeaning, domain.FieldText},
		Groups: []domain.EntryGroup{
			{Title: "Gramer", Questions: []string{"duran soru"}},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// Tazele: eski kayıt duruyor, bir yeni kayıt geliyor.
	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: aciklamaID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(
			kayitJSON("duran soru", "cevap") + "," +
				kayitJSON("yeni soru", "yeni cevap")),
	}); err != nil {
		t.Fatal(err)
	}

	son := dilNotu(t, e, notID, aciklamaID)
	if son.Form.FieldOrder[0] != domain.FieldMeaning {
		t.Errorf("alan sırası tazelemede sıfırlandı: %v", son.Form.FieldOrder)
	}
	if len(son.Form.Groups) != 1 {
		t.Fatalf("gruplama tazelemede kayboldu: %v", son.Form.Groups)
	}
	if len(son.Form.Groups[0].Questions) != 1 ||
		son.Form.Groups[0].Questions[0] != "duran soru" {
		t.Errorf("grubun kaydı değişti: %v", son.Form.Groups[0].Questions)
	}
}

func TestRefreshKeepsTheUserGivenLabel(t *testing.T) {
	// Ad kullanıcının kendi işi; dil modeli onu üretmiyor. Taşınmasaydı
	// her yapıştırmada silinirdi.
	e, notID, aciklamaID := formOrtami(t)
	oturumu := oturum(kullanici)

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: aciklamaID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(""),
	}); err != nil {
		t.Fatal(err)
	}
	halka := dilNotu(t, e, notID, aciklamaID)

	if _, err := e.setLayout.Handle(oturumu, &command.SetFormLayoutRequest{
		ID: notID, AnnotationID: aciklamaID, TurnID: halka.ID,
		Label: "cluster kalıbı",
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: aciklamaID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(kayitJSON("yeni soru", "yeni cevap")),
	}); err != nil {
		t.Fatal(err)
	}

	son := dilNotu(t, e, notID, aciklamaID)
	if son.Form.Label != "cluster kalıbı" {
		t.Errorf("ad tazelemede silindi: %q", son.Form.Label)
	}
}

func TestRefreshDropsGroupedQuestionThatDisappeared(t *testing.T) {
	// Dil modeli bir kaydı atlarsa o soru grubundan DÜŞER; yerine
	// başka bir kayıt geçip yanlış grupta görünmez.
	e, notID, aciklamaID := formOrtami(t)
	oturumu := oturum(kullanici)

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: aciklamaID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(
			kayitJSON("kaybolacak soru", "cevap") + "," +
				kayitJSON("duran soru", "cevap")),
	}); err != nil {
		t.Fatal(err)
	}
	halka := dilNotu(t, e, notID, aciklamaID)

	if _, err := e.setLayout.Handle(oturumu, &command.SetFormLayoutRequest{
		ID: notID, AnnotationID: aciklamaID, TurnID: halka.ID,
		Groups: []domain.EntryGroup{
			{Title: "Gramer", Questions: []string{"kaybolacak soru", "duran soru"}},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// Dil modeli bu sefer ilk kaydı atladı.
	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: aciklamaID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(kayitJSON("duran soru", "cevap")),
	}); err != nil {
		t.Fatal(err)
	}

	son := dilNotu(t, e, notID, aciklamaID)
	if len(son.Form.Groups) != 1 {
		t.Fatalf("grup sayısı: %d", len(son.Form.Groups))
	}
	sorular := son.Form.Groups[0].Questions
	if len(sorular) != 1 || sorular[0] != "duran soru" {
		t.Errorf("kaybolan soru gruptan düşmedi: %v", sorular)
	}
}

// --- Formun düzeni ---

func TestLayoutRejectsATurnThatIsNotTheLanguageNote(t *testing.T) {
	// Başka bir halkanın kimliğiyle gelen istek sessizce dil notunu
	// değiştirmemeli.
	e, notID, aciklamaID := formOrtami(t)
	oturumu := oturum(kullanici)

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: aciklamaID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(""),
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := e.setLayout.Handle(oturumu, &command.SetFormLayoutRequest{
		ID: notID, AnnotationID: aciklamaID, TurnID: "baska-halka",
		FieldOrder: []string{domain.FieldMeaning},
	}); err == nil {
		t.Error("yanlış halka kimliğiyle düzen yazıldı")
	}
}

// --- İpliğin parça sırası ---

func TestPartOrderIsStored(t *testing.T) {
	e, notID, aciklamaID := formOrtami(t)

	got, err := e.setParts.Handle(oturum(kullanici), &command.SetPartOrderRequest{
		ID: notID, AnnotationID: aciklamaID,
		PartOrder: []string{domain.PartForm, domain.PartTags},
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, a := range got.Annotations {
		if a.ID != aciklamaID {
			continue
		}
		if len(a.PartOrder) != 3 {
			t.Fatalf("parça sırası: %v", a.PartOrder)
		}
		if a.PartOrder[0] != domain.PartForm {
			t.Errorf("kullanıcının sırası korunmadı: %v", a.PartOrder)
		}
		if a.PartOrder[2] != domain.PartFree {
			t.Errorf("eksik parça sona eklenmedi: %v", a.PartOrder)
		}
	}
}

func TestUnknownPartNameFallsBackInsteadOfFailing(t *testing.T) {
	// Sıra bozuk diye ipliği çizmemek olmaz.
	e, notID, aciklamaID := formOrtami(t)

	got, err := e.setParts.Handle(oturum(kullanici), &command.SetPartOrderRequest{
		ID: notID, AnnotationID: aciklamaID,
		PartOrder: []string{"bölüm", "uydurma"},
	})
	if err != nil {
		t.Fatalf("tanınmayan parça adı hata verdi: %v", err)
	}
	for _, a := range got.Annotations {
		if a.ID == aciklamaID && a.PartOrder[0] != domain.PartTags {
			t.Errorf("varsayılana düşülmedi: %v", a.PartOrder)
		}
	}
}

// --- Silme ---

func TestLanguageNoteIsDeletedLikeAnyTurn(t *testing.T) {
	// Dil notunun AYRI bir silme ucu yok: o da bir halka.
	e, notID, aciklamaID := formOrtami(t)
	oturumu := oturum(kullanici)

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: aciklamaID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(""),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.addTurn.Handle(oturumu, &command.AddTurnRequest{
		ID: notID, AnnotationID: aciklamaID,
		Payload: anGovde(anYazi("kendi notum")),
	}); err != nil {
		t.Fatal(err)
	}
	halka := dilNotu(t, e, notID, aciklamaID)

	got, err := e.delTurn.Handle(oturumu, &command.DeleteTurnRequest{
		ID: notID, AnnotationID: aciklamaID, TurnID: halka.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, a := range got.Annotations {
		if a.ID != aciklamaID {
			continue
		}
		if domain.FormTurn(a) != nil {
			t.Error("dil notu silinmedi")
		}
		if len(a.Turns) != 1 {
			t.Errorf("serbest halka da gitti: %v", a.Turns)
		}
		if a.SelectedText == "" {
			t.Error("açıklamanın işaretli cümlesi gitti")
		}
	}
}
