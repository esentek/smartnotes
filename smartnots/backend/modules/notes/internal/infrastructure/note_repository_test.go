// ROL:     DRIVEN ADAPTER
//          Not deposunun GERÇEK MongoDB'ye karşı testleri: sıralama,
//          sahiplik filtresi, sayı gruplaması ve index'ler (ADR-0019).
// KALIP:   -

package infrastructure_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
	"smartnots/modules/notes/internal/infrastructure"
	"smartnots/pkg/mongodb"
)

// notDepo, temiz bir not deposu döner ve not index'lerini kurar.
func notDepo(t *testing.T) (
	*infrastructure.NoteRepository, *infrastructure.TopicRepository,
) {
	t.Helper()

	topics, _ := depo(t)

	if _, err := mongodb.EnsureIndexes(context.Background(), paylasilanDB,
		[]mongodb.IndexSet{infrastructure.NoteIndexes()}); err != nil {
		t.Fatalf("not index'leri kurulamadı: %v", err)
	}
	return infrastructure.NewNoteRepository(paylasilanDB), topics
}

// notKoleksiyonu, ham kayda bakmak için koleksiyonun kendisi.
//
// Depo artık dize yazmıyor; eski biçimi sınamanın tek yolu kaydı elle o
// hâle getirmek.
func notKoleksiyonu(t *testing.T) *mongo.Collection {
	t.Helper()
	return paylasilanDB.Collection("notes")
}

// notEkle, teste not yazar ve kimliğini döner.
func notEkle(
	t *testing.T,
	r *infrastructure.NoteRepository,
	userID, topicID, title string,
	status domain.ReadingStatus,
) string {
	t.Helper()

	id, err := r.Create(context.Background(), domain.Note{
		UserID: userID, TopicID: topicID, Title: title, Status: status,
	})
	if err != nil {
		t.Fatalf("%q yazılamadı: %v", title, err)
	}
	return id
}

