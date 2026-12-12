// ROL:     INBOUND PORT
//          Bölümün açıklama handler'larının testleri. Sınanan şey
//          davranışın NOTUN açıklamalarıyla aynı olması
//          (`note-sections` spec'i).
// KALIP:   -

package command_test

import (
	"context"
	"testing"

	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/domain"
)

// aciklamaOrtami, bölümün açıklama handler'larını ve bir bölümü kurar.
type aciklamaOrtami struct {
	store    *fakeSectionStore
	bolumID  string
	ekle     *command.AddSectionAnnotationHandler
	halkaEk  *command.AddSectionTurnHandler
	halkaGun *command.UpdateSectionTurnHandler
	halkaSil *command.DeleteSectionTurnHandler
	etiketEk *command.AddSectionTagHandler
	etiketCk *command.RemoveSectionTagHandler
}

func aciklamaKur(t *testing.T) *aciklamaOrtami {
	t.Helper()

	e := bolumKur()
	got, err := e.create.Handle(oturum(kullanici),
		&command.CreateSectionRequest{NoteID: testNot, Title: "Giriş"})
	if err != nil {
		t.Fatalf("bölüm eklenemedi: %v", err)
	}

	s := e.store
	return &aciklamaOrtami{
		store:    s,
		bolumID:  got.ID,
		ekle:     command.NewAddSectionAnnotationHandler(s, s),
		halkaEk:  command.NewAddSectionTurnHandler(s, s),
		halkaGun: command.NewUpdateSectionTurnHandler(s, s),
		halkaSil: command.NewDeleteSectionTurnHandler(s, s),
		etiketEk: command.NewAddSectionTagHandler(s, s),
		etiketCk: command.NewRemoveSectionTagHandler(s, s),
	}
}

// aciklamaAc, teste açıklama ekler ve kimliğini döner.
func (e *aciklamaOrtami) aciklamaAc(t *testing.T, metin string) string {
	t.Helper()

	got, err := e.ekle.Handle(oturum(kullanici),
		&command.AddSectionAnnotationRequest{
			NoteID: testNot, SectionID: e.bolumID, SelectedText: metin})
	if err != nil {
		t.Fatalf("açıklama eklenemedi: %v", err)
	}
	if len(got.Annotations) == 0 {
		t.Fatal("yanıtta açıklama yok")
	}
	return got.Annotations[len(got.Annotations)-1].ID
}

// --- Açıklama açma ---

func TestSectionAnnotationIsAddedAndSectionIsReturned(t *testing.T) {
	e := aciklamaKur(t)

	got, err := e.ekle.Handle(oturum(kullanici),
		&command.AddSectionAnnotationRequest{
			NoteID: testNot, SectionID: e.bolumID,
			SelectedText: "Aggregate"})
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}

	// BÖLÜMÜN TAMAMI dönüyor: istemcinin gövdeye işareti koyabilmesi
	// için kimliği bilmesi gerekiyor.
	if got.ID != e.bolumID {
		t.Fatalf("başka bölüm döndü: %q", got.ID)
	}
	if len(got.Annotations) != 1 {
		t.Fatalf("%d açıklama döndü", len(got.Annotations))
	}
	if got.Annotations[0].ID == "" {
		t.Fatal("açıklama kimliği dönmedi")
	}
	if got.Annotations[0].SelectedText != "Aggregate" {
		t.Fatalf("işaretli metin %q", got.Annotations[0].SelectedText)
	}
}

func TestSectionAnnotationRejectsEmptySelection(t *testing.T) {
	e := aciklamaKur(t)

	_, err := e.ekle.Handle(oturum(kullanici),
		&command.AddSectionAnnotationRequest{
			NoteID: testNot, SectionID: e.bolumID, SelectedText: "  "})
	if err == nil {
		t.Fatal("boş seçim kabul edildi")
	}
}

