//go:build go1.21

package logger

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// NewMulti creates a logger writing to all provided writers.
func NewMulti(writers ...io.Writer) *Logger {
	if len(writers) == 0 {
		writers = []io.Writer{os.Stdout}
	}
	return &Logger{
		writers: writers,
		level:   slog.LevelInfo,
		Logger:  slog.New(slog.NewTextHandler(io.MultiWriter(writers...), &slog.HandlerOptions{Level: slog.LevelInfo})),
	}
}

// WithDevice returns a logger that includes device_id and hostname on every line.
func (l *Logger) WithDevice(deviceID, hostname string) *Logger {
	w := l.writers
	if len(w) == 0 {
		w = []io.Writer{os.Stdout}
	}
	h := slog.NewTextHandler(io.MultiWriter(w...), &slog.HandlerOptions{Level: l.level})
	return &Logger{
		writers: w,
		level:   l.level,
		Logger:  slog.New(h).With("device_id", deviceID, "hostname", hostname),
	}
}

// WithLevel returns a copy using the same writers and a new minimum level.
func (l *Logger) WithLevel(level string) *Logger {
	lv := parseLevel(level)
	w := l.writers
	if len(w) == 0 {
		w = []io.Writer{os.Stdout}
	}
	return &Logger{
		writers: w,
		level:   lv,
		Logger: slog.New(slog.NewTextHandler(io.MultiWriter(w...), &slog.HandlerOptions{Level: lv})),
	}
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
