// ROL:     DRIVEN ADAPTER
//          Depo testlerinin paylaştığı MongoDB kurulumu. GERÇEK bir
//          veritabanına karşı koşuyor: tekil index, TTL ve atomik güncelleme
//          sahte bir depoda sınanamaz (ADR-0019).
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

	"smartnots/pkg/mongodb"
)

// mongoImage, depo testlerinin kullandığı imaj. Üretimdeki sürümle aynı
// olmak zorunda: index davranışı ve TTL temizleyicisi sürüme bağlı.
const mongoImage = "mongo:8"

// paylasilanDB, bütün depo testlerinin kullandığı veritabanı.
//
// Konteyner TEST PAKETİ BAŞINA BİR KEZ kalkıyor, test başına değil: her test
// için ayrı konteyner kaldırmak paketi dakikalarca sürdürürdü. Testler
// birbirinden koleksiyonları temizleyerek yalıtılıyor.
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

// disableReaper, testcontainers'ın temizlik konteynerini devre dışı bırakır.
//
// "Ryuk" adındaki o konteyner, test süreci yarıda kesilirse ortalıkta kalan
// konteynerleri topluyor. Faydalı bir ağ; ama bazı Docker kurulumlarında
// (özellikle Windows'ta) hiç ayağa kalkmıyor ve o zaman BÜTÜN depo testleri
// atlanıyor — yani kodun en kritik parçası hiç sınanmamış oluyor.
//
// Bedeli şu: test süreci Ctrl-C ile kesilirse MongoDB konteyneri ayakta
// kalır ve elle silinmesi gerekir (docker rm -f). Normal akışta TestMain onu
// zaten kendisi indiriyor, dolayısıyla pencere dar. Sınanmayan depo koduyla
// yaşamaktansa bu bedel kabul ediliyor.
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

// veritabani, testin kullanacağı temiz veritabanını döner.
//
// Her test koleksiyonları DÜŞÜRÜYOR: index'ler de gidiyor ve yeniden
// kuruluyor, yani "index gerçekten kuruluyor mu" sorusu her testte yeniden
// sorulmuş oluyor.
func veritabani(t *testing.T) *mongo.Database {
	t.Helper()
	if paylasilanDB == nil {
		t.Skip("Docker yok — depo testleri atlandı")
	}

	ctx := context.Background()
	for _, ad := range []string{"users", "sessions", "email_verifications"} {
		if err := paylasilanDB.Collection(ad).Drop(ctx); err != nil {
			t.Fatalf("%q düşürülemedi: %v", ad, err)
		}
	}
	return paylasilanDB
}

// indexleriKur, verilen setleri kurar ve kurulan sayısını döner.
func indexleriKur(t *testing.T, db *mongo.Database, sets ...mongodb.IndexSet) int {
	t.Helper()
	n, err := mongodb.EnsureIndexes(context.Background(), db, sets)
	if err != nil {
		t.Fatalf("index'ler kurulamadı: %v", err)
	}
	return n
}

// testAni, depo testlerinin sabit başlangıç anı.
var testAni = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
