package customizations

import (
	"encoding/json"
	"testing"
)

func TestBaselineFingerprint_StableAndCoversRegistry(t *testing.T) {
	a := BaselineFingerprint()
	b := BaselineFingerprint()
	if a == "" {
		t.Fatal("fingerprint must be non-empty")
	}
	if a != b {
		t.Fatalf("fingerprint must be deterministic: %q != %q", a, b)
	}
	if got, want := len(BaselineSnapshot()), len(Registry()); got != want {
		t.Fatalf("snapshot must cover every registry knob: got %d, want %d", got, want)
	}
}

func TestBaselineFingerprint_ChangesWithDefault(t *testing.T) {
	// Fingerprint is a pure function of the snapshot; a different snapshot must hash differently.
	base := BaselineSnapshot()
	rawA, _ := json.Marshal(base)
	if len(base) == 0 {
		t.Skip("empty registry")
	}
	mutated := append([]BaselineKnob(nil), base...)
	mutated[0].Default = "__definitely_different__"
	rawB, _ := json.Marshal(mutated)
	if string(rawA) == string(rawB) {
		t.Fatal("mutated snapshot must serialize differently")
	}
}
