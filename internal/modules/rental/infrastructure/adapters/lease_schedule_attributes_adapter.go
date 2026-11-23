package adapters

import (
	"context"

	ownerAggregator "maagi/internal/modules/owner/application/services/aggregator"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// LeaseScheduleAttributesAdapter implements the owner-side
// LeaseScheduleAttributesProvider port. The aggregator uses it to:
//
//   - decide per-cadence period attribution (Basis + Frequency from the
//     lease's resolved PaymentProfile, sourced from lease.Settings)
//   - emit synthetic recovered-rent rows for prepaid months baked into the
//     first-payment artefact (Design A: read from the lease's first-payment
//     rent_payments row's line_items, counting Kind="prepaid_rent" entries)
//
// Returns a zero-value LeaseScheduleAttributes (no error) when the lease has
// no first-payment row OR cannot be loaded — the aggregator treats that as
// "skip synthetic rows", which is the safe default for legacy leases.
type LeaseScheduleAttributesAdapter struct {
	leaseRepo   rentalDomain.LeaseRepository
	paymentRepo rentalDomain.RentPaymentRepository
	// profileResolver resolves the lease's full L0→L1→L2→L3 cadence (C3.5-safe). When wired, Basis +
	// Frequency come from it (so a default-matching lease — nil Settings post-column-drop — still resolves
	// the tenant's default) instead of reading lease.Settings raw. Optional; nil → the legacy raw read.
	profileResolver leaseProfileResolver
}

// leaseProfileResolver is the narrow slice of the rental effective-profile resolver this infra adapter
// needs — kept local so the adapter doesn't import the application-services package.
type leaseProfileResolver interface {
	ResolveForLease(ctx context.Context, lease *rentalDomain.Lease) rentalDomain.PaymentProfile
}

// NewLeaseScheduleAttributesAdapter constructs the adapter. Both repos are
// required for the adapter to do useful work.
func NewLeaseScheduleAttributesAdapter(
	leaseRepo rentalDomain.LeaseRepository,
	paymentRepo rentalDomain.RentPaymentRepository,
) *LeaseScheduleAttributesAdapter {
	return &LeaseScheduleAttributesAdapter{
		leaseRepo:   leaseRepo,
		paymentRepo: paymentRepo,
	}
}

// WithProfileResolver wires the C3.5-safe full-ladder cadence resolver. Nil-safe; returns the receiver.
func (a *LeaseScheduleAttributesAdapter) WithProfileResolver(r leaseProfileResolver) *LeaseScheduleAttributesAdapter {
	a.profileResolver = r
	return a
}

// GetLeaseScheduleAttributes implements LeaseScheduleAttributesProvider.
//
// Basis + Frequency are pulled from the lease's sparse Settings override
// (when present). PrepaidRentMonths + MonthlyRent are derived from the
// first-payment rent_payments row's line_items: each line with
// Kind="prepaid_rent" counts as one prepaid month, and its UnitPrice is the
// monthly rent at first-payment time (which may differ from lease.MonthlyRent
// if the operator later updated it).
func (a *LeaseScheduleAttributesAdapter) GetLeaseScheduleAttributes(
	ctx context.Context,
	leaseID domain.ID,
	tenantID domain.ID,
) (ownerAggregator.LeaseScheduleAttributes, error) {
	lease, err := a.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil || lease == nil {
		return ownerAggregator.LeaseScheduleAttributes{}, nil
	}

	attrs := ownerAggregator.LeaseScheduleAttributes{
		MonthlyRent: lease.MonthlyRent,
	}
	if a.profileResolver != nil {
		// Full-ladder resolve: a default-matching lease (nil Settings post-C3.5) still gets its tenant's
		// L0→L2 cadence instead of an empty basis/frequency.
		p := a.profileResolver.ResolveForLease(ctx, lease)
		attrs.Basis = ownerAggregator.BillingBasis(p.Basis)
		attrs.Frequency = string(p.Frequency)
	} else if lease.Settings != nil && lease.Settings.PaymentProfile != nil {
		attrs.Basis = ownerAggregator.BillingBasis(lease.Settings.PaymentProfile.Basis)
		attrs.Frequency = string(lease.Settings.PaymentProfile.Frequency)
	}

	if a.paymentRepo != nil {
		fp, fpErr := a.paymentRepo.FindFirstPaymentByLease(ctx, leaseID, tenantID)
		if fpErr == nil && fp != nil {
			items, decodeErr := fp.DecodeLineItems()
			if decodeErr == nil {
				prepaidCount := 0
				for _, it := range items {
					if it.Kind == "prepaid_rent" {
						prepaidCount++
						if attrs.MonthlyRent.Amount == 0 && it.UnitPrice > 0 {
							attrs.MonthlyRent = domain.Money{Amount: it.UnitPrice, Currency: fp.AmountDue.Currency}
						}
					}
				}
				attrs.PrepaidRentMonths = prepaidCount
			}
		}
	}

	return attrs, nil
}
