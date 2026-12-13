// Yeniden adlandırma use case'inin testleri.

package command_test

import (
	"context"
	"testing"

	"smartnots/modules/notes/internal/application/command"
)

// TestRenameChangesOnlyTheName, adın değiştiğini ama yerin ve alt
// konu başlıklarının değişmediğini doğrular.
func TestRenameChangesOnlyTheName(t *testing.T) {
	e := kur()

	yazilim := e.addTopic(t, kullanici, "", "Yazılım")
	mimari := e.addTopic(t, kullanici, yazilim, "Mimari", yazilim)
	ddd := e.addTopic(t, kullanici, mimari, "DDD", yazilim, mimari)

	got, err := e.rename.Handle(oturum(kullanici), &command.RenameTopicRequest{
		ID:   mimari,
		Name: "Yazılım Mimarisi",
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if got.Name != "Yazılım Mimarisi" {
		t.Errorf("ad %q", got.Name)
	}
	if got.ParentID != yazilim {
		t.Errorf("üst başlık %q, beklenen %q", got.ParentID, yazilim)
	}

	row := e.topics.rows[mimari]
	if row.ParentID != yazilim {
		t.Errorf("kayıttaki üst başlık değişti: %q", row.ParentID)
	}
	if len(row.Path) != 1 || row.Path[0] != yazilim {
		t.Errorf("ata zinciri değişti: %v", row.Path)
	}

	// Alt başlık yerinde kalmalı.
	alt := e.topics.rows[ddd]
	if alt.ParentID != mimari {
		t.Errorf("alt başlığın üstü değişti: %q", alt.ParentID)
	}
	if alt.Name != "DDD" {
		t.Errorf("alt başlığın adı değişti: %q", alt.Name)
	}
}

// TestRenameTrimsTheName, yeni adın kırpıldığını doğrular.
func TestRenameTrimsTheName(t *testing.T) {
	e := kur()

	id := e.addTopic(t, kullanici, "", "Yazılım")

	got, err := e.rename.Handle(oturum(kullanici), &command.RenameTopicRequest{
		ID:   id,
		Name: "  Yazılım Mühendisliği  ",
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}
	if got.Name != "Yazılım Mühendisliği" {
		t.Errorf("ad %q", got.Name)
	}
}

// TestRenameRejectsInvalidName, geçersiz adın reddedildiğini ve kaydın
// değişmediğini doğrular.
func TestRenameRejectsInvalidName(t *testing.T) {
	e := kur()

	id := e.addTopic(t, kullanici, "", "Yazılım")

	_, err := e.rename.Handle(oturum(kullanici), &command.RenameTopicRequest{
		ID:   id,
		Name: "   ",
	})
	wantCode(t, err, "topic.name_invalid")

	if e.topics.rows[id].Name != "Yazılım" {
		t.Errorf("ad değişti: %q", e.topics.rows[id].Name)
	}
}

// TestRenameToASiblingNameIsRejected, aynı üst altındaki başka bir
// konu başlığının adına çevirmenin reddedildiğini doğrular.
func TestRenameToASiblingNameIsRejected(t *testing.T) {
	e := kur()

	yazilim := e.addTopic(t, kullanici, "", "Yazılım")
	e.addTopic(t, kullanici, yazilim, "Mimari", yazilim)
	go_ := e.addTopic(t, kullanici, yazilim, "Go", yazilim)

	_, err := e.rename.Handle(oturum(kullanici), &command.RenameTopicRequest{
		ID:   go_,
		Name: "Mimari",
	})
	wantCode(t, err, "topic.name_taken")

	if e.topics.rows[go_].Name != "Go" {
		t.Errorf("ad değişti: %q", e.topics.rows[go_].Name)
	}
}

// TestRenameToItsOwnNameIsAllowed, konu başlığının kendi adına yeniden
// adlandırılabildiğini doğrular.
//
// Tekillik kontrolü konu başlığının KENDİSİNİ dışarıda bırakmak zorunda; yoksa
// kullanıcı adın başındaki boşluğu silmek için bile kaydı değiştiremezdi.
func TestRenameToItsOwnNameIsAllowed(t *testing.T) {
	e := kur()

	id := e.addTopic(t, kullanici, "", "Yazılım")

	if _, err := e.rename.Handle(oturum(kullanici),
		&command.RenameTopicRequest{ID: id, Name: "Yazılım"}); err != nil {
		t.Errorf("kendi adına yeniden adlandırma reddedildi: %v", err)
	}
}

// TestRenameOfAnotherAccountIsRejected, başka hesabın konu başlığının
// adlandırılamadığını doğrular.
func TestRenameOfAnotherAccountIsRejected(t *testing.T) {
	e := kur()

	baskasinin := e.addTopic(t, digeri, "", "Yazılım")

	_, err := e.rename.Handle(oturum(kullanici), &command.RenameTopicRequest{
		ID:   baskasinin,
		Name: "Ele geçirildi",
	})
	wantCode(t, err, "topic.not_found")

	if e.topics.rows[baskasinin].Name != "Yazılım" {
		t.Errorf("başka hesabın konu başlığını değişti: %q",
			e.topics.rows[baskasinin].Name)
	}
}

// TestRenameOfMissingTopicIsRejected, var olmayan konu başlığının
// adlandırılamadığını doğrular.
func TestRenameOfMissingTopicIsRejected(t *testing.T) {
	e := kur()

	_, err := e.rename.Handle(oturum(kullanici), &command.RenameTopicRequest{
		ID:   "olmayan",
		Name: "Yeni",
	})
	wantCode(t, err, "topic.not_found")
}

// TestRenameWithoutSessionIsRejected, oturumsuz isteğin reddedildiğini
// doğrular.
func TestRenameWithoutSessionIsRejected(t *testing.T) {
	e := kur()

	id := e.addTopic(t, kullanici, "", "Yazılım")

	_, err := e.rename.Handle(context.Background(),
		&command.RenameTopicRequest{ID: id, Name: "Yeni"})
	wantCode(t, err, "auth.no_session")

	if e.topics.rows[id].Name != "Yazılım" {
		t.Errorf("oturumsuz istek adı değiştirdi")
	}
}
