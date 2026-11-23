package domain

import (
	"encoding/json"
	"math"
)

// SettlementPolicy is the per-tenant configuration governing how a move-out
// security-deposit settlement is posted. The platform ships AGIRE's behaviour as
// the default (DefaultSettlementPolicy); a tenant overrides it via
// tenant.organizations.settings.settlement_policy (L2 in the customizations
// framework). See docs/proposals/agency/ledger/deposit-application-final-settlement-statement.md.
//
// The deposit is ALWAYS applied to the renter's total amount due regardless of
// custody; this policy only tunes the recognition split and commission, never
// whether the deposit is applied.
type SettlementPolicy struct {
	// CommissionOnArrears controls whether the agency takes its management
	// commission on unpaid rent recovered via the deposit at settlement.
	// Default true (AGIRE). When false, the whole settled-arrears amount is
	// credited to the owner and no commission leg is posted.
	CommissionOnArrears bool `json:"commission_on_arrears"`

	// DepositApplicationPriority decides which part of the outstanding balance
	// the (possibly partial) deposit settles first — this determines how much of
	// the applied amount counts as arrears (and so is recognised as owner rent +
	// commission) versus restoration (already recognised at its own accrual).
	DepositApplicationPriority DepositApplicationPriority `json:"deposit_application_priority"`
}

// DepositApplicationPriority enumerates the order a partial deposit settles the
// outstanding balance's components.
type DepositApplicationPriority string

const (
	// DepositPriorityArrearsFirst — settle unpaid rent first, then restoration.
	// The AGIRE default.
	DepositPriorityArrearsFirst DepositApplicationPriority = "arrears_first"
	// DepositPriorityRestorationFirst — settle restoration/other first, arrears last.
	DepositPriorityRestorationFirst DepositApplicationPriority = "restoration_first"
	// DepositPriorityProRata — split the deposit across arrears and the rest
	// proportionally to their share of the outstanding balance.
	DepositPriorityProRata DepositApplicationPriority = "pro_rata"
)

// DefaultSettlementPolicy is the L0 platform default (AGIRE behaviour):
// commission applies to recovered arrears, and the deposit settles arrears first.
func DefaultSettlementPolicy() SettlementPolicy {
	return SettlementPolicy{
		CommissionOnArrears:        true,
		DepositApplicationPriority: DepositPriorityArrearsFirst,
	}
}

// IsValid reports whether the priority is one of the known values.
func (d DepositApplicationPriority) IsValid() bool {
	switch d {
	case DepositPriorityArrearsFirst, DepositPriorityRestorationFirst, DepositPriorityProRata:
		return true
	default:
		return false
	}
}

// Normalized returns a copy with any unset/invalid priority defaulted to
// arrears-first, so a partially-specified tenant override is always safe to use.
func (p SettlementPolicy) Normalized() SettlementPolicy {
	if !p.DepositApplicationPriority.IsValid() {
		p.DepositApplicationPriority = DepositPriorityArrearsFirst
	}
	return p
}

// SettledArrears returns how much of appliedMinor (the deposit amount actually
// applied, A = min(D, outstanding)) settles the unpaid-rent (arrears) portion,
// per the configured priority. The remainder of appliedMinor settles the
// non-arrears (restoration/other) portion, which carries no owner/commission
// recognition here (it was recognised at its own accrual/payment).
//
// All amounts are minor units. Result is in [0, min(appliedMinor, arrearsMinor)].
func (p SettlementPolicy) SettledArrears(appliedMinor, arrearsMinor, outstandingMinor int64) int64 {
	if appliedMinor <= 0 || arrearsMinor <= 0 {
		return 0
	}
	switch p.DepositApplicationPriority {
	case DepositPriorityRestorationFirst:
		nonArrears := outstandingMinor - arrearsMinor
		if nonArrears < 0 {
			nonArrears = 0
		}
		r := appliedMinor - nonArrears // deposit left after covering non-arrears
		return clampInt64(r, 0, minInt64Pol(appliedMinor, arrearsMinor))
	case DepositPriorityProRata:
		if outstandingMinor <= 0 {
			return 0
		}
		r := int64(math.Round(float64(appliedMinor) * float64(arrearsMinor) / float64(outstandingMinor)))
		return clampInt64(r, 0, minInt64Pol(appliedMinor, arrearsMinor))
	default: // arrears_first (and any unknown → safe default)
		return minInt64Pol(appliedMinor, arrearsMinor)
	}
}

// ParseSettlementPolicyJSON parses a tenant override from the
// settings.settlement_policy JSONB. Returns (nil, nil) when the raw is empty
// ("this layer contributes nothing"). A malformed payload returns an error.
func ParseSettlementPolicyJSON(raw []byte) (*SettlementPolicy, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var p SettlementPolicy
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	n := p.Normalized()
	return &n, nil
}

func minInt64Pol(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func clampInt64(v, lo, hi int64) int64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
