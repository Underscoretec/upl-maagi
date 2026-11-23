package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Fakes for GetMyWork's cross-module read-ports.
// ---------------------------------------------------------------------------

type fakeUserAgendaReader struct {
	events []AgendaEvent
	err    error
}

func (f *fakeUserAgendaReader) GetTodayAgenda(_ context.Context, _, _ domain.ID, _ time.Time) ([]AgendaEvent, error) {
	return f.events, f.err
}

type fakePortfolioActivityReader struct {
	items []ActivityFeedItem
	err   error
}

func (f *fakePortfolioActivityReader) GetPortfolioActivity(_ context.Context, _, _ domain.ID, _ int) ([]ActivityFeedItem, error) {
	return f.items, f.err
}

type fakeAssignedCaseReader struct {
	summary *AssignedCaseSummary
	err     error
}

func (f *fakeAssignedCaseReader) GetAssignedCaseSummary(_ context.Context, _, _ domain.ID) (*AssignedCaseSummary, error) {
	return f.summary, f.err
}

type fakeNotificationCountReader struct {
	count int
	err   error
}

func (f *fakeNotificationCountReader) GetUnreadCount(_ context.Context, _, _ domain.ID) (int, error) {
	return f.count, f.err
}

type fakeTasksReader struct {
	counts      *TaskCounts
	countsErr   error
	categories  *TaskCategoryCounts
	categoryErr error
}

func (f *fakeTasksReader) GetMyDayTaskCounts(_ context.Context, _, _ domain.ID) (*TaskCounts, error) {
	return f.counts, f.countsErr
}

func (f *fakeTasksReader) GetMyFilesByCategory(_ context.Context, _, _ domain.ID) (*TaskCategoryCounts, error) {
	return f.categories, f.categoryErr
}

// newTestMyWorkService builds a KPITrackerService for GetMyWork tests. The
// underlying KPIReader is never consulted by GetMyWork, so nil is fine here.
func newTestMyWorkService() *KPITrackerService {
	return NewKPITrackerService(nil, &MockEventBus{}, NewMockCacheRepository(), nil)
}

// ---------------------------------------------------------------------------
// GetMyWork
// ---------------------------------------------------------------------------

func TestGetMyWork_BlockAssembly(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	svc := newTestMyWorkService()

	agendaStart := time.Now()
	svc.SetUserAgendaReader(&fakeUserAgendaReader{
		events: []AgendaEvent{
			{Title: "Property viewing — Apt B12", Location: "Cocody", StartTime: &agendaStart, AllDay: false, EventType: "visit"},
		},
	})

	activityAt := time.Now()
	svc.SetPortfolioActivityReader(&fakePortfolioActivityReader{
		items: []ActivityFeedItem{
			{Type: "maintenance", Summary: "Work order created — Apt B12", At: activityAt},
		},
	})

	svc.SetAssignedCaseReader(&fakeAssignedCaseReader{
		summary: &AssignedCaseSummary{
			ByStatus:    map[string]int{"in_progress": 2, "completed": 5},
			Overdue:     1,
			DueToday:    2,
			DueThisWeek: 4,
		},
	})

	svc.SetNotificationCountReader(&fakeNotificationCountReader{count: 3})

	resp, err := svc.GetMyWork(context.Background(), tenantID, userID)
	require.NoError(t, err)
	require.NotNil(t, resp)

	require.Len(t, resp.MyAgenda, 1)
	assert.Equal(t, "Property viewing — Apt B12", resp.MyAgenda[0].Title)
	assert.Equal(t, "visit", resp.MyAgenda[0].EventType)

	require.Len(t, resp.PortfolioActivity, 1)
	assert.Equal(t, "maintenance", resp.PortfolioActivity[0].Type)
	assert.Equal(t, "Work order created — Apt B12", resp.PortfolioActivity[0].Summary)

	assert.Equal(t, map[string]int{"in_progress": 2, "completed": 5}, resp.MyFiles.Maintenance.ByStatus)
	assert.Equal(t, 7, resp.MyFiles.Maintenance.Total)
	assert.Equal(t, 0, resp.MyFiles.WorkOrders)
	assert.Equal(t, 0, resp.MyFiles.OwnerDecisions)
	assert.Equal(t, 0, resp.MyFiles.MoveInOut)
	assert.Equal(t, 0, resp.MyFiles.Disputes)
	assert.NotEmpty(t, resp.MyFiles.Notes)

	assert.Equal(t, MyWorkKPICounts{
		Overdue:            1,
		AwaitingThirdParty: 3,
		ToDoToday:          2,
		ThisWeek:           4,
	}, resp.KPICounts)
}

func TestGetMyWork_UnwiredPorts_DegradesToEmptyZero(t *testing.T) {
	svc := newTestMyWorkService()

	resp, err := svc.GetMyWork(context.Background(), domain.NewID(), domain.NewID())
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Empty(t, resp.MyAgenda)
	assert.NotNil(t, resp.MyAgenda)
	assert.Empty(t, resp.PortfolioActivity)
	assert.NotNil(t, resp.PortfolioActivity)

	assert.Equal(t, map[string]int{}, resp.MyFiles.Maintenance.ByStatus)
	assert.Equal(t, 0, resp.MyFiles.Maintenance.Total)
	assert.NotEmpty(t, resp.MyFiles.Notes) // gap notes always present

	assert.Equal(t, MyWorkKPICounts{}, resp.KPICounts)
}

