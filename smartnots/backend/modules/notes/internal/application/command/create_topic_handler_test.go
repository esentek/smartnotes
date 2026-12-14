// Konu başlığı açma use case'inin testleri.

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
	e := setup()

	got, err := e.create.Handle(session(user), &command.CreateTopicRequest{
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
	if row.UserID != user {
		t.Errorf("kayıt %q kullanıcısına yazıldı", row.UserID)
	}
}

// TestChildTopicGetsTheAncestorChain, alt başlığın ata zincirini doğru
// aldığını doğrular.
//
// Zincir yanlış kurulsaydı alt ağaç sorgusu o konu başlığını hiç bulamazdı —
// kullanıcı konu başlığını ağaçta görür ama notları listelenmezdi.
func TestChildTopicGetsTheAncestorChain(t *testing.T) {
	e := setup()

	software := e.addTopic(t, user, "", "Yazılım")

	architecture, err := e.create.Handle(session(user), &command.CreateTopicRequest{
		Name:     "Mimari",
		ParentID: software,
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	row := e.topics.rows[architecture.ID]
	if len(row.Path) != 1 || row.Path[0] != software {
		t.Errorf("ata zinciri %v, beklenen [%s]", row.Path, software)
	}

	// Üçüncü seviye: zincir iki ata taşımalı.
	ddd, err := e.create.Handle(session(user), &command.CreateTopicRequest{
		Name:     "DDD",
		ParentID: architecture.ID,
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	row = e.topics.rows[ddd.ID]
	if len(row.Path) != 2 || row.Path[0] != software || row.Path[1] != architecture.ID {
		t.Errorf("ata zinciri %v, beklenen [%s %s]",
			row.Path, software, architecture.ID)
	}
}

// TestNameIsTrimmedBeforeStoring, adın kırpılmış hâliyle saklandığını
// doğrular.
func TestNameIsTrimmedBeforeStoring(t *testing.T) {
	e := setup()

	got, err := e.create.Handle(session(user), &command.CreateTopicRequest{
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
	e := setup()

	cases := []struct {
		name  string
		value string
	}{
		{"boş", ""},
		{"yalnız boşluk", "   "},
		{"çok uzun", strings.Repeat("a", domain.MaxNameRunes+1)},
	}

	for _, c := range cases {
		_, err := e.create.Handle(session(user),
			&command.CreateTopicRequest{Name: c.value})
		wantCode(t, err, "topic.name_invalid")
	}

	if len(e.topics.rows) != 0 {
		t.Errorf("geçersiz adla %d kayıt yazıldı", len(e.topics.rows))
	}
}

// TestMissingParentIsRejected, var olmayan üst başlığın reddedildiğini
// doğrular.
func TestMissingParentIsRejected(t *testing.T) {
	e := setup()

	_, err := e.create.Handle(session(user), &command.CreateTopicRequest{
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
	e := setup()

	someoneElses := e.addTopic(t, theOther, "", "Yazılım")

	_, err := e.create.Handle(session(user), &command.CreateTopicRequest{
		Name:     "Mimari",
		ParentID: someoneElses,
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
	e := setup()

	software := e.addTopic(t, user, "", "Yazılım")
	e.addTopic(t, user, software, "Mimari", software)

	_, err := e.create.Handle(session(user), &command.CreateTopicRequest{
		Name:     "Mimari",
		ParentID: software,
	})
	wantCode(t, err, "topic.name_taken")
}

// TestSameNameUnderDifferentParentsIsAllowed, farklı üstler altında aynı
// adın kabul edildiğini doğrular. Tekillik kuralı fazla geniş olmamalı.
func TestSameNameUnderDifferentParentsIsAllowed(t *testing.T) {
	e := setup()

	software := e.addTopic(t, user, "", "Yazılım")
	spor := e.addTopic(t, user, "", "Spor")
	e.addTopic(t, user, software, "Mimari", software)

	_, err := e.create.Handle(session(user), &command.CreateTopicRequest{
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
	e := setup()

	// Yirmi seviyelik bir zincir kuruyoruz.
	path := []string{}
	parent := ""
	for level := 1; level <= domain.MaxDepth; level++ {
		id := e.addTopic(t, user, parent,
			"seviye"+string(rune('a'+level-1)), path...)
		path = append(append([]string{}, path...), id)
		parent = id
	}

	_, err := e.create.Handle(session(user), &command.CreateTopicRequest{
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
	e := setup()

	_, err := e.create.Handle(context.Background(),
		&command.CreateTopicRequest{Name: "Yazılım"})
	wantCode(t, err, "auth.no_session")

	if len(e.topics.rows) != 0 {
		t.Errorf("oturumsuz istek %d kayıt yazdı", len(e.topics.rows))
	}
}
