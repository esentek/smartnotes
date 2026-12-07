// ROL:     COMPOSITION
//          pkg/mongodb testleri.
//
//          Gerçek bir MongoDB'ye karşı koşan depo testleri bu fazda YOK: bu
//          fazda yazılan/okunan koleksiyon yok. İlk modülle birlikte
//          testcontainers ile gelecekler (ADR-0019).
// KALIP:   -

package mongodb_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"smartnots/pkg/mongodb"
)

func TestEmptyConnectionStringReturnsError(t *testing.T) {
	_, err := mongodb.Connect(context.Background(), "", "smartnots")
	if err == nil {
		t.Fatal("boş bağlantı dizgisi için hata beklenirken nil döndü")
	}
}

func TestEmptyDatabaseNameReturnsError(t *testing.T) {
	_, err := mongodb.Connect(
		context.Background(), "mongodb://localhost:27017", "")
	if err == nil {
		t.Fatal("boş veritabanı adı için hata beklenirken nil döndü")
	}
}

func TestUnreachableAddressReturnsError(t *testing.T) {
	// Connect'in ping atması bu yüzden zorunlu: mongo.Connect tembel davranıyor
	// ve ulaşılamayan bir adres için bile hata döndürmüyor. Ping olmadan
	// uygulama "bağlandım" diyerek açılır ve ilk istekte patlar (ADR-0016).
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1 numaralı port kullanılmıyor; bağlantı reddedilir.
	_, err := mongodb.Connect(ctx, "mongodb://127.0.0.1:1", "smartnots")
	if err == nil {
		t.Fatal("ulaşılamayan adres için hata beklenirken nil döndü")
	}
}

func TestErrorMessageDoesNotLeakConnectionString(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	const password = "s3cretParola"
	uri := "mongodb://kullanici:" + password + "@127.0.0.1:1/?connectTimeoutMS=200"

	_, err := mongodb.Connect(ctx, uri, "smartnots")
	if err == nil {
		t.Fatal("ulaşılamayan adres için hata beklenirken nil döndü")
	}

	// Bağlantı dizgisi şifre içeriyor; hata mesajına girmemeli
	// (ADR-0027 kural 24).
	if strings.Contains(err.Error(), password) {
		t.Errorf("şifre hata mesajına sızdı: %v", err)
	}
}

func TestEnsureIndexesReturnsZeroForEmptyList(t *testing.T) {
	// Modül yokken açılış bu yolu izliyor; hata vermemesi gerekiyor.
	count, err := mongodb.EnsureIndexes(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("boş liste hata döndürdü: %v", err)
	}
	if count != 0 {
		t.Errorf("kurulan index = %d, beklenen 0", count)
	}
}

func TestEnsureIndexesSkipsEmptyModelList(t *testing.T) {
	// Modeli olmayan bir set veritabanına hiç dokunmamalı; dokunsa nil
	// veritabanıyla panikler.
	sets := []mongodb.IndexSet{{Collection: "notes"}}

	count, err := mongodb.EnsureIndexes(context.Background(), nil, sets)
	if err != nil {
		t.Fatalf("boş model listesi hata döndürdü: %v", err)
	}
	if count != 0 {
		t.Errorf("kurulan index = %d, beklenen 0", count)
	}
}

func TestEnsureIndexesRejectsSetWithoutCollectionName(t *testing.T) {
	sets := []mongodb.IndexSet{{Collection: ""}}

	if _, err := mongodb.EnsureIndexes(context.Background(), nil, sets); err == nil {
		t.Fatal("koleksiyon adı olmayan set için hata beklenirken nil döndü")
	}
}
