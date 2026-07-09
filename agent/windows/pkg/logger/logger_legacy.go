//go:build !go1.21

// Go 1.20-compatible logger for the Windows 7 build lane. Go 1.21 dropped
// Windows 7 support, so the Win7 agent must build with Go 1.20 — which lacks
// log/slog. This is an API-compatible twin of the slog-based logger in
// logger.go / multi.go (Error/Info/Debug/Warn + New/NewMulti/WithDevice/
// WithLevel), emitting the same key=value text shape. Keep the two in sync.
package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"
)

type level int

const (
	levelDebug level = iota
	levelInfo
	levelWarn
	levelError
)

// Logger is a minimal structured logger backed by the standard log package.
type Logger struct {
	writers []io.Writer
	out     *log.Logger
	level   level
	base    []any // base fields (e.g. device_id, hostname) prepended to every line
}

// New creates a logger writing to w.
func New(w io.Writer) *Logger { return NewMulti(w) }

// NewMulti creates a logger writing to all provided writers.
func NewMulti(writers ...io.Writer) *Logger {
	if len(writers) == 0 {
		writers = []io.Writer{os.Stdout}
	}
	return &Logger{
		writers: writers,
		out:     log.New(io.MultiWriter(writers...), "", 0),
		level:   levelInfo,
	}
}

func (l *Logger) clone() *Logger {
	w := l.writers
	if len(w) == 0 {
		w = []io.Writer{os.Stdout}
	}
	return &Logger{
		writers: w,
		out:     log.New(io.MultiWriter(w...), "", 0),
		level:   l.level,
		base:    append([]any(nil), l.base...),
	}
}

// WithDevice returns a logger that includes device_id and hostname on every line.
func (l *Logger) WithDevice(deviceID, hostname string) *Logger {
	c := l.clone()
	c.base = append(c.base, "device_id", deviceID, "hostname", hostname)
	return c
}

// WithLevel returns a copy using the same writers and a new minimum level.
func (l *Logger) WithLevel(lv string) *Logger {
	c := l.clone()
	c.level = parseLevel(lv)
	return c
}

// Error logs at error level with a short message and fields.
func (l *Logger) Error(msg string, args ...any) { l.log(levelError, "ERROR", msg, args...) }

// Warn logs at warn level.
func (l *Logger) Warn(msg string, args ...any) { l.log(levelWarn, "WARN", msg, args...) }

// Info logs at info level.
func (l *Logger) Info(msg string, args ...any) { l.log(levelInfo, "INFO", msg, args...) }

// Debug logs at debug level.
func (l *Logger) Debug(msg string, args ...any) { l.log(levelDebug, "DEBUG", msg, args...) }

func (l *Logger) log(lv level, label, msg string, args ...any) {
	if lv < l.level {
		return
	}
	var b strings.Builder
	b.WriteString("time=")
	b.WriteString(time.Now().Format(time.RFC3339))
	b.WriteString(" level=")
	b.WriteString(label)
	b.WriteString(" msg=")
	b.WriteString(quote(msg))

	// base fields, then call fields, normalized into (key, value) pairs.
	all := make([]any, 0, len(l.base)+len(args))
	all = append(all, l.base...)
	all = append(all, args...)
	for i := 0; i < len(all); i += 2 {
		if i+1 >= len(all) {
			b.WriteString(" extra=")
			b.WriteString(quote(fmt.Sprint(all[i])))
			break
		}
		key, ok := all[i].(string)
		if !ok {
			key = fmt.Sprint(all[i])
		}
		b.WriteByte(' ')
		b.WriteString(key)
		b.WriteByte('=')
		b.WriteString(quote(fmt.Sprint(all[i+1])))
	}
	l.out.Println(b.String())
}

// quote wraps a value in double quotes when it contains whitespace, quotes, or
// '=', mirroring slog's TextHandler closely enough for log inspection.
func quote(s string) string {
	if s == "" {
		return `""`
	}
	if strings.ContainsAny(s, " \t\"=") {
		return fmt.Sprintf("%q", s)
	}
	return s
}

func parseLevel(lv string) level {
	switch strings.ToLower(strings.TrimSpace(lv)) {
	case "debug":
		return levelDebug
	case "warn":
		return levelWarn
	case "error":
		return levelError
	default:
		return levelInfo
	}
}