func TestNoteRoundTrip(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u1", "", "Yazılım")

	id, err := notes.Create(ctx, domain.Note{
		UserID:  "u1",
		TopicID: baslik,
		Title:   "Aggregate nedir",
		Sources: []domain.Source{{URL: "https://example.com/a"}},
		Body:    domain.DocumentFromText("gövde"),
		Status:  domain.StatusToRead,
	})
	if err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	got, err := notes.FindByID(ctx, "u1", id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.Title != "Aggregate nedir" || len(got.Sources) != 1 ||
		got.Sources[0].URL != "https://example.com/a" {
		t.Errorf("alanlar bozuldu: %+v", got)
	}
	if strings.TrimSpace(domain.PlainText(got.Body)) != "gövde" ||
		got.Status != domain.StatusToRead {
		t.Errorf("alanlar bozuldu: %+v", got)
	}
}

func TestSameTitleTwiceIsAllowedInTheDatabase(t *testing.T) {
	// Konu başlığında tekil index var, notta YOK. Yanlışlıkla eklenseydi
	// ikinci yazma burada patlardı.
	notes, topics := notDepo(t)
	baslik := ekle(t, topics, "u1", "", "Yazılım")

	notEkle(t, notes, "u1", baslik, "Aynı ad", domain.StatusToRead)
	notEkle(t, notes, "u1", baslik, "Aynı ad", domain.StatusToRead)
}

func TestListIsSortedByMostRecentlyUpdated(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u1", "", "Yazılım")

	ilk := notEkle(t, notes, "u1", baslik, "İlk", domain.StatusToRead)
	notEkle(t, notes, "u1", baslik, "İkinci", domain.StatusToRead)

	// İlk nota dokunuluyor; updatedAt tazeleniyor ve başa gelmeli.
	yeni := domain.DocumentFromText("yeni gövde")
	if err := notes.UpdateBody(ctx, "u1", ilk, yeni, nil); err != nil {
		t.Fatalf("güncellenemedi: %v", err)
	}

	rows, err := notes.ListByTopicAndStatus(ctx, "u1", baslik, domain.StatusToRead)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if len(rows) != 2 || rows[0].Title != "İlk" {
		t.Fatalf("sıra yanlış: %v", notAdlari(rows))
	}
}

func TestReadingDoesNotTouchUpdatedAt(t *testing.T) {
	// Okuma sırayı bozsaydı kullanıcı baktığı notu bir daha bulamazdı.
	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u1", "", "Yazılım")

	ilk := notEkle(t, notes, "u1", baslik, "İlk", domain.StatusToRead)
	notEkle(t, notes, "u1", baslik, "İkinci", domain.StatusToRead)

	if _, err := notes.FindByID(ctx, "u1", ilk); err != nil {
		t.Fatalf("okunamadı: %v", err)
	}

	rows, err := notes.ListByTopicAndStatus(ctx, "u1", baslik, domain.StatusToRead)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if rows[0].Title != "İkinci" {
		t.Fatalf("okuma sırayı bozdu: %v", notAdlari(rows))
	}
}

func TestListFiltersByStatusAndTopic(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	ust := ekle(t, topics, "u1", "", "Yazılım")
	alt := ekle(t, topics, "u1", ust, "Mimari", ust)

	notEkle(t, notes, "u1", ust, "Üst-okunacak", domain.StatusToRead)
	notEkle(t, notes, "u1", ust, "Üst-okunmuş", domain.StatusRead)
	notEkle(t, notes, "u1", alt, "Alt-okunacak", domain.StatusToRead)

	rows, err := notes.ListByTopicAndStatus(ctx, "u1", ust, domain.StatusToRead)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if len(rows) != 1 || rows[0].Title != "Üst-okunacak" {
		t.Fatalf("süzgeç yanlış: %v", notAdlari(rows))
	}
}

func TestNotesAreIsolatedPerAccount(t *testing.T) {
	// ADR-0012'nin en sık ihlal edilen yeri: filtrenin yalnız `_id`
	// taşıması. Taşısaydı bu test başkasının notunu okurdu.
	notes, topics := notDepo(t)
	ctx := context.Background()
	baskasininBasligi := ekle(t, topics, "u2", "", "Spor")
	baskasininNotu := notEkle(
		t, notes, "u2", baskasininBasligi, "Gizli", domain.StatusToRead,
	)

	if _, err := notes.FindByID(ctx, "u1", baskasininNotu); err == nil {
		t.Fatal("başka hesabın notu okundu")
	}
	if err := notes.UpdateTitle(ctx, "u1", baskasininNotu, "x"); err == nil {
		t.Fatal("başka hesabın notu değiştirildi")
	}
	if err := notes.Delete(ctx, "u1", baskasininNotu); err == nil {
		t.Fatal("başka hesabın notu silindi")
	}

	rows, err := notes.ListByTopicAndStatus(
		ctx, "u1", baskasininBasligi, domain.StatusToRead)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if len(rows) != 0 {
		t.Fatalf("başka hesabın notu listeye sızdı: %v", notAdlari(rows))
	}
}

func TestMoveKeepsStatusInTheDatabase(t *testing.T) {
	// Depo metodu YALNIZ topicId'ye dokunuyor. `status` alanı da
	// güncellenseydi bu test kırılırdı.
	notes, topics := notDepo(t)
	ctx := context.Background()
	kaynak := ekle(t, topics, "u1", "", "Yazılım")
	hedef := ekle(t, topics, "u1", "", "Spor")
	id := notEkle(t, notes, "u1", kaynak, "Not", domain.StatusToReread)

	if err := notes.UpdateTopic(ctx, "u1", id, hedef); err != nil {
		t.Fatalf("taşınamadı: %v", err)
	}

	got, err := notes.FindByID(ctx, "u1", id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.TopicID != hedef {
		t.Errorf("başlık %q, beklenen %q", got.TopicID, hedef)
	}
	if got.Status != domain.StatusToReread {
		t.Errorf("taşıma statüyü değiştirdi: %q", got.Status)
	}
}

func TestCountsAreGroupedInOneQuery(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	a := ekle(t, topics, "u1", "", "Yazılım")
	b := ekle(t, topics, "u1", "", "Spor")

	notEkle(t, notes, "u1", a, "1", domain.StatusToRead)
	notEkle(t, notes, "u1", a, "2", domain.StatusToRead)
	notEkle(t, notes, "u1", a, "3", domain.StatusRead)
	notEkle(t, notes, "u1", b, "4", domain.StatusToRead)
	notEkle(t, notes, "u2", b, "başkasının", domain.StatusToRead)

	rows, err := notes.CountByUser(ctx, "u1")
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}

	bulunan := map[string]int{}
	for _, c := range rows {
		bulunan[c.TopicID+"/"+string(c.Status)] = c.Count
	}

	if bulunan[a+"/to-read"] != 2 {
		t.Errorf("a/to-read: %v", bulunan)
	}
	if bulunan[a+"/read"] != 1 {
		t.Errorf("a/read: %v", bulunan)
	}
	if bulunan[b+"/to-read"] != 1 {
		t.Errorf("b/to-read: %v — başka hesabın notu sayıldı mı?", bulunan)
	}
}

func TestCountsOfEmptyNotebookAreEmpty(t *testing.T) {
	notes, _ := notDepo(t)

	rows, err := notes.CountByUser(context.Background(), "u1")
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if len(rows) != 0 {
		t.Fatalf("boş defterde sayı var: %+v", rows)
	}
}

func TestMalformedNoteIDIsNotFound(t *testing.T) {
	// Biçimi bozuk kimlik "bulunamadı" sayılıyor: istemciye kimliğin
	// nasıl göründüğü hakkında bilgi vermiyoruz.
	notes, _ := notDepo(t)
	ctx := context.Background()

	_, err := notes.FindByID(ctx, "u1", "bu-bir-objectid-degil")
	wantCode(t, err, "note.not_found")

	wantCode(t, notes.Delete(ctx, "u1", "bu-bir-objectid-degil"), "note.not_found")
}

func TestNoteIndexesAreCreated(t *testing.T) {
	notes, _ := notDepo(t)
	_ = notes

	cur, err := paylasilanDB.Collection(infrastructure.NotesCollection).
		Indexes().List(context.Background())
	if err != nil {
		t.Fatalf("index'ler okunamadı: %v", err)
	}
	defer func() { _ = cur.Close(context.Background()) }()

	var rows []bson.M
	if err := cur.All(context.Background(), &rows); err != nil {
		t.Fatalf("index'ler çözülemedi: %v", err)
	}

	bulunan := map[string]bool{}
	for _, row := range rows {
		if ad, ok := row["name"].(string); ok {
			bulunan[ad] = true
		}
	}

	for _, ad := range []string{"user_topic_status_updated", "user_topic"} {
		if !bulunan[ad] {
			t.Errorf("%q index'i kurulmadı: %v", ad, bulunan)
		}
	}
}

// --- konu başlığı silme kuralı GERÇEK notla ----------------------------

func TestTopicWithARealNoteCannotBeDeleted(t *testing.T) {
	// Kural bugüne kadar hep BOŞ bir koleksiyona bakıyordu. Bu test onu
	// ilk kez gerçek bir not kaydıyla sınıyor (design → karar 8,
	// 04 → görev 6).
	notes, topics := notDepo(t)
	ctx := context.Background()
	_, sayac := depoSayac(t)
	baslik := ekle(t, topics, "u1", "", "Yazılım")

	notEkle(t, notes, "u1", baslik, "Not", domain.StatusToRead)

	n, err := sayac.CountByTopic(ctx, "u1", baslik)
	if err != nil {
		t.Fatalf("sayılamadı: %v", err)
	}
	if n != 1 {
		t.Fatalf("sayaç gerçek notu görmedi: %d", n)
	}
}

// depoSayac, not sayacını döner. Koleksiyonu DÜŞÜRMÜYOR: çağıran zaten
// notDepo ile temiz bir ortam kurmuş oluyor.
func depoSayac(t *testing.T) (
	*infrastructure.TopicRepository, *infrastructure.NoteCounter,
) {
	t.Helper()

	return infrastructure.NewTopicRepository(paylasilanDB),
		infrastructure.NewNoteCounter(paylasilanDB)
}

func notAdlari(ns []domain.Note) []string {
	out := make([]string, 0, len(ns))
	for _, n := range ns {
		out = append(out, n.Title)
	}
	return out
}

var _ application.NoteRepository = (*infrastructure.NoteRepository)(nil)

func TestSourcesAreAddedAndRemoved(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u1", "", "Yazılım")
	id := notEkle(t, notes, "u1", baslik, "Not", domain.StatusToRead)

	bir, err := notes.AddSource(ctx, "u1", id,
		domain.Source{URL: "https://a.example/1", Label: "Birinci"})
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}
	if bir.ID == "" {
		t.Fatal("kimlik verilmedi")
	}

	iki, err := notes.AddSource(ctx, "u1", id,
		domain.Source{URL: "https://b.example/2"})
	if err != nil {
		t.Fatalf("ikincisi eklenemedi: %v", err)
	}
	if iki.ID == bir.ID {
		t.Error("iki kaynağa aynı kimlik verildi")
	}

	got, err := notes.FindByID(ctx, "u1", id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if len(got.Sources) != 2 {
		t.Fatalf("%d kaynak, beklenen 2", len(got.Sources))
	}

	if err := notes.RemoveSource(ctx, "u1", id, bir.ID); err != nil {
		t.Fatalf("silinemedi: %v", err)
	}

	got, err = notes.FindByID(ctx, "u1", id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if len(got.Sources) != 1 || got.Sources[0].ID != iki.ID {
		t.Errorf("yanlış kaynak silindi: %+v", got.Sources)
	}
}

func TestRemovingAnUnknownSourceIsRefused(t *testing.T) {
	// Olmayan kaynağın silinmesi SESSİZ GEÇMİYOR.
	//
	// Sessiz geçseydi istemci kaldırdığını sanır, sayfayı yenileyince
	// kaynağı yerinde bulurdu. Dahası her başarısız silme kaydı
	// gereksiz yere yazıp `updatedAt`'i ilerletirdi ve not listenin
	// başına zıplardı.
	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u1", "", "Yazılım")
	id := notEkle(t, notes, "u1", baslik, "Not", domain.StatusToRead)

	var_, err := notes.AddSource(ctx, "u1", id,
		domain.Source{URL: "https://a.example/1"})
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}

	err = notes.RemoveSource(ctx, "u1", id, "olmayan-kimlik")
	if !errors.Is(err, domain.ErrSourceNotFound) {
		t.Fatalf("hata %v, beklenen ErrSourceNotFound", err)
	}

	// Var olan kaynak YERİNDE.
	got, ferr := notes.FindByID(ctx, "u1", id)
	if ferr != nil {
		t.Fatalf("okunamadı: %v", ferr)
	}
	if len(got.Sources) != 1 || got.Sources[0].ID != var_.ID {
		t.Errorf("liste bozuldu: %+v", got.Sources)
	}
}

func TestLegacySourceURLBecomesTheFirstSource(t *testing.T) {
	// TEK ALANLI SÜRÜMDEN KALAN KAYITLAR VAR ve göç mekanizması yok.
	// Okuma yolu eski alanı listeye çeviriyor, yoksa o notların
	// kaynağı kullanıcı için kaybolmuş görünürdü
	// (07 design → karar 18).
	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u1", "", "Yazılım")
	id := notEkle(t, notes, "u1", baslik, "Not", domain.StatusToRead)

	// Eski biçim doğrudan koleksiyona yazılıyor.
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		t.Fatalf("kimlik çözülemedi: %v", err)
	}
	_, err = notKoleksiyonu(t).UpdateOne(ctx,
		bson.M{"_id": oid},
		bson.M{
			"$set":   bson.M{"sourceUrl": "https://eski.example/a"},
			"$unset": bson.M{"sources": ""},
		})
	if err != nil {
		t.Fatalf("eski biçim yazılamadı: %v", err)
	}

	got, err := notes.FindByID(ctx, "u1", id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if len(got.Sources) != 1 || got.Sources[0].URL != "https://eski.example/a" {
		t.Fatalf("eski kaynak listeye gelmedi: %+v", got.Sources)
	}
	if got.Sources[0].ID != domain.LegacySourceID {
		t.Errorf("kimlik %q, beklenen %q", got.Sources[0].ID, domain.LegacySourceID)
	}

	// LİSTEYE İLK YAZMADA eski alan temizleniyor: iki yerde aynı bilgi
	// durursa ikisi zamanla ayrı düşer.
	if _, err := notes.AddSource(ctx, "u1", id,
		domain.Source{URL: "https://yeni.example/b"}); err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}

	var ham bson.M
	err = notKoleksiyonu(t).
		FindOne(ctx, bson.M{"_id": oid}).Decode(&ham)
	if err != nil {
		t.Fatalf("ham kayıt okunamadı: %v", err)
	}
	if _, duruyor := ham["sourceUrl"]; duruyor {
		t.Error("eski alan temizlenmedi")
	}

	got, err = notes.FindByID(ctx, "u1", id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if len(got.Sources) != 2 {
		t.Errorf("%d kaynak, beklenen 2 (eski + yeni)", len(got.Sources))
	}
}

func TestSourceOfAnotherAccountIsNotWritten(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u1", "", "Yazılım")
	id := notEkle(t, notes, "u1", baslik, "Not", domain.StatusToRead)

	_, err := notes.AddSource(ctx, "u2", id,
		domain.Source{URL: "https://saldirgan.example/x"})
	if err == nil {
		t.Fatal("başka hesabın notuna kaynak eklendi")
	}

	got, ferr := notes.FindByID(ctx, "u1", id)
	if ferr != nil {
		t.Fatalf("okunamadı: %v", ferr)
	}
	if len(got.Sources) != 0 {
		t.Errorf("kaynak yazılmış: %+v", got.Sources)
	}
}
func TestLegacyStringBodyIsReadAsADocument(t *testing.T) {
	// 06 ÖNCESİNDE gövdeler dize olarak saklanıyordu ve göç mekanizması
	// yok. Okuma yolu iki biçimi de kabul etmek zorunda; etmezse o
	// notların gövdesi kullanıcı için kaybolmuş görünür.
	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u1", "", "Yazılım")
	id := notEkle(t, notes, "u1", baslik, "Eski not", domain.StatusToRead)

	// Kaydı ELLE eski biçime çeviriyoruz: depo artık dize yazmıyor.
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		t.Fatalf("kimlik çözülemedi: %v", err)
	}
	col := notKoleksiyonu(t)
	if _, err := col.UpdateOne(ctx,
		bson.M{"_id": oid},
		bson.M{"$set": bson.M{"body": "eski düz metin\nikinci satır"}},
	); err != nil {
		t.Fatalf("eski biçime çevrilemedi: %v", err)
	}

	got, err := notes.FindByID(ctx, "u1", id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.Body.Type != "doc" {
		t.Errorf("dize belgeye sarılmadı: %+v", got.Body)
	}
	for _, bekle := range []string{"eski düz metin", "ikinci satır"} {
		if !strings.Contains(domain.PlainText(got.Body), bekle) {
			t.Errorf("%q kayboldu: %q", bekle, domain.PlainText(got.Body))
		}
	}
}

func TestWritingAlwaysStoresADocument(t *testing.T) {
	// Yazma yolu HER ZAMAN belge yazıyor: kullanıcı bir nota ilk
	// dokunduğunda o not dönüşüyor ve zamanla dize kalmıyor.
	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u1", "", "Yazılım")
	id := notEkle(t, notes, "u1", baslik, "Not", domain.StatusToRead)

	if err := notes.UpdateBody(ctx, "u1", id,
		domain.DocumentFromText("yeni"), nil); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	oid, _ := bson.ObjectIDFromHex(id)
	var ham bson.M
	if err := notKoleksiyonu(t).FindOne(ctx, bson.M{"_id": oid}).Decode(&ham); err != nil {
		t.Fatalf("ham okunamadı: %v", err)
	}
	if _, dize := ham["body"].(string); dize {
		t.Error("gövde dize olarak yazıldı")
	}
}

func TestFormattingSurvivesTheRoundTrip(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u1", "", "Yazılım")
	id := notEkle(t, notes, "u1", baslik, "Not", domain.StatusToRead)

	govde := domain.Document{Type: "doc", Content: []domain.Node{{
		Type: "paragraph",
		Content: []domain.Node{{
			Type: "text",
			Text: "Aggregate",
			Marks: []domain.Mark{
				{Type: "bold"},
				{Type: "textStyle", Attrs: domain.MarkAttrs{Color: "#0e7490"}},
			},
		}},
	}}}

	if err := notes.UpdateBody(ctx, "u1", id, govde, nil); err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	got, err := notes.FindByID(ctx, "u1", id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	marks := got.Body.Content[0].Content[0].Marks
	if len(marks) != 2 {
		t.Fatalf("işaretler kayboldu: %+v", marks)
	}
	if marks[1].Attrs.Color != "#0e7490" {
		t.Errorf("renk kayboldu: %+v", marks[1].Attrs)
	}
}

// --- Açıklama (07, grup 5) ---
//
// Bu testler GERÇEK MongoDB'ye karşı koşuyor ve sebebi somut:
// `arrayFilters` ve konumsal işleç sözdizimi derlemede değil ÇALIŞIRKEN
// patlıyor. Taklit bir sürücüyle yazılmış testler geçer, üretim çöker.
//
// İlk yazımda bu testler iki gerçek hata yakaladı: `ModifiedCount`'un
// bilgi taşımaması (`updatedAt` her yazmada değişiyor, sayı hep 1) ve
// boş diziye konumsal yazmanın hata vermesi.

// aciklamaliNot, açıklaması olan bir not kurar; notun ve açıklamanın
// kimliğini döner.
func aciklamaliNot(
	t *testing.T,
	notes *infrastructure.NoteRepository,
	topics *infrastructure.TopicRepository,
	userID string,
) (noteID, annotationID string) {
	t.Helper()
	ctx := context.Background()

	baslik := ekle(t, topics, userID, "", "Yazılım-"+userID)
	noteID = notEkle(t, notes, userID, baslik, "Not", domain.StatusToRead)

	annotationID, err := notes.AddAnnotation(ctx, userID, noteID, "Aggregate")
	if err != nil {
		t.Fatalf("açıklama eklenemedi: %v", err)
	}
	return noteID, annotationID
}

// halkaEkle, teste halka yazar ve kimliğini döner.
func halkaEkle(
	t *testing.T,
	notes *infrastructure.NoteRepository,
	userID, noteID, annotationID, metin string,
) string {
	t.Helper()

	id, err := notes.AddTurn(context.Background(), userID, noteID, annotationID,
		domain.DocumentFromText(metin))
	if err != nil {
		t.Fatalf("halka eklenemedi: %v", err)
	}
	return id
}

func TestAnnotationRoundTrip(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()

	id, anotID := aciklamaliNot(t, notes, topics, "u-anot-1")

	// Kimliği DEPO üretiyor ve biçimi domain'in beklediği biçim olmak
	// zorunda: gövdedeki işaret aynı kimliği taşıyacak ve beyaz liste
	// onu doğruluyor.
	if !domain.ValidAnnotationID(anotID) {
		t.Errorf("üretilen kimlik beyaz listeden geçmez: %q", anotID)
	}

	got, err := notes.FindByID(ctx, "u-anot-1", id)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Annotations) != 1 {
		t.Fatalf("açıklama okunamadı: %+v", got.Annotations)
	}
	if got.Annotations[0].ID != anotID {
		t.Errorf("kimlik değişti: %q", got.Annotations[0].ID)
	}
	if got.Annotations[0].SelectedText != "Aggregate" {
		t.Errorf("işaretli metin değişti: %q", got.Annotations[0].SelectedText)
	}
}

func TestAnnotationOnAnotherAccountsNoteIsNotFound(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()

	id, _ := aciklamaliNot(t, notes, topics, "u-anot-2")

	// SAHİPLİK: filtre `userId` taşımasa başka hesabın notuna açıklama
	// eklenebilirdi (ADR-0012).
	_, err := notes.AddAnnotation(ctx, "baska-hesap", id, "ele geçirme")
	wantCode(t, err, "note.not_found")

	// Gerçekten yazılmadığını da doğruluyoruz: hata dönmek yetmez.
	got, err := notes.FindByID(ctx, "u-anot-2", id)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Annotations) != 1 {
		t.Errorf("başka hesabın açıklaması yazıldı: %+v", got.Annotations)
	}
}

