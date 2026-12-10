package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func utcDay(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func monthPeriod(y int, m time.Month) PeriodToIssue {
	start := utcDay(y, m, 1)
	return PeriodToIssue{PeriodStart: start, PeriodEnd: start.AddDate(0, 1, -1), DueDate: start}
}

func quarterPeriod(y int, m time.Month) PeriodToIssue {
	start := utcDay(y, m, 1)
	return PeriodToIssue{PeriodStart: start, PeriodEnd: start.AddDate(0, 3, -1), DueDate: start}
}

func billedMonth(y int, m time.Month) BilledPeriod {
	start := utcDay(y, m, 1)
	return BilledPeriod{Start: start, End: start.AddDate(0, 1, -1)}
}

func billedStarts(ps []PeriodToIssue) []string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.PeriodStart.Format("2006-01"))
	}
	return out
}

func TestKeepUnbilledPeriods_QuarterOverlappingAnImportedQuarterIsDropped(t *testing.T) {
	// Imported quarters start in Jan, Apr, Jul; the schedule's quarters start in Mar, Jun, Sep.
	billed := []BilledPeriod{
		{Start: utcDay(2026, 1, 1), End: utcDay(2026, 3, 31)},
		{Start: utcDay(2026, 4, 1), End: utcDay(2026, 6, 30)},
		{Start: utcDay(2026, 7, 1), End: utcDay(2026, 9, 30)},
	}
	due := []PeriodToIssue{quarterPeriod(2026, 3), quarterPeriod(2026, 6), quarterPeriod(2026, 9), quarterPeriod(2026, 10)}

	kept := KeepUnbilledPeriods(due, billed, FillPolicy{Mode: FillAll})

	assert.Equal(t, []string{"2026-10"}, billedStarts(kept))
}

func TestKeepUnbilledPeriods_RangeFillsTheImportGapsAndGoLiveOnly(t *testing.T) {
	// Imported Jan, Feb, May, Jul (data through August); go-live December.
	billed := []BilledPeriod{billedMonth(2026, 1), billedMonth(2026, 2), billedMonth(2026, 5), billedMonth(2026, 7)}
	due := []PeriodToIssue{monthPeriod(2025, 12), monthPeriod(2026, 3), monthPeriod(2026, 4), monthPeriod(2026, 6), monthPeriod(2026, 8),
		monthPeriod(2026, 9), monthPeriod(2026, 10), monthPeriod(2026, 11), monthPeriod(2026, 12)}

	kept := KeepUnbilledPeriods(due, billed, FillPolicy{Mode: FillRange, From: utcDay(2026, 1, 1), To: utcDay(2026, 8, 1), BillingStarts: utcDay(2026, 12, 15)})

	assert.Equal(t, []string{"2026-03", "2026-04", "2026-06", "2026-08", "2026-12"}, billedStarts(kept))
}

func TestKeepUnbilledPeriods_ForwardNeverFillsAHoleBehindTheLatestInvoice(t *testing.T) {
	// After the reconciliation: imported Jan and May, go-live December issued.
	billed := []BilledPeriod{billedMonth(2026, 1), billedMonth(2026, 5), billedMonth(2026, 12)}
	due := []PeriodToIssue{monthPeriod(2026, 3), monthPeriod(2026, 9), monthPeriod(2026, 11), monthPeriod(2027, 1)}

	kept := KeepUnbilledPeriods(due, billed, FillPolicy{Mode: FillForward})

	assert.Equal(t, []string{"2027-01"}, billedStarts(kept))
}

func TestKeepUnbilledPeriods_ForwardCatchesUpMissedPeriodsAfterTheLatestInvoice(t *testing.T) {
	billed := []BilledPeriod{billedMonth(2026, 8)}
	due := []PeriodToIssue{monthPeriod(2026, 8), monthPeriod(2026, 9), monthPeriod(2026, 10)}

	kept := KeepUnbilledPeriods(due, billed, FillPolicy{Mode: FillForward})

	assert.Equal(t, []string{"2026-09", "2026-10"}, billedStarts(kept))
}

func TestKeepUnbilledPeriods_FillAllKeepsEveryUnbilledPeriod(t *testing.T) {
	billed := []BilledPeriod{billedMonth(2026, 1), billedMonth(2026, 5)}
	due := []PeriodToIssue{monthPeriod(2026, 3), monthPeriod(2026, 9)}

	kept := KeepUnbilledPeriods(due, billed, FillPolicy{Mode: FillAll})

	assert.Equal(t, []string{"2026-03", "2026-09"}, billedStarts(kept))
}

// An arrears lease (or one ending before go-live) has no go-live invoice: the
// daily run must still not bill the months the previous system billed.
func TestKeepUnbilledPeriods_ForwardNeverBillsBeforeGoLive(t *testing.T) {
	billed := []BilledPeriod{billedMonth(2026, 8)}
	due := []PeriodToIssue{monthPeriod(2026, 9), monthPeriod(2026, 10), monthPeriod(2026, 11), monthPeriod(2026, 12), quarterPeriod(2026, 11)}

	kept := KeepUnbilledPeriods(due, billed, FillPolicy{Mode: FillForward, BillingStarts: utcDay(2026, 12, 1)})

	assert.Equal(t, []string{"2026-12"}, billedStarts(kept), "a quarter starting in November is the previous system's too")
}

// An import being validated (no go-live yet): a reconciliation fills the gaps up
// to To and nothing after it, and the daily run bills nothing at all.
func TestKeepUnbilledPeriods_HoldBillsNothingAfterTheImportedData(t *testing.T) {
	billed := []BilledPeriod{billedMonth(2026, 1), billedMonth(2026, 3), billedMonth(2026, 9)}
	due := []PeriodToIssue{monthPeriod(2026, 2), monthPeriod(2026, 8), monthPeriod(2026, 10), monthPeriod(2026, 11),
		monthPeriod(2026, 12), monthPeriod(2027, 1), quarterPeriod(2026, 9)}

	kept := KeepUnbilledPeriods(due, billed, FillPolicy{Mode: FillRange, From: utcDay(2026, 1, 1), To: utcDay(2026, 9, 1), Hold: true})
	assert.Equal(t, []string{"2026-02", "2026-08"}, billedStarts(kept), "only the gaps up to September")

	kept = KeepUnbilledPeriods(due, billed, FillPolicy{Mode: FillForward, Hold: true})
	assert.Empty(t, kept, "the daily run bills nothing while the agency is on hold")
}
