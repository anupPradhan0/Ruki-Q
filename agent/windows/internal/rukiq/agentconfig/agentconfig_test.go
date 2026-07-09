package agentconfig

import (
	"testing"
	"time"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(EnvConfigDir, dir)

	// A fresh (missing) config loads as empty and un-enrolled.
	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load() on empty dir: %v", err)
	}
	if loaded.IsEnrolled() {
		t.Fatalf("empty config reported as enrolled")
	}

	want := &Config{
		APIBase:         "https://example.test",
		DeviceID:        "dev123",
		DeviceToken:     "secret-token",
		MachineID:       "machine-guid",
		EnrollTokenHash: "hash",
		EnrolledAt:      time.Now().UTC().Truncate(time.Second),
	}
	if err := want.Save(); err != nil {
		t.Fatalf("Save(): %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() after Save: %v", err)
	}
	if !got.IsEnrolled() {
		t.Fatalf("saved config not reported as enrolled")
	}
	if got.DeviceID != want.DeviceID || got.DeviceToken != want.DeviceToken || got.APIBase != want.APIBase {
		t.Errorf("round-trip mismatch: got %+v, want %+v", got, want)
	}
}

func TestSaveOverwrites(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(EnvConfigDir, dir)

	first := &Config{DeviceID: "a", DeviceToken: "t1", APIBase: "u"}
	if err := first.Save(); err != nil {
		t.Fatalf("first Save(): %v", err)
	}
	// Saving again (destination exists) must succeed — exercises the Windows
	// rename-over-existing path.
	second := &Config{DeviceID: "b", DeviceToken: "t2", APIBase: "u"}
	if err := second.Save(); err != nil {
		t.Fatalf("second Save() over existing file: %v", err)
	}
	got, err := Load()
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}
	if got.DeviceID != "b" {
		t.Errorf("DeviceID = %q, want %q (overwrite failed)", got.DeviceID, "b")
	}
}
