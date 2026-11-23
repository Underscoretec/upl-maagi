package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

// fakePeriodCloseStore is an in-memory services.PeriodCloseStore for tests —
// keyed by (tenantID, periodMonth), mirroring the real store's GetOrCreate/
// ToggleTask contract (idempotent create, merge-only toggle) without a DB.
type fakePeriodCloseStore struct {
	records map[string]PeriodCloseRecord
	err     error
}

func newFakePeriodCloseStore() *fakePeriodCloseStore {
	return &fakePeriodCloseStore{records: map[string]PeriodCloseRecord{}}
}

func (f *fakePeriodCloseStore) key(tenantID domain.ID, periodMonth time.Time) string {
	return tenantID.String() + "|" + periodMonth.Format("2006-01")
}

func (f *fakePeriodCloseStore) GetOrCreate(_ context.Context, tenantID domain.ID, periodMonth time.Time) (PeriodCloseRecord, error) {
	if f.err != nil {
		return PeriodCloseRecord{}, f.err
	}
	k := f.key(tenantID, periodMonth)
	if rec, ok := f.records[k]; ok {
		return rec, nil
	}
	rec := PeriodCloseRecord{TenantID: tenantID, PeriodMonth: periodMonth, TaskStates: map[string]PeriodCloseTaskState{}, Version: 1}
	f.records[k] = rec
	return rec, nil
}

func (f *fakePeriodCloseStore) ToggleTask(_ context.Context, tenantID domain.ID, periodMonth time.Time, taskKey string, done bool, doneBy domain.ID) (PeriodCloseRecord, error) {
	if f.err != nil {
		return PeriodCloseRecord{}, f.err
	}
	k := f.key(tenantID, periodMonth)
	rec, ok := f.records[k]
	if !ok {
		rec = PeriodCloseRecord{TenantID: tenantID, PeriodMonth: periodMonth, TaskStates: map[string]PeriodCloseTaskState{}, Version: 1}
	}
	state := PeriodCloseTaskState{Done: done}
	if done {
		now := time.Now().UTC()
		by := doneBy
		state.DoneBy = &by
		state.DoneAt = &now
	}
	rec.TaskStates[taskKey] = state
	rec.Version++
	f.records[k] = rec
	return rec, nil
}

func newControlCenterTestService(t *testing.T) (*KPITrackerService, domain.ID, domain.ID) {
	t.Helper()
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: true})
	return svc, domain.NewID(), domain.NewID()
}

// ---------------------------------------------------------------------------
// MonthEndClose block assembly
// ---------------------------------------------------------------------------

func TestGetControlCenter_MonthEndClose_UnwiredStore_AutoTasksStillComputed(t *testing.T) {
	svc, tenantID, userID := newControlCenterTestService(t)
	// Everything at zero: exceptions_cleared (true), payouts_prepared (true),
	// receipts_reconciled (true, ToMatch.Count==0) are AUTO-done; invoices_issued
	// (false, ExpectedIncome.Amount==0) is AUTO-not-done. statements_sent is
	// MANUAL and reports false with no store wired.
	resp, err := svc.GetControlCenter(context.Background(), tenantID, userID, time.Time{})
	require.NoError(t, err)

	byKey := map[string]ControlCenterCloseTask{}
	for _, task := range resp.MonthEndClose.Tasks {
		byKey[task.Key] = task
	}
	require.Len(t, byKey, len(StandardCloseTasks))
	assert.True(t, byKey["receipts_reconciled"].Done)
	assert.True(t, byKey["payouts_prepared"].Done)
	assert.True(t, byKey["exceptions_cleared"].Done)
	assert.False(t, byKey["invoices_issued"].Done)
	assert.False(t, byKey["statements_sent"].Done)
	assert.False(t, byKey["statements_sent"].Auto)
	assert.True(t, byKey["exceptions_cleared"].Auto)

	// 3 of 5 done -> 60%.
	assert.InDelta(t, 60.0, resp.MonthEndClose.PercentComplete, 0.001)
	assert.Equal(t, time.Now().UTC().Format("2006-01"), resp.MonthEndClose.PeriodMonth.Format("2006-01"))
}

