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
// Fakes for GetAgencyOverview's cross-module read-ports.
// ---------------------------------------------------------------------------

type fakeEngagementStatsProvider struct {
	stats *EngagementStatsResult
	err   error
}

func (f *fakeEngagementStatsProvider) GetStatistics(_ context.Context, _ domain.ID) (*EngagementStatsResult, error) {
	return f.stats, f.err
}

type fakeActivityFeedReader struct {
	items []ActivityFeedItem
	err   error
}

func (f *fakeActivityFeedReader) GetRecentActivity(_ context.Context, _ domain.ID, _ int) ([]ActivityFeedItem, error) {
	return f.items, f.err
}

type fakeCollectionRateReader struct {
	rate float64
	err  error
}

func (f *fakeCollectionRateReader) GetCollectionRate(_ context.Context, _ domain.ID) (float64, error) {
	return f.rate, f.err
}

type fakeFinancialViewChecker struct {
	allowed bool
}

func (f *fakeFinancialViewChecker) CanViewFinancials(_ context.Context, _ domain.ID) bool {
	return f.allowed
}

// ---------------------------------------------------------------------------
// GetAgencyOverview
// ---------------------------------------------------------------------------

func TestGetAgencyOverview_BlockAssembly(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	reader := &fakeKPIReader{
		dashboard: &KPIDashboardCounts{
			ActiveOwnerCount:     11,
			ManagedPropertyCount: 130,
			LeaseCount:           298,
			ArrearsCount:         11,
			RevenueCurrency:      "XOF",
		},
		overview: &OverviewCounts{
			ActiveProspects:          12,
			ViewingsThisWeek:         5,
			ApplicationsUnderReview:  4,
			PlannedMoveIns:           3,
			LeasesExpiring60d:        6,
			AvailableSoonUnits:       6,
			TransactionsToReconcile:  7,
			UrgentMaintenance:        2,
			NewMaintenance:           4,
			OwnerDecisionsPending:    3,
			StatementsNotDistributed: 1,
		},
	}

	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetEngagementService(&fakeEngagementStatsProvider{
		stats: &EngagementStatsResult{
			ByType:       map[string]int64{"rental": 104, "sales": 21, "tax": 33},
			ExpiringSoon: 7,
		},
	})
	activityAt := time.Now()
	svc.SetActivityFeedReader(&fakeActivityFeedReader{
		items: []ActivityFeedItem{
			{Type: "rental", Summary: "Tenant move-in — Apt A101", At: activityAt},
		},
	})

	resp, err := svc.GetAgencyOverview(context.Background(), tenantID, userID)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, OverviewKPIs{
		ActiveOwners:      11,
		ManagedProperties: 130,
		OccupancyRate:     0, // no unit repository wired in this test
		ActiveLeases:      298,
	}, resp.KPIs)

	assert.Equal(t, OverviewPortfolio{
		Total:         0, // unit repository not wired — status counts degrade to zero
		Rented:        0,
		Vacant:        0,
		Maintenance:   0,
		AvailableSoon: 6, // sourced from OverviewCounts, not the unit repository
	}, resp.Portfolio)

	assert.Equal(t, OverviewLeasing{
		ActiveProspects:         12,
		ViewingsThisWeek:        5,
		ApplicationsUnderReview: 4,
		PlannedMoveIns:          3,
		LeasesExpiring60d:       6,
	}, resp.Leasing)

	assert.Equal(t, OverviewMandates{
		ByType:       map[string]int64{"rental": 104, "sales": 21, "tax": 33},
		ExpiringSoon: 7,
	}, resp.Mandates)

	assert.Equal(t, OverviewToWatch{
		UrgentMaintenance:        2,
		NewMaintenance:           4,
		OwnerDecisionsPending:    3,
		LeasesExpiring:           6,
		StatementsNotDistributed: 1,
	}, resp.ToWatch)

	require.Len(t, resp.RecentActivity, 1)
	assert.Equal(t, "rental", resp.RecentActivity[0].Type)
	assert.Equal(t, "Tenant move-in — Apt A101", resp.RecentActivity[0].Summary)
	assert.True(t, resp.RecentActivity[0].At.Equal(activityAt))

	// No financial-view checker wired ⇒ fail-closed: financial_cycle omitted.
	assert.Nil(t, resp.FinancialCycle)
}

