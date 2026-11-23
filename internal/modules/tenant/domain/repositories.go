package domain

import (
	"context"

	"maagi/internal/shared/domain"
)

// TenantRepository defines the interface for tenant data access.
// Repository implementations use database.GetDB(ctx, r.db) to automatically
// pick up transactions from context when called within RunInTransaction.
type TenantRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, tenant *Tenant) error
	Update(ctx context.Context, tenant *Tenant) error
	FindByID(ctx context.Context, id domain.ID) (*Tenant, error)
	FindByDomain(ctx context.Context, domain string) (*Tenant, error)
	Delete(ctx context.Context, id domain.ID) error

	// Query operations
	FindAll(ctx context.Context, limit, offset int) ([]*Tenant, int64, error)
	FindByStatus(ctx context.Context, status TenantStatus, limit, offset int) ([]*Tenant, int64, error)
	FindActive(ctx context.Context) ([]*Tenant, error)
	FindByOnboardingStage(ctx context.Context, stage OnboardingStage) ([]*Tenant, error)

	// Search operations
	SearchTenants(ctx context.Context, query string, limit, offset int) ([]*Tenant, int64, error)

	// Exists checks
	ExistsByDomain(ctx context.Context, domain string) (bool, error)
	ExistsByDomainExcludingID(ctx context.Context, domainName string, excludeID domain.ID) (bool, error)

	// Statistics
	CountByStatus(ctx context.Context, status TenantStatus) (int64, error)
	CountTotal(ctx context.Context) (int64, error)

	// Settings
	// GetOwnerStatementAttributionMode returns the per-tenant owner-statement
	// attribution mode ("clearance" or "deposit"). Returns "clearance" on any
	// error to preserve backward-compatible Phase A behaviour. Phase B and C
	// should call this and pass the result as AggregateOptions{AttributionMode}.
	// Added by Phase A.5 of the owner-statements-unification plan.
	GetOwnerStatementAttributionMode(ctx context.Context, tenantID domain.ID) (string, error)

	// UpdateOwnerStatementAttributionMode persists the per-tenant attribution mode.
	// mode must be "clearance" or "deposit"; callers validate before calling.
	// Wired by PATCH /api/v1/tenants/current/accounting-settings.
	UpdateOwnerStatementAttributionMode(ctx context.Context, tenantID domain.ID, mode string) error

	// GetCountry returns the tenant's ISO 3166-1 alpha-2 country code from
	// the dedicated tenant.organizations.country column. Returns "" with nil
	// error when the column has not been populated yet (rollout window
	// pre-backfill) — callers treat that as "no country pack applies" so
	// L1 resolution falls through cleanly. Added by the customizations
	// framework Phase 1 (column) + Phase 2 (resolver wiring).
	GetCountry(ctx context.Context, tenantID domain.ID) (string, error)

	// GetPrimaryLanguage resolves the tenant's primary language (Localization →
	// Settings → ""), the single read path replacing direct struct reads
	// (config reorg axis A1).
	GetPrimaryLanguage(ctx context.Context, tenantID domain.ID) (string, error)

	// GetTenantCurrency resolves the tenant's currency (Settings → Localization →
	// "XOF"). Config reorg axis A1.
	GetTenantCurrency(ctx context.Context, tenantID domain.ID) (string, error)

	// GetRegulatoryProfile resolves the tenant's regulatory-profile region key
	// (or "" when unset). Config reorg axis A1.
	GetRegulatoryProfile(ctx context.Context, tenantID domain.ID) (string, error)

	// GetRenterPaymentPolicy resolves the effective renter pay-toward-account
	// policy (both default ON). Config reorg axis A1.
	GetRenterPaymentPolicy(ctx context.Context, tenantID domain.ID) (allowPartial, allowOverpay bool, err error)

	// GetLeaseDefaults returns the tenant-level LeaseDefaults sub-object from
	// tenant.organizations.settings. Returns a zero-value LeaseDefaults (empty
	// PaymentProfile + empty FeeCatalog) when the tenant has no explicit override,
	// so callers can safely use the platform defaults as fallback.
	GetLeaseDefaults(ctx context.Context, tenantID domain.ID) (LeaseDefaults, error)

	// UpdateLeaseDefaults persists the tenant-level LeaseDefaults sub-object into
	// tenant.organizations.settings (JSONB). Mirrors UpdateOwnerStatementAttributionMode:
	// load tenant → mutate Settings.LeaseDefaults → Update("settings", tenant.Settings).
	// Wired by PATCH /api/v1/tenants/current/lease-defaults (Wave 1E).
	UpdateLeaseDefaults(ctx context.Context, tenantID domain.ID, defaults LeaseDefaults) error
}

// OnboardingRepository defines the interface for tenant onboarding workflow
type OnboardingRepository interface {
	// Onboarding state management
	UpdateOnboardingState(ctx context.Context, tenantID domain.ID, state OnboardingState) error
	FindTenantsInOnboarding(ctx context.Context) ([]*Tenant, error)
	FindStuckOnboarding(ctx context.Context, hoursStuck int) ([]*Tenant, error)
	
	// Onboarding analytics
	GetOnboardingMetrics(ctx context.Context) (*OnboardingMetrics, error)
	GetAverageOnboardingTime(ctx context.Context) (float64, error)
}

// SubscriptionRepository defines the interface for tenant subscription management
type SubscriptionRepository interface {
	// Subscription operations
	UpdateSubscription(ctx context.Context, tenantID domain.ID, subscription Subscription) error
	FindByPlanID(ctx context.Context, planID string) ([]*Tenant, error)
	FindExpiringSubscriptions(ctx context.Context, days int) ([]*Tenant, error)
	
	// Billing operations
	UpdateBillingInfo(ctx context.Context, tenantID domain.ID, billingInfo BillingInfo) error
	FindTenantsForBilling(ctx context.Context) ([]*Tenant, error)
}

// OnboardingMetrics represents onboarding analytics
type OnboardingMetrics struct {
	TotalStarted          int64                      `json:"total_started"`
	TotalCompleted        int64                      `json:"total_completed"`
	CompletionRate        float64                    `json:"completion_rate"`
	AverageCompletionTime float64                    `json:"average_completion_time_hours"`
	StageDistribution     map[OnboardingStage]int64  `json:"stage_distribution"`
	StuckTenants          int64                      `json:"stuck_tenants"`
}