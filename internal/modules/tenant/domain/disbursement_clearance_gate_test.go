package domain

import (
	"encoding/json"
	"testing"
)

// F2b-A: per-org override for the owner-disbursement clearance gate.
// DisbursementClearanceGateOverride is tri-state (unlike
// AllowPartialPayments/AllowOverpayment, which default ON when unset) — the
// caller is responsible for falling back to the platform-wide default when
// ok is false.

func TestDisbursementClearanceGateOverride_UnsetReturnsNotOK(t *testing.T) {
	var s TenantSettings // zero value: no override set

	enabled, ok := s.DisbursementClearanceGateOverride()
	if ok {
		t.Error("unset override must report ok=false")
	}
	if enabled {
		t.Error("unset override's enabled value is meaningless but should still be the zero value false")
	}
}

func TestDisbursementClearanceGateOverride_ExplicitTrue(t *testing.T) {
	s := TenantSettings{DisbursementClearanceGateEnabled: boolPtr(true)}

	enabled, ok := s.DisbursementClearanceGateOverride()
	if !ok {
		t.Fatal("explicit override must report ok=true")
	}
	if !enabled {
		t.Error("explicit true override must report enabled=true")
	}
}

func TestDisbursementClearanceGateOverride_ExplicitFalse(t *testing.T) {
	s := TenantSettings{DisbursementClearanceGateEnabled: boolPtr(false)}

	enabled, ok := s.DisbursementClearanceGateOverride()
	if !ok {
		t.Fatal("explicit override must report ok=true")
	}
	if enabled {
		t.Error("explicit false override must report enabled=false")
	}
}

// TestDisbursementClearanceGateEnabled_JSONRoundTrip verifies the tri-state
// (nil vs. true vs. false) survives a marshal/unmarshal round trip — the
// per-org reader (cmd/api/bootstrap/modules) and the UpdateFeatureFlags PATCH
// both depend on this distinction surviving the settings JSONB column.
func TestDisbursementClearanceGateEnabled_JSONRoundTrip(t *testing.T) {
	cases := []struct {
		name     string
		override *bool
	}{
		{"unset", nil},
		{"explicit true", boolPtr(true)},
		{"explicit false", boolPtr(false)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := TenantSettings{DisbursementClearanceGateEnabled: tc.override}

			raw, err := json.Marshal(in)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}

			var out TenantSettings
			if err := json.Unmarshal(raw, &out); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}

			switch {
			case tc.override == nil:
				if out.DisbursementClearanceGateEnabled != nil {
					t.Errorf("expected nil after round trip, got %v", *out.DisbursementClearanceGateEnabled)
				}
			default:
				if out.DisbursementClearanceGateEnabled == nil {
					t.Fatal("expected non-nil after round trip")
				}
				if *out.DisbursementClearanceGateEnabled != *tc.override {
					t.Errorf("expected %v, got %v", *tc.override, *out.DisbursementClearanceGateEnabled)
				}
			}
		})
	}
}
