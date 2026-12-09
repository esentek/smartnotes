// ROL:     DRIVEN ADAPTER
//          Not deposunun GERÇEK MongoDB'ye karşı testleri: sıralama,
//          sahiplik filtresi, sayı gruplaması ve index'ler (ADR-0019).
// KALIP:   -

package infrastructure_test

import (
	"context"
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
		UserID:    "u1",
		TopicID:   baslik,
		Title:     "Aggregate nedir",
		SourceURL: "https://example.com/a",
		Body:      domain.DocumentFromText("gövde"),
		Status:    domain.StatusToRead,
	})
	if err != nil {
		t.Fatalf("yazılamadı: %v", err)
	}

	got, err := notes.FindByID(ctx, "u1", id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.Title != "Aggregate nedir" || got.SourceURL != "https://example.com/a" {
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
	if err := notes.UpdateBody(ctx, "u1", ilk, yeni); err != nil {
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

func TestSourceURLIsUpdatedAndCleared(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u1", "", "Yazılım")
	id := notEkle(t, notes, "u1", baslik, "Not", domain.StatusToRead)

	if err := notes.UpdateSourceURL(ctx, "u1", id, "https://example.com/a"); err != nil {
		t.Fatalf("link yazılamadı: %v", err)
	}
	got, err := notes.FindByID(ctx, "u1", id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.SourceURL != "https://example.com/a" {
		t.Errorf("link %q", got.SourceURL)
	}

	// Boş dize alanı GERÇEKTEN temizliyor: pgx/mongo sürücülerinde boş
	// değerin atlanması sık bir tuzak, o yüzden ayrıca sınanıyor.
	if err := notes.UpdateSourceURL(ctx, "u1", id, ""); err != nil {
		t.Fatalf("link temizlenemedi: %v", err)
	}
	got, err = notes.FindByID(ctx, "u1", id)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if got.SourceURL != "" {
		t.Errorf("link temizlenmedi: %q", got.SourceURL)
	}
}

func TestSourceURLOfAnotherAccountIsNotWritten(t *testing.T) {
	notes, topics := notDepo(t)
	ctx := context.Background()
	baslik := ekle(t, topics, "u1", "", "Yazılım")
	id := notEkle(t, notes, "u1", baslik, "Not", domain.StatusToRead)

	err := notes.UpdateSourceURL(ctx, "u2", id, "https://saldirgan.example/x")
	if err == nil {
		t.Fatal("başka hesabın notunun linki değiştirildi")
	}

	got, ferr := notes.FindByID(ctx, "u1", id)
	if ferr != nil {
		t.Fatalf("okunamadı: %v", ferr)
	}
	if got.SourceURL != "" {
		t.Errorf("link yazılmış: %q", got.SourceURL)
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
		domain.DocumentFromText("yeni")); err != nil {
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

	if err := notes.UpdateBody(ctx, "u1", id, govde); err != nil {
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