func TestGetAgencyOverview_FinancialCycleGating(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()

	baseReader := func() *fakeKPIReader {
		return &fakeKPIReader{
			dashboard: &KPIDashboardCounts{ArrearsCount: 11, RevenueCurrency: "XOF"},
			overview:  &OverviewCounts{TransactionsToReconcile: 7},
		}
	}

	tests := []struct {
		name          string
		checker       FinancialViewChecker
		collectionErr error
		wantBlock     *OverviewFinancialCycle
	}{
		{
			name:      "no checker wired — omitted (fail closed)",
			checker:   nil,
			wantBlock: nil,
		},
		{
			name:      "checker denies — omitted",
			checker:   &fakeFinancialViewChecker{allowed: false},
			wantBlock: nil,
		},
		{
			name:    "checker grants — computed and included",
			checker: &fakeFinancialViewChecker{allowed: true},
			wantBlock: &OverviewFinancialCycle{
				RentCollectionRate:      75,
				OverdueAccounts:         11,
				TransactionsToReconcile: 7,
			},
		},
		{
			name:          "checker grants but collection-rate reader errors — defaults to 0, block still included",
			checker:       &fakeFinancialViewChecker{allowed: true},
			collectionErr: assert.AnError,
			wantBlock: &OverviewFinancialCycle{
				RentCollectionRate:      0,
				OverdueAccounts:         11,
				TransactionsToReconcile: 7,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewKPITrackerService(baseReader(), &MockEventBus{}, NewMockCacheRepository(), nil)
			if tt.checker != nil {
				svc.SetFinancialViewChecker(tt.checker)
			}
			svc.SetCollectionRateReader(&fakeCollectionRateReader{rate: 75, err: tt.collectionErr})

			resp, err := svc.GetAgencyOverview(context.Background(), tenantID, userID)
			require.NoError(t, err)
			require.NotNil(t, resp)

			assert.Equal(t, tt.wantBlock, resp.FinancialCycle)
		})
	}
}

func TestGetAgencyOverview_MandatesDefaultsToZeroKeysWhenUnwired(t *testing.T) {
	reader := &fakeKPIReader{dashboard: &KPIDashboardCounts{RevenueCurrency: "XOF"}, overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)

	resp, err := svc.GetAgencyOverview(context.Background(), domain.NewID(), domain.NewID())
	require.NoError(t, err)

	assert.Equal(t, map[string]int64{"rental": 0, "sales": 0, "tax": 0}, resp.Mandates.ByType)
	assert.Equal(t, int64(0), resp.Mandates.ExpiringSoon)
	assert.Empty(t, resp.RecentActivity)
	assert.NotNil(t, resp.RecentActivity) // empty slice, not nil, per handler contract
}

type fakeRecentMaintenanceReader struct {
	items []ActivityFeedItem
	err   error
}

func (f *fakeRecentMaintenanceReader) RecentMaintenanceRequests(_ context.Context, _ domain.ID, _ int) ([]ActivityFeedItem, error) {
	return f.items, f.err
}

