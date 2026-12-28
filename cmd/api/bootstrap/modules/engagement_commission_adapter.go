package modules

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	engagementDomain "maagi/internal/modules/engagement/domain"
	engagementRepos "maagi/internal/modules/engagement/infrastructure/repositories"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	ownerAggregator "maagi/internal/modules/owner/application/services/aggregator"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// rentalEngagementReaderAdapter bridges the financial services' consumer-owned
// ActiveRentalEngagementReader port (used by the shared rent-commission
// resolution) to the engagement repo, so financial services stays free of an
// engagement-domain import. Returns the active rental engagement's id + commission
// rate for a property; set=false when there is none.
type rentalEngagementReaderAdapter struct {
	repo engagementDomain.EngagementRepository
	pool *pgxpool.Pool // for LeaseScope; nil = unit rules skipped
}

// LeaseScope returns the lease's unit and the engagement it was signed under, so
// unit-scope commission rules apply and a lease under a closed engagement still
// matches that engagement's rule.
func (a rentalEngagementReaderAdapter) LeaseScope(ctx context.Context, leaseID, tenantID sharedDomain.ID) (*sharedDomain.ID, *sharedDomain.ID, error) {
	if a.pool == nil {
		return nil, nil, nil
	}
	var unitID, engagementID *string
	err := database.InTenantTx(ctx, a.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx,
				`SELECT unit_id::text, engagement_id::text FROM rental.leases WHERE id = $1`, leaseID.String(),
			).Scan(&unitID, &engagementID)
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	return parseOptionalID(unitID), parseOptionalID(engagementID), nil
}

func parseOptionalID(s *string) *sharedDomain.ID {
	if s == nil || *s == "" {
		return nil
	}
	id, err := sharedDomain.ParseID(*s)
	if err != nil {
		return nil
	}
	return &id
}

func (a rentalEngagementReaderAdapter) ActiveRentalEngagement(ctx context.Context, propertyID, tenantID sharedDomain.ID) (*sharedDomain.ID, *float64, bool, error) {
	eng, err := a.repo.FindActiveByPropertyAndType(ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID)
	if err != nil {
		return nil, nil, false, err
	}
	if eng == nil {
		return nil, nil, false, nil
	}
	var id *sharedDomain.ID
	if gid := eng.GetID(); !gid.IsEmpty() {
		id = &gid
	}
	return id, eng.CommissionRate, true, nil
}

var (
	_ financialServices.ActiveRentalEngagementReader = rentalEngagementReaderAdapter{}
	_ financialServices.LeaseScopeReader             = rentalEngagementReaderAdapter{}
)

// engagementCommissionReaderAdapter bridges the owner-statement aggregator's
// EngagementCommissionReader port to the engagement repo, so the owner payout
// applies the APPROVED per-engagement commission (type + value) instead of the
// owner's default. When a property has no active rental engagement, or the
// engagement carries no usable commission (e.g. a legacy import that recorded
// commission on the owner), `set` is false and the aggregator falls back to the
// owner default. Keeps the owner module free of an engagement import.
type engagementCommissionReaderAdapter struct {
	repo *engagementRepos.EngagementRepository
}

// ActiveRentalCommission returns the property's active rental-engagement
// commission. value is the rate (percent) or the per-period amount (fixed).
func (a engagementCommissionReaderAdapter) ActiveRentalCommission(ctx context.Context, propertyID, tenantID sharedDomain.ID) (commType string, value float64, set bool, err error) {
	eng, err := a.repo.FindActiveByPropertyAndType(ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID)
	if err != nil {
		return "", 0, false, err
	}
	if eng == nil {
		return "", 0, false, nil // no active rental engagement → owner default
	}
	if eng.CommissionType == "fixed" && eng.CommissionAmount != nil {
		return "fixed", *eng.CommissionAmount, true, nil
	}
	if eng.CommissionRate != nil {
		return "percent", *eng.CommissionRate, true, nil
	}
	// Engagement exists but no commission set (legacy) → owner default.
	return "", 0, false, nil
}

var _ ownerAggregator.EngagementCommissionReader = engagementCommissionReaderAdapter{}

// leaseMonthlyRentAdapter reads a lease's monthly rent for the commission
// resolver: fixed and tiered commissions are computed on the rent, not on the
// payment.
type leaseMonthlyRentAdapter struct {
	pool *pgxpool.Pool
}

func (a leaseMonthlyRentAdapter) MonthlyRent(ctx context.Context, leaseID, tenantID sharedDomain.ID) (int64, bool, error) {
	if a.pool == nil {
		return 0, false, nil
	}
	var rent *int64
	err := database.InTenantTx(ctx, a.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx,
				`SELECT round((monthly_rent->>'amount')::numeric)::bigint FROM rental.leases WHERE id = $1`, leaseID.String(),
			).Scan(&rent)
		})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && rent == nil) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return *rent, true, nil
}

var _ financialServices.LeaseRentReader = leaseMonthlyRentAdapter{}

// leaseCommissionResolverAdapter lets the owner statement compute a lease's
// commission with the shared commission rules (percentage, fixed or tiered, incl.
// per-unit and per-lease overrides), the same resolution the live poster uses.
// It is used only when no commission leg was posted for the period.
type leaseCommissionResolverAdapter struct {
	resolver    *financialServices.CommissionResolver
	engagements rentalEngagementReaderAdapter
}

func (a leaseCommissionResolverAdapter) LeaseCommission(ctx context.Context, tenantID, propertyID, leaseID sharedDomain.ID, commissionableRecovered int64, asOf time.Time) (int64, bool) {
	if a.resolver == nil {
		return 0, false
	}
	chain := financialDomain.CommissionScopeChain{LeaseID: &leaseID, PropertyID: &propertyID}
	if id, _, set, err := a.engagements.ActiveRentalEngagement(ctx, propertyID, tenantID); err == nil && set {
		chain.EngagementID = id
	}
	if unitID, engagementID, err := a.engagements.LeaseScope(ctx, leaseID, tenantID); err == nil {
		chain.UnitID = unitID
		if engagementID != nil {
			chain.EngagementID = engagementID
		}
	}
	rule, err := a.resolver.Resolve(ctx, tenantID, chain, financialDomain.CommissionKindManagement, asOf)
	if err != nil || rule == nil {
		return 0, false
	}
	return a.resolver.Commission(ctx, tenantID, rule, &leaseID, commissionableRecovered), true
}

var _ ownerAggregator.LeaseCommissionResolver = leaseCommissionResolverAdapter{}

// newLeaseCommissionResolverAdapter builds the adapter from the pool; nil when
// there is no pool, in which case the aggregator keeps its engagement/owner default.
func newLeaseCommissionResolverAdapter(pool *pgxpool.Pool) ownerAggregator.LeaseCommissionResolver {
	if pool == nil {
		return nil
	}
	return leaseCommissionResolverAdapter{
		resolver: financialServices.NewCommissionResolver(financialRepos.NewCommissionRuleRepository(pool)).
			WithLeaseRent(leaseMonthlyRentAdapter{pool: pool}),
		engagements: rentalEngagementReaderAdapter{repo: engagementRepos.NewEngagementRepository(pool), pool: pool},
	}
}
