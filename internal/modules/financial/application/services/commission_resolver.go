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
	// leaseScope and leaseProperty complete a chain that carries only a lease (optional; nil = the chain is used
	// as given). Every consumer then matches the same unit, engagement and property rules for a lease.
	leaseScope    LeaseScopeReader
	leaseProperty LeasePropertyReader
}

// WithLeaseScope wires the lookups that complete a chain from its lease: the lease's unit and engagement, and
// its property.
func (r *CommissionResolver) WithLeaseScope(scope LeaseScopeReader, property LeasePropertyReader) *CommissionResolver {
	r.leaseScope, r.leaseProperty = scope, property
	return r
}

// completeChain fills the unit, engagement and property a chain lacks from its lease. A level the caller set is
// kept. A failed lookup leaves that level empty: rules of that level are then not matched, as before.
func (r *CommissionResolver) completeChain(ctx context.Context, tenantID sharedDomain.ID, chain domain.CommissionScopeChain) domain.CommissionScopeChain {
	if chain.LeaseID == nil || chain.LeaseID.IsEmpty() {
		return chain
	}
	if r.leaseScope != nil && (chain.UnitID == nil || chain.EngagementID == nil) {
		if unitID, engagementID, err := r.leaseScope.LeaseScope(ctx, *chain.LeaseID, tenantID); err == nil {
			if chain.UnitID == nil {
				chain.UnitID = unitID
			}
			if chain.EngagementID == nil {
				chain.EngagementID = engagementID
			}
		}
	}
	if r.leaseProperty != nil && (chain.PropertyID == nil || chain.PropertyID.IsEmpty()) {
		if propertyID, err := r.leaseProperty.LeasePropertyID(ctx, *chain.LeaseID, tenantID); err == nil && propertyID != nil {
			chain.PropertyID = propertyID
		}
	}
	return chain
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
	chain = r.completeChain(ctx, tenantID, chain)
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
	return capCommission(rule.Compute(recovered, rentDue), recovered)
}

// CommissionForInvoice computes rule's commission on rent recovered against an invoice. Fixed and tiered rules
// are prorated against the rent the invoice bills per month (Invoice.MonthlyRentBilled), so an invoice earns at
// most the fee times the months it bills; the lease's current rent is used only when the invoice bills no rent.
// The commission never exceeds what was recovered.
func (r *CommissionResolver) CommissionForInvoice(ctx context.Context, tenantID sharedDomain.ID, rule *domain.CommissionRule, inv *domain.Invoice, recovered int64) int64 {
	if rule == nil {
		return 0
	}
	if rule.CalcType != domain.CommissionCalcPercentage && inv != nil {
		if rent, ok := inv.MonthlyRentBilled(); ok && rent > 0 {
			return capCommission(rule.Compute(recovered, rent), recovered)
		}
	}
	var leaseID *sharedDomain.ID
	if inv != nil {
		leaseID = inv.LeaseID
	}
	return r.Commission(ctx, tenantID, rule, leaseID, recovered)
}

// capCommission keeps a commission between 0 and the amount it is taken from, so the owner's share is never
// negative.
func capCommission(commission, recovered int64) int64 {
	if commission > recovered {
		return recovered
	}
	if commission < 0 {
		return 0
	}
	return commission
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