func TestTurnLifecycle(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	id, anotID := aciklamaliNot(t, notes, topics, "u-anot-3")

	t1 := halkaEkle(t, notes, "u-anot-3", id, anotID, "birinci")
	t2 := halkaEkle(t, notes, "u-anot-3", id, anotID, "ikinci")

	got, _ := notes.FindByID(ctx, "u-anot-3", id)
	turns := got.Annotations[0].Turns
	if len(turns) != 2 || turns[0].ID != t1 || turns[1].ID != t2 {
		t.Fatalf("halkalar sırayla eklenmedi: %+v", turns)
	}
	if turns[0].Seq != 1 || turns[1].Seq != 2 {
		t.Errorf("sıra numaraları yanlış: %d, %d", turns[0].Seq, turns[1].Seq)
	}

	// Güncelleme: YALNIZ o halka.
	yeni := domain.DocumentFromText("birinci düzeltildi")
	if err := notes.UpdateTurn(ctx, "u-anot-3", id, anotID, t1, yeni); err != nil {
		t.Fatalf("halka güncellenemedi: %v", err)
	}

	got, _ = notes.FindByID(ctx, "u-anot-3", id)
	turns = got.Annotations[0].Turns
	if !strings.Contains(domain.PlainText(turns[0].Payload), "düzeltildi") {
		t.Errorf("halka güncellenmedi: %q", domain.PlainText(turns[0].Payload))
	}
	if !strings.Contains(domain.PlainText(turns[1].Payload), "ikinci") {
		t.Errorf("komşu halka bozuldu: %q", domain.PlainText(turns[1].Payload))
	}

	// Silme: kalanın `seq`'i DEĞİŞMİYOR.
	if err := notes.DeleteTurn(ctx, "u-anot-3", id, anotID, t1); err != nil {
		t.Fatalf("halka silinemedi: %v", err)
	}

	got, _ = notes.FindByID(ctx, "u-anot-3", id)
	turns = got.Annotations[0].Turns
	if len(turns) != 1 || turns[0].ID != t2 {
		t.Fatalf("yanlış halka silindi: %+v", turns)
	}
	if turns[0].Seq != 2 {
		t.Errorf("kalan halkanın numarası değişti: %d", turns[0].Seq)
	}

	// Silinen numara YENİDEN KULLANILMIYOR: numara dizinin uzunluğu
	// değil, en büyüğün bir fazlası.
	t3 := halkaEkle(t, notes, "u-anot-3", id, anotID, "ucuncu")
	got, _ = notes.FindByID(ctx, "u-anot-3", id)
	for _, tt := range got.Annotations[0].Turns {
		if tt.ID == t3 && tt.Seq != 3 {
			t.Errorf("yeni halkanın numarası %d, beklenen 3", tt.Seq)
		}
	}
}

