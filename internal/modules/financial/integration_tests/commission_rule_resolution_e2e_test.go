//go:build integration

package integration_tests

// G3 — the all-branches end-to-end for commission resolution
// (commission-resolution.md §14). The resolver precedence is unit-tested with
// fakes; this proves the FULL stack against real Postgres: authored
// commission_rules rows → the pgx repo's chain-aware SQL (scope='tenant' OR
// scope_id = ANY(...)) + the effective-window filter → CommissionResolver
// precedence, across every branch:
//   - lease > unit > property > engagement > tenant (most specific wins);
//   - an off-chain rule never matches;
//   - a fixed rule is prorated against the rent;
//   - an out-of-window rule is excluded by the SQL (a fallback rule wins).

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

func commissionAsOf() time.Time { return time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) }

// TestCommissionRuleRepository_CRUD exercises the authoring CRUD against real
// Postgres (RLS + the check constraints): create → get → list(filter) → update →
// delete, plus NotFound on a missing id.
func TestCommissionRuleRepository_CRUD(t *testing.T) {
	ctx := context.Background()
	repo := financialRepos.NewCommissionRuleRepository(sharedPilotPool)
	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	unitID := sharedDomain.NewID()

	rule := &financialDomain.CommissionRule{
		TenantID: tenantID, Scope: financialDomain.CommissionScopeUnit, ScopeID: &unitID,
		Kind: financialDomain.CommissionKindManagement, CalcType: financialDomain.CommissionCalcPercentage,
		RateBP: 1500, Basis: financialDomain.CommissionBasisMonthlyRent, Trigger: "per_period",
		Notes: "building unit A override",
	}
	require.NoError(t, repo.Create(ctx, rule))
	require.False(t, rule.ID.IsEmpty(), "Create sets the id")

	got, err := repo.GetByID(ctx, rule.ID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, 1500, got.RateBP)
	assert.Equal(t, financialDomain.CommissionScopeUnit, got.Scope)
	assert.Equal(t, "building unit A override", got.Notes)

	unitScope := financialDomain.CommissionScopeUnit
	list, err := repo.List(ctx, tenantID, financialDomain.CommissionRuleFilter{Scope: &unitScope})
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, rule.ID, list[0].ID)

	// Update the rate; version bumps.
	got.RateBP = 1800
	require.NoError(t, repo.Update(ctx, got))
	reread, err := repo.GetByID(ctx, rule.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, 1800, reread.RateBP)
	assert.Equal(t, got.Version+1, reread.Version, "version bumped on update")

	// Delete; then GetByID is nil and a second delete is NotFound.
	require.NoError(t, repo.Delete(ctx, rule.ID, tenantID))
	gone, err := repo.GetByID(ctx, rule.ID, tenantID)
	require.NoError(t, err)
	assert.Nil(t, gone)
	var nf *sharedDomain.NotFoundError
	assert.ErrorAs(t, repo.Delete(ctx, rule.ID, tenantID), &nf)
	assert.ErrorAs(t, repo.Update(ctx, got), &nf)
}

// seedCommissionRule inserts one authored rule through the real pgx repo (RLS +
// chain-aware SQL). A nil scopeID means tenant scope; percentage rules carry
// rateBP, fixed rules carry amount.
func seedCommissionRule(
	t *testing.T, repo *financialRepos.CommissionRuleRepository, tenantID sharedDomain.ID,
	scope financialDomain.CommissionScope, scopeID *sharedDomain.ID,
	calc financialDomain.CommissionCalcType, rateBP int, amount *sharedDomain.Money,
	from, to *time.Time,
) {
	t.Helper()
	rule := &financialDomain.CommissionRule{
		TenantID:      tenantID,
		Scope:         scope,
		ScopeID:       scopeID,
		Kind:          financialDomain.CommissionKindManagement,
		CalcType:      calc,
		RateBP:        rateBP,
		Amount:        amount,
		Basis:         financialDomain.CommissionBasisMonthlyRent,
		Trigger:       "per_period",
		EffectiveFrom: from,
		EffectiveTo:   to,
	}
	require.NoError(t, repo.Create(context.Background(), rule))
}

func pctRule(t *testing.T, repo *financialRepos.CommissionRuleRepository, tenantID sharedDomain.ID, scope financialDomain.CommissionScope, scopeID *sharedDomain.ID, rateBP int) {
	seedCommissionRule(t, repo, tenantID, scope, scopeID, financialDomain.CommissionCalcPercentage, rateBP, nil, nil, nil)
}

