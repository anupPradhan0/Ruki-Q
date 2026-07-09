package reporter

import (
	"strings"
	"testing"
)

func TestIsAwayApp(t *testing.T) {
	away := []string{"lockapp", "LockApp", "logonui", "myscreensaver", "bonzi.scr"}
	for _, a := range away {
		if !isAwayApp(a) {
			t.Errorf("isAwayApp(%q) = false, want true (lock/screensaver should count as idle)", a)
		}
	}
	active := []string{"chrome", "code", "explorer", "winword", ""}
	for _, a := range active {
		if isAwayApp(a) {
			t.Errorf("isAwayApp(%q) = true, want false (normal app is active)", a)
		}
	}
}

func TestTruncateTitle(t *testing.T) {
	short := "a short title"
	if got := truncateTitle(short); got != short {
		t.Errorf("truncateTitle(short) = %q, want unchanged", got)
	}

	long := strings.Repeat("x", maxTitleLen+50)
	got := truncateTitle(long)
	if len([]rune(got)) != maxTitleLen {
		t.Errorf("truncateTitle(long) length = %d runes, want %d", len([]rune(got)), maxTitleLen)
	}

	// Rune-safety: multi-byte characters must not be split mid-rune.
	multibyte := strings.Repeat("é", maxTitleLen+10)
	gotMB := truncateTitle(multibyte)
	if len([]rune(gotMB)) != maxTitleLen {
		t.Errorf("truncateTitle(multibyte) = %d runes, want %d", len([]rune(gotMB)), maxTitleLen)
	}
}
