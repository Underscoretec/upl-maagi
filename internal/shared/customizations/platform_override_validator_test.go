package customizations

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestPlatformOverrideValidators_ScalarViaRegistry(t *testing.T) {
	v := NewPlatformOverrideValidators()

	// A known scalar enum knob: valid value passes, out-of-enum fails, unknown key fails.
	if err := v.Validate("billing.payment_schedule.billing_basis", json.RawMessage(`"advance"`)); err != nil {
		t.Errorf("valid enum should pass: %v", err)
	}
	if err := v.Validate("billing.payment_schedule.billing_basis", json.RawMessage(`"sideways"`)); err == nil {
		t.Errorf("out-of-enum value must fail")
	}
	if err := v.Validate("not.a.real.key", json.RawMessage(`1`)); err == nil {
		t.Errorf("unknown key must fail")
	}
}

func TestPlatformOverrideValidators_StructPrefixValidator(t *testing.T) {
	v := NewPlatformOverrideValidators()
	sentinel := errors.New("bad struct")
	v.Register("billing.payment_schedule", func(raw json.RawMessage) error {
		// toy validator: object must contain "basis"
		var m map[string]any
		if json.Unmarshal(raw, &m) != nil {
			return sentinel
		}
		if _, ok := m["basis"]; !ok {
			return sentinel
		}
		return nil
	})

	if err := v.Validate("billing.payment_schedule", json.RawMessage(`{"basis":"advance"}`)); err != nil {
		t.Errorf("registered validator should accept a valid struct: %v", err)
	}
	if err := v.Validate("billing.payment_schedule", json.RawMessage(`{"nope":1}`)); !errors.Is(err, sentinel) {
		t.Errorf("registered validator should reject; got %v", err)
	}
	// The prefix is NOT a registry Def, so without the registered validator it would be "unknown key".
	if !v.Knows("billing.payment_schedule") {
		t.Errorf("Knows must be true for a registered struct prefix")
	}
}

func TestPlatformOverrideValidators_EmptyValueRejected(t *testing.T) {
	v := NewPlatformOverrideValidators()
	if err := v.Validate("billing.payment_schedule.due_day", nil); err == nil {
		t.Errorf("empty value must be rejected")
	}
}
