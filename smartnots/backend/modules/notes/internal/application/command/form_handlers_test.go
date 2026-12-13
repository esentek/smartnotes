// Dil notu use case'lerinin testleri: yapıştırmadan form
// yazma, tazelemenin tek halka tutması ve kullanıcının
// düzenini koruması, formun düzeni ve ipliğin parça sırası.

package command_test

import (
	"context"
	"testing"

	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/domain"
)

// yapistirma, dil modelinin verdiği cevabın gerçekçi hâli.
func yapistirma(entries string) string {
	return "Şöyle açıklayayım, sonra JSON'u veriyorum:\n\n" +
		"```json\n" +
		`{"schemaId":"sentence",` +
		`"text":"aggregate is a cluster of domain objects",` +
		`"translation":"aggregate, alan nesnelerinin bir kümesidir",` +
		`"meaning":"Bir sınır içinde tutulan nesneler bütünü.",` +
		`"entries":[` + entries + `]}` +
		"\n```\n"
}

func entryJSON(question, answer string) string {
	return `{"title":"baslik","question":"` + question + `","answer":"` + answer + `"}`
}

// formOrtami, dil notu testleri için not ve açıklama hazırlar.
func formOrtami(t *testing.T) (*notOrtam, string, string) {
	t.Helper()

	e := notKur()
	topicID := e.title(t, kullanici, "Yazılım")
	notID := e.not(t, kullanici, topicID, "Aggregate nedir", domain.StatusToRead)

	annotationID, err := e.notes.AddAnnotation(
		context.Background(), kullanici, notID, "aggregate is a cluster")
	if err != nil {
		t.Fatalf("test kurgusu: açıklama açılamadı: %v", err)
	}
	return e, notID, annotationID
}

