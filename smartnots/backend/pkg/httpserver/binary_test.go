// ROL:     DRIVING ADAPTER
//          Bayt taşıyan uçların testleri.
// KALIP:   -

package httpserver_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"smartnots/pkg/httpserver"
)

// sayanOkuyucu, kaç kere kapatıldığını sayan okuyucu.
//
// KAPANDIKTAN SONRA OKUNMUYOR ve bu testin can alıcı noktası.
// İlk hâli kapandıktan sonra da okunabiliyordu ve test gerçek hatayı
// kaçırdı: `os.File` kapandıktan sonra okunamıyor, yani sunucu
// dosyayı erken kapatınca istemciye BOŞ yanıt gidiyordu — tarayıcıda
// "kırık resim" olarak görünen şey buydu.
type sayanOkuyucu struct {
	r *bytes.Reader

	mu      sync.Mutex
	kapandi int
}

func (s *sayanOkuyucu) Read(p []byte) (int, error) {
	s.mu.Lock()
	kapali := s.kapandi > 0
	s.mu.Unlock()

	if kapali {
		return 0, errKapali
	}
	return s.r.Read(p)
}

func (s *sayanOkuyucu) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.kapandi++
	return nil
}

var errKapali = errors.New("kapalı dosyadan okuma")

type blobHandler struct {
	r    io.ReadCloser
	mime string
	size int64
}

func (h blobHandler) Handle(
	_ context.Context, _ *struct{},
) (io.ReadCloser, string, int64, error) {
	return h.r, h.mime, h.size, nil
}

// TestServeBlobSendsTheWholeFile, dosyanın TAMAMININ yanıta gittiğini
// doğrular.
//
// NİÇİN AYRI TEST: handler dosyayı AÇIK döndürüyor ve kapatmanın ne
// zaman olacağı kritik. Kenar dosyayı handler döner dönmez kapatırsa,
// gövde daha yazılmadan kapanmış olur ve istemciye BOŞ yanıt gider —
// tarayıcıda "kırık resim" olarak görünür.
func TestServeBlobSendsTheWholeFile(t *testing.T) {
	govde := bytes.Repeat([]byte{0x89, 'P', 'N', 'G'}, 4096)
	okuyucu := &sayanOkuyucu{r: bytes.NewReader(govde)}

	app := fiber.New()
	app.Get("/f", httpserver.ServeBlob(
		blobHandler{r: okuyucu, mime: "image/png", size: int64(len(govde))},
		2*time.Second,
	))

	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/f", nil))
	if err != nil {
		t.Fatalf("istek koşulamadı: %v", err)
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("durum %d, beklenen 200", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); ct != "image/png" {
		t.Errorf("tip %q, beklenen image/png", ct)
	}

	gelen, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("yanıt okunamadı: %v", err)
	}

	if len(gelen) != len(govde) {
		t.Fatalf("%d bayt geldi, beklenen %d — dosya yarıda kesildi",
			len(gelen), len(govde))
	}
	if !bytes.Equal(gelen, govde) {
		t.Error("gelen baytlar gönderilenle aynı değil")
	}
}

// TestServeBlobClosesTheFileExactlyOnce, dosyanın BİR KERE kapandığını
// doğrular.
//
// İki kere kapatmak bazı okuyucularda hata veriyor; hiç kapatmamak ise
// açık dosya tanıtıcısı sızdırıyor ve işletim sisteminin sınırı dolunca
// sunucu hiçbir dosyayı açamaz hâle geliyor.
func TestServeBlobClosesTheFileExactlyOnce(t *testing.T) {
	govde := []byte("0123456789")
	okuyucu := &sayanOkuyucu{r: bytes.NewReader(govde)}

	app := fiber.New()
	app.Get("/f", httpserver.ServeBlob(
		blobHandler{r: okuyucu, mime: "image/png", size: int64(len(govde))},
		2*time.Second,
	))

	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/f", nil))
	if err != nil {
		t.Fatalf("istek koşulamadı: %v", err)
	}
	_, _ = io.ReadAll(res.Body)
	_ = res.Body.Close()

	okuyucu.mu.Lock()
	defer okuyucu.mu.Unlock()
	if okuyucu.kapandi != 1 {
		t.Errorf("dosya %d kere kapatıldı, beklenen 1", okuyucu.kapandi)
	}
}
