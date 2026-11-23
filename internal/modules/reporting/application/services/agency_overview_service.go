package services

import (
	"context"
	"sort"
	"time"

	"maagi/internal/shared/domain"
)

// agency_overview_service.go — Home/Overview Phase 2
// (docs/proposals/agency/home-and-leasing/home-and-leasing-consolidation-proposal.md §1).
//
// GetAgencyOverview composes the existing driver-free KPIReader port (extended
// with OverviewCounts) with three additional narrow, consumer-owned read
// ports for the cross-module data that isn't a SQL count:
//   - ActivityFeedReader  (tenant-wide recent activity, backed by user_activities)
//   - CollectionRateReader (rent collection %, backed by financial invoice stats)
//   - FinancialViewChecker (permission gate for the financial_cycle block)
// The engagement/mandate stats reuse the EngagementStatsProvider port already
// wired for GetKPIDashboard — no separate port needed for the same shape of
// data. None of these ports import another module's /domain package (the
// cross-module coupling ratchet, internal/architecture/cross_module_baseline.txt,
// only allows shrinking that set); adapters live in cmd/api/bootstrap.

// ActivityFeedItem is one entry in the Overview's tenant-wide recent-activity
// feed. Deliberately narrow (no user domain types) so this port stays outside
// the cross-module coupling ratchet.
//
// Summary is a ready-made English line. Items that carry a Code (with its
// Params) are meant to be localized by the client; Summary is their fallback.
type ActivityFeedItem struct {
	Type    string            `json:"type"`
	Summary string            `json:"summary"`
	At      time.Time         `json:"at"`
	Code    string            `json:"code,omitempty"`
	Params  map[string]string `json:"params,omitempty"`
}

// ActivityCodeMaintenanceRequestCreated marks a new maintenance request in the
// recent-activity feed. Params: requester, title, unit (may be empty), property.
const ActivityCodeMaintenanceRequestCreated = "maintenance_request_created"

// ActivityFeedReader is the consumer-owned port for the Overview's
// tenant-wide recent-activity block. Satisfied by an adapter over
// user.UserActivityService.GetActivitiesByFilters.
type ActivityFeedReader interface {
	// GetRecentActivity returns up to limit of the most recent tenant-wide
	// activities, newest first.
	GetRecentActivity(ctx context.Context, tenantID domain.ID, limit int) ([]ActivityFeedItem, error)
}

// RecentMaintenanceReader supplies the newest maintenance requests as
// recent-activity items (Type "maintenance", Code
// ActivityCodeMaintenanceRequestCreated). Read straight from the requests
// table rather than recorded as user activities, so renter submissions show up
// without an event listener and nothing is lost or written twice.
type RecentMaintenanceReader interface {
	RecentMaintenanceRequests(ctx context.Context, tenantID domain.ID, limit int) ([]ActivityFeedItem, error)
}

// CollectionRateReader is the consumer-owned port for the Overview's
// financial_cycle rent-collection percentage. Satisfied by an adapter over
// financial's invoice statistics service.
type CollectionRateReader interface {
	// GetCollectionRate returns the rent-collection rate (0-100) for the
	// tenant's current billing period.
	GetCollectionRate(ctx context.Context, tenantID domain.ID) (float64, error)
}

// FinancialViewChecker gates the Overview's financial_cycle block behind the
// financial:view permission (docs/proposals/agency/home-and-leasing/permission-matrix.md
// §4). Satisfied by an adapter over auth's AuthorizationService.CanAccessResource.
// Returns bool only (not (bool, error)) so a checker failure degrades to
// "cannot view" rather than surfacing an unrelated authz error from an
// otherwise-generic Overview read.
type FinancialViewChecker interface {
	CanViewFinancials(ctx context.Context, userID domain.ID) bool
}

// OverviewKPIs mirrors the Overview's top KPI strip.
type OverviewKPIs struct {
	ActiveOwners      int     `json:"active_owners"`
	ManagedProperties int     `json:"managed_properties"`
	OccupancyRate     float64 `json:"occupancy_rate"`
	ActiveLeases      int     `json:"active_leases"`
}

