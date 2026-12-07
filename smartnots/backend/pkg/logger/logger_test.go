// ROL:     COMPOSITION
//          pkg/logger testleri.
// KALIP:   -

package logger_test

import (
	"encoding/json"
	"io"
	"os"
	"testing"

	"go.uber.org/zap"

	"smartnots/pkg/logger"
)

// captureStderr, logger'ın gerçek çıktısını okur.
//
// Çekirdeği sonradan değiştirmek yerine stderr'i yönlendiriyoruz: New'in
// eklediği alanlar çekirdeğe bağlanıyor, dolayısıyla çekirdeği değiştiren bir
// test o alanları düşürür ve hiçbir şeyi doğrulamaz.
//
// f içinde lg.Sync() ÇAĞRILMAZ: Windows'ta bir boru (pipe) üzerinde Fsync
// süresiz bloklar ve test askıda kalır. Gerek de yok — stderr yuvası
// tamponsuz, yazma anında geçiyor.
func captureStderr(t *testing.T, f func()) []byte {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("boru kurulamadı: %v", err)
	}
	previous := os.Stderr
	os.Stderr = w
	t.Cleanup(func() { os.Stderr = previous })

	f()

	if err := w.Close(); err != nil {
		t.Fatalf("boru kapatılamadı: %v", err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("çıktı okunamadı: %v", err)
	}
	return out
}

func TestEveryRecordCarriesVersion(t *testing.T) {
	out := captureStderr(t, func() {
		lg, err := logger.New("info", "0.3.0", false)
		if err != nil {
			t.Fatalf("log kurulamadı: %v", err)
		}
		lg.Info("api-basladi")
	})

	var m map[string]any
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("çıktı JSON değil: %v (%s)", err, out)
	}
	if m["version"] != "0.3.0" {
		t.Errorf("version alanı = %v, beklenen 0.3.0", m["version"])
	}
	if m["msg"] != "api-basladi" {
		t.Errorf("msg = %v, beklenen api-basladi", m["msg"])
	}
}

func TestProductionOutputIsJSON(t *testing.T) {
	// Üretimde satırların makine tarafından filtrelenebilmesi gerekiyor
	// (ADR-0018).
	out := captureStderr(t, func() {
		lg, _ := logger.New("info", "0.3.0", false)
		lg.Info("deneme", sampleField())
	})

	var m map[string]any
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("çıktı JSON değil: %v (%s)", err, out)
	}
	if m["noteId"] != "abc123" {
		t.Errorf("noteId alanı = %v", m["noteId"])
	}
	if _, ok := m["time"]; !ok {
		t.Error("time alanı yok")
	}
}

func TestRecordBelowLevelIsNotWritten(t *testing.T) {
	out := captureStderr(t, func() {
		lg, _ := logger.New("warn", "0.3.0", false)
		lg.Info("bu gorunmemeli")
	})

	if len(out) != 0 {
		t.Errorf("warn seviyesinde info kaydı yazıldı: %s", out)
	}
}

func TestInvalidLevelReturnsError(t *testing.T) {
	// Sessizce info'ya düşmek yasak: yanlış yazılmış bir ayar uygulamayı
	// açtırmamalı (ADR-0017).
	if _, err := logger.New("gurultu", "0.3.0", false); err == nil {
		t.Fatal("geçersiz seviye için hata beklenirken nil döndü")
	}
}

func TestEmptyLevelDefaultsToInfo(t *testing.T) {
	if _, err := logger.New("", "0.3.0", false); err != nil {
		t.Fatalf("boş seviye varsayılana düşmeli, hata döndü: %v", err)
	}
}

// sampleField, log alan adlarının İngilizce olduğunu gösteren örnek alan
// (ADR-0024, ADR-0030).
func sampleField() zap.Field { return zap.String("noteId", "abc123") }
