// ROL:     DRIVING ADAPTER
//          Dil notu uçlarının testleri: yapıştırmanın form halkasına
//          dönmesi, tanınmayan metnin reddedilmesi, düzen ve parça
//          sırası uçları.
// KALIP:   -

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
func dilNotuGovdesi(t *testing.T, kayitlar ...map[string]string) string {
	t.Helper()

	ic := map[string]any{
		"text":        "aggregate is a cluster of domain objects",
		"translation": "alan nesnelerinin bir kümesidir",
		"meaning":     "Bir sınır içinde tutulan nesneler bütünü.",
	}
	if len(kayitlar) > 0 {
		ic["entries"] = kayitlar
	}

	icJSON, err := json.Marshal(ic)
	if err != nil {
		t.Fatalf("test kurgusu: iç JSON kurulamadı: %v", err)
	}

	govde, err := json.Marshal(map[string]string{
		"schemaId": domain.SchemaSentence,
		"pasted":   "İşte açıklaması, altında JSON:\n\n```json\n" + string(icJSON) + "\n```",
	})
	if err != nil {
		t.Fatalf("test kurgusu: istek gövdesi kurulamadı: %v", err)
	}
	return string(govde)
}

// kayit, `pasted` içindeki tek bir soru-cevap kaydı.
func kayit(baslik, soru, cevap string) map[string]string {
	return map[string]string{"title": baslik, "question": soru, "answer": cevap}
}

// aciklamaAc, uçtan bir açıklama açıp kimliğini döner.
func aciklamaAc(t *testing.T, app *fiber.App, noteID string) string {
	t.Helper()

	_, govde := istek(t, app, http.MethodPost,
		"/api/v1/notes/"+noteID+"/annotations",
		`{"selectedText":"aggregate is a cluster"}`)

	anots, _ := govde["annotations"].([]any)
	if len(anots) == 0 {
		t.Fatal("test kurgusu: açıklama açılamadı")
	}
	ilk, _ := anots[0].(map[string]any)
	id, _ := ilk["id"].(string)
	if id == "" {
		t.Fatalf("açıklama kimliği yok: %v", ilk)
	}
	return id
}

// dilNotuAlani, yanıttaki ilk açıklamanın dil notunu döner.
func dilNotuAlani(t *testing.T, govde map[string]any) map[string]any {
	t.Helper()

	anots, _ := govde["annotations"].([]any)
	if len(anots) == 0 {
		t.Fatalf("yanıt açıklama taşımıyor: %v", govde)
	}
	ilk, _ := anots[0].(map[string]any)
	turns, _ := ilk["turns"].([]any)
	for _, h := range turns {
		halka, _ := h.(map[string]any)
		if halka["kind"] != domain.TurnKindForm {
			continue
		}
		form, _ := halka["form"].(map[string]any)
		if form == nil {
			t.Fatalf("dil notu halkası form taşımıyor: %v", halka)
		}
		form["__turnId"] = halka["id"]
		return form
	}
	t.Fatalf("yanıtta dil notu yok: %v", ilk)
	return nil
}

func TestLanguageNoteRouteStoresAndReturnsTheForm(t *testing.T) {
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	id := notes.ekle(kullanici, baslik, "Not", domain.StatusToRead)
	anotID := aciklamaAc(t, app, id)

	yol := "/api/v1/notes/" + id + "/annotations/" + anotID + "/form"

	// PUT, POST DEĞİL: bir açıklamada en fazla bir dil notu var.
	kod, govde := istek(t, app, http.MethodPut, yol,
		dilNotuGovdesi(t, kayit("of edatı", "neden of alıyor", "ilgi kurar")))
	if kod != http.StatusOK {
		t.Fatalf("durum %d, beklenen 200 (gövde: %v)", kod, govde)
	}

	form := dilNotuAlani(t, govde)
	if form["text"] != "aggregate is a cluster of domain objects" {
		t.Errorf("İngilizce metin: %v", form["text"])
	}
	if form["schemaId"] != domain.SchemaSentence {
		t.Errorf("şema: %v", form["schemaId"])
	}

	// Varsayılan alan sırası da yanıtta: istemci çizimi buna göre
	// yapıyor ve kendi varsayımını kurmak zorunda kalmıyor.
	sira, _ := form["fieldOrder"].([]any)
	if len(sira) != 3 || sira[0] != domain.FieldText {
		t.Errorf("alan sırası: %v", sira)
	}

	kayitlar, _ := form["entries"].([]any)
	if len(kayitlar) != 1 {
		t.Fatalf("kayıt sayısı: %d", len(kayitlar))
	}
	k, _ := kayitlar[0].(map[string]any)
	if k["question"] != "neden of alıyor" {
		t.Errorf("kaydın sorusu: %v", k["question"])
	}
}

func TestUnrecognizedPasteReturns400WithTheRightCode(t *testing.T) {
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	id := notes.ekle(kullanici, baslik, "Not", domain.StatusToRead)
	anotID := aciklamaAc(t, app, id)

	kod, govde := istek(t, app, http.MethodPut,
		"/api/v1/notes/"+id+"/annotations/"+anotID+"/form",
		`{"schemaId":"sentence","pasted":"Bu cümle şunu anlatıyor."}`)

	if kod != http.StatusBadRequest {
		t.Fatalf("durum %d, beklenen 400 (gövde: %v)", kod, govde)
	}
	if govde["code"] != "annotation.paste_unrecognized" {
		t.Errorf("hata kodu %v", govde["code"])
	}
}

func TestLayoutAndPartOrderRoutesAreRegistered(t *testing.T) {
	app, topics, notes := notUygulama(t)
	baslik := baslikAc(t, topics, "Yazılım")
	id := notes.ekle(kullanici, baslik, "Not", domain.StatusToRead)
	anotID := aciklamaAc(t, app, id)

	temel := "/api/v1/notes/" + id + "/annotations/" + anotID

	_, govde := istek(t, app, http.MethodPut, temel+"/form",
		dilNotuGovdesi(t, kayit("", "duran soru", "cevap")))
	form := dilNotuAlani(t, govde)
	turnID, _ := form["__turnId"].(string)

	// Formun düzeni: alan sırası ve gruplar BİRLİKTE.
	kod, govde := istek(t, app, http.MethodPut,
		temel+"/turns/"+turnID+"/layout",
		`{"fieldOrder":["meaning","text"],`+
			`"groups":[{"title":"Gramer","questions":["duran soru"]}]}`)
	if kod != http.StatusOK {
		t.Fatalf("düzen durumu %d, beklenen 200 (gövde: %v)", kod, govde)
	}
	form = dilNotuAlani(t, govde)
	sira, _ := form["fieldOrder"].([]any)
	if len(sira) == 0 || sira[0] != domain.FieldMeaning {
		t.Errorf("alan sırası yazılmadı: %v", sira)
	}
	gruplar, _ := form["groups"].([]any)
	if len(gruplar) != 1 {
		t.Errorf("gruplar yazılmadı: %v", gruplar)
	}

	// İpliğin parça sırası.
	kod, govde = istek(t, app, http.MethodPut, temel+"/part-order",
		`{"partOrder":["form","tags"]}`)
	if kod != http.StatusOK {
		t.Fatalf("parça sırası durumu %d, beklenen 200 (gövde: %v)", kod, govde)
	}

	anots, _ := govde["annotations"].([]any)
	ilk, _ := anots[0].(map[string]any)
	parcalar, _ := ilk["partOrder"].([]any)
	if len(parcalar) != 3 || parcalar[0] != domain.PartForm {
		t.Errorf("parça sırası: %v", parcalar)
	}
}