func TestCommissionRuleResolution_AllBranches_E2E(t *testing.T) {
	repo := financialRepos.NewCommissionRuleRepository(sharedPilotPool)
	resolver := financialSvc.NewCommissionResolver(repo)
	asOf := commissionAsOf()

	// resolveFor seeds a fresh tenant + chain and returns a resolve function bound
	// to them, so each sub-test is isolated (tenant-scope rules don't leak).
	newCase := func(t *testing.T) (tenantID sharedDomain.ID, chain financialDomain.CommissionScopeChain, resolve func() *financialDomain.CommissionRule) {
		tenantID = sharedDomain.NewID()
		ensureTenantOrg(t, tenantID)
		lease, unit, prop, eng := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
		chain = financialDomain.CommissionScopeChain{LeaseID: &lease, UnitID: &unit, PropertyID: &prop, EngagementID: &eng}
		resolve = func() *financialDomain.CommissionRule {
			best, err := resolver.Resolve(context.Background(), tenantID, chain, financialDomain.CommissionKindManagement, asOf)
			require.NoError(t, err)
			return best
		}
		return tenantID, chain, resolve
	}

	t.Run("lease beats every other scope", func(t *testing.T) {
		tenantID, chain, resolve := newCase(t)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeTenant, nil, 1000)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeEngagement, chain.EngagementID, 900)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeProperty, chain.PropertyID, 800)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeUnit, chain.UnitID, 700)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeLease, chain.LeaseID, 600)
		best := resolve()
		require.NotNil(t, best)
		assert.Equal(t, financialDomain.CommissionScopeLease, best.Scope)
		assert.Equal(t, 600, best.RateBP)
	})

	t.Run("unit beats property/engagement/tenant when no lease rule", func(t *testing.T) {
		tenantID, chain, resolve := newCase(t)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeTenant, nil, 1000)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeEngagement, chain.EngagementID, 900)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeProperty, chain.PropertyID, 800)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeUnit, chain.UnitID, 700)
		best := resolve()
		require.NotNil(t, best)
		assert.Equal(t, financialDomain.CommissionScopeUnit, best.Scope)
		assert.Equal(t, 700, best.RateBP)
	})

	t.Run("property beats engagement/tenant", func(t *testing.T) {
		tenantID, chain, resolve := newCase(t)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeTenant, nil, 1000)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeEngagement, chain.EngagementID, 900)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeProperty, chain.PropertyID, 800)
		best := resolve()
		require.NotNil(t, best)
		assert.Equal(t, financialDomain.CommissionScopeProperty, best.Scope)
	})

	t.Run("engagement beats tenant", func(t *testing.T) {
		tenantID, chain, resolve := newCase(t)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeTenant, nil, 1000)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeEngagement, chain.EngagementID, 900)
		best := resolve()
		require.NotNil(t, best)
		assert.Equal(t, financialDomain.CommissionScopeEngagement, best.Scope)
	})

	t.Run("tenant is the fallback", func(t *testing.T) {
		tenantID, _, resolve := newCase(t)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeTenant, nil, 1000)
		best := resolve()
		require.NotNil(t, best)
		assert.Equal(t, financialDomain.CommissionScopeTenant, best.Scope)
	})

	t.Run("off-chain rule never matches", func(t *testing.T) {
		tenantID, _, resolve := newCase(t)
		otherLease := sharedDomain.NewID()
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeLease, &otherLease, 600)
		assert.Nil(t, resolve(), "a lease rule for a different lease must not resolve")
	})

	t.Run("fixed rule computes prorate-capped", func(t *testing.T) {
		tenantID, chain, resolve := newCase(t)
		amt := sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF")
		seedCommissionRule(t, repo, tenantID, financialDomain.CommissionScopeLease, chain.LeaseID,
			financialDomain.CommissionCalcFixed, 0, &amt, nil, nil)
		best := resolve()
		require.NotNil(t, best)
		assert.Equal(t, financialDomain.CommissionCalcFixed, best.CalcType)
		require.NotNil(t, best.Amount)
		assert.Equal(t, int64(50_000), best.Amount.Amount)
		// prorate-capped: full recovery → full fixed; half recovery → half.
		assert.Equal(t, int64(50_000), best.Compute(300_000, 300_000))
		assert.Equal(t, int64(25_000), best.Compute(150_000, 300_000))
	})

	t.Run("out-of-window rule excluded; fallback wins", func(t *testing.T) {
		tenantID, chain, resolve := newCase(t)
		from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		toPast := time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC) // ends before asOf (2026-06-01)
		// An expired lease override + an open-ended tenant rule → tenant wins.
		seedCommissionRule(t, repo, tenantID, financialDomain.CommissionScopeLease, chain.LeaseID,
			financialDomain.CommissionCalcPercentage, 600, nil, &from, &toPast)
		pctRule(t, repo, tenantID, financialDomain.CommissionScopeTenant, nil, 1000)
		best := resolve()
		require.NotNil(t, best)
		assert.Equal(t, financialDomain.CommissionScopeTenant, best.Scope, "expired lease override is excluded by the effective-window SQL")
		assert.Equal(t, 1000, best.RateBP)
	})
}
