// ROL:     DRIVEN ADAPTER
//          application/section_repository.go'daki SectionAnnotations
//          outbound port'unu MongoDB ile karşılar.
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"fmt"

	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
)

// AYRI DOSYA, `section_repository.go`'nun içinde değil.
//
// İkisi aynı struct'ın metotları ve aynı koleksiyona gidiyor; ayrı
// dosyada durmalarının sebebi arayüz ayrımının dosyada da görünmesi:
// `SectionRepository` bölümün yaşam döngüsü, `SectionAnnotations`
// bölümün içindeki açıklamalar.
//
// DAVRANIŞ NOTUN AÇIKLAMALARIYLA AYNI (`note-sections` spec'i). Her
// metot `note_repository.go`'daki eşinin aynı kalıbını izliyor; tek
// fark filtrenin `noteId` ve bölüm kimliğini de taşıması.
//
// ARAMA SATIRI HER DEĞİŞİKLİKTE TAZELENİYOR, not tarafıyla aynı:
// açıklamanın işaretli cümlesi ve halkalarının metni aranabilir
// (`note-search` spec'i). Etiket değişiklikleri tazeleme GEREKTİRMİYOR
// — etiket adları arama satırına girmiyor, etiketin kendi yolu var.

// sectionFilter, bölümü tek bir bölüm olarak seçen filtre.
//
// ÜÇ ALAN BİRDEN: `_id`, `userId` ve `noteId`. Bölüm kimliği tek başına
// yetmez — `noteId` olmadan başka bir notun bölümüne yazılabilirdi
// (ADR-0012).
func sectionFilter(oid bson.ObjectID, userID, noteID string) bson.M {
	return bson.M{"_id": oid, "userId": userID, "noteId": noteID}
}

// findAnnotation, bölümün bir açıklamasını döner.
//
// Bölümü OKUYARAK buluyor, ayrı bir sorgu yazmıyor: `FindByID` sahiplik
// filtresini zaten uyguluyor ve açıklamalar kaydın içinde geliyor.
func (r *SectionRepository) findAnnotation(
	ctx context.Context, userID, noteID, sectionID, annotationID string,
) (domain.Annotation, error) {
	s, err := r.FindByID(ctx, userID, noteID, sectionID)
	if err != nil {
		return domain.Annotation{}, err
	}
	for _, a := range s.Annotations {
		if a.ID == annotationID {
			return a, nil
		}
	}
	return domain.Annotation{}, application.ErrAnnotationNotFound()
}

