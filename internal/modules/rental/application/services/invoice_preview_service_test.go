package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

func TestLeaseService_GetLeaseMonthlyInvoicePreview_ComputesRentAndFees(t *testing.T) {
	ctx := context.Background()
	leaseRepo := new(MockLeaseRepository)
	paymentRepo := new(MockRentPaymentRepository)
	renterRepo := new(MockRenterProfileRepository)
	maintenanceRepo := new(MockMaintenanceRequestRepository)
	svc := NewLeaseService(leaseRepo, paymentRepo, renterRepo, nil, nil, nil).
		WithMaintenanceRequestRepository(maintenanceRepo)

	tenantID := domain.NewID()
	userID := domain.NewID()
	propertyID := domain.NewID()
	unitID := domain.NewID()
	renterID := domain.NewID()

	leaseTerms := rentalDomain.NewLeaseTerms()
	leaseTerms.PaymentDay = 5
	lease, err := rentalDomain.NewLease(
		context.Background(),
		propertyID,
		&renterID,
		tenantID,
		userID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		domain.Money{Amount: 0, Currency: "XOF"},
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		leaseTerms,
		nil,
		nil,
	)
	assert.NoError(t, err)
	lease.UnitID = &unitID

	lease.RentalConditions.Fees.RecurringFees = []rentalDomain.RentalFee{
		{Name: "Maintenance", Amount: domain.Money{Amount: 25000, Currency: "XOF"}, FeeType: rentalDomain.FeeTypeRecurring, Frequency: rentalDomain.RecurringFrequencyMonthly},
	}
	parking := domain.Money{Amount: 20000, Currency: "XOF"}
	lease.RentalConditions.ParkingFee = &parking
	lease.RentalConditions.AmenityFees = []rentalDomain.AmenityFee{
		{Name: "Gym", Amount: domain.Money{Amount: 10000, Currency: "XOF"}, Frequency: "monthly"},
	}

	leaseRepo.On("GetByIDWithTenant", ctx, lease.ID, tenantID).Return(lease, nil)
	paymentRepo.On("FindByLease", ctx, lease.ID, tenantID).Return([]*rentalDomain.RentPayment{}, nil)

	maintenanceReq := &maintenanceDomain.MaintenanceRequest{
		PropertyID:     propertyID,
		UnitID:         &unitID,
		Title:          "Plumbing repair",
		CostAllocation: maintenanceDomain.CostAllocationTenant,
		ActualCost:     &domain.Money{Amount: 15000, Currency: "XOF"},
	}
	maintenanceRepo.
		On("FindCompletedInRange", ctx, mock.Anything, mock.Anything, tenantID).
		Return([]*maintenanceDomain.MaintenanceRequest{maintenanceReq}, nil)

	preview, err := svc.GetLeaseMonthlyInvoicePreview(ctx, lease.ID, time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), tenantID)
	assert.NoError(t, err)
	assert.Equal(t, "2026-02", preview.Month)
	assert.Equal(t, "XOF", preview.Currency)
	assert.Equal(t, time.Date(2026, 2, 5, 0, 0, 0, 0, time.UTC), preview.DueDate)

	// Bug #443: The rent line must use MonthlyRent (base rent only), NOT CalculateMonthlyPayment
	// (which includes recurring fees). Fees are added as separate line items.
	// Expected: rent(500k) + maintenance fee(25k) + parking(20k) + gym(10k) + maintenance charge(15k)
	assert.Len(t, preview.Items, 5, "expect 5 line items: rent + 3 fees + 1 maintenance charge")

	// Verify the rent line uses base rent, not total monthly charges
	rentItem := preview.Items[0]
	assert.Equal(t, "rent", rentItem.Category)
	assert.Equal(t, int64(500000), rentItem.UnitPrice.Amount, "rent line should be base rent (500,000), not total charges (555,000)")

	// Verify total = base rent + all fees + maintenance (no double counting)
	expectedTotal := int64(500000 + 25000 + 20000 + 10000 + 15000)
	assert.Equal(t, expectedTotal, preview.TotalAmount.Amount,
		"total should be 570,000 (no double-counted fees), got %d", preview.TotalAmount.Amount)
}

