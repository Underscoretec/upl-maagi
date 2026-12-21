// Package domain — recurring_schedule.go
//
// The invoice-first rolling generator materialises only the NEXT obligation as
// it comes due (± a per-agency lead time), never the speculative future. This
// file provides the pure period-planning computation the generator's sweeper
// runs: given a lease's resolved PaymentProfile, its term, the periods already
// issued, and "now", it yields exactly the recurring periods that should be
// issued right now.
//
// It reuses EffectiveSchedule's canonical-anchor arithmetic (the same math the
// legacy generatePaymentSchedule loop uses) so invoice periods align 1:1 with
// the schedule periods a schedule-mode lease would have had.
package domain

import (
	"time"

	"maagi/internal/shared/scheduling"
)

// maxRecurringPeriods caps the anchor walk so a mis-set lease term (e.g. a
// far-future end date) can never spin the sweeper: 600 monthly periods = 50
// years, far beyond any real lease.
const maxRecurringPeriods = 600

// PeriodToIssue describes one recurring billing period the rolling generator
// should materialise as an invoice: its canonical period bounds and due date.
// All times are midnight UTC.
type PeriodToIssue struct {
	// PeriodStart is the canonical anchor: the first day of the period's first
	// month. It is the (lease_id, billing_role=recurring, period_start) identity
	// key component, so it must be computed identically on every sweep.
	PeriodStart time.Time
	// PeriodEnd is the last day of the period (inclusive).
	PeriodEnd time.Time
	// DueDate is when this period's payment is due (advance vs arrears aware).
	DueDate time.Time
}

// CanonicalPeriodStart returns the canonical period-start date (first of the
// anchor month, midnight UTC) for an (anchorYear, anchorMonth) pair. Exposed so
// callers can build the same key the invoice store persists.
func CanonicalPeriodStart(anchorYear int, anchorMonth time.Month) time.Time {
	return time.Date(anchorYear, anchorMonth, 1, 0, 0, 0, 0, time.UTC)
}

// periodDateKey normalises a period-start to a day-granular string key so
// equality is robust to any time-of-day/timezone drift on stored values.
func periodDateKey(t time.Time) string {
	return t.UTC().Format("2006-01-02")
}

// DuePeriodsToIssue walks the lease's recurring schedule and returns every
// period that (a) is not already issued and (b) is due within leadTimeDays of
// now — i.e. dueDate <= now + leadTimeDays. That predicate deliberately covers
// both the imminent next period AND any already-overdue periods that were never
// issued (arrears catch-up), while excluding the speculative future beyond the
// lead-time horizon.
//
// Recurring periods begin AFTER the prepaid months (the First Invoice already
// billed those), using the same FirstCanonicalMonth anchor as the legacy
// schedule. Periods whose start falls after leaseEnd are not generated.
//
//   - leaseStart / leaseEnd: the lease term (leaseEnd zero → treated as open-ended,
//     bounded only by the lead-time horizon + the iteration cap).
//   - now: the sweep instant.
//   - leadTimeDays: profile.EffectiveLeadTimeDays() — how far ahead to issue.
//   - issuedStarts: period-start dates already materialised for this lease
//     (billing_role=recurring). Matched at day granularity.
//   - billingAnchor: the first period MAAGI is responsible for billing (IF-11 —
//     inherited/mid-lease renters). Periods whose start falls in a month BEFORE
//     the anchor's month are skipped (the old system billed them / they belong
//     to an opening balance). Zero = no anchor (bill from the first canonical
//     period, the go-forward default).
//
// The result is ordered oldest-period-first, so a catch-up sweep issues arrears
// before the current period.
func (es EffectiveSchedule) DuePeriodsToIssue(
	leaseStart, leaseEnd, now time.Time,
	leadTimeDays int,
	issuedStarts []time.Time,
	billingAnchor time.Time,
) []PeriodToIssue {
	// Backward-compatible wrapper: the legacy relative lead-time behaviour is a
	// GenerationSchedule in relative mode. Preserved for callers/tests that pass a
	// bare lead-time; the body lives in DuePeriodsToIssueWithSchedule.
	return es.DuePeriodsToIssueWithSchedule(
		leaseStart, leaseEnd, now,
		scheduling.GenerationSchedule{Mode: scheduling.GenerationModeRelative, LeadDays: leadTimeDays},
		issuedStarts, billingAnchor,
	)
}

