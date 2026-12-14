// Bayt taşıyan uçların testleri.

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

// countingReader, kaç kere kapatıldığını sayan okuyucu.
//
// KAPANDIKTAN SONRA OKUNMUYOR ve bu testin can alıcı noktası.
// İlk hâli kapandıktan sonra da okunabiliyordu ve test gerçek hatayı
// kaçırdı: `os.File` kapandıktan sonra okunamıyor, yani sunucu
// dosyayı erken kapatınca istemciye BOŞ yanıt gidiyordu — tarayıcıda
// "kırık resim" olarak görünen şey buydu.
type countingReader struct {
	r *bytes.Reader

	mu     sync.Mutex
	closed int
}

func (s *countingReader) Read(p []byte) (int, error) {
	s.mu.Lock()
	closed := s.closed > 0
	s.mu.Unlock()

	if closed {
		return 0, errClosed
	}
	return s.r.Read(p)
}

func (s *countingReader) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed++
	return nil
}

var errClosed = errors.New("kapalı dosyadan okuma")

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
	body := bytes.Repeat([]byte{0x89, 'P', 'N', 'G'}, 4096)
	reader := &countingReader{r: bytes.NewReader(body)}

	app := fiber.New()
	app.Get("/f", httpserver.ServeBlob(
		blobHandler{r: reader, mime: "image/png", size: int64(len(body))},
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

	incoming, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("yanıt okunamadı: %v", err)
	}

	if len(incoming) != len(body) {
		t.Fatalf("%d bayt geldi, beklenen %d — dosya yarıda kesildi",
			len(incoming), len(body))
	}
	if !bytes.Equal(incoming, body) {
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
	body := []byte("0123456789")
	reader := &countingReader{r: bytes.NewReader(body)}

	app := fiber.New()
	app.Get("/f", httpserver.ServeBlob(
		blobHandler{r: reader, mime: "image/png", size: int64(len(body))},
		2*time.Second,
	))

	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/f", nil))
	if err != nil {
		t.Fatalf("istek koşulamadı: %v", err)
	}
	_, _ = io.ReadAll(res.Body)
	_ = res.Body.Close()

	reader.mu.Lock()
	defer reader.mu.Unlock()
	if reader.closed != 1 {
		t.Errorf("dosya %d kere kapatıldı, beklenen 1", reader.closed)
	}
}
