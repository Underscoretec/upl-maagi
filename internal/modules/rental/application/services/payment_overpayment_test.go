package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Test fixtures use the same MockRentPaymentRepository + MockLeaseRepository
// already shipped in services/test_mocks.go.

func newBoundRow(periodIdx int, amountDue, amountPaid int64) *rentalDomain.RentPayment {
	idx := periodIdx
	id := sharedDomain.NewID()
	tenantID := sharedDomain.MustParseID("11111111-1111-1111-1111-111111111111")
	leaseID := sharedDomain.MustParseID("33333333-3333-3333-3333-333333333333")
	return &rentalDomain.RentPayment{
		AggregateRoot: sharedDomain.AggregateRoot{
			Entity: sharedDomain.Entity{ID: id, TenantID: tenantID},
		},
		LeaseID:     leaseID,
		PaymentKind: rentalDomain.PaymentKindRecurring,
		PeriodIndex: &idx,
		AmountDue:   sharedDomain.Money{Amount: amountDue, Currency: "XOF"},
		AmountPaid:  sharedDomain.Money{Amount: amountPaid, Currency: "XOF"},
		Status:      rentalDomain.PaymentStatusPending,
		DueDate:     time.Date(2025, time.March, 5, 0, 0, 0, 0, time.UTC),
	}
}

func newLease() *rentalDomain.Lease {
	tenantID := sharedDomain.MustParseID("11111111-1111-1111-1111-111111111111")
	leaseID := sharedDomain.MustParseID("33333333-3333-3333-3333-333333333333")
	return &rentalDomain.Lease{
		AggregateRoot: sharedDomain.AggregateRoot{
			Entity: sharedDomain.Entity{ID: leaseID, TenantID: tenantID},
		},
		StartDate:   time.Date(2025, time.January, 5, 0, 0, 0, 0, time.UTC),
		MonthlyRent: sharedDomain.Money{Amount: 150000, Currency: "XOF"},
	}
}

// TestProcessPaymentWithOverpayment_EmptyPolicy_DelegatesToLegacy — when
// the policy is empty, the new method delegates to the legacy ProcessPayment
// and returns a split response with no overflow. Backward-compatible path.
func TestProcessPaymentWithOverpayment_EmptyPolicy_DelegatesToLegacy(t *testing.T) {
	row := newBoundRow(3, 150000, 0)
	tenantID := row.TenantID

	payRepo := &services.MockRentPaymentRepository{}
	payRepo.On("GetByIDWithTenant", mock.Anything, row.ID, tenantID).Return(row, nil)
	payRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	leaseRepo := &services.MockLeaseRepository{}

	svc := services.NewPaymentService(payRepo, leaseRepo)
	resp, err := svc.ProcessPaymentWithOverpayment(context.Background(),
		services.ProcessPaymentRequest{
			PaymentID:     row.ID,
			AmountPaid:    sharedDomain.Money{Amount: 150000, Currency: "XOF"},
			PaymentMethod: "cash",
			TransactionID: "TX-1",
			// OverpaymentPolicy intentionally empty
		}, tenantID, sharedDomain.NewID())
	if err != nil {
		t.Fatalf("ProcessPaymentWithOverpayment: %v", err)
	}
	if resp.BoundPayment == nil {
		t.Fatal("BoundPayment should be populated")
	}
	if resp.OverflowPayment != nil {
		t.Errorf("OverflowPayment should be nil for legacy delegation, got %+v", resp.OverflowPayment)
	}
	if resp.OverflowAmount.Amount != 0 {
		t.Errorf("OverflowAmount should be zero, got %d", resp.OverflowAmount.Amount)
	}
}

// TestProcessPaymentWithOverpayment_InvalidPolicy_Rejects — unknown policy
// value is rejected before any service-layer work happens.
func TestProcessPaymentWithOverpayment_InvalidPolicy_Rejects(t *testing.T) {
	svc := services.NewPaymentService(&services.MockRentPaymentRepository{}, &services.MockLeaseRepository{})
	_, err := svc.ProcessPaymentWithOverpayment(context.Background(),
		services.ProcessPaymentRequest{
			PaymentID:         sharedDomain.NewID(),
			AmountPaid:        sharedDomain.Money{Amount: 1, Currency: "XOF"},
			PaymentMethod:     "cash",
			TransactionID:     "TX-X",
			OverpaymentPolicy: "refund-the-renter",
		}, sharedDomain.NewID(), sharedDomain.NewID())
	if err == nil {
		t.Fatal("expected error for invalid policy, got nil")
	}
}

