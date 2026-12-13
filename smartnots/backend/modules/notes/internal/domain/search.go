// ROL:     DOMAIN
//          Arama satırının kuralı: üç tür sabit, bir satır hangi alanları
//          taşımak zorunda. Hiçbir şey import etmiyor — üçüncü parti
//          kütüphane ve context yasak (ADR-0005).
// KALIP:   -

package domain

import (
	"errors"
	"strings"
)

// SearchKind, bir arama satırının hangi içerikten türediği.
//
// Tip string'in kendisi DEĞİL, ondan türetilmiş ayrı bir tip:
// gelişigüzel bir dizge tür yerine geçemiyor ve derleyici karışıklığı
// yakalıyor. ReadingStatus da aynı sebeple böyle.
type SearchKind string

// Üç tür. Saklanan değerler İNGİLİZCE: veritabanı şemasının dili
// İngilizce (CLAUDE.md → Dil). Okuma statülerinde aynı şey bir kere
// yaşandı — ilk sürümde Türkçe saklanıyordu, kural gereği çevrildi.
//
// Kullanıcıya görünen adlar (Not adı · Not · Açıklama) BURADA YOK:
// onlar arayüzün işi ve bu dosya arayüzü bilmiyor.
const (
	// SearchKindTitle, notun adından türeyen satır. Not başına bir tane.
	SearchKindTitle SearchKind = "title"

	// SearchKindBody, notun gövdesinin düz metninden türeyen satır.
	// Not başına bir tane.
	SearchKindBody SearchKind = "body"

	// SearchKindAnnotation, bir açıklamadan türeyen satır. AÇIKLAMA
	// başına bir tane — not başına değil, çünkü sonuç hangi açıklamanın
	// eşleştiğini göstermek zorunda.
	SearchKindAnnotation SearchKind = "annotation"
)

// searchKinds, üç türün sabit listesi.
//
// Dizi değişkende değil fonksiyonda dönüyor: paket düzeyinde dışa açılan
// bir dilimi çağıran taraf yerinde değiştirebilirdi.
var searchKinds = []SearchKind{
	SearchKindTitle,
	SearchKindBody,
	SearchKindAnnotation,
}

var (
	// ErrSearchKindInvalid, verilen değer üç türden biri değil.
	ErrSearchKindInvalid = errors.New("arama türü tanınmıyor")

	// ErrSearchRowEmpty, satırın aranacak metni yok.
	ErrSearchRowEmpty = errors.New("arama satırının metni boş")

	// ErrSearchRowOwnerless, satırın sahibi ya da kaynak notu yok.
	ErrSearchRowOwnerless = errors.New("arama satırı sahipsiz olamaz")
)

// SearchKinds, üç türü sabit sırayla döner. Her çağrıda KOPYA.
func SearchKinds() []SearchKind {
	out := make([]SearchKind, len(searchKinds))
	copy(out, searchKinds)
	return out
}

// IsValidSearchKind, verilen değerin üç türden biri olduğunu söyler.
//
// Beyaz liste: tanımadığımız her değer reddediliyor. Kara liste olsaydı
// bir türü atlamak uçta sessizce açık bırakırdı.
func IsValidSearchKind(k SearchKind) bool {
	for _, v := range searchKinds {
		if v == k {
			return true
		}
	}
	return false
}

// SearchRow, aranabilir tek bir metin parçası.
//
// NOTUN İÇİNDE DEĞİL, AYRI: üç türün ayrı ayrı aranabilmesi için her biri
// ayrı bir SATIR olmak zorunda. MongoDB'nin metin araması tek bir alana
// sınırlanamıyor ve bir koleksiyonda tek metin dizini olabiliyor —
// dolayısıyla notun içine üç alan koymak türleri ayırt edilemez yapardı
// (design → karar 1).
//
// UserID her satırda TEKRAR duruyor, notun üzerinden okunmuyor: arama
// sorgusu nota hiç uğramıyor ve sahiplik süzgeci dizinin ilk anahtarı
// (design → karar 2).
type SearchRow struct {
	UserID string
	NoteID string
	Kind   SearchKind

	// SectionID, satırın hangi SAYFADAN türediği (ADR-0036).
	//
	// BOŞSA notun kendi gövdesi, yani BİRİNCİ SAYFA. Ayrı bir tür
	// (`SearchKindSectionBody` gibi) gerekmiyor: ADR-0036 madde 2 notu
	// birinci sayfa sayıyor, dolayısıyla "gövde" türü ikisini de
	// anlatıyor. Ayrı tür açılsaydı kullanıcı arama kapsamı olarak
	// "not gövdesi" ile "bölüm gövdesi"ni ayrı seçmek zorunda kalırdı
	// ve bu kapsam listesini dörtten beşe çıkarırdı.
	//
	// `title` satırlarında her zaman boş: notun adı sayfaya ait değil.
	SectionID string

	// AnnotationID yalnız SearchKindAnnotation satırlarında dolu.
	// Sonuç satırı hangi açıklamanın eşleştiğini göstermek zorunda.
	AnnotationID string

	// Text, aranan düz metin. Gövdede biçimden arındırılmış hâli,
	// açıklamada işaretli cümle ve halkaların metni birlikte.
	Text string
}

