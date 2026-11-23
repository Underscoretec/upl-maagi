package domain

import (
	"testing"
	"time"

	"maagi/internal/shared/scheduling"
)

func relSched(d int) scheduling.GenerationSchedule {
	return scheduling.GenerationSchedule{Mode: scheduling.GenerationModeRelative, LeadDays: d}
}
func absSched(d int) scheduling.GenerationSchedule {
	return scheduling.GenerationSchedule{Mode: scheduling.GenerationModeAbsolute, AbsoluteDay: d}
}

// The relative wrapper and the schedule-aware walk must agree for every "now" —
// relative mode is byte-for-byte the legacy behaviour (config reorg axis F parity).
func TestDuePeriodsWithSchedule_RelativeParity(t *testing.T) {
	es := EffectiveSchedule{Profile: monthlyProfile(BillingBasisAdvance, 1, 1, 14)}
	leaseStart := utc(2026, time.January, 1)
	leaseEnd := utc(2026, time.December, 31)
	for _, now := range []time.Time{
		utc(2026, time.January, 10),
		utc(2026, time.January, 20),
		utc(2026, time.March, 15),
		utc(2026, time.December, 1),
	} {
		legacy := es.DuePeriodsToIssue(leaseStart, leaseEnd, now, 14, nil, time.Time{})
		viaSched := es.DuePeriodsToIssueWithSchedule(leaseStart, leaseEnd, now, relSched(14), nil, time.Time{})
		if !equalStr(starts(legacy), starts(viaSched)) {
			t.Fatalf("relative parity broken at %s: legacy %v vs sched %v",
				now.Format("2006-01-02"), starts(legacy), starts(viaSched))
		}
	}
}

// Absolute mode generates on AbsoluteDay of the month PRECEDING the due month.
func TestDuePeriodsWithSchedule_AbsoluteGeneratesOnDayOfPrecedingMonth(t *testing.T) {
	// Monthly advance, due day 1, 1 prepaid → first recurring period = Feb (due Feb 1).
	// Absolute day 25 → genDate(Feb) = Jan 25.
	es := EffectiveSchedule{Profile: monthlyProfile(BillingBasisAdvance, 1, 1, 14)}
	leaseStart := utc(2026, time.January, 1)
	leaseEnd := utc(2026, time.December, 31)

	// Jan 24 — before the Jan-25 generation date → nothing.
	if got := es.DuePeriodsToIssueWithSchedule(leaseStart, leaseEnd, utc(2026, time.January, 24), absSched(25), nil, time.Time{}); len(got) != 0 {
		t.Fatalf("Jan 24 absolute-25: expected nothing, got %v", starts(got))
	}
	// Jan 25 — generation date reached → Feb issued; Mar genDate (Feb 25) still
	// future → only Feb.
	got := es.DuePeriodsToIssueWithSchedule(leaseStart, leaseEnd, utc(2026, time.January, 25), absSched(25), nil, time.Time{})
	if want := []string{"2026-02-01"}; !equalStr(starts(got), want) {
		t.Fatalf("Jan 25 absolute-25: want [Feb], got %v", starts(got))
	}
}

// Absolute timing is driven by the schedule, NOT the profile's lead_time_days.
func TestDuePeriodsWithSchedule_AbsoluteIgnoresLeadTime(t *testing.T) {
	es := EffectiveSchedule{Profile: monthlyProfile(BillingBasisAdvance, 1, 1, 14)}
	leaseStart := utc(2026, time.January, 1)
	leaseEnd := utc(2026, time.December, 31)
	now := utc(2026, time.January, 20) // relative-14 → Feb due-soon; absolute-25 → not yet

	if rl := es.DuePeriodsToIssueWithSchedule(leaseStart, leaseEnd, now, relSched(14), nil, time.Time{}); len(rl) != 1 {
		t.Fatalf("relative-14 sanity: want 1 period at Jan 20, got %v", starts(rl))
	}
	if ab := es.DuePeriodsToIssueWithSchedule(leaseStart, leaseEnd, now, absSched(25), nil, time.Time{}); len(ab) != 0 {
		t.Fatalf("absolute-25: want nothing at Jan 20 (gen date Jan 25), got %v", starts(ab))
	}
}

// Absolute mode still performs arrears catch-up: every unissued period whose
// generation date has passed is emitted, oldest-first.
func TestDuePeriodsWithSchedule_AbsoluteArrearsCatchUp(t *testing.T) {
	// Monthly advance, due day 1, 0 prepaid → first recurring period = Jan (due Jan 1).
	es := EffectiveSchedule{Profile: monthlyProfile(BillingBasisAdvance, 1, 0, 14)}
	leaseStart := utc(2026, time.January, 1)
	leaseEnd := utc(2026, time.December, 31)
	now := utc(2026, time.April, 26) // May genDate = Apr 25 ≤ now; Jun genDate = May 25 > now → stop

	got := es.DuePeriodsToIssueWithSchedule(leaseStart, leaseEnd, now, absSched(25), nil, time.Time{})
	want := []string{"2026-01-01", "2026-02-01", "2026-03-01", "2026-04-01", "2026-05-01"}
	if !equalStr(starts(got), want) {
		t.Fatalf("absolute-25 arrears catch-up: want %v, got %v", want, starts(got))
	}
}
