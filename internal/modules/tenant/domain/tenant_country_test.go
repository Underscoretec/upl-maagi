package domain

import "testing"

// The country selects the agency's country settings, so it is set once.
func TestTenant_SetCountry(t *testing.T) {
	tn := &Tenant{}
	if err := tn.SetCountry(" ci "); err != nil || tn.Country == nil || *tn.Country != "CI" {
		t.Fatalf("set: %v %v", tn.Country, err)
	}
	if err := tn.SetCountry("CI"); err != nil {
		t.Fatalf("setting the same country again is a no-op: %v", err)
	}
	if err := tn.SetCountry("SN"); err == nil {
		t.Fatalf("an existing country cannot be changed")
	}
	for _, bad := range []string{"", "C", "CIV", "c1"} {
		if err := (&Tenant{}).SetCountry(bad); err == nil {
			t.Errorf("%q must be refused", bad)
		}
	}
}
