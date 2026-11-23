package domain_test

import (
	"testing"

	"maagi/internal/modules/rental/domain"
)

func intp(i int) *int { return &i }

// TestPaymentProfile_EffectiveGraceDays verifies that nil grace_days means
// "treat as 0" (legacy "due day == late day" behaviour) and that an explicit
// 0 is distinct from nil — both return 0, but the nil case lets the resolver
// fall through to a higher-tier default if one exists.
func TestPaymentProfile_EffectiveGraceDays(t *testing.T) {
	cases := []struct {
		name  string
		grace *int
		want  int
	}{
		{"nil (not set) → 0", nil, 0},
		{"explicit 0 (legacy semantics) → 0", intp(0), 0},
		{"4 (Ivorian default after retrofit) → 4", intp(4), 4},
		{"14 (KCRA-style tolerance) → 14", intp(14), 14},
		{"31 (boundary)", intp(31), 31},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := domain.PaymentProfile{GraceDays: tc.grace}
			if got := p.EffectiveGraceDays(); got != tc.want {
				t.Errorf("EffectiveGraceDays() = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestPaymentProfile_Validate_GraceDays exercises the grace_days validation
// rule added to PaymentProfile.Validate. Bounds: 0..31 inclusive when set;
// nil bypasses validation entirely (resolver-merge handles fall-through).
func TestPaymentProfile_Validate_GraceDays(t *testing.T) {
	base := domain.PaymentProfile{
		Basis:          domain.BillingBasisAdvance,
		Frequency:      domain.PaymentFrequencyMonthly,
		DueDay:         1,
		DueDayOverflow: domain.DueDayOverflowClamp,
	}
	cases := []struct {
		name      string
		grace     *int
		expectErr bool
	}{
		{"nil → ok", nil, false},
		{"0 → ok", intp(0), false},
		{"15 → ok", intp(15), false},
		{"31 → ok (boundary)", intp(31), false},
		{"-1 → err", intp(-1), true},
		{"32 → err", intp(32), true},
		{"365 → err", intp(365), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := base
			p.GraceDays = tc.grace
			err := p.Validate()
			if tc.expectErr && err == nil {
				t.Errorf("expected validation error for grace_days=%v, got nil", tc.grace)
			}
			if !tc.expectErr && err != nil {
				t.Errorf("expected no error for grace_days=%v, got: %v", tc.grace, err)
			}
		})
	}
}
