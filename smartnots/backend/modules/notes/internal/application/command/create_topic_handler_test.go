// ROL:     INBOUND PORT
//          Konu başlığı açma use case'inin testleri.
// KALIP:   -

package command_test

import (
	"context"
	"strings"
	"testing"

	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/domain"
)

// TestRootTopicIsCreated, üst başlık verilmeden açılan konu başlığının kök
// olduğunu doğrular.
func TestRootTopicIsCreated(t *testing.T) {
	e := kur()

	got, err := e.create.Handle(oturum(kullanici), &command.CreateTopicRequest{
		Name: "Yazılım",
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.ParentID != "" {
		t.Errorf("üst başlık %q, beklenen boş", got.ParentID)
	}
	if got.Name != "Yazılım" {
		t.Errorf("ad %q", got.Name)
	}

	row := e.topics.rows[got.ID]
	if len(row.Path) != 0 {
		t.Errorf("kök konu başlığının ata zinciri boş olmalı, gelen: %v", row.Path)
	}
	if row.UserID != kullanici {
		t.Errorf("kayıt %q kullanıcısına yazıldı", row.UserID)
	}
}

// TestChildTopicGetsTheAncestorChain, alt başlığın ata zincirini doğru
// aldığını doğrular.
//
// Zincir yanlış kurulsaydı alt ağaç sorgusu o konu başlığını hiç bulamazdı —
// kullanıcı konu başlığını ağaçta görür ama notları listelenmezdi.
func TestChildTopicGetsTheAncestorChain(t *testing.T) {
	e := kur()

	yazilim := e.baslikEkle(t, kullanici, "", "Yazılım")

	mimari, err := e.create.Handle(oturum(kullanici), &command.CreateTopicRequest{
		Name:     "Mimari",
		ParentID: yazilim,
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	row := e.topics.rows[mimari.ID]
	if len(row.Path) != 1 || row.Path[0] != yazilim {
		t.Errorf("ata zinciri %v, beklenen [%s]", row.Path, yazilim)
	}

	// Üçüncü seviye: zincir iki ata taşımalı.
	ddd, err := e.create.Handle(oturum(kullanici), &command.CreateTopicRequest{
		Name:     "DDD",
		ParentID: mimari.ID,
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	row = e.topics.rows[ddd.ID]
	if len(row.Path) != 2 || row.Path[0] != yazilim || row.Path[1] != mimari.ID {
		t.Errorf("ata zinciri %v, beklenen [%s %s]",
			row.Path, yazilim, mimari.ID)
	}
}

// TestNameIsTrimmedBeforeStoring, adın kırpılmış hâliyle saklandığını
// doğrular.
func TestNameIsTrimmedBeforeStoring(t *testing.T) {
	e := kur()

	got, err := e.create.Handle(oturum(kullanici), &command.CreateTopicRequest{
		Name: "  Yazılım  ",
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.Name != "Yazılım" {
		t.Errorf("ad %q, beklenen %q", got.Name, "Yazılım")
	}
}

// TestInvalidNameIsRejectedBeforeTouchingTheStore, geçersiz adın
// veritabanına hiç gitmeden reddedildiğini doğrular.
func TestInvalidNameIsRejectedBeforeTouchingTheStore(t *testing.T) {
	e := kur()

	cases := []struct {
		name string
		ad   string
	}{
		{"boş", ""},
		{"yalnız boşluk", "   "},
		{"çok uzun", strings.Repeat("a", domain.MaxNameRunes+1)},
	}

	for _, c := range cases {
		_, err := e.create.Handle(oturum(kullanici),
			&command.CreateTopicRequest{Name: c.ad})
		wantCode(t, err, "topic.name_invalid")
	}

	if len(e.topics.rows) != 0 {
		t.Errorf("geçersiz adla %d kayıt yazıldı", len(e.topics.rows))
	}
}

// TestMissingParentIsRejected, var olmayan üst başlığın reddedildiğini
// doğrular.
func TestMissingParentIsRejected(t *testing.T) {
	e := kur()

	_, err := e.create.Handle(oturum(kullanici), &command.CreateTopicRequest{
		Name:     "Mimari",
		ParentID: "olmayan-id",
	})
	wantCode(t, err, "topic.parent_not_found")

	if len(e.topics.rows) != 0 {
		t.Errorf("%d kayıt yazıldı", len(e.topics.rows))
	}
}

// TestParentOfAnotherAccountIsRejected, başka hesabın konu başlığının üst başlık
// seçilemediğini doğrular.
//
// Bu testin işi sahiplik sınırını korumak: üst başlık okuması sahiplik
// filtresi olmadan yapılsaydı bir kullanıcı başkasının ağacına konu başlığı
// ekleyebilirdi.
func TestParentOfAnotherAccountIsRejected(t *testing.T) {
	e := kur()

	baskasinin := e.baslikEkle(t, digeri, "", "Yazılım")

	_, err := e.create.Handle(oturum(kullanici), &command.CreateTopicRequest{
		Name:     "Mimari",
		ParentID: baskasinin,
	})
	wantCode(t, err, "topic.parent_not_found")

	// Yalnız kurgudaki kayıt kalmış olmalı.
	if len(e.topics.rows) != 1 {
		t.Errorf("kayıt sayısı %d, beklenen 1", len(e.topics.rows))
	}
}

// TestDuplicateNameFromTheStoreReachesTheUser, deponun döndürdüğü çift
// kayıt hatasının kullanıcıya ulaştığını doğrular.
//
// Handler tekilliği KENDİSİ kontrol etmiyor — veritabanının tekil
// index'ine bırakıyor. Dolayısıyla o hatayı yutmaması gerekiyor; yutsaydı
// kullanıcı sessiz bir başarısızlık görürdü.
func TestDuplicateNameFromTheStoreReachesTheUser(t *testing.T) {
	e := kur()

	yazilim := e.baslikEkle(t, kullanici, "", "Yazılım")
	e.baslikEkle(t, kullanici, yazilim, "Mimari", yazilim)

	_, err := e.create.Handle(oturum(kullanici), &command.CreateTopicRequest{
		Name:     "Mimari",
		ParentID: yazilim,
	})
	wantCode(t, err, "topic.name_taken")
}

// TestSameNameUnderDifferentParentsIsAllowed, farklı üstler altında aynı
// adın kabul edildiğini doğrular. Tekillik kuralı fazla geniş olmamalı.
func TestSameNameUnderDifferentParentsIsAllowed(t *testing.T) {
	e := kur()

	yazilim := e.baslikEkle(t, kullanici, "", "Yazılım")
	spor := e.baslikEkle(t, kullanici, "", "Spor")
	e.baslikEkle(t, kullanici, yazilim, "Mimari", yazilim)

	_, err := e.create.Handle(oturum(kullanici), &command.CreateTopicRequest{
		Name:     "Mimari",
		ParentID: spor,
	})
	if err != nil {
		t.Errorf("farklı üst altında aynı ad reddedildi: %v", err)
	}
}

// TestCreateAtTheDepthLimitIsRejected, yirmi birinci seviyenin
// reddedildiğini doğrular.
func TestCreateAtTheDepthLimitIsRejected(t *testing.T) {
	e := kur()

	// Yirmi seviyelik bir zincir kuruyoruz.
	path := []string{}
	parent := ""
	for seviye := 1; seviye <= domain.MaxDepth; seviye++ {
		id := e.baslikEkle(t, kullanici, parent,
			"seviye"+string(rune('a'+seviye-1)), path...)
		path = append(append([]string{}, path...), id)
		parent = id
	}

	_, err := e.create.Handle(oturum(kullanici), &command.CreateTopicRequest{
		Name:     "taşan",
		ParentID: parent,
	})
	wantCode(t, err, "topic.depth_exceeded")
}

// TestCreateWithoutSessionIsRejected, oturumsuz isteğin reddedildiğini
// doğrular.
//
// Koruma tablosu bu ucu zaten oturumsuz geçirmiyor; bu İKİNCİ savunma
// hattının testi. Tablodan bir önek kaçarsa handler yine de yazmıyor.
func TestCreateWithoutSessionIsRejected(t *testing.T) {
	e := kur()

	_, err := e.create.Handle(context.Background(),
		&command.CreateTopicRequest{Name: "Yazılım"})
	wantCode(t, err, "auth.no_session")

	if len(e.topics.rows) != 0 {
		t.Errorf("oturumsuz istek %d kayıt yazdı", len(e.topics.rows))
	}
}