func TestSectionAnnotationOnForeignSectionIsRejected(t *testing.T) {
	e := aciklamaKur(t)

	_, err := e.ekle.Handle(oturum(digeri),
		&command.AddSectionAnnotationRequest{
			NoteID: testNot, SectionID: e.bolumID,
			SelectedText: "sızma"})
	wantCode(t, err, "section.not_found")
}

func TestSectionAnnotationThroughWrongNoteIsRejected(t *testing.T) {
	e := aciklamaKur(t)
	e.store.notEkle("not-2", kullanici)

	// AYNI hesap, YANLIŞ not. Bölüm kimliği tek başına yetmiyor.
	_, err := e.ekle.Handle(oturum(kullanici),
		&command.AddSectionAnnotationRequest{
			NoteID: "not-2", SectionID: e.bolumID, SelectedText: "a"})
	wantCode(t, err, "section.not_found")
}

func TestSectionAnnotationWithoutSessionIsRejected(t *testing.T) {
	e := aciklamaKur(t)

	_, err := e.ekle.Handle(context.Background(),
		&command.AddSectionAnnotationRequest{
			NoteID: testNot, SectionID: e.bolumID, SelectedText: "a"})
	wantCode(t, err, "auth.no_session")
}

// --- Halka ---

func TestSectionTurnIsAppendedWithGrowingSeq(t *testing.T) {
	e := aciklamaKur(t)
	aid := e.aciklamaAc(t, "Aggregate")

	for i := 0; i < 3; i++ {
		if _, err := e.halkaEk.Handle(oturum(kullanici),
			&command.AddSectionTurnRequest{
				NoteID: testNot, SectionID: e.bolumID, AnnotationID: aid,
				Payload: domain.DocumentFromText("halka"),
			}); err != nil {
			t.Fatalf("%d. halka eklenemedi: %v", i, err)
		}
	}

	s := e.store.rows[e.bolumID]
	if len(s.Annotations[0].Turns) != 3 {
		t.Fatalf("%d halka var", len(s.Annotations[0].Turns))
	}
	// Sıra numarası ARTAN: en büyüğün bir fazlası.
	for i, tr := range s.Annotations[0].Turns {
		if tr.Seq != i+1 {
			t.Fatalf("%d. halkanın seq'i %d", i, tr.Seq)
		}
		if tr.Kind != domain.TurnKindFree {
			t.Fatalf("halka türü %q — istemci türü SEÇEMEMELİ", tr.Kind)
		}
	}
}

func TestSectionTurnKindComesFromServerNotRequest(t *testing.T) {
	e := aciklamaKur(t)
	aid := e.aciklamaAc(t, "Aggregate")

	// İstek tipi halka TÜRÜ ALANI TAŞIMIYOR. Taşısaydı istemci
	// ayrıştırıcısı olmayan bir türü gönderebilirdi.
	got, err := e.halkaEk.Handle(oturum(kullanici),
		&command.AddSectionTurnRequest{
			NoteID: testNot, SectionID: e.bolumID, AnnotationID: aid,
			Payload: domain.DocumentFromText("serbest"),
		})
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}
	if got.Annotations[0].Turns[0].Kind != domain.TurnKindFree {
		t.Fatalf("tür %q", got.Annotations[0].Turns[0].Kind)
	}
}

func TestSectionTurnPassesTheSameWhitelist(t *testing.T) {
	e := aciklamaKur(t)
	aid := e.aciklamaAc(t, "Aggregate")

	// Halka gövdeyle AYNI beyaz listeden geçiyor: tanınmayan düğüm
	// atılıyor, çocukları kurtuluyor, istek hata döndürmüyor.
	kirli := domain.Document{
		Type: "doc",
		Content: []domain.Node{{
			Type: "uydurma",
			Content: []domain.Node{{
				Type:    "paragraph",
				Content: []domain.Node{{Type: "text", Text: "kurtulan"}},
			}},
		}},
	}

	got, err := e.halkaEk.Handle(oturum(kullanici),
		&command.AddSectionTurnRequest{
			NoteID: testNot, SectionID: e.bolumID, AnnotationID: aid,
			Payload: kirli,
		})
	if err != nil {
		t.Fatalf("tanınmayan düğüm hata döndürdü: %v", err)
	}
	if domain.PlainText(got.Annotations[0].Turns[0].Payload) == "" {
		t.Fatal("çocuk düğüm kurtarılmadı")
	}
}