func TestGetMyWork_PortErrors_DegradeGracefully(t *testing.T) {
	tests := []struct {
		name        string
		agendaErr   error
		activityErr error
		assignedErr error
		notifErr    error
	}{
		{name: "agenda reader errors", agendaErr: assert.AnError},
		{name: "portfolio activity reader errors", activityErr: assert.AnError},
		{name: "assigned case reader errors", assignedErr: assert.AnError},
		{name: "notification count reader errors", notifErr: assert.AnError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newTestMyWorkService()
			svc.SetUserAgendaReader(&fakeUserAgendaReader{err: tt.agendaErr, events: []AgendaEvent{{Title: "should not appear"}}})
			svc.SetPortfolioActivityReader(&fakePortfolioActivityReader{err: tt.activityErr, items: []ActivityFeedItem{{Type: "x"}}})
			svc.SetAssignedCaseReader(&fakeAssignedCaseReader{err: tt.assignedErr, summary: &AssignedCaseSummary{Overdue: 99}})
			svc.SetNotificationCountReader(&fakeNotificationCountReader{err: tt.notifErr, count: 99})

			resp, err := svc.GetMyWork(context.Background(), domain.NewID(), domain.NewID())
			require.NoError(t, err)
			require.NotNil(t, resp)

			if tt.agendaErr != nil {
				assert.Empty(t, resp.MyAgenda)
			}
			if tt.activityErr != nil {
				assert.Empty(t, resp.PortfolioActivity)
			}
			if tt.assignedErr != nil {
				assert.Equal(t, 0, resp.KPICounts.Overdue)
				assert.Equal(t, map[string]int{}, resp.MyFiles.Maintenance.ByStatus)
			}
			if tt.notifErr != nil {
				assert.Equal(t, 0, resp.KPICounts.AwaitingThirdParty)
			}
		})
	}
}

func TestGetMyWork_TasksReader_AddsToMyFilesAndKPICounts(t *testing.T) {
	svc := newTestMyWorkService()

	// Maintenance (AssignedCaseReader) contributes its own overdue/due-today/
	// due-this-week; tasks (TasksReader) must be ADDED on top, not replace it.
	svc.SetAssignedCaseReader(&fakeAssignedCaseReader{
		summary: &AssignedCaseSummary{Overdue: 1, DueToday: 2, DueThisWeek: 4},
	})
	svc.SetTasksReader(&fakeTasksReader{
		counts:     &TaskCounts{Overdue: 3, DueToday: 5, DueThisWeek: 7},
		categories: &TaskCategoryCounts{OwnerDecisions: 2, Collection: 6, MoveInOut: 1, Disputes: 1},
	})

	resp, err := svc.GetMyWork(context.Background(), domain.NewID(), domain.NewID())
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, 2, resp.MyFiles.OwnerDecisions)
	assert.Equal(t, 6, resp.MyFiles.Collection)
	assert.Equal(t, 1, resp.MyFiles.MoveInOut)
	assert.Equal(t, 1, resp.MyFiles.Disputes)

	assert.Equal(t, 1+3, resp.KPICounts.Overdue)
	assert.Equal(t, 2+5, resp.KPICounts.ToDoToday)
	assert.Equal(t, 4+7, resp.KPICounts.ThisWeek)

	// The resolved Phase 4 gap note (owner-decisions/collection/move-in-out/
	// disputes) must no longer be present; only the remaining work_orders gap.
	assert.Len(t, resp.MyFiles.Notes, 1)
}

func TestGetMyWork_TasksReaderError_DegradesGracefully(t *testing.T) {
	svc := newTestMyWorkService()
	svc.SetTasksReader(&fakeTasksReader{countsErr: assert.AnError, categoryErr: assert.AnError})

	resp, err := svc.GetMyWork(context.Background(), domain.NewID(), domain.NewID())
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, 0, resp.MyFiles.OwnerDecisions)
	assert.Equal(t, 0, resp.MyFiles.Collection)
	assert.Equal(t, 0, resp.MyFiles.MoveInOut)
	assert.Equal(t, 0, resp.MyFiles.Disputes)
	assert.Equal(t, MyWorkKPICounts{}, resp.KPICounts)
}

func TestGetMyWork_NilSummary_DoesNotPanic(t *testing.T) {
	svc := newTestMyWorkService()
	svc.SetAssignedCaseReader(&fakeAssignedCaseReader{summary: nil})

	resp, err := svc.GetMyWork(context.Background(), domain.NewID(), domain.NewID())
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, 0, resp.MyFiles.Maintenance.Total)
	assert.Equal(t, MyWorkKPICounts{}, resp.KPICounts)
}
