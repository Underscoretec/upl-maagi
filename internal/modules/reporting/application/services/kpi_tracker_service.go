package services

import (
	"context"
	"fmt"
	"time"

	propertyDomain "maagi/internal/modules/property/domain"
	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// EngagementStatsProvider is a minimal interface for fetching engagement statistics.
// Satisfied by engagement.EngagementService.
type EngagementStatsProvider interface {
	GetStatistics(ctx context.Context, tenantID domain.ID) (*EngagementStatsResult, error)
}

// EngagementStatsResult mirrors the relevant fields from engagement service response.
type EngagementStatsResult struct {
	Total           int64                       `json:"total"`
	ByStatus        map[string]int64            `json:"by_status"`
	ByType          map[string]int64            `json:"by_type"`
	ByTypeAndStatus map[string]map[string]int64 `json:"by_type_and_status"`
	ExpiringSoon    int64                       `json:"expiring_soon"`
	DraftsCount     int64                       `json:"drafts_count"`
}

// AgencyStatsProvider is a minimal interface for fetching agency account statistics.
// Satisfied by financial.AgencyAccountService.
type AgencyStatsProvider interface {
	GetStats(ctx context.Context, tenantID domain.ID) (*AgencyStatsResult, error)
}

// AgencyStatsResult mirrors the relevant fields from agency account service response.
type AgencyStatsResult struct {
	NetBalance  domain.Money `json:"net_balance"`
	MTDIncome   domain.Money `json:"mtd_income"`
	MTDExpenses domain.Money `json:"mtd_expenses"`
}

// KPITrackerService handles tracking and publishing KPI changes
type KPITrackerService struct {
	reader   KPIReader
	eventBus domain.EventBus
	cache    reportingDomain.CacheRepository
	unitRepo propertyDomain.UnitRepository

	// Optional cross-module dependencies (set via setters to avoid circular deps)
	engagementService    EngagementStatsProvider
	agencyAccountService AgencyStatsProvider

	// Optional Home/Overview dependencies (set via setters; each is nil-safe
	// so GetAgencyOverview degrades gracefully before/without wiring).
	activityFeedReader   ActivityFeedReader
	maintenanceReader    RecentMaintenanceReader
	collectionRateReader CollectionRateReader
	financialViewChecker FinancialViewChecker

	// Optional Home/My Work dependencies (Phase 3; set via setters, each
	// nil-safe so GetMyWork degrades gracefully before/without wiring).
	userAgendaReader        UserAgendaReader
	portfolioActivityReader PortfolioActivityReader
	assignedCaseReader      AssignedCaseReader
	notificationCountReader NotificationCountReader

	// tasksReader is the Phase 4 `tasks` module read-port (set via setter,
	// nil-safe so GetMyWork degrades gracefully before/without wiring).
	tasksReader TasksReader

	// workItemTasksReader / workItemCaseReader are the unified work-queue
	// item-list ports (my_work_items_service.go). Set via setters, each nil-safe
	// so GetMyWorkItems degrades gracefully (that source contributes nothing).
	workItemTasksReader     WorkItemTasksReader
	workItemCaseReader      WorkItemCaseReader
	workItemApprovalReaders []WorkItemApprovalReader

	// kpiSnapshotStore persists/reads daily KPI snapshots for Overview trend
	// markers (set via setter, nil-safe so GetAgencyOverview omits trends
	// before/without wiring).
	kpiSnapshotStore KPISnapshotStore

	// Financial Control Center dependencies (Build 2; set via setters, each
	// nil-safe so GetControlCenter degrades gracefully before/without wiring).
	// Wired in cmd/api/init_modules.go, AFTER registerModuleRoutes — see
	// control_center_ports.go's header comment for why.
	collectionsKPIReader  CollectionsKPIReader
	disbursementKPIReader DisbursementKPIReader

	// Financial Control Center, Increment 1-3 (deadlines, statements status,
	// month-end close). Set via setters, each nil-safe so GetControlCenter
	// degrades gracefully before/without wiring.
	deadlinesReader  DeadlinesReader
	statementsReader StatementsStatusReader
	periodCloseStore PeriodCloseStore

	// closeConfigReader is the Financial Control Center, Fix 3 per-agency
	// month-end-close override source (control_center_month_end_close.go).
	// Set via setter, nil-safe: GetControlCenter falls back to
	// enabled=true/all-standard-tasks before/without wiring.
	closeConfigReader CloseConfigReader
}

// NewKPITrackerService creates a new KPI tracker service
func NewKPITrackerService(
	reader KPIReader,
	eventBus domain.EventBus,
	cache reportingDomain.CacheRepository,
	unitRepo propertyDomain.UnitRepository,
) *KPITrackerService {
	return &KPITrackerService{
		reader:   reader,
		eventBus: eventBus,
		cache:    cache,
		unitRepo: unitRepo,
	}
}

// SetUnitRepository sets the unit repository after construction
// This is used to break circular dependency between Reporting and Property modules
// The unitRepo is optional - if nil, unit statistics will return zero values
func (s *KPITrackerService) SetUnitRepository(unitRepo propertyDomain.UnitRepository) {
	s.unitRepo = unitRepo
}

// SetEngagementService sets the engagement stats provider for dashboard KPIs.
// Optional - if nil, engagement stats are omitted from the dashboard response.
func (s *KPITrackerService) SetEngagementService(svc EngagementStatsProvider) {
	s.engagementService = svc
}

// SetAgencyAccountService sets the agency account stats provider for dashboard KPIs.
// Optional - if nil, agency financial stats are omitted from the dashboard response.
func (s *KPITrackerService) SetAgencyAccountService(svc AgencyStatsProvider) {
	s.agencyAccountService = svc
}

// SetActivityFeedReader sets the recent-activity source for GetAgencyOverview.
// Optional — if nil, recent_activity is returned as an empty slice.
func (s *KPITrackerService) SetActivityFeedReader(reader ActivityFeedReader) {
	s.activityFeedReader = reader
}

// SetRecentMaintenanceReader sets the source of new maintenance requests merged
// into the Overview's recent activity. Optional — if nil, they are left out.
func (s *KPITrackerService) SetRecentMaintenanceReader(reader RecentMaintenanceReader) {
	s.maintenanceReader = reader
}

// SetCollectionRateReader sets the rent-collection-rate source for the
// Overview's financial_cycle block. Optional — if nil, rent_collection_rate
// defaults to 0.
func (s *KPITrackerService) SetCollectionRateReader(reader CollectionRateReader) {
	s.collectionRateReader = reader
}

// SetFinancialViewChecker sets the permission check gating the Overview's
// financial_cycle block. Optional — if nil, the block is always omitted
// (fail-closed default).
func (s *KPITrackerService) SetFinancialViewChecker(checker FinancialViewChecker) {
	s.financialViewChecker = checker
}

// SetUserAgendaReader sets the per-user calendar source for GetMyWork's
// "my agenda" block. Optional — if nil, my_agenda is returned as an empty slice.
func (s *KPITrackerService) SetUserAgendaReader(reader UserAgendaReader) {
	s.userAgendaReader = reader
}

// SetPortfolioActivityReader sets the portfolio-scoped activity source for
// GetMyWork's "portfolio activity" block. Optional — if nil,
// portfolio_activity is returned as an empty slice.
func (s *KPITrackerService) SetPortfolioActivityReader(reader PortfolioActivityReader) {
	s.portfolioActivityReader = reader
}

// SetAssignedCaseReader sets the assigned-maintenance source for GetMyWork's
// "my files" block and the overdue KPI. Optional — if nil, both degrade to
// zero values.
func (s *KPITrackerService) SetAssignedCaseReader(reader AssignedCaseReader) {
	s.assignedCaseReader = reader
}

// SetNotificationCountReader sets the unread-notification source for
// GetMyWork's awaiting_third_party KPI. Optional — if nil, it defaults to 0.
func (s *KPITrackerService) SetNotificationCountReader(reader NotificationCountReader) {
	s.notificationCountReader = reader
}

// SetTasksReader sets the Phase 4 `tasks` module source for GetMyWork's
// owner-decision/collection/move-in-out/dispute "my files" counts and their
// contribution to the overdue/to-do KPI strip. Optional — if nil, those
// counts default to 0 (the Phase 3 behaviour).
func (s *KPITrackerService) SetTasksReader(reader TasksReader) {
	s.tasksReader = reader
}

// SetWorkItemTasksReader sets the open-tasks item source for GetMyWorkItems'
// unified queue. Optional — if nil, tasks contribute no rows.
func (s *KPITrackerService) SetWorkItemTasksReader(reader WorkItemTasksReader) {
	s.workItemTasksReader = reader
}

// SetWorkItemCaseReader sets the non-terminal maintenance-case item source for
// GetMyWorkItems' unified queue. Optional — if nil, maintenance contributes no
// rows.
func (s *KPITrackerService) SetWorkItemCaseReader(reader WorkItemCaseReader) {
	s.workItemCaseReader = reader
}

// SetWorkItemApprovalReader adds a pending-approvals item source for GetMyWorkItems' unified queue
// (each module that has decisions waiting adds its own: proformas, Payment Center exceptions).
// Optional — if nil, approvals contribute no rows.
func (s *KPITrackerService) SetWorkItemApprovalReader(reader WorkItemApprovalReader) {
	if reader != nil {
		s.workItemApprovalReaders = append(s.workItemApprovalReaders, reader)
	}
}

// SetKPISnapshotStore sets the daily-snapshot store that powers the Overview
// trend markers. Optional — if nil, GetAgencyOverview omits the trends block
// (and captures no snapshots).
func (s *KPITrackerService) SetKPISnapshotStore(store KPISnapshotStore) {
	s.kpiSnapshotStore = store
}

// TrackOwnerCount tracks changes in owner count for a tenant
func (s *KPITrackerService) TrackOwnerCount(ctx context.Context, tenantID domain.ID, changeReason string) error {
	// Get cached count
	cacheKey := fmt.Sprintf("kpi:owners:%s", tenantID.String())
	oldCount := s.getIntFromCache(ctx, cacheKey)

	// Query current owner count from database (exclude deleted owners)
	newCount, err := s.reader.CountOwnersExcludingDeleted(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to count owners: %w", err)
	}

	// Query total properties count
	propertiesCount, err := s.reader.CountProperties(ctx, tenantID, nil)
	if err != nil {
		return fmt.Errorf("failed to count properties: %w", err)
	}

	// Only publish event if count changed
	if int(newCount) != oldCount {
		event := domain.NewOwnerCountChangedEvent(
			tenantID,
			oldCount,
			int(newCount),
			int(propertiesCount),
			changeReason,
		)

		if err := s.eventBus.Publish(ctx, event); err != nil {
			return fmt.Errorf("failed to publish owner count event: %w", err)
		}

		// Update cache
		if err := s.cache.Set(ctx, cacheKey, int(newCount), 24*time.Hour); err != nil {
			// Log error but don't fail operation
		}
	}

	return nil
}

// TrackPropertyCount tracks changes in property count for a tenant and optionally an owner
func (s *KPITrackerService) TrackPropertyCount(ctx context.Context, tenantID domain.ID, ownerID *domain.ID, changeReason string) error {
	// Build cache key based on whether we're tracking for specific owner
	var cacheKey string
	if ownerID != nil {
		cacheKey = fmt.Sprintf("kpi:properties:owner:%s", ownerID.String())
	} else {
		cacheKey = fmt.Sprintf("kpi:properties:%s", tenantID.String())
	}

	// Get cached count
	oldCount := s.getIntFromCache(ctx, cacheKey)

	// Query current property count (optionally scoped to an owner)
	newCount, err := s.reader.CountProperties(ctx, tenantID, ownerID)
	if err != nil {
		return fmt.Errorf("failed to count properties: %w", err)
	}

	// Only publish event if count changed
	if int(newCount) != oldCount {
		event := domain.NewPropertyCountChangedEvent(
			tenantID,
			oldCount,
			int(newCount),
			ownerID,
			changeReason,
		)

		if err := s.eventBus.Publish(ctx, event); err != nil {
			return fmt.Errorf("failed to publish property count event: %w", err)
		}

		// Update cache
		if err := s.cache.Set(ctx, cacheKey, int(newCount), 24*time.Hour); err != nil {
			// Log error but don't fail operation
		}
	}

	return nil
}

// TrackRenterCount tracks changes in active renter count for a tenant and optionally a property
func (s *KPITrackerService) TrackRenterCount(ctx context.Context, tenantID domain.ID, propertyID *domain.ID, changeReason string) error {
	// Build cache key
	var cacheKey string
	if propertyID != nil {
		cacheKey = fmt.Sprintf("kpi:renters:property:%s", propertyID.String())
	} else {
		cacheKey = fmt.Sprintf("kpi:renters:%s", tenantID.String())
	}

	// Get cached count
	oldCount := s.getIntFromCache(ctx, cacheKey)

	// Query current active renter count (renters with active/pending leases,
	// optionally scoped to a property).
	newCount, err := s.reader.CountActiveRenters(ctx, tenantID, propertyID)
	if err != nil {
		return fmt.Errorf("failed to count renters: %w", err)
	}

	// Only publish event if count changed
	if int(newCount) != oldCount {
		event := domain.NewRenterCountChangedEvent(
			tenantID,
			oldCount,
			int(newCount),
			propertyID,
			changeReason,
		)

		if err := s.eventBus.Publish(ctx, event); err != nil {
			return fmt.Errorf("failed to publish renter count event: %w", err)
		}

		// Update cache
		if err := s.cache.Set(ctx, cacheKey, int(newCount), 24*time.Hour); err != nil {
			// Log error but don't fail operation
		}
	}

	return nil
}

// TrackMaintenanceCount tracks changes in maintenance request count by status
func (s *KPITrackerService) TrackMaintenanceCount(ctx context.Context, tenantID domain.ID, status string, changeReason string) error {
	// Build cache key with status
	cacheKey := fmt.Sprintf("kpi:maintenance:%s:%s", tenantID.String(), status)

	// Get cached count
	oldCount := s.getIntFromCache(ctx, cacheKey)

	// Query current maintenance count for the status (maintenance REQUESTS, not
	// work orders — tracks all requests from tenants, owners, and managers).
	newCount, err := s.reader.CountMaintenanceByStatus(ctx, tenantID, status)
	if err != nil {
		return fmt.Errorf("failed to count maintenance requests: %w", err)
	}

	// Only publish event if count changed
	if int(newCount) != oldCount {
		event := domain.NewMaintenanceCountChangedEvent(
			tenantID,
			oldCount,
			int(newCount),
			status,
			changeReason,
		)

		if err := s.eventBus.Publish(ctx, event); err != nil {
			return fmt.Errorf("failed to publish maintenance count event: %w", err)
		}

		// Update cache
		if err := s.cache.Set(ctx, cacheKey, int(newCount), 24*time.Hour); err != nil {
			// Log error but don't fail operation
		}
	}

	return nil
}

// TrackRevenue tracks changes in monthly revenue for a tenant
func (s *KPITrackerService) TrackRevenue(ctx context.Context, tenantID domain.ID, month string, invoiceID *domain.ID, changeReason string) error {
	// Build cache key with month
	cacheKey := fmt.Sprintf("kpi:revenue:%s:%s", tenantID.String(), month)

	// Get cached revenue
	oldRevenue := s.getMoneyFromCache(ctx, cacheKey)

	// Query current monthly revenue — sum of paid invoices for the month.
	totalAmount, currency, err := s.reader.SumPaidRevenueForMonth(ctx, tenantID, month)
	if err != nil {
		return fmt.Errorf("failed to calculate revenue: %w", err)
	}

	newRevenue := domain.Money{
		Amount:   totalAmount,
		Currency: currency,
	}

	// Only publish event if revenue changed
	if newRevenue.Amount != oldRevenue.Amount || newRevenue.Currency != oldRevenue.Currency {
		event := domain.NewRevenueChangedEvent(
			tenantID,
			oldRevenue,
			newRevenue,
			month,
			invoiceID,
			changeReason,
		)

		if err := s.eventBus.Publish(ctx, event); err != nil {
			return fmt.Errorf("failed to publish revenue event: %w", err)
		}

		// Update cache
		if err := s.cache.Set(ctx, cacheKey, newRevenue, 24*time.Hour); err != nil {
			// Log error but don't fail operation
		}
	}

	return nil
}

// TrackAllKPIs tracks all KPI changes for a tenant (useful for initial data load or full refresh)
func (s *KPITrackerService) TrackAllKPIs(ctx context.Context, tenantID domain.ID) error {
	// Track owner count
	if err := s.TrackOwnerCount(ctx, tenantID, "full_refresh"); err != nil {
		return fmt.Errorf("failed to track owner count: %w", err)
	}

	// Track property count (tenant-wide)
	if err := s.TrackPropertyCount(ctx, tenantID, nil, "full_refresh"); err != nil {
		return fmt.Errorf("failed to track property count: %w", err)
	}

	// Track renter count (tenant-wide)
	if err := s.TrackRenterCount(ctx, tenantID, nil, "full_refresh"); err != nil {
		return fmt.Errorf("failed to track renter count: %w", err)
	}

	// Track maintenance counts for each status
	statuses := []string{"submitted", "in_progress", "completed"}
	for _, status := range statuses {
		if err := s.TrackMaintenanceCount(ctx, tenantID, status, "full_refresh"); err != nil {
			return fmt.Errorf("failed to track maintenance count for %s: %w", status, err)
		}
	}

	// Track revenue for current month
	currentMonth := time.Now().Format("2006-01")
	if err := s.TrackRevenue(ctx, tenantID, currentMonth, nil, "full_refresh"); err != nil {
		return fmt.Errorf("failed to track revenue: %w", err)
	}

	return nil
}

// Helper methods

// getUnitStatistics computes unit-level occupancy stats, gracefully handling
// a missing unit repository (returns zero-value stats) or per-query errors
// (each count degrades to zero, matching GetKPIDashboard's original
// behaviour). Shared by GetKPIDashboard and GetAgencyOverview.
func (s *KPITrackerService) getUnitStatistics(ctx context.Context, tenantID domain.ID) UnitStatistics {
	var unitStats UnitStatistics

	// Only fetch unit stats if unit repository is available (handles circular dependency during bootstrap)
	if s.unitRepo == nil {
		return unitStats
	}

	// Total managed units (excludes units on terminated/inactive/sold properties)
	totalUnits, err := s.unitRepo.CountManagedByTenantID(ctx, tenantID)
	if err != nil {
		// Fallback to unfiltered count if managed method not available
		totalUnits, err = s.unitRepo.CountByTenantID(ctx, tenantID)
		if err != nil {
			totalUnits = 0
		}
	}
	unitStats.TotalUnits = int(totalUnits)

	// Occupied units (status = 'rented') on managed properties only
	occupiedUnits, err := s.unitRepo.CountManagedByTenantIDAndStatus(ctx, tenantID, propertyDomain.UnitStatusRented)
	if err != nil {
		occupiedUnits = 0
	}
	unitStats.OccupiedUnits = int(occupiedUnits)

	// Vacant units (status = 'available') on managed properties only
	vacantUnits, err := s.unitRepo.CountManagedByTenantIDAndStatus(ctx, tenantID, propertyDomain.UnitStatusAvailable)
	if err != nil {
		vacantUnits = 0
	}
	unitStats.VacantUnits = int(vacantUnits)

	// Maintenance units (status = 'maintenance' or 'renovation') on managed properties only
	maintenanceUnits, err := s.unitRepo.CountManagedByTenantIDAndStatus(ctx, tenantID, propertyDomain.UnitStatusMaintenance)
	if err != nil {
		maintenanceUnits = 0
	}
	renovationUnits, err := s.unitRepo.CountManagedByTenantIDAndStatus(ctx, tenantID, propertyDomain.UnitStatusRenovation)
	if err != nil {
		renovationUnits = 0
	}
	unitStats.MaintenanceUnits = int(maintenanceUnits + renovationUnits)

	// Reserved units (status = 'reserved') — a draft/pending lease holds the
	// unit; it flips to 'rented' on lease activation. Surfaced as its own bucket
	// (not folded into occupied) since the lease isn't active/rent-generating yet.
	reservedUnits, err := s.unitRepo.CountManagedByTenantIDAndStatus(ctx, tenantID, propertyDomain.UnitStatusReserved)
	if err != nil {
		reservedUnits = 0
	}
	unitStats.ReservedUnits = int(reservedUnits)

	// Calculate occupancy rate (occupied / total * 100)
	if unitStats.TotalUnits > 0 {
		unitStats.OccupancyRate = (float64(unitStats.OccupiedUnits) / float64(unitStats.TotalUnits)) * 100
	} else {
		unitStats.OccupancyRate = 0.0
	}

	return unitStats
}

func (s *KPITrackerService) getIntFromCache(ctx context.Context, key string) int {
	value, err := s.cache.Get(ctx, key)
	if err != nil {
		return 0
	}

	if intValue, ok := value.(int); ok {
		return intValue
	}

	return 0
}

func (s *KPITrackerService) getMoneyFromCache(ctx context.Context, key string) domain.Money {
	value, err := s.cache.Get(ctx, key)
	if err != nil {
		return domain.Money{Amount: 0, Currency: "XOF"}
	}

	if moneyValue, ok := value.(domain.Money); ok {
		return moneyValue
	}

	return domain.Money{Amount: 0, Currency: "XOF"}
}

// UnitStatistics represents unit-level statistics for the KPI dashboard
type UnitStatistics struct {
	TotalUnits       int     `json:"total_units"`       // Total units across all properties
	OccupiedUnits    int     `json:"occupied_units"`    // Units with status 'rented'
	VacantUnits      int     `json:"vacant_units"`      // Units with status 'available'
	MaintenanceUnits int     `json:"maintenance_units"` // Units under maintenance/renovation
	ReservedUnits    int     `json:"reserved_units"`    // Units with status 'reserved' (draft/pending lease)
	OccupancyRate    float64 `json:"occupancy_rate"`    // Percentage of occupied units (0-100)
}

// EngagementKPIStats represents engagement statistics in the KPI dashboard response.
type EngagementKPIStats struct {
	Total           int64                       `json:"total"`
	ByType          map[string]int64            `json:"by_type"`
	ByStatus        map[string]int64            `json:"by_status"`
	ByTypeAndStatus map[string]map[string]int64 `json:"by_type_and_status"`
	ExpiringSoon    int64                       `json:"expiring_soon"`
	DraftsCount     int64                       `json:"drafts_count"`
}

// AgencyFinancialStats represents agency financial statistics in the KPI dashboard response.
type AgencyFinancialStats struct {
	MTDIncome   domain.Money `json:"mtd_income"`
	MTDExpenses domain.Money `json:"mtd_expenses"`
	NetBalance  domain.Money `json:"net_balance"`
}

// KPIDashboardResponse represents the response structure for KPI dashboard data
type KPIDashboardResponse struct {
	OwnerCount           int            `json:"owner_count"`
	ActiveOwnerCount     int            `json:"active_owner_count"`
	InactiveOwnerCount   int            `json:"inactive_owner_count"`
	PropertyCount        int            `json:"property_count"`
	PropertiesWithLeases int            `json:"properties_with_leases"`
	PropertiesVacant     int            `json:"properties_vacant"`
	RenterCount          int            `json:"renter_count"`
	MaintenanceCount     map[string]int `json:"maintenance_count"`
	Revenue              domain.Money   `json:"revenue"`
	UnitStats            UnitStatistics `json:"unit_stats"`
	LastUpdated          time.Time      `json:"last_updated"`

	// Engagement stats (populated when engagement service is available)
	EngagementStats *EngagementKPIStats `json:"engagement_stats,omitempty"`

	// Agency financial stats (populated when agency account service is available)
	AgencyFinancials *AgencyFinancialStats `json:"agency_financials,omitempty"`

	// Operational counts
	ArrearsCount int `json:"arrears_count"`
	LeaseCount   int `json:"lease_count"`
}

// GetKPIDashboard retrieves current KPI metrics for a tenant
func (s *KPITrackerService) GetKPIDashboard(ctx context.Context, tenantID domain.ID) (*KPIDashboardResponse, error) {
	response := &KPIDashboardResponse{
		MaintenanceCount: make(map[string]int),
		LastUpdated:      time.Now(),
	}

	// Fetch every tenant-scoped aggregate in one pass (each metric degrades to
	// zero on a per-query error, preserving the prior graceful behaviour).
	counts, err := s.reader.DashboardCounts(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to read dashboard counts: %w", err)
	}
	response.OwnerCount = int(counts.OwnerCount)
	response.ActiveOwnerCount = int(counts.ActiveOwnerCount)
	response.InactiveOwnerCount = int(counts.InactiveOwnerCount)
	response.PropertyCount = int(counts.ManagedPropertyCount)
	response.PropertiesWithLeases = int(counts.PropertiesWithLeases)
	response.PropertiesVacant = int(counts.ManagedPropertyCount) - int(counts.PropertiesWithLeases)
	response.RenterCount = int(counts.RenterCount)
	response.MaintenanceCount["submitted"] = int(counts.MaintenancePending)
	response.MaintenanceCount["in_progress"] = int(counts.MaintenanceInProgress)
	response.MaintenanceCount["completed"] = int(counts.MaintenanceCompleted)
	response.Revenue = domain.Money{
		Amount:   counts.RevenueAmount,
		Currency: counts.RevenueCurrency,
	}
	response.ArrearsCount = int(counts.ArrearsCount)
	response.LeaseCount = int(counts.LeaseCount)

	// Get unit statistics - gracefully handle missing repository or tables/data
	response.UnitStats = s.getUnitStatistics(ctx, tenantID)

	// === Engagement Stats (non-blocking, nil-safe) ===
	if s.engagementService != nil {
		if engStats, err := s.engagementService.GetStatistics(ctx, tenantID); err == nil && engStats != nil {
			response.EngagementStats = &EngagementKPIStats{
				Total:           engStats.Total,
				ByType:          engStats.ByType,
				ByStatus:        engStats.ByStatus,
				ByTypeAndStatus: engStats.ByTypeAndStatus,
				ExpiringSoon:    engStats.ExpiringSoon,
				DraftsCount:     engStats.DraftsCount,
			}
		}
	}

	// === Agency Financial Stats (non-blocking, nil-safe) ===
	if s.agencyAccountService != nil {
		if agencyStats, err := s.agencyAccountService.GetStats(ctx, tenantID); err == nil && agencyStats != nil {
			response.AgencyFinancials = &AgencyFinancialStats{
				MTDIncome:   agencyStats.MTDIncome,
				MTDExpenses: agencyStats.MTDExpenses,
				NetBalance:  agencyStats.NetBalance,
			}
		}
	}

	return response, nil
}
