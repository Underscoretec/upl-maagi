package aggregator

import (
	"context"

	sharedDomain "maagi/internal/shared/domain"
)

// owner_statement_commission.go groups the owner statement's commission concerns:
// the per-engagement commission read port and the fallback computation. The
// statement itself prefers the commission POSTED to the ledger (§8, see
// computeProperty); these are the inputs to the fallback path and the per-property
// resolution that feeds it.

// EngagementCommissionReader resolves a property's active rental-engagement
// commission so the payout uses the APPROVED per-engagement commission rather
// than the owner's default. Implemented by the engagement infrastructure and
// wired via WithEngagementCommissionReader (so the aggregator package does not
// import the engagement module).
//
// `set` is false when the property has no active rental engagement OR the
// engagement carries no usable commission (e.g. a legacy import that recorded
// commission on the owner default instead) — in that case the aggregator falls
// back to the owner's default commission. `commType` is "percent" | "fixed";
// `value` is the rate (percent) or the per-period amount (fixed).
type EngagementCommissionReader interface {
	ActiveRentalCommission(ctx context.Context, propertyID, tenantID sharedDomain.ID) (commType string, value float64, set bool, err error)
}

// WithEngagementCommissionReader wires the optional per-engagement commission
// resolver. When nil, every property uses the owner's default commission
// (back-compat with unit tests and the legacy path).
func (a *ownerStatementAggregatorImpl) WithEngagementCommissionReader(r EngagementCommissionReader) {
	a.engagementCommissionReader = r
}

// EngagementCommissionReaderSetter lets the bootstrap wire the reader without
// widening the public OwnerStatementAggregator interface.
type EngagementCommissionReaderSetter interface {
	WithEngagementCommissionReader(r EngagementCommissionReader)
}

// commissionFor applies the owner/engagement commission to the commission-eligible
// recovered amount, honouring the commission TYPE rather than assuming a
// percentage: a "fixed" commission is a flat per-period amount (capped at what was
// recovered so an owner payout is never driven negative), any other type
// ("percentage" and the back-compat empty default) is a percentage of recovered.
//
// This is the FALLBACK path only — the statement prefers the commission actually
// POSTED to the ledger (§8, see computeProperty), and calls commissionFor only for
// a lease/period with no posted commission leg (legacy / schedule-mode /
// pre-conversion).
func commissionFor(commissionType string, commissionValue float64, commissionableRecovered int64) int64 {
	if commissionType == "fixed" {
		fixed := int64(commissionValue)
		switch {
		case fixed < 0:
			return 0
		case fixed > commissionableRecovered:
			return commissionableRecovered
		default:
			return fixed
		}
	}
	return int64(float64(commissionableRecovered) * commissionValue / 100)
}
