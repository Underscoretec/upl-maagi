package interfaces

import (
	"context"
	"time"

	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/domain"
)

// FundingPlanFilter narrows a plan listing.
type FundingPlanFilter struct {
	OwnerID *domain.ID
}

// FundingPlanRepository persists funding plans and their versions (tax.funding_plans,
// tax.funding_plan_versions, both FORCE RLS). Every method is ctx-only: it joins the tenant transaction
// carried by ctx, so the application service holds no driver types.
type FundingPlanRepository interface {
	CreatePlan(ctx context.Context, plan *taxDomain.FundingPlan) error
	GetPlan(ctx context.Context, tenantID, id domain.ID) (*taxDomain.FundingPlan, error)
	// FindPlan returns nil when the owner has no plan for the mandate.
	FindPlan(ctx context.Context, tenantID, ownerID, mandateID domain.ID) (*taxDomain.FundingPlan, error)
	ListPlans(ctx context.Context, tenantID domain.ID, f FundingPlanFilter, offset, limit int) ([]*taxDomain.FundingPlan, int64, error)
	// LockPlan serializes concurrent changes to one plan's versions for the rest of the transaction.
	LockPlan(ctx context.Context, tenantID, planID domain.ID) error

	// NextVersionNumber returns the number the plan's next version takes.
	NextVersionNumber(ctx context.Context, tenantID, planID domain.ID) (int, error)
	CreateVersion(ctx context.Context, v *taxDomain.FundingPlanVersion) error
	// UpdateVersion writes the version, provided it is still in expectedStatus (optimistic guard: a
	// concurrent change returns a conflict error).
	UpdateVersion(ctx context.Context, v *taxDomain.FundingPlanVersion, expectedStatus taxDomain.PlanVersionStatus) error
	GetVersion(ctx context.Context, tenantID, id domain.ID) (*taxDomain.FundingPlanVersion, error)
	ListVersions(ctx context.Context, tenantID, planID domain.ID) ([]*taxDomain.FundingPlanVersion, error)
	ListVersionsByPlans(ctx context.Context, tenantID domain.ID, planIDs []domain.ID) (map[domain.ID][]*taxDomain.FundingPlanVersion, error)
	// GetActiveVersion returns nil when the plan has no active version.
	GetActiveVersion(ctx context.Context, tenantID, planID domain.ID) (*taxDomain.FundingPlanVersion, error)
	// ListApprovedDue returns approved versions whose effective_from has been reached on asOf.
	ListApprovedDue(ctx context.Context, tenantID domain.ID, asOf time.Time) ([]*taxDomain.FundingPlanVersion, error)
}

// FundingPlanMandate is the tax engagement a plan hangs on.
type FundingPlanMandate struct {
	ID            domain.ID
	OwnerID       domain.ID
	Status        string
	OwnerCurrency string // the owner account's currency, "" when the owner has none
}

// TaxMandateReader reads tax mandates (engagement.engagements with engagement_type 'tax').
type TaxMandateReader interface {
	// GetTaxMandate returns nil when no tax engagement has that id.
	GetTaxMandate(ctx context.Context, tenantID, mandateID domain.ID) (*FundingPlanMandate, error)
}