func TestTurnOnUnknownAnnotationIsNotFound(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	id, _ := aciklamaliNot(t, notes, topics, "u-anot-4")

	_, err := notes.AddTurn(ctx, "u-anot-4", id, "6756a1b2c3d4e5f607182999",
		domain.DocumentFromText("x"))
	wantCode(t, err, "annotation.not_found")
}

func TestUnknownTurnIsNotFound(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	id, anotID := aciklamaliNot(t, notes, topics, "u-anot-5")

	// Halka HİÇ YOKKEN de doğru hata dönüyor. İlk yazımda burası
	// patlıyordu: boş diziye konumsal yazma "the path must exist"
	// diyor ve 500'e düşüyordu.
	yeni := domain.DocumentFromText("x")
	wantCode(t, notes.UpdateTurn(ctx, "u-anot-5", id, anotID, "yok", yeni),
		"annotation.turn_not_found")
	wantCode(t, notes.DeleteTurn(ctx, "u-anot-5", id, anotID, "yok"),
		"annotation.turn_not_found")

	// Bir halka varken de, BAŞKA bir halkanın kimliği bulunamıyor.
	halkaEkle(t, notes, "u-anot-5", id, anotID, "var olan")
	wantCode(t, notes.UpdateTurn(ctx, "u-anot-5", id, anotID, "yok", yeni),
		"annotation.turn_not_found")
}

