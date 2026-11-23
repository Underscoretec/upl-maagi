package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// fakeInvoiceOutstandingReader records whether it was consulted and returns a
// fixed amount — stands in for the financial invoice-outstanding port.
type fakeInvoiceOutstandingReader struct {
	amount       domain.Money
	called       bool
	batchCalled  int
	batchAmounts map[string]domain.Money
}

func (f *fakeInvoiceOutstandingReader) OutstandingForLease(_ context.Context, _, _ domain.ID) (domain.Money, error) {
	f.called = true
	return f.amount, nil
}

// OutstandingByLeases returns batchAmounts when set (per-lease overrides,
// keyed by lease ID string); otherwise every requested lease resolves to the
// fake's single fixed amount, matching OutstandingForLease's behaviour.
func (f *fakeInvoiceOutstandingReader) OutstandingByLeases(_ context.Context, _ domain.ID, leaseIDs []domain.ID) (map[string]domain.Money, error) {
	f.batchCalled++
	out := make(map[string]domain.Money, len(leaseIDs))
	for _, id := range leaseIDs {
		if f.batchAmounts != nil {
			if m, ok := f.batchAmounts[id.String()]; ok {
				out[id.String()] = m
				continue
			}
		}
		out[id.String()] = f.amount
	}
	return out, nil
}

func xof(amount int64) domain.Money { return domain.Money{Amount: amount, Currency: "XOF"} }

func schedulePayment(due, paid int64, status rentalDomain.PaymentStatus) *rentalDomain.RentPayment {
	return &rentalDomain.RentPayment{
		AmountDue:     xof(due),
		AmountPaid:    xof(paid),
		LateFeeAmount: xof(0),
		Status:        status,
	}
}

// invoice-mode lease with the reader wired → reads the invoice ledger, never
// touches rent_payments.
func TestLeaseArrears_InvoiceMode_UsesInvoiceReader(t *testing.T) {
	leaseID, tenantID := domain.NewID(), domain.NewID()
	leaseRepo := new(MockLeaseRepository)
	payRepo := new(MockRentPaymentRepository)
	leaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).
		Return(&rentalDomain.Lease{BillingMode: rentalDomain.BillingModeInvoice}, nil)

	reader := &fakeInvoiceOutstandingReader{amount: xof(250_000)}
	resolver := NewLeaseArrearsResolver(leaseRepo, payRepo).WithInvoiceReader(reader)

	got, err := resolver.OutstandingForLease(context.Background(), leaseID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(250_000), got.Amount)
	assert.True(t, reader.called, "invoice-mode lease must read the invoice ledger")
	payRepo.AssertNotCalled(t, "FindByLease", mock.Anything, mock.Anything, mock.Anything)
}

// schedule-mode lease → sums open rent_payments, excluding fully-paid rows.
func TestLeaseArrears_ScheduleMode_SumsOpenRentPayments(t *testing.T) {
	leaseID, tenantID := domain.NewID(), domain.NewID()
	leaseRepo := new(MockLeaseRepository)
	payRepo := new(MockRentPaymentRepository)
	leaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).
		Return(&rentalDomain.Lease{BillingMode: rentalDomain.BillingModeSchedule}, nil)
	payRepo.On("FindByLease", mock.Anything, leaseID, tenantID).Return([]*rentalDomain.RentPayment{
		schedulePayment(100_000, 30_000, rentalDomain.PaymentStatusPartial), // remaining 70_000
		schedulePayment(100_000, 100_000, rentalDomain.PaymentStatusPaid),   // remaining 0 — excluded (paid)
		schedulePayment(50_000, 0, rentalDomain.PaymentStatusOverdue),       // remaining 50_000
	}, nil)

	reader := &fakeInvoiceOutstandingReader{amount: xof(999_999)} // must be ignored
	resolver := NewLeaseArrearsResolver(leaseRepo, payRepo).WithInvoiceReader(reader)

	got, err := resolver.OutstandingForLease(context.Background(), leaseID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(120_000), got.Amount, "70k partial + 50k overdue; paid row excluded")
	assert.Equal(t, "XOF", got.Currency)
	assert.False(t, reader.called, "schedule-mode lease must not read the invoice ledger")
}

// invoice-mode lease but no reader wired (flag never on for this deployment) →
// falls back to rent_payments, identical to legacy behaviour.
func TestLeaseArrears_InvoiceMode_NoReader_FallsBackToSchedule(t *testing.T) {
	leaseID, tenantID := domain.NewID(), domain.NewID()
	leaseRepo := new(MockLeaseRepository)
	payRepo := new(MockRentPaymentRepository)
	leaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).
		Return(&rentalDomain.Lease{BillingMode: rentalDomain.BillingModeInvoice}, nil)
	payRepo.On("FindByLease", mock.Anything, leaseID, tenantID).Return([]*rentalDomain.RentPayment{
		schedulePayment(80_000, 0, rentalDomain.PaymentStatusPending),
	}, nil)

	resolver := NewLeaseArrearsResolver(leaseRepo, payRepo) // no WithInvoiceReader

	got, err := resolver.OutstandingForLease(context.Background(), leaseID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(80_000), got.Amount, "no reader → schedule fallback")
}