// TestProcessPaymentWithOverpayment_AmountFitsRemaining_NoSplit — when the
// receipt fits within the row's remaining balance, no split happens even
// when policy is set.
func TestProcessPaymentWithOverpayment_AmountFitsRemaining_NoSplit(t *testing.T) {
	row := newBoundRow(3, 150000, 50000) // 100k remaining
	tenantID := row.TenantID

	payRepo := &services.MockRentPaymentRepository{}
	payRepo.On("GetByIDWithTenant", mock.Anything, row.ID, tenantID).Return(row, nil)
	payRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	leaseRepo := &services.MockLeaseRepository{}

	svc := services.NewPaymentService(payRepo, leaseRepo)
	resp, err := svc.ProcessPaymentWithOverpayment(context.Background(),
		services.ProcessPaymentRequest{
			PaymentID:         row.ID,
			AmountPaid:        sharedDomain.Money{Amount: 75000, Currency: "XOF"}, // < 100k remaining
			PaymentMethod:     "cash",
			TransactionID:     "TX-FITS",
			OverpaymentPolicy: rentalDomain.PolicyApplyToNext,
		}, tenantID, sharedDomain.NewID())
	if err != nil {
		t.Fatalf("ProcessPaymentWithOverpayment: %v", err)
	}
	if resp.OverflowPayment != nil {
		t.Errorf("no split expected when amount fits; got OverflowPayment=%+v", resp.OverflowPayment)
	}
	if resp.OverflowAmount.Amount != 0 {
		t.Errorf("OverflowAmount should be zero, got %d", resp.OverflowAmount.Amount)
	}
	if resp.Policy != rentalDomain.PolicyApplyToNext {
		t.Errorf("Policy = %q, want apply-to-next", resp.Policy)
	}
}

// TestProcessPaymentWithOverpayment_HoldAsCredit — receipt > remaining,
// policy is hold-as-credit: bound row gets the remaining, lease balance
// accumulates the excess, no overflow row.
func TestProcessPaymentWithOverpayment_HoldAsCredit(t *testing.T) {
	row := newBoundRow(3, 150000, 0) // 150k remaining
	lease := newLease()
	tenantID := row.TenantID

	payRepo := &services.MockRentPaymentRepository{}
	payRepo.On("GetByIDWithTenant", mock.Anything, row.ID, tenantID).Return(row, nil)
	payRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	leaseRepo := &services.MockLeaseRepository{}
	leaseRepo.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)
	leaseRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	svc := services.NewPaymentService(payRepo, leaseRepo)
	resp, err := svc.ProcessPaymentWithOverpayment(context.Background(),
		services.ProcessPaymentRequest{
			PaymentID:         row.ID,
			AmountPaid:        sharedDomain.Money{Amount: 200000, Currency: "XOF"}, // 50k excess
			PaymentMethod:     "cash",
			TransactionID:     "TX-CREDIT",
			OverpaymentPolicy: rentalDomain.PolicyHoldAsCredit,
		}, tenantID, sharedDomain.NewID())
	if err != nil {
		t.Fatalf("ProcessPaymentWithOverpayment: %v", err)
	}
	if resp.OverflowAmount.Amount != 50000 {
		t.Errorf("OverflowAmount = %d, want 50000", resp.OverflowAmount.Amount)
	}
	if resp.CreditBalanceAfter == nil {
		t.Fatal("CreditBalanceAfter should be populated for hold-as-credit")
	}
	if resp.CreditBalanceAfter.Amount.Amount != 50000 {
		t.Errorf("CreditBalanceAfter.Amount = %d, want 50000", resp.CreditBalanceAfter.Amount.Amount)
	}
	if resp.Policy != rentalDomain.PolicyHoldAsCredit {
		t.Errorf("Policy = %q, want hold-as-credit", resp.Policy)
	}
}

