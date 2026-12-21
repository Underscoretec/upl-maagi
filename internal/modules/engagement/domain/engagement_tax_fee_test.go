package domain

import (
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

func taxEngagement(t *testing.T, amount float64, start, end *time.Time) *Engagement {
	t.Helper()
	e, err := NewEngagement(sharedDomain.NewID(), sharedDomain.NewID(), EngagementTypeTax, sharedDomain.NewID(), sharedDomain.NewID())
	if err != nil {
		t.Fatal(err)
	}
	e.CommissionType = CommissionTypeFixed
	e.CommissionAmount = &amount
	e.StartDate, e.EndDate = start, end
	return e
}

func d(y int, m time.Month, day int) *time.Time {
	v := time.Date(y, m, day, 0, 0, 0, 0, time.UTC)
	return &v
}

func TestTaxFeeFor(t *testing.T) {
	cases := []struct {
		name     string
		e        *Engagement
		year     int
		ok       bool
		amount   float64
		from, to *time.Time
	}{
		{"full year", taxEngagement(t, 73_000, d(2025, 6, 1), nil), 2026, true, 73_000, d(2026, 1, 1), d(2026, 12, 31)},
		{"starts 1 March: 306 of 365 days", taxEngagement(t, 73_000, d(2026, 3, 1), nil), 2026, true, 73_000.0 * 306 / 365, d(2026, 3, 1), d(2026, 12, 31)},
		{"ends 30 June: 181 of 365 days", taxEngagement(t, 73_000, d(2024, 1, 1), d(2026, 6, 30)), 2026, true, 73_000.0 * 181 / 365, d(2026, 1, 1), d(2026, 6, 30)},
		{"leap year has 366 days", taxEngagement(t, 73_200, d(2028, 7, 1), nil), 2028, true, 73_200.0 * 184 / 366, d(2028, 7, 1), d(2028, 12, 31)},
		{"no start date: from 1 January", taxEngagement(t, 50_000, nil, nil), 2026, true, 50_000, d(2026, 1, 1), d(2026, 12, 31)},
		{"starts next year: nothing", taxEngagement(t, 73_000, d(2027, 1, 1), nil), 2026, false, 0, nil, nil},
		{"ended last year: nothing", taxEngagement(t, 73_000, d(2024, 1, 1), d(2025, 12, 31)), 2026, false, 0, nil, nil},
		{"zero fee: nothing", taxEngagement(t, 0, d(2026, 1, 1), nil), 2026, false, 0, nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fee, ok := c.e.TaxFeeFor(c.year)
			if ok != c.ok {
				t.Fatalf("ok = %v, want %v", ok, c.ok)
			}
			if !ok {
				return
			}
			if diff := fee.Amount - c.amount; diff > 0.001 || diff < -0.001 {
				t.Fatalf("amount = %f, want %f", fee.Amount, c.amount)
			}
			if !fee.From.Equal(*c.from) || !fee.To.Equal(*c.to) {
				t.Fatalf("covered %s–%s, want %s–%s", fee.From, fee.To, c.from, c.to)
			}
		})
	}

	// Only fixed-fee tax engagements charge a yearly fee.
	pct := taxEngagement(t, 73_000, nil, nil)
	pct.CommissionType = CommissionTypePercent
	if _, ok := pct.TaxFeeFor(2026); ok {
		t.Fatal("a percentage tax engagement charges no yearly fee")
	}
	rental := taxEngagement(t, 73_000, nil, nil)
	rental.EngagementType = EngagementTypeRental
	if _, ok := rental.TaxFeeFor(2026); ok {
		t.Fatal("a rental engagement charges no yearly tax fee")
	}
}
