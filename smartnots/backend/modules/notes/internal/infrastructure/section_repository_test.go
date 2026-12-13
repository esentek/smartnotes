// Bölüm deposunun gerçek MongoDB'ye karşı testleri. Sıra
// kaydırması, projeksiyon ve silme sırası sahte bir depoda
// sınanamaz (ADR-0019).

package infrastructure_test

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
	"smartnots/modules/notes/internal/infrastructure"
	"smartnots/pkg/apperr"
	"smartnots/pkg/mongodb"
)

// bolumDepo, temiz bölüm deposunu, not deposunu ve bir notun kimliğini
// döner.
func sectionStore(t *testing.T) (
	*infrastructure.SectionRepository,
	*infrastructure.NoteRepository,
	string, // notun kimliği
) {
	t.Helper()

	notes, topics := noteStore(t)

	if _, err := mongodb.EnsureIndexes(context.Background(), paylasilanDB,
		[]mongodb.IndexSet{infrastructure.SectionIndexes()}); err != nil {
		t.Fatalf("bölüm index'leri kurulamadı: %v", err)
	}

	title := ekle(t, topics, kullanici, "", "Yazılım")
	not := notEkle(t, notes, kullanici, title, "Deneme 1",
		domain.StatusToRead)

	return infrastructure.NewSectionRepository(paylasilanDB), notes, not
}

// bolumEkle, teste bölüm yazar ve kimliğini döner.
func addSection(
	t *testing.T, r *infrastructure.SectionRepository, notID, name string,
) string {
	t.Helper()

	id, err := r.Create(context.Background(), kullanici, notID,
		domain.Section{Title: name, Body: domain.EmptyDocument()})
	if err != nil {
		t.Fatalf("%q yazılamadı: %v", name, err)
	}
	return id
}

// bolumAdlari, listedeki adları sırayla döner.
func sectionTitles(bs []domain.Section) []string {
	out := make([]string, 0, len(bs))
	for _, b := range bs {
		out = append(out, b.Title)
	}
	return out
}