// TestLeaseService_InvoicePreview_NoRecurringFees verifies the preview works correctly
// when a lease has no recurring fees (base case — no double-counting possible).
func TestLeaseService_InvoicePreview_NoRecurringFees(t *testing.T) {
	ctx := context.Background()
	leaseRepo := new(MockLeaseRepository)
	paymentRepo := new(MockRentPaymentRepository)
	renterRepo := new(MockRenterProfileRepository)
	maintenanceRepo := new(MockMaintenanceRequestRepository)
	svc := NewLeaseService(leaseRepo, paymentRepo, renterRepo, nil, nil, nil).
		WithMaintenanceRequestRepository(maintenanceRepo)

	tenantID := domain.NewID()
	userID := domain.NewID()
	propertyID := domain.NewID()
	renterID := domain.NewID()

	leaseTerms := rentalDomain.NewLeaseTerms()
	leaseTerms.PaymentDay = 1
	lease, err := rentalDomain.NewLease(
		context.Background(),
		propertyID,
		&renterID,
		tenantID,
		userID,
		domain.Money{Amount: 675000, Currency: "XOF"},
		domain.Money{Amount: 0, Currency: "XOF"},
		time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		leaseTerms,
		nil,
		nil,
	)
	assert.NoError(t, err)

	leaseRepo.On("GetByIDWithTenant", ctx, lease.ID, tenantID).Return(lease, nil)
	paymentRepo.On("FindByLease", ctx, lease.ID, tenantID).Return([]*rentalDomain.RentPayment{}, nil)
	maintenanceRepo.On("FindCompletedInRange", ctx, mock.Anything, mock.Anything, tenantID).
		Return([]*maintenanceDomain.MaintenanceRequest{}, nil)

	preview, err := svc.GetLeaseMonthlyInvoicePreview(ctx, lease.ID, time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC), tenantID)
	assert.NoError(t, err)
	assert.Len(t, preview.Items, 1, "only rent line, no fees")
	assert.Equal(t, int64(675000), preview.Items[0].UnitPrice.Amount)
	assert.Equal(t, int64(675000), preview.TotalAmount.Amount)
}

// TestLeaseService_InvoicePreview_Bug443_Reproduction reproduces the exact bug from issue #443:
// lease with base rent 675,000 + 15,000 maintenance fee shows total 705,000 instead of 690,000.
func TestLeaseService_InvoicePreview_Bug443_Reproduction(t *testing.T) {
	ctx := context.Background()
	leaseRepo := new(MockLeaseRepository)
	paymentRepo := new(MockRentPaymentRepository)
	renterRepo := new(MockRenterProfileRepository)
	maintenanceRepo := new(MockMaintenanceRequestRepository)
	svc := NewLeaseService(leaseRepo, paymentRepo, renterRepo, nil, nil, nil).
		WithMaintenanceRequestRepository(maintenanceRepo)

	tenantID := domain.NewID()
	userID := domain.NewID()
	propertyID := domain.NewID()
	renterID := domain.NewID()

	leaseTerms := rentalDomain.NewLeaseTerms()
	leaseTerms.PaymentDay = 1
	lease, err := rentalDomain.NewLease(
		context.Background(),
		propertyID,
		&renterID,
		tenantID,
		userID,
		domain.Money{Amount: 675000, Currency: "XOF"}, // base rent: 675,000
		domain.Money{Amount: 0, Currency: "XOF"},
		time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		leaseTerms,
		nil,
		nil,
	)
	assert.NoError(t, err)

	// 15,000 XOF monthly maintenance fee
	lease.RentalConditions.Fees.RecurringFees = []rentalDomain.RentalFee{
		{Name: "Maintenance", Amount: domain.Money{Amount: 15000, Currency: "XOF"}, FeeType: rentalDomain.FeeTypeRecurring, Frequency: rentalDomain.RecurringFrequencyMonthly},
	}

	leaseRepo.On("GetByIDWithTenant", ctx, lease.ID, tenantID).Return(lease, nil)
	paymentRepo.On("FindByLease", ctx, lease.ID, tenantID).Return([]*rentalDomain.RentPayment{}, nil)
	maintenanceRepo.On("FindCompletedInRange", ctx, mock.Anything, mock.Anything, tenantID).
		Return([]*maintenanceDomain.MaintenanceRequest{}, nil)

	preview, err := svc.GetLeaseMonthlyInvoicePreview(ctx, lease.ID, time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC), tenantID)
	assert.NoError(t, err)

	// Should be 2 items: rent line (675,000) + maintenance fee (15,000)
	assert.Len(t, preview.Items, 2, "expect rent + maintenance fee as separate lines")

	// Rent line must be BASE rent only
	assert.Equal(t, int64(675000), preview.Items[0].UnitPrice.Amount,
		"BUG #443: rent line is %d but should be 675,000 (base rent only)", preview.Items[0].UnitPrice.Amount)

	// Total must be 690,000 (not 705,000)
	assert.Equal(t, int64(690000), preview.TotalAmount.Amount,
		"BUG #443: total is %d but should be 690,000 (675k rent + 15k fee)", preview.TotalAmount.Amount)
}

