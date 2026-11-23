package customizations

import (
	"encoding/json"
	"testing"
)

// Every declared knob must be internally consistent: non-empty key, a valid
// group, and type-appropriate constraints (enums list values, ranges are sane).
func TestRegistry_DefsAreWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, d := range Registry() {
		if d.Key == "" {
			t.Errorf("registry entry with empty Key: %+v", d)
		}
		if seen[d.Key] {
			t.Errorf("duplicate knob key %q", d.Key)
		}
		seen[d.Key] = true
		if !d.Group.Valid() {
			t.Errorf("knob %q has invalid group %q", d.Key, d.Group)
		}
		if d.Type == KnobEnum && len(d.Enum) == 0 {
			t.Errorf("enum knob %q declares no Enum values", d.Key)
		}
		if d.Min != nil && d.Max != nil && *d.Min > *d.Max {
			t.Errorf("knob %q has Min %v > Max %v", d.Key, *d.Min, *d.Max)
		}
	}
}

// The group map must be derived from the registry (single source of truth), and
// the originally-registered knobs must stay Financial (back-compat).
func TestKnobGroups_DerivedFromRegistry(t *testing.T) {
	groups := KnobGroups()
	for _, d := range Registry() {
		g, ok := groups[d.Key]
		if !ok {
			t.Errorf("KnobGroups missing registry key %q", d.Key)
			continue
		}
		if g != d.Group {
			t.Errorf("KnobGroups[%q] = %q, want %q", d.Key, g, d.Group)
		}
	}
	for _, k := range []string{"owner_statement_attribution_mode", "renter_generation_schedule", "owner_generation_schedule"} {
		if g, ok := GroupForKnob(k); !ok || g != GroupFinancial {
			t.Errorf("GroupForKnob(%q) = (%q,%v), want (financial,true)", k, g, ok)
		}
	}
}

func TestValidateJSON_UnknownKey(t *testing.T) {
	if err := ValidateJSON("not_a_knob", json.RawMessage(`1`)); err == nil {
		t.Fatal("expected error for unknown key")
	}
}

func TestValidateJSON_Matrix(t *testing.T) {
	cases := []struct {
		name    string
		key     string
		raw     string
		wantErr bool
	}{
		{"enum ok", "payment_profile.basis", `"advance"`, false},
		{"enum bad", "payment_profile.basis", `"weekly"`, true},
		{"enum wrong type", "payment_profile.basis", `5`, true},
		{"int ok", "payment_profile.due_day", `15`, false},
		{"int below min", "payment_profile.due_day", `0`, true},
		{"int above max", "payment_profile.due_day", `32`, true},
		{"int non-integer", "payment_profile.due_day", `15.5`, true},
		{"grace zero ok", "payment_profile.grace_days", `0`, false},
		{"deposit max ok", "payment_profile.first_payment.deposit_months", `12`, false},
		{"deposit over max", "payment_profile.first_payment.deposit_months", `13`, true},
		{"json ok (schedule)", "renter_generation_schedule", `{"mode":"absolute","absolute_day":25}`, false},
		{"json ok (fee codes)", "payment_profile.first_payment.fee_codes", `["agency_fee"]`, false},
		{"json malformed", "renter_generation_schedule", `{bad`, true},
		{"attribution enum ok", "owner_statement_attribution_mode", `"deposit"`, false},
		{"attribution enum bad", "owner_statement_attribution_mode", `"escrow"`, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ValidateJSON(c.key, json.RawMessage(c.raw))
			if c.wantErr && err == nil {
				t.Errorf("expected error for %s=%s", c.key, c.raw)
			}
			if !c.wantErr && err != nil {
				t.Errorf("unexpected error for %s=%s: %v", c.key, c.raw, err)
			}
		})
	}
}

func TestEffectiveMinRole_Defaults(t *testing.T) {
	d := ConfigDef{Key: "x", Type: KnobBool}
	if d.EffectiveMinRole() != RoleAgencyAdmin {
		t.Errorf("default MinRole = %q, want agency_admin", d.EffectiveMinRole())
	}
}