// AddAnnotation, bölüme yeni açıklama ekler.
//
// Sınır FİLTREDE kontrol ediliyor, ayrı bir okumayla değil: `$expr` ile
// dizinin uzunluğu yazma anında bakılıyor, yani sayma ile yazma
// arasında yarış yok. Not tarafı da aynısını yapıyor.
func (r *SectionRepository) AddAnnotation(
	ctx context.Context, userID, noteID, sectionID, selectedText string,
) (string, error) {
	oid, err := bson.ObjectIDFromHex(sectionID)
	if err != nil {
		return "", application.ErrSectionNotFound()
	}

	// Kimlik BURADA üretiliyor: biçimi veritabanının kimlik biçimi ve
	// domain onu bilmiyor (ADR-0005).
	a := domain.Annotation{
		ID:           bson.NewObjectID().Hex(),
		SelectedText: selectedText,
	}

	filter := sectionFilter(oid, userID, noteID)
	filter["$expr"] = bson.M{"$lt": bson.A{
		bson.M{"$size": bson.M{"$ifNull": bson.A{"$annotations", bson.A{}}}},
		domain.MaxAnnotationsPerNote,
	}}

	res, err := r.col.UpdateOne(ctx, filter,
		bson.M{"$push": bson.M{"annotations": a}})
	if err != nil {
		return "", apperr.Unknown(fmt.Errorf("açıklama eklenemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		// İki sebep olabilir: bölüm yok/başkasının, ya da sınır dolu.
		// AYIRT ETMEK İÇİN okuyoruz — ama yalnız hata yolunda, yani
		// mutlu yolda fazladan sorgu yok.
		return "", r.annotationAddReason(ctx, userID, noteID, sectionID)
	}

	// Yalnız işaretli cümlesi olan, hiç halkası olmayan açıklama da
	// aranabilir: kullanıcı bir cümleyi işaretlemiş ve o cümle aramada
	// bulunmalı.
	if err := r.refreshSearch(ctx, userID, noteID, sectionID); err != nil {
		return "", err
	}
	return a.ID, nil
}

// annotationAddReason, eşleşmeyen yazmanın sebebini söyler.
func (r *SectionRepository) annotationAddReason(
	ctx context.Context, userID, noteID, sectionID string,
) error {
	s, err := r.FindByID(ctx, userID, noteID, sectionID)
	if err != nil {
		return err
	}
	if len(s.Annotations) >= domain.MaxAnnotationsPerNote {
		return application.ErrTooManyAnnotations()
	}
	// Bölüm var, sınır dolu değil: beklenmeyen durum.
	return apperr.Unknown(fmt.Errorf(
		"açıklama eklenemedi: bölüm %s yazmayı kabul etmedi", sectionID))
}

// AddTurn, bölümdeki bir ipliğin sonuna halka ekler.
func (r *SectionRepository) AddTurn(
	ctx context.Context, userID, noteID, sectionID, annotationID string,
	payload domain.Document,
) (string, error) {
	oid, err := bson.ObjectIDFromHex(sectionID)
	if err != nil {
		return "", application.ErrSectionNotFound()
	}

	a, err := r.findAnnotation(ctx, userID, noteID, sectionID, annotationID)
	if err != nil {
		return "", err
	}
	if len(a.Turns) >= domain.MaxTurnsPerAnnotation {
		return "", application.ErrTooManyTurns()
	}

	// Kimlik, sıra numarası ve tür BURADA. Numara dizinin uzunluğu
	// değil, en büyüğün bir fazlası: ortadaki halka silindikten sonra
	// yeni halka silinenin numarasını alırsa numara bir halkayı tek
	// başına işaret etmez.
	t := domain.Turn{
		ID:      bson.NewObjectID().Hex(),
		Seq:     domain.NextTurnSeq(a),
		Kind:    domain.TurnKindFree,
		Payload: payload,
	}

	filter := sectionFilter(oid, userID, noteID)
	filter["annotations.id"] = annotationID

	res, err := r.col.UpdateOne(ctx, filter,
		bson.M{"$push": bson.M{"annotations.$[a].turns": t}},
		options.UpdateOne().SetArrayFilters(
			[]any{bson.M{"a.id": annotationID}}),
	)
	if err != nil {
		return "", apperr.Unknown(fmt.Errorf("halka eklenemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		return "", application.ErrAnnotationNotFound()
	}

	if err := r.refreshSearch(ctx, userID, noteID, sectionID); err != nil {
		return "", err
	}
	return t.ID, nil
}

// UpdateTurn, tek bir halkanın içeriğini değiştirir.
func (r *SectionRepository) UpdateTurn(
	ctx context.Context, userID, noteID, sectionID, annotationID,
	turnID string, payload domain.Document,
) error {
	oid, err := bson.ObjectIDFromHex(sectionID)
	if err != nil {
		return application.ErrSectionNotFound()
	}

	// Halkanın VARLIĞI önce doğrulanıyor. Doğrulanmazsa konumsal yazma
	// ya sessizce hiçbir şey yapıyor ya da dizi hiç yoksa hata veriyor.
	a, err := r.findAnnotation(ctx, userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}
	if !hasTurn(a, turnID) {
		return application.ErrTurnNotFound()
	}

	filter := sectionFilter(oid, userID, noteID)
	filter["annotations.id"] = annotationID

	res, err := r.col.UpdateOne(ctx, filter,
		bson.M{"$set": bson.M{
			"annotations.$[a].turns.$[t].payload": payload,
		}},
		options.UpdateOne().SetArrayFilters([]any{
			bson.M{"a.id": annotationID},
			bson.M{"t.id": turnID},
		}),
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("halka güncellenemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		return application.ErrAnnotationNotFound()
	}
	return r.refreshSearch(ctx, userID, noteID, sectionID)
}

// DeleteTurn, bir ipliğin tek halkasını siler.
//
// Kalan halkaların `seq` değerlerine DOKUNULMUYOR: `$pull` yalnız o
// öğeyi çıkarıyor. Son halkası silinen açıklama yalnız işaretli
// cümlesiyle kalıyor, silinmiyor.
func (r *SectionRepository) DeleteTurn(
	ctx context.Context, userID, noteID, sectionID, annotationID,
	turnID string,
) error {
	oid, err := bson.ObjectIDFromHex(sectionID)
	if err != nil {
		return application.ErrSectionNotFound()
	}

	a, err := r.findAnnotation(ctx, userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}
	if !hasTurn(a, turnID) {
		return application.ErrTurnNotFound()
	}

	filter := sectionFilter(oid, userID, noteID)
	filter["annotations.id"] = annotationID

	res, err := r.col.UpdateOne(ctx, filter,
		bson.M{"$pull": bson.M{
			"annotations.$[a].turns": bson.M{"id": turnID},
		}},
		options.UpdateOne().SetArrayFilters(
			[]any{bson.M{"a.id": annotationID}}),
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("halka silinemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		return application.ErrAnnotationNotFound()
	}

	// Son halkası silinen açıklama yalnız işaretli cümlesiyle kalıyor;
	// satır da o hâle dönüyor, silinmiyor.
	return r.refreshSearch(ctx, userID, noteID, sectionID)
}

// AddTag, bölümün açıklamasına etiket takar.
//
// OKU-SONRA-YAZ. `$addToSet` tek işlemde hem tekilliği hem eklemeyi
// yapardı ama sınırı kontrol edemezdi: dizinin o anki uzunluğunu
// bilmek gerekiyor.
//
// Eşzamanlı iki ekleme birini kaybedebilir; bu projede tek kullanıcı
// kendi defterine bakıyor ve etiket takmak saniyede bir geçen bir yol
// değil (ADR-0010). Not tarafı da aynı tercihi yapmış.
func (r *SectionRepository) AddTag(
	ctx context.Context, userID, noteID, sectionID, annotationID,
	tag string,
) error {
	oid, err := bson.ObjectIDFromHex(sectionID)
	if err != nil {
		return application.ErrSectionNotFound()
	}

	a, err := r.findAnnotation(ctx, userID, noteID, sectionID, annotationID)
	if err != nil {
		return err
	}

	// ZATEN TAKILIYSA SESSİZCE ÇIKILIYOR: kullanıcının istediği sonuç
	// zaten duruyor, hata göstermek gereksiz bir engel olurdu.
	for _, current := range a.Tags {
		if current == tag {
			return nil
		}
	}

	if len(a.Tags) >= domain.MaxTagsPerAnnotation {
		return application.ErrTooManyTags()
	}

	filter := sectionFilter(oid, userID, noteID)
	filter["annotations.id"] = annotationID

	res, err := r.col.UpdateOne(ctx, filter,
		bson.M{"$push": bson.M{"annotations.$[a].tags": tag}},
		options.UpdateOne().SetArrayFilters(
			[]any{bson.M{"a.id": annotationID}}),
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("etiket takılamadı: %w", err))
	}
	if res.MatchedCount == 0 {
		return application.ErrAnnotationNotFound()
	}
	return nil
}

// RemoveTag, etiketi bölümün açıklamasından çıkarır.
//
// `$pull` TEK İŞLEMDE yapıyor: diziyi yeniden yazmak, aynı anda
// eklenen bir etiketi kaybetmek demekti.
//
// Takılı olmayan bir etiketi çıkarmak HATA DEĞİL: istenen sonuç
// (etiket orada olmasın) zaten sağlanmış.
func (r *SectionRepository) RemoveTag(
	ctx context.Context, userID, noteID, sectionID, annotationID,
	tag string,
) error {
	oid, err := bson.ObjectIDFromHex(sectionID)
	if err != nil {
		return application.ErrSectionNotFound()
	}

	filter := sectionFilter(oid, userID, noteID)
	filter["annotations.id"] = annotationID

	res, err := r.col.UpdateOne(ctx, filter,
		bson.M{"$pull": bson.M{"annotations.$[a].tags": tag}},
		options.UpdateOne().SetArrayFilters(
			[]any{bson.M{"a.id": annotationID}}),
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("etiket çıkarılamadı: %w", err))
	}
	if res.MatchedCount == 0 {
		return application.ErrAnnotationNotFound()
	}
	return nil
}

// Arayüzün TAM karşılandığı derleme anında doğrulanıyor.
var _ application.SectionAnnotations = (*SectionRepository)(nil)

// SetFormTurn, bölümdeki ipliğin dil notunu yazar: yoksa ekler, varsa
// tazeler. Davranış not tarafıyla aynı (`note_repository.go`).
func (r *SectionRepository) SetFormTurn(
	ctx context.Context, userID, noteID, sectionID, annotationID string,
	form domain.Form,
) (string, error) {
	oid, err := bson.ObjectIDFromHex(sectionID)
	if err != nil {
		return "", application.ErrSectionNotFound()
	}

	a, err := r.findAnnotation(ctx, userID, noteID, sectionID, annotationID)
	if err != nil {
		return "", err
	}

	filter := sectionFilter(oid, userID, noteID)
	filter["annotations.id"] = annotationID

	if current := domain.FormTurn(a); current != nil {
		res, err := r.col.UpdateOne(ctx, filter,
			bson.M{"$set": bson.M{
				"annotations.$[a].turns.$[t].form": form,
			}},
			options.UpdateOne().SetArrayFilters([]any{
				bson.M{"a.id": annotationID},
				bson.M{"t.id": current.ID},
			}),
		)
		if err != nil {
			return "", apperr.Unknown(fmt.Errorf("dil notu tazelenemedi: %w", err))
		}
		if res.MatchedCount == 0 {
			return "", application.ErrAnnotationNotFound()
		}
		if err := r.refreshSearch(ctx, userID, noteID, sectionID); err != nil {
			return "", err
		}
		return current.ID, nil
	}

	if len(a.Turns) >= domain.MaxTurnsPerAnnotation {
		return "", application.ErrTooManyTurns()
	}

	t := domain.Turn{
		ID:   bson.NewObjectID().Hex(),
		Seq:  domain.NextTurnSeq(a),
		Kind: domain.TurnKindForm,
		Form: &form,
	}

	res, err := r.col.UpdateOne(ctx, filter,
		bson.M{"$push": bson.M{"annotations.$[a].turns": t}},
		options.UpdateOne().SetArrayFilters([]any{bson.M{"a.id": annotationID}}),
	)
	if err != nil {
		return "", apperr.Unknown(fmt.Errorf("dil notu eklenemedi: %w", err))
	}
	if res.MatchedCount == 0 {
		return "", application.ErrAnnotationNotFound()
	}

	if err := r.refreshSearch(ctx, userID, noteID, sectionID); err != nil {
		return "", err
	}
	return t.ID, nil
}

// SetPartOrder, bölümdeki ipliğin parça sırasını yazar.
//
// Arama satırı tazelenmiyor: düzen bilgisi aranabilir metni
// değiştirmiyor.
func (r *SectionRepository) SetPartOrder(
	ctx context.Context, userID, noteID, sectionID, annotationID string,
	order []string,
) error {
	oid, err := bson.ObjectIDFromHex(sectionID)
	if err != nil {
		return application.ErrSectionNotFound()
	}

	filter := sectionFilter(oid, userID, noteID)
	filter["annotations.id"] = annotationID

	res, err := r.col.UpdateOne(ctx, filter,
		bson.M{"$set": bson.M{"annotations.$[a].partOrder": order}},
		options.UpdateOne().SetArrayFilters([]any{bson.M{"a.id": annotationID}}),
	)
	if err != nil {
		return apperr.Unknown(fmt.Errorf("parça sırası yazılamadı: %w", err))
	}
	if res.MatchedCount == 0 {
		return application.ErrAnnotationNotFound()
	}
	return nil
}
