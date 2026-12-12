// ROL:     DRIVEN ADAPTER
//          Depo testlerinin paylaştığı MongoDB kurulumu. GERÇEK bir
//          veritabanına karşı koşuyor: collation'lı tekil index ve
//          pipeline'lı güncelleme sahte bir depoda sınanamaz (ADR-0019).
// KALIP:   -

package infrastructure_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcmongo "github.com/testcontainers/testcontainers-go/modules/mongodb"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"smartnots/modules/notes/internal/domain"
	"smartnots/modules/notes/internal/infrastructure"
	"smartnots/pkg/apperr"
	"smartnots/pkg/mongodb"
)

// mongoImage, depo testlerinin kullandığı imaj. Üretimdeki sürümle aynı
// olmak zorunda: collation davranışı sürüme bağlı.
const mongoImage = "mongo:8"

const (
	kullanici = "kullanici-1"
	digeri    = "kullanici-2"
)

// paylasilanDB, bütün depo testlerinin kullandığı veritabanı.
//
// Konteyner TEST PAKETİ BAŞINA BİR KEZ kalkıyor, test başına değil: her
// test için ayrı konteyner kaldırmak paketi dakikalarca sürdürürdü.
// Testler birbirinden koleksiyonları temizleyerek yalıtılıyor.
var paylasilanDB *mongo.Database

// TestMain, konteyneri kaldırır ve testler bitince indirir.
//
// Docker yoksa depo testleri ATLANIYOR, kırmızıya düşmüyor: geliştiricinin
// makinesinde Docker olmayabilir ve bu bir kod hatası değil. Atlandığı
// GÖRÜNÜR oluyor — sessizce geçmiyor.
func TestMain(m *testing.M) {
	disableReaper()

	container, uri := mongoKaldir()

	if uri != "" {
		client, err := mongo.Connect(options.Client().ApplyURI(uri))
		if err != nil {
			uyar("veritabanına bağlanılamadı", err)
		} else {
			paylasilanDB = client.Database("smartnots_test")
			defer func() {
				ctx, cancel := context.WithTimeout(
					context.Background(), 10*time.Second)
				defer cancel()
				_ = client.Disconnect(ctx)
			}()
		}
	}

	code := m.Run()

	if container != nil {
		_ = testcontainers.TerminateContainer(container)
	}
	os.Exit(code)
}

// disableReaper, testcontainers'ın temizlik konteynerini devre dışı
// bırakır.
//
// "Ryuk" adındaki o konteyner, test süreci yarıda kesilirse ortalıkta
// kalan konteynerleri topluyor. Faydalı bir ağ; ama bazı Docker
// kurulumlarında (özellikle Windows'ta) hiç ayağa kalkmıyor ve o zaman
// BÜTÜN depo testleri atlanıyor — yani kodun en kritik parçası hiç
// sınanmamış oluyor.
//
// Bedeli şu: test süreci Ctrl-C ile kesilirse MongoDB konteyneri ayakta
// kalır ve elle silinmesi gerekir (docker rm -f). Normal akışta TestMain
// onu zaten kendisi indiriyor, dolayısıyla pencere dar.
//
// Ayar ortam değişkeninden okunuyor ve testcontainers onu BİR KEZ, ilk
// kullanımda okuyor; bu yüzden burada, her şeyden önce ayarlanıyor.
func disableReaper() {
	if err := os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true"); err != nil {
		uyar("temizleyici devre dışı bırakılamadı", err)
	}
}

// mongoKaldir, MongoDB konteynerini kaldırır.
func mongoKaldir() (testcontainers.Container, string) {
	ctx := context.Background()

	container, err := tcmongo.Run(ctx, mongoImage)
	if err != nil {
		uyar("konteyner kaldırılamadı", err)
		return nil, ""
	}

	uri, err := container.ConnectionString(ctx)
	if err != nil {
		uyar("bağlantı dizgisi okunamadı", err)
		_ = testcontainers.TerminateContainer(container)
		return nil, ""
	}
	return container, uri
}