// buildTestLease is a helper that creates a simple lease for preview tests.
func buildTestLease(t *testing.T, tenantID, propertyID, renterID domain.ID, baseRent int64) *rentalDomain.Lease {
	t.Helper()
	leaseTerms := rentalDomain.NewLeaseTerms()
	leaseTerms.PaymentDay = 1
	lease, err := rentalDomain.NewLease(
		context.Background(),
		propertyID,
		&renterID,
		tenantID,
		domain.NewID(),
		domain.Money{Amount: baseRent, Currency: "XOF"},
		domain.Money{Amount: 0, Currency: "XOF"},
		time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
		leaseTerms,
		nil,
		nil,
	)
	assert.NoError(t, err)
	return lease
}

// TestLeaseService_InvoicePreview_WithArrears verifies that overdue payments create an
// arrears line item with the correct sum and that the rent line remains the base rent.
func TestLeaseService_InvoicePreview_WithArrears(t *testing.T) {
	ctx := context.Background()
	leaseRepo := new(MockLeaseRepository)
	paymentRepo := new(MockRentPaymentRepository)
	renterRepo := new(MockRenterProfileRepository)
	maintenanceRepo := new(MockMaintenanceRequestRepository)
	svc := NewLeaseService(leaseRepo, paymentRepo, renterRepo, nil, nil, nil).
		WithMaintenanceRequestRepository(maintenanceRepo)

	tenantID := domain.NewID()
	propertyID := domain.NewID()
	renterID := domain.NewID()

	lease := buildTestLease(t, tenantID, propertyID, renterID, 500000)

	// Two overdue payments before the billing month
	jan := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	feb := time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)
	billingMonth := time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC)

	p1 := &rentalDomain.RentPayment{
		DueDate:    jan,
		AmountDue:  domain.Money{Amount: 500000, Currency: "XOF"},
		AmountPaid: domain.Money{Amount: 0, Currency: "XOF"},
		Status:     rentalDomain.PaymentStatusOverdue,
	}
	p2 := &rentalDomain.RentPayment{
		DueDate:    feb,
		AmountDue:  domain.Money{Amount: 500000, Currency: "XOF"},
		AmountPaid: domain.Money{Amount: 200000, Currency: "XOF"}, // partially paid
		Status:     rentalDomain.PaymentStatusOverdue,
	}

	leaseRepo.On("GetByIDWithTenant", ctx, lease.ID, tenantID).Return(lease, nil)
	paymentRepo.On("FindByLease", ctx, lease.ID, tenantID).Return([]*rentalDomain.RentPayment{p1, p2}, nil)
	maintenanceRepo.On("FindCompletedInRange", ctx, mock.Anything, mock.Anything, tenantID).
		Return([]*maintenanceDomain.MaintenanceRequest{}, nil)

	preview, err := svc.GetLeaseMonthlyInvoicePreview(ctx, lease.ID, billingMonth, tenantID)
	assert.NoError(t, err)

	// Expect: arrears line + rent line = 2 items
	assert.Len(t, preview.Items, 2, "expect arrears line + rent line")

	// First item is arrears
	arrearsItem := preview.Items[0]
	assert.Equal(t, "arrears", arrearsItem.Category)
	// arrears = 500000 (p1 fully unpaid) + 300000 (p2 partial: 500k - 200k)
	assert.Equal(t, int64(800000), arrearsItem.UnitPrice.Amount, "arrears should sum p1 + p2 unpaid")
	assert.Equal(t, int64(800000), preview.ArrearsAmount.Amount)

	// Second item is current rent (base rent only)
	rentItem := preview.Items[1]
	assert.Equal(t, "rent", rentItem.Category)
	assert.Equal(t, int64(500000), rentItem.UnitPrice.Amount)

	// Total = arrears + rent
	assert.Equal(t, int64(1300000), preview.TotalAmount.Amount)
}

