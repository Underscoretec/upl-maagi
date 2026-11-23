package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

type fakeDeadlinesReader struct {
	deadlines []ControlCenterDeadline
	err       error

	// lastFrom/lastTo capture the window GetUpcomingDeadlines was last
	// called with (Fix 1 — the deadlines window is now the SAME selected-
	// month period as every other queue block, not a fixed rolling 30 days).
	lastFrom time.Time
	lastTo   time.Time
}

func (f *fakeDeadlinesReader) GetUpcomingDeadlines(_ context.Context, _ domain.ID, from, to time.Time) ([]ControlCenterDeadline, error) {
	f.lastFrom, f.lastTo = from, to
	return f.deadlines, f.err
}

func TestGetControlCenter_UpcomingDeadlines_Unwired_EmptySlice(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})

	resp, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), time.Time{})
	require.NoError(t, err)
	assert.NotNil(t, resp.UpcomingDeadlines)
	assert.Empty(t, resp.UpcomingDeadlines)
}

func TestGetControlCenter_UpcomingDeadlines_SortedByDueDate(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})

	later := time.Now().Add(20 * 24 * time.Hour)
	sooner := time.Now().Add(2 * 24 * time.Hour)
	svc.SetDeadlinesReader(&fakeDeadlinesReader{deadlines: []ControlCenterDeadline{
		{Key: "b", Label: "Owner payout run", DueDate: later, Kind: "owner_payout"},
		{Key: "a", Label: "Renter invoice generation", DueDate: sooner, Kind: "renter_generation"},
	}})

	resp, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), time.Time{})
	require.NoError(t, err)
	require.Len(t, resp.UpcomingDeadlines, 2)
	assert.Equal(t, "a", resp.UpcomingDeadlines[0].Key)
	assert.Equal(t, "b", resp.UpcomingDeadlines[1].Key)
}

// TestGetControlCenter_UpcomingDeadlines_MonthScoping is Fix 1's assertion
// for the deadlines block: the window passed to GetUpcomingDeadlines is the
// SAME resolveControlCenterMonth-resolved [periodFrom, periodTo] used by
// every other queue block, not a fixed rolling 30-day window.
func TestGetControlCenter_UpcomingDeadlines_MonthScoping(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})
	deadlines := &fakeDeadlinesReader{}
	svc.SetDeadlinesReader(deadlines)

	march := time.Date(2024, time.March, 1, 0, 0, 0, 0, time.UTC)
	wantFrom, wantTo, _ := resolveControlCenterMonth(march)

	_, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), march)
	require.NoError(t, err)

	assert.Equal(t, wantFrom, deadlines.lastFrom)
	assert.Equal(t, wantTo, deadlines.lastTo)
}

func TestGetControlCenter_UpcomingDeadlines_ReaderError_DegradesToEmpty(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})
	svc.SetDeadlinesReader(&fakeDeadlinesReader{err: assert.AnError})

	resp, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), time.Time{})
	require.NoError(t, err)
	assert.Empty(t, resp.UpcomingDeadlines)
}
