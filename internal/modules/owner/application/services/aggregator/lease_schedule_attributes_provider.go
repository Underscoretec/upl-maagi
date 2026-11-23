package aggregator

import (
	"context"

	sharedDomain "maagi/internal/shared/domain"
)

// BillingBasis mirrors rentalDomain.BillingBasis at the owner-module boundary
// so the aggregator does not have to import the rental domain just for the
// enum. Defined as a string so the rental-side adapter can cast directly.
type BillingBasis string

const (
	BillingBasisAdvance BillingBasis = "advance"
	BillingBasisArrears BillingBasis = "arrears"
)

// LeaseScheduleAttributes carries the per-lease cadence + first-payment data
// the aggregator needs to:
//   - decide whether a payment row's calendar month is the consumed month
//     (basis + frequency) — DEFERRED to Wave 1E.1.10.2 follow-up
//   - emit synthetic recovered-rent rows for prepaid months baked into the
//     first-payment artefact (basis-agnostic, executed in 1.10.3 below).
type LeaseScheduleAttributes struct {
	Basis             BillingBasis
	Frequency         string // monthly | bimonthly | quarterly | quadrimonthly | semi_annually | annually
	PrepaidRentMonths int    // 0 when not configured or no first-payment row exists
	MonthlyRent       sharedDomain.Money
}

// LeaseScheduleAttributesProvider looks up the resolved cadence + first-
// payment attributes for one lease.
//
// Defined here (owner module) to avoid a forbidden owner->rental import
// in the domain layer. The production implementation lives in the rental
// infrastructure layer (rentalAdapters.LeaseScheduleAttributesAdapter) and
// is wired in bootstrap. The adapter walks the three-tier resolver
// (platform → tenant lease_defaults → per-lease settings override) and the
// rental.lease_first_payments row.
//
// When the lease has no first-payment row (legacy leases) or no resolver
// is wired, the implementation should return zero PrepaidRentMonths and
// the platform-default basis/frequency. Aggregator behaviour for a zero
// attributes value is identical to its pre-Wave-1E behaviour, so the
// provider is safe to leave unwired in test contexts.
type LeaseScheduleAttributesProvider interface {
	GetLeaseScheduleAttributes(
		ctx context.Context,
		leaseID sharedDomain.ID,
		tenantID sharedDomain.ID,
	) (LeaseScheduleAttributes, error)
}

// LeaseScheduleAttributesProviderSetter is the narrow interface the bootstrap
// uses to inject the provider into the aggregator without widening the public
// OwnerStatementAggregator interface (which is intentionally minimal — just
// Aggregate). Satisfied by *ownerStatementAggregatorImpl.
type LeaseScheduleAttributesProviderSetter interface {
	WithLeaseScheduleAttributesProvider(p LeaseScheduleAttributesProvider)
}
