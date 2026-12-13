// Dil notu uçlarının testleri: yapıştırmanın form halkasına
// dönmesi, tanınmayan metnin reddedilmesi, düzen ve parça
// sırası uçları.

package api_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"

	"smartnots/modules/notes/internal/domain"
)

// dilNotuGovdesi, uca gönderilen istek gövdesi.
//
// İÇ İÇE JSON ELLE KURULMUYOR. `pasted` alanı bir JSON metni TAŞIYOR,
// yani dizgenin içinde ikinci bir JSON var. Elle tırnak kaçırmak tek
// karakterde bozuluyor ve hata "istek gövdesi okunamadı" diye çıkıp
// testin neyi sınadığını gizliyor; `json.Marshal` bu sınıfı kapatıyor.
func languageNoteBody(t *testing.T, entries ...map[string]string) string {
	t.Helper()

	ic := map[string]any{
		"text":        "aggregate is a cluster of domain objects",
		"translation": "alan nesnelerinin bir kümesidir",
		"meaning":     "Bir sınır içinde tutulan nesneler bütünü.",
	}
	if len(entries) > 0 {
		ic["entries"] = entries
	}

	icJSON, err := json.Marshal(ic)
	if err != nil {
		t.Fatalf("test kurgusu: iç JSON kurulamadı: %v", err)
	}

	body, err := json.Marshal(map[string]string{
		"schemaId": domain.SchemaSentence,
		"pasted":   "İşte açıklaması, altında JSON:\n\n```json\n" + string(icJSON) + "\n```",
	})
	if err != nil {
		t.Fatalf("test kurgusu: istek gövdesi kurulamadı: %v", err)
	}
	return string(body)
}

// kayit, `pasted` içindeki tek bir soru-cevap kaydı.
func entry(title, question, answer string) map[string]string {
	return map[string]string{"title": title, "question": question, "answer": answer}
}

// aciklamaAc, uçtan bir açıklama açıp kimliğini döner.
func openAnnotation(t *testing.T, app *fiber.App, noteID string) string {
	t.Helper()

	_, body := req(t, app, http.MethodPost,
		"/api/v1/notes/"+noteID+"/annotations",
		`{"selectedText":"aggregate is a cluster"}`)

	anots, _ := body["annotations"].([]any)
	if len(anots) == 0 {
		t.Fatal("test kurgusu: açıklama açılamadı")
	}
	first, _ := anots[0].(map[string]any)
	id, _ := first["id"].(string)
	if id == "" {
		t.Fatalf("açıklama kimliği yok: %v", first)
	}
	return id
}

// dilNotuAlani, yanıttaki ilk açıklamanın dil notunu döner.
func languageNoteField(t *testing.T, body map[string]any) map[string]any {
	t.Helper()

	anots, _ := body["annotations"].([]any)
	if len(anots) == 0 {
		t.Fatalf("yanıt açıklama taşımıyor: %v", body)
	}
	first, _ := anots[0].(map[string]any)
	turns, _ := first["turns"].([]any)
	for _, h := range turns {
		turn, _ := h.(map[string]any)
		if turn["kind"] != domain.TurnKindForm {
			continue
		}
		form, _ := turn["form"].(map[string]any)
		if form == nil {
			t.Fatalf("dil notu halkası form taşımıyor: %v", turn)
		}
		form["__turnId"] = turn["id"]
		return form
	}
	t.Fatalf("yanıtta dil notu yok: %v", first)
	return nil
}

