package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeRuleStore is an in-memory CommissionRuleStore for the service tests.
type fakeRuleStore struct {
	rules map[string]*domain.CommissionRule
}

func newFakeRuleStore() *fakeRuleStore {
	return &fakeRuleStore{rules: map[string]*domain.CommissionRule{}}
}

func (f *fakeRuleStore) Create(_ context.Context, rule *domain.CommissionRule) error {
	if rule.ID.IsEmpty() {
		rule.ID = sharedDomain.NewID()
	}
	rule.CreatedAt, rule.UpdatedAt = time.Now().UTC(), time.Now().UTC()
	cp := *rule
	f.rules[rule.ID.String()] = &cp
	return nil
}

func (f *fakeRuleStore) GetByID(_ context.Context, id, _ sharedDomain.ID) (*domain.CommissionRule, error) {
	if r, ok := f.rules[id.String()]; ok {
		cp := *r
		return &cp, nil
	}
	return nil, nil
}

func (f *fakeRuleStore) List(_ context.Context, _ sharedDomain.ID, filter domain.CommissionRuleFilter) ([]*domain.CommissionRule, error) {
	var out []*domain.CommissionRule
	for _, r := range f.rules {
		if filter.Scope != nil && r.Scope != *filter.Scope {
			continue
		}
		if filter.ScopeID != nil && (r.ScopeID == nil || *r.ScopeID != *filter.ScopeID) {
			continue
		}
		if filter.Kind != nil && r.Kind != *filter.Kind {
			continue
		}
		cp := *r
		out = append(out, &cp)
	}
	return out, nil
}

func (f *fakeRuleStore) Update(_ context.Context, rule *domain.CommissionRule) error {
	if _, ok := f.rules[rule.ID.String()]; !ok {
		return sharedDomain.NewNotFoundError("CommissionRule", rule.ID.String())
	}
	rule.Version++
	cp := *rule
	f.rules[rule.ID.String()] = &cp
	return nil
}

func (f *fakeRuleStore) Delete(_ context.Context, id, _ sharedDomain.ID) error {
	if _, ok := f.rules[id.String()]; !ok {
		return sharedDomain.NewNotFoundError("CommissionRule", id.String())
	}
	delete(f.rules, id.String())
	return nil
}

func TestCommissionRuleService_Create(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	unitID := sharedDomain.NewID()
	svc := NewCommissionRuleService(newFakeRuleStore(), nil)

	t.Run("valid percentage unit override defaults + persists", func(t *testing.T) {
		got, err := svc.Create(ctx, tenantID, &domain.CommissionRule{
			Scope: domain.CommissionScopeUnit, ScopeID: &unitID,
			CalcType: domain.CommissionCalcPercentage, RateBP: 1500,
		})
		require.NoError(t, err)
		assert.False(t, got.ID.IsEmpty(), "id generated")
		assert.Equal(t, tenantID, got.TenantID)
		assert.Equal(t, domain.CommissionKindManagement, got.Kind, "kind defaulted")
		assert.Equal(t, domain.CommissionBasisMonthlyRent, got.Basis, "basis defaulted")
		assert.Equal(t, "per_period", got.Trigger, "trigger defaulted")
	})

	t.Run("percentage with a negative rate is rejected", func(t *testing.T) {
		_, err := svc.Create(ctx, tenantID, &domain.CommissionRule{
			Scope: domain.CommissionScopeLease, ScopeID: ptr(sharedDomain.NewID()),
			CalcType: domain.CommissionCalcPercentage, RateBP: -100,
		})
		var ve *sharedDomain.ValidationError
		require.ErrorAs(t, err, &ve)
		assert.Equal(t, "COMMISSION_RULE_RATE_REQUIRED", ve.Field)
	})

	t.Run("non-tenant scope requires a scope id", func(t *testing.T) {
		_, err := svc.Create(ctx, tenantID, &domain.CommissionRule{
			Scope: domain.CommissionScopeLease, CalcType: domain.CommissionCalcPercentage, RateBP: 1000,
		})
		var ve *sharedDomain.ValidationError
		require.ErrorAs(t, err, &ve)
		assert.Equal(t, "COMMISSION_RULE_SCOPE_ID_REQUIRED", ve.Field)
	})

	t.Run("fixed rule needs a positive amount", func(t *testing.T) {
		_, err := svc.Create(ctx, tenantID, &domain.CommissionRule{
			Scope: domain.CommissionScopeTenant, CalcType: domain.CommissionCalcFixed,
		})
		var ve *sharedDomain.ValidationError
		require.ErrorAs(t, err, &ve)
		assert.Equal(t, "COMMISSION_RULE_AMOUNT_REQUIRED", ve.Field)
	})
}

