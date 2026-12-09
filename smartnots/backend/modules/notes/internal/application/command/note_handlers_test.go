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
	// Statü ve gövde İSTEMCİDEN gelmiyor, sunucuda belirleniyor. Gelseydi
	// bir istemci hatası notu tanımsız bir statüye düşürebilirdi.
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

func TestSourceURLIsReplaced(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	got, err := e.source.Handle(oturum(kullanici), &command.UpdateSourceRequest{
		ID: id, SourceURL: "  https://example.com/yeni  ",
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.SourceURL != "https://example.com/yeni" {
		t.Errorf("kaynak linki %q", got.SourceURL)
	}
	if got.Status != string(domain.StatusToRead) {
		t.Errorf("link değişikliği statüyü değiştirdi: %q", got.Status)
	}
	if got.TopicID != baslik {
		t.Errorf("link değişikliği başlığı değiştirdi: %q", got.TopicID)
	}
	if got.Title != "Not" {
		t.Errorf("link değişikliği adı değiştirdi: %q", got.Title)
	}
}

func TestSourceURLCanBeCleared(t *testing.T) {
	// Boş dize GEÇERLİ: not açılırken de link zorunlu değildi, sonradan
	// zorunlu hâle gelmesi tutarsız olurdu.
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	got, err := e.source.Handle(oturum(kullanici), &command.UpdateSourceRequest{
		ID: id, SourceURL: "",
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.SourceURL != "" {
		t.Errorf("link temizlenmedi: %q", got.SourceURL)
	}
}

func TestDangerousSourceURLIsRejectedOnUpdate(t *testing.T) {
	// Not açarken reddedilen şema, güncellerken de reddedilmek zorunda:
	// yoksa yasak link ikinci istekte içeri girerdi.
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	for _, kotu := range []string{
		"javascript:alert(1)",
		"data:text/html,<script>",
		"file:///etc/passwd",
		"ftp://example.com/a",
	} {
		_, err := e.source.Handle(oturum(kullanici), &command.UpdateSourceRequest{
			ID: id, SourceURL: kotu,
		})
		wantCode(t, err, "note.source_url_invalid")
	}
}

func TestSourceURLOfAnotherAccountsNoteIsNotFound(t *testing.T) {
	e := notKur()
	baslik := e.baslik(t, kullanici, "Yazılım")
	id := e.not(t, kullanici, baslik, "Not", domain.StatusToRead)

	_, err := e.source.Handle(oturum(digeri), &command.UpdateSourceRequest{
		ID: id, SourceURL: "https://example.com/x",
	})
	wantCode(t, err, "note.not_found")
}
