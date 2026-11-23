package domain

import "time"

// DerivePeriodIndex returns the 1-based, lease-relative ordinal of the rent
// period that d falls into, given the lease anchor and cadence. Mirrors the
// PL/pgSQL function rental.period_index() in migration
// 20260605162702_create_period_index_function.sql byte-for-byte so the
// runtime matcher and the backfill SQL agree on every input.
//
// Periods are anchored to the lease's start_date (passed as anchor), NOT
// calendar quarters. A quarterly lease starting Feb 15 has periods
// Feb 15 – May 14, May 15 – Aug 14, etc. — never aligned to Q1/Q2/Q3/Q4.
//
// d before anchor produces a clamped result of 1; the caller (the recurring
// payment matcher) must check d.Before(anchor) explicitly and treat it as
// "before lease start" before applying. This separation lets the same
// function handle early-payment edges (Dec 28 for a Jan 5 anchor → clamp to
// period 1) without rejecting them silently inside the math.
//
// See proposal:
//
//	docs/proposals/agency/leases/lease-payment-grace-period-and-period-matching.md
//
// (§4.2 + Appendix E.1).
func DerivePeriodIndex(d, anchor time.Time, freq PaymentFrequency, basis BillingBasis) int {
	mpp := freq.MonthsPerPeriod()
	if mpp == 0 {
		// Unknown frequency — defensive default (validator should have caught).
		return 1
	}
	off := monthsBetween(anchor, d)

	var idx int
	switch basis {
	case BillingBasisAdvance:
		idx = (off / mpp) + 1
	case BillingBasisArrears:
		idx = off / mpp
	default:
		return 1
	}
	if idx < 1 {
		return 1
	}
	return idx
}

// monthsBetween returns the integer count of completed whole months from
// anchor to d, with day precision: Feb 15 → May 14 = 2 months, not 3.
// Mirrors the SQL formula in rental.period_index() byte-for-byte.
//
// Day precision matters for non-monthly cadences whose periods are anchored
// to a specific day-of-month. Without it, a payment dated on the day BEFORE
// the period boundary would land in the next period instead of completing
// the current one.
func monthsBetween(anchor, d time.Time) int {
	m := (d.Year()-anchor.Year())*12 + int(d.Month()-anchor.Month())
	if d.Day() < anchor.Day() {
		m--
	}
	return m
}

// PeriodRange returns the half-open [start, endExcl) date range that period
// idx covers, given the lease anchor and cadence. Useful for label rendering
// ("Feb 15 – May 14 2026") and for the "covers …" operator tooltip.
//
// Note that the returned start preserves the anchor day-of-month, so for a
// quarterly anchor of Feb 15, period 2 starts on May 15 — never May 1.
func PeriodRange(anchor time.Time, freq PaymentFrequency, idx int) (start, endExcl time.Time) {
	mpp := freq.MonthsPerPeriod()
	start = anchor.AddDate(0, (idx-1)*mpp, 0)
	endExcl = anchor.AddDate(0, idx*mpp, 0)
	return
}