func TestCommissionRuleService_UpdateExpireDelete(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	store := newFakeRuleStore()
	svc := NewCommissionRuleService(store, nil)

	created, err := svc.Create(ctx, tenantID, &domain.CommissionRule{
		Scope: domain.CommissionScopeLease, ScopeID: &leaseID,
		CalcType: domain.CommissionCalcPercentage, RateBP: 1000,
	})
	require.NoError(t, err)

	t.Run("update changes the rate (scope/kind immutable)", func(t *testing.T) {
		updated, err := svc.Update(ctx, created.ID, tenantID, &domain.CommissionRule{
			CalcType: domain.CommissionCalcPercentage, RateBP: 1200,
			Basis: domain.CommissionBasisMonthlyRent, Trigger: "per_period",
		})
		require.NoError(t, err)
		assert.Equal(t, 1200, updated.RateBP)
		assert.Equal(t, domain.CommissionScopeLease, updated.Scope, "scope preserved")
	})

	t.Run("expire sets effective_to", func(t *testing.T) {
		when := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
		expired, err := svc.Expire(ctx, created.ID, tenantID, when)
		require.NoError(t, err)
		require.NotNil(t, expired.EffectiveTo)
		assert.Equal(t, when, *expired.EffectiveTo)
	})

	t.Run("delete then get → not found", func(t *testing.T) {
		require.NoError(t, svc.Delete(ctx, created.ID, tenantID))
		_, err := svc.Get(ctx, created.ID, tenantID)
		var nf *sharedDomain.NotFoundError
		assert.ErrorAs(t, err, &nf)
	})
}

func ptr[T any](v T) *T { return &v }

// A rate change adds a rule from its date and closes the earlier one just
// before it, so earlier periods keep the old rate; setting the same start again
// updates instead of duplicating.
func TestCommissionRuleService_RateChangeOverTime(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	store := newFakeRuleStore()
	svc := NewCommissionRuleService(store, NewCommissionResolver(storeReader{store}))

	jan := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	dec := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	first, err := svc.Create(ctx, tenantID, &domain.CommissionRule{
		Scope: domain.CommissionScopeTenant, CalcType: domain.CommissionCalcPercentage, RateBP: 1000, EffectiveFrom: &jan,
	})
	require.NoError(t, err)

	second, err := svc.Create(ctx, tenantID, &domain.CommissionRule{
		Scope: domain.CommissionScopeTenant, CalcType: domain.CommissionCalcPercentage, RateBP: 800, EffectiveFrom: &dec,
	})
	require.NoError(t, err)
	require.Len(t, store.rules, 2)

	old, _ := store.GetByID(ctx, first.ID, tenantID)
	require.NotNil(t, old.EffectiveTo, "earlier rule closed")
	assert.True(t, old.EffectiveTo.Before(dec), "closed before the new rate starts")

	chain := domain.CommissionScopeChain{}
	for _, tc := range []struct {
		at   time.Time
		want int
	}{
		{time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC), 1000},
		{dec, 800},
		{time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC), 800},
	} {
		got, err := svc.ResolveEffective(ctx, tenantID, chain, domain.CommissionKindManagement, tc.at)
		require.NoError(t, err)
		require.NotNil(t, got, "rule at %s", tc.at)
		assert.Equal(t, tc.want, got.RateBP, "rate at %s", tc.at)
	}

	// Same start again: updated in place, no third rule.
	again, err := svc.Create(ctx, tenantID, &domain.CommissionRule{
		Scope: domain.CommissionScopeTenant, CalcType: domain.CommissionCalcPercentage, RateBP: 900, EffectiveFrom: &dec,
	})
	require.NoError(t, err)
	assert.Equal(t, second.ID, again.ID)
	assert.Len(t, store.rules, 2)
	assert.Equal(t, 900, store.rules[second.ID.String()].RateBP)
}

// A lease rule created twice without a date (draft terms edited again) is
// updated, not duplicated.
func TestCommissionRuleService_SameTargetNoDateUpdates(t *testing.T) {
	ctx := context.Background()
	tenantID, leaseID := sharedDomain.NewID(), sharedDomain.NewID()
	store := newFakeRuleStore()
	svc := NewCommissionRuleService(store, nil)

	for _, bp := range []int{1000, 700} {
		_, err := svc.Create(ctx, tenantID, &domain.CommissionRule{
			Scope: domain.CommissionScopeLease, ScopeID: &leaseID, CalcType: domain.CommissionCalcPercentage, RateBP: bp,
		})
		require.NoError(t, err)
	}
	require.Len(t, store.rules, 1)
	for _, r := range store.rules {
		assert.Equal(t, 700, r.RateBP)
	}
}

// storeReader exposes the fake store as the resolver's reader.
type storeReader struct{ s *fakeRuleStore }

func (r storeReader) InEffectRules(ctx context.Context, tenantID sharedDomain.ID, _ domain.CommissionScopeChain, kind domain.CommissionKind, asOf time.Time) ([]*domain.CommissionRule, error) {
	all, err := r.s.List(ctx, tenantID, domain.CommissionRuleFilter{Kind: &kind})
	var out []*domain.CommissionRule
	for _, rule := range all {
		if rule.InEffect(asOf) {
			out = append(out, rule)
		}
	}
	return out, err
}
