package services

import (
	"context"
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeCommissionRuleReader returns the rules of the requested kind (mimicking the
// repo's kind filter); the resolver is responsible for the effective-window and
// scope-chain filtering + precedence, which is what we exercise here.
type fakeCommissionRuleReader struct{ rules []*domain.CommissionRule }

func (f fakeCommissionRuleReader) InEffectRules(_ context.Context, _ sharedDomain.ID, _ domain.CommissionScopeChain, kind domain.CommissionKind, _ time.Time) ([]*domain.CommissionRule, error) {
	var out []*domain.CommissionRule
	for _, r := range f.rules {
		if r.Kind == kind {
			out = append(out, r)
		}
	}
	return out, nil
}

func pid(id sharedDomain.ID) *sharedDomain.ID { return &id }

func rule(scope domain.CommissionScope, scopeID *sharedDomain.ID, rateBP int) *domain.CommissionRule {
	return &domain.CommissionRule{
		Scope: scope, ScopeID: scopeID, Kind: domain.CommissionKindManagement,
		CalcType: domain.CommissionCalcPercentage, RateBP: rateBP,
	}
}

func TestCommissionResolver_Precedence(t *testing.T) {
	tenant := sharedDomain.NewID()
	leaseID, unitID, propID, engID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	chain := domain.CommissionScopeChain{LeaseID: pid(leaseID), UnitID: pid(unitID), PropertyID: pid(propID), EngagementID: pid(engID)}
	otherLease := sharedDomain.NewID()
	asOf := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	resolve := func(rules ...*domain.CommissionRule) *domain.CommissionRule {
		r := NewCommissionResolver(fakeCommissionRuleReader{rules: rules})
		got, err := r.Resolve(context.Background(), tenant, chain, domain.CommissionKindManagement, asOf)
		if err != nil {
			t.Fatalf("Resolve error: %v", err)
		}
		return got
	}

	// Lease wins over unit, engagement, tenant.
	best := resolve(
		rule(domain.CommissionScopeTenant, nil, 1000),
		rule(domain.CommissionScopeEngagement, pid(engID), 800),
		rule(domain.CommissionScopeUnit, pid(unitID), 500),
		rule(domain.CommissionScopeLease, pid(leaseID), 600),
	)
	if best == nil || best.Scope != domain.CommissionScopeLease || best.RateBP != 600 {
		t.Fatalf("expected lease rule (600bp), got %+v", best)
	}

	// Unit wins when no lease rule.
	best = resolve(
		rule(domain.CommissionScopeTenant, nil, 1000),
		rule(domain.CommissionScopeEngagement, pid(engID), 800),
		rule(domain.CommissionScopeUnit, pid(unitID), 500),
	)
	if best == nil || best.Scope != domain.CommissionScopeUnit {
		t.Fatalf("expected unit rule, got %+v", best)
	}

	// Falls through to tenant when nothing more specific matches the chain.
	best = resolve(
		rule(domain.CommissionScopeTenant, nil, 1000),
		rule(domain.CommissionScopeLease, pid(otherLease), 600), // different lease → ignored
	)
	if best == nil || best.Scope != domain.CommissionScopeTenant {
		t.Fatalf("expected tenant fallback, got %+v", best)
	}

	// No rule resolves → nil (caller treats as unresolved / 0).
	if best = resolve(rule(domain.CommissionScopeLease, pid(otherLease), 600)); best != nil {
		t.Fatalf("expected nil (no match), got %+v", best)
	}
}

func TestCommissionResolver_EffectiveWindow(t *testing.T) {
	tenant := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	chain := domain.CommissionScopeChain{LeaseID: pid(leaseID)}
	asOf := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	toPast := time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC) // window ends before asOf

	expired := rule(domain.CommissionScopeLease, pid(leaseID), 500)
	expired.EffectiveFrom, expired.EffectiveTo = &from, &toPast
	tenantRule := rule(domain.CommissionScopeTenant, nil, 1000)

	r := NewCommissionResolver(fakeCommissionRuleReader{rules: []*domain.CommissionRule{expired, tenantRule}})
	got, err := r.Resolve(context.Background(), tenant, chain, domain.CommissionKindManagement, asOf)
	if err != nil {
		t.Fatalf("Resolve error: %v", err)
	}
	// The lease rule is out of its effective window at asOf → tenant wins.
	if got == nil || got.Scope != domain.CommissionScopeTenant {
		t.Fatalf("expected tenant rule (expired lease override ignored), got %+v", got)
	}
}

// Two in-effect rules of the same scope (a rate change whose earlier rule wasn't
// closed): the later start wins, whatever order the reader returns them in.
func TestCommissionResolver_SameScopeLaterStartWins(t *testing.T) {
	jan := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	dec := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	old := &domain.CommissionRule{Scope: domain.CommissionScopeTenant, Kind: domain.CommissionKindManagement, CalcType: domain.CommissionCalcPercentage, RateBP: 1000, EffectiveFrom: &jan}
	open := &domain.CommissionRule{Scope: domain.CommissionScopeTenant, Kind: domain.CommissionKindManagement, CalcType: domain.CommissionCalcPercentage, RateBP: 500}
	newer := &domain.CommissionRule{Scope: domain.CommissionScopeTenant, Kind: domain.CommissionKindManagement, CalcType: domain.CommissionCalcPercentage, RateBP: 800, EffectiveFrom: &dec}

	for _, order := range [][]*domain.CommissionRule{{old, open, newer}, {newer, old, open}, {open, newer, old}} {
		r := NewCommissionResolver(staticReader(order))
		got, err := r.Resolve(context.Background(), sharedDomain.NewID(), domain.CommissionScopeChain{}, domain.CommissionKindManagement, dec.AddDate(0, 1, 0))
		if err != nil || got == nil || got.RateBP != 800 {
			t.Fatalf("order %v: got %+v, %v; want the 800bp rule", order, got, err)
		}
	}
}

type staticReader []*domain.CommissionRule

func (s staticReader) InEffectRules(context.Context, sharedDomain.ID, domain.CommissionScopeChain, domain.CommissionKind, time.Time) ([]*domain.CommissionRule, error) {
	return s, nil
}
