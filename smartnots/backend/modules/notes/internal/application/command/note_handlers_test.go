// ROL:     INBOUND PORT
//          Not use case'lerinin testleri. Sahiplik, biçim kuralları ve
//          taşımanın statüyü koruması burada sınanıyor.
// KALIP:   -

package command_test

import (
	"strings"
	"testing"

	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/domain"
)

func TestNewNoteStartsAsToReadWithEmptyBody(t *testing.T) {
	// GÖVDE istemciden gelmiyor: not boş gövdeyle açılıyor ve makale
	// not sayfasında yapıştırılıyor.
	//
	// STATÜ ARTIK GELEBİLİYOR ama bu test onu GÖNDERMİYOR —
	// varsayılanın hâlâ Okunacaklar olduğunu sınıyor. Eski istemci bu
	// alanı hiç göndermiyor ve göndermeyen her istek eskisi gibi
	// çalışmak zorunda.
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")

	got, err := e.create.Handle(oturum(kullanici), &command.CreateNoteRequest{
		TopicID: baslik,
		Title:   "Aggregate nedir",
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.Status != string(domain.StatusToRead) {
		t.Errorf("statü %q, beklenen %q", got.Status, domain.StatusToRead)
	}
	if len(got.Body.Content) != 0 {
		t.Errorf("gövde boş başlamadı: %+v", got.Body)
	}
	if got.TopicID != baslik {
		t.Errorf("başlık %q, beklenen %q", got.TopicID, baslik)
	}
}

func TestNoteWithoutTopicIsRejected(t *testing.T) {
	e := notKur()

	_, err := e.create.Handle(oturum(kullanici), &command.CreateNoteRequest{
		Title: "Başlıksız",
	})
	wantCode(t, err, "note.topic_required")
}

func TestNoteUnderMissingTopicIsRejected(t *testing.T) {
	e := notKur()

	_, err := e.create.Handle(oturum(kullanici), &command.CreateNoteRequest{
		TopicID: "yok-boyle-bir-kimlik",
		Title:   "Aggregate nedir",
	})
	wantCode(t, err, "topic.parent_not_found")
}

func TestNoteUnderAnotherAccountsTopicIsRejected(t *testing.T) {
	// Başkasının başlığı altına not açılabilseydi, o not kullanıcının
	// kendi ağacında hiçbir yerde görünmezdi.
	e := notKur()
	baskasininBasligi := e.baslik(t, digeri, "Spor")

	_, err := e.create.Handle(oturum(kullanici), &command.CreateNoteRequest{
		TopicID: baskasininBasligi,
		Title:   "Aggregate nedir",
	})
	wantCode(t, err, "topic.parent_not_found")
}

func TestNoteTitleIsValidated(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")

	_, err := e.create.Handle(oturum(kullanici), &command.CreateNoteRequest{
		TopicID: baslik,
		Title:   "   ",
	})
	wantCode(t, err, "note.title_invalid")

	_, err = e.create.Handle(oturum(kullanici), &command.CreateNoteRequest{
		TopicID: baslik,
		Title:   strings.Repeat("a", domain.MaxTitleRunes+1),
	})
	wantCode(t, err, "note.title_invalid")
}

func TestDangerousSourceURLIsRejectedByTheHandler(t *testing.T) {
	// Domain testi şemayı zaten sınıyor; buradaki soru handler'ın o
	// kontrolü ÇAĞIRIP çağırmadığı.
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")

	_, err := e.create.Handle(oturum(kullanici), &command.CreateNoteRequest{
		TopicID:   baslik,
		Title:     "Zararlı",
		SourceURL: "javascript:alert(1)",
	})
	wantCode(t, err, "note.source_url_invalid")
}

func TestSameTitleTwiceUnderOneTopicIsAccepted(t *testing.T) {
	// Konu başlığının aksine not adında tekillik YOK: iki ayrı makalenin
	// adı aynı olabilir.
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")

	for i := 0; i < 2; i++ {
		if _, err := e.create.Handle(
			oturum(kullanici),
			&command.CreateNoteRequest{TopicID: baslik, Title: "Aynı ad"},
		); err != nil {
			t.Fatalf("%d. not reddedildi: %v", i+1, err)
		}
	}
}

func TestRenameChangesOnlyTheTitle(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Eski", domain.StatusRead)

	got, err := e.rename.Handle(oturum(kullanici), &command.RenameNoteRequest{
		ID: id, Title: "Yeni",
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.Title != "Yeni" {
		t.Errorf("ad %q, beklenen %q", got.Title, "Yeni")
	}
	if got.Status != string(domain.StatusRead) {
		t.Errorf("yeniden adlandırma statüyü değiştirdi: %q", got.Status)
	}
	if got.TopicID != baslik {
		t.Errorf("yeniden adlandırma başlığı değiştirdi: %q", got.TopicID)
	}
}

func TestBodyIsStoredAsGiven(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	body := domain.DocumentFromText("  girintili satır\n\nikinci paragraf")
	got, err := e.body.Handle(oturum(kullanici), &command.UpdateBodyRequest{
		ID: id, Body: body,
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if domain.PlainText(got.Body) != domain.PlainText(body) {
		t.Errorf("gövde değişti: %q", domain.PlainText(got.Body))
	}
}

func TestOversizedBodyIsRejected(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	_, err := e.body.Handle(oturum(kullanici), &command.UpdateBodyRequest{
		ID: id, Body: domain.DocumentFromText(strings.Repeat("a", domain.MaxBodyRunes+1)),
	})
	wantCode(t, err, "note.body_too_long")
}

func TestStatusChanges(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	got, err := e.status.Handle(oturum(kullanici), &command.SetNoteStatusRequest{
		ID: id, Status: string(domain.StatusRead),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.Status != string(domain.StatusRead) {
		t.Errorf("statü %q, beklenen %q", got.Status, domain.StatusRead)
	}
}

func TestUnknownStatusIsRejected(t *testing.T) {
	// İstemci dört değeri sabit yazmış olsa bile sunucu doğruluyor:
	// istemci doğrulaması bir güvenlik sınırı değil (ADR-0027 kural 21).
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	for _, bozuk := range []string{"", "okunacak", "READ", "silindi"} {
		_, err := e.status.Handle(
			oturum(kullanici),
			&command.SetNoteStatusRequest{ID: id, Status: bozuk},
		)
		wantCode(t, err, "note.status_invalid")
	}
}

func TestMoveKeepsTheStatus(t *testing.T) {
	// 01-kullanici-akislari → 8: notu başka başlığa taşımak statüyü
	// değiştirmez. Okunacaklar'daki bir not "Spor"a taşınırsa
	// Spor / Okunacaklar'da durur.
	e := notKur()
	kaynak := e.baslik(t, kullanici, "Yazılım")
	hedef := e.baslik(t, kullanici, "Spor")
	id := e.not(t, kullanici, kaynak, "Not", domain.StatusToReread)

	got, err := e.move.Handle(oturum(kullanici), &command.MoveNoteRequest{
		ID: id, TopicID: hedef,
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.TopicID != hedef {
		t.Errorf("başlık %q, beklenen %q", got.TopicID, hedef)
	}
	if got.Status != string(domain.StatusToReread) {
		t.Errorf("taşıma statüyü değiştirdi: %q", got.Status)
	}
}

func TestMoveToMissingTopicIsRejected(t *testing.T) {
	e := notKur()
	kaynak := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, kaynak, "Not", domain.StatusToRead)

	_, err := e.move.Handle(oturum(kullanici), &command.MoveNoteRequest{
		ID: id, TopicID: "yok",
	})
	wantCode(t, err, "topic.parent_not_found")
}

func TestMoveToAnotherAccountsTopicIsRejected(t *testing.T) {
	// Taşınabilseydi not kullanıcının kendi ağacından kaybolurdu.
	e := notKur()
	kaynak := e.baslik(t, kullanici, "Yazılım")
	baskasinin := e.baslik(t, digeri, "Spor")
	id := e.not(t, kullanici, kaynak, "Not", domain.StatusToRead)

	_, err := e.move.Handle(oturum(kullanici), &command.MoveNoteRequest{
		ID: id, TopicID: baskasinin,
	})
	wantCode(t, err, "topic.parent_not_found")
}

func TestDeleteRemovesTheNote(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	if _, err := e.delete.Handle(
		oturum(kullanici), &command.DeleteNoteRequest{ID: id},
	); err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if _, err := e.notes.FindByID(oturum(kullanici), kullanici, id); err == nil {
		t.Fatal("not silinmedi")
	}
}

func TestEveryNoteCommandChecksOwnership(t *testing.T) {
	// Sahiplik kontrolü handler başına tekrarlanan bir iş; biri
	// atlanırsa başka hesabın notu değiştirilebilir hâle gelir. Hepsi
	// TEK testte sınanıyor ki yeni bir handler eklenince buraya satır
	// eklemek akla gelsin.
	e := notKur()
	baskasininBasligi := e.baslik(t, digeri, "Spor")
	baskasininNotu := e.not(
		t, digeri, baskasininBasligi, "Gizli", domain.StatusToRead,
	)
	ctx := oturum(kullanici)

	_, err := e.rename.Handle(ctx, &command.RenameNoteRequest{
		ID: baskasininNotu, Title: "Ele geçirildi",
	})
	wantCode(t, err, "note.not_found")

	_, err = e.body.Handle(ctx, &command.UpdateBodyRequest{
		ID: baskasininNotu, Body: domain.DocumentFromText("x"),
	})
	wantCode(t, err, "note.not_found")

	_, err = e.status.Handle(ctx, &command.SetNoteStatusRequest{
		ID: baskasininNotu, Status: string(domain.StatusRead),
	})
	wantCode(t, err, "note.not_found")

	_, err = e.move.Handle(ctx, &command.MoveNoteRequest{
		ID: baskasininNotu, TopicID: e.baslik(t, kullanici, "Benim"),
	})
	wantCode(t, err, "note.not_found")

	_, err = e.delete.Handle(ctx, &command.DeleteNoteRequest{
		ID: baskasininNotu,
	})
	wantCode(t, err, "note.not_found")
}

func TestNoteCommandsRequireASession(t *testing.T) {
	// İKİNCİ savunma hattı: koruma tablosu bu uçları oturumsuz
	// geçirmiyor, ama tablodan bir önek kaçarsa handler yine de veri
	// döndürmemeli (ADR-0027 kural 1).
	e := notKur()
	bos := t.Context()

	_, err := e.create.Handle(bos, &command.CreateNoteRequest{
		TopicID: "x", Title: "y",
	})
	wantCode(t, err, "auth.no_session")

	_, err = e.delete.Handle(bos, &command.DeleteNoteRequest{ID: "x"})
	wantCode(t, err, "auth.no_session")
}

// --- Kaynaklar (07 design → karar 18) ---

func TestSourceIsAddedToTheList(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	got, err := e.addSource.Handle(oturum(kullanici), &command.AddSourceRequest{
		ID: id, URL: "  https://example.com/yeni  ", Label: " Makale ",
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if len(got.Sources) != 1 {
		t.Fatalf("%d kaynak, beklenen 1", len(got.Sources))
	}
	if got.Sources[0].URL != "https://example.com/yeni" {
		t.Errorf("adres %q", got.Sources[0].URL)
	}
	if got.Sources[0].Label != "Makale" {
		t.Errorf("ad %q — kırpılmadı", got.Sources[0].Label)
	}
	if got.Sources[0].ID == "" {
		t.Error("kimlik verilmedi")
	}

	// Kaynak eklemek notun geri kalanına DOKUNMUYOR.
	if got.Status != string(domain.StatusToRead) || got.TopicID != baslik ||
		got.Title != "Not" {
		t.Errorf("kaynak eklemek başka alanları değiştirdi: %+v", got)
	}
}

func TestSecondSourceJoinsTheFirst(t *testing.T) {
	// Asıl sebep bu: bir not birden çok kaynaktan besleniyor.
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	for _, u := range []string{"https://a.example/1", "https://b.example/2"} {
		if _, err := e.addSource.Handle(oturum(kullanici),
			&command.AddSourceRequest{ID: id, URL: u}); err != nil {
			t.Fatalf("eklenemedi: %v", err)
		}
	}

	got, err := e.addSource.Handle(oturum(kullanici),
		&command.AddSourceRequest{ID: id, URL: "https://c.example/3"})
	if err != nil {
		t.Fatalf("eklenemedi: %v", err)
	}
	if len(got.Sources) != 3 {
		t.Fatalf("%d kaynak, beklenen 3", len(got.Sources))
	}
}

func TestEmptySourceIsRefused(t *testing.T) {
	// Tek alanlı sürümde boş dize "kaynağı kaldır" demekti. Listede
	// kaldırmanın kendi yolu var; boş kaynak anlamsız.
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	_, err := e.addSource.Handle(oturum(kullanici),
		&command.AddSourceRequest{ID: id, URL: "   "})
	wantCode(t, err, "note.source_url_invalid")
}

func TestDangerousSourceURLIsRefused(t *testing.T) {
	// Başka şema taşıyan bir adres not sayfasında tıklanabilir
	// bağlantı olarak çizilirse o nota bakan kişinin tarayıcısında
	// kod çalışabilir.
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	for _, kotu := range []string{
		"javascript:alert(1)",
		"data:text/html,<script>",
		"file:///etc/passwd",
		"ftp://example.com/a",
	} {
		_, err := e.addSource.Handle(oturum(kullanici),
			&command.AddSourceRequest{ID: id, URL: kotu})
		wantCode(t, err, "note.source_url_invalid")
	}
}

func TestRemovedSourceLeavesTheOthersAlone(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	var kimlikler []string
	for _, u := range []string{"https://a.example/1", "https://b.example/2"} {
		got, err := e.addSource.Handle(oturum(kullanici),
			&command.AddSourceRequest{ID: id, URL: u})
		if err != nil {
			t.Fatalf("eklenemedi: %v", err)
		}
		kimlikler = append(kimlikler, got.Sources[len(got.Sources)-1].ID)
	}

	got, err := e.rmSource.Handle(oturum(kullanici), &command.RemoveSourceRequest{
		ID: id, SourceID: kimlikler[0],
	})
	if err != nil {
		t.Fatalf("silinemedi: %v", err)
	}

	if len(got.Sources) != 1 {
		t.Fatalf("%d kaynak kaldı, beklenen 1", len(got.Sources))
	}
	if got.Sources[0].ID != kimlikler[1] {
		t.Errorf("yanlış kaynak silindi")
	}
}

func TestRemovingAnUnknownSourceIsNotFound(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	_, err := e.rmSource.Handle(oturum(kullanici), &command.RemoveSourceRequest{
		ID: id, SourceID: "olmayan",
	})
	wantCode(t, err, "source.not_found")
}

func TestSourceOfAnotherAccountsNoteIsNotFound(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	_, err := e.addSource.Handle(oturum(digeri), &command.AddSourceRequest{
		ID: id, URL: "https://example.com/x",
	})
	wantCode(t, err, "note.not_found")
}

// --- Gövde kaydı × açıklama (07 design → karar 10) ---

// anIsaret, açıklama işareti kurar.
func anIsaret(id string) domain.Mark {
	return domain.Mark{Type: "annotation", Attrs: domain.MarkAttrs{ID: id}}
}

// anGovde, verilen metin düğümlerinden tek paragraflı bir gövde kurar.
func anGovde(nodes ...domain.Node) domain.Document {
	return domain.Document{
		Type:    "doc",
		Content: []domain.Node{{Type: "paragraph", Content: nodes}},
	}
}

func anYazi(s string, marks ...domain.Mark) domain.Node {
	return domain.Node{Type: "text", Text: s, Marks: marks}
}

const (
	anID1 = "6756a1b2c3d4e5f607182930"
	anID2 = "6756a1b2c3d4e5f607182931"
)

func TestBodySaveDropsThreadWhoseMarkIsGone(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	// İki açıklama kayıtlı; gövdede YALNIZ birinin işareti var.
	e.notes.acikla(id, domain.Annotation{ID: anID1, SelectedText: "kalan"})
	e.notes.acikla(id, domain.Annotation{ID: anID2, SelectedText: "giden"})

	got, err := e.body.Handle(oturum(kullanici), &command.UpdateBodyRequest{
		ID:   id,
		Body: anGovde(anYazi("kalan", anIsaret(anID1)), anYazi(" ve giden")),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if len(got.Annotations) != 1 || got.Annotations[0].ID != anID1 {
		t.Fatalf("işareti kalkan iplik atılmadı: %+v", got.Annotations)
	}
}

func TestBodySaveStripsMarkWithoutThread(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	// Kaydı OLMAYAN bir işaret geliyor — yapıştırmayla gelebilir.
	// İşaret atılıyor, METİN kalıyor.
	got, err := e.body.Handle(oturum(kullanici), &command.UpdateBodyRequest{
		ID:   id,
		Body: anGovde(anYazi("Aggregate", anIsaret(anID1))),
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if ids := domain.AnnotationIDsInBody(got.Body); len(ids) != 0 {
		t.Errorf("ipliği olmayan işaret gövdede kaldı: %v", ids)
	}
	if !strings.Contains(domain.PlainText(got.Body), "Aggregate") {
		t.Errorf("metin kayboldu: %q", domain.PlainText(got.Body))
	}
}

func TestBodySaveRejectsOverlappingMarks(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	// İSTEMCİYE GÜVENİLMİYOR: editör kesişmeyi engelliyor ama o bir
	// arayüz kuralı, elle kurulmuş istek onu atlar.
	_, err := e.body.Handle(oturum(kullanici), &command.UpdateBodyRequest{
		ID:   id,
		Body: anGovde(anYazi("Aggregate", anIsaret(anID1), anIsaret(anID2))),
	})
	wantCode(t, err, "annotation.overlap")
}

func TestBodySaveRejectsSplitMark(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	_, err := e.body.Handle(oturum(kullanici), &command.UpdateBodyRequest{
		ID: id,
		Body: anGovde(
			anYazi("ilk", anIsaret(anID1)),
			anYazi(" arada "),
			anYazi("son", anIsaret(anID1)),
		),
	})
	wantCode(t, err, "annotation.split")
}

func TestBodySaveOnAnotherAccountsNoteIsNotFound(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	// Başka hesap: "yok" ile "senin değil" AYIRT EDİLMİYOR (ADR-0012).
	_, err := e.body.Handle(oturum("baska-hesap"), &command.UpdateBodyRequest{
		ID: id, Body: domain.DocumentFromText("ele geçirme"),
	})
	wantCode(t, err, "note.not_found")
}

// --- Not açılırken statü seçilebiliyor ---

func TestCreateNoteDefaultsToToRead(t *testing.T) {
	// STATÜ GÖNDERİLMEZSE Okunacaklar. Eski istemci bu alanı hiç
	// göndermiyor ve göndermeyen her istek eskisi gibi çalışıyor —
	// göç gerekmiyor.
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")

	got, err := e.create.Handle(oturum(kullanici),
		&command.CreateNoteRequest{TopicID: baslik, Title: "Deneme"})
	if err != nil {
		t.Fatalf("açılamadı: %v", err)
	}
	if got.Status != string(domain.StatusToRead) {
		t.Fatalf("statü %q, Okunacaklar beklenirdi", got.Status)
	}
}

func TestCreateNoteUsesTheGivenStatus(t *testing.T) {
	// Kullanıcıların bir kısmı notu "okunmayacak" olarak açıyor ve
	// her seferinde açıp statüsünü değiştirmek zorunda kalıyordu.
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")

	for _, s := range []domain.ReadingStatus{
		domain.StatusToReread,
		domain.StatusRead,
		domain.StatusWontRead,
	} {
		got, err := e.create.Handle(oturum(kullanici),
			&command.CreateNoteRequest{
				TopicID: baslik, Title: "Deneme", Status: string(s)})
		if err != nil {
			t.Fatalf("%s: açılamadı: %v", s, err)
		}
		if got.Status != string(s) {
			t.Fatalf("statü %q, %q beklenirdi", got.Status, s)
		}
	}
}

func TestCreateNoteRejectsAnUnknownStatus(t *testing.T) {
	// TANINMAYAN DEĞER REDDEDİLİYOR, sessizce düzeltilmiyor: başka
	// bir statüye yazmak kullanıcının istemediği yere not koymak
	// olurdu.
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")

	_, err := e.create.Handle(oturum(kullanici),
		&command.CreateNoteRequest{
			TopicID: baslik, Title: "Deneme", Status: "uydurma"})
	wantCode(t, err, "note.status_invalid")
}

func TestCreateNoteTreatsBlankStatusAsDefault(t *testing.T) {
	// Yalnız boşluktan oluşan değer de "verilmedi" sayılıyor.
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")

	got, err := e.create.Handle(oturum(kullanici),
		&command.CreateNoteRequest{
			TopicID: baslik, Title: "Deneme", Status: "   "})
	if err != nil {
		t.Fatalf("açılamadı: %v", err)
	}
	if got.Status != string(domain.StatusToRead) {
		t.Fatalf("statü %q", got.Status)
	}
}