func TestGetAgencyOverview_RecentActivityMergesMaintenanceNewestFirst(t *testing.T) {
	reader := &fakeKPIReader{dashboard: &KPIDashboardCounts{RevenueCurrency: "XOF"}, overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	now := time.Now()

	activities := make([]ActivityFeedItem, 0, recentActivityLimit)
	for i := 0; i < recentActivityLimit; i++ {
		activities = append(activities, ActivityFeedItem{Type: "property", Summary: "staff action", At: now.Add(-time.Duration(i+2) * time.Hour)})
	}
	svc.SetActivityFeedReader(&fakeActivityFeedReader{items: activities})
	svc.SetRecentMaintenanceReader(&fakeRecentMaintenanceReader{items: []ActivityFeedItem{
		{Type: "maintenance", Summary: "Jean Dupont reported 'Leaking tap', Unit 204", At: now.Add(-time.Hour),
			Code: ActivityCodeMaintenanceRequestCreated, Params: map[string]string{"requester": "Jean Dupont"}},
		{Type: "maintenance", Summary: "old request", At: now.Add(-48 * time.Hour)},
	}})

	resp, err := svc.GetAgencyOverview(context.Background(), domain.NewID(), domain.NewID())
	require.NoError(t, err)

	require.Len(t, resp.RecentActivity, recentActivityLimit)
	assert.Equal(t, ActivityCodeMaintenanceRequestCreated, resp.RecentActivity[0].Code)
	assert.Equal(t, "Jean Dupont", resp.RecentActivity[0].Params["requester"])
	for i := 1; i < len(resp.RecentActivity); i++ {
		assert.False(t, resp.RecentActivity[i].At.After(resp.RecentActivity[i-1].At), "newest first")
	}
	// The oldest item falls past the limit.
	for _, item := range resp.RecentActivity {
		assert.NotEqual(t, "old request", item.Summary)
	}
}

func TestGetAgencyOverview_RecentActivityKeepsMaintenanceWhenActivityFeedFails(t *testing.T) {
	reader := &fakeKPIReader{dashboard: &KPIDashboardCounts{RevenueCurrency: "XOF"}, overview: &OverviewCounts{}}
	svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
	svc.SetActivityFeedReader(&fakeActivityFeedReader{err: assert.AnError})
	svc.SetRecentMaintenanceReader(&fakeRecentMaintenanceReader{items: []ActivityFeedItem{{Type: "maintenance", Summary: "new", At: time.Now()}}})

	resp, err := svc.GetAgencyOverview(context.Background(), domain.NewID(), domain.NewID())
	require.NoError(t, err)
	require.Len(t, resp.RecentActivity, 1)
	assert.Equal(t, "maintenance", resp.RecentActivity[0].Type)
}

// fakeKPISnapshotStore records the captured snapshot and returns a preset
// baseline, so trend assembly can be tested without a database.
type fakeKPISnapshotStore struct {
	captured *AgencyKPISnapshot
	baseline *AgencyKPISnapshot
	baseErr  error
}

func (f *fakeKPISnapshotStore) UpsertDaily(_ context.Context, _ domain.ID, snap AgencyKPISnapshot) error {
	f.captured = &snap
	return nil
}

func (f *fakeKPISnapshotStore) Baseline(_ context.Context, _ domain.ID, _ time.Time) (*AgencyKPISnapshot, error) {
	return f.baseline, f.baseErr
}

func TestGetAgencyOverview_KPITrends(t *testing.T) {
	reader := &fakeKPIReader{
		dashboard: &KPIDashboardCounts{ActiveOwnerCount: 93, ManagedPropertyCount: 132, LeaseCount: 300, RevenueCurrency: "XOF"},
		overview:  &OverviewCounts{},
	}

	t.Run("no store wired — trends omitted", func(t *testing.T) {
		svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
		resp, err := svc.GetAgencyOverview(context.Background(), domain.NewID(), domain.NewID())
		require.NoError(t, err)
		assert.Nil(t, resp.Trends)
	})

	t.Run("no baseline yet — trends omitted but snapshot still captured", func(t *testing.T) {
		store := &fakeKPISnapshotStore{baseline: nil}
		svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
		svc.SetKPISnapshotStore(store)
		resp, err := svc.GetAgencyOverview(context.Background(), domain.NewID(), domain.NewID())
		require.NoError(t, err)
		assert.Nil(t, resp.Trends)
		require.NotNil(t, store.captured)
		assert.Equal(t, float64(93), store.captured.Metrics["active_owners"])
		assert.Equal(t, float64(300), store.captured.Metrics["active_leases"])
	})

	t.Run("baseline present — per-metric direction + delta", func(t *testing.T) {
		store := &fakeKPISnapshotStore{baseline: &AgencyKPISnapshot{
			CapturedOn: time.Date(2026, 8, 30, 0, 0, 0, 0, time.UTC),
			Metrics: map[string]float64{
				"active_owners":      90,  // 93 now → up +3
				"managed_properties": 132, // 132 now → flat
				"active_leases":      310, // 300 now → down -10
				// occupancy_rate omitted from baseline → no trend for it
			},
		}}
		svc := NewKPITrackerService(reader, &MockEventBus{}, NewMockCacheRepository(), nil)
		svc.SetKPISnapshotStore(store)

		resp, err := svc.GetAgencyOverview(context.Background(), domain.NewID(), domain.NewID())
		require.NoError(t, err)
		require.NotNil(t, resp.Trends)
		assert.Equal(t, "2026-08-30", resp.Trends.BaselineDate)
		assert.Equal(t, OverviewKPITrend{Direction: "up", Delta: 3}, resp.Trends.Metrics["active_owners"])
		assert.Equal(t, OverviewKPITrend{Direction: "flat", Delta: 0}, resp.Trends.Metrics["managed_properties"])
		assert.Equal(t, OverviewKPITrend{Direction: "down", Delta: -10}, resp.Trends.Metrics["active_leases"])
		// occupancy_rate had no baseline value → no trend key
		_, ok := resp.Trends.Metrics["occupancy_rate"]
		assert.False(t, ok)
	})
}
