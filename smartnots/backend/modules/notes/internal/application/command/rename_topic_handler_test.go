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
	e := setup()

	software := e.addTopic(t, user, "", "Yazılım")
	architecture := e.addTopic(t, user, software, "Mimari", software)
	ddd := e.addTopic(t, user, architecture, "DDD", software, architecture)

	got, err := e.rename.Handle(session(user), &command.RenameTopicRequest{
		ID:   architecture,
		Name: "Yazılım Mimarisi",
	})
	if err != nil {
		t.Fatalf("beklenmeyen hata: %v", err)
	}

	if got.Name != "Yazılım Mimarisi" {
		t.Errorf("ad %q", got.Name)
	}
	if got.ParentID != software {
		t.Errorf("üst başlık %q, beklenen %q", got.ParentID, software)
	}

	row := e.topics.rows[architecture]
	if row.ParentID != software {
		t.Errorf("kayıttaki üst başlık değişti: %q", row.ParentID)
	}
	if len(row.Path) != 1 || row.Path[0] != software {
		t.Errorf("ata zinciri değişti: %v", row.Path)
	}

	// Alt başlık yerinde kalmalı.
	alt := e.topics.rows[ddd]
	if alt.ParentID != architecture {
		t.Errorf("alt başlığın üstü değişti: %q", alt.ParentID)
	}
	if alt.Name != "DDD" {
		t.Errorf("alt başlığın adı değişti: %q", alt.Name)
	}
}

// TestRenameTrimsTheName, yeni adın kırpıldığını doğrular.
func TestRenameTrimsTheName(t *testing.T) {
	e := setup()

	id := e.addTopic(t, user, "", "Yazılım")

	got, err := e.rename.Handle(session(user), &command.RenameTopicRequest{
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
	e := setup()

	id := e.addTopic(t, user, "", "Yazılım")

	_, err := e.rename.Handle(session(user), &command.RenameTopicRequest{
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
	e := setup()

	software := e.addTopic(t, user, "", "Yazılım")
	e.addTopic(t, user, software, "Mimari", software)
	go_ := e.addTopic(t, user, software, "Go", software)

	_, err := e.rename.Handle(session(user), &command.RenameTopicRequest{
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
	e := setup()

	id := e.addTopic(t, user, "", "Yazılım")

	if _, err := e.rename.Handle(session(user),
		&command.RenameTopicRequest{ID: id, Name: "Yazılım"}); err != nil {
		t.Errorf("kendi adına yeniden adlandırma reddedildi: %v", err)
	}
}

// TestRenameOfAnotherAccountIsRejected, başka hesabın konu başlığının
// adlandırılamadığını doğrular.
func TestRenameOfAnotherAccountIsRejected(t *testing.T) {
	e := setup()

	someoneElses := e.addTopic(t, theOther, "", "Yazılım")

	_, err := e.rename.Handle(session(user), &command.RenameTopicRequest{
		ID:   someoneElses,
		Name: "Ele geçirildi",
	})
	wantCode(t, err, "topic.not_found")

	if e.topics.rows[someoneElses].Name != "Yazılım" {
		t.Errorf("başka hesabın konu başlığını değişti: %q",
			e.topics.rows[someoneElses].Name)
	}
}

// TestRenameOfMissingTopicIsRejected, var olmayan konu başlığının
// adlandırılamadığını doğrular.
func TestRenameOfMissingTopicIsRejected(t *testing.T) {
	e := setup()

	_, err := e.rename.Handle(session(user), &command.RenameTopicRequest{
		ID:   "olmayan",
		Name: "Yeni",
	})
	wantCode(t, err, "topic.not_found")
}

// TestRenameWithoutSessionIsRejected, oturumsuz isteğin reddedildiğini
// doğrular.
func TestRenameWithoutSessionIsRejected(t *testing.T) {
	e := setup()

	id := e.addTopic(t, user, "", "Yazılım")

	_, err := e.rename.Handle(context.Background(),
		&command.RenameTopicRequest{ID: id, Name: "Yeni"})
	wantCode(t, err, "auth.no_session")

	if e.topics.rows[id].Name != "Yazılım" {
		t.Errorf("oturumsuz istek adı değiştirdi")
	}
}
