// ROL:     INBOUND PORT
//          Defterde arama use case'i.
// KALIP:   Query (CQRS)

package query

import (
	"context"
	"strings"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
)

// DefaultSearchLimit, limit verilmediğinde dönen satır sayısı.
//
// Sekiz: açılır listenin gösterdiği satır sayısı. İstemci en sık bu
// sayıyı istiyor ve varsayılanın onunla aynı olması, istemcinin her
// çağrıda limit yazmasını gereksiz kılıyor.
const DefaultSearchLimit = 8

// MaxSearchLimit, istenebilecek en yüksek satır sayısı.
//
// Tam sayfa sonuç görünümü bu sayıyı istiyor. Sınır olmazsa tek bir
// istek binlerce satır çekip sunucuyu ve tarayıcıyı birlikte
// yorabilirdi.
const MaxSearchLimit = 500

// SearchNotesRequest, arama isteği.
//
// İkisi de SORGU DİZİSİNDE, yolda değil: aranan söz kullanıcının
// yazdığı serbest metin ve yolda taşınması adresi kaçışlı
// karakterlerle dolduruyordu. Tam sayfa sonucun kendi adresi var ama
// o adres istemci tarafında bir YOL; sunucuya her iki görünüm de aynı
// sorgu diziyle geliyor.
type SearchNotesRequest struct {
	Query string `query:"q"`
	Mode  string `query:"mode"`
	Limit int    `query:"limit"`
}

// SearchNotesHandler, defterde arar.
type SearchNotesHandler struct {
	search application.SearchIndex
}

func NewSearchNotesHandler(search application.SearchIndex) *SearchNotesHandler {
	return &SearchNotesHandler{search: search}
}

// Handle, eşleşmeleri ve toplam sayıyı döner.
//
// BOŞ SORGU HİÇ ARANMIYOR: boş liste dönüyor ve veritabanına
// gidilmiyor. Hata değil, çünkü kullanıcı kutuyu boşalttığında istemci
// bu durumu bir arıza gibi göstermemeli (spec → "Arama açık bir
// hareketle başlar").
//
// TANINMAYAN MOD REDDEDİLİYOR. Sessizce bir moda düşülseydi kullanıcı
// yanlış yerde arandığını hiç anlamazdı.
func (h *SearchNotesHandler) Handle(
	ctx context.Context, req *SearchNotesRequest,
) (*application.SearchResponse, error) {
	userID, err := application.UserIDFrom(ctx)
	if err != nil {
		return nil, err
	}

	kind := domain.SearchKind(strings.TrimSpace(req.Mode))
	if !domain.IsValidSearchKind(kind) {
		return nil, apperr.Invalid("search.mode_invalid",
			"arama kapsamı title, body ya da annotation olmalı")
	}

	query := strings.TrimSpace(req.Query)
	if query == "" {
		empty := application.ToSearchResponse(string(kind), query, nil, 0)
		return &empty, nil
	}

	hits, total, err := h.search.Search(ctx, userID, kind, query, resolveLimit(req.Limit))
	if err != nil {
		return nil, err
	}

	out := application.ToSearchResponse(string(kind), query, hits, total)
	return &out, nil
}

// resolveLimit, istenen limiti sınırların içine çeker.
//
// Sıfır ve negatif değer "verilmedi" sayılıyor: istemci alanı hiç
// göndermediğinde Go'da sıfır geliyor ve bunu hata saymak her çağrıda
// limit yazmayı zorunlu kılardı.
func resolveLimit(requested int) int {
	if requested <= 0 {
		return DefaultSearchLimit
	}
	if requested > MaxSearchLimit {
		return MaxSearchLimit
	}
	return requested
}
