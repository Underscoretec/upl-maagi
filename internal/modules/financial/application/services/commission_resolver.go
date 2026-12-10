package services

import (
	"context"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// CommissionRuleReader is the read port over the commission source. Returns the
// rules of a kind, in effect at asOf, whose scope is on the given chain (tenant
// scope always qualifies). The chain lets the reader target the query — and lets
// the strangler's composite reader synthesise just the relevant legacy rate
// rather than the whole tenant. The resolver still picks the most specific in
// memory, so a reader MAY over-return (the chain filter is an optimisation, not a
// correctness boundary).
type CommissionRuleReader interface {
	InEffectRules(ctx context.Context, tenantID sharedDomain.ID, chain domain.CommissionScopeChain, kind domain.CommissionKind, asOf time.Time) ([]*domain.CommissionRule, error)
}

// CommissionResolver is the single seam every commission consumer uses — the
// live payment-time poster, the import poster, and the owner statement — so the
// commission is resolved once and never diverges. See
// docs/proposals/agency/financial/commission-resolution.md.
type CommissionResolver struct {
	reader    CommissionRuleReader
	leaseRent LeaseRentReader // optional; nil = the recovered amount stands in for the rent
}

// LeaseRentReader returns a lease's monthly rent (minor units), the base fixed and
// tiered commissions are computed on. ok is false when the lease or its rent is
// unknown.
type LeaseRentReader interface {
	MonthlyRent(ctx context.Context, leaseID, tenantID sharedDomain.ID) (rentMinor int64, ok bool, err error)
}

// WithLeaseRent wires the monthly-rent lookup Commission uses.
func (r *CommissionResolver) WithLeaseRent(lr LeaseRentReader) *CommissionResolver {
	r.leaseRent = lr
	return r
}

// NewCommissionResolver constructs the resolver over a commission-rule reader.
func NewCommissionResolver(reader CommissionRuleReader) *CommissionResolver {
	return &CommissionResolver{reader: reader}
}

// Resolve returns the single most-specific commission rule that applies to the
// given scope chain for the kind at asOf, or nil when none resolves (the caller
// treats nil as "no commission" / 0 and should signal it). Precedence:
// lease > unit > property > engagement > tenant.
func (r *CommissionResolver) Resolve(
	ctx context.Context,
	tenantID sharedDomain.ID,
	chain domain.CommissionScopeChain,
	kind domain.CommissionKind,
	asOf time.Time,
) (*domain.CommissionRule, error) {
	rules, err := r.reader.InEffectRules(ctx, tenantID, chain, kind, asOf)
	if err != nil {
		return nil, err
	}
	var best *domain.CommissionRule
	for _, rule := range rules {
		if rule == nil || !rule.InEffect(asOf) || !chain.Matches(*rule) {
			continue
		}
		if best == nil || rule.Rank() > best.Rank() ||
			(rule.Rank() == best.Rank() && startsLater(rule, best)) {
			best = rule
		}
	}
	return best, nil
}

// startsLater reports whether a's effective_from is after b's (an open start is
// the earliest). Among in-effect rules of the same scope, the later start is the
// current rate: a rate change adds a rule from its date.
func startsLater(a, b *domain.CommissionRule) bool {
	if a.EffectiveFrom == nil {
		return false
	}
	return b.EffectiveFrom == nil || a.EffectiveFrom.After(*b.EffectiveFrom)
}

// Commission computes rule's commission on a recovered rent amount for a lease.
// Fixed and tiered rules need the lease's monthly rent as their base (a payment
// may be half a month or two months); it is looked up here. When the lease or
// its rent is unknown, the recovered amount stands in for one month's rent.
// Percentage rules don't use the rent.
func (r *CommissionResolver) Commission(ctx context.Context, tenantID sharedDomain.ID, rule *domain.CommissionRule, leaseID *sharedDomain.ID, recovered int64) int64 {
	if rule == nil {
		return 0
	}
	rentDue := recovered
	if rule.CalcType != domain.CommissionCalcPercentage && r.leaseRent != nil && leaseID != nil && !leaseID.IsEmpty() {
		if rent, ok, err := r.leaseRent.MonthlyRent(ctx, *leaseID, tenantID); err == nil && ok && rent > 0 {
			rentDue = rent
		}
	}
	return rule.Compute(recovered, rentDue)
}

// ResolveAmount resolves the applicable rule and computes the commission for the
// given commission-eligible recovered amount and the period's rent due. Returns
// (0, nil, nil) when no rule applies — the caller decides how to signal an
// unresolved commission.
func (r *CommissionResolver) ResolveAmount(
	ctx context.Context,
	tenantID sharedDomain.ID,
	chain domain.CommissionScopeChain,
	kind domain.CommissionKind,
	asOf time.Time,
	commissionableRecovered, rentDue int64,
) (int64, *domain.CommissionRule, error) {
	rule, err := r.Resolve(ctx, tenantID, chain, kind, asOf)
	if err != nil || rule == nil {
		return 0, nil, err
	}
	return rule.Compute(commissionableRecovered, rentDue), rule, nil
}
