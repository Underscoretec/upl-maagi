package services

import (
	"context"
	"errors"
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
	err    error
}

func (f *fakeInvoiceOutstanding) OutstandingForLease(_ context.Context, _, _ domain.ID) (domain.Money, error) {
	f.called = true
	return f.amount, f.err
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

// Move-out deductions come from the invoice ledger (one outstanding
// deduction), so a renter who owes back rent has it deducted from the deposit.
func TestSettlement_InvoiceMode_DeductsInvoiceOutstanding(t *testing.T) {
	lease := terminatedLease(rentalDomain.BillingModeInvoice, 400000)
	leaseRepo := &stubLeaseRepo{lease: lease}
	inv := &fakeInvoiceOutstanding{amount: domain.Money{Amount: 150000, Currency: "XOF"}}

	svc := NewSettlementService(leaseRepo, nil).WithInvoiceOutstandingReader(inv)

	calc, err := svc.CalculateSettlement(context.Background(), lease.GetID(), lease.TenantID, domain.NewID(), nil)
	require.NoError(t, err)
	assert.True(t, inv.called, "settlement must read the invoice ledger")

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

// A failed invoice read fails the settlement rather than showing no unpaid rent.
func TestSettlement_InvoiceMode_ReaderError_FailsTheSettlement(t *testing.T) {
	lease := terminatedLease(rentalDomain.BillingModeInvoice, 400000)
	inv := &fakeInvoiceOutstanding{err: errors.New("ledger unavailable")}
	svc := NewSettlementService(&stubLeaseRepo{lease: lease}, nil).WithInvoiceOutstandingReader(inv)

	_, err := svc.CalculateSettlement(context.Background(), lease.GetID(), lease.TenantID, domain.NewID(), nil)
	require.Error(t, err)
}

