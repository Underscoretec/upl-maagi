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

// LeaseArrearsResolver returns a lease's current outstanding balance from the
// correct source for its billing mode — the first IF-7 read-repointing
// primitive. An invoice-mode lease reads the invoice ledger (via the wired
// InvoiceOutstandingReader); a schedule-mode lease sums its open rent_payments.
// Per-lease routing mirrors IF-9's feeder exclusivity, so a tenant with a mix
// of leases is summed without double-counting (each lease is read once, from
// exactly one source).
//
// Fallback: when no invoice reader is wired (e.g. the flag was never on for
// this deployment), every lease resolves from rent_payments — identical to
// today's behaviour.
type LeaseArrearsResolver struct {
	leases   rentalDomain.LeaseRepository
	payments rentalDomain.RentPaymentRepository
	invoices InvoiceOutstandingReader // optional; nil → always schedule-mode
}

// NewLeaseArrearsResolver wires the resolver with the rental repositories it
// needs. Call WithInvoiceReader to enable invoice-mode routing.
func NewLeaseArrearsResolver(leases rentalDomain.LeaseRepository, payments rentalDomain.RentPaymentRepository) *LeaseArrearsResolver {
	return &LeaseArrearsResolver{leases: leases, payments: payments}
}

// WithInvoiceReader wires the invoice-native outstanding reader (IF-7). Nil-safe.
func (r *LeaseArrearsResolver) WithInvoiceReader(inv InvoiceOutstandingReader) *LeaseArrearsResolver {
	r.invoices = inv
	return r
}

// OutstandingForLease returns the lease's outstanding balance from the source
// its billing mode designates.
func (r *LeaseArrearsResolver) OutstandingForLease(ctx context.Context, leaseID, tenantID domain.ID) (domain.Money, error) {
	lease, err := r.leases.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return domain.Money{}, err
	}
	if lease.BillingMode == rentalDomain.BillingModeInvoice && r.invoices != nil {
		return r.invoices.OutstandingForLease(ctx, leaseID, tenantID)
	}
	return r.scheduleOutstanding(ctx, leaseID, tenantID)
}

// OutstandingForLeases batches OutstandingForLease over a whole set of
// already-loaded leases, routing each by the SAME billing-mode rule
// OutstandingForLease applies (invoice-mode + a wired reader → the invoice
// ledger; otherwise → rent_payments) — but without the per-lease
// GetByIDWithTenant refetch OutstandingForLease does, since callers here
// already hold the Lease. Invoice-mode leases resolve in ONE batched call to
// the wired InvoiceOutstandingReader; any schedule-mode (legacy) leases in
// the set still resolve one-by-one via scheduleOutstanding (small N in
// practice — invoice-mode is the default for new leases). The N+1 fix for
// the renter-statements List() seam (RenterStatementSource.List) — see
// docs/proposals/agency/renter-statements-and-document-culture.md.
func (r *LeaseArrearsResolver) OutstandingForLeases(ctx context.Context, tenantID domain.ID, leases []*rentalDomain.Lease) (map[string]domain.Money, error) {
	out := make(map[string]domain.Money, len(leases))
	var invoiceLeaseIDs []domain.ID
	for _, lease := range leases {
		if lease == nil {
			continue
		}
		if lease.BillingMode == rentalDomain.BillingModeInvoice && r.invoices != nil {
			invoiceLeaseIDs = append(invoiceLeaseIDs, lease.ID)
			continue
		}
		m, err := r.scheduleOutstanding(ctx, lease.ID, tenantID)
		if err != nil {
			return nil, err
		}
		out[lease.ID.String()] = m
	}

	if len(invoiceLeaseIDs) > 0 {
		batch, err := r.invoices.OutstandingByLeases(ctx, tenantID, invoiceLeaseIDs)
		if err != nil {
			return nil, err
		}
		for _, id := range invoiceLeaseIDs {
			if m, ok := batch[id.String()]; ok {
				out[id.String()] = m
			} else {
				// No billed invoices yet for this lease — zero, matching
				// OutstandingForLease's COALESCE default for the same case.
				out[id.String()] = domain.Money{}
			}
		}
	}

	return out, nil
}

// scheduleOutstanding sums the still-owed balance of a lease's open
// (pending / overdue / partial) rent_payments rows — the legacy schedule-mode
// source.
func (r *LeaseArrearsResolver) scheduleOutstanding(ctx context.Context, leaseID, tenantID domain.ID) (domain.Money, error) {
	payments, err := r.payments.FindByLease(ctx, leaseID, tenantID)
	if err != nil {
		return domain.Money{}, err
	}
	var total int64
	currency := ""
	for _, p := range payments {
		switch p.Status {
		case rentalDomain.PaymentStatusPending, rentalDomain.PaymentStatusOverdue, rentalDomain.PaymentStatusPartial:
			total += p.GetRemainingBalance().Amount
			if currency == "" {
				currency = p.AmountDue.Currency
			}
		}
	}
	return domain.Money{Amount: total, Currency: currency}, nil
}