// DuePeriodsToIssueWithSchedule is the generation-schedule-aware walk (config
// reorg axis F). It issues every not-yet-issued period whose GENERATION DATE has
// arrived (genDate <= now), using the tenant's GenerationSchedule to compute that
// date per period:
//
//   - relative: genDate = dueDate - LeadDays (the legacy behaviour — issuing a
//     period is equivalent to the old "dueDate <= now + leadTimeDays" predicate,
//     so relative mode is byte-for-byte parity with DuePeriodsToIssue's prior body).
//   - absolute: genDate = AbsoluteDay of the month PRECEDING the period's due
//     month — a fixed, calendar-predictable run date (e.g. "the 25th") that lands
//     ahead of the due date. AbsoluteDay is 1..28 so it exists in every month.
//
// genDates advance monotonically with the period anchor in both modes, so the
// walk stops at the first period whose genDate is still in the future. All other
// semantics (prepaid skip, lease-end bound, IF-11 billing anchor, oldest-first
// arrears catch-up) are unchanged.
func (es EffectiveSchedule) DuePeriodsToIssueWithSchedule(
	leaseStart, leaseEnd, now time.Time,
	sched scheduling.GenerationSchedule,
	issuedStarts []time.Time,
	billingAnchor time.Time,
) []PeriodToIssue {
	issued := make(map[string]bool, len(issuedStarts))
	for _, s := range issuedStarts {
		issued[periodDateKey(s)] = true
	}

	var anchorMonthStart time.Time
	if !billingAnchor.IsZero() {
		anchorMonthStart = CanonicalPeriodStart(billingAnchor.Year(), billingAnchor.Month())
	}

	prepaidMonths := es.Profile.FirstPayment.EffectivePrepaidRentMonths(es.Profile.Frequency)
	anchorYear, anchorMonth := es.FirstCanonicalMonth(leaseStart, prepaidMonths)

	var out []PeriodToIssue
	for i := 0; i < maxRecurringPeriods; i++ {
		periodStart := CanonicalPeriodStart(anchorYear, anchorMonth)

		// Stop once the period begins after the lease ends.
		if !leaseEnd.IsZero() && periodStart.After(leaseEnd) {
			break
		}

		// IF-11: skip periods before the onboarding billing anchor (the old
		// system billed them / opening balance covers them).
		if !anchorMonthStart.IsZero() && periodStart.Before(anchorMonthStart) {
			anchorYear, anchorMonth = es.AdvanceCanonicalMonth(anchorYear, anchorMonth)
			continue
		}

		dueDate := es.DueDateForPeriod(anchorYear, anchorMonth)

		// Stop once this period's generation date is still in the future: genDates
		// advance monotonically with the anchor, so nothing further is due yet.
		if generationDate(sched, dueDate).After(now) {
			break
		}

		if !issued[periodDateKey(periodStart)] {
			nextY, nextM := es.AdvanceCanonicalMonth(anchorYear, anchorMonth)
			periodEnd := CanonicalPeriodStart(nextY, nextM).AddDate(0, 0, -1)
			out = append(out, PeriodToIssue{
				PeriodStart: periodStart,
				PeriodEnd:   periodEnd,
				DueDate:     dueDate,
			})
		}

		anchorYear, anchorMonth = es.AdvanceCanonicalMonth(anchorYear, anchorMonth)
	}

	return out
}