// OverviewKPITrend is the period-over-period movement of a single KPI vs the
// baseline snapshot. Delta is current − baseline in the KPI's own units (whole
// counts for owners/properties/leases; percentage points for occupancy).
type OverviewKPITrend struct {
	Direction string  `json:"direction"` // "up" | "down" | "flat"
	Delta     float64 `json:"delta"`
}

// OverviewKPITrends is the trends block, present only when a baseline snapshot
// exists (see trendBaselineDays). BaselineDate is the captured_on of the
// snapshot the deltas are measured against (YYYY-MM-DD). Metrics is keyed by KPI
// name (active_owners, managed_properties, occupancy_rate, active_leases, …) so
// new KPIs surface automatically as they're added to trackedOverviewMetrics.
type OverviewKPITrends struct {
	BaselineDate string                      `json:"baseline_date"`
	Metrics      map[string]OverviewKPITrend `json:"metrics"`
}

// OverviewPortfolio mirrors the Overview's Portfolio block.
//
// Total/Rented/Vacant/Maintenance form the unit-status partition behind the
// occupancy rate (Total = every managed unit; Rented+Vacant+Maintenance may be
// less than Total when units carry other statuses). occupancy_rate == Rented/Total,
// so a donut drawn from these fields matches the Occupancy KPI exactly.
//
// AvailableSoon is a separate FORWARD-LOOKING proxy (active leases ending within
// 30 days) — it overlaps with Rented and is NOT part of the status partition, so
// it must not be summed into the occupancy donut.
type OverviewPortfolio struct {
	Total         int `json:"total"`
	Rented        int `json:"rented"`
	Vacant        int `json:"vacant"`
	Maintenance   int `json:"maintenance"`
	Reserved      int `json:"reserved"`
	AvailableSoon int `json:"available_soon"`
}

// OverviewLeasing mirrors the Overview's "Leasing & commitments" block.
type OverviewLeasing struct {
	ActiveProspects         int `json:"active_prospects"`
	ViewingsThisWeek        int `json:"viewings_this_week"`
	ApplicationsUnderReview int `json:"applications_under_review"`
	PlannedMoveIns          int `json:"planned_move_ins"`
	LeasesExpiring60d       int `json:"leases_expiring_60d"`
}

// OverviewMandates mirrors the Overview's retained Mandates (engagements)
// block, sourced from EngagementStatsProvider.GetStatistics. ByType is keyed
// by engagement type ("rental"/"sales"/"tax"); missing keys default to 0.
type OverviewMandates struct {
	ByType       map[string]int64 `json:"by_type"`
	ExpiringSoon int64            `json:"expiring_soon"`
}

// OverviewToWatch mirrors the Overview's "to watch" operational block.
type OverviewToWatch struct {
	UrgentMaintenance        int `json:"urgent_maintenance"`
	NewMaintenance           int `json:"new_maintenance"`
	OwnerDecisionsPending    int `json:"owner_decisions_pending"`
	LeasesExpiring           int `json:"leases_expiring"`
	StatementsNotDistributed int `json:"statements_not_distributed"`
}

// OverviewFinancialCycle mirrors the Overview's gated Financial cycle block.
// Only populated (non-nil on the parent response) when the caller holds
// financial:view.
type OverviewFinancialCycle struct {
	RentCollectionRate      float64 `json:"rent_collection_rate"`
	OverdueAccounts         int     `json:"overdue_accounts"`
	TransactionsToReconcile int     `json:"transactions_to_reconcile"`
}

// AgencyOverviewResponse is the response for GET /api/v1/reporting/agency-overview.
type AgencyOverviewResponse struct {
	KPIs           OverviewKPIs            `json:"kpis"`
	Portfolio      OverviewPortfolio       `json:"portfolio"`
	Leasing        OverviewLeasing         `json:"leasing"`
	Mandates       OverviewMandates        `json:"mandates"`
	ToWatch        OverviewToWatch         `json:"to_watch"`
	RecentActivity []ActivityFeedItem      `json:"recent_activity"`
	FinancialCycle *OverviewFinancialCycle `json:"financial_cycle,omitempty"`
	Trends         *OverviewKPITrends      `json:"trends,omitempty"`
	LastUpdated    time.Time               `json:"last_updated"`
}

// recentActivityLimit caps the Overview's recent-activity feed.
const recentActivityLimit = 10