func TestTurnOnAnotherAccountsNoteIsNotFound(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	id, anotID := aciklamaliNot(t, notes, topics, "u-anot-6")
	turnID := halkaEkle(t, notes, "u-anot-6", id, anotID, "benim")

	// Üç işlemin ÜÇÜ de sahipliği kontrol ediyor. Biri atlanırsa
	// başkasının ipliği değiştirilebilirdi.
	_, err := notes.AddTurn(ctx, "hirsiz", id, anotID,
		domain.DocumentFromText("x"))
	wantCode(t, err, "note.not_found")
	wantCode(t, notes.UpdateTurn(ctx, "hirsiz", id, anotID, turnID,
		domain.DocumentFromText("x")), "note.not_found")
	wantCode(t, notes.DeleteTurn(ctx, "hirsiz", id, anotID, turnID),
		"note.not_found")

	// Halka gerçekten bozulmadı mı?
	got, _ := notes.FindByID(ctx, "u-anot-6", id)
	turns := got.Annotations[0].Turns
	if len(turns) != 1 || !strings.Contains(
		domain.PlainText(turns[0].Payload), "benim") {
		t.Errorf("başka hesap halkayı değiştirdi: %+v", turns)
	}
}

func TestTurnLimitIsEnforced(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	id, anotID := aciklamaliNot(t, notes, topics, "u-anot-7")

	for i := 0; i < domain.MaxTurnsPerAnnotation; i++ {
		halkaEkle(t, notes, "u-anot-7", id, anotID, "halka "+strconv.Itoa(i))
	}

	_, err := notes.AddTurn(ctx, "u-anot-7", id, anotID,
		domain.DocumentFromText("taşan"))
	wantCode(t, err, "annotation.too_many_turns")

	got, _ := notes.FindByID(ctx, "u-anot-7", id)
	if n := len(got.Annotations[0].Turns); n != domain.MaxTurnsPerAnnotation {
		t.Errorf("halka sayısı %d, beklenen %d", n, domain.MaxTurnsPerAnnotation)
	}
}

