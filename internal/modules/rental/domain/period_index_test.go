package domain_test

import (
	"testing"

	"maagi/internal/modules/rental/domain"
)

// mustDate is defined in payment_profile_test.go in the same package.

// TestDerivePeriodIndex covers every cadence × basis × edge-case combination
// that the matcher will see. Mirrors the assertions in rental.period_index()
// (migration 20260605162702) so the Go and SQL implementations stay aligned.
func TestDerivePeriodIndex(t *testing.T) {
	cases := []struct {
		name      string
		d, anchor string
		freq      domain.PaymentFrequency
		basis     domain.BillingBasis
		want      int
	}{
		// ─── Monthly + Advance, anchor 2025-01-05 ───
		{"monthly adv on time", "2025-01-15", "2025-01-05", domain.PaymentFrequencyMonthly, domain.BillingBasisAdvance, 1},
		{"monthly adv day<anchor day → still period 1", "2025-02-04", "2025-01-05", domain.PaymentFrequencyMonthly, domain.BillingBasisAdvance, 1},
		{"monthly adv exactly on anchor day → period 2", "2025-02-05", "2025-01-05", domain.PaymentFrequencyMonthly, domain.BillingBasisAdvance, 2},
		{"monthly adv early payment (day < anchor day) → period 1 clamp", "2025-01-01", "2025-01-05", domain.PaymentFrequencyMonthly, domain.BillingBasisAdvance, 1},
		{"monthly adv pre-anchor (Dec 30 for Jan 5 anchor) → clamp to 1", "2024-12-30", "2025-01-05", domain.PaymentFrequencyMonthly, domain.BillingBasisAdvance, 1},

		// ─── Quarterly + Advance, anchor 2026-02-15 (NOT calendar-aligned) ───
		{"quarterly adv P1 start", "2026-02-15", "2026-02-15", domain.PaymentFrequencyQuarterly, domain.BillingBasisAdvance, 1},
		{"quarterly adv last day of P1 (day<anchor day)", "2026-05-14", "2026-02-15", domain.PaymentFrequencyQuarterly, domain.BillingBasisAdvance, 1},
		{"quarterly adv P2 start (exactly on anchor day)", "2026-05-15", "2026-02-15", domain.PaymentFrequencyQuarterly, domain.BillingBasisAdvance, 2},
		{"quarterly adv mid-P4", "2026-11-30", "2026-02-15", domain.PaymentFrequencyQuarterly, domain.BillingBasisAdvance, 4},
		{"quarterly adv cross-year (P4 spans New Year)", "2027-01-15", "2026-02-15", domain.PaymentFrequencyQuarterly, domain.BillingBasisAdvance, 4},

		// ─── Monthly + Arrears, anchor 2025-01-05 (Feb 5 pays Jan) ───
		{"monthly arr on time → pays Jan", "2025-02-05", "2025-01-05", domain.PaymentFrequencyMonthly, domain.BillingBasisArrears, 1},
		{"monthly arr early (Feb 1) → clamp to 1", "2025-02-01", "2025-01-05", domain.PaymentFrequencyMonthly, domain.BillingBasisArrears, 1},
		{"monthly arr late within next month (Feb 20)", "2025-02-20", "2025-01-05", domain.PaymentFrequencyMonthly, domain.BillingBasisArrears, 1},
		{"monthly arr next period (Mar 5)", "2025-03-05", "2025-01-05", domain.PaymentFrequencyMonthly, domain.BillingBasisArrears, 2},

		// ─── Annual cadence ───
		{"annual P1 (Jun anchor, Dec payment)", "2025-12-01", "2025-06-01", domain.PaymentFrequencyAnnually, domain.BillingBasisAdvance, 1},
		{"annual P2 (Jun anchor, next year)", "2026-06-01", "2025-06-01", domain.PaymentFrequencyAnnually, domain.BillingBasisAdvance, 2},

		// ─── Bi-monthly + Advance, anchor 2025-03-15 (day-15 anchor, exercises day-precision) ───
		{"bimonthly adv P1 start", "2025-03-15", "2025-03-15", domain.PaymentFrequencyBimonthly, domain.BillingBasisAdvance, 1},
		{"bimonthly adv day before P2 boundary", "2025-05-14", "2025-03-15", domain.PaymentFrequencyBimonthly, domain.BillingBasisAdvance, 1},
		{"bimonthly adv P2 start", "2025-05-15", "2025-03-15", domain.PaymentFrequencyBimonthly, domain.BillingBasisAdvance, 2},

		// ─── Quadrimonthly + Arrears, anchor 2025-01-01 ───
		{"quadrimonthly arr P1 (May 1 pays Jan-Apr)", "2025-05-01", "2025-01-01", domain.PaymentFrequencyQuadrimonthly, domain.BillingBasisArrears, 1},
		{"quadrimonthly arr P2 (Sep 1 pays May-Aug)", "2025-09-01", "2025-01-01", domain.PaymentFrequencyQuadrimonthly, domain.BillingBasisArrears, 2},

		// ─── Semi-annual + Advance, anchor 2025-07-15 (mid-year anchor) ───
		{"semi-annual adv P1 start", "2025-07-15", "2025-07-15", domain.PaymentFrequencySemiAnnually, domain.BillingBasisAdvance, 1},
		{"semi-annual adv last day of P1", "2026-01-14", "2025-07-15", domain.PaymentFrequencySemiAnnually, domain.BillingBasisAdvance, 1},
		{"semi-annual adv P2 (cross-year boundary)", "2026-01-15", "2025-07-15", domain.PaymentFrequencySemiAnnually, domain.BillingBasisAdvance, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := domain.DerivePeriodIndex(mustDate(tc.d), mustDate(tc.anchor), tc.freq, tc.basis)
			if got != tc.want {
				t.Errorf("DerivePeriodIndex(d=%s, anchor=%s, %s, %s) = %d, want %d",
					tc.d, tc.anchor, tc.freq, tc.basis, got, tc.want)
			}
		})
	}
}

