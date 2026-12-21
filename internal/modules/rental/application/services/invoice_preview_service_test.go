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
	renterRepo := new(MockRenterProfileRepository)
	maintenanceRepo := new(MockMaintenanceRequestRepository)
	svc := NewLeaseService(leaseRepo, renterRepo, nil, nil, nil).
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
	renterRepo := new(MockRenterProfileRepository)
	maintenanceRepo := new(MockMaintenanceRequestRepository)
	svc := NewLeaseService(leaseRepo, renterRepo, nil, nil, nil).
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
	renterRepo := new(MockRenterProfileRepository)
	maintenanceRepo := new(MockMaintenanceRequestRepository)
	svc := NewLeaseService(leaseRepo, renterRepo, nil, nil, nil).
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
	arrears := &fakePreviewArrears{
		amount: 300000, count: 2,
		first: time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC),
		last:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	svc := NewLeaseService(leaseRepo, nil, nil, nil, nil).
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
	figs := &fakeLeaseFigures{arrears: 300000, rentDue: 200000, recovered: 150000, unpaid: 50000}
	svc := NewLeaseService(leaseRepo, nil, nil, nil, nil).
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
	assert.Equal(t, float64(200000), summary.TotalDue)
	assert.Equal(t, float64(150000), summary.TotalPaid)
	assert.Equal(t, float64(300000), summary.TotalArrears)
	assert.Equal(t, float64(350000), summary.TotalOutstanding) // arrears + in-period unpaid
	assert.InDelta(t, 75.0, summary.CollectionRate, 0.01)      // 150k/200k
}