// generationDate returns the instant a period's invoice should be generated,
// given the tenant's GenerationSchedule and the period's due date. See
// DuePeriodsToIssueWithSchedule for the per-mode semantics.
func generationDate(sched scheduling.GenerationSchedule, dueDate time.Time) time.Time {
	if sched.Mode == scheduling.GenerationModeAbsolute {
		// AbsoluteDay of the month preceding the due month (UTC midnight).
		dueMonthStart := CanonicalPeriodStart(dueDate.Year(), dueDate.Month())
		genMonth := dueMonthStart.AddDate(0, -1, 0)
		return time.Date(genMonth.Year(), genMonth.Month(), sched.AbsoluteDay, 0, 0, 0, 0, time.UTC)
	}
	// relative (default): LeadDays before the due date.
	return dueDate.Add(-time.Duration(sched.LeadDays) * 24 * time.Hour)
}

// BilledPeriod is the span [Start, End] (inclusive days) an existing invoice
// already bills for a lease — imported or generated.
type BilledPeriod struct {
	Start time.Time
	End   time.Time
}

// overlaps reports whether p and the period [start, end] share at least one day.
func (p BilledPeriod) overlaps(start, end time.Time) bool {
	return !p.Start.After(end) && !p.End.Before(start)
}

// FillMode says which unbilled periods a generation run may issue.
type FillMode int

const (
	// FillForward issues only periods after the lease's latest billed day: the
	// daily run continues the billing timeline and never fills a hole behind it
	// (holes come from imports; filling them is a reconciliation's job).
	FillForward FillMode = iota
	// FillAll issues every unbilled period (a reconciliation without a range).
	FillAll
	// FillRange issues the unbilled periods inside [From, To] (the gaps in the
	// imported data) and from BillingStarts on (the agency's go-live); never the
	// months between, which the previous system billed.
	FillRange
)

// FillPolicy is a run's FillMode with its range (compared by month). FillRange
// uses From, To and BillingStarts; FillForward uses BillingStarts alone, as a
// floor: no period starting before the agency's go-live.
type FillPolicy struct {
	Mode          FillMode
	From          time.Time
	To            time.Time
	BillingStarts time.Time
	// Hold: the agency is not billing in MAAGI yet (an import being validated).
	// FillForward issues nothing; FillRange issues nothing after To.
	Hold bool
}

// KeepUnbilledPeriods narrows the periods the schedule says are due to the ones
// the run may issue for a lease:
//
//   - A period that overlaps any day an existing invoice bills is always dropped.
//     Matching on exact start dates is not enough: an imported quarterly invoice
//     for January covers January to March, so a generated quarter starting in
//     March would bill March twice.
//   - Then the policy applies (see FillMode).
func KeepUnbilledPeriods(due []PeriodToIssue, billed []BilledPeriod, policy FillPolicy) []PeriodToIssue {
	month := func(t time.Time) time.Time {
		if t.IsZero() {
			return t
		}
		return CanonicalPeriodStart(t.Year(), t.Month())
	}
	var lastBilled time.Time
	for _, b := range billed {
		if b.End.After(lastBilled) {
			lastBilled = b.End
		}
	}
	from, to, billingStarts := month(policy.From), month(policy.To), month(policy.BillingStarts)

	kept := make([]PeriodToIssue, 0, len(due))
	for _, p := range due {
		switch policy.Mode {
		case FillForward:
			if policy.Hold {
				continue
			}
			if !lastBilled.IsZero() && !p.PeriodStart.After(lastBilled) {
				continue
			}
			// The agency's go-live: the previous system billed every period that
			// starts before it, so the daily run never does.
			if !billingStarts.IsZero() && p.PeriodStart.Before(billingStarts) {
				continue
			}
		case FillRange:
			if !from.IsZero() && p.PeriodStart.Before(from) {
				continue
			}
			if p.PeriodStart.After(to) && (policy.Hold || p.PeriodStart.Before(billingStarts)) {
				continue
			}
		}
		covered := false
		for _, b := range billed {
			if b.overlaps(p.PeriodStart, p.PeriodEnd) {
				covered = true
				break
			}
		}
		if !covered {
			kept = append(kept, p)
		}
	}
	return kept
}