// dilNotu, notun ipliğindeki dil notunu bulur.
func languageNote(t *testing.T, e *notOrtam, notID, annotationID string) domain.Turn {
	t.Helper()

	n, err := e.notes.FindByID(context.Background(), kullanici, notID)
	if err != nil {
		t.Fatalf("not okunamadı: %v", err)
	}
	for _, a := range n.Annotations {
		if a.ID != annotationID {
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
	e, notID, annotationID := formOrtami(t)

	_, err := e.setForm.Handle(oturum(kullanici), &command.SetFormRequest{
		ID:           notID,
		AnnotationID: annotationID,
		SchemaID:     domain.SchemaSentence,
		Pasted:       yapistirma(entryJSON("neden of alıyor", "ilgi kurar")),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	tur := languageNote(t, e, notID, annotationID)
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
	e, notID, annotationID := formOrtami(t)

	_, err := e.setForm.Handle(oturum(kullanici), &command.SetFormRequest{
		ID:           notID,
		AnnotationID: annotationID,
		SchemaID:     domain.SchemaSentence,
		Pasted:       "Bu cümle şu anlama geliyor, gramer olarak da özne yüklem.",
	})
	if err == nil {
		t.Fatal("tanınmayan yapıştırma kabul edildi")
	}

	n, _ := e.notes.FindByID(context.Background(), kullanici, notID)
	for _, a := range n.Annotations {
		if a.ID == annotationID && len(a.Turns) != 0 {
			t.Errorf("reddedilen yapıştırma kayıt açtı: %v", a.Turns)
		}
	}
}

func TestLanguageNoteOnAnotherAccountsNoteIsRejected(t *testing.T) {
	e, notID, annotationID := formOrtami(t)

	_, err := e.setForm.Handle(oturum(digeri), &command.SetFormRequest{
		ID:           notID,
		AnnotationID: annotationID,
		SchemaID:     domain.SchemaSentence,
		Pasted:       yapistirma(""),
	})
	if err == nil {
		t.Error("başka hesabın notuna dil notu yazıldı")
	}
}

// --- Tazeleme ---

func TestSecondPasteRefreshesInsteadOfAdding(t *testing.T) {
	e, notID, annotationID := formOrtami(t)
	oturumu := oturum(kullanici)

	first := &command.SetFormRequest{
		ID: notID, AnnotationID: annotationID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(entryJSON("birinci soru", "birinci cevap")),
	}
	if _, err := e.setForm.Handle(oturumu, first); err != nil {
		t.Fatal(err)
	}
	firstTurn := languageNote(t, e, notID, annotationID)

	ikinci := &command.SetFormRequest{
		ID: notID, AnnotationID: annotationID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(
			entryJSON("birinci soru", "birinci cevap") + "," +
				entryJSON("ikinci soru", "ikinci cevap")),
	}
	got, err := e.setForm.Handle(oturumu, ikinci)
	if err != nil {
		t.Fatal(err)
	}

	// Tek dil notu kalmalı.
	var formCount int
	for _, a := range got.Annotations {
		if a.ID != annotationID {
			continue
		}
		for _, tur := range a.Turns {
			if tur.Kind == domain.TurnKindForm {
				formCount++
			}
		}
	}
	if formCount != 1 {
		t.Fatalf("iplikte %d dil notu var, beklenen 1", formCount)
	}

	last := languageNote(t, e, notID, annotationID)
	if last.ID != firstTurn.ID {
		t.Errorf("tazeleme yeni halka açtı: %q -> %q", firstTurn.ID, last.ID)
	}
	if last.Seq != firstTurn.Seq {
		t.Errorf("tazeleme sıra numarasını değiştirdi: %d -> %d",
			firstTurn.Seq, last.Seq)
	}
	if len(last.Form.Entries) != 2 {
		t.Errorf("kayıt sayısı: %d", len(last.Form.Entries))
	}
}

func TestRefreshKeepsFreeTurns(t *testing.T) {
	// Kullanıcının kendi yazısı AYRI serbest halkada yaşıyor; tazeleme
	// onu silmemeli (design → karar 8).
	e, notID, annotationID := formOrtami(t)
	oturumu := oturum(kullanici)

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: annotationID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(""),
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := e.addTurn.Handle(oturumu, &command.AddTurnRequest{
		ID: notID, AnnotationID: annotationID,
		Payload: docOf(textOf("ben cluster'ı fiil sanıyordum")),
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: annotationID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(entryJSON("yeni soru", "yeni cevap")),
	}); err != nil {
		t.Fatal(err)
	}

	n, _ := e.notes.FindByID(context.Background(), kullanici, notID)
	var serbest int
	for _, a := range n.Annotations {
		if a.ID != annotationID {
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
	e, notID, annotationID := formOrtami(t)
	oturumu := oturum(kullanici)

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: annotationID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(entryJSON("duran soru", "cevap")),
	}); err != nil {
		t.Fatal(err)
	}
	turn := languageNote(t, e, notID, annotationID)

	if _, err := e.setLayout.Handle(oturumu, &command.SetFormLayoutRequest{
		ID: notID, AnnotationID: annotationID, TurnID: turn.ID,
		FieldOrder: []string{domain.FieldMeaning, domain.FieldText},
		Groups: []domain.EntryGroup{
			{Title: "Gramer", Questions: []string{"duran soru"}},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// Tazele: eski kayıt duruyor, bir yeni kayıt geliyor.
	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: annotationID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(
			entryJSON("duran soru", "cevap") + "," +
				entryJSON("yeni soru", "yeni cevap")),
	}); err != nil {
		t.Fatal(err)
	}

	last := languageNote(t, e, notID, annotationID)
	if last.Form.FieldOrder[0] != domain.FieldMeaning {
		t.Errorf("alan sırası tazelemede sıfırlandı: %v", last.Form.FieldOrder)
	}
	if len(last.Form.Groups) != 1 {
		t.Fatalf("gruplama tazelemede kayboldu: %v", last.Form.Groups)
	}
	if len(last.Form.Groups[0].Questions) != 1 ||
		last.Form.Groups[0].Questions[0] != "duran soru" {
		t.Errorf("grubun kaydı değişti: %v", last.Form.Groups[0].Questions)
	}
}

func TestRefreshKeepsTheUserGivenLabel(t *testing.T) {
	// Ad kullanıcının kendi işi; dil modeli onu üretmiyor. Taşınmasaydı
	// her yapıştırmada silinirdi.
	e, notID, annotationID := formOrtami(t)
	oturumu := oturum(kullanici)

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: annotationID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(""),
	}); err != nil {
		t.Fatal(err)
	}
	turn := languageNote(t, e, notID, annotationID)

	if _, err := e.setLayout.Handle(oturumu, &command.SetFormLayoutRequest{
		ID: notID, AnnotationID: annotationID, TurnID: turn.ID,
		Label: "cluster kalıbı",
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: annotationID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(entryJSON("yeni soru", "yeni cevap")),
	}); err != nil {
		t.Fatal(err)
	}

	last := languageNote(t, e, notID, annotationID)
	if last.Form.Label != "cluster kalıbı" {
		t.Errorf("ad tazelemede silindi: %q", last.Form.Label)
	}
}

func TestRefreshDropsGroupedQuestionThatDisappeared(t *testing.T) {
	// Dil modeli bir kaydı atlarsa o soru grubundan DÜŞER; yerine
	// başka bir kayıt geçip yanlış grupta görünmez.
	e, notID, annotationID := formOrtami(t)
	oturumu := oturum(kullanici)

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: annotationID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(
			entryJSON("kaybolacak soru", "cevap") + "," +
				entryJSON("duran soru", "cevap")),
	}); err != nil {
		t.Fatal(err)
	}
	turn := languageNote(t, e, notID, annotationID)

	if _, err := e.setLayout.Handle(oturumu, &command.SetFormLayoutRequest{
		ID: notID, AnnotationID: annotationID, TurnID: turn.ID,
		Groups: []domain.EntryGroup{
			{Title: "Gramer", Questions: []string{"kaybolacak soru", "duran soru"}},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// Dil modeli bu sefer ilk kaydı atladı.
	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: annotationID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(entryJSON("duran soru", "cevap")),
	}); err != nil {
		t.Fatal(err)
	}

	last := languageNote(t, e, notID, annotationID)
	if len(last.Form.Groups) != 1 {
		t.Fatalf("grup sayısı: %d", len(last.Form.Groups))
	}
	questions := last.Form.Groups[0].Questions
	if len(questions) != 1 || questions[0] != "duran soru" {
		t.Errorf("kaybolan soru gruptan düşmedi: %v", questions)
	}
}

// --- Formun düzeni ---

func TestLayoutRejectsATurnThatIsNotTheLanguageNote(t *testing.T) {
	// Başka bir halkanın kimliğiyle gelen istek sessizce dil notunu
	// değiştirmemeli.
	e, notID, annotationID := formOrtami(t)
	oturumu := oturum(kullanici)

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: annotationID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(""),
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := e.setLayout.Handle(oturumu, &command.SetFormLayoutRequest{
		ID: notID, AnnotationID: annotationID, TurnID: "baska-halka",
		FieldOrder: []string{domain.FieldMeaning},
	}); err == nil {
		t.Error("yanlış halka kimliğiyle düzen yazıldı")
	}
}

// --- İpliğin parça sırası ---

func TestPartOrderIsStored(t *testing.T) {
	e, notID, annotationID := formOrtami(t)

	got, err := e.setParts.Handle(oturum(kullanici), &command.SetPartOrderRequest{
		ID: notID, AnnotationID: annotationID,
		PartOrder: []string{domain.PartForm, domain.PartTags},
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, a := range got.Annotations {
		if a.ID != annotationID {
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
	e, notID, annotationID := formOrtami(t)

	got, err := e.setParts.Handle(oturum(kullanici), &command.SetPartOrderRequest{
		ID: notID, AnnotationID: annotationID,
		PartOrder: []string{"bölüm", "uydurma"},
	})
	if err != nil {
		t.Fatalf("tanınmayan parça adı hata verdi: %v", err)
	}
	for _, a := range got.Annotations {
		if a.ID == annotationID && a.PartOrder[0] != domain.PartTags {
			t.Errorf("varsayılana düşülmedi: %v", a.PartOrder)
		}
	}
}

// --- Silme ---

func TestLanguageNoteIsDeletedLikeAnyTurn(t *testing.T) {
	// Dil notunun AYRI bir silme ucu yok: o da bir halka.
	e, notID, annotationID := formOrtami(t)
	oturumu := oturum(kullanici)

	if _, err := e.setForm.Handle(oturumu, &command.SetFormRequest{
		ID: notID, AnnotationID: annotationID, SchemaID: domain.SchemaSentence,
		Pasted: yapistirma(""),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.addTurn.Handle(oturumu, &command.AddTurnRequest{
		ID: notID, AnnotationID: annotationID,
		Payload: docOf(textOf("kendi notum")),
	}); err != nil {
		t.Fatal(err)
	}
	turn := languageNote(t, e, notID, annotationID)

	got, err := e.delTurn.Handle(oturumu, &command.DeleteTurnRequest{
		ID: notID, AnnotationID: annotationID, TurnID: turn.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, a := range got.Annotations {
		if a.ID != annotationID {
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
