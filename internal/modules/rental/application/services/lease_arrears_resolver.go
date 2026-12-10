package services

import (
	"context"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// InvoiceOutstandingReader returns a lease's invoice-native outstanding balance
// (Σ outstanding on its billed invoices). Wired in bootstrap to the financial
// invoice repository so this module stays free of a financial import (IF-7).
type InvoiceOutstandingReader interface {
	OutstandingForLease(ctx context.Context, leaseID, tenantID domain.ID) (domain.Money, error)

	// OutstandingByLeases is the batched form of OutstandingForLease: one
	// round trip's worth of outstanding totals for a SET of invoice-mode
	// leases, keyed by lease ID string. A lease absent from the result has
	// zero billed invoices. Backs OutstandingForLeases (the renter-statements
	// List() seam's N+1 fix) — see also financial InvoiceRepository.OutstandingByLeases.
	OutstandingByLeases(ctx context.Context, tenantID domain.ID, leaseIDs []domain.ID) (map[string]domain.Money, error)
}

// LeaseArrearsResolver returns a lease's current outstanding balance: the sum
// outstanding on its billed invoices.
type LeaseArrearsResolver struct {
	leases   rentalDomain.LeaseRepository
	invoices InvoiceOutstandingReader
}

// NewLeaseArrearsResolver wires the resolver. Call WithInvoiceReader to give
// it its source; without one every lookup fails.
func NewLeaseArrearsResolver(leases rentalDomain.LeaseRepository) *LeaseArrearsResolver {
	return &LeaseArrearsResolver{leases: leases}
}

// WithInvoiceReader wires the invoice outstanding reader.
func (r *LeaseArrearsResolver) WithInvoiceReader(inv InvoiceOutstandingReader) *LeaseArrearsResolver {
	r.invoices = inv
	return r
}

// OutstandingForLease returns the lease's outstanding balance.
func (r *LeaseArrearsResolver) OutstandingForLease(ctx context.Context, leaseID, tenantID domain.ID) (domain.Money, error) {
	if r.invoices == nil {
		return domain.Money{}, ErrLeasePaymentsUnavailable
	}
	return r.invoices.OutstandingForLease(ctx, leaseID, tenantID)
}

// OutstandingForLeases batches OutstandingForLease over a set of
// already-loaded leases in one call to the invoice reader (the N+1 fix for
// the renter-statements List() seam). A lease with no billed invoices is zero.
func (r *LeaseArrearsResolver) OutstandingForLeases(ctx context.Context, tenantID domain.ID, leases []*rentalDomain.Lease) (map[string]domain.Money, error) {
	if r.invoices == nil {
		return nil, ErrLeasePaymentsUnavailable
	}
	ids := make([]domain.ID, 0, len(leases))
	for _, lease := range leases {
		if lease != nil {
			ids = append(ids, lease.ID)
		}
	}
	out := make(map[string]domain.Money, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	batch, err := r.invoices.OutstandingByLeases(ctx, tenantID, ids)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		out[id.String()] = batch[id.String()]
	}
	return out, nil
}