// TestLeaseService_InvoicePreview_WithPenalties verifies that late fees on payments
// produce a penalty line item.
func TestLeaseService_InvoicePreview_WithPenalties(t *testing.T) {
	ctx := context.Background()
	leaseRepo := new(MockLeaseRepository)
	paymentRepo := new(MockRentPaymentRepository)
	renterRepo := new(MockRenterProfileRepository)
	maintenanceRepo := new(MockMaintenanceRequestRepository)
	svc := NewLeaseService(leaseRepo, paymentRepo, renterRepo, nil, nil, nil).
		WithMaintenanceRequestRepository(maintenanceRepo)

	tenantID := domain.NewID()
	propertyID := domain.NewID()
	renterID := domain.NewID()

	lease := buildTestLease(t, tenantID, propertyID, renterID, 500000)

	billingMonth := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	feb := time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)

	// Overdue payment with a late fee applied
	p1 := &rentalDomain.RentPayment{
		DueDate:        feb,
		AmountDue:      domain.Money{Amount: 500000, Currency: "XOF"},
		AmountPaid:     domain.Money{Amount: 500000, Currency: "XOF"}, // paid but late
		Status:         rentalDomain.PaymentStatusPaid,
		LateFeeApplied: true,
		LateFeeAmount:  domain.Money{Amount: 25000, Currency: "XOF"},
	}

	leaseRepo.On("GetByIDWithTenant", ctx, lease.ID, tenantID).Return(lease, nil)
	paymentRepo.On("FindByLease", ctx, lease.ID, tenantID).Return([]*rentalDomain.RentPayment{p1}, nil)
	maintenanceRepo.On("FindCompletedInRange", ctx, mock.Anything, mock.Anything, tenantID).
		Return([]*maintenanceDomain.MaintenanceRequest{}, nil)

	preview, err := svc.GetLeaseMonthlyInvoicePreview(ctx, lease.ID, billingMonth, tenantID)
	assert.NoError(t, err)

	// Expect: penalty line + rent line
	assert.Len(t, preview.Items, 2, "expect penalty line + rent line")

	penaltyItem := preview.Items[0]
	assert.Equal(t, "penalty", penaltyItem.Category)
	assert.Equal(t, int64(25000), penaltyItem.UnitPrice.Amount)
	assert.Equal(t, int64(25000), preview.PenaltiesAmount.Amount)

	rentItem := preview.Items[1]
	assert.Equal(t, "rent", rentItem.Category)
	assert.Equal(t, int64(500000), rentItem.UnitPrice.Amount)

	assert.Equal(t, int64(525000), preview.TotalAmount.Amount)
}

// TestLeaseService_InvoicePreview_ArrearsAndPenalties verifies that arrears and penalties
// appear together alongside the current month's rent.
func TestLeaseService_InvoicePreview_ArrearsAndPenalties(t *testing.T) {
	ctx := context.Background()
	leaseRepo := new(MockLeaseRepository)
	paymentRepo := new(MockRentPaymentRepository)
	renterRepo := new(MockRenterProfileRepository)
	maintenanceRepo := new(MockMaintenanceRequestRepository)
	svc := NewLeaseService(leaseRepo, paymentRepo, renterRepo, nil, nil, nil).
		WithMaintenanceRequestRepository(maintenanceRepo)

	tenantID := domain.NewID()
	propertyID := domain.NewID()
	renterID := domain.NewID()

	lease := buildTestLease(t, tenantID, propertyID, renterID, 500000)

	billingMonth := time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC)
	jan := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	mar := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)

	// Unpaid January (arrears)
	pArrears := &rentalDomain.RentPayment{
		DueDate:    jan,
		AmountDue:  domain.Money{Amount: 500000, Currency: "XOF"},
		AmountPaid: domain.Money{Amount: 0, Currency: "XOF"},
		Status:     rentalDomain.PaymentStatusOverdue,
	}
	// March payment paid late with penalty
	pPenalty := &rentalDomain.RentPayment{
		DueDate:        mar,
		AmountDue:      domain.Money{Amount: 500000, Currency: "XOF"},
		AmountPaid:     domain.Money{Amount: 500000, Currency: "XOF"},
		Status:         rentalDomain.PaymentStatusPaid,
		LateFeeApplied: true,
		LateFeeAmount:  domain.Money{Amount: 15000, Currency: "XOF"},
	}

	leaseRepo.On("GetByIDWithTenant", ctx, lease.ID, tenantID).Return(lease, nil)
	paymentRepo.On("FindByLease", ctx, lease.ID, tenantID).Return([]*rentalDomain.RentPayment{pArrears, pPenalty}, nil)
	maintenanceRepo.On("FindCompletedInRange", ctx, mock.Anything, mock.Anything, tenantID).
		Return([]*maintenanceDomain.MaintenanceRequest{}, nil)

	preview, err := svc.GetLeaseMonthlyInvoicePreview(ctx, lease.ID, billingMonth, tenantID)
	assert.NoError(t, err)

	// Expect: arrears line + penalty line + rent line = 3 items
	assert.Len(t, preview.Items, 3, "expect arrears + penalty + rent")

	assert.Equal(t, "arrears", preview.Items[0].Category)
	assert.Equal(t, int64(500000), preview.Items[0].UnitPrice.Amount)
	assert.Equal(t, int64(500000), preview.ArrearsAmount.Amount)

	assert.Equal(t, "penalty", preview.Items[1].Category)
	assert.Equal(t, int64(15000), preview.Items[1].UnitPrice.Amount)
	assert.Equal(t, int64(15000), preview.PenaltiesAmount.Amount)

	assert.Equal(t, "rent", preview.Items[2].Category)
	assert.Equal(t, int64(500000), preview.Items[2].UnitPrice.Amount)

	// Total = 500k (arrears) + 15k (penalty) + 500k (rent)
	assert.Equal(t, int64(1015000), preview.TotalAmount.Amount)
}