// TestProcessPaymentWithOverpayment_ApplyToNext_FallsBackToCredit — receipt
// > remaining, policy is apply-to-next, no next-period row exists AND no
// bootstrapper is wired: silently falls back to hold-as-credit.
func TestProcessPaymentWithOverpayment_ApplyToNext_FallsBackToCredit(t *testing.T) {
	row := newBoundRow(3, 150000, 0)
	lease := newLease()
	tenantID := row.TenantID

	payRepo := &services.MockRentPaymentRepository{}
	payRepo.On("GetByIDWithTenant", mock.Anything, row.ID, tenantID).Return(row, nil)
	payRepo.On("Update", mock.Anything, mock.Anything).Return(nil)
	// FindRecurringByIndex returns nil for the next period (period 4).
	payRepo.On("FindRecurringByIndex",
		mock.Anything, row.LeaseID, 4, "XOF",
		mock.Anything, tenantID).Return(nil, nil)

	leaseRepo := &services.MockLeaseRepository{}
	leaseRepo.On("GetByIDWithTenant", mock.Anything, lease.ID, tenantID).Return(lease, nil)
	leaseRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	// Bootstrapper is NOT wired (WithBootstrapper not called)
	svc := services.NewPaymentService(payRepo, leaseRepo)
	resp, err := svc.ProcessPaymentWithOverpayment(context.Background(),
		services.ProcessPaymentRequest{
			PaymentID:         row.ID,
			AmountPaid:        sharedDomain.Money{Amount: 200000, Currency: "XOF"},
			PaymentMethod:     "cash",
			TransactionID:     "TX-FALLBACK",
			OverpaymentPolicy: rentalDomain.PolicyApplyToNext,
		}, tenantID, sharedDomain.NewID())
	if err != nil {
		t.Fatalf("ProcessPaymentWithOverpayment: %v", err)
	}
	if resp.OverflowPayment != nil {
		t.Errorf("OverflowPayment should be nil after fallback to credit, got %+v", resp.OverflowPayment)
	}
	if resp.CreditBalanceAfter == nil {
		t.Fatal("CreditBalanceAfter should be populated after fallback")
	}
	if resp.CreditBalanceAfter.Amount.Amount != 50000 {
		t.Errorf("CreditBalanceAfter.Amount = %d, want 50000", resp.CreditBalanceAfter.Amount.Amount)
	}
	// Policy reflects the fallback target so the FE renders the credit toast.
	if resp.Policy != rentalDomain.PolicyHoldAsCredit {
		t.Errorf("Policy after fallback should be hold-as-credit, got %q", resp.Policy)
	}
}

// TestProcessPaymentWithOverpayment_ApplyToNext_FindsExistingNextRow — when
// a next-period row exists, the matcher binds the excess to it directly
// without invoking the bootstrapper. Verifies the find-first short-circuit.
func TestProcessPaymentWithOverpayment_ApplyToNext_FindsExistingNextRow(t *testing.T) {
	row := newBoundRow(3, 150000, 0)
	nextRow := newBoundRow(4, 150000, 0)
	tenantID := row.TenantID

	payRepo := &services.MockRentPaymentRepository{}
	// GetByIDWithTenant is called multiple times (my code + ProcessPayment's
	// internal load). Differentiate by row ID.
	payRepo.On("GetByIDWithTenant", mock.Anything, row.ID, tenantID).Return(row, nil)
	payRepo.On("GetByIDWithTenant", mock.Anything, nextRow.ID, tenantID).Return(nextRow, nil)
	payRepo.On("FindRecurringByIndex",
		mock.Anything, row.LeaseID, 4, "XOF",
		mock.Anything, tenantID).Return(nextRow, nil)
	payRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

	leaseRepo := &services.MockLeaseRepository{}

	svc := services.NewPaymentService(payRepo, leaseRepo)
	resp, err := svc.ProcessPaymentWithOverpayment(context.Background(),
		services.ProcessPaymentRequest{
			PaymentID:         row.ID,
			AmountPaid:        sharedDomain.Money{Amount: 200000, Currency: "XOF"},
			PaymentMethod:     "cash",
			TransactionID:     "TX-NEXT",
			OverpaymentPolicy: rentalDomain.PolicyApplyToNext,
		}, tenantID, sharedDomain.NewID())
	if err != nil {
		t.Fatalf("ProcessPaymentWithOverpayment: %v", err)
	}
	if resp.OverflowPayment == nil {
		t.Fatal("OverflowPayment should be populated when next row exists")
	}
	if resp.OverflowPayment.ID != nextRow.ID {
		t.Errorf("OverflowPayment.ID = %s, want %s", resp.OverflowPayment.ID, nextRow.ID)
	}
	if resp.OverflowAmount.Amount != 50000 {
		t.Errorf("OverflowAmount = %d, want 50000", resp.OverflowAmount.Amount)
	}
	if resp.Policy != rentalDomain.PolicyApplyToNext {
		t.Errorf("Policy = %q, want apply-to-next", resp.Policy)
	}
}
