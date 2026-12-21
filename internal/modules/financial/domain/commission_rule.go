package domain

import (
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// CommissionScope is the entity a commission rule binds to. Resolution walks
// these from most specific to least: lease > unit > property > engagement >
// tenant. See docs/proposals/agency/financial/commission-resolution.md.
type CommissionScope string

const (
	CommissionScopeTenant     CommissionScope = "tenant"
	CommissionScopeEngagement CommissionScope = "engagement"
	CommissionScopeProperty   CommissionScope = "property"
	CommissionScopeUnit       CommissionScope = "unit"
	CommissionScopeLease      CommissionScope = "lease"
)

// commissionScopeRank orders scopes by specificity (higher wins). An unknown
// scope ranks 0 so it never beats a known level.
func commissionScopeRank(s CommissionScope) int {
	switch s {
	case CommissionScopeLease:
		return 5
	case CommissionScopeUnit:
		return 4
	case CommissionScopeProperty:
		return 3
	case CommissionScopeEngagement:
		return 2
	case CommissionScopeTenant:
		return 1
	default:
		return 0
	}
}

// CommissionKind is the commission's purpose. Resolution is per kind — a lease
// can override `management` while inheriting another kind. `management` is the
// only live kind; `renewal` is reserved.
type CommissionKind string

const (
	CommissionKindManagement CommissionKind = "management"
	CommissionKindRenewal    CommissionKind = "renewal"
)

// CommissionCalcType is how the commission is computed: a flat `percentage`, a
// `fixed` amount per period, or `tiered` (the rate varies by the rent band —
// flat-by-band, see Compute).
type CommissionCalcType string

const (
	CommissionCalcPercentage CommissionCalcType = "percentage"
	CommissionCalcFixed      CommissionCalcType = "fixed"
	CommissionCalcTiered     CommissionCalcType = "tiered"
)

// CommissionTierMode is how a tiered rule turns the rent into a commission.
//   - flat_by_band (default): the rent's band rate applies to the whole rent.
//   - progressive: each slice of the rent is charged at its own band's rate
//     (500 000 at 8% + the next 250 000 at 5%), like tax brackets.
type CommissionTierMode string

const (
	CommissionTierFlatByBand  CommissionTierMode = "flat_by_band"
	CommissionTierProgressive CommissionTierMode = "progressive"
)

// CommissionBasis names what a percentage applies to / how a fixed amount is framed.
type CommissionBasis string

const (
	CommissionBasisMonthlyRent CommissionBasis = "monthly_rent"
	CommissionBasisAnnualRent  CommissionBasis = "annual_rent"
	CommissionBasisPerPeriod   CommissionBasis = "per_period"
	CommissionBasisFlat        CommissionBasis = "flat"
)

// CommissionRule is one entry in financial.commission_rules — the dedicated
// commission structure. It is referenced by (not stored on) the lease/unit.
type CommissionRule struct {
	ID       sharedDomain.ID
	TenantID sharedDomain.ID

	Scope   CommissionScope
	ScopeID *sharedDomain.ID // nil only for tenant scope
	Kind    CommissionKind

	CalcType CommissionCalcType
	RateBP   int                 // basis points when percentage (1000 = 10%)
	Amount   *sharedDomain.Money // when fixed
	// Tiers holds the bands when CommissionCalcTiered — ascending by UpTo with one
	// open-ended top band (UpTo == 0). Persisted as tiers_json.
	Tiers []CommissionTier
	// TierMode applies to tiered rules; empty means flat_by_band.
	TierMode CommissionTierMode

	Basis   CommissionBasis
	Trigger string // per_period | on_renewal

	EffectiveFrom *time.Time // nil = open-ended start
	EffectiveTo   *time.Time // nil = open-ended end

	Notes     string
	CreatedAt time.Time
	UpdatedAt time.Time
	CreatedBy *sharedDomain.ID
	UpdatedBy *sharedDomain.ID
	Version   int
}

// CommissionRuleFilter narrows a commission-rules list query. Zero-value fields
// are unconstrained.
type CommissionRuleFilter struct {
	Scope          *CommissionScope
	ScopeID        *sharedDomain.ID
	Kind           *CommissionKind
	IncludeExpired bool      // when false, only rules in effect at AsOf are returned
	AsOf           time.Time // defaults to now when zero (used only when IncludeExpired is false)
}

// CommissionTier is one band of a tiered commission.
type CommissionTier struct {
	UpTo   int64 `json:"up_to"`             // inclusive upper bound of the band (minor units); 0 = open-ended top
	RateBP int   `json:"rate_bp,omitempty"` // percentage applied within the band
	Amount int64 `json:"amount,omitempty"`  // reserved — per-band fixed, unused
}

// tierRateForAmount returns the rate (basis points) of the flat-by-band tier whose
// band contains amount: the tightest band whose UpTo >= amount, else the
// open-ended top band (UpTo <= 0). Returns 0 when no band covers amount.
func tierRateForAmount(tiers []CommissionTier, amount int64) int {
	best := -1
	var bestUpTo int64
	openRate := -1
	for _, t := range tiers {
		if t.UpTo <= 0 { // open-ended top band
			if openRate == -1 {
				openRate = t.RateBP
			}
			continue
		}
		if amount <= t.UpTo && (best == -1 || t.UpTo < bestUpTo) {
			best = t.RateBP
			bestUpTo = t.UpTo
		}
	}
	if best != -1 {
		return best
	}
	if openRate != -1 {
		return openRate
	}
	return 0
}

// Rank is the rule's scope specificity (higher wins) — used to pick the most
// specific applicable rule.
func (r CommissionRule) Rank() int { return commissionScopeRank(r.Scope) }

// Validate checks the rule is internally consistent for authoring. Returns a
// domain validation error (with a stable code) the handler localizes. Mirrors the
// DB CHECK constraints so a bad rule is rejected before the insert.
func (r CommissionRule) Validate() error {
	switch r.Scope {
	case CommissionScopeTenant:
		if r.ScopeID != nil {
			return sharedDomain.NewValidationError("COMMISSION_RULE_TENANT_SCOPE_NO_ID", "tenant-scope rule must not carry a scope id")
		}
	case CommissionScopeEngagement, CommissionScopeProperty, CommissionScopeUnit, CommissionScopeLease:
		if r.ScopeID == nil || r.ScopeID.IsEmpty() {
			return sharedDomain.NewValidationError("COMMISSION_RULE_SCOPE_ID_REQUIRED", "a non-tenant-scope rule requires a scope id")
		}
	default:
		return sharedDomain.NewValidationError("COMMISSION_RULE_INVALID_SCOPE", "invalid commission scope")
	}

	switch r.Kind {
	case CommissionKindManagement, CommissionKindRenewal:
	default:
		return sharedDomain.NewValidationError("COMMISSION_RULE_INVALID_KIND", "invalid commission kind")
	}

	switch r.CalcType {
	case CommissionCalcPercentage:
		// 0% is valid: no commission on this scope (e.g. an engagement the agency
		// manages for free, overriding the agency default).
		if r.RateBP < 0 {
			return sharedDomain.NewValidationError("COMMISSION_RULE_RATE_REQUIRED", "a percentage rule cannot have a negative rate")
		}
		if r.RateBP > 100_00 {
			return sharedDomain.NewValidationError("COMMISSION_RULE_RATE_TOO_HIGH", "commission rate cannot exceed 100%")
		}
	case CommissionCalcFixed:
		// Zero is valid: a service the agency provides without a fee.
		if r.Amount == nil || r.Amount.Amount < 0 {
			return sharedDomain.NewValidationError("COMMISSION_RULE_AMOUNT_REQUIRED", "a fixed rule requires an amount of zero or more")
		}
	case CommissionCalcTiered:
		if len(r.Tiers) == 0 {
			return sharedDomain.NewValidationError("COMMISSION_RULE_TIERS_REQUIRED", "a tiered rule requires at least one band")
		}
		var prevUpTo int64
		openCount := 0
		for i, t := range r.Tiers {
			if t.RateBP < 0 || t.RateBP > 100_00 {
				return sharedDomain.NewValidationError("COMMISSION_RULE_TIER_RATE_INVALID", "each tiered band requires a rate between 0 and 100%")
			}
			if t.UpTo <= 0 { // open-ended top band
				openCount++
				if i != len(r.Tiers)-1 {
					return sharedDomain.NewValidationError("COMMISSION_RULE_TIER_OPEN_NOT_LAST", "the open-ended tiered band must be last")
				}
				continue
			}
			if t.UpTo <= prevUpTo {
				return sharedDomain.NewValidationError("COMMISSION_RULE_TIERS_NOT_ASCENDING", "tiered band upper bounds must strictly ascend")
			}
			prevUpTo = t.UpTo
		}
		if openCount != 1 {
			return sharedDomain.NewValidationError("COMMISSION_RULE_TIER_OPEN_REQUIRED", "a tiered rule needs exactly one open-ended top band")
		}
		switch r.TierMode {
		case "", CommissionTierFlatByBand, CommissionTierProgressive:
		default:
			return sharedDomain.NewValidationError("COMMISSION_RULE_TIER_MODE_INVALID", "tier mode must be flat_by_band or progressive")
		}
	default:
		return sharedDomain.NewValidationError("COMMISSION_RULE_INVALID_CALC_TYPE", "invalid commission calculation type")
	}

	if r.EffectiveFrom != nil && r.EffectiveTo != nil && r.EffectiveTo.Before(*r.EffectiveFrom) {
		return sharedDomain.NewValidationError("COMMISSION_RULE_WINDOW_INVERTED", "effective_to cannot be before effective_from")
	}
	return nil
}

// InEffect reports whether the rule's effective window covers asOf (nil bounds
// are open-ended).
func (r CommissionRule) InEffect(asOf time.Time) bool {
	if r.EffectiveFrom != nil && asOf.Before(*r.EffectiveFrom) {
		return false
	}
	if r.EffectiveTo != nil && asOf.After(*r.EffectiveTo) {
		return false
	}
	return true
}

// Compute returns the commission (minor units) this rule yields for the given
// commission-eligible recovered amount and the lease's monthly rent (rentDue).
//
//   - percentage: commissionableRecovered × rate.
//   - fixed (per period): the period fee in proportion to the rent recovered —
//     fixed × recovered / rentDue — so a month paid in two halves earns one fee,
//     and two months paid at once earn two.
//   - tiered: the rent (rentDue) picks the band(s); the month's commission is then
//     recognised in proportion to the rent recovered, like fixed.
//     flat_by_band: rentDue × the band's rate. progressive: each slice of rentDue
//     at its own band's rate.
//
// rentDue must be the lease's monthly rent, not the payment: CommissionResolver.
// Commission looks it up. rentDue ≤ 0 yields 0 for fixed and tiered.
func (r CommissionRule) Compute(commissionableRecovered, rentDue int64) int64 {
	if commissionableRecovered <= 0 {
		return 0
	}
	switch r.CalcType {
	case CommissionCalcFixed:
		if r.Amount == nil || r.Amount.Amount <= 0 || rentDue <= 0 {
			return 0
		}
		return proportional(r.Amount.Amount, commissionableRecovered, rentDue)
	case CommissionCalcTiered:
		if rentDue <= 0 {
			return 0
		}
		var monthly int64
		if r.TierMode == CommissionTierProgressive {
			monthly = progressiveCommission(r.Tiers, rentDue)
		} else {
			monthly = int64(float64(rentDue) * float64(tierRateForAmount(r.Tiers, rentDue)) / 10000)
		}
		return proportional(monthly, commissionableRecovered, rentDue)
	default: // percentage
		return int64(float64(commissionableRecovered) * float64(r.RateBP) / 10000)
	}
}

// proportional returns monthly × recovered / rentDue, rounded down.
func proportional(monthly, recovered, rentDue int64) int64 {
	if monthly <= 0 {
		return 0
	}
	return int64(float64(monthly) * float64(recovered) / float64(rentDue))
}

// progressiveCommission charges each slice of amount at its band's rate. Bands
// are ascending with the open-ended band (UpTo ≤ 0) last (Validate).
func progressiveCommission(tiers []CommissionTier, amount int64) int64 {
	var total float64
	var lower int64
	for _, t := range tiers {
		upper := t.UpTo
		if upper <= 0 || upper > amount {
			upper = amount
		}
		if upper > lower {
			total += float64(upper-lower) * float64(t.RateBP) / 10000
		}
		if t.UpTo <= 0 || t.UpTo >= amount {
			break
		}
		lower = t.UpTo
	}
	return int64(total)
}

// CommissionScopeChain is the set of entity ids a lease belongs to, used to
// resolve its commission. Any id may be nil (e.g. a lease with no unit).
type CommissionScopeChain struct {
	LeaseID      *sharedDomain.ID
	UnitID       *sharedDomain.ID
	PropertyID   *sharedDomain.ID
	EngagementID *sharedDomain.ID
}

// Matches reports whether a rule's (scope, scope_id) is one of the chain's
// levels — tenant scope always matches.
func (c CommissionScopeChain) Matches(r CommissionRule) bool {
	switch r.Scope {
	case CommissionScopeTenant:
		return true
	case CommissionScopeLease:
		return r.ScopeID != nil && c.LeaseID != nil && *r.ScopeID == *c.LeaseID
	case CommissionScopeUnit:
		return r.ScopeID != nil && c.UnitID != nil && *r.ScopeID == *c.UnitID
	case CommissionScopeProperty:
		return r.ScopeID != nil && c.PropertyID != nil && *r.ScopeID == *c.PropertyID
	case CommissionScopeEngagement:
		return r.ScopeID != nil && c.EngagementID != nil && *r.ScopeID == *c.EngagementID
	default:
		return false
	}
}
