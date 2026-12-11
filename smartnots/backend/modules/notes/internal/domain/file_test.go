// ROL:     DOMAIN
//          Resim kurallarının testleri.
// KALIP:   -

package domain_test

import (
	"testing"

	"smartnots/modules/notes/internal/domain"
)

// TestSniffReadsTypeFromContent, tipin dosyanın İÇERİĞİNDEN okunduğunu
// doğrular.
//
// İstemcinin söylediğine bakılsaydı bir betik dosyası `image/png` diye
// gönderilip diske yazılabilirdi.
func TestSniffReadsTypeFromContent(t *testing.T) {
	durumlar := []struct {
		ad      string
		bas     []byte
		beklgen string
	}{
		{"png", []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0, 0}, domain.MimePNG},
		{"jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0, 0, 0}, domain.MimeJPEG},
		{"gif87", []byte("GIF87a....."), domain.MimeGIF},
		{"gif89", []byte("GIF89a....."), domain.MimeGIF},
		{"webp", []byte("RIFF\x00\x00\x00\x00WEBPVP8 "), domain.MimeWEBP},

		{"düz metin", []byte("merhaba dünya"), ""},
		{"boş", []byte{}, ""},
		{"kısa", []byte{0x89, 'P'}, ""},

		// SVG bir resim değil, içinde betik çalıştırabilen bir belge.
		{"svg", []byte("<svg xmlns=\"http://www.w3.org/2000/svg\">"), ""},

		// PNG imzası taşıyan ama WEBP gibi görünmeye çalışan bayt dizisi.
		{"sahte webp", []byte("RIFF\x00\x00\x00\x00WAVEfmt "), ""},
	}

	for _, d := range durumlar {
		t.Run(d.ad, func(t *testing.T) {
			if got := domain.SniffImageMime(d.bas); got != d.beklgen {
				t.Errorf("tip %q, beklenen %q", got, d.beklgen)
			}
		})
	}
}

// TestSrcRoundTrip, adresin üretilip geri okunabildiğini doğrular.
func TestSrcRoundTrip(t *testing.T) {
	id := "6512a1b2c3d4e5f6a7b8c9d0"

	src := domain.FileSrc(id)
	if got := domain.FileIDFromSrc(src); got != id {
		t.Errorf("kimlik %q, beklenen %q", got, id)
	}
}

// TestForeignSrcIsRejected, BİZİM ucumuza ait olmayan adresin
// reddedildiğini doğrular.
//
// Kabul edilseydi beyaz liste hotlink'e açılırdı: sunucu
// `<img src="https://baskasite/takip.gif">` taşıyan bir gövdeyi kabul
// eder ve her not açılışında o siteye istek giderdi (ADR-0020).
func TestForeignSrcIsRejected(t *testing.T) {
	kotu := []string{
		"https://baskasite.com/takip.gif",
		"http://localhost/api/v1/files/6512a1b2c3d4e5f6a7b8c9d0",
		"//baskasite.com/x.png",
		"/api/v1/files/../../etc/passwd",
		"/api/v1/files/KISA",
		"/api/v1/files/6512a1b2c3d4e5f6a7b8c9d0x",
		"/api/v1/files/",
		"data:image/png;base64,AAAA",
		"",
	}

	for _, k := range kotu {
		if got := domain.FileIDFromSrc(k); got != "" {
			t.Errorf("%q kabul edildi (kimlik %q) — reddedilmeliydi", k, got)
		}
	}
}

// TestSanitizeDropsForeignImage, gövde kaydında dış adresli resmin
// düştüğünü doğrular.
//
// Bu, beyaz listenin hotlink'e açılmasını engelleyen son durak:
// istemci bir şekilde böyle bir düğüm gönderse bile kaydedilmiyor.
func TestSanitizeDropsForeignImage(t *testing.T) {
	bizim := domain.FileSrc("6512a1b2c3d4e5f6a7b8c9d0")

	d := domain.Document{
		Type: "doc",
		Content: []domain.Node{
			{Type: "image", Attrs: &domain.NodeAttrs{Src: "https://baskasite/x.png"}},
			{Type: "image", Attrs: &domain.NodeAttrs{Src: bizim, Alt: "şema"}},
			{Type: "image"},
		},
	}

	temiz, err := domain.SanitizeDocument(d)
	if err != nil {
		t.Fatalf("temizlenemedi: %v", err)
	}

	if len(temiz.Content) != 1 {
		t.Fatalf("%d düğüm kaldı, beklenen 1", len(temiz.Content))
	}
	if temiz.Content[0].Attrs.Src != bizim {
		t.Errorf("kalan adres %q, beklenen %q", temiz.Content[0].Attrs.Src, bizim)
	}
	if temiz.Content[0].Attrs.Alt != "şema" {
		t.Errorf("alt metin kayboldu: %q", temiz.Content[0].Attrs.Alt)
	}
}

