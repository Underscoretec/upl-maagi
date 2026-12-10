package domain

import (
	sharedDomain "maagi/internal/shared/domain"
)

// Engagement commission types. percent: a share of rent (CommissionRate);
// fixed: an amount per period (CommissionAmount, can be zero); tiered: the rate
// depends on the lease's monthly rent (CommissionTiers).
const (
	CommissionTypePercent = "percent"
	CommissionTypeFixed   = "fixed"
	CommissionTypeTiered  = "tiered"
)

// Tier modes of a tiered commission (see the financial commission rules).
const (
	CommissionTierFlatByBand  = "flat_by_band"
	CommissionTierProgressive = "progressive"
)

// CommissionBand is one band of a tiered commission, in major units.
type CommissionBand struct {
	// UpTo is the band's inclusive upper bound of monthly rent; nil = the
	// open-ended top band.
	UpTo *float64 `json:"up_to"`
	// Rate is the band's percentage of rent.
	Rate float64 `json:"rate"`
}

// ValidateCommission checks an engagement's commission before it is stored.
// Errors carry stable codes (DomainError.Type) the frontend translates.
func ValidateCommission(commissionType string, rate, amount *float64, tiers []CommissionBand, tierMode string) error {
	invalid := func(code, msg string) error { return sharedDomain.NewDomainError(code, msg) }
	switch commissionType {
	case "", CommissionTypePercent:
		if rate != nil && (*rate < 0 || *rate > 100) {
			return invalid("ENGAGEMENT_COMMISSION_RATE_INVALID", "the commission rate must be between 0 and 100%")
		}
	case CommissionTypeFixed:
		if amount != nil && *amount < 0 {
			return invalid("ENGAGEMENT_COMMISSION_AMOUNT_INVALID", "the fixed commission cannot be negative")
		}
	case CommissionTypeTiered:
		if len(tiers) == 0 {
			return invalid("ENGAGEMENT_COMMISSION_TIERS_REQUIRED", "a tiered commission needs at least one band")
		}
		var prev float64
		for i, b := range tiers {
			if b.Rate < 0 || b.Rate > 100 {
				return invalid("ENGAGEMENT_COMMISSION_TIER_RATE_INVALID", "each band's rate must be between 0 and 100%")
			}
			if b.UpTo == nil {
				if i != len(tiers)-1 {
					return invalid("ENGAGEMENT_COMMISSION_TIER_OPEN_NOT_LAST", "only the last band can be open-ended")
				}
				continue
			}
			if *b.UpTo <= prev {
				return invalid("ENGAGEMENT_COMMISSION_TIERS_NOT_ASCENDING", "band limits must go up")
			}
			prev = *b.UpTo
		}
		if tiers[len(tiers)-1].UpTo != nil {
			return invalid("ENGAGEMENT_COMMISSION_TIER_OPEN_REQUIRED", "the last band must be open-ended")
		}
		switch tierMode {
		case "", CommissionTierFlatByBand, CommissionTierProgressive:
		default:
			return invalid("ENGAGEMENT_COMMISSION_TIER_MODE_INVALID", "tier mode must be flat_by_band or progressive")
		}
	default:
		return invalid("ENGAGEMENT_COMMISSION_TYPE_INVALID", "commission type must be percent, fixed or tiered")
	}
	return nil
}