// TestLeaseService_InvoicePreview_NoArrears verifies that when all payments are current
// (paid, not overdue), no arrears or penalty lines are added.
func TestLeaseService_InvoicePreview_NoArrears(t *testing.T) {
	ctx := context.Background()
	leaseRepo := new(MockLeaseRepository)
	paymentRepo := new(MockRentPaymentRepository)
	renterRepo := new(MockRenterProfileRepository)
	maintenanceRepo := new(MockMaintenanceRequestRepository)
	svc := NewLeaseService(leaseRepo, paymentRepo, renterRepo, nil, nil, nil).
		WithMaintenanceRequestRepository(maintenanceRepo)

	tenantID := domain.NewID()
	propertyID := domain.NewID()
	renterID := domain.NewID()

	lease := buildTestLease(t, tenantID, propertyID, renterID, 500000)

	billingMonth := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	jan := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	feb := time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)

	// Both previous payments are fully paid on time
	p1 := &rentalDomain.RentPayment{
		DueDate:    jan,
		AmountDue:  domain.Money{Amount: 500000, Currency: "XOF"},
		AmountPaid: domain.Money{Amount: 500000, Currency: "XOF"},
		Status:     rentalDomain.PaymentStatusPaid,
	}
	p2 := &rentalDomain.RentPayment{
		DueDate:    feb,
		AmountDue:  domain.Money{Amount: 500000, Currency: "XOF"},
		AmountPaid: domain.Money{Amount: 500000, Currency: "XOF"},
		Status:     rentalDomain.PaymentStatusPaid,
	}

	leaseRepo.On("GetByIDWithTenant", ctx, lease.ID, tenantID).Return(lease, nil)
	paymentRepo.On("FindByLease", ctx, lease.ID, tenantID).Return([]*rentalDomain.RentPayment{p1, p2}, nil)
	maintenanceRepo.On("FindCompletedInRange", ctx, mock.Anything, mock.Anything, tenantID).
		Return([]*maintenanceDomain.MaintenanceRequest{}, nil)

	preview, err := svc.GetLeaseMonthlyInvoicePreview(ctx, lease.ID, billingMonth, tenantID)
	assert.NoError(t, err)

	// Only the rent line — no arrears, no penalties
	assert.Len(t, preview.Items, 1, "expect only rent line when all payments are current")
	assert.Equal(t, "rent", preview.Items[0].Category)
	assert.Equal(t, int64(500000), preview.Items[0].UnitPrice.Amount)
	assert.Equal(t, int64(0), preview.ArrearsAmount.Amount)
	assert.Equal(t, int64(0), preview.PenaltiesAmount.Amount)
	assert.Equal(t, int64(500000), preview.TotalAmount.Amount)
}

// fakePreviewArrears is a LeaseInvoiceArrearsReader stub for invoice-mode preview.
type fakePreviewArrears struct {
	amount int64
	first  time.Time
	last   time.Time
	count  int
	called bool
}

func (f *fakePreviewArrears) ArrearsBefore(_ context.Context, _, _ domain.ID, _ time.Time) (int64, time.Time, time.Time, int, error) {
	f.called = true
	return f.amount, f.first, f.last, f.count, nil
}