func TestBodySavePullsRemovedAnnotationsOnly(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	id, anotID1 := aciklamaliNot(t, notes, topics, "u-anot-8")

	anotID2, err := notes.AddAnnotation(ctx, "u-anot-8", id, "CQRS")
	if err != nil {
		t.Fatal(err)
	}
	halkaEkle(t, notes, "u-anot-8", id, anotID2, "emek")

	// Gövde kaydı YALNIZ birinciyi çıkarıyor. Dizinin tamamı yeniden
	// yazılsaydı yukarıdaki halka silinirdi — oto-kayıt 1,2 saniyede
	// bir geçtiği için bu gerçek bir senaryo.
	govde := domain.DocumentFromText("yeni gövde")
	if err := notes.UpdateBody(
		ctx, "u-anot-8", id, govde, []string{anotID1},
	); err != nil {
		t.Fatal(err)
	}

	got, _ := notes.FindByID(ctx, "u-anot-8", id)
	if len(got.Annotations) != 1 || got.Annotations[0].ID != anotID2 {
		t.Fatalf("yanlış açıklama çıkarıldı: %+v", got.Annotations)
	}
	if len(got.Annotations[0].Turns) != 1 {
		t.Errorf("kalan açıklamanın halkası silindi: %+v", got.Annotations[0])
	}
	if !strings.Contains(domain.PlainText(got.Body), "yeni gövde") {
		t.Errorf("gövde yazılmadı: %q", domain.PlainText(got.Body))
	}
}

