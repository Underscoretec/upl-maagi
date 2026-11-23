package handlers

import (
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

// TestBuildSearchQuery_CurrencyAwareMoney verifies that buildSearchQuery
// converts price/rent/income filter amounts from major units (user input,
// float64) into minor-unit Money using the ISO 4217 exponent of the
// request's Currency — NOT a hardcoded ×100.
//
// The previous implementation did int64(*amount * 100) unconditionally.
// For XOF (exponent=0) that shifts filter thresholds by 100× — a user
// filtering "properties over 10,000,000 XOF" was actually being queried
// against "1,000,000,000 XOF", silently returning empty result sets.
func TestBuildSearchQuery_CurrencyAwareMoney(t *testing.T) {
	// Minimal handler — buildSearchQuery is a pure mapping function that
	// doesn't touch any injected dependency.
	h := &SearchHandler{}

	cases := []struct {
		name       string
		currency   string
		majorInput float64
		wantMinor  int64
	}{
		{"XOF preserves whole units (exponent=0)", "XOF", 50000, 50000},
		{"XAF preserves whole units (exponent=0)", "XAF", 12345, 12345},
		{"USD scales by 100 (exponent=2)", "USD", 100.50, 10050},
		{"EUR scales by 100 (exponent=2)", "EUR", 250, 25000},
		{"KWD scales by 1000 (exponent=3)", "KWD", 5.5, 5500},
		{"Empty currency defaults to XOF", "", 42000, 42000},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			amt := tc.majorInput
			req := SearchRequest{
				Currency:        tc.currency,
				MinSalesPrice:   &amt,
				MaxSalesPrice:   &amt,
				MinMonthlyRent:  &amt,
				MaxMonthlyRent:  &amt,
				MinRenterIncome: &amt,
				MaxRenterIncome: &amt,
			}

			q := h.buildSearchQuery(req)

			// Financial filters — 4 sites (Min/Max SalesPrice, Min/Max MonthlyRent)
			if q.Financial == nil {
				t.Fatal("expected Financial filters to be set")
			}
			for _, m := range []struct {
				field string
				money *sharedDomain.Money
			}{
				{"MinSalesPrice", q.Financial.MinSalesPrice},
				{"MaxSalesPrice", q.Financial.MaxSalesPrice},
				{"MinMonthlyRent", q.Financial.MinMonthlyRent},
				{"MaxMonthlyRent", q.Financial.MaxMonthlyRent},
			} {
				if m.money == nil {
					t.Errorf("%s is nil, want *Money{Amount:%d}", m.field, tc.wantMinor)
					continue
				}
				if m.money.Amount != tc.wantMinor {
					t.Errorf("%s.Amount = %d, want %d (currency=%q, majorInput=%v)",
						m.field, m.money.Amount, tc.wantMinor, tc.currency, tc.majorInput)
				}
			}

			// Renter income filters — 2 more sites
			if q.Renter == nil {
				t.Fatal("expected Renter filters to be set")
			}
			for _, m := range []struct {
				field string
				money *sharedDomain.Money
			}{
				{"MinIncome", q.Renter.MinIncome},
				{"MaxIncome", q.Renter.MaxIncome},
			} {
				if m.money == nil {
					t.Errorf("%s is nil, want *Money{Amount:%d}", m.field, tc.wantMinor)
					continue
				}
				if m.money.Amount != tc.wantMinor {
					t.Errorf("%s.Amount = %d, want %d (currency=%q)",
						m.field, m.money.Amount, tc.wantMinor, tc.currency)
				}
			}
		})
	}
}
