package aggregator

import "time"

// monthsPerPeriod returns the number of consumed months a single payment of
// the given frequency covers. Mirrors rentalDomain.PaymentFrequency.MonthsPerPeriod
// to avoid the cross-module import. Unknown values (including empty string)
// degrade to 1 so monthly behaviour is preserved for legacy callers and
// any cadence the rental side hasn't introduced yet.
func monthsPerPeriod(frequency string) int {
	switch frequency {
	case "monthly":
		return 1
	case "bimonthly":
		return 2
	case "quarterly":
		return 3
	case "quadrimonthly":
		return 4
	case "semi_annually":
		return 6
	case "annually":
		return 12
	}
	return 1
}

// FirstCoveredMonth returns the first day of the FIRST calendar month the
// payment's consumption window covers. It is the per-cadence-aware
// replacement for the previous "attribution_date's calendar month" logic.
//
// Wave 1E.1.10.2: for monthly cadence the answer is identical to the
// existing behaviour (the anchor date's calendar month is the only
// covered month). For non-monthly cadences the consumed window has
// multiple months and the first one differs by basis:
//
//	advance + quarterly + due_date 2026-07-01  → first covered month: Jul-2026
//	arrears + quarterly + due_date 2026-09-30  → first covered month: Jul-2026
//	arrears + bimonthly + due_date 2026-08-31  → first covered month: Jul-2026
//
// The v1 attribution rule is: attribute the full payment to the first
// covered month. Proportional splits across covered months are a future
// enhancement noted in code TODO. The "first covered month" choice gives
// the owner statement the earliest possible attribution date — owner
// statements for later covered months don't double-count the same cash.
//
// Empty Basis OR Frequency degrades to anchor.Month (monthly behaviour),
// which keeps the function safe to call even when the schedule attributes
// provider is unwired or returns zero values.
func FirstCoveredMonth(anchor time.Time, basis BillingBasis, frequency string) time.Time {
	if frequency == "" || basis == "" {
		return monthStart(anchor)
	}
	months := monthsPerPeriod(frequency)
	if months <= 1 {
		return monthStart(anchor)
	}
	if basis == BillingBasisAdvance {
		// Anchor is at the START of the consumption window.
		return monthStart(anchor)
	}
	// Arrears: anchor is at the END of the consumption window. Roll back
	// (months - 1) calendar months to find the first covered month.
	return addMonths(monthStart(anchor), -(months - 1))
}

// monthStart returns the first instant of t's calendar month, preserving
// the original location/timezone.
func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

// addMonths advances t by n months using pure integer arithmetic on the
// (year, month) fields. Avoids time.AddDate's day-overflow quirk
// (Apr 31 → May 1) — see rental.addMonthsToYearMonth from Wave 1D for the
// production-side equivalent. Day is reset to 1 to match monthStart's
// invariant that this function operates on month anchors.
func addMonths(t time.Time, n int) time.Time {
	y, m, _ := t.Date()
	total := int(m) - 1 + n
	// Floor-divide so negative n stays correct across year boundaries.
	targetYear := y + total/12
	targetMonth := total%12 + 1
	if targetMonth <= 0 {
		targetMonth += 12
		targetYear -= 1
	}
	return time.Date(targetYear, time.Month(targetMonth), 1, 0, 0, 0, 0, t.Location())
}
