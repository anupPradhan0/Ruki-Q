package fingerprint

import "testing"

func TestCollectStableAndHashed(t *testing.T) {
	a := Collect()
	b := Collect()

	if a.Hash == "" {
		t.Fatal("Collect() returned empty Hash")
	}
	if a.MachineID == "" {
		t.Fatal("Collect() returned empty MachineID (fallback should always yield one)")
	}
	if a.Hash != b.Hash || a.MachineID != b.MachineID {
		t.Errorf("Collect() not stable across calls: %+v vs %+v", a, b)
	}
	// SHA-256 hex is 64 chars — confirms the id was hashed, not sent raw.
	if len(a.Hash) != 64 {
		t.Errorf("Hash length = %d, want 64 (hex sha256)", len(a.Hash))
	}
}
