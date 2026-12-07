// ROL:     DRIVEN ADAPTER
//          Log altyapısı. domain/ ve application/ bu paketi import etmez;
//          log kenarda yazılır (ADR-0018).
// KALIP:   Adapter (GoF, yapısal)

package logger

import (
	"fmt"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// New, uygulama log'unu kurar.
//
// version her kayda eklenir: bir log satırına bakarken hangi sürümün yazdığını
// bilmek, davranış değişikliklerini izlemenin tek yolu.
//
// development true ise insan okunur renkli çıktı, false ise JSON üretilir.
// JSON üretimde gerekli — satırlar makine tarafından filtreleniyor.
func New(level, version string, development bool) (*zap.Logger, error) {
	lvl, err := parseLevel(level)
	if err != nil {
		return nil, err
	}

	var cfg zap.Config
	if development {
		cfg = zap.NewDevelopmentConfig()
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		cfg = zap.NewProductionConfig()
	}
	cfg.Level = zap.NewAtomicLevelAt(lvl)
	cfg.EncoderConfig.TimeKey = "time"
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	lg, err := cfg.Build(zap.Fields(zap.String("version", version)))
	if err != nil {
		return nil, fmt.Errorf("log kurulamadı: %w", err)
	}
	return lg, nil
}

// parseLevel, metin seviyeyi zap seviyesine çevirir. Tanınmayan seviye sessizce
// varsayılana düşmez; hata döner ve uygulama açılmaz (ADR-0017).
func parseLevel(s string) (zapcore.Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return zapcore.DebugLevel, nil
	case "info", "":
		return zapcore.InfoLevel, nil
	case "warn", "warning":
		return zapcore.WarnLevel, nil
	case "error":
		return zapcore.ErrorLevel, nil
	default:
		return 0, fmt.Errorf(
			"log seviyesi geçersiz: %q (debug, info, warn, error olabilir)", s)
	}
}
