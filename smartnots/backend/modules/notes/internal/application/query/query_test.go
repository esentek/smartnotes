// ROL:     INBOUND PORT
//          Okuma use case'lerinin testleri ve bellek içi depoları
//          (ADR-0019).
// KALIP:   Test Double (Fake)

package query_test

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"testing"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/application/query"
	"smartnots/modules/notes/internal/domain"
	"smartnots/pkg/apperr"
	"smartnots/pkg/authctx"
)

const (
	kullanici = "kullanici-1"
	digeri    = "kullanici-2"
)

// fakeTopics, konu başlığı deposunun okuma tarafının bellek içi karşılığı.
//
// Sahiplik filtresini GERÇEKTEN uyguluyor; uygulamasaydı sahiplik
// testleri hiçbir şey yakalamadan yeşil kalırdı.
type fakeTopics struct {
	rows  map[string]domain.Topic
	sayac int
	hata  error
}

func newFakeTopics() *fakeTopics {
	return &fakeTopics{rows: map[string]domain.Topic{}}
}

func (f *fakeTopics) ekle(
	userID, parentID, name string, path ...string,
) string {
	f.sayac++
	id := fmt.Sprintf("h%d", f.sayac)
	if path == nil {
		path = []string{}
	}
	f.rows[id] = domain.Topic{
		ID: id, UserID: userID, ParentID: parentID, Name: name, Path: path,
	}
	return id
}

