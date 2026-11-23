package domain

import (
	"testing"
	"time"
)

func intp(v int) *int { return &v }

func utc(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// monthlyAdvance builds a monthly/advance profile with due_day=1, prepaid=0 and
// the given lead time so tests control the horizon precisely.
func monthlyProfile(basis BillingBasis, dueDay, prepaid, lead int) PaymentProfile {
	p := DefaultPaymentProfile()
	p.Basis = basis
	p.Frequency = PaymentFrequencyMonthly
	p.DueDay = dueDay
	p.DueDayOverflow = DueDayOverflowClamp
	p.FirstPayment.PrepaidRentMonths = intp(prepaid)
	p.LeadTimeDays = intp(lead)
	return p
}

func starts(ps []PeriodToIssue) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.PeriodStart.Format("2006-01-02")
	}
	return out
}

func TestDuePeriodsToIssue_MonthlyAdvance_IssuesOnlyDueSoonNext(t *testing.T) {
	// Lease starts Jan 1; 1 prepaid month → first recurring period is February.
	es := EffectiveSchedule{Profile: monthlyProfile(BillingBasisAdvance, 1, 1, 14)}
	leaseStart := utc(2026, time.January, 1)
	leaseEnd := utc(2026, time.December, 31)
	now := utc(2026, time.January, 20) // horizon = Feb 3

	got := es.DuePeriodsToIssue(leaseStart, leaseEnd, now, 14, nil, time.Time{})

	if want := []string{"2026-02-01"}; !equalStr(starts(got), want) {
		t.Fatalf("expected only the Feb period due-soon, got %v", starts(got))
	}
	// Verify the emitted period bounds + due date.
	p := got[0]
	if !p.DueDate.Equal(utc(2026, time.February, 1)) {
		t.Errorf("due date: want 2026-02-01, got %s", p.DueDate.Format("2006-01-02"))
	}
	if !p.PeriodEnd.Equal(utc(2026, time.February, 28)) {
		t.Errorf("period end: want 2026-02-28, got %s", p.PeriodEnd.Format("2006-01-02"))
	}
}

func TestDuePeriodsToIssue_SkipsAlreadyIssued(t *testing.T) {
	es := EffectiveSchedule{Profile: monthlyProfile(BillingBasisAdvance, 1, 1, 14)}
	leaseStart := utc(2026, time.January, 1)
	leaseEnd := utc(2026, time.December, 31)
	now := utc(2026, time.January, 20)

	// Feb already issued → nothing else is due within the horizon.
	got := es.DuePeriodsToIssue(leaseStart, leaseEnd, now, 14, []time.Time{utc(2026, time.February, 1)}, time.Time{})
	if len(got) != 0 {
		t.Fatalf("expected no periods when the due-soon one is already issued, got %v", starts(got))
	}
}

func TestDuePeriodsToIssue_ArrearsCatchUpIssuesOverdueOldestFirst(t *testing.T) {
	// Monthly arrears, due_day 5, no prepaid. A lease that only just went
	// invoice-mode: the sweep must catch up every unissued overdue period.
	es := EffectiveSchedule{Profile: monthlyProfile(BillingBasisArrears, 5, 0, 14)}
	leaseStart := utc(2026, time.January, 1)
	leaseEnd := utc(2026, time.December, 31)
	now := utc(2026, time.April, 10) // horizon = Apr 24

	got := es.DuePeriodsToIssue(leaseStart, leaseEnd, now, 14, nil, time.Time{})

	// Jan→due Feb5, Feb→due Mar5, Mar→due Apr5 all <= Apr24; Apr→due May5 excluded.
	want := []string{"2026-01-01", "2026-02-01", "2026-03-01"}
	if !equalStr(starts(got), want) {
		t.Fatalf("arrears catch-up: want %v (oldest first), got %v", want, starts(got))
	}
}

func TestDuePeriodsToIssue_DoesNotGenerateBeyondLeaseEnd(t *testing.T) {
	es := EffectiveSchedule{Profile: monthlyProfile(BillingBasisAdvance, 1, 0, 14)}
	leaseStart := utc(2026, time.January, 1)
	leaseEnd := utc(2026, time.March, 31)
	now := utc(2026, time.December, 1) // horizon far past lease end

	got := es.DuePeriodsToIssue(leaseStart, leaseEnd, now, 14, nil, time.Time{})
	want := []string{"2026-01-01", "2026-02-01", "2026-03-01"}
	if !equalStr(starts(got), want) {
		t.Fatalf("lease-end bound: want %v, got %v", want, starts(got))
	}
}