func TestAnnotationLimitIsEnforced(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u-anot-9", "", "Yazılım")
	id := notEkle(t, notes, "u-anot-9", baslik, "Not", domain.StatusToRead)

	// Sınır SUNUCUDA, `$expr` ile aynı sorgunun içinde. Önce okuyup
	// sonra yazan bir kontrol, araya giren ikinci bir eklemeyle
	// aşılabilirdi.
	for i := 0; i < domain.MaxAnnotationsPerNote; i++ {
		if _, err := notes.AddAnnotation(ctx, "u-anot-9", id, "seçim"); err != nil {
			t.Fatalf("%d. açıklama eklenemedi: %v", i, err)
		}
	}

	_, err := notes.AddAnnotation(ctx, "u-anot-9", id, "taşan")
	wantCode(t, err, "annotation.too_many")
}

// --- Etiket (08) ---

// etiketKurgu, bir not ve ona bağlı bir açıklama açar.
func etiketKurgu(t *testing.T) (*infrastructure.NoteRepository, string, string) {
	t.Helper()

	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u1", "", "Yazılım")
	id := notEkle(t, notes, "u1", baslik, "Not", domain.StatusToRead)

	aid, err := notes.AddAnnotation(ctx, "u1", id, "Aggregate bir sınırdır")
	if err != nil {
		t.Fatalf("test kurgusu: açıklama açılamadı: %v", err)
	}
	return notes, id, aid
}

// aciklamaEtiketleri, kayıttaki etiketleri okur.
func aciklamaEtiketleri(
	t *testing.T, notes *infrastructure.NoteRepository, id, aid string,
) []string {
	t.Helper()

	n, err := notes.FindByID(context.Background(), "u1", id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	for _, a := range n.Annotations {
		if a.ID == aid {
			return a.Tags
		}
	}
	t.Fatalf("açıklama %q yok", aid)
	return nil
}

func TestTagsAreAddedAndRemoved(t *testing.T) {
	notes, id, aid := etiketKurgu(t)
	ctx := context.Background()

	for _, ad := range []string{"aggregate", "ddd"} {
		if err := notes.AddTag(ctx, "u1", id, aid, ad); err != nil {
			t.Fatalf("%q takılamadı: %v", ad, err)
		}
	}

	if got := aciklamaEtiketleri(t, notes, id, aid); len(got) != 2 {
		t.Fatalf("etiketler %v, beklenen 2", got)
	}

	if err := notes.RemoveTag(ctx, "u1", id, aid, "aggregate"); err != nil {
		t.Fatalf("çıkarılamadı: %v", err)
	}

	got := aciklamaEtiketleri(t, notes, id, aid)
	if len(got) != 1 || got[0] != "ddd" {
		t.Errorf("etiketler %v, beklenen yalnız ddd", got)
	}
}

func TestSameTagIsNotStoredTwice(t *testing.T) {
	notes, id, aid := etiketKurgu(t)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		if err := notes.AddTag(ctx, "u1", id, aid, "aggregate"); err != nil {
			t.Fatalf("%d. deneme: %v", i+1, err)
		}
	}

	if got := aciklamaEtiketleri(t, notes, id, aid); len(got) != 1 {
		t.Errorf("etiketler %v, beklenen 1", got)
	}
}

func TestTagLimitIsEnforcedInTheRepository(t *testing.T) {
	// Sınır DEPODA: dizinin o anki uzunluğunu bilmek gerekiyor ve
	// handler onu bilmiyor.
	notes, id, aid := etiketKurgu(t)
	ctx := context.Background()

	for i := 0; i < domain.MaxTagsPerAnnotation; i++ {
		ad := "etiket-" + strconv.Itoa(i)
		if err := notes.AddTag(ctx, "u1", id, aid, ad); err != nil {
			t.Fatalf("%d. etiket: %v", i, err)
		}
	}

	err := notes.AddTag(ctx, "u1", id, aid, "bir-fazla")
	if err == nil {
		t.Fatal("sınırın üstüne etiket takıldı")
	}

	if got := aciklamaEtiketleri(t, notes, id, aid); len(got) != domain.MaxTagsPerAnnotation {
		t.Errorf("%d etiket var, beklenen %d", len(got), domain.MaxTagsPerAnnotation)
	}
}