func TestGetControlCenter_MonthEndClose_ManualTaskReadFromStore(t *testing.T) {
	svc, tenantID, userID := newControlCenterTestService(t)
	store := newFakePeriodCloseStore()
	svc.SetPeriodCloseStore(store)

	// Pre-seed statements_sent as done.
	_, err := store.ToggleTask(context.Background(), tenantID, currentCloseMonth(), "statements_sent", true, userID)
	require.NoError(t, err)

	resp, err := svc.GetControlCenter(context.Background(), tenantID, userID, time.Time{})
	require.NoError(t, err)

	for _, task := range resp.MonthEndClose.Tasks {
		if task.Key == "statements_sent" {
			assert.True(t, task.Done)
			require.NotNil(t, task.DoneBy)
			assert.Equal(t, userID, *task.DoneBy)
			require.NotNil(t, task.DoneAt)
			return
		}
	}
	t.Fatal("statements_sent task not found in response")
}

// ---------------------------------------------------------------------------
// ToggleMonthEndCloseTask
// ---------------------------------------------------------------------------

func TestToggleMonthEndCloseTask_RejectsAutoTask(t *testing.T) {
	svc, tenantID, userID := newControlCenterTestService(t)
	svc.SetPeriodCloseStore(newFakePeriodCloseStore())

	_, err := svc.ToggleMonthEndCloseTask(context.Background(), tenantID, userID, "exceptions_cleared", true)
	assert.ErrorIs(t, err, ErrCloseTaskIsAuto)
}

func TestToggleMonthEndCloseTask_RejectsUnknownTask(t *testing.T) {
	svc, tenantID, userID := newControlCenterTestService(t)
	svc.SetPeriodCloseStore(newFakePeriodCloseStore())

	_, err := svc.ToggleMonthEndCloseTask(context.Background(), tenantID, userID, "not_a_real_task", true)
	assert.ErrorIs(t, err, ErrUnknownCloseTask)
}

