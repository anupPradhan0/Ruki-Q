//go:build go1.21

// Modern (Go 1.21+) structured logger built on log/slog. The Go 1.20 build
// (used for the Windows 7 agent lane, since Go 1.21 dropped Win7 support) gets
// an API-compatible twin in logger_legacy.go. Keep the two in sync.
package logger

import (
	"fmt"
	"io"
	"log/slog"
)

// Logger wraps slog for structured agent logging.
type Logger struct {
	*slog.Logger
	writers []io.Writer
	level   slog.Level
}

// New creates a JSON/text logger writing to w.
func New(w io.Writer) *Logger {
	return NewMulti(w)
}

// Error logs at error level with a short message and fields.
func (l *Logger) Error(msg string, args ...any) {
	l.log(slog.LevelError, msg, args...)
}

// Info logs at info level.
func (l *Logger) Info(msg string, args ...any) {
	l.log(slog.LevelInfo, msg, args...)
}

// Warn logs at warn level. Defined explicitly (rather than inheriting the
// embedded *slog.Logger.Warn) so it routes through log() and normalizes odd
// key/value args the SAME way as the legacy twin — keeping the two in sync.
func (l *Logger) Warn(msg string, args ...any) {
	l.log(slog.LevelWarn, msg, args...)
}

// Debug logs at debug level.
func (l *Logger) Debug(msg string, args ...any) {
	l.log(slog.LevelDebug, msg, args...)
}

func (l *Logger) log(level slog.Level, msg string, args ...any) {
	if len(args) == 0 {
		l.Logger.Log(nil, level, msg)
		return
	}
	fields := make([]any, 0, len(args))
	for i := 0; i < len(args); i += 2 {
		if i+1 >= len(args) {
			fields = append(fields, "extra", fmt.Sprint(args[i]))
			break
		}
		key, ok := args[i].(string)
		if !ok {
			key = fmt.Sprint(args[i])
		}
		fields = append(fields, key, args[i+1])
	}
	l.Logger.Log(nil, level, msg, fields...)
}
