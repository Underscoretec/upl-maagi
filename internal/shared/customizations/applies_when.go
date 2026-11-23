package customizations

// applies_when — the closed-vocabulary predicate that gates whether a fee code
// (or composition rule) applies to a given lease/invoice context. Pure boolean
// evaluation; NOT a formula DSL (explicit non-goal, 01-framework-proposal.md).
//
// Vocabulary (closed): lease_type, monthly_rent_lt / monthly_rent_gte /
// monthly_rent_between, first_payment_composition_choice, and the combinators
// any_of / all_of / not. An absent (nil / zero-value) predicate matches
// everything — a fee with no applies_when applies unconditionally.

// PredicateContext is the set of facts a Predicate is evaluated against.
type PredicateContext struct {
	LeaseType         string // "residential" | "commercial"
	MonthlyRent       int64  // minor units
	BillingRole       string // "first" | "recurring" | "renewal" | ...
	CompositionChoice string // operator's first_payment_composition_choice (e.g. "enregistrement" | "legalisation")
}

// Predicate is the applies_when structure. All specified top-level conditions
// must hold (AND); the combinators nest arbitrarily. JSON tags match the
// country-pack config vocabulary.
type Predicate struct {
	LeaseType          *string   `json:"lease_type,omitempty"`
	MonthlyRentLT      *int64    `json:"monthly_rent_lt,omitempty"`
	MonthlyRentGTE     *int64    `json:"monthly_rent_gte,omitempty"`
	MonthlyRentBetween *[2]int64 `json:"monthly_rent_between,omitempty"` // [lo, hi): lo <= rent < hi
	BillingRole        *string   `json:"billing_role,omitempty"`
	CompositionChoice  *string   `json:"first_payment_composition_choice,omitempty"`

	AnyOf []Predicate `json:"any_of,omitempty"`
	AllOf []Predicate `json:"all_of,omitempty"`
	Not   *Predicate  `json:"not,omitempty"`
}

// IsEmpty reports whether the predicate has no conditions (matches everything).
func (p *Predicate) IsEmpty() bool {
	if p == nil {
		return true
	}
	return p.LeaseType == nil && p.MonthlyRentLT == nil && p.MonthlyRentGTE == nil &&
		p.MonthlyRentBetween == nil && p.BillingRole == nil && p.CompositionChoice == nil &&
		len(p.AnyOf) == 0 && len(p.AllOf) == 0 && p.Not == nil
}

// Matches evaluates the predicate against ctx. A nil/empty predicate matches.
func (p *Predicate) Matches(ctx PredicateContext) bool {
	if p == nil {
		return true
	}

	if p.LeaseType != nil && ctx.LeaseType != *p.LeaseType {
		return false
	}
	if p.BillingRole != nil && ctx.BillingRole != *p.BillingRole {
		return false
	}
	if p.CompositionChoice != nil && ctx.CompositionChoice != *p.CompositionChoice {
		return false
	}
	if p.MonthlyRentLT != nil && !(ctx.MonthlyRent < *p.MonthlyRentLT) {
		return false
	}
	if p.MonthlyRentGTE != nil && !(ctx.MonthlyRent >= *p.MonthlyRentGTE) {
		return false
	}
	if p.MonthlyRentBetween != nil {
		lo, hi := p.MonthlyRentBetween[0], p.MonthlyRentBetween[1]
		if !(ctx.MonthlyRent >= lo && ctx.MonthlyRent < hi) {
			return false
		}
	}

	if len(p.AllOf) > 0 {
		for i := range p.AllOf {
			if !p.AllOf[i].Matches(ctx) {
				return false
			}
		}
	}
	if len(p.AnyOf) > 0 {
		matched := false
		for i := range p.AnyOf {
			if p.AnyOf[i].Matches(ctx) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	if p.Not != nil && p.Not.Matches(ctx) {
		return false
	}

	return true
}
