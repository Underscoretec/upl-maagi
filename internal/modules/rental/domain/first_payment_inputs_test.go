package domain

import (
	"encoding/json"
	"strings"
	"testing"

	"maagi/internal/shared/customizations"
)

func TestFirstPaymentInputs_Validate(t *testing.T) {
	var nilInputs *FirstPaymentInputs
	if err := nilInputs.Validate(); err != nil {
		t.Fatalf("nil inputs must be valid, got %v", err)
	}
	ok := &FirstPaymentInputs{
		FeeQuantities: map[string]float64{"stamp_duty": 22},
		FeeAmounts:    map[string]int64{"key_money": 1_000_000},
		Skip:          true,
	}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid inputs rejected: %v", err)
	}

	cases := map[string]struct {
		in   FirstPaymentInputs
		want string
	}{
		"negative quantity": {FirstPaymentInputs{FeeQuantities: map[string]float64{"stamp_duty": -1}}, "fee_quantities[stamp_duty]"},
		"negative amount":   {FirstPaymentInputs{FeeAmounts: map[string]int64{"key_money": -5}}, "fee_amounts[key_money]"},
		"empty fee code":    {FirstPaymentInputs{FeeAmounts: map[string]int64{" ": 5}}, "empty fee code"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.in.Validate()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Validate() = %v, want error containing %q", err, tc.want)
			}
		})
	}
}

func TestFirstPaymentInputs_StoreRoundTrip(t *testing.T) {
	in := &FirstPaymentInputs{
		FeeQuantities: map[string]float64{"stamp_duty": 22},
		FeeAmounts:    map[string]int64{"key_money": 250_000},
		Skip:          true,
	}
	overrides := map[string]json.RawMessage{}
	for _, w := range FirstPaymentInputsWrites(in) {
		if w.Value != nil {
			overrides[w.Key] = w.Value
		}
	}
	out := EntityOverridesToFirstPaymentInputs(customizations.EntityOverrides{Overrides: overrides})
	b1, _ := json.Marshal(in)
	b2, _ := json.Marshal(out)
	if string(b1) != string(b2) {
		t.Fatalf("round trip mismatch:\n%s\n%s", b1, b2)
	}
	// A row with only payment-profile keys has no first-payment inputs.
	pp := customizations.EntityOverrides{Overrides: map[string]json.RawMessage{"billing.payment_schedule.due_day": json.RawMessage("5")}}
	if got := EntityOverridesToFirstPaymentInputs(pp); got != nil {
		t.Fatalf("want nil, got %+v", got)
	}
	// nil inputs → three clears.
	for _, w := range FirstPaymentInputsWrites(nil) {
		if w.Value != nil {
			t.Fatalf("nil inputs must only clear, got %s=%s", w.Key, w.Value)
		}
	}
}