func TestSectionTurnIsUpdatedAndDeleted(t *testing.T) {
	e := aciklamaKur(t)
	aid := e.aciklamaAc(t, "Aggregate")

	got, err := e.halkaEk.Handle(oturum(kullanici),
		&command.AddSectionTurnRequest{
			NoteID: testNot, SectionID: e.bolumID, AnnotationID: aid,
			Payload: domain.DocumentFromText("eski"),
		})
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}
	tid := got.Annotations[0].Turns[0].ID

	got, err = e.halkaGun.Handle(oturum(kullanici),
		&command.UpdateSectionTurnRequest{
			NoteID: testNot, SectionID: e.bolumID, AnnotationID: aid,
			TurnID: tid, Payload: domain.DocumentFromText("yeni"),
		})
	if err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}
	if metin := domain.PlainText(
		got.Annotations[0].Turns[0].Payload); metin == "" {
		t.Fatal("içerik boşaldı")
	}

	got, err = e.halkaSil.Handle(oturum(kullanici),
		&command.DeleteSectionTurnRequest{
			NoteID: testNot, SectionID: e.bolumID, AnnotationID: aid,
			TurnID: tid,
		})
	if err != nil {
		t.Fatalf("silinemedi: %v", err)
	}

	// SON HALKASI SİLİNEN AÇIKLAMA DURUYOR, yalnız işaretli cümlesiyle
	// kalıyor — not tarafıyla aynı davranış.
	if len(got.Annotations) != 1 {
		t.Fatalf("açıklama da silindi: %d kaldı", len(got.Annotations))
	}
	if len(got.Annotations[0].Turns) != 0 {
		t.Fatalf("%d halka kaldı", len(got.Annotations[0].Turns))
	}
}

func TestSectionTurnOnMissingAnnotationIsRejected(t *testing.T) {
	e := aciklamaKur(t)

	_, err := e.halkaEk.Handle(oturum(kullanici),
		&command.AddSectionTurnRequest{
			NoteID: testNot, SectionID: e.bolumID,
			AnnotationID: "hic-olmayan",
			Payload:      domain.DocumentFromText("a"),
		})
	wantCode(t, err, "annotation.not_found")
}

func TestSectionTurnOfForeignSectionIsRejected(t *testing.T) {
	e := aciklamaKur(t)
	aid := e.aciklamaAc(t, "Aggregate")

	_, err := e.halkaEk.Handle(oturum(digeri),
		&command.AddSectionTurnRequest{
			NoteID: testNot, SectionID: e.bolumID, AnnotationID: aid,
			Payload: domain.DocumentFromText("sızma"),
		})
	wantCode(t, err, "section.not_found")
}

// --- Etiket ---

func TestSectionTagIsAddedAndRemoved(t *testing.T) {
	e := aciklamaKur(t)
	aid := e.aciklamaAc(t, "Aggregate")

	got, err := e.etiketEk.Handle(oturum(kullanici),
		&command.AddSectionTagRequest{
			NoteID: testNot, SectionID: e.bolumID, AnnotationID: aid,
			Tag: "Aggregate"})
	if err != nil {
		t.Fatalf("etiket takılamadı: %v", err)
	}
	if len(got.Annotations[0].Tags) != 1 {
		t.Fatalf("%d etiket var", len(got.Annotations[0].Tags))
	}

	got, err = e.etiketCk.Handle(oturum(kullanici),
		&command.RemoveSectionTagRequest{
			NoteID: testNot, SectionID: e.bolumID, AnnotationID: aid,
			Tag: "Aggregate"})
	if err != nil {
		t.Fatalf("etiket çıkarılamadı: %v", err)
	}
	if len(got.Annotations[0].Tags) != 0 {
		t.Fatalf("%d etiket kaldı", len(got.Annotations[0].Tags))
	}
}