func (f *fakeTopics) ListByUser(
	ctx context.Context, userID string,
) ([]domain.Topic, error) {
	if f.hata != nil {
		return nil, f.hata
	}

	out := []domain.Topic{}
	for _, row := range f.rows {
		if row.UserID == userID {
			out = append(out, row)
		}
	}
	// Gerçek depo ada göre sıralı dönüyor; fake aynısını yapıyor ki
	// testler sıraya güvenebilsin.
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (f *fakeTopics) Subtree(
	ctx context.Context, userID, id string,
) ([]domain.Topic, error) {
	if f.hata != nil {
		return nil, f.hata
	}

	kok, ok := f.rows[id]
	if !ok || kok.UserID != userID {
		return nil, application.ErrTopicNotFound()
	}

	out := []domain.Topic{kok}
	for _, row := range f.rows {
		if row.UserID != userID || row.ID == id {
			continue
		}
		for _, ata := range row.Path {
			if ata == id {
				out = append(out, row)
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Aşağıdaki metotlar okuma use case'lerinde kullanılmıyor; arayüzü
// karşılamak için var.

func (f *fakeTopics) Create(context.Context, domain.Topic) (string, error) {
	return "", errors.New("okuma testinde çağrılmamalı")
}

func (f *fakeTopics) FindByID(
	ctx context.Context, userID, id string,
) (domain.Topic, error) {
	row, ok := f.rows[id]
	if !ok || row.UserID != userID {
		return domain.Topic{}, application.ErrTopicNotFound()
	}
	return row, nil
}

func (f *fakeTopics) Rename(context.Context, string, string, string) error {
	return errors.New("okuma testinde çağrılmamalı")
}

func (f *fakeTopics) Move(
	context.Context, string, domain.Topic, string, []string,
) error {
	return errors.New("okuma testinde çağrılmamalı")
}

func (f *fakeTopics) Delete(context.Context, string, string) error {
	return errors.New("okuma testinde çağrılmamalı")
}

func (f *fakeTopics) CountChildren(
	context.Context, string, string,
) (int, error) {
	return 0, errors.New("okuma testinde çağrılmamalı")
}

// --- ortam -------------------------------------------------------------

type ortam struct {
	topics *fakeTopics

	list     *query.ListTopicsHandler
	subtree  *query.GetSubtreeHandler
	statuses *query.ListReadingStatusesHandler
}

func kur() *ortam {
	topics := newFakeTopics()
	return &ortam{
		topics:   topics,
		list:     query.NewListTopicsHandler(topics),
		subtree:  query.NewGetSubtreeHandler(topics),
		statuses: query.NewListReadingStatusesHandler(),
	}
}

func oturum(userID string) context.Context {
	return authctx.WithUserID(context.Background(), userID)
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()

	if err == nil {
		t.Fatalf("hata beklendi (%s), gelen: nil", code)
	}
	ae, ok := apperr.From(err)
	if !ok {
		t.Fatalf("apperr beklendi (%s), gelen: %v", code, err)
	}
	if ae.Code != code {
		t.Errorf("hata kodu %q, beklenen %q", ae.Code, code)
	}
}

// adlar, yanıttaki konu başlığı adlarını döner.
func adlar(resp *application.TopicListResponse) []string {
	out := make([]string, 0, len(resp.Topics))
	for _, h := range resp.Topics {
		out = append(out, h.Name)
	}
	return out
}

func wantNames(t *testing.T, got []string, want ...string) {
	t.Helper()

	if len(got) != len(want) {
		t.Errorf("konu başlıkları %v, beklenen %v", got, want)
		return
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("konu başlıkları %v, beklenen %v", got, want)
			return
		}
	}
}

// --- ağacın tamamı -----------------------------------------------------

// TestEmptyNotebookReturnsEmptyList, hiç konu başlığını olmayan kullanıcıya boş
// liste döndüğünü doğrular.
//
// Hata dönülse istemci açılışta hata ekranı gösterirdi; oysa boş defter
// normal bir durum.
func TestEmptyNotebookReturnsEmptyList(t *testing.T) {
	e := kur()

	got, err := e.list.Handle(oturum(kullanici), &query.ListTopicsRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if len(got.Topics) != 0 {
		t.Errorf("boş defterde %d konu başlığı döndü", len(got.Topics))
	}
	if got.Topics == nil {
		t.Error("liste nil — JSON'da null olarak yazılır")
	}
}

// TestWholeTreeComesInOneResponse, bütün konu başlıklarının tek yanıtta geldiğini
// ve her kaydın üst başlığıni bildirdiğini doğrular.
func TestWholeTreeComesInOneResponse(t *testing.T) {
	e := kur()

	yazilim := e.topics.ekle(kullanici, "", "Yazılım")
	mimari := e.topics.ekle(kullanici, yazilim, "Mimari", yazilim)
	e.topics.ekle(kullanici, mimari, "DDD", yazilim, mimari)

	got, err := e.list.Handle(oturum(kullanici), &query.ListTopicsRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	wantNames(t, adlar(got), "DDD", "Mimari", "Yazılım")

	// Her kayıt üst başlığıni taşımalı — istemci ağacı ondan kuruyor.
	for _, h := range got.Topics {
		switch h.Name {
		case "Yazılım":
			if h.ParentID != "" {
				t.Errorf("kökün üst başlığı %q", h.ParentID)
			}
		case "Mimari":
			if h.ParentID != yazilim {
				t.Errorf("Mimari'nin üstü %q", h.ParentID)
			}
		case "DDD":
			if h.ParentID != mimari {
				t.Errorf("DDD'nin üstü %q", h.ParentID)
			}
		}
	}
}

// TestTreeContainsOnlyOwnTopics, iki hesabın konu başlıklarını varken yanıtın
// yalnız kendi konu başlıklarını içerdiğini doğrular.
//
// Bu testin işi hesap yalıtımını korumak: filtre atlanırsa bir kullanıcı
// başkasının bütün konu ağacını görür.
func TestTreeContainsOnlyOwnTopics(t *testing.T) {
	e := kur()

	e.topics.ekle(kullanici, "", "Benim")
	e.topics.ekle(digeri, "", "Onun")
	e.topics.ekle(digeri, "", "Onun İkincisi")

	got, err := e.list.Handle(oturum(kullanici), &query.ListTopicsRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	wantNames(t, adlar(got), "Benim")
}

// TestListWithoutSessionIsRejected, oturumsuz isteğin reddedildiğini
// doğrular.
func TestListWithoutSessionIsRejected(t *testing.T) {
	e := kur()
	e.topics.ekle(kullanici, "", "Yazılım")

	_, err := e.list.Handle(context.Background(), &query.ListTopicsRequest{})
	wantCode(t, err, "auth.no_session")
}

// TestStoreFailureIsNotSwallowed, depo hatasının boş liste olarak
// gösterilmediğini doğrular.
//
// Yutulsaydı veritabanı arızasında kullanıcı "defteriniz boş" görürdü ve
// konu başlıklarını kaybettiğini sanardı.
func TestStoreFailureIsNotSwallowed(t *testing.T) {
	e := kur()
	e.topics.hata = errors.New("veritabanı yanıt vermiyor")

	if _, err := e.list.Handle(oturum(kullanici),
		&query.ListTopicsRequest{}); err == nil {
		t.Error("depo hatası yutuldu")
	}
}

// --- alt ağaç ----------------------------------------------------------

// TestSubtreeIncludesTheTopicItself, sonucun seçilen konu başlığını de
// içerdiğini doğrular.
//
// İçermeseydi üst başlığa doğrudan bağlı notlar kapsam dışında kalırdı.
// Ata zinciri konu başlığının kendisini taşımadığı için bu ayrı bir koşul
// gerektiriyor (design → karar 1).
func TestSubtreeIncludesTheTopicItself(t *testing.T) {
	e := kur()

	yazilim := e.topics.ekle(kullanici, "", "Yazılım")
	mimari := e.topics.ekle(kullanici, yazilim, "Mimari", yazilim)
	e.topics.ekle(kullanici, mimari, "DDD", yazilim, mimari)

	got, err := e.subtree.Handle(oturum(kullanici),
		&query.GetSubtreeRequest{ID: yazilim})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	wantNames(t, adlar(got), "DDD", "Mimari", "Yazılım")
}

// TestSubtreeReachesEveryDepth, üç kat aşağıdaki torunun da sonuçta yer
// aldığını doğrular.
func TestSubtreeReachesEveryDepth(t *testing.T) {
	e := kur()

	a := e.topics.ekle(kullanici, "", "A")
	b := e.topics.ekle(kullanici, a, "B", a)
	c := e.topics.ekle(kullanici, b, "C", a, b)
	e.topics.ekle(kullanici, c, "D", a, b, c)

	got, err := e.subtree.Handle(oturum(kullanici),
		&query.GetSubtreeRequest{ID: a})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	wantNames(t, adlar(got), "A", "B", "C", "D")
}

// TestSubtreeOfMiddleTopicExcludesSiblings, ara bir konu başlığının alt ağacının
// kardeş dalları içermediğini doğrular.
//
// Kullanıcı akışı bunu açıkça söylüyor: uç konu başlığı seçildiğinde kardeş
// konu başlıklarının etiketleri listede olmaz.
func TestSubtreeOfMiddleTopicExcludesSiblings(t *testing.T) {
	e := kur()

	yazilim := e.topics.ekle(kullanici, "", "Yazılım")
	mimari := e.topics.ekle(kullanici, yazilim, "Mimari", yazilim)
	e.topics.ekle(kullanici, mimari, "DDD", yazilim, mimari)
	e.topics.ekle(kullanici, yazilim, "Go", yazilim)

	got, err := e.subtree.Handle(oturum(kullanici),
		&query.GetSubtreeRequest{ID: mimari})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	wantNames(t, adlar(got), "DDD", "Mimari")
}

// TestSubtreeOfLeafIsItself, yaprak konu başlığının alt ağacının yalnız kendisi
// olduğunu doğrular.
func TestSubtreeOfLeafIsItself(t *testing.T) {
	e := kur()

	yazilim := e.topics.ekle(kullanici, "", "Yazılım")
	ddd := e.topics.ekle(kullanici, yazilim, "DDD", yazilim)

	got, err := e.subtree.Handle(oturum(kullanici),
		&query.GetSubtreeRequest{ID: ddd})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	wantNames(t, adlar(got), "DDD")
}

// TestSubtreeOfAnotherAccountIsNotFound, başka hesabın konu başlığının alt
// ağacının sorulamadığını doğrular.
func TestSubtreeOfAnotherAccountIsNotFound(t *testing.T) {
	e := kur()

	baskasinin := e.topics.ekle(digeri, "", "Onun")
	e.topics.ekle(digeri, baskasinin, "Onun Alt Konu başlığını", baskasinin)

	_, err := e.subtree.Handle(oturum(kullanici),
		&query.GetSubtreeRequest{ID: baskasinin})
	wantCode(t, err, "topic.not_found")
}

// TestSubtreeOfMissingTopicIsNotFound, var olmayan konu başlığı için
// "bulunamadı" döndüğünü doğrular.
func TestSubtreeOfMissingTopicIsNotFound(t *testing.T) {
	e := kur()

	_, err := e.subtree.Handle(oturum(kullanici),
		&query.GetSubtreeRequest{ID: "olmayan"})
	wantCode(t, err, "topic.not_found")
}

// TestSubtreeWithoutSessionIsRejected, oturumsuz isteğin reddedildiğini
// doğrular.
func TestSubtreeWithoutSessionIsRejected(t *testing.T) {
	e := kur()
	id := e.topics.ekle(kullanici, "", "Yazılım")

	_, err := e.subtree.Handle(context.Background(),
		&query.GetSubtreeRequest{ID: id})
	wantCode(t, err, "auth.no_session")
}

// --- statüler ----------------------------------------------------------

// TestFourStatusesComeInFixedOrder, dört statünün sabit sırayla
// döndüğünü doğrular.
func TestFourStatusesComeInFixedOrder(t *testing.T) {
	e := kur()

	got, err := e.statuses.Handle(oturum(kullanici),
		&query.ListReadingStatusesRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	want := []string{"to-reread", "to-read", "read", "wont-read"}
	if len(got.Statuses) != len(want) {
		t.Fatalf("statü sayısı %d, beklenen %d", len(got.Statuses), len(want))
	}
	for i := range want {
		if got.Statuses[i].Value != want[i] {
			t.Errorf("%d. statü %q, beklenen %q",
				i, got.Statuses[i].Value, want[i])
		}
		if got.Statuses[i].Label == "" {
			t.Errorf("%d. statünün görünen adı boş", i)
		}
	}
}

// TestStatusListDoesNotDependOnTheUser, statü listesinin kullanıcıya göre
// değişmediğini doğrular.
//
// Dönen bilgi herkes için aynı ve gizli bir şey taşımıyor; bu yüzden
// handler kimliği hiç okumuyor. Oturum şartını koruma tablosu koyuyor.
func TestStatusListDoesNotDependOnTheUser(t *testing.T) {
	e := kur()

	birinci, err := e.statuses.Handle(oturum(kullanici),
		&query.ListReadingStatusesRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	ikinci, err := e.statuses.Handle(oturum(digeri),
		&query.ListReadingStatusesRequest{})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	for i := range birinci.Statuses {
		if birinci.Statuses[i] != ikinci.Statuses[i] {
			t.Errorf("statü listesi kullanıcıya göre değişti")
		}
	}
}
