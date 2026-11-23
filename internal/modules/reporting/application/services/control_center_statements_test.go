package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

type fakeStatementsStatusReader struct {
	status ControlCenterStatementsStatus
	err    error
}

func (f *fakeStatementsStatusReader) GetStatementsStatus(_ context.Context, _ domain.ID, _, _ time.Time) (ControlCenterStatementsStatus, error) {
	return f.status, f.err
}

func TestGetControlCenter_Statements_Unwired_ZeroValue(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})

	resp, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), time.Time{})
	require.NoError(t, err)
	assert.Equal(t, ControlCenterStatementsStatus{}, resp.Statements)
}

func TestGetControlCenter_Statements_PopulatesOwnerAndRenterCounts(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})
	svc.SetStatementsStatusReader(&fakeStatementsStatusReader{status: ControlCenterStatementsStatus{
		OwnerVerified:  4,
		OwnerToCorrect: 2,
		OwnerErrors:    1,
		RenterTotal:    30,
	}})

	resp, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), time.Time{})
	require.NoError(t, err)
	assert.Equal(t, 4, resp.Statements.OwnerVerified)
	assert.Equal(t, 2, resp.Statements.OwnerToCorrect)
	assert.Equal(t, 1, resp.Statements.OwnerErrors)
	assert.Equal(t, 30, resp.Statements.RenterTotal)
	// No delivery signal exists for renter statements yet — these stay 0.
	assert.Equal(t, 0, resp.Statements.RenterDelivered)
	assert.Equal(t, 0, resp.Statements.RenterErrors)
}

func TestGetControlCenter_Statements_ReaderError_DegradesToZero(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})
	svc.SetStatementsStatusReader(&fakeStatementsStatusReader{err: assert.AnError})

	resp, err := svc.GetControlCenter(context.Background(), domain.NewID(), domain.NewID(), time.Time{})
	require.NoError(t, err)
	assert.Equal(t, ControlCenterStatementsStatus{}, resp.Statements)
}
