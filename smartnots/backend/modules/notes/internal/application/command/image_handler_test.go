// Resim yükleme use case'inin testleri.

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

// pngHeader, geçerli bir PNG imzası.
var pngHeader = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}

// pngBody, verilen uzunlukta geçerli imzalı bir PNG gövdesi üretir.
func pngBody(length int) io.Reader {
	b := make([]byte, 0, length)
	b = append(b, pngHeader...)
	for len(b) < length {
		b = append(b, 0)
	}
	return bytes.NewReader(b[:length])
}

// ---- Sahteler ----

type fakeFiles struct {
	order  int
	stored map[string]application.StoredFile
	err    error
}

func newFakeFiles() *fakeFiles {
	return &fakeFiles{stored: map[string]application.StoredFile{}}
}

func (f *fakeFiles) NewID() string {
	f.order++
	// 24 onaltılık karakter: gerçek kimliğin biçimi.
	return "6512a1b2c3d4e5f6a7b8c9" + string([]byte{'0' + byte(f.order/10), '0' + byte(f.order%10)})
}

func (f *fakeFiles) Create(_ context.Context, s application.StoredFile) error {
	if f.err != nil {
		return f.err
	}
	f.stored[s.ID] = s
	return nil
}

func (f *fakeFiles) FindByID(
	_ context.Context, userID, id string,
) (application.StoredFile, error) {
	s, ok := f.stored[id]
	if !ok || s.UserID != userID {
		// BULUNAMADI ile BAŞKASININ aynı cevap (ADR-0012).
		return application.StoredFile{}, domain.ErrFileNotFound
	}
	return s, nil
}

type fakeStore struct {
	missing bool
	written map[string][]byte
	deleted []string
}

func newFakeStore() *fakeStore {
	return &fakeStore{written: map[string][]byte{}}
}

func (s *fakeStore) Available() bool { return !s.missing }

func (s *fakeStore) Write(
	_ context.Context, userID, fileID, ext string, r io.Reader,
) (int64, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}
	s.written[userID+"/"+fileID+ext] = b
	return int64(len(b)), nil
}