// AnnotationSearchText, bir açıklamanın aranabilir metnini üretir.
//
// İŞARETLİ CÜMLE VE HALKALAR BİRLİKTE, tek satırda. İki ayrı satır
// olsaydı aynı açıklama arama sonucuna iki kez düşerdi; kullanıcı için
// ikisi tek bir şey — "şu cümleye şunu yazmıştım".
//
// ETİKETLER BURADA YOK. Etiket aramasının kendi yolu var (var olan
// `/tags` ucu) ve etiket adlarını buraya karıştırmak, açıklama
// aramasında etiket adının eşleşmesine yol açardı.
func AnnotationSearchText(a Annotation) string {
	var b strings.Builder
	b.WriteString(a.SelectedText)

	for _, t := range a.Turns {
		// DİL NOTU BELGE TAŞIMIYOR, şema alanları taşıyor: `PlainText`
		// onu boş görür ve içeriği sessizce aranamaz olurdu.
		var metin string
		if t.Kind == TurnKindForm {
			if t.Form == nil {
				continue
			}
			metin = strings.TrimSpace(FormText(*t.Form))
		} else {
			metin = strings.TrimSpace(PlainText(t.Payload))
		}
		if metin == "" {
			continue
		}
		// Araya satır sonu: iki halkanın son ve ilk kelimesi uç uca
		// eklenip tek kelime gibi görünmesin.
		b.WriteString("\n")
		b.WriteString(metin)
	}
	return b.String()
}

// ValidateSearchRow, satırın saklanabilir olduğunu doğrular ve saklanacak
// hâlini döner.
//
// Kırpma doğrulamadan ÖNCE: yalnız boşluktan oluşan bir metin aranabilir
// bir şey değil ve satır olarak yazılmamalı.
//
// Metin BÜYÜK KÜÇÜK HARFE DOKUNULMADAN saklanıyor. Katlamayı metin
// dizininin dili yapıyor; burada küçültmek ADR-0034'ün yasakladığı şey
// olurdu ve Türkçe'de yanlış sonuç verirdi (design → karar 3).
func ValidateSearchRow(r SearchRow) (SearchRow, error) {
	if !IsValidSearchKind(r.Kind) {
		return SearchRow{}, ErrSearchKindInvalid
	}
	if strings.TrimSpace(r.UserID) == "" || strings.TrimSpace(r.NoteID) == "" {
		return SearchRow{}, ErrSearchRowOwnerless
	}

	r.Text = strings.TrimSpace(r.Text)
	if r.Text == "" {
		return SearchRow{}, ErrSearchRowEmpty
	}

	// Açıklama satırı hangi açıklamadan geldiğini taşımak zorunda;
	// taşımazsa sonuç satırı neyi göstereceğini bilemez.
	if r.Kind == SearchKindAnnotation && strings.TrimSpace(r.AnnotationID) == "" {
		return SearchRow{}, ErrSearchRowOwnerless
	}

	// NOT ADI SATIRI SAYFAYA AİT DEĞİL. Notun adı birinci sayfanın adı
	// (ADR-0036 madde 2) ama bölümün adı arama satırı üretmiyor —
	// üretseydi "not adı" kapsamı bölüm adlarını da bulurdu ve
	// `note-search` spec'i o kapsamı "yalnız ada bakar" diye
	// bağlıyor.
	if r.Kind == SearchKindTitle && strings.TrimSpace(r.SectionID) != "" {
		return SearchRow{}, ErrSearchRowOwnerless
	}

	return r, nil
}
