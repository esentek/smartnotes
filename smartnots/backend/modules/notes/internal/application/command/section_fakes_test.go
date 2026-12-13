// ROL:     INBOUND PORT
//          Bölüm handler'larının bellek içi deposu. Gerçek MongoDB
//          uyarlamasının testleri infrastructure/ altında (ADR-0019).
// KALIP:   Test Double (Fake)

package command_test

import (
	"context"
	"fmt"
	"sort"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// fakeSectionStore, bölüm deposunun bellek içi karşılığı.
//
// ÜÇ ŞEYİ GERÇEKTEN UYGULUYOR, yoksa testler bir şey kanıtlamaz:
//
//  1. sahiplik filtresi — her metot userID VE noteID kontrol ediyor
//  2. sıranın depo tarafından verilmesi — Create sona ekliyor
//  3. sıraların kaydırılması — taşıma ve silmede aradakiler kayıyor
//
// Sahiplik uygulanmasaydı sahiplik testleri yeşil kalırdı; sıra
// uygulanmasaydı "sırayı istemci göndermiyor" kararı sınanmamış olurdu.
type fakeSectionStore struct {
	rows map[string]domain.Section

	// notlar, var olan notların sahipleri. Gerçek depo bu yoklamayı
	// `notes` koleksiyonuna sorarak yapıyor.
	notlar map[string]string // noteID -> userID

	sayac int
	hata  map[string]error
}

func newFakeSectionStore() *fakeSectionStore {
	return &fakeSectionStore{
		rows:   map[string]domain.Section{},
		notlar: map[string]string{},
		hata:   map[string]error{},
	}
}

func (f *fakeSectionStore) hataVer(metot string, err error) {
	f.hata[metot] = err
}

// notEkle, test kurgusu için var olan bir not tanımlar.
func (f *fakeSectionStore) notEkle(noteID, userID string) {
	f.notlar[noteID] = userID
}

func (f *fakeSectionStore) notSahibiMi(userID, noteID string) error {
	sahip, ok := f.notlar[noteID]
	if !ok || sahip != userID {
		return application.ErrNoteNotFound()
	}
	return nil
}

// bul, sahiplik filtresini uygulayarak kaydı döner.
func (f *fakeSectionStore) bul(userID, noteID, id string) (domain.Section, bool) {
	s, ok := f.rows[id]
	if !ok {
		return domain.Section{}, false
	}
	if s.UserID != userID || s.NoteID != noteID {
		return domain.Section{}, false
	}
	return s, true
}

// notunkiler, bir notun bölümlerini sıraya göre döner.
func (f *fakeSectionStore) notunkiler(userID, noteID string) []domain.Section {
	out := []domain.Section{}
	for _, s := range f.rows {
		if s.UserID == userID && s.NoteID == noteID {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Order < out[j].Order })
	return out
}

func (f *fakeSectionStore) Create(
	ctx context.Context, userID, noteID string, s domain.Section,
) (string, error) {
	if err := f.hata["Create"]; err != nil {
		return "", err
	}
	if err := f.notSahibiMi(userID, noteID); err != nil {
		return "", err
	}

	mevcut := len(f.notunkiler(userID, noteID))
	if err := domain.ValidateSectionCount(mevcut); err != nil {
		return "", application.ErrTooManySections()
	}

	f.sayac++
	id := sahteKimlik(f.sayac)

	s.ID = id
	s.UserID = userID
	s.NoteID = noteID
	// SIRAYI DEPO VERİYOR, istek değil: gerçek davranışın taklidi.
	s.Order = mevcut
	f.rows[id] = s
	return id, nil
}

func (f *fakeSectionStore) ListByNote(
	ctx context.Context, userID, noteID string,
) ([]domain.Section, error) {
	if err := f.hata["ListByNote"]; err != nil {
		return nil, err
	}

	// GÖVDE VE AÇIKLAMALAR DÜŞÜYOR: gerçek depo onları projeksiyonla
	// dışarıda bırakıyor (10 design → karar 4). Fake de düşürmezse
	// "liste gövdesiz" kararı sınanmamış olur.
	out := []domain.Section{}
	for _, s := range f.notunkiler(userID, noteID) {
		s.Body = domain.Document{}
		s.Annotations = nil
		out = append(out, s)
	}
	return out, nil
}

func (f *fakeSectionStore) CountByNote(
	ctx context.Context, userID, noteID string,
) (int, error) {
	if err := f.hata["CountByNote"]; err != nil {
		return 0, err
	}
	return len(f.notunkiler(userID, noteID)), nil
}

func (f *fakeSectionStore) FindByID(
	ctx context.Context, userID, noteID, id string,
) (domain.Section, error) {
	if err := f.hata["FindByID"]; err != nil {
		return domain.Section{}, err
	}
	s, ok := f.bul(userID, noteID, id)
	if !ok {
		return domain.Section{}, application.ErrSectionNotFound()
	}
	return s, nil
}

func (f *fakeSectionStore) UpdateTitle(
	ctx context.Context, userID, noteID, id, title string,
) error {
	if err := f.hata["UpdateTitle"]; err != nil {
		return err
	}
	s, ok := f.bul(userID, noteID, id)
	if !ok {
		return application.ErrSectionNotFound()
	}
	s.Title = title
	f.rows[id] = s
	return nil
}

func (f *fakeSectionStore) UpdateBody(
	ctx context.Context, userID, noteID, id string,
	body domain.Document, removedAnnotationIDs []string,
) error {
	if err := f.hata["UpdateBody"]; err != nil {
		return err
	}
	s, ok := f.bul(userID, noteID, id)
	if !ok {
		return application.ErrSectionNotFound()
	}

	s.Body = body

	// Silme listesindeki açıklamalar düşüyor — gerçek depodaki `$pull`
	// karşılığı.
	if len(removedAnnotationIDs) > 0 {
		gidecek := map[string]bool{}
		for _, aid := range removedAnnotationIDs {
			gidecek[aid] = true
		}
		kalan := []domain.Annotation{}
		for _, a := range s.Annotations {
			if !gidecek[a.ID] {
				kalan = append(kalan, a)
			}
		}
		s.Annotations = kalan
	}

	f.rows[id] = s
	return nil
}

func (f *fakeSectionStore) Reorder(
	ctx context.Context, userID, noteID, id string, newOrder int,
) error {
	if err := f.hata["Reorder"]; err != nil {
		return err
	}
	s, ok := f.bul(userID, noteID, id)
	if !ok {
		return application.ErrSectionNotFound()
	}

	liste := f.notunkiler(userID, noteID)
	if newOrder < 0 || newOrder >= len(liste) {
		return application.ErrSectionOrderInvalid()
	}

	eski := s.Order
	if eski == newOrder {
		return nil
	}

	// ARADAKİLER KAYIYOR — gerçek davranışın taklidi.
	for _, o := range liste {
		if o.ID == id {
			continue
		}
		switch {
		case eski < newOrder && o.Order > eski && o.Order <= newOrder:
			o.Order--
			f.rows[o.ID] = o
		case eski > newOrder && o.Order >= newOrder && o.Order < eski:
			o.Order++
			f.rows[o.ID] = o
		}
	}

	s.Order = newOrder
	f.rows[id] = s
	return nil
}

func (f *fakeSectionStore) Delete(
	ctx context.Context, userID, noteID, id string,
) error {
	if err := f.hata["Delete"]; err != nil {
		return err
	}
	s, ok := f.bul(userID, noteID, id)
	if !ok {
		return application.ErrSectionNotFound()
	}

	delete(f.rows, id)

	// SIRALAR KAPANIYOR, boşluk kalmıyor.
	for _, o := range f.notunkiler(userID, noteID) {
		if o.Order > s.Order {
			o.Order--
			f.rows[o.ID] = o
		}
	}
	return nil
}

func (f *fakeSectionStore) DeleteByNote(
	ctx context.Context, userID, noteID string,
) error {
	if err := f.hata["DeleteByNote"]; err != nil {
		return err
	}
	for id, s := range f.rows {
		if s.UserID == userID && s.NoteID == noteID {
			delete(f.rows, id)
		}
	}
	return nil
}

var _ application.SectionRepository = (*fakeSectionStore)(nil)

// --- SectionAnnotations (görev 4.6) ---
//
// Açıklama metotları da gerçek davranışı taklit ediyor: sınırlar,
// "zaten takılıysa sessizce çık" ve halka sıra numarasının en büyüğün
// bir fazlası olması. Taklit etmezse o kararlar sınanmamış olur.

func (f *fakeSectionStore) aciklamaBul(
	userID, noteID, sectionID, annotationID string,
) (domain.Section, int, error) {
	s, ok := f.bul(userID, noteID, sectionID)
	if !ok {
		return domain.Section{}, 0, application.ErrSectionNotFound()
	}
	for i, a := range s.Annotations {
		if a.ID == annotationID {
			return s, i, nil
		}
	}
	return domain.Section{}, 0, application.ErrAnnotationNotFound()
}

func (f *fakeSectionStore) AddAnnotation(
	ctx context.Context, userID, noteID, sectionID, selectedText string,
) (string, error) {
	if err := f.hata["AddAnnotation"]; err != nil {
		return "", err
	}
	s, ok := f.bul(userID, noteID, sectionID)
	if !ok {
		return "", application.ErrSectionNotFound()
	}
	if len(s.Annotations) >= domain.MaxAnnotationsPerNote {
		return "", application.ErrTooManyAnnotations()
	}

	f.sayac++
	id := sahteKimlik(f.sayac)
	s.Annotations = append(s.Annotations, domain.Annotation{
		ID: id, SelectedText: selectedText,
	})
	f.rows[sectionID] = s
	return id, nil
}

func (f *fakeSectionStore) AddTurn(
	ctx context.Context, userID, noteID, sectionID, annotationID string,
	payload domain.Document,
) (string, error) {
	if err := f.hata["AddTurn"]; err != nil {
		return "", err
	}
	s, i, err := f.aciklamaBul(userID, noteID, sectionID, annotationID)
	if err != nil {
		return "", err
	}
	if len(s.Annotations[i].Turns) >= domain.MaxTurnsPerAnnotation {
		return "", application.ErrTooManyTurns()
	}

	f.sayac++
	id := sahteKimlik(f.sayac)
	s.Annotations[i].Turns = append(s.Annotations[i].Turns, domain.Turn{
		ID:      id,
		Seq:     domain.NextTurnSeq(s.Annotations[i]),
		Kind:    domain.TurnKindFree,
		Payload: payload,
	})
	f.rows[sectionID] = s
	return id, nil
}

// SetFormTurn, bölümdeki dil notunu yazar: yoksa ekler, varsa tazeler.
func (f *fakeSectionStore) SetFormTurn(
	_ context.Context, userID, noteID, sectionID, annotationID string,
	form domain.Form,
) (string, error) {
	if err := f.hata["SetFormTurn"]; err != nil {
		return "", err
	}
	s, i, err := f.aciklamaBul(userID, noteID, sectionID, annotationID)
	if err != nil {
		return "", err
	}

	for j := range s.Annotations[i].Turns {
		if s.Annotations[i].Turns[j].Kind == domain.TurnKindForm {
			kopya := form
			s.Annotations[i].Turns[j].Form = &kopya
			f.rows[sectionID] = s
			return s.Annotations[i].Turns[j].ID, nil
		}
	}

	if len(s.Annotations[i].Turns) >= domain.MaxTurnsPerAnnotation {
		return "", application.ErrTooManyTurns()
	}

	f.sayac++
	id := sahteKimlik(f.sayac)
	kopya := form
	s.Annotations[i].Turns = append(s.Annotations[i].Turns, domain.Turn{
		ID:   id,
		Seq:  domain.NextTurnSeq(s.Annotations[i]),
		Kind: domain.TurnKindForm,
		Form: &kopya,
	})
	f.rows[sectionID] = s
	return id, nil
}

func (f *fakeSectionStore) SetPartOrder(
	_ context.Context, userID, noteID, sectionID, annotationID string,
	order []string,
) error {
	if err := f.hata["SetPartOrder"]; err != nil {
		return err
	}
	s, i, err := f.aciklamaBul(userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}
	s.Annotations[i].PartOrder = order
	f.rows[sectionID] = s
	return nil
}

func (f *fakeSectionStore) UpdateTurn(
	ctx context.Context, userID, noteID, sectionID, annotationID,
	turnID string, payload domain.Document,
) error {
	if err := f.hata["UpdateTurn"]; err != nil {
		return err
	}
	s, i, err := f.aciklamaBul(userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}
	for j, t := range s.Annotations[i].Turns {
		if t.ID == turnID {
			s.Annotations[i].Turns[j].Payload = payload
			f.rows[sectionID] = s
			return nil
		}
	}
	return application.ErrTurnNotFound()
}

func (f *fakeSectionStore) DeleteTurn(
	ctx context.Context, userID, noteID, sectionID, annotationID,
	turnID string,
) error {
	if err := f.hata["DeleteTurn"]; err != nil {
		return err
	}
	s, i, err := f.aciklamaBul(userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}

	kalan := []domain.Turn{}
	bulundu := false
	for _, t := range s.Annotations[i].Turns {
		if t.ID == turnID {
			bulundu = true
			continue
		}
		kalan = append(kalan, t)
	}
	if !bulundu {
		return application.ErrTurnNotFound()
	}

	s.Annotations[i].Turns = kalan
	f.rows[sectionID] = s
	return nil
}

func (f *fakeSectionStore) AddTag(
	ctx context.Context, userID, noteID, sectionID, annotationID,
	tag string,
) error {
	if err := f.hata["AddTag"]; err != nil {
		return err
	}
	s, i, err := f.aciklamaBul(userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}

	// ZATEN TAKILIYSA SESSİZCE ÇIKILIYOR.
	for _, mevcut := range s.Annotations[i].Tags {
		if mevcut == tag {
			return nil
		}
	}
	if len(s.Annotations[i].Tags) >= domain.MaxTagsPerAnnotation {
		return application.ErrTooManyTags()
	}

	s.Annotations[i].Tags = append(s.Annotations[i].Tags, tag)
	f.rows[sectionID] = s
	return nil
}

func (f *fakeSectionStore) RemoveTag(
	ctx context.Context, userID, noteID, sectionID, annotationID,
	tag string,
) error {
	if err := f.hata["RemoveTag"]; err != nil {
		return err
	}
	s, i, err := f.aciklamaBul(userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}

	// TAKILI OLMAYANI ÇIKARMAK HATA DEĞİL: istenen sonuç zaten
	// sağlanmış.
	kalan := []string{}
	for _, mevcut := range s.Annotations[i].Tags {
		if mevcut != tag {
			kalan = append(kalan, mevcut)
		}
	}
	s.Annotations[i].Tags = kalan
	f.rows[sectionID] = s
	return nil
}

var _ application.SectionAnnotations = (*fakeSectionStore)(nil)

// --- Referanslar (ADR-0036) ---
//
// Sahte depo GERÇEKTEN tarıyor: gövdelerde referans sayıyor ve
// söküyor. Taklit etmeseydi "silince bağlar sökülüyor" kararı
// sınanmamış olurdu.

func (f *fakeSectionStore) FindReferrers(
	ctx context.Context, userID, noteID, sectionID string,
) ([]application.SectionReferrer, error) {
	if err := f.hata["FindReferrers"]; err != nil {
		return nil, err
	}

	out := []application.SectionReferrer{}
	for _, s := range f.notunkiler(userID, noteID) {
		// SİLİNECEK BÖLÜMÜN KENDİSİ DIŞARIDA.
		if s.ID == sectionID {
			continue
		}
		if n := domain.CountSectionRefs(s.Body, sectionID); n > 0 {
			out = append(out, application.SectionReferrer{
				SectionID: s.ID, Title: s.Title, Count: n,
			})
		}
	}
	return out, nil
}

func (f *fakeSectionStore) StripRefs(
	ctx context.Context, userID, noteID, sectionID string,
) error {
	if err := f.hata["StripRefs"]; err != nil {
		return err
	}

	for _, s := range f.notunkiler(userID, noteID) {
		temiz, degisti := domain.StripSectionRefs(s.Body, sectionID)
		if !degisti {
			continue
		}
		s.Body = temiz
		f.rows[s.ID] = s
	}
	return nil
}

// sahteKimlik, veritabanının ürettiğiyle AYNI BİÇİMDE kimlik üretir:
// 24 küçük harf onaltılık karakter.
//
// NİÇİN ÖNEMLİ: gövdedeki bölüm referansı işareti hedefinin biçimini
// doğruluyor (domain → ValidSectionID) ve biçimi bozuk olan işaret
// ATILIYOR. Sahte depo "bolum-1" gibi kimlik üretirken referans
// testleri kurgularını hiç kuramıyordu — işaret sessizce düşüyordu.
//
// Sahte deponun gerçeğe bu noktada benzemesi şart: benzemezse testler
// gerçekte olmayan bir dünyayı sınar.
func sahteKimlik(n int) string {
	return fmt.Sprintf("%024x", n)
}