func esitMi(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// kodu, hatanın uygulama kodunu döner.
func codeOf(t *testing.T, err error) string {
	t.Helper()
	var ae *apperr.Error
	if !errors.As(err, &ae) {
		t.Fatalf("apperr beklenirdi, gelen: %v", err)
	}
	return ae.Code
}

// --- Görev 3.2: index userId ile başlıyor ---

func TestSectionIndexStartsWithUserID(t *testing.T) {
	// ADR-0012: her index `userId` ile başlar. Bu test sabiti değil
	// index'in GERÇEK anahtar sırasını okuyor.
	set := infrastructure.SectionIndexes()

	if set.Collection != "sections" {
		t.Fatalf("koleksiyon adı %q", set.Collection)
	}
	if len(set.Models) == 0 {
		t.Fatal("hiç index tanımlı değil")
	}

	for _, m := range set.Models {
		keys, ok := m.Keys.(bson.D)
		if !ok || len(keys) == 0 {
			t.Fatalf("index anahtarları okunamadı: %#v", m.Keys)
		}
		if keys[0].Key != "userId" {
			t.Fatalf("index %q ile başlıyor, userId beklenirdi", keys[0].Key)
		}
	}
}

func TestSectionIndexIsActuallyCreated(t *testing.T) {
	r, _, _ := sectionStore(t)
	_ = r

	cur, err := paylasilanDB.Collection("sections").Indexes().
		List(context.Background())
	if err != nil {
		t.Fatalf("index listesi okunamadı: %v", err)
	}
	defer func() { _ = cur.Close(context.Background()) }()

	bulundu := false
	for cur.Next(context.Background()) {
		var doc struct {
			Name string `bson:"name"`
		}
		if err := cur.Decode(&doc); err != nil {
			t.Fatalf("index çözülemedi: %v", err)
		}
		if doc.Name == "user_note_order" {
			bulundu = true
		}
	}
	if !bulundu {
		t.Fatal("user_note_order index'i kurulmadı")
	}
}

// --- Görev 3.3: gövdesiz liste ---

func TestListByNoteDoesNotReturnBodies(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	id := addSection(t, r, not, "Giriş")
	body := domain.DocumentFromText("bu metin listede GELMEMELİ")
	if err := r.UpdateBody(ctx, kullanici, not, id, body, nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	rows, err := r.ListByNote(ctx, kullanici, not)
	if err != nil {
		t.Fatalf("liste okunamadı: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("%d bölüm döndü", len(rows))
	}

	// Projeksiyon `body` alanını dışarıda bırakıyor; okuma tarafı onu
	// boş belgeye çeviriyor (10 design → karar 4).
	if text := domain.PlainText(rows[0].Body); text != "" {
		t.Fatalf("liste gövdeyi getirdi: %q", text)
	}
	if rows[0].Title != "Giriş" {
		t.Fatalf("ad gelmedi: %q", rows[0].Title)
	}

	// Gövdeli okuma AYNI kaydı dolu getiriyor: eksik olan veri değil,
	// yalnız liste sorgusunun istemediği alan.
	tek, err := r.FindByID(ctx, kullanici, not, id)
	if err != nil {
		t.Fatalf("tek bölüm okunamadı: %v", err)
	}
	if domain.PlainText(tek.Body) == "" {
		t.Fatal("gövdeli okuma da boş döndü")
	}
}

func TestListByNoteIsOrdered(t *testing.T) {
	r, _, not := sectionStore(t)

	addSection(t, r, not, "Giriş")
	addSection(t, r, not, "Aggregate")
	addSection(t, r, not, "Kaynaklar")

	rows, err := r.ListByNote(context.Background(), kullanici, not)
	if err != nil {
		t.Fatalf("liste okunamadı: %v", err)
	}

	want := []string{"Giriş", "Aggregate", "Kaynaklar"}
	if got := sectionTitles(rows); !esitMi(got, want) {
		t.Fatalf("sıra %v, beklenen %v", got, want)
	}
	for i, b := range rows {
		if b.Order != i {
			t.Fatalf("%q sırası %d, beklenen %d", b.Title, b.Order, i)
		}
	}
}

func TestListByNoteOfSectionlessNoteIsEmptyNotNil(t *testing.T) {
	r, _, not := sectionStore(t)

	rows, err := r.ListByNote(context.Background(), kullanici, not)
	if err != nil {
		t.Fatalf("bölümsüz not hata döndürdü: %v", err)
	}
	if rows == nil {
		t.Fatal("nil döndü, boş dilim beklenirdi")
	}
	if len(rows) != 0 {
		t.Fatalf("%d bölüm döndü", len(rows))
	}
}

// --- Görev 3.4: okuma, ekleme, güncelleme + sahiplik ---

func TestSectionRoundTrip(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	id := addSection(t, r, not, "  Giriş  ")

	got, err := r.FindByID(ctx, kullanici, not, id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.ID != id {
		t.Errorf("kimlik %q", got.ID)
	}
	if got.UserID != kullanici {
		t.Errorf("kullanıcı %q", got.UserID)
	}
	if got.NoteID != not {
		t.Errorf("not %q", got.NoteID)
	}
	if got.Order != 0 {
		t.Errorf("ilk bölümün sırası %d, 0 beklenirdi", got.Order)
	}
	// Depo adı KIRPMIYOR; kırpma domain'in işi ve handler'da yapılıyor.
	if got.Title != "  Giriş  " {
		t.Errorf("ad %q", got.Title)
	}
}

func TestCreateAppendsToTheEnd(t *testing.T) {
	r, _, not := sectionStore(t)

	addSection(t, r, not, "bir")
	ikinci := addSection(t, r, not, "iki")

	got, err := r.FindByID(context.Background(), kullanici, not, ikinci)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.Order != 1 {
		t.Fatalf("ikinci bölümün sırası %d, 1 beklenirdi", got.Order)
	}
}

func TestCreateOnOtherAccountsNoteIsRejected(t *testing.T) {
	r, _, not := sectionStore(t)

	// Not kimliği DOĞRU, kullanıcı başka. Yalnız `_id` ile sorgulansaydı
	// başka hesabın notuna bölüm eklenebilirdi (ADR-0012).
	_, err := r.Create(context.Background(), digeri, not,
		domain.Section{Title: "sızma", Body: domain.EmptyDocument()})
	if err == nil {
		t.Fatal("başka hesabın notuna bölüm eklendi")
	}
	if k := codeOf(t, err); k != "note.not_found" {
		t.Fatalf("kod %q, note.not_found beklenirdi", k)
	}
}

func TestCreateOnMissingNoteIsRejectedTheSameWay(t *testing.T) {
	r, _, _ := sectionStore(t)

	// Var olmayan not ile BAŞKA HESABIN notu aynı cevabı veriyor:
	// ayırt edilirse kaydın varlığı sızar (ADR-0012).
	yok := bson.NewObjectID().Hex()
	_, err := r.Create(context.Background(), kullanici, yok,
		domain.Section{Title: "a", Body: domain.EmptyDocument()})
	if err == nil {
		t.Fatal("var olmayan nota bölüm eklendi")
	}
	if k := codeOf(t, err); k != "note.not_found" {
		t.Fatalf("kod %q, note.not_found beklenirdi", k)
	}
}

func TestFindByIDRequiresTheRightNote(t *testing.T) {
	r, notes, not := sectionStore(t)
	ctx := context.Background()

	id := addSection(t, r, not, "Giriş")

	// İKİNCİ bir not: bölüm kimliği doğru ama notu yanlış.
	// `depo(t)` KULLANILMIYOR: o koleksiyonlari DUSURUYOR ve testin
	// ortasinda cagrilsa az once yazilan bolumleri silerdi.
	topics := infrastructure.NewTopicRepository(paylasilanDB)
	baslik2 := ekle(t, topics, kullanici, "", "Başka")
	not2 := notEkle(t, notes, kullanici, baslik2, "Deneme 2",
		domain.StatusToRead)

	if _, err := r.FindByID(ctx, kullanici, not2, id); err == nil {
		t.Fatal("başka notun bölümü o notun sayfası gibi açıldı")
	} else if k := codeOf(t, err); k != "section.not_found" {
		t.Fatalf("kod %q", k)
	}

	if _, err := r.FindByID(ctx, digeri, not, id); err == nil {
		t.Fatal("başka hesap bölümü okudu")
	}
}

func TestMalformedSectionIDIsNotFound(t *testing.T) {
	r, _, not := sectionStore(t)

	// Biçimi bozuk kimlik "bulunamadı" sayılıyor: istemciye kimliğin
	// nasıl göründüğü hakkında bilgi verilmiyor.
	_, err := r.FindByID(context.Background(), kullanici, not, "bozuk")
	if err == nil {
		t.Fatal("bozuk kimlik kabul edildi")
	}
	if k := codeOf(t, err); k != "section.not_found" {
		t.Fatalf("kod %q", k)
	}
}

func TestUpdateTitleDoesNotTouchBodyOrOrder(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	addSection(t, r, not, "bir")
	id := addSection(t, r, not, "iki")
	body := domain.DocumentFromText("duran metin")
	if err := r.UpdateBody(ctx, kullanici, not, id, body, nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	if err := r.UpdateTitle(ctx, kullanici, not, id, "yeni ad"); err != nil {
		t.Fatalf("ad değiştirilemedi: %v", err)
	}

	got, err := r.FindByID(ctx, kullanici, not, id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.Title != "yeni ad" {
		t.Errorf("ad %q", got.Title)
	}
	if got.Order != 1 {
		t.Errorf("sıra değişti: %d", got.Order)
	}
	if domain.PlainText(got.Body) == "" {
		t.Error("gövde kayboldu")
	}
}

func TestUpdateTitleByOtherAccountIsRejected(t *testing.T) {
	r, _, not := sectionStore(t)

	id := addSection(t, r, not, "Giriş")

	err := r.UpdateTitle(context.Background(), digeri, not, id, "sızma")
	if err == nil {
		t.Fatal("başka hesap adı değiştirdi")
	}
	if k := codeOf(t, err); k != "section.not_found" {
		t.Fatalf("kod %q", k)
	}
}

func TestUpdateBodyRemovesOrphanAnnotations(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	id := addSection(t, r, not, "Giriş")

	// Açıklamayı ELLE yazıyoruz: açıklama metotları grup 4'te geliyor.
	// Burada sınanan şey gövde yazmanın `$pull` kısmı.
	oid, _ := bson.ObjectIDFromHex(id)
	_, err := paylasilanDB.Collection("sections").UpdateOne(ctx,
		bson.M{"_id": oid},
		bson.M{"$set": bson.M{"annotations": []domain.Annotation{
			{ID: "aaaaaaaaaaaaaaaaaaaaaaaa", SelectedText: "kalan"},
			{ID: "bbbbbbbbbbbbbbbbbbbbbbbb", SelectedText: "giden"},
		}}})
	if err != nil {
		t.Fatalf("açıklamalar yazılamadı: %v", err)
	}

	err = r.UpdateBody(ctx, kullanici, not, id,
		domain.DocumentFromText("yeni gövde"),
		[]string{"bbbbbbbbbbbbbbbbbbbbbbbb"})
	if err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	got, err := r.FindByID(ctx, kullanici, not, id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if len(got.Annotations) != 1 {
		t.Fatalf("%d açıklama kaldı, 1 beklenirdi", len(got.Annotations))
	}
	if got.Annotations[0].ID != "aaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Fatalf("yanlış açıklama kaldı: %q", got.Annotations[0].ID)
	}
}

func TestCountByNoteCountsOnlyThatNote(t *testing.T) {
	r, notes, not := sectionStore(t)
	ctx := context.Background()

	addSection(t, r, not, "bir")
	addSection(t, r, not, "iki")

	// `depo(t)` KULLANILMIYOR: o koleksiyonlari DUSURUYOR ve testin
	// ortasinda cagrilsa az once yazilan bolumleri silerdi.
	topics := infrastructure.NewTopicRepository(paylasilanDB)
	baslik2 := ekle(t, topics, kullanici, "", "Başka")
	not2 := notEkle(t, notes, kullanici, baslik2, "Deneme 2",
		domain.StatusToRead)
	addSection(t, r, not2, "yalnız")

	n, err := r.CountByNote(ctx, kullanici, not)
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if n != 2 {
		t.Fatalf("%d sayıldı, 2 beklenirdi", n)
	}
}

// --- Görev 3.5: sıra değiştirme ---

func TestReorderMovesSectionUp(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	addSection(t, r, not, "bir")
	addSection(t, r, not, "iki")
	ucuncu := addSection(t, r, not, "uc")

	if err := r.Reorder(ctx, kullanici, not, ucuncu, 0); err != nil {
		t.Fatalf("taşınamadı: %v", err)
	}

	rows, err := r.ListByNote(ctx, kullanici, not)
	if err != nil {
		t.Fatalf("liste okunamadı: %v", err)
	}

	want := []string{"uc", "bir", "iki"}
	if got := sectionTitles(rows); !esitMi(got, want) {
		t.Fatalf("sıra %v, beklenen %v", got, want)
	}
	// Sıralar BOŞLUKSUZ: 0,1,2.
	for i, b := range rows {
		if b.Order != i {
			t.Fatalf("%q sırası %d, beklenen %d", b.Title, b.Order, i)
		}
	}
}

func TestReorderMovesSectionDown(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	first := addSection(t, r, not, "bir")
	addSection(t, r, not, "iki")
	addSection(t, r, not, "uc")

	if err := r.Reorder(ctx, kullanici, not, first, 2); err != nil {
		t.Fatalf("taşınamadı: %v", err)
	}

	rows, _ := r.ListByNote(ctx, kullanici, not)
	want := []string{"iki", "uc", "bir"}
	if got := sectionTitles(rows); !esitMi(got, want) {
		t.Fatalf("sıra %v, beklenen %v", got, want)
	}
	for i, b := range rows {
		if b.Order != i {
			t.Fatalf("%q sırası %d, beklenen %d", b.Title, b.Order, i)
		}
	}
}

func TestReorderToSamePositionChangesNothing(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	addSection(t, r, not, "bir")
	ikinci := addSection(t, r, not, "iki")

	if err := r.Reorder(ctx, kullanici, not, ikinci, 1); err != nil {
		t.Fatalf("hata döndü: %v", err)
	}

	rows, _ := r.ListByNote(ctx, kullanici, not)
	want := []string{"bir", "iki"}
	if got := sectionTitles(rows); !esitMi(got, want) {
		t.Fatalf("sıra %v, beklenen %v", got, want)
	}
}

func TestReorderDoesNotTouchBody(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	addSection(t, r, not, "bir")
	id := addSection(t, r, not, "iki")
	if err := r.UpdateBody(ctx, kullanici, not, id,
		domain.DocumentFromText("duran metin"), nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	if err := r.Reorder(ctx, kullanici, not, id, 0); err != nil {
		t.Fatalf("taşınamadı: %v", err)
	}

	got, _ := r.FindByID(ctx, kullanici, not, id)
	if domain.PlainText(got.Body) == "" {
		t.Fatal("taşıma gövdeyi sildi")
	}
}

func TestReorderOutOfRangeIsRejected(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	id := addSection(t, r, not, "bir")
	addSection(t, r, not, "iki")

	for _, hedef := range []int{-1, 2, 99} {
		err := r.Reorder(ctx, kullanici, not, id, hedef)
		if err == nil {
			t.Fatalf("%d hedefi kabul edildi", hedef)
		}
		if k := codeOf(t, err); k != "section.order_invalid" {
			t.Fatalf("%d için kod %q", hedef, k)
		}
	}
}

func TestReorderDoesNotTouchOtherNotes(t *testing.T) {
	r, notes, not := sectionStore(t)
	ctx := context.Background()

	addSection(t, r, not, "bir")
	ikinci := addSection(t, r, not, "iki")

	// `depo(t)` KULLANILMIYOR: o koleksiyonlari DUSURUYOR ve testin
	// ortasinda cagrilsa az once yazilan bolumleri silerdi.
	topics := infrastructure.NewTopicRepository(paylasilanDB)
	baslik2 := ekle(t, topics, kullanici, "", "Başka")
	not2 := notEkle(t, notes, kullanici, baslik2, "Deneme 2",
		domain.StatusToRead)
	addSection(t, r, not2, "oteki-bir")
	addSection(t, r, not2, "oteki-iki")

	if err := r.Reorder(ctx, kullanici, not, ikinci, 0); err != nil {
		t.Fatalf("taşınamadı: %v", err)
	}

	// Kaydırma filtresi `noteId` taşımasaydı diğer notun sıraları da
	// kayardı.
	oteki, _ := r.ListByNote(ctx, kullanici, not2)
	want := []string{"oteki-bir", "oteki-iki"}
	if got := sectionTitles(oteki); !esitMi(got, want) {
		t.Fatalf("diğer notun sırası bozuldu: %v", got)
	}
}

func TestReorderByOtherAccountIsRejected(t *testing.T) {
	r, _, not := sectionStore(t)

	id := addSection(t, r, not, "bir")
	addSection(t, r, not, "iki")

	if err := r.Reorder(context.Background(), digeri, not, id, 1); err == nil {
		t.Fatal("başka hesap sırayı değiştirdi")
	}
}

// --- Görev 3.6: silme ve sıraların kapanması ---

func TestDeleteClosesTheOrderGap(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	addSection(t, r, not, "bir")
	ikinci := addSection(t, r, not, "iki")
	addSection(t, r, not, "uc")

	if err := r.Delete(ctx, kullanici, not, ikinci); err != nil {
		t.Fatalf("silinemedi: %v", err)
	}

	rows, _ := r.ListByNote(ctx, kullanici, not)
	want := []string{"bir", "uc"}
	if got := sectionTitles(rows); !esitMi(got, want) {
		t.Fatalf("liste %v, beklenen %v", got, want)
	}
	// BOŞLUK KALMIYOR: 0,2 değil 0,1.
	for i, b := range rows {
		if b.Order != i {
			t.Fatalf("%q sırası %d, beklenen %d", b.Title, b.Order, i)
		}
	}
}

func TestDeleteWorksWhenSectionIsNotEmpty(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	id := addSection(t, r, not, "dolu")
	if err := r.UpdateBody(ctx, kullanici, not, id,
		domain.DocumentFromText("içinde metin var"), nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}

	// Konu başlığının "yalnız içi boşken silinir" kuralı bölüme
	// TAŞINMIYOR (10 design → karar 6).
	if err := r.Delete(ctx, kullanici, not, id); err != nil {
		t.Fatalf("dolu bölüm silinemedi: %v", err)
	}
	if _, err := r.FindByID(ctx, kullanici, not, id); err == nil {
		t.Fatal("silinen bölüm okunabildi")
	}
}

func TestDeleteByOtherAccountIsRejected(t *testing.T) {
	r, _, not := sectionStore(t)

	id := addSection(t, r, not, "bir")

	if err := r.Delete(context.Background(), digeri, not, id); err == nil {
		t.Fatal("başka hesap bölümü sildi")
	}
	if _, err := r.FindByID(
		context.Background(), kullanici, not, id); err != nil {
		t.Fatalf("bölüm yanlışlıkla silindi: %v", err)
	}
}

// --- Görev 3.7: not silme sırası ---

func TestDeleteByNoteRemovesEverySection(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	addSection(t, r, not, "bir")
	addSection(t, r, not, "iki")

	if err := r.DeleteByNote(ctx, kullanici, not); err != nil {
		t.Fatalf("bölümler silinemedi: %v", err)
	}

	n, err := r.CountByNote(ctx, kullanici, not)
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if n != 0 {
		t.Fatalf("%d bölüm kaldı", n)
	}
}

func TestDeleteByNoteOfSectionlessNoteIsNotAnError(t *testing.T) {
	r, _, not := sectionStore(t)

	if err := r.DeleteByNote(context.Background(), kullanici, not); err != nil {
		t.Fatalf("bölümsüz notta hata döndü: %v", err)
	}
}

func TestDeleteByNoteDoesNotTouchOtherAccounts(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	addSection(t, r, not, "bir")

	// Başka hesap aynı not kimliğiyle silmeyi deniyor: filtre `userId`
	// taşıdığı için hiçbir şey silinmiyor.
	if err := r.DeleteByNote(ctx, digeri, not); err != nil {
		t.Fatalf("hata döndü: %v", err)
	}

	n, _ := r.CountByNote(ctx, kullanici, not)
	if n != 1 {
		t.Fatalf("başka hesabın çağrısı %d bölüm sildi", 1-n)
	}
}

func TestOrphanSectionsAreInvisibleWhenCleanupFails(t *testing.T) {
	// SIRA: önce not, sonra bölümler (10 design → karar 3).
	//
	// Bu test YARIDA KALMIŞ bir silmeyi taklit ediyor: not gitti,
	// bölüm temizliği koşmadı. Sınanan şey yetim bölümün GÖRÜNMEZ
	// olduğu — ters sıra yazılsaydı kullanıcı notu açar ve
	// bölümlerini kaybolmuş bulurdu.
	//
	// DİKKAT: bu test üretim yolunu ÇAĞIRMIYOR, bilerek. Gerçek
	// silme yolunun bölümleri de götürdüğünü
	// `TestDeleteNoteHandlerAlsoDeletesSections` (command paketi)
	// sınıyor. O test YOKKEN bu test tek başına yanıltıcıydı: ilk
	// yazımda `DeleteByNote` üretim yoluna hiç bağlanmamıştı ve bu
	// test yeşil kalıyordu — hata tarayıcıda uçtan uca kontrolde
	// çıktı.
	r, notes, not := sectionStore(t)
	ctx := context.Background()

	addSection(t, r, not, "bir")
	addSection(t, r, not, "iki")

	// Notu siliyoruz, bölümleri BİLEREK silmiyoruz — yarıda kalmış
	// silmenin taklidi.
	if err := notes.Delete(ctx, kullanici, not); err != nil {
		t.Fatalf("not silinemedi: %v", err)
	}

	// Not gitti: kullanıcı onu açamıyor.
	if _, err := notes.FindByID(ctx, kullanici, not); err == nil {
		t.Fatal("not silinmedi")
	}

	// Bölümler yetim kaldı ama GÖRÜNMÜYOR: onları sormanın tek yolu
	// ölü notun kimliği, ki kullanıcının elinde yok.
	n, err := r.CountByNote(ctx, kullanici, not)
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if n != 2 {
		t.Fatalf("%d yetim bölüm, 2 beklenirdi", n)
	}

	// Yetim bölüme bölüm ekleme de REDDEDİLİYOR: not yok.
	if _, err := r.Create(ctx, kullanici, not,
		domain.Section{Title: "a", Body: domain.EmptyDocument()}); err == nil {
		t.Fatal("ölü nota bölüm eklendi")
	}
}

var _ application.SectionRepository = (*infrastructure.SectionRepository)(nil)

// --- Görev 4.6: bölümün açıklamaları (gerçek MongoDB) ---
//
// Bu testler el yazımı `arrayFilters` ve konumsal işleçleri sınıyor —
// sahte bir depoda sınanamaz, çünkü orada o ifadeler hiç koşmuyor.

func TestSectionAnnotationRoundTripInMongo(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Giriş")

	aid, err := r.AddAnnotation(ctx, kullanici, not, section, "Aggregate")
	if err != nil {
		t.Fatalf("açıklama eklenemedi: %v", err)
	}
	if !domain.ValidAnnotationID(aid) {
		t.Fatalf("kimlik biçimi bozuk: %q", aid)
	}

	got, err := r.FindByID(ctx, kullanici, not, section)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if len(got.Annotations) != 1 {
		t.Fatalf("%d açıklama var", len(got.Annotations))
	}
	if got.Annotations[0].SelectedText != "Aggregate" {
		t.Fatalf("işaretli metin %q", got.Annotations[0].SelectedText)
	}
}

func TestSectionAnnotationOfForeignAccountIsRejectedInMongo(t *testing.T) {
	r, _, not := sectionStore(t)
	section := addSection(t, r, not, "Giriş")

	_, err := r.AddAnnotation(
		context.Background(), digeri, not, section, "sızma")
	if err == nil {
		t.Fatal("başka hesap bölüme açıklama ekledi")
	}
	if k := codeOf(t, err); k != "section.not_found" {
		t.Fatalf("kod %q", k)
	}
}

func TestSectionTurnsUseArrayFiltersCorrectly(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Giriş")

	// İKİ açıklama: `arrayFilters` yanlış yazılmışsa halka yanlış
	// açıklamaya düşer ve bu test onu yakalar.
	birinci, err := r.AddAnnotation(ctx, kullanici, not, section, "bir")
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}
	ikinci, err := r.AddAnnotation(ctx, kullanici, not, section, "iki")
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}

	tid, err := r.AddTurn(ctx, kullanici, not, section, ikinci,
		domain.DocumentFromText("ikinciye ait"))
	if err != nil {
		t.Fatalf("halka eklenemedi: %v", err)
	}

	got, _ := r.FindByID(ctx, kullanici, not, section)
	for _, a := range got.Annotations {
		switch a.ID {
		case birinci:
			if len(a.Turns) != 0 {
				t.Fatal("halka YANLIŞ açıklamaya düştü")
			}
		case ikinci:
			if len(a.Turns) != 1 {
				t.Fatalf("doğru açıklamada %d halka var", len(a.Turns))
			}
			if a.Turns[0].ID != tid {
				t.Fatalf("halka kimliği %q", a.Turns[0].ID)
			}
		}
	}

	// Güncelleme de iki filtreyi birden kullanıyor (açıklama + halka).
	if err := r.UpdateTurn(ctx, kullanici, not, section, ikinci, tid,
		domain.DocumentFromText("yeni içerik")); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}
	got, _ = r.FindByID(ctx, kullanici, not, section)
	for _, a := range got.Annotations {
		if a.ID == ikinci && domain.PlainText(a.Turns[0].Payload) == "" {
			t.Fatal("içerik boşaldı")
		}
	}

	// Silme: son halkası giden açıklama DURUYOR.
	if err := r.DeleteTurn(
		ctx, kullanici, not, section, ikinci, tid); err != nil {
		t.Fatalf("silinemedi: %v", err)
	}
	got, _ = r.FindByID(ctx, kullanici, not, section)
	if len(got.Annotations) != 2 {
		t.Fatalf("açıklama silindi: %d kaldı", len(got.Annotations))
	}
}

func TestSectionTagsUseArrayFiltersCorrectly(t *testing.T) {
	r, _, not := sectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Giriş")
	birinci, _ := r.AddAnnotation(ctx, kullanici, not, section, "bir")
	ikinci, _ := r.AddAnnotation(ctx, kullanici, not, section, "iki")

	if err := r.AddTag(
		ctx, kullanici, not, section, ikinci, "Aggregate"); err != nil {
		t.Fatalf("etiket takılamadı: %v", err)
	}

	got, _ := r.FindByID(ctx, kullanici, not, section)
	for _, a := range got.Annotations {
		if a.ID == birinci && len(a.Tags) != 0 {
			t.Fatal("etiket YANLIŞ açıklamaya düştü")
		}
		if a.ID == ikinci && len(a.Tags) != 1 {
			t.Fatalf("doğru açıklamada %d etiket var", len(a.Tags))
		}
	}

	// Aynı etiket ikinci kez: SESSİZCE çıkılıyor, hata yok.
	if err := r.AddTag(
		ctx, kullanici, not, section, ikinci, "Aggregate"); err != nil {
		t.Fatalf("ikinci takma hata verdi: %v", err)
	}
	got, _ = r.FindByID(ctx, kullanici, not, section)
	for _, a := range got.Annotations {
		if a.ID == ikinci && len(a.Tags) != 1 {
			t.Fatalf("aynı etiket %d kez durdu", len(a.Tags))
		}
	}

	if err := r.RemoveTag(
		ctx, kullanici, not, section, ikinci, "Aggregate"); err != nil {
		t.Fatalf("etiket çıkarılamadı: %v", err)
	}
	// Takılı olmayanı çıkarmak HATA DEĞİL.
	if err := r.RemoveTag(
		ctx, kullanici, not, section, ikinci, "hic-yok"); err != nil {
		t.Fatalf("takılı olmayan etiket hata verdi: %v", err)
	}
}

func TestSectionAnnotationsDoNotLeakIntoTheNote(t *testing.T) {
	r, notes, not := sectionStore(t)
	ctx := context.Background()

	section := addSection(t, r, not, "Giriş")
	if _, err := r.AddAnnotation(
		ctx, kullanici, not, section, "bölümdeki"); err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}

	// AÇIKLAMA, GÖVDESİNİN BULUNDUĞU KAYITTA yaşıyor (10 design →
	// karar 2). Bölümün açıklaması notun kaydına GİRMEMELİ.
	n, err := notes.FindByID(ctx, kullanici, not)
	if err != nil {
		t.Fatalf("not okunamadı: %v", err)
	}
	if len(n.Annotations) != 0 {
		t.Fatalf("bölümün açıklaması notun kaydına sızdı: %d",
			len(n.Annotations))
	}
}

// --- Görev 12.4: GÖÇ YOK ---

func TestExistingNotesAreUntouchedBySections(t *testing.T) {
	// ADR-0036 ve 10 design → Migration Plan: göç YOK. Var olan notlar
	// bölümsüz notlardır ve bölümsüz bir not tek sayfalı bir nottur.
	//
	// Bu testin sınadığı şey: bölüm özelliği eklendikten sonra var
	// olan bir notu açıp düzenlemek gövdesini ve açıklamalarını
	// DEĞİŞTİRMİYOR.
	r, notes, not := sectionStore(t)
	ctx := context.Background()

	// "Eski" bir not kuruyoruz: gövdesi ve açıklaması var, bölümü yok.
	body := domain.DocumentFromText("eskiden yazılmış metin")
	if err := notes.UpdateBody(ctx, kullanici, not, body, nil); err != nil {
		t.Fatalf("gövde yazılamadı: %v", err)
	}
	aid, err := notes.AddAnnotation(ctx, kullanici, not, "eski açıklama")
	if err != nil {
		t.Fatalf("açıklama eklenemedi: %v", err)
	}

	once, err := notes.FindByID(ctx, kullanici, not)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}

	// Bölüm listesi BOŞ ve bu bir hata değil.
	rows, err := r.ListByNote(ctx, kullanici, not)
	if err != nil {
		t.Fatalf("liste okunamadı: %v", err)
	}
	if len(rows) != 0 {
		t.Fatalf("bölümsüz nota %d bölüm uydurulmuş", len(rows))
	}

	// Nota dokunuyoruz: gövdesini yeniden yazıyoruz.
	if err := notes.UpdateBody(ctx, kullanici, not, body, nil); err != nil {
		t.Fatalf("gövde yeniden yazılamadı: %v", err)
	}

	sonra, err := notes.FindByID(ctx, kullanici, not)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}

	if domain.PlainText(sonra.Body) != domain.PlainText(once.Body) {
		t.Fatalf("gövde değişti: %q -> %q",
			domain.PlainText(once.Body), domain.PlainText(sonra.Body))
	}
	if len(sonra.Annotations) != 1 || sonra.Annotations[0].ID != aid {
		t.Fatalf("açıklamalar bozuldu: %+v", sonra.Annotations)
	}
	if sonra.Annotations[0].SelectedText != "eski açıklama" {
		t.Fatalf("işaretli metin değişti: %q",
			sonra.Annotations[0].SelectedText)
	}
}

func TestSectionlessNoteIsASinglePageNote(t *testing.T) {
	// ADR-0036 madde 2: notun kendisi birinci sayfa. Bölümsüz not
	// EKSİK bir not değil, tek sayfalı bir not.
	r, _, not := sectionStore(t)
	ctx := context.Background()

	rows, err := r.ListByNote(ctx, kullanici, not)
	if err != nil {
		t.Fatalf("hata döndü: %v", err)
	}
	if rows == nil {
		t.Fatal("nil döndü; istemci üzerinde döngü kuramaz")
	}

	n, err := r.CountByNote(ctx, kullanici, not)
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if n != 0 {
		t.Fatalf("%d bölüm sayıldı", n)
	}
}
