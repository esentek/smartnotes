// ROL:     OUTBOUND PORT
//          Defterde arama. Aranan metinler notun dışında, kendi
//          koleksiyonunda duruyor; bu port oraya soruyor.
// KALIP:   Repository (PoEAA)

package application

import (
	"context"

	"smartnots/modules/notes/internal/domain"
)

// SearchHit, bir arama eşleşmesi.
//
// NOTUN ADI VE KONU BAŞLIĞI DA TAŞINIYOR, yalnız kimlikleri değil:
// sonuç satırı kullanıcının tıklamadan önce doğru sonucu tanımasına
// yetmeli ve adı ayrıca sormak eşleşme başına bir sorgu daha demekti.
type SearchHit struct {
	NoteID    string
	NoteTitle string

	// TopicName, notun altında durduğu konu başlığının adı. Ata
	// zincirinin TAMAMI değil: sonuç satırı tek satır ve derin bir
	// zincir onu okunamaz yapardı.
	TopicName string

	// SectionID ve SectionTitle, eşleşmenin hangi SAYFADA geçtiği
	// (ADR-0036). İkisi de BOŞSA eşleşme notun kendi gövdesinde, yani
	// birinci sayfada — `note-search` spec'i o durumda bölüm adının
	// yazılmamasını istiyor.
	//
	// Kimlik VE ad birlikte dönüyor: ad satırı çizmek için, kimlik
	// tıklanınca doğru sayfaya gitmek için. Yalnız kimlik dönseydi
	// istemci her sonuç satırı için bölümü ayrıca sorardı.
	SectionID    string
	SectionTitle string

	// AnnotationID yalnız açıklama aramasında dolu. Sonuç satırı hangi
	// açıklamanın eşleştiğini göstermek zorunda.
	AnnotationID string

	// Snippet, eşleşmenin geçtiği metin parçası.
	Snippet string
}

// SearchIndex, defterde arar.
//
// NoteRepository'den AYRI, TagIndex ile aynı sebeple: yalnız OKUYAN bir
// adaptör. Depo arayüzüne eklenseydi notu yazan her taklit bu metodu da
// taşımak zorunda kalırdı.
type SearchIndex interface {
	// Search, bir türde arar; eşleşmeleri ve TOPLAM sayıyı döner.
	//
	// Toplam ayrı dönüyor çünkü açılır liste sekiz satır gösterip
	// "yirmi sonucun tümünü gör" yazacak — gösterilen sayı ile var olan
	// sayı farklı şeyler.
	//
	// HESAP KİMLİĞİ ZORUNLU ve bu yalnız bir sözleşme değil:
	// veritabanındaki bileşik metin dizini kimliği taşımayan sorguyu
	// reddediyor (09 design → karar 2).
	//
	// Eşleşme yoksa BOŞ dilim ve sıfır dönüyor, hata değil: bulunamamak
	// olağan bir sonuç.
	Search(
		ctx context.Context,
		userID string,
		kind domain.SearchKind,
		query string,
		limit int,
	) (hits []SearchHit, total int, err error)
}
