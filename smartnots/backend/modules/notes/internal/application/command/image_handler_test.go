// ROL:     INBOUND PORT
//          Resim yükleme use case'inin testleri.
// KALIP:   -

package command_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"smartnots/modules/notes/internal/application"
	"smartnots/modules/notes/internal/application/command"
	"smartnots/modules/notes/internal/domain"
)

// PNG_BASI, geçerli bir PNG imzası.
var PNG_BASI = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}

// pngGovde, verilen uzunlukta geçerli imzalı bir PNG gövdesi üretir.
func pngGovde(uzunluk int) io.Reader {
	b := make([]byte, 0, uzunluk)
	b = append(b, PNG_BASI...)
	for len(b) < uzunluk {
		b = append(b, 0)
	}
	return bytes.NewReader(b[:uzunluk])
}

// ---- Sahteler ----

type fakeFiles struct {
	sira    int
	kayitli map[string]application.StoredFile
	hata    error
}

func newFakeFiles() *fakeFiles {
	return &fakeFiles{kayitli: map[string]application.StoredFile{}}
}

func (f *fakeFiles) NewID() string {
	f.sira++
	// 24 onaltılık karakter: gerçek kimliğin biçimi.
	return "6512a1b2c3d4e5f6a7b8c9" + string([]byte{'0' + byte(f.sira/10), '0' + byte(f.sira%10)})
}

func (f *fakeFiles) Create(_ context.Context, s application.StoredFile) error {
	if f.hata != nil {
		return f.hata
	}
	f.kayitli[s.ID] = s
	return nil
}

func (f *fakeFiles) FindByID(
	_ context.Context, userID, id string,
) (application.StoredFile, error) {
	s, ok := f.kayitli[id]
	if !ok || s.UserID != userID {
		// BULUNAMADI ile BAŞKASININ aynı cevap (ADR-0012).
		return application.StoredFile{}, domain.ErrFileNotFound
	}
	return s, nil
}

type fakeStore struct {
	yok     bool
	yazilan map[string][]byte
	silinen []string
}

func newFakeStore() *fakeStore {
	return &fakeStore{yazilan: map[string][]byte{}}
}

func (s *fakeStore) Available() bool { return !s.yok }

func (s *fakeStore) Write(
	_ context.Context, userID, fileID, uzanti string, r io.Reader,
) (int64, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}
	s.yazilan[userID+"/"+fileID+uzanti] = b
	return int64(len(b)), nil
}

