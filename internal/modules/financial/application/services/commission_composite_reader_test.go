package services

import (
	"context"
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeLegacyReader returns a fixed legacy rule (or nil) regardless of input.
type fakeLegacyReader struct {
	rule   *domain.CommissionRule
	called bool
}

func (f *fakeLegacyReader) LegacyRule(_ context.Context, _ sharedDomain.ID, _ domain.CommissionScopeChain, _ domain.CommissionKind, _ time.Time) (*domain.CommissionRule, error) {
	f.called = true
	return f.rule, nil
}

// TestCompositeReader_LegacyWithheldWhenAuthoredApplies pins the behaviour-
// preservation contract: an authored rule on the chain withholds the legacy
// fallback entirely (never mixed), and when no authored rule applies the legacy
// rule is appended so the resolver reproduces today's legacy resolution.
func TestCompositeReader_LegacyWithheldWhenAuthoredApplies(t *testing.T) {
	tenant := sharedDomain.NewID()
	engID := sharedDomain.NewID()
	chain := domain.CommissionScopeChain{EngagementID: pid(engID)}
	asOf := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	authoredEng := rule(domain.CommissionScopeEngagement, pid(engID), 500)
	legacyEng := rule(domain.CommissionScopeEngagement, pid(engID), 900)

	t.Run("authored on chain -> legacy withheld", func(t *testing.T) {
		legacy := &fakeLegacyReader{rule: legacyEng}
		c := NewCompositeCommissionRuleReader(fakeCommissionRuleReader{rules: []*domain.CommissionRule{authoredEng}}, legacy)
		got, err := c.InEffectRules(context.Background(), tenant, chain, domain.CommissionKindManagement, asOf)
		if err != nil {
			t.Fatalf("InEffectRules error: %v", err)
		}
		if len(got) != 1 || got[0].RateBP != 500 {
			t.Fatalf("expected only the authored rule (500bp), got %+v", got)
		}
		if legacy.called {
			t.Fatalf("legacy reader must not be consulted when an authored rule applies")
		}
	})

	t.Run("no authored match -> legacy appended", func(t *testing.T) {
		legacy := &fakeLegacyReader{rule: legacyEng}
		// authored set carries only an off-chain rule, so nothing applies.
		offChain := rule(domain.CommissionScopeEngagement, pid(sharedDomain.NewID()), 500)
		c := NewCompositeCommissionRuleReader(fakeCommissionRuleReader{rules: []*domain.CommissionRule{offChain}}, legacy)
		got, err := c.InEffectRules(context.Background(), tenant, chain, domain.CommissionKindManagement, asOf)
		if err != nil {
			t.Fatalf("InEffectRules error: %v", err)
		}
		if !legacy.called {
			t.Fatalf("legacy reader must be consulted when no authored rule applies")
		}
		if len(got) != 2 {
			t.Fatalf("expected off-chain authored + appended legacy rule, got %+v", got)
		}
		// The resolver would pick the on-chain legacy rule (900bp) over the off-chain authored one.
		r := NewCommissionResolver(c)
		best, err := r.Resolve(context.Background(), tenant, chain, domain.CommissionKindManagement, asOf)
		if err != nil || best == nil || best.RateBP != 900 {
			t.Fatalf("expected legacy engagement rule (900bp) to resolve, got %+v (err %v)", best, err)
		}
	})

	t.Run("nil legacy rule -> authored-only set", func(t *testing.T) {
		legacy := &fakeLegacyReader{rule: nil}
		c := NewCompositeCommissionRuleReader(fakeCommissionRuleReader{rules: nil}, legacy)
		got, err := c.InEffectRules(context.Background(), tenant, chain, domain.CommissionKindManagement, asOf)
		if err != nil {
			t.Fatalf("InEffectRules error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("expected empty set when nothing authored and legacy is nil, got %+v", got)
		}
	})
}