func TestTagOfAnotherAccountIsNotWritten(t *testing.T) {
	notes, id, aid := etiketKurgu(t)
	ctx := context.Background()

	if err := notes.AddTag(ctx, "u2", id, aid, "saldirgan"); err == nil {
		t.Fatal("başka hesabın notuna etiket takıldı")
	}

	if got := aciklamaEtiketleri(t, notes, id, aid); len(got) != 0 {
		t.Errorf("etiket yazılmış: %v", got)
	}
}

func TestTagOnAnUnknownAnnotationIsRefused(t *testing.T) {
	notes, id, _ := etiketKurgu(t)
	ctx := context.Background()

	err := notes.AddTag(ctx, "u1", id, "6512a1b2c3d4e5f6a7b8c9d0", "aggregate")
	if err == nil {
		t.Fatal("olmayan açıklamaya etiket takıldı")
	}
}

func TestRemovingAnUnattachedTagIsNotAnError(t *testing.T) {
	// İstenen sonuç (etiket orada olmasın) zaten sağlanmış.
	notes, id, aid := etiketKurgu(t)
	ctx := context.Background()

	if err := notes.RemoveTag(ctx, "u1", id, aid, "hic-takilmamis"); err != nil {
		t.Errorf("takılı olmayan etiketi çıkarmak hata verdi: %v", err)
	}
}

// TestRemovingATagOfAnotherAccountIsRefused, SİLME sorgusunun kullanıcı
// kimliğini taşıdığını doğrular.
//
// NİÇİN AYRI TEST: `AddTag` sahipliği zaten daha önce, açıklamayı
// okurken kontrol ediyor — yazma sorgusundaki `userId` süzgeci orada
// ikinci bir savunma. `RemoveTag`'de öyle bir okuma YOK, tek savunma o
// süzgeç.
//
// Deneyle doğrulandı: `AddTag`'in süzgeci kaldırıldığında hiçbir test
// kırmızıya düşmedi, çünkü istek daha oraya varmadan dönüyordu.
func TestRemovingATagOfAnotherAccountIsRefused(t *testing.T) {
	notes, id, aid := etiketKurgu(t)
	ctx := context.Background()

	if err := notes.AddTag(ctx, "u1", id, aid, "aggregate"); err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}

	if err := notes.RemoveTag(ctx, "u2", id, aid, "aggregate"); err == nil {
		t.Fatal("başka hesabın etiketi silindi")
	}

	if got := aciklamaEtiketleri(t, notes, id, aid); len(got) != 1 {
		t.Errorf("etiket gitmiş: %v", got)
	}
}

// TestRemovingATagLeavesTheSameTagInOtherNotes, etiket silmenin
// YALNIZ O CÜMLEDEN sildiğini doğrular.
//
// NİÇİN: etiket bir KAYIT değil, cümleye takılan bir ad. Aynı ad
// defterdeki başka cümlelerde de duruyor ve etiketin bütün işi zaten
// onları birbirine bağlamak. Bir nottan çıkarmanın hepsinden
// çıkarması, özelliğin kendisini yok ederdi.
//
// Sorgu bunu yapısı gereği yapamıyor — tek bir `_id` ile çalışıyor —
// ama bu testin işi o yapının bir gün değişmediğini bekçilemek.
func TestRemovingATagLeavesTheSameTagInOtherNotes(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u1", "", "Yazılım")

	// İKİ NOT, ikisinde de birer açıklama ve ikisinde de AYNI etiket.
	id1 := notEkle(t, notes, "u1", baslik, "Birinci", domain.StatusToRead)
	id2 := notEkle(t, notes, "u1", baslik, "İkinci", domain.StatusToRead)

	aid1, err := notes.AddAnnotation(ctx, "u1", id1, "Aggregate bir sınırdır")
	if err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}
	aid2, err := notes.AddAnnotation(ctx, "u1", id2, "Sınır işlemi kapsar")
	if err != nil {
		t.Fatalf("test kurgusu: %v", err)
	}

	for _, p := range []struct{ id, aid string }{{id1, aid1}, {id2, aid2}} {
		if err := notes.AddTag(ctx, "u1", p.id, p.aid, "aggregate"); err != nil {
			t.Fatalf("test kurgusu: %v", err)
		}
	}

	if err := notes.RemoveTag(ctx, "u1", id1, aid1, "aggregate"); err != nil {
		t.Fatalf("çıkarılamadı: %v", err)
	}

	if got := aciklamaEtiketleri(t, notes, id1, aid1); len(got) != 0 {
		t.Errorf("birinci notta etiket kaldı: %v", got)
	}

	got := aciklamaEtiketleri(t, notes, id2, aid2)
	if len(got) != 1 || got[0] != "aggregate" {
		t.Errorf("ikinci nottan da silinmiş: %v", got)
	}
}