func (s *fakeStore) Open(
	_ context.Context, userID, fileID, ext string,
) (io.ReadCloser, error) {
	b, ok := s.written[userID+"/"+fileID+ext]
	if !ok {
		return nil, domain.ErrFileNotFound
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}

func (s *fakeStore) Remove(_ context.Context, userID, fileID, ext string) error {
	key := userID + "/" + fileID + ext
	delete(s.written, key)
	s.deleted = append(s.deleted, key)
	return nil
}

// imageEnv, yükleme testlerinin kurgusu.
type imageEnv struct {
	notes  *fakeNoteStore
	files  *fakeFiles
	store  *fakeStore
	upload *command.UploadImageHandler
}

func setupImage(maxBytes int64) *imageEnv {
	notes := newFakeNoteStore()
	files := newFakeFiles()
	store := newFakeStore()

	return &imageEnv{
		notes:  notes,
		files:  files,
		store:  store,
		upload: command.NewUploadImageHandler(notes, files, store, maxBytes),
	}
}

// not, kurguya bir not yazar ve kimliğini döndürür.
func (e *imageEnv) not(t *testing.T, userID string) string {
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
	e := setupImage(10 * 1024 * 1024)
	ctx := session("u1")
	id := e.not(t, "u1")

	out, err := e.upload.Handle(
		ctx, &command.UploadImageRequest{ID: id}, pngBody(64), 64)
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
	meta, err := e.files.FindByID(ctx, "u1", out.ID)
	if err != nil {
		t.Fatalf("künye bulunamadı: %v", err)
	}
	if meta.NoteID != id {
		t.Errorf("künye notu %q, beklenen %q", meta.NoteID, id)
	}
}

func TestUploadReadsTypeFromContentNotFromClient(t *testing.T) {
	// İstemcinin söylediğine bakılsaydı bir betik dosyası "image/png"
	// diye gönderilip diske yazılabilirdi.
	e := setupImage(10 * 1024 * 1024)
	ctx := session("u1")
	id := e.not(t, "u1")

	body := strings.NewReader("#!/bin/sh\nrm -rf /\n")

	_, err := e.upload.Handle(
		ctx, &command.UploadImageRequest{ID: id}, body, 19)

	wantCode(t, err, "file.type_not_allowed")

	if len(e.store.written) != 0 {
		t.Error("reddedilen dosya diske yazıldı")
	}
}

func TestUploadRejectsFileOverTheLimit(t *testing.T) {
	// Sınır 100 bayt; 101 bayt geliyor.
	e := setupImage(100)
	ctx := session("u1")
	id := e.not(t, "u1")

	_, err := e.upload.Handle(
		ctx, &command.UploadImageRequest{ID: id}, pngBody(101), 101)

	wantCode(t, err, "file.too_large")

	// REDDEDİLEN DOSYA DİSKTE KALMIYOR.
	if len(e.store.written) != 0 {
		t.Error("sınırı aşan dosya diskte bırakıldı")
	}
	if len(e.store.deleted) == 0 {
		t.Error("sınırı aşan dosya silinmedi")
	}
}

func TestUploadAcceptsFileExactlyAtTheLimit(t *testing.T) {
	// Sınırın KENDİSİ geçerli: "en fazla 10 MB" 10 MB'ı kabul ediyor.
	e := setupImage(100)
	ctx := session("u1")
	id := e.not(t, "u1")

	out, err := e.upload.Handle(
		ctx, &command.UploadImageRequest{ID: id}, pngBody(100), 100)
	if err != nil {
		t.Fatalf("tam sınırdaki dosya reddedildi: %v", err)
	}
	if out.Size != 100 {
		t.Errorf("boyut %d, beklenen 100", out.Size)
	}
}

func TestUploadRejectsEmptyFile(t *testing.T) {
	e := setupImage(100)
	ctx := session("u1")
	id := e.not(t, "u1")

	_, err := e.upload.Handle(
		ctx, &command.UploadImageRequest{ID: id}, bytes.NewReader(nil), 0)

	wantCode(t, err, "file.empty")
}

func TestUploadToAnotherAccountsNoteIsRefused(t *testing.T) {
	// Başkasının notuna dosya bağlanamıyor ve cevap notun varlığını
	// sızdırmıyor (ADR-0012).
	e := setupImage(10 * 1024 * 1024)
	id := e.not(t, "u1")

	_, err := e.upload.Handle(
		session("u2"), &command.UploadImageRequest{ID: id}, pngBody(64), 64)

	wantCode(t, err, "note.not_found")

	if len(e.store.written) != 0 {
		t.Error("başkasının notuna dosya yazıldı")
	}
}

func TestUploadWithoutStoreSaysWhy(t *testing.T) {
	// Depo yapılandırılmamışsa uygulama AÇILIYOR ama yükleme açık bir
	// hata dönüyor — kurulumu yapan kişi neyi düzelteceğini bilmeli.
	e := setupImage(10 * 1024 * 1024)
	e.store.missing = true
	ctx := session("u1")
	id := e.not(t, "u1")

	_, err := e.upload.Handle(
		ctx, &command.UploadImageRequest{ID: id}, pngBody(64), 64)

	wantCode(t, err, "file.store_unavailable")
}

func TestUploadRemovesTheFileWhenTheRecordCannotBeWritten(t *testing.T) {
	// Künye yazılamazsa dosya siliniyor: veritabanında karşılığı olmayan
	// bir dosya, kullanıcının göremeyeceği bir yer kaplardı.
	e := setupImage(10 * 1024 * 1024)
	e.files.err = errors.New("mongo düştü")
	ctx := session("u1")
	id := e.not(t, "u1")

	_, err := e.upload.Handle(
		ctx, &command.UploadImageRequest{ID: id}, pngBody(64), 64)
	if err == nil {
		t.Fatal("hata beklendi")
	}

	if len(e.store.written) != 0 {
		t.Error("künye yazılamadığı hâlde dosya diskte kaldı")
	}
}