func TestDuePeriodsToIssue_HorizonBoundaryIsInclusive(t *testing.T) {
	es := EffectiveSchedule{Profile: monthlyProfile(BillingBasisAdvance, 15, 0, 10)}
	leaseStart := utc(2026, time.January, 1)
	leaseEnd := utc(2026, time.December, 31)
	// Jan period due Jan 15; now = Jan 5, lead 10 → horizon exactly Jan 15.
	now := utc(2026, time.January, 5)

	got := es.DuePeriodsToIssue(leaseStart, leaseEnd, now, 10, nil, time.Time{})
	if want := []string{"2026-01-01"}; !equalStr(starts(got), want) {
		t.Fatalf("due date on the horizon must be included, got %v", starts(got))
	}
}

func TestDuePeriodsToIssue_BillingAnchorSkipsPreOnboardingPeriods(t *testing.T) {
	// Inherited renter: lease started Jan 2026 (deposit/prepaid paid under the
	// old system), but MAAGI only takes over billing from Sept 2026. Monthly
	// arrears, prepaid 0. now = Dec 10, lead 14 → horizon ~Dec 24.
	es := EffectiveSchedule{Profile: monthlyProfile(BillingBasisArrears, 5, 0, 14)}
	leaseStart := utc(2026, time.January, 1)
	leaseEnd := utc(2027, time.January, 1)
	now := utc(2026, time.December, 10)
	anchor := utc(2026, time.September, 1)

	// Without an anchor: every month from Jan is due (arrears) → many periods.
	noAnchor := es.DuePeriodsToIssue(leaseStart, leaseEnd, now, 14, nil, time.Time{})
	if len(noAnchor) < 10 {
		t.Fatalf("sanity: without anchor an old lease back-bills many periods, got %d", len(noAnchor))
	}

	// With the Sept anchor: only Sept, Oct, Nov (due Oct5/Nov5/Dec5 <= Dec24);
	// Jan–Aug are skipped (old system billed them). Dec period due Jan5 > horizon.
	got := es.DuePeriodsToIssue(leaseStart, leaseEnd, now, 14, nil, anchor)
	if want := []string{"2026-09-01", "2026-10-01", "2026-11-01"}; !equalStr(starts(got), want) {
		t.Fatalf("anchor should bill only from Sept forward, got %v", starts(got))
	}
}

func TestEffectiveLeadTimeDays(t *testing.T) {
	if got := (PaymentProfile{}).EffectiveLeadTimeDays(); got != DefaultLeadTimeDays {
		t.Errorf("nil lead time should fall back to %d, got %d", DefaultLeadTimeDays, got)
	}
	if got := (PaymentProfile{LeadTimeDays: intp(0)}).EffectiveLeadTimeDays(); got != 0 {
		t.Errorf("explicit 0 lead time must be honoured, got %d", got)
	}
	if got := (PaymentProfile{LeadTimeDays: intp(7)}).EffectiveLeadTimeDays(); got != 7 {
		t.Errorf("explicit lead time not returned, got %d", got)
	}
}

func TestDefaultProfileLeadTime(t *testing.T) {
	if got := DefaultPaymentProfile().EffectiveLeadTimeDays(); got != DefaultLeadTimeDays {
		t.Errorf("platform default lead time: want %d, got %d", DefaultLeadTimeDays, got)
	}
}

func TestValidate_LeadTimeDaysBounds(t *testing.T) {
	base := DefaultPaymentProfile()

	base.LeadTimeDays = intp(30)
	if err := base.Validate(); err != nil {
		t.Errorf("30 days should be valid: %v", err)
	}
	base.LeadTimeDays = intp(-1)
	if err := base.Validate(); err == nil {
		t.Error("negative lead time should be rejected")
	}
	base.LeadTimeDays = intp(91)
	if err := base.Validate(); err == nil {
		t.Error("lead time > 90 should be rejected")
	}
}

func equalStr(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