// IF-11 G8: an invoice-mode lease's preview arrears come from the invoice ledger,
// not rent_payments (which are empty for it).
func TestLeaseService_InvoicePreview_InvoiceMode_ArrearsFromInvoices(t *testing.T) {
	ctx := context.Background()
	leaseRepo := new(MockLeaseRepository)
	paymentRepo := new(MockRentPaymentRepository)
	arrears := &fakePreviewArrears{
		amount: 300000, count: 2,
		first: time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		last:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	svc := NewLeaseService(leaseRepo, paymentRepo, nil, nil, nil, nil).
		WithInvoiceArrearsReader(arrears)

	tenantID, userID, propertyID := domain.NewID(), domain.NewID(), domain.NewID()
	renterID := domain.NewID()
	terms := rentalDomain.NewLeaseTerms()
	terms.PaymentDay = 5
	lease, err := rentalDomain.NewLease(ctx, propertyID, &renterID, tenantID, userID,
		domain.Money{Amount: 200000, Currency: "XOF"}, domain.Money{Amount: 0, Currency: "XOF"},
		time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		terms, nil, nil)
	assert.NoError(t, err)
	lease.BillingMode = rentalDomain.BillingModeInvoice

	leaseRepo.On("GetByIDWithTenant", ctx, lease.ID, tenantID).Return(lease, nil)

	preview, err := svc.GetLeaseMonthlyInvoicePreview(ctx, lease.ID, time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), tenantID)
	assert.NoError(t, err)
	assert.True(t, arrears.called, "invoice-mode preview must read invoice arrears")
	// FindByLease (rent_payments) must NOT be consulted for invoice-mode.
	paymentRepo.AssertNotCalled(t, "FindByLease", mock.Anything, mock.Anything, mock.Anything)
	assert.Equal(t, int64(300000), preview.ArrearsAmount.Amount, "arrears from the invoice ledger")
}

// fakeLeaseFigures is a LeaseInvoiceFiguresReader stub.
type fakeLeaseFigures struct {
	arrears, rentDue, recovered, unpaid int64
	called                              bool
}

func (f *fakeLeaseFigures) FiguresForLease(_ context.Context, _, _ domain.ID, _, _ time.Time) (int64, int64, int64, int64, error) {
	f.called = true
	return f.arrears, f.rentDue, f.recovered, f.unpaid, nil
}

// IF-11 G6: an invoice-mode lease's payment summary comes from the invoice
// ledger, not rent_payments (empty for it).
func TestLeaseService_PaymentSummary_InvoiceMode_FromInvoices(t *testing.T) {
	ctx := context.Background()
	leaseRepo := new(MockLeaseRepository)
	paymentRepo := new(MockRentPaymentRepository)
	figs := &fakeLeaseFigures{arrears: 300000, rentDue: 200000, recovered: 150000, unpaid: 50000}
	svc := NewLeaseService(leaseRepo, paymentRepo, nil, nil, nil, nil).
		WithInvoiceFiguresReader(figs)

	tenantID, userID, propertyID := domain.NewID(), domain.NewID(), domain.NewID()
	renterID := domain.NewID()
	terms := rentalDomain.NewLeaseTerms()
	lease, err := rentalDomain.NewLease(ctx, propertyID, &renterID, tenantID, userID,
		domain.Money{Amount: 200000, Currency: "XOF"}, domain.Money{Amount: 0, Currency: "XOF"},
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		terms, nil, nil)
	assert.NoError(t, err)
	lease.BillingMode = rentalDomain.BillingModeInvoice
	leaseRepo.On("GetByIDWithTenant", ctx, lease.ID, tenantID).Return(lease, nil)

	summary, err := svc.GetLeasePaymentSummary(ctx, lease.ID, tenantID, "2026-01-01", "2026-12-31")
	assert.NoError(t, err)
	assert.True(t, figs.called, "invoice-mode summary must read invoice figures")
	paymentRepo.AssertNotCalled(t, "GetLeasePaymentSummary", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	assert.Equal(t, float64(200000), summary.TotalDue)
	assert.Equal(t, float64(150000), summary.TotalPaid)
	assert.Equal(t, float64(300000), summary.TotalArrears)
	assert.Equal(t, float64(350000), summary.TotalOutstanding) // arrears + in-period unpaid
	assert.InDelta(t, 75.0, summary.CollectionRate, 0.01)      // 150k/200k
}
