package services

import (
	"context"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// CommissionRuleStore is the CRUD port over financial.commission_rules used by the
// authoring service (implemented by the pgx CommissionRuleRepository).
type CommissionRuleStore interface {
	Create(ctx context.Context, rule *domain.CommissionRule) error
	GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.CommissionRule, error)
	List(ctx context.Context, tenantID sharedDomain.ID, filter domain.CommissionRuleFilter) ([]*domain.CommissionRule, error)
	Update(ctx context.Context, rule *domain.CommissionRule) error
	Delete(ctx context.Context, id, tenantID sharedDomain.ID) error
}

// CommissionRuleService is the agency-facing authoring surface for commission
// overrides: create/list/get/update/delete the dedicated commission_rules, and
// preview the effective rule for a lease's scope chain. It validates every write
// and defaults the basis/kind/trigger so callers only supply the essentials.
// See docs/proposals/agency/financial/commission-resolution.md.
type CommissionRuleService struct {
	store    CommissionRuleStore
	resolver *CommissionResolver
}

// NewCommissionRuleService constructs the authoring service over the rule store
// and the resolver (used for the effective-rule preview). resolver may be nil.
func NewCommissionRuleService(store CommissionRuleStore, resolver *CommissionResolver) *CommissionRuleService {
	return &CommissionRuleService{store: store, resolver: resolver}
}

// applyCreateDefaults fills the basis/kind/trigger when the caller omits them, so
// the authoring UI only has to supply scope + calc + value + window.
func applyCreateDefaults(rule *domain.CommissionRule) {
	if rule.Kind == "" {
		rule.Kind = domain.CommissionKindManagement
	}
	if rule.Basis == "" {
		rule.Basis = domain.CommissionBasisMonthlyRent
	}
	if rule.Trigger == "" {
		rule.Trigger = "per_period"
	}
}

// Create sets a commission for a target (scope + scope id + kind) from the rule's
// effective_from. Rates change over time without rewriting the past:
//
//   - a rule for the same target starting at the same moment is updated in place
//     (no duplicates — e.g. a draft lease's terms edited twice);
//   - otherwise the new rule is added, then the target's earlier rule still in
//     effect at that moment is closed just before it, so earlier periods keep
//     the old rate.
//
// A later-starting rule for the target is left alone: it takes over from its own
// start (the resolver prefers the later start among rules of the same scope).
func (s *CommissionRuleService) Create(ctx context.Context, tenantID sharedDomain.ID, rule *domain.CommissionRule) (*domain.CommissionRule, error) {
	rule.TenantID = tenantID
	rule.ID = sharedDomain.ID{} // ignore any client-supplied id
	applyCreateDefaults(rule)
	if err := rule.Validate(); err != nil {
		return nil, err
	}

	scope, kind := rule.Scope, rule.Kind
	existing, err := s.store.List(ctx, tenantID, domain.CommissionRuleFilter{
		Scope: &scope, ScopeID: rule.ScopeID, Kind: &kind, IncludeExpired: true,
	})
	if err != nil {
		return nil, err
	}
	for _, r := range existing {
		if r.Scope == rule.Scope && sameScopeID(r.ScopeID, rule.ScopeID) && sameStart(r.EffectiveFrom, rule.EffectiveFrom) {
			return s.Update(ctx, r.ID, tenantID, rule)
		}
	}

	// Add the new rule before closing the old one: if the close fails, the
	// resolver already prefers the later-starting rule.
	if err := s.store.Create(ctx, rule); err != nil {
		return nil, err
	}
	if rule.EffectiveFrom == nil {
		return rule, nil
	}
	end := rule.EffectiveFrom.Add(-time.Microsecond) // windows are inclusive; timestamptz has µs precision
	for _, r := range existing {
		if r.Scope != rule.Scope || !sameScopeID(r.ScopeID, rule.ScopeID) {
			continue
		}
		startsBefore := r.EffectiveFrom == nil || r.EffectiveFrom.Before(*rule.EffectiveFrom)
		runsInto := r.EffectiveTo == nil || !r.EffectiveTo.Before(*rule.EffectiveFrom)
		if !startsBefore || !runsInto {
			continue
		}
		closed := end
		r.EffectiveTo = &closed
		if err := s.store.Update(ctx, r); err != nil {
			return nil, err
		}
	}
	return rule, nil
}

func sameScopeID(a, b *sharedDomain.ID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func sameStart(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Truncate(time.Microsecond).Equal(b.Truncate(time.Microsecond))
}

// List returns the tenant's rules matching the filter.
func (s *CommissionRuleService) List(ctx context.Context, tenantID sharedDomain.ID, filter domain.CommissionRuleFilter) ([]*domain.CommissionRule, error) {
	return s.store.List(ctx, tenantID, filter)
}

// Get returns one rule or a NotFoundError.
func (s *CommissionRuleService) Get(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.CommissionRule, error) {
	rule, err := s.store.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if rule == nil {
		return nil, sharedDomain.NewNotFoundError("CommissionRule", id.String())
	}
	return rule, nil
}

// Update applies the mutable fields (calc type + value, basis, trigger, effective
// window, notes) of an existing rule. Scope/scope_id/kind are immutable — delete
// and recreate to retarget. `updates` carries the desired new values; its
// Scope/ScopeID/Kind are ignored.
func (s *CommissionRuleService) Update(ctx context.Context, id, tenantID sharedDomain.ID, updates *domain.CommissionRule) (*domain.CommissionRule, error) {
	existing, err := s.Get(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	// Preserve the immutable target; apply the rest from updates.
	existing.CalcType = updates.CalcType
	existing.RateBP = updates.RateBP
	existing.Amount = updates.Amount
	existing.Tiers = updates.Tiers
	existing.TierMode = updates.TierMode
	existing.Basis = updates.Basis
	existing.Trigger = updates.Trigger
	existing.EffectiveFrom = updates.EffectiveFrom
	existing.EffectiveTo = updates.EffectiveTo
	existing.Notes = updates.Notes
	applyCreateDefaults(existing)
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.Update(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// Expire sets a rule's effective_to to asOf, ending it without deleting it (keeps
// the audit trail). A convenience over Update for the common "stop this override"
// action.
func (s *CommissionRuleService) Expire(ctx context.Context, id, tenantID sharedDomain.ID, asOf time.Time) (*domain.CommissionRule, error) {
	existing, err := s.Get(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	end := asOf
	existing.EffectiveTo = &end
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.Update(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// Delete removes a rule (or returns NotFoundError).
func (s *CommissionRuleService) Delete(ctx context.Context, id, tenantID sharedDomain.ID) error {
	return s.store.Delete(ctx, id, tenantID)
}

// ResolveEffective previews the single most-specific rule that applies to the
// given scope chain at asOf — the commission the posting path would use. Returns
// nil when nothing is authored (the caller then falls back to the engagement/
// owner-account rate). Requires the resolver to be wired.
func (s *CommissionRuleService) ResolveEffective(ctx context.Context, tenantID sharedDomain.ID, chain domain.CommissionScopeChain, kind domain.CommissionKind, asOf time.Time) (*domain.CommissionRule, error) {
	if s.resolver == nil {
		return nil, nil
	}
	if kind == "" {
		kind = domain.CommissionKindManagement
	}
	if asOf.IsZero() {
		asOf = time.Now().UTC()
	}
	return s.resolver.Resolve(ctx, tenantID, chain, kind, asOf)
}
