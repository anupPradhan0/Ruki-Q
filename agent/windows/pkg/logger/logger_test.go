package logger

import (
	"bytes"
	"strings"
	"testing"
)

// These tests run under BOTH toolchains (no build tag), so they assert the
// behaviour the slog impl (Go 1.21+) and the legacy impl (Go 1.20) must share.
// They guard against the two logger implementations drifting apart.

func TestInfoEmitsLevelMessageAndFields(t *testing.T) {
	var buf bytes.Buffer
	logger := NewMulti(&buf)

	logger.Info("hello world", "key", "value")

	out := buf.String()
	for _, want := range []string{"level=INFO", `msg="hello world"`, "key=value"} {
		if !strings.Contains(out, want) {
			t.Errorf("log line missing %q\ngot: %s", want, out)
		}
	}
}

func TestWithLevelSuppressesBelowThreshold(t *testing.T) {
	var buf bytes.Buffer
	logger := NewMulti(&buf).WithLevel("error")

	logger.Info("should be dropped")
	logger.Debug("should be dropped")
	if buf.Len() != 0 {
		t.Fatalf("expected info/debug suppressed at error level, got: %s", buf.String())
	}

	logger.Error("kept")
	if !strings.Contains(buf.String(), "level=ERROR") {
		t.Errorf("error line should pass the error-level filter, got: %s", buf.String())
	}
}

func TestWithDeviceAddsContextFields(t *testing.T) {
	var buf bytes.Buffer
	logger := NewMulti(&buf).WithDevice("dev-123", "host-a")

	logger.Warn("ping")

	out := buf.String()
	for _, want := range []string{"level=WARN", "device_id=dev-123", "host-a"} {
		if !strings.Contains(out, want) {
			t.Errorf("log line missing %q\ngot: %s", want, out)
		}
	}
}

func TestOddArgsDoNotPanic(t *testing.T) {
	var buf bytes.Buffer
	logger := NewMulti(&buf)

	// A dangling key with no value must not panic either implementation.
	logger.Info("partial", "lonely")
	if buf.Len() == 0 {
		t.Fatal("expected output even with an odd number of args")
	}
}

// Warn must normalize odd args the SAME way as Info/Error (-> extra=<val>),
// not fall through to the embedded slog.Logger.Warn (which emits !BADKEY=<val>).
// Guards the slog vs legacy parity contract for every level, not just Info.
func TestWarnNormalizesOddArgsLikeInfo(t *testing.T) {
	var warnBuf, infoBuf bytes.Buffer
	NewMulti(&warnBuf).Warn("partial", "lonely")
	NewMulti(&infoBuf).Info("partial", "lonely")

	for _, want := range []string{"level=WARN", "extra=lonely"} {
		if !strings.Contains(warnBuf.String(), want) {
			t.Errorf("Warn output missing %q\ngot: %s", want, warnBuf.String())
		}
	}
	// Both levels must render the dangling key identically (key name, not value).
	if !strings.Contains(infoBuf.String(), "extra=lonely") {
		t.Errorf("Info output should also use extra=, got: %s", infoBuf.String())
	}
}
