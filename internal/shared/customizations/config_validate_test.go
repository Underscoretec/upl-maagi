package customizations

import (
	"encoding/json"
	"testing"
)

func TestValidatePaymentProfileJSON(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		wantErr bool
	}{
		{"empty", ``, false},
		{"null", `null`, false},
		{"full valid", `{"basis":"advance","frequency":"monthly","due_day":5,"due_day_overflow":"clamp","grace_days":3,"first_payment":{"deposit_months":2,"prepaid_rent_months":2,"fee_codes":["agency_fee"]}}`, false},
		{"bad basis", `{"basis":"weekly"}`, true},
		{"due_day over range", `{"due_day":40}`, true},
		{"nested deposit over range", `{"first_payment":{"deposit_months":99}}`, true},
		{"nested bad json", `{"first_payment":5}`, true},
		{"unset enum skipped", `{"basis":""}`, false},
		{"unset first_payment skipped", `{"first_payment":null}`, false},
		{"undeclared field ignored", `{"some_future_knob":"x"}`, false},
		{"grace zero ok", `{"grace_days":0}`, false},
		{"malformed", `{bad`, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ValidatePaymentProfileJSON(json.RawMessage(c.raw))
			if c.wantErr && err == nil {
				t.Errorf("expected error for %q", c.raw)
			}
			if !c.wantErr && err != nil {
				t.Errorf("unexpected error for %q: %v", c.raw, err)
			}
		})
	}
}
