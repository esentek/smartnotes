// ROL:     DRIVEN ADAPTER
//          MongoDB bağlantısı ve index kurulumu. Alan bilgisi taşımaz;
//          hangi index'in kurulacağını modüller söyler (ADR-0010, ADR-0026).
// KALIP:   -

package mongodb

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

// pingTimeout, sağlık kontrolünün askıda kalmaması için üst sınır. Sağlık ucu
// her istekte ping atıyor (design.md → karar 6); sınır olmazsa veritabanı
// yanıt vermediğinde /health/ready de yanıt vermez.
const pingTimeout = 2 * time.Second

// disconnectTimeout, başarısız bir açılıştan sonra yarım kalmış istemciyi
// kapatmak için üst sınır. Sınırsız bir Disconnect, sürücü arka plan işini
// bitiremediğinde süresiz bloklar.
const disconnectTimeout = 5 * time.Second

// Store, veritabanı bağlantısını tutar. Modüllere yalnız *mongo.Database
// verilir; istemcinin kendisi burada kalır, çünkü kapatma işi buranın
// sorumluluğu.
type Store struct {
	client *mongo.Client
	db     *mongo.Database
}

// Connect, veritabanına bağlanır ve bağlantının gerçekten çalıştığını ping ile
// doğrular.
//
// Ping zorunlu: mongo.Connect tembel davranıyor ve ulaşılamayan bir adres için
// bile hata döndürmüyor. Ping olmadan uygulama "bağlandım" diyerek açılır ve
// ilk istekte patlar. Açılmayan bir uygulama, yanlış cevap veren bir
// uygulamadan iyidir (ADR-0016).
func Connect(ctx context.Context, uri, dbName string) (*Store, error) {
	if uri == "" {
		return nil, fmt.Errorf("mongodb: bağlantı dizgisi boş")
	}
	if dbName == "" {
		return nil, fmt.Errorf("mongodb: veritabanı adı boş")
	}

	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		// Bağlantı dizgisi log'a ya da hataya YAZILMAZ: şifre içeriyor
		// (ADR-0018, ADR-0027 kural 24).
		return nil, fmt.Errorf("mongodb: istemci kurulamadı: %w", err)
	}

	s := &Store{client: client, db: client.Database(dbName)}

	if err := s.Ping(ctx); err != nil {
		// Yarım açılmış istemciyi bırakmıyoruz.
		//
		// Gelen ctx'ten TÜRETMİYORUZ: ping süresi dolmuşsa o ctx çoktan iptal
		// olmuş olur ve Disconnect hiç çalışmaz. Ama süre sınırı da ŞART —
		// sınırsız bir Disconnect, sürücü arka plan işini bitiremezse süresiz
		// bloklar.
		closeCtx, cancel := context.WithTimeout(
			context.Background(), disconnectTimeout)
		defer cancel()
		_ = client.Disconnect(closeCtx)
		return nil, err
	}
	return s, nil
}

// DB, modüllere verilecek veritabanı tutamacı.
func (s *Store) DB() *mongo.Database { return s.db }

// Ping, veritabanının erişilebilir olduğunu söyler. /health/ready bunu her
// istekte çağırır.
func (s *Store) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()

	if err := s.client.Ping(ctx, readpref.Primary()); err != nil {
		return fmt.Errorf("mongodb: erişilemiyor: %w", err)
	}
	return nil
}

// Close, bağlantıyı kapatır. Kapanış sırasında HTTP sunucusundan SONRA
// çağrılır: tersi olursa çalışan bir istek veritabanı altından çekilmiş hâlde
// patlar (ADR-0016).
func (s *Store) Close(ctx context.Context) error {
	if err := s.client.Disconnect(ctx); err != nil {
		return fmt.Errorf("mongodb: bağlantı kapatılamadı: %w", err)
	}
	return nil
}

// IndexSet, bir koleksiyonun index'leri. Modüller kendi setlerini module.go
// üzerinden verir; bu paket hangi koleksiyonun var olduğunu bilmez.
type IndexSet struct {
	Collection string
	Models     []mongo.IndexModel
}

// EnsureIndexes, verilen index'leri kurar ve kurulan sayısını döner.
//
// MongoDB'de şema yok; index'ler PostgreSQL'deki migration'ın karşılığıdır.
// Onlar olmadan unique kısıtı ve süre aşımına dayalı silme çalışmıyor, sorgular
// tarama yapıyor (ADR-0016). Bu yüzden açılışta koşar ve başarısız olursa
// uygulama açılmaz.
//
// Yinelenebilir (idempotent): CreateMany var olan index'i yeniden kurmaz.
//
// Boş liste hata değil; sıfır döner. Çağıran tarafın bu sayıyı log'a yazması
// bekleniyor — hiçbir şey yapmayan bir adımın sessiz kalması kötü.
func EnsureIndexes(ctx context.Context, db *mongo.Database, sets []IndexSet) (int, error) {
	total := 0
	for _, set := range sets {
		if set.Collection == "" {
			return total, fmt.Errorf("mongodb: index seti koleksiyon adı taşımıyor")
		}
		if len(set.Models) == 0 {
			continue
		}
		created, err := db.Collection(set.Collection).
			Indexes().CreateMany(ctx, set.Models)
		if err != nil {
			return total, fmt.Errorf(
				"mongodb: %q koleksiyonunun index'leri kurulamadı: %w",
				set.Collection, err)
		}
		total += len(created)
	}
	return total, nil
}