// TestExtensionComesFromType, uzantının İSTEMCİDEN GELEN dosya adından
// değil, okunan tipten üretildiğini doğrular.
func TestExtensionComesFromType(t *testing.T) {
	if domain.ExtensionFor(domain.MimePNG) != ".png" {
		t.Error("png uzantısı yanlış")
	}
	if domain.ExtensionFor("application/x-sh") != "" {
		t.Error("tanınmayan tip için uzantı üretildi")
	}
}

// TestImageWidthIsValidated, genişliğin aralık dışındaysa düştüğünü
// doğrular.
//
// Kırpmak yerine düşürmek: aralığın dışında bir değer gönderen istemci
// zaten bozuk, onun sayısını "düzeltmek" uydurma bir boyut üretmek
// olurdu. Nitelik düşünce resim varsayılan boyutta çiziliyor.
func TestImageWidthIsValidated(t *testing.T) {
	bizim := domain.FileSrc("6512a1b2c3d4e5f6a7b8c9d0")

	durumlar := []struct {
		ad      string
		genis   int
		beklgen int
	}{
		{"alt sınır", domain.MinImageWidth, domain.MinImageWidth},
		{"üst sınır", domain.MaxImageWidth, domain.MaxImageWidth},
		{"ortada", 50, 50},

		{"sıfır", 0, 0},
		{"negatif", -20, 0},
		{"çok küçük", domain.MinImageWidth - 1, 0},
		{"çok büyük", domain.MaxImageWidth + 1, 0},
		{"saçma", 100000, 0},
	}

	for _, d := range durumlar {
		t.Run(d.ad, func(t *testing.T) {
			temiz, err := domain.SanitizeDocument(domain.Document{
				Type: "doc",
				Content: []domain.Node{{
					Type:  "image",
					Attrs: &domain.NodeAttrs{Src: bizim, Width: d.genis},
				}},
			})
			if err != nil {
				t.Fatalf("temizlenemedi: %v", err)
			}
			if len(temiz.Content) != 1 {
				t.Fatalf("resim düştü")
			}

			got := 0
			if temiz.Content[0].Attrs != nil {
				got = temiz.Content[0].Attrs.Width
			}
			if got != d.beklgen {
				t.Errorf("genişlik %d, beklenen %d", got, d.beklgen)
			}
		})
	}
}

// TestImageAlignmentSurvives, resmin hizasının kaydedildiğini doğrular.
//
// Hizalama resme ÖZEL bir nitelik değil: metin hizalamasının aynısı.
// Ayrı bir nitelik uydurmak, aynı şeyi iki yerde doğrulamak olurdu.
func TestImageAlignmentSurvives(t *testing.T) {
	bizim := domain.FileSrc("6512a1b2c3d4e5f6a7b8c9d0")

	for _, hiza := range []string{"left", "center", "right"} {
		temiz, err := domain.SanitizeDocument(domain.Document{
			Type: "doc",
			Content: []domain.Node{{
				Type:  "image",
				Attrs: &domain.NodeAttrs{Src: bizim, TextAlign: hiza},
			}},
		})
		if err != nil {
			t.Fatalf("temizlenemedi: %v", err)
		}
		if temiz.Content[0].Attrs.TextAlign != hiza {
			t.Errorf("hiza %q, beklenen %q",
				temiz.Content[0].Attrs.TextAlign, hiza)
		}
	}

	// Tanınmayan hiza DÜŞÜYOR.
	temiz, _ := domain.SanitizeDocument(domain.Document{
		Type: "doc",
		Content: []domain.Node{{
			Type:  "image",
			Attrs: &domain.NodeAttrs{Src: bizim, TextAlign: "float:left"},
		}},
	})
	if temiz.Content[0].Attrs.TextAlign != "" {
		t.Error("tanınmayan hiza kabul edildi")
	}
}