func (s *fakeStore) Open(
	_ context.Context, userID, fileID, uzanti string,
) (io.ReadCloser, error) {
	b, ok := s.yazilan[userID+"/"+fileID+uzanti]
	if !ok {
		return nil, domain.ErrFileNotFound
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}

func (s *fakeStore) Remove(_ context.Context, userID, fileID, uzanti string) error {
	anahtar := userID + "/" + fileID + uzanti
	delete(s.yazilan, anahtar)
	s.silinen = append(s.silinen, anahtar)
	return nil
}

// resimOrtam, yükleme testlerinin kurgusu.
type resimOrtam struct {
	notes  *fakeNoteStore
	files  *fakeFiles
	store  *fakeStore
	upload *command.UploadImageHandler
}

func resimKur(maxBytes int64) *resimOrtam {
	notes := newFakeNoteStore()
	files := newFakeFiles()
	store := newFakeStore()

	return &resimOrtam{
		notes:  notes,
		files:  files,
		store:  store,
		upload: command.NewUploadImageHandler(notes, files, store, maxBytes),
	}
}

// not, kurguya bir not yazar ve kimliğini döndürür.
func (e *resimOrtam) not(t *testing.T, userID string) string {
	t.Helper()

	id, err := e.notes.Create(context.Background(), domain.Note{
		UserID: userID, TopicID: "t1", Title: "Not", Status: domain.StatusToRead,
	})
	if err != nil {
		t.Fatalf("test kurgusu: not yazılamadı: %v", err)
	}
	return id
}

// ---- Testler ----

func TestUploadStoresImageAndReturnsItsAddress(t *testing.T) {
	e := resimKur(10 * 1024 * 1024)
	ctx := oturum("u1")
	id := e.not(t, "u1")

	out, err := e.upload.Handle(
		ctx, &command.UploadImageRequest{ID: id}, pngGovde(64), 64)
	if err != nil {
		t.Fatalf("yüklenemedi: %v", err)
	}

	if out.Mime != domain.MimePNG {
		t.Errorf("tip %q, beklenen %q", out.Mime, domain.MimePNG)
	}
	if out.Size != 64 {
		t.Errorf("boyut %d, beklenen 64", out.Size)
	}
	if domain.FileIDFromSrc(out.Src) != out.ID {
		t.Errorf("adres %q kimliği %q taşımıyor", out.Src, out.ID)
	}

	// Künye SAHİBİYLE birlikte yazıldı.
	kunye, err := e.files.FindByID(ctx, "u1", out.ID)
	if err != nil {
		t.Fatalf("künye bulunamadı: %v", err)
	}
	if kunye.NoteID != id {
		t.Errorf("künye notu %q, beklenen %q", kunye.NoteID, id)
	}
}

func TestUploadReadsTypeFromContentNotFromClient(t *testing.T) {
	// İstemcinin söylediğine bakılsaydı bir betik dosyası "image/png"
	// diye gönderilip diske yazılabilirdi.
	e := resimKur(10 * 1024 * 1024)
	ctx := oturum("u1")
	id := e.not(t, "u1")

	govde := strings.NewReader("#!/bin/sh\nrm -rf /\n")

	_, err := e.upload.Handle(
		ctx, &command.UploadImageRequest{ID: id}, govde, 19)

	wantCode(t, err, "file.type_not_allowed")

	if len(e.store.yazilan) != 0 {
		t.Error("reddedilen dosya diske yazıldı")
	}
}

func TestUploadRejectsFileOverTheLimit(t *testing.T) {
	// Sınır 100 bayt; 101 bayt geliyor.
	e := resimKur(100)
	ctx := oturum("u1")
	id := e.not(t, "u1")

	_, err := e.upload.Handle(
		ctx, &command.UploadImageRequest{ID: id}, pngGovde(101), 101)

	wantCode(t, err, "file.too_large")

	// REDDEDİLEN DOSYA DİSKTE KALMIYOR.
	if len(e.store.yazilan) != 0 {
		t.Error("sınırı aşan dosya diskte bırakıldı")
	}
	if len(e.store.silinen) == 0 {
		t.Error("sınırı aşan dosya silinmedi")
	}
}

func TestUploadAcceptsFileExactlyAtTheLimit(t *testing.T) {
	// Sınırın KENDİSİ geçerli: "en fazla 10 MB" 10 MB'ı kabul ediyor.
	e := resimKur(100)
	ctx := oturum("u1")
	id := e.not(t, "u1")

	out, err := e.upload.Handle(
		ctx, &command.UploadImageRequest{ID: id}, pngGovde(100), 100)
	if err != nil {
		t.Fatalf("tam sınırdaki dosya reddedildi: %v", err)
	}
	if out.Size != 100 {
		t.Errorf("boyut %d, beklenen 100", out.Size)
	}
}

func TestUploadRejectsEmptyFile(t *testing.T) {
	e := resimKur(100)
	ctx := oturum("u1")
	id := e.not(t, "u1")

	_, err := e.upload.Handle(
		ctx, &command.UploadImageRequest{ID: id}, bytes.NewReader(nil), 0)

	wantCode(t, err, "file.empty")
}

func TestUploadToAnotherAccountsNoteIsRefused(t *testing.T) {
	// Başkasının notuna dosya bağlanamıyor ve cevap notun varlığını
	// sızdırmıyor (ADR-0012).
	e := resimKur(10 * 1024 * 1024)
	id := e.not(t, "u1")

	_, err := e.upload.Handle(
		oturum("u2"), &command.UploadImageRequest{ID: id}, pngGovde(64), 64)

	wantCode(t, err, "note.not_found")

	if len(e.store.yazilan) != 0 {
		t.Error("başkasının notuna dosya yazıldı")
	}
}

func TestUploadWithoutStoreSaysWhy(t *testing.T) {
	// Depo yapılandırılmamışsa uygulama AÇILIYOR ama yükleme açık bir
	// hata dönüyor — kurulumu yapan kişi neyi düzelteceğini bilmeli.
	e := resimKur(10 * 1024 * 1024)
	e.store.yok = true
	ctx := oturum("u1")
	id := e.not(t, "u1")

	_, err := e.upload.Handle(
		ctx, &command.UploadImageRequest{ID: id}, pngGovde(64), 64)

	wantCode(t, err, "file.store_unavailable")
}

func TestUploadRemovesTheFileWhenTheRecordCannotBeWritten(t *testing.T) {
	// Künye yazılamazsa dosya siliniyor: veritabanında karşılığı olmayan
	// bir dosya, kullanıcının göremeyeceği bir yer kaplardı.
	e := resimKur(10 * 1024 * 1024)
	e.files.hata = errors.New("mongo düştü")
	ctx := oturum("u1")
	id := e.not(t, "u1")

	_, err := e.upload.Handle(
		ctx, &command.UploadImageRequest{ID: id}, pngGovde(64), 64)
	if err == nil {
		t.Fatal("hata beklendi")
	}

	if len(e.store.yazilan) != 0 {
		t.Error("künye yazılamadığı hâlde dosya diskte kaldı")
	}
}
