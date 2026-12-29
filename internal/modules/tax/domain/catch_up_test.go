package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func d(y, m, day int) time.Time { return time.Date(y, time.Month(m), day, 0, 0, 0, 0, time.UTC) }

func TestComputeCatchUp_SpreadsWhatIsOwedOverTheComingDates(t *testing.T) {
	// Four instalments of 75 000; the first two missed; arrears of 100 000; 20 000 being prepared.
	dues := []CatchUpDue{{d(2026, 3, 15), 75_000}, {d(2026, 6, 15), 75_000}, {d(2026, 9, 15), 75_000}, {d(2026, 12, 15), 75_000}}
	s := ComputeCatchUp(CatchUpInput{Today: d(2026, 7, 1), Dues: dues, Remaining: 300_000, Arrears: 100_000, Drafts: 20_000})
	assert.Equal(t, int64(380_000), s.Owed)
	assert.Equal(t, int64(150_000), s.Overdue, "the missed instalments stay overdue at the DGI")
	require.Len(t, s.Coming, 2)
	assert.Equal(t, int64(190_000), s.Coming[0].CatchUp)
	assert.Equal(t, int64(75_000), s.Coming[0].Instalment, "the DGI's instalment does not change")
	assert.Equal(t, int64(190_000), s.Coming[1].CatchUp)
	assert.True(t, s.Behind)
	require.NotNil(t, s.NextDate)
	assert.Equal(t, d(2026, 9, 15), *s.NextDate)
	assert.Equal(t, int64(190_000), s.NextAmount)
}

func TestComputeCatchUp_OnScheduleMatchesTheInstalments(t *testing.T) {
	dues := []CatchUpDue{{d(2026, 3, 15), 0}, {d(2026, 6, 15), 75_000}, {d(2026, 9, 15), 75_000}}
	s := ComputeCatchUp(CatchUpInput{Today: d(2026, 4, 1), Dues: dues, Remaining: 150_000})
	require.Len(t, s.Coming, 2)
	assert.Equal(t, int64(75_000), s.Coming[0].CatchUp)
	assert.False(t, s.Behind, "nothing missed, no arrears")
}

func TestComputeCatchUp_UnevenSplitAndAfterTheLastDate(t *testing.T) {
	dues := []CatchUpDue{{d(2026, 9, 15), 0}, {d(2026, 12, 15), 0}, {d(2026, 12, 15), 0}}
	s := ComputeCatchUp(CatchUpInput{Today: d(2026, 9, 15), Dues: dues, Remaining: 0, Arrears: 1001})
	require.Len(t, s.Coming, 2, "one slot per date, the due date itself included")
	assert.Equal(t, int64(501), s.Coming[0].CatchUp, "the remainder goes to the earliest date")
	assert.Equal(t, int64(500), s.Coming[1].CatchUp)

	s = ComputeCatchUp(CatchUpInput{Today: d(2026, 12, 26), Dues: dues, Remaining: 0, Arrears: 1001})
	assert.Empty(t, s.Coming)
	assert.Equal(t, int64(1001), s.DueNow, "after the last due date everything is due at once")
	require.NotNil(t, s.NextDate)
	assert.Equal(t, d(2026, 12, 26), *s.NextDate)

	s = ComputeCatchUp(CatchUpInput{Today: d(2026, 12, 26), Dues: dues, Remaining: 50, Drafts: 80})
	assert.Zero(t, s.Owed, "drafts never make it negative")
	assert.Nil(t, s.NextDate)
}

func TestArrearsPlan_Progress(t *testing.T) {
	p := &ArrearsPlan{Status: ArrearsPlanActive, Total: 300_000, AgreedOn: d(2026, 5, 1),
		Dates: []ArrearsPlanDate{{DueDate: d(2026, 6, 30), Amount: 100_000}, {DueDate: d(2026, 9, 30), Amount: 100_000}, {DueDate: d(2026, 12, 31), Amount: 100_000}}}

	// Nothing paid yet on 1 October: the first two dates are overdue.
	pr := p.Progress(400_000, d(2026, 10, 1))
	assert.Equal(t, int64(300_000), pr.Covered, "the plan covers its total within the arrears")
	assert.Equal(t, int64(0), pr.Paid)
	assert.Equal(t, int64(200_000), pr.Overdue)
	require.NotNil(t, pr.NextDate)
	assert.Equal(t, d(2026, 6, 30), *pr.NextDate)

	// 150 000 paid towards the arrears: the first date is met, the second half met.
	pr = p.Progress(150_000, d(2026, 10, 1))
	assert.Equal(t, int64(150_000), pr.Covered)
	assert.Equal(t, int64(150_000), pr.Paid)
	assert.Equal(t, int64(0), pr.Dates[0].Remaining)
	assert.Equal(t, int64(50_000), pr.Dates[1].Remaining)
	assert.Equal(t, int64(50_000), pr.Overdue)
	assert.Equal(t, int64(150_000), pr.DueInYear(2026))

	p.Status = ArrearsPlanCancelled
	assert.Zero(t, p.Progress(150_000, d(2026, 10, 1)).Covered, "a cancelled plan covers nothing")
}
