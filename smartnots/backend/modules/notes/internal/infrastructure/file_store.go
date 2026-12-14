// ROL:     DRIVEN ADAPTER
//          application/file_repository.go'daki FileStore outbound port'unu
//          diskle karşılar (ADR-0033).
// KALIP:   Adapter (GoF, yapısal)

package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/domain"
)

// DiskFileStore, dosyaları sunucunun diskinde saklar.
//
// KÖK BOŞ OLABİLİR: yapılandırılmamış kurulumda uygulama yine açılıyor
// ve yalnız yükleme ucu hata veriyor.
type DiskFileStore struct {
	root string
}

// NewDiskFileStore, depoyu kurar.
func NewDiskFileStore(root string) *DiskFileStore {
	return &DiskFileStore{root: root}
}

func (s *DiskFileStore) Available() bool { return s.root != "" }

// path, dosyanın tam yolunu üretir.
//
// YOLA KULLANICI YAZISI GİRMİYOR. İki parça da sunucunun ürettiği
// kimlik, uzantı da dosyanın İÇERİĞİNDEN okunan tipten geliyor. Not
// başlığı klasör adı olsaydı yol aşımının klasik kapısı açılırdı:
// başlık değişiyor, içinde `/` ve `..` olabiliyor (ADR-0033).
//
// Kimlikler yine de DOĞRULANIYOR. "Zaten biz ürettik" demek, bir gün
// başka bir çağıranın gelmeyeceğini varsaymak olurdu.
func (s *DiskFileStore) path(userID, fileID, ext string) (string, error) {
	if !s.Available() {
		return "", domain.ErrFileStoreUnavailable
	}
	if !domain.ValidFileID(fileID) || !safeID(userID) {
		return "", domain.ErrFileIDInvalid
	}
	if ext == "" {
		return "", domain.ErrFileTypeNotAllowed
	}

	return filepath.Join(s.root, userID, fileID+ext), nil
}

// safeID, kullanıcı kimliğinin yola girebilecek bir dize olup
// olmadığını söyler: yalnız onaltılık karakterler.
//
// Mongo'nun ObjectID'si zaten bu biçimde. Kontrol, kimliğin bir gün
// başka bir yerden gelmesi ihtimaline karşı.
func safeID(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') {
			continue
		}
		return false
	}
	return true
}

// Write, baytları diske yazar.
//
// ÖNCE GEÇİCİ ADA yazılıp sonra taşınıyor: yazma yarıda kalırsa
// (disk doldu, süreç öldü) hedef yolda yarım bir dosya kalmıyor.
// Yarım dosya en kötüsü — tarayıcı onu bozuk resim olarak çiziyor ve
// sebebi hiçbir yerde yazmıyor.
func (s *DiskFileStore) Write(
	ctx context.Context, userID, fileID, ext string, r io.Reader,
) (int64, error) {
	target, err := s.path(userID, fileID, ext)
	if err != nil {
		return 0, err
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return 0, fmt.Errorf("dosya klasörü açılamadı: %w", err)
	}

	tempPath := target + ".tmp"
	f, err := os.Create(tempPath)
	if err != nil {
		return 0, fmt.Errorf("dosya oluşturulamadı: %w", err)
	}

	n, copyErr := io.Copy(f, r)
	closeErr := f.Close()

	if copyErr != nil || closeErr != nil {
		_ = os.Remove(tempPath)
		if copyErr != nil {
			return 0, fmt.Errorf("dosya yazılamadı: %w", copyErr)
		}
		return 0, fmt.Errorf("dosya kapatılamadı: %w", closeErr)
	}

	// İptal edilmiş istek için dosya bırakılmıyor.
	if err := ctx.Err(); err != nil {
		_ = os.Remove(tempPath)
		return 0, err
	}

	if err := os.Rename(tempPath, target); err != nil {
		_ = os.Remove(tempPath)
		return 0, fmt.Errorf("dosya yerine konamadı: %w", err)
	}

	return n, nil
}

// Open, dosyayı okumak için açar.
func (s *DiskFileStore) Open(
	_ context.Context, userID, fileID, ext string,
) (io.ReadCloser, error) {
	target, err := s.path(userID, fileID, ext)
	if err != nil {
		return nil, err
	}

	f, err := os.Open(target)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// KAYIT VAR AMA DOSYA YOK: künye Mongo'da duruyor, baytlar
			// diskte değil. Kullanıcıya "yok" demek doğru cevap —
			// elindeki kimlik bir şey açmıyor.
			return nil, domain.ErrFileNotFound
		}
		return nil, fmt.Errorf("dosya açılamadı: %w", err)
	}
	return f, nil
}

// Remove, dosyayı siler.
func (s *DiskFileStore) Remove(
	_ context.Context, userID, fileID, ext string,
) error {
	target, err := s.path(userID, fileID, ext)
	if err != nil {
		return err
	}

	if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("dosya silinemedi: %w", err)
	}
	return nil
}

// Arayüzün karşılandığı derleme anında kontrol ediliyor.
var _ application.FileStore = (*DiskFileStore)(nil)
