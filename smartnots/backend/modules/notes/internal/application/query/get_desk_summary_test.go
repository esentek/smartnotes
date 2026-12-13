// query/get_desk_summary_handler.go testleri.

package query_test

import (
	"context"
	"errors"
	"testing"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/application/query"
	"smartnots/pkg/apperr"
	"smartnots/pkg/authctx"
)

// fakeSummaries, özet okuyucusunun bellek içi karşılığı.
//
// Sahiplik filtresini GERÇEKTEN uyguluyor: hesap başına ayrı satır
// tutuyor. Tutmasaydı sahiplik testi hiçbir şey yakalamadan yeşil
// kalırdı (ADR-0019).
type fakeSummaries struct {
	rows map[string]application.DeskSummary
	err  error

	// cagrilanKullanici, porta HANGİ kimliğin geçtiğini kaydeder.
	cagrilanKullanici string
}

func newFakeSummaries() *fakeSummaries {
	return &fakeSummaries{rows: map[string]application.DeskSummary{}}
}

func (f *fakeSummaries) Summary(
	_ context.Context, userID string,
) (application.DeskSummary, error) {
	f.cagrilanKullanici = userID
	if f.err != nil {
		return application.DeskSummary{}, f.err
	}
	// Kaydı olmayan hesap için dört sıfır: boş defter hata değil.
	return f.rows[userID], nil
}

func TestDeskSummaryReturnsTheFourCounts(t *testing.T) {
	f := newFakeSummaries()
	f.rows[kullanici] = application.DeskSummary{
		Notes: 12, Topics: 4, Annotations: 37, Tags: 9,
	}
	h := query.NewGetDeskSummaryHandler(f)

	resp, err := h.Handle(
		authctx.WithUserID(context.Background(), kullanici),
		&query.GetDeskSummaryRequest{},
	)
	if err != nil {
		t.Fatalf("özet alınamadı: %v", err)
	}

	if resp.Notes != 12 || resp.Topics != 4 ||
		resp.Annotations != 37 || resp.Tags != 9 {
		t.Errorf("sayılar yanlış: %+v", resp)
	}
}

func TestEmptyDeskReportsZeros(t *testing.T) {
	// Yeni hesabın defteri boş ve bu olağan: hata değil, dört sıfır.
	h := query.NewGetDeskSummaryHandler(newFakeSummaries())

	resp, err := h.Handle(
		authctx.WithUserID(context.Background(), kullanici),
		&query.GetDeskSummaryRequest{},
	)
	if err != nil {
		t.Fatalf("boş defter hata döndürdü: %v", err)
	}
	if resp.Notes != 0 || resp.Topics != 0 ||
		resp.Annotations != 0 || resp.Tags != 0 {
		t.Errorf("boş defterde sıfır beklenirken %+v döndü", resp)
	}
}

func TestDeskSummaryCountsOnlyItsOwnAccount(t *testing.T) {
	// Kimlik CONTEXT'TEN geçiyor ve porta o kimlik gidiyor. İstek tipinde
	// kullanıcı alanı olsaydı herkes başkasının defterini sorabilirdi
	// (ADR-0012).
	f := newFakeSummaries()
	f.rows[kullanici] = application.DeskSummary{Notes: 12}
	f.rows[digeri] = application.DeskSummary{Notes: 500}
	h := query.NewGetDeskSummaryHandler(f)

	resp, err := h.Handle(
		authctx.WithUserID(context.Background(), kullanici),
		&query.GetDeskSummaryRequest{},
	)
	if err != nil {
		t.Fatalf("özet alınamadı: %v", err)
	}

	if resp.Notes != 12 {
		t.Errorf("not sayısı %d, beklenen 12 — başka hesabın defteri sayılmış",
			resp.Notes)
	}
	if f.cagrilanKullanici != kullanici {
		t.Errorf("porta %q geçti, beklenen %q",
			f.cagrilanKullanici, kullanici)
	}
}

func TestDeskSummaryWithoutASessionIsRefused(t *testing.T) {
	// Context'te kimlik yoksa handler iş yapmıyor: koruma tablosundan bir
	// uç kaçarsa diye ikinci savunma hattı (ADR-0027 kural 1).
	f := newFakeSummaries()
	h := query.NewGetDeskSummaryHandler(f)

	_, err := h.Handle(context.Background(), &query.GetDeskSummaryRequest{})
	if err == nil {
		t.Fatal("oturumsuz istek kabul edildi")
	}
	if f.cagrilanKullanici != "" {
		t.Error("kimlik yokken depoya gidildi")
	}
}

func TestDeskSummaryPropagatesStoreErrors(t *testing.T) {
	// Depo hatası YUTULMUYOR: yutulsaydı kullanıcı dört sıfır görür ve
	// defterinin boşaldığını sanırdı.
	f := newFakeSummaries()
	f.err = apperr.Unknown(errors.New("veritabanı yok"))
	h := query.NewGetDeskSummaryHandler(f)

	_, err := h.Handle(
		authctx.WithUserID(context.Background(), kullanici),
		&query.GetDeskSummaryRequest{},
	)
	if err == nil {
		t.Fatal("depo hatası yutuldu")
	}
}