// uyar, depo testlerinin neden atlandığını stderr'e yazar. Sessiz atlama
// kötü: testler koşmadığı hâlde "ok" görünür.
func uyar(mesaj string, err error) {
	fmt.Fprintf(os.Stderr, "depo testleri: %s: %v\n", mesaj, err)
}

// --- test ortamı -------------------------------------------------------

// depo, testin kullanacağı temiz depoyu ve not sayacını döner.
//
// Her test koleksiyonları DÜŞÜRÜYOR: index'ler de gidiyor ve yeniden
// kuruluyor, yani "index gerçekten kuruluyor mu" sorusu her testte
// yeniden sorulmuş oluyor.
func depo(t *testing.T) (*infrastructure.TopicRepository, *infrastructure.NoteCounter) {
	t.Helper()
	if paylasilanDB == nil {
		t.Skip("Docker yok — depo testleri atlandı")
	}

	ctx := context.Background()
	for _, ad := range []string{
		infrastructure.TopicsCollection,
		infrastructure.NotesCollection,

		// Bölüm AYRI KOLEKSİYONDA (ADR-0036): notla birlikte
		// düşmüyor, burada ayrıca düşürülmesi gerekiyor. Yoksa bir
		// testin bölümleri sonrakine sızar.
		infrastructure.SectionsCollection,
	} {
		if err := paylasilanDB.Collection(ad).Drop(ctx); err != nil {
			t.Fatalf("%q düşürülemedi: %v", ad, err)
		}
	}

	if _, err := mongodb.EnsureIndexes(ctx, paylasilanDB,
		[]mongodb.IndexSet{infrastructure.TopicIndexes()}); err != nil {
		t.Fatalf("index'ler kurulamadı: %v", err)
	}

	return infrastructure.NewTopicRepository(paylasilanDB),
		infrastructure.NewNoteCounter(paylasilanDB)
}

// ekle, teste konu başlığı yazar ve kimliğini döner.
func ekle(
	t *testing.T,
	r *infrastructure.TopicRepository,
	userID, parentID, name string,
	path ...string,
) string {
	t.Helper()

	if path == nil {
		path = []string{}
	}
	id, err := r.Create(context.Background(), domain.Topic{
		UserID:   userID,
		ParentID: parentID,
		Name:     name,
		Path:     path,
	})
	if err != nil {
		t.Fatalf("%q yazılamadı: %v", name, err)
	}
	return id
}

// wantCode, hatanın beklenen kodu taşıdığını doğrular.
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

// wantPath, bir konu başlığının ata zincirini doğrular.
func wantPath(
	t *testing.T,
	r *infrastructure.TopicRepository,
	userID, id, ad string,
	want ...string,
) {
	t.Helper()

	got, err := r.FindByID(context.Background(), userID, id)
	if err != nil {
		t.Fatalf("%s okunamadı: %v", ad, err)
	}
	if len(got.Path) != len(want) {
		t.Errorf("%s: ata zinciri %v, beklenen %v", ad, got.Path, want)
		return
	}
	for i := range want {
		if got.Path[i] != want[i] {
			t.Errorf("%s: ata zinciri %v, beklenen %v", ad, got.Path, want)
			return
		}
	}
}

// adlar, konu başlığı diliminden ad listesi çıkarır.
func adlar(hs []domain.Topic) []string {
	out := make([]string, 0, len(hs))
	for _, h := range hs {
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

// not, not sayacının sayacağı bir kayıt yazar.
//
// `notes` koleksiyonu bu fazda yazılmadı; test onu ELLE oluşturuyor.
// MongoDB şemasız olduğu için ilk yazmada koleksiyon kendiliğinden
// doğuyor. Böylece "notu olan konu başlığı silinemez" kuralı bugün sınanabiliyor
// (design → karar 8).
func not(t *testing.T, userID, topicID string) {
	t.Helper()

	_, err := paylasilanDB.Collection(infrastructure.NotesCollection).
		InsertOne(context.Background(), map[string]any{
			"userId":  userID,
			"topicId": topicID,
			"title":   "test notu",
		})
	if err != nil {
		t.Fatalf("not yazılamadı: %v", err)
	}
}