func TestSameSectionTagTwiceIsSilentlyIgnored(t *testing.T) {
	e := aciklamaKur(t)
	aid := e.aciklamaAc(t, "Aggregate")

	for i := 0; i < 2; i++ {
		if _, err := e.etiketEk.Handle(oturum(kullanici),
			&command.AddSectionTagRequest{
				NoteID: testNot, SectionID: e.bolumID, AnnotationID: aid,
				Tag: "CQRS"}); err != nil {
			t.Fatalf("%d. takma hata verdi: %v", i, err)
		}
	}

	s := e.store.rows[e.bolumID]
	if len(s.Annotations[0].Tags) != 1 {
		t.Fatalf("aynı etiket %d kez durdu", len(s.Annotations[0].Tags))
	}
}

func TestRemovingAnUnattachedSectionTagIsNotAnError(t *testing.T) {
	e := aciklamaKur(t)
	aid := e.aciklamaAc(t, "Aggregate")

	// İstenen sonuç (etiket orada olmasın) zaten sağlanmış.
	if _, err := e.etiketCk.Handle(oturum(kullanici),
		&command.RemoveSectionTagRequest{
			NoteID: testNot, SectionID: e.bolumID, AnnotationID: aid,
			Tag: "hic-takilmadi"}); err != nil {
		t.Fatalf("hata döndü: %v", err)
	}
}

func TestSectionTagNameIsValidated(t *testing.T) {
	e := aciklamaKur(t)
	aid := e.aciklamaAc(t, "Aggregate")

	// Boş ad REDDEDİLİYOR. Çıkarmada da doğrulanıyor: doğrulanmazsa
	// biçimi bozuk bir ad sessizce hiçbir şeyi silmez ve kullanıcı
	// etiketin kaldığını görür.
	if _, err := e.etiketEk.Handle(oturum(kullanici),
		&command.AddSectionTagRequest{
			NoteID: testNot, SectionID: e.bolumID, AnnotationID: aid,
			Tag: "   "}); err == nil {
		t.Fatal("boş etiket adı kabul edildi")
	}

	if _, err := e.etiketCk.Handle(oturum(kullanici),
		&command.RemoveSectionTagRequest{
			NoteID: testNot, SectionID: e.bolumID, AnnotationID: aid,
			Tag: "   "}); err == nil {
		t.Fatal("boş etiket adıyla çıkarma kabul edildi")
	}
}

func TestSectionTagOfForeignSectionIsRejected(t *testing.T) {
	e := aciklamaKur(t)
	aid := e.aciklamaAc(t, "Aggregate")

	_, err := e.etiketEk.Handle(oturum(digeri),
		&command.AddSectionTagRequest{
			NoteID: testNot, SectionID: e.bolumID, AnnotationID: aid,
			Tag: "sızma"})
	wantCode(t, err, "section.not_found")
}

func TestSectionAnnotationLimitIsEnforced(t *testing.T) {
	e := aciklamaKur(t)

	for i := 0; i < domain.MaxAnnotationsPerNote; i++ {
		if _, err := e.ekle.Handle(oturum(kullanici),
			&command.AddSectionAnnotationRequest{
				NoteID: testNot, SectionID: e.bolumID,
				SelectedText: "cumle"}); err != nil {
			t.Fatalf("%d. açıklama eklenemedi: %v", i, err)
		}
	}

	// Sınır NOTUNKİYLE aynı: bölümün gövdesi notun gövdesiyle aynı tip
	// ve aynı araç çubuğunu kullanıyor.
	_, err := e.ekle.Handle(oturum(kullanici),
		&command.AddSectionAnnotationRequest{
			NoteID: testNot, SectionID: e.bolumID, SelectedText: "fazla"})
	wantCode(t, err, "annotation.too_many")
}
