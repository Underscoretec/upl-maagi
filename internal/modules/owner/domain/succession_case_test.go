package domain

import (
	"testing"
	"time"

	"maagi/internal/shared/domain"
)

func TestSuccessionCaseValidate(t *testing.T) {
	now := time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC)
	c := SuccessionCase{DeceasedName: "  Bernard   Kouassi ", DeceasedSalutation: "mr"}
	c.Normalize(now)
	if err := c.Validate(); err != nil || c.Status != SuccessionPending || c.DeceasedName != "Bernard Kouassi" || !c.ReportedOn.Equal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("a reported death: %v %+v", err, c)
	}
	code := func(err error) string {
		if de, ok := err.(*domain.DomainError); ok {
			return de.Type
		}
		return ""
	}
	future := now.AddDate(0, 0, 2)
	zero := 0
	for name, bad := range map[string]SuccessionCase{
		"unknown status":     {Status: "closed", ReportedOn: now},
		"death after report": {Status: SuccessionPending, ReportedOn: now, DeathDate: &future},
		"no heirs":           {Status: SuccessionPending, ReportedOn: now, HeirCount: &zero},
	} {
		if got := code(bad.Validate()); got != ErrCodeSuccessionInvalid {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestPayoutHoldReason(t *testing.T) {
	verified := &SuccessionCase{Status: SuccessionVerified}
	pending := &SuccessionCase{Status: SuccessionPending}
	cases := []struct {
		name, ownerType string
		c               *SuccessionCase
		repVerified     bool
		want            string
	}{
		{"an individual is never held", "individual", nil, false, ""},
		{"an individual with a reported death is not held", "individual", pending, false, ""},
		{"a succession without a case", "succession", nil, true, PayoutHeldSuccessionNotVerified},
		{"a pending succession", "succession", pending, true, PayoutHeldSuccessionNotVerified},
		{"a verified succession, representative not verified", "succession", verified, false, PayoutHeldRepresentativeNotVerified},
		{"cleared", "succession", verified, true, ""},
	}
	for _, tc := range cases {
		if got := PayoutHoldReason(tc.ownerType, tc.c, tc.repVerified); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}