// TestPeriodRange verifies the inverse: given a period_index, what date
// range does it cover? Anchored to the lease's day-of-month, NOT calendar
// boundaries.
func TestPeriodRange(t *testing.T) {
	cases := []struct {
		name       string
		anchor     string
		freq       domain.PaymentFrequency
		idx        int
		wantStart  string
		wantEndExcl string
	}{
		{"monthly P1 from Jan 5 anchor", "2025-01-05", domain.PaymentFrequencyMonthly, 1, "2025-01-05", "2025-02-05"},
		{"monthly P3 from Jan 5 anchor", "2025-01-05", domain.PaymentFrequencyMonthly, 3, "2025-03-05", "2025-04-05"},
		{"quarterly P1 from Feb 15 anchor", "2026-02-15", domain.PaymentFrequencyQuarterly, 1, "2026-02-15", "2026-05-15"},
		{"quarterly P4 from Feb 15 anchor (cross-year)", "2026-02-15", domain.PaymentFrequencyQuarterly, 4, "2026-11-15", "2027-02-15"},
		{"annual P2 from Jun 1 anchor", "2025-06-01", domain.PaymentFrequencyAnnually, 2, "2026-06-01", "2027-06-01"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotStart, gotEnd := domain.PeriodRange(mustDate(tc.anchor), tc.freq, tc.idx)
			if gotStart.Format("2006-01-02") != tc.wantStart {
				t.Errorf("PeriodRange start = %s, want %s", gotStart.Format("2006-01-02"), tc.wantStart)
			}
			if gotEnd.Format("2006-01-02") != tc.wantEndExcl {
				t.Errorf("PeriodRange endExcl = %s, want %s", gotEnd.Format("2006-01-02"), tc.wantEndExcl)
			}
		})
	}
}
