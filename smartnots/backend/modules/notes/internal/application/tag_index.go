// ROL:     OUTBOUND PORT
//          Etiketlerin toplanması ve bir etiketin eşleşmeleri.
// KALIP:   Repository (PoEAA)

package application

import (
	"context"

	"smartnots/modules/notes/internal/domain"
)

// TagCount, bir etiket ve kaç açıklamada kullanıldığı.
type TagCount struct {
	Tag   string
	Count int
}

// TagMatch, bir etiketin tek eşleşmesi.
//
// Kaynak notun ADI DA taşınıyor, yalnız kimliği değil: sonuç görünümü
// her eşleşmenin hangi nottan geldiğini yazıyor ve adı ayrıca sormak
// eşleşme başına bir sorgu daha demekti.
type TagMatch struct {
	NoteID    string
	NoteTitle string

	// SectionID ve SectionTitle, eşleşmenin hangi SAYFADA olduğu
	// (ADR-0036). İkisi de BOŞSA eşleşme notun kendi gövdesinde, yani
	// birinci sayfada — `tag-index` spec'i o durumda bölüm adının
	// yazılmamasını istiyor.
	//
	// Kimlik VE ad birlikte dönüyor: ad satırı çizmek için, kimlik
	// tıklanınca doğru sayfaya gitmek için.
	SectionID    string
	SectionTitle string

	// Annotation, eşleşen açıklamanın TAMAMI: işaretli metin,
	// yazıları ve etiketleri.
	Annotation domain.Annotation
}

// TagIndex, etiketleri toplar.
//
// NoteRepository'den AYRI, NoteCounter ile aynı sebeple: ikisi de yalnız
// OKUYAN ve toplama yapan adaptörler. Depo arayüzüne eklenselerdi, notu
// yazan her taklit bu iki metodu da taşımak zorunda kalırdı.
//
// KAPSAM YOK: toplama defterin tamamında koşuyor, konu başlığı ağacından
// bağımsız (08 design → karar 3). Tek süzgeç kullanıcı kimliği
// (ADR-0012).
type TagIndex interface {
	// ListTags, kullanıcının bütün etiketlerini eşleşme sayılarıyla
	// döner. Sıra: çok kullanılan önce, eşitlikte ada göre.
	ListTags(ctx context.Context, userID string) ([]TagCount, error)

	// FindByTag, bir etiketin bütün eşleşmelerini döner.
	//
	// Eşleşmesi olmayan ad BOŞ dilim veriyor, hata değil: kullanıcının
	// elindeki bir adın karşılığı olmaması olağan bir sonuç.
	FindByTag(ctx context.Context, userID, tag string) ([]TagMatch, error)
}