func TestToggleMonthEndCloseTask_AccessDenied(t *testing.T) {
	reader := &fakeKPIReader{overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetFinancialViewChecker(&fakeFinancialViewChecker{allowed: false})
	svc.SetPeriodCloseStore(newFakePeriodCloseStore())

	_, err := svc.ToggleMonthEndCloseTask(context.Background(), domain.NewID(), domain.NewID(), "statements_sent", true)
	assert.ErrorIs(t, err, ErrControlCenterAccessDenied)
}

func TestToggleMonthEndCloseTask_StoreUnavailable(t *testing.T) {
	svc, tenantID, userID := newControlCenterTestService(t)

	_, err := svc.ToggleMonthEndCloseTask(context.Background(), tenantID, userID, "statements_sent", true)
	assert.ErrorIs(t, err, ErrPeriodCloseStoreUnavailable)
}

func TestToggleMonthEndCloseTask_TogglesManualTask(t *testing.T) {
	svc, tenantID, userID := newControlCenterTestService(t)
	svc.SetPeriodCloseStore(newFakePeriodCloseStore())

	close1, err := svc.ToggleMonthEndCloseTask(context.Background(), tenantID, userID, "statements_sent", true)
	require.NoError(t, err)
	foundDone := false
	for _, task := range close1.Tasks {
		if task.Key == "statements_sent" {
			foundDone = task.Done
		}
	}
	assert.True(t, foundDone)

	close2, err := svc.ToggleMonthEndCloseTask(context.Background(), tenantID, userID, "statements_sent", false)
	require.NoError(t, err)
	for _, task := range close2.Tasks {
		if task.Key == "statements_sent" {
			assert.False(t, task.Done)
		}
	}
}

// ---------------------------------------------------------------------------
// GetOrCreate idempotency (at the port level, via the fake)
// ---------------------------------------------------------------------------

func TestPeriodCloseStore_GetOrCreate_Idempotent(t *testing.T) {
	store := newFakePeriodCloseStore()
	tenantID := domain.NewID()
	period := currentCloseMonth()

	rec1, err := store.GetOrCreate(context.Background(), tenantID, period)
	require.NoError(t, err)
	rec2, err := store.GetOrCreate(context.Background(), tenantID, period)
	require.NoError(t, err)

	assert.Equal(t, rec1.Version, rec2.Version)
	assert.Equal(t, len(store.records), 1)
}

// ---------------------------------------------------------------------------
// Fix 3 — per-agency close config (finance-control-center-and-clearance.md)
// ---------------------------------------------------------------------------

type fakeCloseConfigReader struct {
	config ControlCenterCloseConfig
	err    error
}

func (f *fakeCloseConfigReader) GetCloseConfig(_ context.Context, _ domain.ID) (ControlCenterCloseConfig, error) {
	return f.config, f.err
}

func TestGetControlCenter_MonthEndClose_Unset_DefaultsEnabledAllTasks(t *testing.T) {
	// No CloseConfigReader wired at all — the "unset" case.
	svc, tenantID, userID := newControlCenterTestService(t)

	resp, err := svc.GetControlCenter(context.Background(), tenantID, userID, time.Time{})
	require.NoError(t, err)

	assert.True(t, resp.MonthEndClose.Enabled)
	assert.Len(t, resp.MonthEndClose.Tasks, len(StandardCloseTasks))
}

func TestGetControlCenter_MonthEndClose_Disabled_NoTasksZeroPercent(t *testing.T) {
	svc, tenantID, userID := newControlCenterTestService(t)
	svc.SetCloseConfigReader(&fakeCloseConfigReader{config: ControlCenterCloseConfig{Enabled: false}})

	resp, err := svc.GetControlCenter(context.Background(), tenantID, userID, time.Time{})
	require.NoError(t, err)

	assert.False(t, resp.MonthEndClose.Enabled)
	assert.Empty(t, resp.MonthEndClose.Tasks)
	assert.Equal(t, 0.0, resp.MonthEndClose.PercentComplete)
}

func TestGetControlCenter_MonthEndClose_TaskKeysSubset_OnlyThoseTasksInStandardOrder(t *testing.T) {
	svc, tenantID, userID := newControlCenterTestService(t)
	// StandardCloseTasks order is: receipts_reconciled, statements_sent,
	// payouts_prepared, exceptions_cleared, invoices_issued — request the
	// subset out of order to prove the response still renders standard order.
	svc.SetCloseConfigReader(&fakeCloseConfigReader{config: ControlCenterCloseConfig{
		Enabled:  true,
		TaskKeys: []string{"invoices_issued", "receipts_reconciled"},
	}})

	resp, err := svc.GetControlCenter(context.Background(), tenantID, userID, time.Time{})
	require.NoError(t, err)

	require.True(t, resp.MonthEndClose.Enabled)
	require.Len(t, resp.MonthEndClose.Tasks, 2)
	assert.Equal(t, "receipts_reconciled", resp.MonthEndClose.Tasks[0].Key)
	assert.Equal(t, "invoices_issued", resp.MonthEndClose.Tasks[1].Key)
	// Both configured tasks are AUTO and done (ToMatch.Count==0, but
	// ExpectedIncome.Amount==0 -> invoices_issued is NOT done) — percent is
	// computed over the 2-task subset, not all 5 standard tasks.
	assert.True(t, resp.MonthEndClose.Tasks[0].Done)  // receipts_reconciled
	assert.False(t, resp.MonthEndClose.Tasks[1].Done) // invoices_issued
	assert.InDelta(t, 50.0, resp.MonthEndClose.PercentComplete, 0.001)
}

func TestGetControlCenter_MonthEndClose_ConfigReaderError_DefaultsEnabledAllTasks(t *testing.T) {
	svc, tenantID, userID := newControlCenterTestService(t)
	svc.SetCloseConfigReader(&fakeCloseConfigReader{err: assert.AnError})

	resp, err := svc.GetControlCenter(context.Background(), tenantID, userID, time.Time{})
	require.NoError(t, err)

	assert.True(t, resp.MonthEndClose.Enabled)
	assert.Len(t, resp.MonthEndClose.Tasks, len(StandardCloseTasks))
}
