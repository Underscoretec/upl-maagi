package modules

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	importProcessors "maagi/internal/modules/import/infrastructure/processors"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// engagementCommissionWriterAdapter bridges the legacy combo import's consumer-owned
// EngagementCommissionWriter port to financial.commission_rules, so a typed commission
// cell (percentage/fixed/tiered) becomes a lease-scope rule for its lease, and an
// engagement-scope rule when all the engagement's rows agree. The financial-module
// import lives here in the composition root, keeping the import processor decoupled.
//
// Writes go through CommissionRuleRepository over the pilot pool, so they enlist in the
// import's whole-job tenant tx (InTenantTx savepoint). Idempotent: skips when a
// management rule already exists for the target (a prior import or an operator edit),
// so a re-import never clobbers.
type engagementCommissionWriterAdapter struct {
	pool *pgxpool.Pool
}

func (a engagementCommissionWriterAdapter) EnsureEngagementCommission(
	ctx context.Context,
	engagementID, tenantID, userID sharedDomain.ID,
	input importProcessors.CommissionInput,
) error {
	created, err := a.ensureRule(ctx, financialDomain.CommissionScopeEngagement, engagementID, tenantID, userID, input)
	if err != nil || !created {
		return err
	}
	// Keep the engagement's own commission fields (shown on the engagement page) in
	// step with the rule that payments use.
	return a.stampEngagement(ctx, engagementID, tenantID, input)
}

func (a engagementCommissionWriterAdapter) EnsureLeaseCommission(
	ctx context.Context,
	leaseID, tenantID, userID sharedDomain.ID,
	input importProcessors.CommissionInput,
) error {
	_, err := a.ensureRule(ctx, financialDomain.CommissionScopeLease, leaseID, tenantID, userID, input)
	return err
}

// ensureRule creates a management rule for (scope, scopeID) unless one exists.
// Reports whether it created one.
func (a engagementCommissionWriterAdapter) ensureRule(
	ctx context.Context,
	scope financialDomain.CommissionScope,
	scopeID, tenantID, userID sharedDomain.ID,
	input importProcessors.CommissionInput,
) (bool, error) {
	if a.pool == nil {
		return false, nil
	}
	repo := financialRepos.NewCommissionRuleRepository(a.pool)
	kind := financialDomain.CommissionKindManagement
	if existing, err := repo.List(ctx, tenantID, financialDomain.CommissionRuleFilter{
		Scope: &scope, ScopeID: &scopeID, Kind: &kind, IncludeExpired: true,
	}); err == nil && len(existing) > 0 {
		return false, nil // already authored — don't clobber
	}

	id := scopeID
	rule := &financialDomain.CommissionRule{
		TenantID:  tenantID,
		Scope:     scope,
		ScopeID:   &id,
		Kind:      kind,
		CalcType:  financialDomain.CommissionCalcType(input.CalcType),
		RateBP:    input.RateBP,
		Basis:     financialDomain.CommissionBasisMonthlyRent,
		Trigger:   "per_period",
		CreatedBy: &userID,
	}
	if input.CalcType == string(financialDomain.CommissionCalcFixed) {
		m := sharedDomain.Money{Amount: input.AmountMinor, Currency: input.Currency}
		rule.Amount = &m
	}
	for _, t := range input.Tiers {
		rule.Tiers = append(rule.Tiers, financialDomain.CommissionTier{UpTo: t.UpTo, RateBP: t.RateBP})
	}
	if err := rule.Validate(); err != nil {
		return false, err
	}
	if err := repo.Create(ctx, rule); err != nil {
		return false, err
	}
	return true, nil
}

// stampEngagement mirrors the engagement rule onto engagement.commission_type /
// commission_rate / commission_amount. A tiered rule has no single value to show,
// so it leaves the fields as they are.
func (a engagementCommissionWriterAdapter) stampEngagement(
	ctx context.Context,
	engagementID, tenantID sharedDomain.ID,
	input importProcessors.CommissionInput,
) error {
	var (
		commissionType string
		rate, amount   *float64
	)
	switch input.CalcType {
	case string(financialDomain.CommissionCalcPercentage):
		commissionType = "percent"
		r := float64(input.RateBP) / 100.0
		rate = &r
	case string(financialDomain.CommissionCalcFixed):
		commissionType = "fixed"
		m := sharedDomain.Money{Amount: input.AmountMinor, Currency: input.Currency}.Float64()
		amount = &m
	default:
		return nil
	}
	return database.InTenantTx(ctx, a.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if _, err := tx.Exec(ctx,
				`UPDATE engagement.engagements
				    SET commission_type = $2, commission_rate = $3, commission_amount = $4, updated_at = now()
				  WHERE id = $1`,
				engagementID.String(), commissionType, rate, amount,
			); err != nil {
				return fmt.Errorf("stamp engagement %s commission: %w", engagementID, err)
			}
			return nil
		})
}

var _ importProcessors.EngagementCommissionWriter = engagementCommissionWriterAdapter{}
