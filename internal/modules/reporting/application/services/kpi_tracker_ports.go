package services

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// KPIDashboardCounts is the bundle of tenant-scoped aggregates GetKPIDashboard
// reads in a single pass. Each field mirrors a count/sum the dashboard renders;
// queries that hit a not-yet-migrated table degrade to zero (the reader tolerates
// per-metric failures, matching the service's original graceful behaviour).
type KPIDashboardCounts struct {
	OwnerCount            int64
	ActiveOwnerCount      int64
	InactiveOwnerCount    int64
	ManagedPropertyCount  int64
	PropertiesWithLeases  int64
	RenterCount           int64
	MaintenancePending    int64
	MaintenanceInProgress int64
	MaintenanceCompleted  int64
	RevenueAmount         int64
	RevenueCurrency       string
	ArrearsCount          int64
	LeaseCount            int64
}

// OverviewCounts bundles the tenant-scoped counts unique to the agency-wide
// Home/Overview aggregation (KPITrackerService.GetAgencyOverview) that
// GetKPIDashboard does not need. Kept separate from KPIDashboardCounts so the
// existing /reporting/kpi-dashboard endpoint does not pay for queries it never
// renders. Every field degrades to zero on a per-query error, matching
// DashboardCounts' graceful behaviour.
type OverviewCounts struct {
	// ActiveProspects counts prospects still in the pipeline (not yet
	// converted, rejected, or closed).
	ActiveProspects int64
	// ViewingsThisWeek counts scheduled property viewings in the next 7 days.
	ViewingsThisWeek int64
	// ApplicationsUnderReview counts prospects in the applicant/in_vetting
	// stages.
	ApplicationsUnderReview int64
	// PlannedMoveIns counts prospects that have progressed past lease
	// signature/payment and are pipelined toward a physical move-in.
	PlannedMoveIns int64
	// LeasesExpiring60d counts active leases ending within 60 days (the COUNT
	// variant of LeaseRepository.FindExpiringLeases(60, ...)).
	LeasesExpiring60d int64
	// AvailableSoonUnits counts active leases ending within 30 days — a proxy
	// for units that will become vacant ("available soon") absent a dedicated
	// unit status.
	AvailableSoonUnits int64
	// TransactionsToReconcile counts payments stuck in pending/processing
	// beyond the reconciliation sweeper's MinAge threshold, tenant-scoped
	// (mirrors financial.list_stuck_pending_payments' criteria).
	TransactionsToReconcile int64
	// UrgentMaintenance counts open maintenance requests with priority urgent.
	UrgentMaintenance int64
	// NewMaintenance counts maintenance requests still in status submitted.
	NewMaintenance int64
	// OwnerDecisionsPending counts owner statements awaiting owner/reviewer
	// decision (status = pending_review).
	OwnerDecisionsPending int64
	// StatementsNotDistributed counts owner statements that are
	// finalized/issued but have not yet been sent to the owner.
	StatementsNotDistributed int64
}

// KPIReader is the driver-free read port for KPITrackerService. All counts are
// tenant-scoped (the tables are RLS-fenced; the production implementation
// repositories.PgxKPIReader sets the tenant GUC via database.InTenantTx).
type KPIReader interface {
	// CountOwnersExcludingDeleted counts owners whose status is not 'deleted'.
	CountOwnersExcludingDeleted(ctx context.Context, tenantID domain.ID) (int64, error)
	// CountProperties counts properties for the tenant, optionally scoped to an owner.
	CountProperties(ctx context.Context, tenantID domain.ID, ownerID *domain.ID) (int64, error)
	// CountActiveRenters counts leases in status active/pending, optionally scoped
	// to a property.
	CountActiveRenters(ctx context.Context, tenantID domain.ID, propertyID *domain.ID) (int64, error)
	// CountMaintenanceByStatus counts maintenance requests in a single status.
	CountMaintenanceByStatus(ctx context.Context, tenantID domain.ID, status string) (int64, error)
	// SumPaidRevenueForMonth sums paid-invoice totals for the given month
	// ("2006-01"); returns the summed amount and its currency (defaulting XOF).
	SumPaidRevenueForMonth(ctx context.Context, tenantID domain.ID, month string) (int64, string, error)
	// SumIssuedInvoicesForPeriod sums invoice totals for invoices ISSUED
	// (issue_date) within [periodFrom, periodTo] — NOT restricted to
	// status='paid', since "expected rental income" is what was billed, not
	// what has been collected (the Financial Control Center's ExpectedIncome
	// block; docs/proposals/agency/finance-control-center-and-clearance.md
	// §4). Modeled on SumPaidRevenueForMonth but filtered on issue_date
	// instead of due_date and without the paid-status restriction. Returns
	// the summed amount and its currency (defaulting XOF).
	// SumActiveLeaseRentForPeriod sums rental.leases.monthly_rent for leases
	// ACTIVE during [periodFrom, periodTo] (status='active' AND the lease's
	// [start_date, end_date] overlaps the window) — the Financial Control
	// Center's "expected rental income" (Fix 2,
	// finance-control-center-and-clearance.md; ControlCenterResponse.
	// ExpectedIncome). Modeled on OverviewCounts' existing direct
	// rental.leases reads (same schema-crossing precedent — raw SQL into
	// rental's schema from reporting's own KPIReader, no cross-module domain
	// import). Returns the summed amount and its currency (defaulting XOF).
	SumActiveLeaseRentForPeriod(ctx context.Context, tenantID domain.ID, periodFrom, periodTo time.Time) (int64, string, error)
	// DashboardCounts returns every aggregate GetKPIDashboard renders, in one pass.
	DashboardCounts(ctx context.Context, tenantID domain.ID) (*KPIDashboardCounts, error)
	// OverviewCounts returns every aggregate GetAgencyOverview renders that
	// isn't already covered by DashboardCounts, in one pass.
	OverviewCounts(ctx context.Context, tenantID domain.ID) (*OverviewCounts, error)
}

// AgencyKPISnapshot is one day's captured KPI values for a tenant, used to
// compute Overview trend markers. CapturedOn is the snapshot's calendar day.
// Metrics is a metric-name -> value map so new KPIs can be tracked without a
// schema or struct change; the key set is owned by the reporting service.
type AgencyKPISnapshot struct {
	CapturedOn time.Time
	Metrics    map[string]float64
}

// KPISnapshotStore persists and reads the daily agency KPI snapshots behind the
// Overview trend markers. Implemented over the RLS-fenced pilot pool; every
// method is tenant-scoped through the caller's context (database.InTenantTx).
type KPISnapshotStore interface {
	// UpsertDaily records today's snapshot — one row per (tenant, captured_on),
	// so repeated reads on the same day overwrite the row. Idempotent.
	UpsertDaily(ctx context.Context, tenantID domain.ID, snap AgencyKPISnapshot) error
	// Baseline returns the most recent snapshot captured on or before
	// onOrBefore, or (nil, nil) when the tenant has no snapshot that old yet.
	Baseline(ctx context.Context, tenantID domain.ID, onOrBefore time.Time) (*AgencyKPISnapshot, error)
}
