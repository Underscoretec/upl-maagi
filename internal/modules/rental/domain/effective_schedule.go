// Package domain — effective_schedule.go
//
// EffectiveSchedule wraps a PaymentProfile and exposes a single NextDueDate
// method that is the authoritative "when is the next payment due?" computation
// for every code path in the system.
//
// # Semantics
//
// For a given lastDueDate the next due date is the first day-of-month anchor
// that falls STRICTLY AFTER lastDueDate, advanced by the cadence's period
// length and then rolled to the configured DueDay (with DueDayOverflow applied
// when the day does not exist in the target month).
//
//   - advance: the due date is the DueDay of the FIRST month of the new period.
//   - arrears:  the due date is the DueDay of the month AFTER the LAST month of
//     the new period (i.e. the payment is due at the end of the period).
//
// # Worked examples (from the locked proposal)
//
// Monthly + advance + due_day=5:
//
//	last=2026-05-05 → next=2026-06-05
//	last=2026-06-05 → next=2026-07-05
//
// Monthly + arrears + due_day=5:
//
//	last=2026-06-05 (covers May) → next=2026-07-05 (covers June)
//
// Quarterly + advance + due_day=15, lease start Apr 1 2026:
//
//	last=2026-04-15 → next=2026-07-15
//	last=2026-07-15 → next=2026-10-15
//
// Quarterly + arrears + due_day=15:
//
//	last=2026-07-15 → next=2026-10-15
//
// due_day=31 + clamp in February → Feb 28/29.
// due_day=31 + next_month in February → Mar 1.
package domain

import (
	"time"
)

// EffectiveSchedule wraps a resolved PaymentProfile and exposes the cadence
// arithmetic. Construct it with the result of LeaseSettingsResolver.Resolve().
//
// All methods are pure functions: no I/O, no state mutation.
type EffectiveSchedule struct {
	Profile PaymentProfile
}

// NextDueDate computes the next due date STRICTLY AFTER lastDueDate.
//
// Algorithm:
//  1. Advance the year/month of lastDueDate by one cadence period
//     (profile.Frequency.MonthsPerPeriod()) using pure integer arithmetic so
//     that the day-of-month in lastDueDate never bleeds into the target month.
//  2. Set the day to profile.DueDay.  When the day overflows (e.g. day 31 in
//     February), apply DueDayOverflow:
//     - clamp     → use the last day of the month.
//     - next_month → roll forward to the 1st of the following month.
//
// The returned time is always at midnight UTC.
//
// Important: we advance the month using addMonthsToYearMonth (not AddDate) so
// that a lastDueDate of 2026-03-31 with a monthly cadence targets April
// (month 4), not May — Go's AddDate(0,1,0) on March 31 normalises to May 1
// because "April 31" does not exist.
//
// CAUTION: this method advances from the actual month of lastDueDate, not from
// a "canonical period" month. For schedules where the DueDayOverflow=next_month
// policy may have pushed a due date into the following calendar month, use
// DueDateForPeriod / AdvanceCanonicalMonth to iterate via canonical anchors
// instead. The schedule generator loop uses that approach.
func (es EffectiveSchedule) NextDueDate(lastDueDate time.Time) time.Time {
	months := es.Profile.Frequency.MonthsPerPeriod()

	// Advance the year/month by `months` using integer arithmetic, then
	// apply the configured DueDay into that target month.
	targetYear, targetMonth := addMonthsToYearMonth(lastDueDate.Year(), lastDueDate.Month(), months)

	return applyDueDay(targetYear, targetMonth, es.Profile.DueDay, es.Profile.DueDayOverflow)
}

// DueDateForPeriod returns the due date for the period whose canonical anchor
// falls in (anchorYear, anchorMonth). For advance basis the anchor IS the first
// month of the period. For arrears basis the anchor is the first month of the
// period and the due date is placed in the month AFTER the last month of that
// period.
//
// This method is the correct building block for schedule generators: iterate
// over canonical anchors (via AdvanceCanonicalMonth) rather than iterating over
// actual due dates (which can shift months when DueDayOverflow=next_month).
func (es EffectiveSchedule) DueDateForPeriod(anchorYear int, anchorMonth time.Month) time.Time {
	var targetYear int
	var targetMonth time.Month

	if es.Profile.Basis == BillingBasisArrears {
		months := es.Profile.Frequency.MonthsPerPeriod()
		// Arrears: payment due in the month after the last month of the period.
		targetYear, targetMonth = addMonthsToYearMonth(anchorYear, anchorMonth, months)
	} else {
		targetYear = anchorYear
		targetMonth = anchorMonth
	}

	return applyDueDay(targetYear, targetMonth, es.Profile.DueDay, es.Profile.DueDayOverflow)
}

