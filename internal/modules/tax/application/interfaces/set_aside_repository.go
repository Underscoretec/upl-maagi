package interfaces

import (
	"context"
	"time"

	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
)

// PlanMandateInfo is what a plan needs from its tax mandate to decide which properties it covers.
type PlanMandateInfo struct {
	Currency string
	// PropertyID is the property of the tax mandate (an engagement is per property).
	PropertyID *domain.ID
}

// SetAsideRepository persists the decisions of the deduction run (tax.funding_plan_set_asides, FORCE RLS) and
// reads the plan versions that run and the tax files the spread methods rest on. Every method is ctx-only:
// it joins the tenant transaction carried by ctx.
type SetAsideRepository interface {
	// ListRunningVersions returns the owner's active versions whose period includes the day, on plans whose
	// tax mandate is active, newest effective date first.
	ListRunningVersions(ctx context.Context, tenantID, ownerID domain.ID, day time.Time) ([]*taxDomain.FundingPlanVersion, error)
	// PlanMandates returns, by plan id, the currency and mandate property of the owner's plans.
	PlanMandates(ctx context.Context, tenantID, ownerID domain.ID) (map[domain.ID]PlanMandateInfo, error)
	// GetByAllocation returns nil when no decision was recorded for the allocation.
	GetByAllocation(ctx context.Context, tenantID, allocationID domain.ID) (*taxDomain.SetAsideRecord, error)
	// Insert writes a record; a replay (same allocation, missed month or release transaction) is a no-op and
	// reports false.
	Insert(ctx context.Context, rec *taxDomain.SetAsideRecord) (bool, error)
	PeriodTotals(ctx context.Context, tenantID, planID, versionID domain.ID, periodStart time.Time, fiscalYear int) (taxDomain.PeriodTotals, error)
	// PreviousPeriod returns nil when the plan has no record before the month.
	PreviousPeriod(ctx context.Context, tenantID, planID domain.ID, before time.Time) (*taxDomain.PreviousPeriod, error)
	// ReserveHeld is what the plan put in the owner's tax reserve and has not released.
	ReserveHeld(ctx context.Context, tenantID, planID domain.ID) (int64, error)
	ListPeriods(ctx context.Context, tenantID, planID domain.ID) ([]taxDomain.PlanPeriod, error)
	// UnpaidObligations sums what the owner's tax files still owe; fiscalYear 0 means every year, dueOn nil
	// every due date.
	UnpaidObligations(ctx context.Context, tenantID, ownerID domain.ID, fiscalYear int, dueOn *time.Time) (int64, error)
	// Assessed sums the DGI notices of the owner's tax files of a fiscal year for the files whose asset covers
	// one of the properties, and counts the notices.
	Assessed(ctx context.Context, tenantID, ownerID domain.ID, fiscalYear int, propertyIDs []domain.ID) (amount int64, notices int64, err error)
}
