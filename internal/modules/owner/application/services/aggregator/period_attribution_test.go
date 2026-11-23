package aggregator

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFirstCoveredMonth_MonthlyIsNoOp(t *testing.T) {
	cases := []struct {
		name   string
		anchor time.Time
		basis  BillingBasis
	}{
		{"monthly+advance — middle of month", time.Date(2026, 7, 15, 10, 30, 0, 0, time.UTC), BillingBasisAdvance},
		{"monthly+arrears — end of month", time.Date(2026, 7, 31, 23, 59, 0, 0, time.UTC), BillingBasisArrears},
		{"monthly+advance — first of month", time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), BillingBasisAdvance},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := FirstCoveredMonth(c.anchor, c.basis, "monthly")
			want := time.Date(c.anchor.Year(), c.anchor.Month(), 1, 0, 0, 0, 0, c.anchor.Location())
			assert.Equal(t, want, got, "monthly cadence: FirstCoveredMonth must return the anchor's calendar month start")
		})
	}
}

func TestFirstCoveredMonth_UnwiredFallsBackToMonthly(t *testing.T) {
	anchor := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)

	// Empty Basis OR empty Frequency degrades to the anchor's calendar month
	// (monthly-equivalent behaviour) so legacy bootstrap paths and unit tests
	// that don't wire the schedule attributes provider keep working.
	got1 := FirstCoveredMonth(anchor, "", "")
	got2 := FirstCoveredMonth(anchor, BillingBasisAdvance, "")
	got3 := FirstCoveredMonth(anchor, "", "quarterly")
	want := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, want, got1, "empty basis + empty frequency must fall back to monthly")
	assert.Equal(t, want, got2, "empty frequency must fall back to monthly")
	assert.Equal(t, want, got3, "empty basis must fall back to monthly")
}

func TestFirstCoveredMonth_AdvanceUnchanged(t *testing.T) {
	// Advance: anchor is at the start of the consumed window.
	// First covered month == anchor's calendar month.
	cases := []struct {
		freq   string
		anchor time.Time
		want   time.Time
	}{
		{"bimonthly", time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)},
		{"quarterly", time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)},
		{"quadrimonthly", time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)},
		{"semi_annually", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"annually", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
	}
	for _, c := range cases {
		t.Run(c.freq, func(t *testing.T) {
			got := FirstCoveredMonth(c.anchor, BillingBasisAdvance, c.freq)
			assert.Equal(t, c.want, got, "advance cadences must keep anchor's calendar month")
		})
	}
}

func TestFirstCoveredMonth_ArrearsRollsBack(t *testing.T) {
	// Arrears: anchor is at the END of the consumed window.
	// First covered month is (months_per_period - 1) months BEFORE anchor.
	cases := []struct {
		name   string
		freq   string
		anchor time.Time
		want   time.Time
	}{
		{"bimonthly arrears — Aug due covers Jul-Aug",
			"bimonthly",
			time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC),
			time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)},
		{"quarterly arrears — Sep due covers Jul-Sep",
			"quarterly",
			time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC),
			time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)},
		{"quadrimonthly arrears — Oct due covers Jul-Oct",
			"quadrimonthly",
			time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC),
			time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)},
		{"semi_annually arrears — Dec due covers Jul-Dec",
			"semi_annually",
			time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
			time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)},
		{"annually arrears — Dec due covers Jan-Dec",
			"annually",
			time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
			time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"quarterly arrears — Feb due covers Dec(prev)-Jan-Feb (year boundary)",
			"quarterly",
			time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC),
			time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := FirstCoveredMonth(c.anchor, BillingBasisArrears, c.freq)
			assert.Equal(t, c.want, got)
		})
	}
}

func TestFirstCoveredMonth_PreservesLocation(t *testing.T) {
	loc, err := time.LoadLocation("Africa/Abidjan")
	if err != nil {
		t.Skip("tz data unavailable")
	}
	anchor := time.Date(2026, 9, 30, 12, 0, 0, 0, loc)
	got := FirstCoveredMonth(anchor, BillingBasisArrears, "quarterly")
	assert.Equal(t, loc, got.Location(), "FirstCoveredMonth must preserve the anchor's timezone")
	assert.Equal(t, 2026, got.Year())
	assert.Equal(t, time.July, got.Month())
}