// AdvanceCanonicalMonth advances the anchor (year, month) by one cadence period.
// Use together with DueDateForPeriod to iterate over a schedule without the
// month-bleeding problem that NextDueDate has when DueDayOverflow=next_month
// pushes a due date into the following month.
func (es EffectiveSchedule) AdvanceCanonicalMonth(anchorYear int, anchorMonth time.Month) (int, time.Month) {
	return addMonthsToYearMonth(anchorYear, anchorMonth, es.Profile.Frequency.MonthsPerPeriod())
}

// FirstCanonicalMonth returns the canonical anchor month for the first period
// of a new lease, taking into account prepaid months offset.
//
// For advance basis: the anchor is the first non-prepaid month.
// For arrears basis: the anchor is also the first non-prepaid month (the due
// date for that period will be placed at the end of that period by DueDateForPeriod).
func (es EffectiveSchedule) FirstCanonicalMonth(leaseStart time.Time, prepaidMonths int) (int, time.Month) {
	return addMonthsToYearMonth(leaseStart.Year(), leaseStart.Month(), prepaidMonths)
}

// addMonthsToYearMonth adds n months to (year, month) using pure integer
// arithmetic, returning the resulting (year, month) pair. This avoids the
// day-overflow normalisation that time.AddDate introduces.
func addMonthsToYearMonth(year int, month time.Month, n int) (int, time.Month) {
	total := int(month) - 1 + n // zero-based month index
	newYear := year + total/12
	newMonth := time.Month(total%12 + 1)
	return newYear, newMonth
}

// applyDueDay places the configured due-day within targetYear/targetMonth,
// applying the overflow policy when the day does not exist in the month.
//
// Returns midnight UTC on the resulting date.
func applyDueDay(year int, month time.Month, dueDay int, overflow DueDayOverflow) time.Time {
	// Special sentinel: dueDay == 0 means "last day of month".
	if dueDay == 0 {
		// First day of the following month minus one day.
		nextMonth := time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC)
		return nextMonth.AddDate(0, 0, -1)
	}

	// Determine last day of the target month by checking if the constructed date
	// normalises correctly.  time.Date normalises overflow automatically: if we
	// ask for February 31, Go gives us March 2 (or 3 in a leap year). We detect
	// this by comparing the resulting day to dueDay.
	candidate := time.Date(year, month, dueDay, 0, 0, 0, 0, time.UTC)

	if candidate.Day() == dueDay {
		// Day exists in the target month — no overflow.
		return candidate
	}

	// Day overflowed (e.g. Feb 31 → Mar 2 or 3). Apply the overflow policy.
	switch overflow {
	case DueDayOverflowNextMonth:
		// Roll forward to the 1st of the next month (month+1 day 1).
		return time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC)
	default:
		// clamp — use the last real day of the target month.
		// The first day of (month+1) minus one day gives last-day-of-month.
		firstOfNext := time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC)
		return firstOfNext.AddDate(0, 0, -1)
	}
}

// FirstDueDate computes the very first due date for a new lease.
//
// This is the due date of the first recurring payment, which may differ from
// the simple "next due date after lease start" because:
//   - The lease may have prepaid rent months (the schedule cursor must skip
//     those months).
//   - The due date must not precede lease.StartDate (use the following period's
//     due date if the first natural due date falls before the lease start).
//
// Parameters:
//   - leaseStart: the lease's start date (from which period alignment is derived).
//   - prepaidMonths: the number of months covered by the first payment snapshot.
//     These months are excluded from the recurring schedule.
//
// Returns midnight UTC on the resulting date.
func (es EffectiveSchedule) FirstDueDate(leaseStart time.Time, prepaidMonths int) time.Time {
	// The schedule cursor starts after the prepaid months elapse.
	// Use canonical month arithmetic to avoid day overflow.
	anchorYear, anchorMonth := es.FirstCanonicalMonth(leaseStart, prepaidMonths)

	// Compute the due date for the first period using the canonical anchor.
	candidate := es.DueDateForPeriod(anchorYear, anchorMonth)

	// If the candidate falls before the lease start date, advance by one cadence period.
	// This can happen when DueDayOverflow=clamp produces a date at/before leaseStart.
	if candidate.Before(leaseStart) {
		nextAnchorYear, nextAnchorMonth := es.AdvanceCanonicalMonth(anchorYear, anchorMonth)
		candidate = es.DueDateForPeriod(nextAnchorYear, nextAnchorMonth)
	}

	return candidate
}