// trendBaselineDays is how far back the Overview trend markers compare against:
// the deltas are measured vs the most recent daily snapshot on or before
// (today − trendBaselineDays).
const trendBaselineDays = 30

// GetAgencyOverview assembles the agency-wide Home/Overview aggregation: a
// generic, agency-accessible snapshot (KPIs/portfolio/leasing/mandates/
// to-watch/recent-activity) plus a financial_cycle block that is computed and
// returned only when userID holds financial:view.
//
// It extends the existing driver-free KPIReader port (DashboardCounts +
// OverviewCounts) rather than building a parallel aggregator, and reads
// cross-module data that isn't a SQL count through the narrow ports above —
// each is nil-safe so the response degrades gracefully (zero values / empty
// slice / omitted block) when a dependency hasn't been wired.
func (s *KPITrackerService) GetAgencyOverview(ctx context.Context, tenantID domain.ID, userID domain.ID) (*AgencyOverviewResponse, error) {
	response := &AgencyOverviewResponse{
		RecentActivity: []ActivityFeedItem{},
		LastUpdated:    time.Now(),
	}

	// Reuse the existing composite dashboard counts for the fields Overview
	// shares with GetKPIDashboard (active owners, managed properties, active
	// leases, arrears/overdue accounts) rather than re-querying them.
	dashCounts, err := s.reader.DashboardCounts(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	// The Overview-only counts (leasing pipeline, reconcile, to-watch, etc.).
	overviewCounts, err := s.reader.OverviewCounts(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	unitStats := s.getUnitStatistics(ctx, tenantID)

	response.KPIs = OverviewKPIs{
		ActiveOwners:      int(dashCounts.ActiveOwnerCount),
		ManagedProperties: int(dashCounts.ManagedPropertyCount),
		OccupancyRate:     unitStats.OccupancyRate,
		ActiveLeases:      int(dashCounts.LeaseCount),
	}

	response.Portfolio = OverviewPortfolio{
		Total:         unitStats.TotalUnits,
		Rented:        unitStats.OccupiedUnits,
		Vacant:        unitStats.VacantUnits,
		Maintenance:   unitStats.MaintenanceUnits,
		Reserved:      unitStats.ReservedUnits,
		AvailableSoon: int(overviewCounts.AvailableSoonUnits),
	}

	response.Leasing = OverviewLeasing{
		ActiveProspects:         int(overviewCounts.ActiveProspects),
		ViewingsThisWeek:        int(overviewCounts.ViewingsThisWeek),
		ApplicationsUnderReview: int(overviewCounts.ApplicationsUnderReview),
		PlannedMoveIns:          int(overviewCounts.PlannedMoveIns),
		LeasesExpiring60d:       int(overviewCounts.LeasesExpiring60d),
	}

	// Mandates — reuse the EngagementStatsProvider already wired for
	// GetKPIDashboard (non-blocking, nil-safe: an unwired or failing provider
	// yields a zero-value Mandates block, not an error).
	mandates := OverviewMandates{ByType: map[string]int64{"rental": 0, "sales": 0, "tax": 0}}
	if s.engagementService != nil {
		if engStats, err := s.engagementService.GetStatistics(ctx, tenantID); err == nil && engStats != nil {
			for k, v := range engStats.ByType {
				mandates.ByType[k] = v
			}
			mandates.ExpiringSoon = engStats.ExpiringSoon
		}
	}
	response.Mandates = mandates

	response.ToWatch = OverviewToWatch{
		UrgentMaintenance:        int(overviewCounts.UrgentMaintenance),
		NewMaintenance:           int(overviewCounts.NewMaintenance),
		OwnerDecisionsPending:    int(overviewCounts.OwnerDecisionsPending),
		LeasesExpiring:           int(overviewCounts.LeasesExpiring60d),
		StatementsNotDistributed: int(overviewCounts.StatementsNotDistributed),
	}

	// Recent activity — non-blocking, nil-safe. User activities and new
	// maintenance requests are merged newest first.
	if s.activityFeedReader != nil {
		if items, err := s.activityFeedReader.GetRecentActivity(ctx, tenantID, recentActivityLimit); err == nil {
			response.RecentActivity = append(response.RecentActivity, items...)
		}
	}
	if s.maintenanceReader != nil {
		if items, err := s.maintenanceReader.RecentMaintenanceRequests(ctx, tenantID, recentActivityLimit); err == nil {
			response.RecentActivity = append(response.RecentActivity, items...)
		}
	}
	sort.SliceStable(response.RecentActivity, func(i, j int) bool {
		return response.RecentActivity[i].At.After(response.RecentActivity[j].At)
	})
	if len(response.RecentActivity) > recentActivityLimit {
		response.RecentActivity = response.RecentActivity[:recentActivityLimit]
	}

	// Financial cycle — computed only when the caller holds financial:view.
	// Fail-closed: no checker wired means the block is never returned.
	if s.financialViewChecker != nil && s.financialViewChecker.CanViewFinancials(ctx, userID) {
		var collectionRate float64
		if s.collectionRateReader != nil {
			if rate, err := s.collectionRateReader.GetCollectionRate(ctx, tenantID); err == nil {
				collectionRate = rate
			}
		}
		response.FinancialCycle = &OverviewFinancialCycle{
			RentCollectionRate:      collectionRate,
			OverdueAccounts:         int(dashCounts.ArrearsCount),
			TransactionsToReconcile: int(overviewCounts.TransactionsToReconcile),
		}
	}

	// Trend markers — capture today's snapshot (once/day) and compare against the
	// baseline snapshot ~trendBaselineDays ago. Best-effort and nil-safe: an
	// unwired store, a capture error, or a missing baseline simply omits trends.
	response.Trends = s.buildKPITrends(ctx, tenantID, response.KPIs, response.Portfolio.Total)

	return response, nil
}

// trackedOverviewMetrics is the single source of truth for which KPIs are
// snapshotted and trended. To trend a new KPI, add one entry here — storage
// (JSONB) and the trend computation are generic, so no schema or struct change
// is needed. Keys are the JSON names the frontend reads under trends.metrics.
func trackedOverviewMetrics(kpis OverviewKPIs, totalUnits int) map[string]float64 {
	return map[string]float64{
		"active_owners":      float64(kpis.ActiveOwners),
		"managed_properties": float64(kpis.ManagedProperties),
		"total_units":        float64(totalUnits),
		"occupancy_rate":     kpis.OccupancyRate,
		"active_leases":      float64(kpis.ActiveLeases),
	}
}

// buildKPITrends captures today's KPI snapshot and returns the trend block
// versus the baseline snapshot ~trendBaselineDays ago, or nil when the store
// isn't wired or no baseline exists yet. Never returns an error — trends are
// decorative and must not fail the Overview read. Only metrics present in BOTH
// the current snapshot and the baseline get a trend (so a newly-added KPI simply
// has no arrow until its own baseline accrues).
func (s *KPITrackerService) buildKPITrends(ctx context.Context, tenantID domain.ID, kpis OverviewKPIs, totalUnits int) *OverviewKPITrends {
	if s.kpiSnapshotStore == nil {
		return nil
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	current := trackedOverviewMetrics(kpis, totalUnits)

	// Capture today's snapshot (idempotent upsert); ignore errors.
	_ = s.kpiSnapshotStore.UpsertDaily(ctx, tenantID, AgencyKPISnapshot{
		CapturedOn: today,
		Metrics:    current,
	})

	baseline, err := s.kpiSnapshotStore.Baseline(ctx, tenantID, today.AddDate(0, 0, -trendBaselineDays))
	if err != nil || baseline == nil {
		return nil
	}

	trends := make(map[string]OverviewKPITrend, len(current))
	for key, cur := range current {
		if base, ok := baseline.Metrics[key]; ok {
			trends[key] = trendOf(cur, base)
		}
	}
	if len(trends) == 0 {
		return nil
	}

	return &OverviewKPITrends{
		BaselineDate: baseline.CapturedOn.Format("2006-01-02"),
		Metrics:      trends,
	}
}

// trendOf reports the movement of current vs baseline as a direction + signed
// delta (current − baseline) in the KPI's own units.
func trendOf(current, baseline float64) OverviewKPITrend {
	delta := current - baseline
	switch {
	case delta > 0:
		return OverviewKPITrend{Direction: "up", Delta: delta}
	case delta < 0:
		return OverviewKPITrend{Direction: "down", Delta: delta}
	default:
		return OverviewKPITrend{Direction: "flat", Delta: 0}
	}
}