func TestLanguageNoteRouteStoresAndReturnsTheForm(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	id := notes.ekle(kullanici, title, "Not", domain.StatusToRead)
	anotID := openAnnotation(t, app, id)

	path := "/api/v1/notes/" + id + "/annotations/" + anotID + "/form"

	// PUT, POST DEĞİL: bir açıklamada en fazla bir dil notu var.
	code, body := req(t, app, http.MethodPut, path,
		languageNoteBody(t, entry("of edatı", "neden of alıyor", "ilgi kurar")))
	if code != http.StatusOK {
		t.Fatalf("durum %d, beklenen 200 (gövde: %v)", code, body)
	}

	form := languageNoteField(t, body)
	if form["text"] != "aggregate is a cluster of domain objects" {
		t.Errorf("İngilizce metin: %v", form["text"])
	}
	if form["schemaId"] != domain.SchemaSentence {
		t.Errorf("şema: %v", form["schemaId"])
	}

	// Varsayılan alan sırası da yanıtta: istemci çizimi buna göre
	// yapıyor ve kendi varsayımını kurmak zorunda kalmıyor.
	order, _ := form["fieldOrder"].([]any)
	if len(order) != 3 || order[0] != domain.FieldText {
		t.Errorf("alan sırası: %v", order)
	}

	entries, _ := form["entries"].([]any)
	if len(entries) != 1 {
		t.Fatalf("kayıt sayısı: %d", len(entries))
	}
	k, _ := entries[0].(map[string]any)
	if k["question"] != "neden of alıyor" {
		t.Errorf("kaydın sorusu: %v", k["question"])
	}
}

func TestUnrecognizedPasteReturns400WithTheRightCode(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	id := notes.ekle(kullanici, title, "Not", domain.StatusToRead)
	anotID := openAnnotation(t, app, id)

	code, body := req(t, app, http.MethodPut,
		"/api/v1/notes/"+id+"/annotations/"+anotID+"/form",
		`{"schemaId":"sentence","pasted":"Bu cümle şunu anlatıyor."}`)

	if code != http.StatusBadRequest {
		t.Fatalf("durum %d, beklenen 400 (gövde: %v)", code, body)
	}
	if body["code"] != "annotation.paste_unrecognized" {
		t.Errorf("hata kodu %v", body["code"])
	}
}

func TestLayoutAndPartOrderRoutesAreRegistered(t *testing.T) {
	app, topics, notes := notUygulama(t)
	title := openTopic(t, topics, "Yazılım")
	id := notes.ekle(kullanici, title, "Not", domain.StatusToRead)
	anotID := openAnnotation(t, app, id)

	base := "/api/v1/notes/" + id + "/annotations/" + anotID

	_, body := req(t, app, http.MethodPut, base+"/form",
		languageNoteBody(t, entry("", "duran soru", "cevap")))
	form := languageNoteField(t, body)
	turnID, _ := form["__turnId"].(string)

	// Formun düzeni: alan sırası ve gruplar BİRLİKTE.
	code, body := req(t, app, http.MethodPut,
		base+"/turns/"+turnID+"/layout",
		`{"fieldOrder":["meaning","text"],`+
			`"groups":[{"title":"Gramer","questions":["duran soru"]}]}`)
	if code != http.StatusOK {
		t.Fatalf("düzen durumu %d, beklenen 200 (gövde: %v)", code, body)
	}
	form = languageNoteField(t, body)
	order, _ := form["fieldOrder"].([]any)
	if len(order) == 0 || order[0] != domain.FieldMeaning {
		t.Errorf("alan sırası yazılmadı: %v", order)
	}
	gruplar, _ := form["groups"].([]any)
	if len(gruplar) != 1 {
		t.Errorf("gruplar yazılmadı: %v", gruplar)
	}

	// İpliğin parça sırası.
	code, body = req(t, app, http.MethodPut, base+"/part-order",
		`{"partOrder":["form","tags"]}`)
	if code != http.StatusOK {
		t.Fatalf("parça sırası durumu %d, beklenen 200 (gövde: %v)", code, body)
	}

	anots, _ := body["annotations"].([]any)
	first, _ := anots[0].(map[string]any)
	parts, _ := first["partOrder"].([]any)
	if len(parts) != 3 || parts[0] != domain.PartForm {
		t.Errorf("parça sırası: %v", parts)
	}
}
