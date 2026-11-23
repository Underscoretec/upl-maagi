package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// fakeInvoiceOutstanding is a stub InvoiceOutstandingReader for settlement tests.
type fakeInvoiceOutstanding struct {
	amount domain.Money
	called bool
}

func (f *fakeInvoiceOutstanding) OutstandingForLease(_ context.Context, _, _ domain.ID) (domain.Money, error) {
	f.called = true
	return f.amount, nil
}

// OutstandingByLeases satisfies the batched half of InvoiceOutstandingReader;
// settlement tests never exercise it, so it just mirrors the single amount.
func (f *fakeInvoiceOutstanding) OutstandingByLeases(_ context.Context, _ domain.ID, leaseIDs []domain.ID) (map[string]domain.Money, error) {
	out := make(map[string]domain.Money, len(leaseIDs))
	for _, id := range leaseIDs {
		out[id.String()] = f.amount
	}
	return out, nil
}

// settlementPayRepo returns no rent_payments (the invoice-mode reality, and a
// schedule-mode lease with nothing outstanding).
type settlementPayRepo struct{ MockRentPaymentRepository }

func (r *settlementPayRepo) FindByLease(_ context.Context, _, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	return nil, nil
}

func terminatedLease(mode rentalDomain.BillingMode, deposit int64) *rentalDomain.Lease {
	renter := domain.NewID()
	term := time.Now().UTC()
	l := &rentalDomain.Lease{
		AggregateRoot:   domain.NewAggregateRoot(domain.NewID(), domain.NewID(), domain.NewID()),
		PropertyID:      domain.NewID(),
		RenterID:        &renter,
		Status:          rentalDomain.LeaseStatusTerminated,
		TerminationDate: &term,
		SecurityDeposit: domain.Money{Amount: deposit, Currency: "XOF"},
		MonthlyRent:     domain.Money{Amount: 200000, Currency: "XOF"},
		BillingMode:     mode,
		CreatedBy:       domain.NewID(), // used as the owner placeholder by CalculateSettlement
	}
	return l
}

// IF-11 G1: an invoice-mode lease's move-out deductions come from the invoice
// ledger (single outstanding deduction), not rent_payments — so a tenant who
// owes back rent has it deducted from the deposit refund.
func TestSettlement_InvoiceMode_DeductsInvoiceOutstanding(t *testing.T) {
	lease := terminatedLease(rentalDomain.BillingModeInvoice, 400000)
	leaseRepo := &stubLeaseRepo{lease: lease}
	// rent_payments would (wrongly) yield nothing for an invoice-mode lease.
	payRepo := &settlementPayRepo{}
	inv := &fakeInvoiceOutstanding{amount: domain.Money{Amount: 150000, Currency: "XOF"}}

	svc := NewSettlementService(leaseRepo, payRepo, nil).WithInvoiceOutstandingReader(inv)

	calc, err := svc.CalculateSettlement(context.Background(), lease.GetID(), lease.TenantID, domain.NewID(), nil)
	require.NoError(t, err)
	assert.True(t, inv.called, "invoice-mode settlement must read the invoice ledger")

	// Exactly one unpaid-rent deduction, equal to the invoice outstanding.
	var unpaid int64
	found := false
	for _, d := range calc.Deductions {
		if d.Type == rentalDomain.DeductionTypeUnpaidRent {
			unpaid += d.Amount.Amount
			found = true
		}
	}
	require.True(t, found, "expected an unpaid-rent deduction from invoices")
	assert.Equal(t, int64(150000), unpaid, "deduction equals invoice outstanding")
}

// A schedule-mode lease is unaffected — the invoice reader is not consulted.
func TestSettlement_ScheduleMode_IgnoresInvoiceReader(t *testing.T) {
	lease := terminatedLease(rentalDomain.BillingModeSchedule, 400000)
	leaseRepo := &stubLeaseRepo{lease: lease}
	payRepo := &settlementPayRepo{}
	inv := &fakeInvoiceOutstanding{amount: domain.Money{Amount: 999999, Currency: "XOF"}}

	svc := NewSettlementService(leaseRepo, payRepo, nil).WithInvoiceOutstandingReader(inv)

	_, err := svc.CalculateSettlement(context.Background(), lease.GetID(), lease.TenantID, domain.NewID(), nil)
	require.NoError(t, err)
	assert.False(t, inv.called, "schedule-mode settlement must not read the invoice ledger")
}
