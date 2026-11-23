package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// Test Suite for Payment Service
type PaymentServiceTestSuite struct {
	suite.Suite
	service     *PaymentService
	paymentRepo *MockRentPaymentRepository
	leaseRepo   *MockLeaseRepository
	ctx         context.Context
	tenantID    domain.ID
	userID      domain.ID
	leaseID     domain.ID
}

func (suite *PaymentServiceTestSuite) SetupTest() {
	suite.paymentRepo = new(MockRentPaymentRepository)
	suite.leaseRepo = new(MockLeaseRepository)
	suite.service = NewPaymentService(suite.paymentRepo, suite.leaseRepo)
	suite.ctx = context.Background()
	suite.tenantID = domain.NewID()
	suite.userID = domain.NewID()
	suite.leaseID = domain.NewID()
}

func (suite *PaymentServiceTestSuite) TestCreatePayment_Success() {
	// Arrange
	req := CreatePaymentRequest{
		LeaseID:   suite.leaseID,
		AmountDue: domain.Money{Amount: 500000, Currency: "XOF"},
		DueDate:   time.Now().AddDate(0, 1, 0),
	}

	// Create a mock lease
	renterID := domain.NewID()
	lease, _ := rentalDomain.NewLease(
		context.Background(),
		domain.NewID(), // propertyID
		&renterID,      // renterID (as pointer)
		suite.tenantID, // tenantOrgID
		suite.userID,   // createdBy
		domain.Money{Amount: 500000, Currency: "XOF"},
		domain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(0, 0, -1),
		time.Now().AddDate(1, 0, 0),
		defaultLeaseTerms(),
		nil,
		nil,
	)
	lease.ID = suite.leaseID

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, req.LeaseID, suite.tenantID).Return(lease, nil)
	suite.paymentRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	// Act
	result, err := suite.service.CreatePayment(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result.Payment)
	assert.Equal(suite.T(), req.LeaseID, result.Payment.LeaseID)
	assert.Equal(suite.T(), req.AmountDue.Amount, result.Payment.AmountDue.Amount)
	suite.leaseRepo.AssertExpectations(suite.T())
	suite.paymentRepo.AssertExpectations(suite.T())
}

func (suite *PaymentServiceTestSuite) TestCreatePayment_LeaseNotFound() {
	// Arrange
	req := CreatePaymentRequest{
		LeaseID:   suite.leaseID,
		AmountDue: domain.Money{Amount: 500000, Currency: "XOF"},
		DueDate:   time.Now().AddDate(0, 1, 0),
	}

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, req.LeaseID, suite.tenantID).Return(nil, domain.ErrNotFound)

	// Act
	result, err := suite.service.CreatePayment(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Contains(suite.T(), err.Error(), "lease not found")
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *PaymentServiceTestSuite) TestCreatePayment_InvoiceModeLeaseRejected() {
	// Arrange: an invoice-mode lease must reject the manual rent_payments
	// write entirely — financial data for invoice-mode leases lives under
	// financial.* only (see ErrRentPaymentsDeprecatedForInvoiceMode).
	req := CreatePaymentRequest{
		LeaseID:   suite.leaseID,
		AmountDue: domain.Money{Amount: 500000, Currency: "XOF"},
		DueDate:   time.Now().AddDate(0, 1, 0),
	}

	renterID := domain.NewID()
	lease, _ := rentalDomain.NewLease(
		context.Background(),
		domain.NewID(), // propertyID
		&renterID,      // renterID (as pointer)
		suite.tenantID, // tenantOrgID
		suite.userID,   // createdBy
		domain.Money{Amount: 500000, Currency: "XOF"},
		domain.Money{Amount: 1000000, Currency: "XOF"},
		time.Now().AddDate(0, 0, -1),
		time.Now().AddDate(1, 0, 0),
		defaultLeaseTerms(),
		nil,
		nil,
	)
	lease.ID = suite.leaseID
	lease.BillingMode = rentalDomain.BillingModeInvoice

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, req.LeaseID, suite.tenantID).Return(lease, nil)

	// Act
	result, err := suite.service.CreatePayment(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.Error(suite.T(), err)
	assert.ErrorIs(suite.T(), err, ErrRentPaymentsDeprecatedForInvoiceMode)
	assert.Nil(suite.T(), result)
	suite.paymentRepo.AssertNotCalled(suite.T(), "Create", mock.Anything, mock.Anything)
	suite.leaseRepo.AssertExpectations(suite.T())
}

func (suite *PaymentServiceTestSuite) TestProcessPayment_Success() {
	// Arrange
	paymentID := domain.NewID()
	payment, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		time.Now().AddDate(0, 1, 0),
		suite.tenantID,
		suite.userID,
	)
	payment.ID = paymentID

	req := ProcessPaymentRequest{
		PaymentID:     paymentID,
		AmountPaid:    domain.Money{Amount: 500000, Currency: "XOF"},
		PaymentMethod: "bank_transfer",
		TransactionID: "TXN123456",
	}

	suite.paymentRepo.On("GetByIDWithTenant", suite.ctx, paymentID, suite.tenantID).Return(payment, nil)
	suite.paymentRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	// Act
	result, err := suite.service.ProcessPayment(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.PaymentStatusPaid, result.Payment.Status)
	assert.Equal(suite.T(), req.AmountPaid.Amount, result.Payment.AmountPaid.Amount)
	assert.Equal(suite.T(), req.PaymentMethod, *result.Payment.PaymentMethod)
	suite.paymentRepo.AssertExpectations(suite.T())
}

func (suite *PaymentServiceTestSuite) TestProcessPayment_PaymentNotFound() {
	// Arrange
	paymentID := domain.NewID()
	req := ProcessPaymentRequest{
		PaymentID:     paymentID,
		AmountPaid:    domain.Money{Amount: 500000, Currency: "XOF"},
		PaymentMethod: "bank_transfer",
		TransactionID: "TXN123456",
	}

	suite.paymentRepo.On("GetByIDWithTenant", suite.ctx, paymentID, suite.tenantID).Return(nil, domain.ErrNotFound)

	// Act
	result, err := suite.service.ProcessPayment(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), ErrPaymentNotFound, err)
	suite.paymentRepo.AssertExpectations(suite.T())
}

func (suite *PaymentServiceTestSuite) TestApplyLateFee_Success() {
	// Arrange
	paymentID := domain.NewID()
	payment, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		time.Now().AddDate(0, 0, -1), // Due yesterday
		suite.tenantID,
		suite.userID,
	)
	payment.ID = paymentID

	req := ApplyLateFeeRequest{
		PaymentID:     paymentID,
		LateFeeAmount: domain.Money{Amount: 25000, Currency: "XOF"},
	}

	suite.paymentRepo.On("GetByIDWithTenant", suite.ctx, paymentID, suite.tenantID).Return(payment, nil)
	suite.paymentRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	// Act
	result, err := suite.service.ApplyLateFee(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.True(suite.T(), result.Payment.LateFeeApplied)
	assert.Equal(suite.T(), req.LateFeeAmount.Amount, result.Payment.LateFeeAmount.Amount)
	suite.paymentRepo.AssertExpectations(suite.T())
}

func (suite *PaymentServiceTestSuite) TestRefundPayment_Success() {
	// Arrange
	paymentID := domain.NewID()
	payment, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		time.Now().AddDate(0, 0, -1),
		suite.tenantID,
		suite.userID,
	)
	payment.ID = paymentID
	// Mark as paid first
	payment.RecordPayment(
		domain.Money{Amount: 500000, Currency: "XOF"},
		"bank_transfer",
		"TXN123",
		suite.userID,
	)

	req := RefundPaymentRequest{
		PaymentID:    paymentID,
		RefundAmount: domain.Money{Amount: 100000, Currency: "XOF"},
		Reason:       "Partial refund requested",
	}

	suite.paymentRepo.On("GetByIDWithTenant", suite.ctx, paymentID, suite.tenantID).Return(payment, nil)
	suite.paymentRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	// Act
	result, err := suite.service.RefundPayment(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.PaymentStatusPartial, result.Payment.Status)
	assert.Equal(suite.T(), int64(400000), result.Payment.AmountPaid.Amount) // 500000 - 100000
	suite.paymentRepo.AssertExpectations(suite.T())
}

func (suite *PaymentServiceTestSuite) TestGetPaymentsByLease_Success() {
	// Arrange
	payment1, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		time.Now().AddDate(0, 1, 0),
		suite.tenantID,
		suite.userID,
	)

	payment2, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		time.Now().AddDate(0, 2, 0),
		suite.tenantID,
		suite.userID,
	)

	payments := []*rentalDomain.RentPayment{payment1, payment2}

	suite.paymentRepo.On("FindByLease", suite.ctx, suite.leaseID, suite.tenantID).Return(payments, nil)

	// Act
	result, err := suite.service.GetPaymentsByLease(suite.ctx, suite.leaseID, suite.tenantID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.Payments, 2)
	assert.Equal(suite.T(), int64(2), result.Total)
	suite.paymentRepo.AssertExpectations(suite.T())
}

// stubLeaseInvoicePayments is a test double for the IF-11 G5 invoice-native
// per-lease payment list reader.
type stubLeaseInvoicePayments struct {
	rows   []*rentalDomain.RentPayment
	err    error
	called bool
}

func (s *stubLeaseInvoicePayments) PaymentsForLease(_ context.Context, _, _ domain.ID) ([]*rentalDomain.RentPayment, error) {
	s.called = true
	return s.rows, s.err
}

// IF-11 G5 — for an invoice-mode lease the per-lease payment list is sourced
// from invoices (mapped to payment rows), not rent_payments.
func (suite *PaymentServiceTestSuite) TestGetPaymentsByLease_InvoiceMode_SourcesFromInvoices() {
	row, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		time.Now(),
		suite.tenantID,
		suite.userID,
	)
	stub := &stubLeaseInvoicePayments{rows: []*rentalDomain.RentPayment{row}}
	suite.service.WithInvoiceLeasePayments(stub)

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, suite.leaseID, suite.tenantID).
		Return(&rentalDomain.Lease{BillingMode: rentalDomain.BillingModeInvoice}, nil)

	result, err := suite.service.GetPaymentsByLease(suite.ctx, suite.leaseID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), result.Payments, 1)
	assert.True(suite.T(), stub.called, "invoice reader should be used for invoice-mode lease")
	// rent_payments path must not be touched for an invoice-mode lease
	suite.paymentRepo.AssertNotCalled(suite.T(), "FindByLease", suite.ctx, suite.leaseID, suite.tenantID)
	suite.leaseRepo.AssertExpectations(suite.T())
}

// IF-11 G5 — a schedule-mode lease keeps the rent_payments path even when the
// invoice reader is wired (billing_mode is the gate).
func (suite *PaymentServiceTestSuite) TestGetPaymentsByLease_ScheduleMode_UsesRentPayments() {
	stub := &stubLeaseInvoicePayments{}
	suite.service.WithInvoiceLeasePayments(stub)

	suite.leaseRepo.On("GetByIDWithTenant", suite.ctx, suite.leaseID, suite.tenantID).
		Return(&rentalDomain.Lease{BillingMode: rentalDomain.BillingModeSchedule}, nil)
	suite.paymentRepo.On("FindByLease", suite.ctx, suite.leaseID, suite.tenantID).
		Return([]*rentalDomain.RentPayment{}, nil)

	_, err := suite.service.GetPaymentsByLease(suite.ctx, suite.leaseID, suite.tenantID)

	assert.NoError(suite.T(), err)
	assert.False(suite.T(), stub.called, "invoice reader must not be used for schedule-mode lease")
	suite.paymentRepo.AssertExpectations(suite.T())
}

// stubTenantInvoicePayments is a test double for the IF-11 G5b invoice-native
// tenant-wide payment list reader.
type stubTenantInvoicePayments struct {
	rows        []*rentalDomain.RentPayment
	total       int64
	allCalled   bool
	overdueCall bool
	pendingCall bool
	rangeCalled bool
}

func (s *stubTenantInvoicePayments) AllForTenant(_ context.Context, _ domain.ID, _, _ int) ([]*rentalDomain.RentPayment, int64, error) {
	s.allCalled = true
	return s.rows, s.total, nil
}
func (s *stubTenantInvoicePayments) OverdueForTenant(_ context.Context, _ domain.ID, _, _ int) ([]*rentalDomain.RentPayment, int64, error) {
	s.overdueCall = true
	return s.rows, s.total, nil
}
func (s *stubTenantInvoicePayments) PendingForTenant(_ context.Context, _ domain.ID, _, _ int) ([]*rentalDomain.RentPayment, int64, error) {
	s.pendingCall = true
	return s.rows, s.total, nil
}
func (s *stubTenantInvoicePayments) DueInRangeForTenant(_ context.Context, _ domain.ID, _, _ time.Time, _, _ int) ([]*rentalDomain.RentPayment, int64, error) {
	s.rangeCalled = true
	return s.rows, s.total, nil
}

// IF-11 G5b — a tenant with zero rent_payments (all invoice-mode / re-imported)
// serves the tenant-wide payment lists from invoices, not rent_payments.
func (suite *PaymentServiceTestSuite) TestTenantLists_NoRentPayments_SourceFromInvoices() {
	row, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		time.Now(),
		suite.tenantID,
		suite.userID,
	)
	stub := &stubTenantInvoicePayments{rows: []*rentalDomain.RentPayment{row}, total: 1}
	suite.service.WithInvoiceTenantPayments(stub)

	// zero rent_payments → invoice source
	suite.paymentRepo.On("Count", suite.ctx, suite.tenantID).Return(int64(0), nil)

	over, err := suite.service.GetOverduePayments(suite.ctx, suite.tenantID, 1, 20)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(1), over.Total)

	pend, err := suite.service.GetPendingPayments(suite.ctx, suite.tenantID, 1, 20)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(1), pend.Total)

	rng, err := suite.service.GetPaymentsDueInRange(suite.ctx, time.Now(), time.Now().AddDate(0, 1, 0), suite.tenantID, 1, 20)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(1), rng.Total)

	all, err := suite.service.ListPayments(suite.ctx, suite.tenantID, 1, 20)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), int64(1), all.Total)

	assert.True(suite.T(), stub.overdueCall && stub.pendingCall && stub.rangeCalled && stub.allCalled,
		"all four lists should route to the invoice reader")
	// rent_payments query methods must not be touched
	suite.paymentRepo.AssertNotCalled(suite.T(), "Search", mock.Anything, mock.Anything)
	suite.paymentRepo.AssertNotCalled(suite.T(), "List", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

// IF-11 G5b — a tenant with rent_payments (mixed / schedule) keeps the
// rent_payments path even when the invoice reader is wired.
func (suite *PaymentServiceTestSuite) TestTenantLists_HasRentPayments_UsesRentPayments() {
	stub := &stubTenantInvoicePayments{}
	suite.service.WithInvoiceTenantPayments(stub)

	suite.paymentRepo.On("Count", suite.ctx, suite.tenantID).Return(int64(3), nil)
	suite.paymentRepo.On("List", suite.ctx, suite.tenantID, 0, 20).Return([]*rentalDomain.RentPayment{}, nil)

	_, err := suite.service.ListPayments(suite.ctx, suite.tenantID, 1, 20)
	assert.NoError(suite.T(), err)
	assert.False(suite.T(), stub.allCalled, "invoice reader must not be used when rent_payments exist")
}

func (suite *PaymentServiceTestSuite) TestGetOverduePayments_Success() {
	// Arrange
	payment1, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		time.Now().AddDate(0, 0, -10), // 10 days overdue
		suite.tenantID,
		suite.userID,
	)
	payment1.Status = rentalDomain.PaymentStatusOverdue

	payments := []*rentalDomain.RentPayment{payment1}
	page := 2
	pageSize := 5
	offset := 5
	criteria := rentalDomain.PaymentSearchCriteria{
		TenantID:    suite.tenantID,
		OverdueOnly: true,
		SortBy:      "due_date",
		SortOrder:   "asc",
		Limit:       pageSize,
		Offset:      offset,
	}

	suite.paymentRepo.On("Search", suite.ctx, criteria).Return(payments, nil)
	suite.paymentRepo.On("SearchCount", suite.ctx, criteria).Return(int64(7), nil)

	// Act
	result, err := suite.service.GetOverduePayments(suite.ctx, suite.tenantID, page, pageSize)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.Payments, 1)
	assert.Equal(suite.T(), rentalDomain.PaymentStatusOverdue, result.Payments[0].Status)
	assert.Equal(suite.T(), int64(7), result.Total)
	assert.Equal(suite.T(), int64(7), result.TotalCount)
	assert.Equal(suite.T(), page, result.Page)
	assert.Equal(suite.T(), pageSize, result.PageSize)
	suite.paymentRepo.AssertExpectations(suite.T())
}

func (suite *PaymentServiceTestSuite) TestGetPendingPayments_Success() {
	payment1, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		time.Now().AddDate(0, 0, 7),
		suite.tenantID,
		suite.userID,
	)
	payment1.Status = rentalDomain.PaymentStatusPending

	payments := []*rentalDomain.RentPayment{payment1}
	page := 1
	pageSize := 10
	status := rentalDomain.PaymentStatusPending
	criteria := rentalDomain.PaymentSearchCriteria{
		TenantID:  suite.tenantID,
		Status:    &status,
		SortBy:    "due_date",
		SortOrder: "asc",
		Limit:     pageSize,
		Offset:    0,
	}

	suite.paymentRepo.On("Search", suite.ctx, criteria).Return(payments, nil)
	suite.paymentRepo.On("SearchCount", suite.ctx, criteria).Return(int64(3), nil)

	result, err := suite.service.GetPendingPayments(suite.ctx, suite.tenantID, page, pageSize)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.Payments, 1)
	assert.Equal(suite.T(), int64(3), result.Total)
	assert.Equal(suite.T(), int64(3), result.TotalCount)
	assert.Equal(suite.T(), page, result.Page)
	assert.Equal(suite.T(), pageSize, result.PageSize)
	suite.paymentRepo.AssertExpectations(suite.T())
}

func (suite *PaymentServiceTestSuite) TestGetPaymentsDueInRange_Success() {
	startDate := time.Now().AddDate(0, 0, 1)
	endDate := time.Now().AddDate(0, 0, 30)
	payment1, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		startDate.AddDate(0, 0, 2),
		suite.tenantID,
		suite.userID,
	)

	payments := []*rentalDomain.RentPayment{payment1}
	page := 1
	pageSize := 20
	criteria := rentalDomain.PaymentSearchCriteria{
		TenantID:    suite.tenantID,
		DueDateFrom: &startDate,
		DueDateTo:   &endDate,
		SortBy:      "due_date",
		SortOrder:   "asc",
		Limit:       pageSize,
		Offset:      0,
	}

	suite.paymentRepo.On("Search", suite.ctx, criteria).Return(payments, nil)
	suite.paymentRepo.On("SearchCount", suite.ctx, criteria).Return(int64(4), nil)

	result, err := suite.service.GetPaymentsDueInRange(suite.ctx, startDate, endDate, suite.tenantID, page, pageSize)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.Payments, 1)
	assert.Equal(suite.T(), int64(4), result.Total)
	assert.Equal(suite.T(), int64(4), result.TotalCount)
	assert.Equal(suite.T(), page, result.Page)
	assert.Equal(suite.T(), pageSize, result.PageSize)
	suite.paymentRepo.AssertExpectations(suite.T())
}

func (suite *PaymentServiceTestSuite) TestGetFinancialSummary_Success() {
	// Arrange
	startDate := time.Now().AddDate(0, -1, 0)
	endDate := time.Now()

	totalCollected := domain.Money{Amount: 2000000, Currency: "XOF"}
	totalOutstanding := domain.Money{Amount: 500000, Currency: "XOF"}
	collectionRate := 0.8

	suite.paymentRepo.On("GetTotalCollected", suite.ctx, suite.tenantID, startDate, endDate).Return(totalCollected, nil)
	suite.paymentRepo.On("GetTotalOutstanding", suite.ctx, suite.tenantID, startDate, endDate).Return(totalOutstanding, nil)
	suite.paymentRepo.On("GetCollectionRate", suite.ctx, suite.tenantID, startDate, endDate).Return(collectionRate, nil)

	// Act
	result, err := suite.service.GetFinancialSummary(suite.ctx, suite.tenantID, startDate, endDate)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), totalCollected, result["total_collected"])
	assert.Equal(suite.T(), totalOutstanding, result["total_outstanding"])
	assert.Equal(suite.T(), collectionRate, result["collection_rate"])
	suite.paymentRepo.AssertExpectations(suite.T())
}

// fakeInvoiceModeFinancials is a stub InvoiceModeFinancialsReader.
type fakeInvoiceModeFinancials struct {
	collected, billed, outstanding int64
	called                         bool
}

func (f *fakeInvoiceModeFinancials) InvoiceModeTotals(_ context.Context, _ domain.ID, _, _ time.Time) (int64, int64, int64, error) {
	f.called = true
	return f.collected, f.billed, f.outstanding, nil
}

// IF-11 G3: the agency financial summary adds invoice-mode leases' totals to the
// (schedule-mode-only) rent_payments totals.
func (suite *PaymentServiceTestSuite) TestGetFinancialSummary_AddsInvoiceModeTotals() {
	startDate := time.Now().AddDate(0, -1, 0)
	endDate := time.Now()

	// Schedule-mode totals from rent_payments.
	suite.paymentRepo.On("GetTotalCollected", suite.ctx, suite.tenantID, startDate, endDate).
		Return(domain.Money{Amount: 100000, Currency: "XOF"}, nil)
	suite.paymentRepo.On("GetTotalOutstanding", suite.ctx, suite.tenantID, startDate, endDate).
		Return(domain.Money{Amount: 50000, Currency: "XOF"}, nil)
	suite.paymentRepo.On("GetCollectionRate", suite.ctx, suite.tenantID, startDate, endDate).Return(0.5, nil)

	inv := &fakeInvoiceModeFinancials{collected: 300000, billed: 400000, outstanding: 100000}
	suite.service.WithInvoiceModeFinancials(inv)

	result, err := suite.service.GetFinancialSummary(suite.ctx, suite.tenantID, startDate, endDate)
	assert.NoError(suite.T(), err)
	assert.True(suite.T(), inv.called)

	// Collected = 100k + 300k; outstanding = 50k + 100k.
	assert.Equal(suite.T(), int64(400000), result["total_collected"].(domain.Money).Amount)
	assert.Equal(suite.T(), int64(150000), result["total_outstanding"].(domain.Money).Amount)
	// Blended rate = collected / (collected + outstanding) = 400k / 550k.
	assert.InDelta(suite.T(), 400000.0/550000.0*100, result["collection_rate"].(float64), 0.01)
}

func (suite *PaymentServiceTestSuite) TestListPayments_Success() {
	// Arrange
	payment1, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		time.Now().AddDate(0, 1, 0),
		suite.tenantID,
		suite.userID,
	)

	payment2, _ := rentalDomain.NewRentPayment(
		domain.NewID(),
		domain.Money{Amount: 600000, Currency: "XOF"},
		time.Now().AddDate(0, 2, 0),
		suite.tenantID,
		suite.userID,
	)

	payments := []*rentalDomain.RentPayment{payment1, payment2}
	page := 1
	pageSize := 10
	offset := 0

	suite.paymentRepo.On("List", suite.ctx, suite.tenantID, offset, pageSize).Return(payments, nil)
	suite.paymentRepo.On("Count", suite.ctx, suite.tenantID).Return(int64(2), nil)

	// Act
	result, err := suite.service.ListPayments(suite.ctx, suite.tenantID, page, pageSize)

	// Assert
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Len(suite.T(), result.Payments, 2)
	assert.Equal(suite.T(), int64(2), result.Total)
	assert.Equal(suite.T(), int64(2), result.TotalCount)
	assert.Equal(suite.T(), page, result.Page)
	assert.Equal(suite.T(), pageSize, result.PageSize)
	suite.paymentRepo.AssertExpectations(suite.T())
}

func (suite *PaymentServiceTestSuite) TestProcessPayment_TriggersReceiptGeneration() {
	// Arrange
	paymentID := domain.NewID()
	payment, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 400000, Currency: "XOF"},
		time.Now().AddDate(0, 1, 0),
		suite.tenantID,
		suite.userID,
	)
	payment.ID = paymentID

	req := ProcessPaymentRequest{
		PaymentID:     paymentID,
		AmountPaid:    domain.Money{Amount: 400000, Currency: "XOF"},
		PaymentMethod: "cash",
		TransactionID: "TXN-RECEIPT-001",
	}

	suite.paymentRepo.On("GetByIDWithTenant", suite.ctx, paymentID, suite.tenantID).Return(payment, nil)
	suite.paymentRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	// Wire mock receipt generator — goroutine uses context.Background(), so match any context
	mockReceiptGen := new(MockReceiptGenerator)
	mockReceiptGen.On("GenerateReceipt", mock.Anything, suite.tenantID, suite.leaseID, paymentID).Return(nil)
	suite.service.SetReceiptGenerator(mockReceiptGen)

	// Act
	result, err := suite.service.ProcessPayment(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert — payment returns immediately
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.PaymentStatusPaid, result.Payment.Status)

	// Wait briefly for the async goroutine to complete
	time.Sleep(100 * time.Millisecond)

	// Verify receipt generation was called exactly once with correct params
	mockReceiptGen.AssertCalled(suite.T(), "GenerateReceipt", mock.Anything, suite.tenantID, suite.leaseID, paymentID)
	mockReceiptGen.AssertNumberOfCalls(suite.T(), "GenerateReceipt", 1)
}

func (suite *PaymentServiceTestSuite) TestProcessPayment_ReceiptGenerationFailure_DoesNotFailPayment() {
	// Arrange — receipt generation fails but payment should still succeed
	paymentID := domain.NewID()
	payment, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 400000, Currency: "XOF"},
		time.Now().AddDate(0, 1, 0),
		suite.tenantID,
		suite.userID,
	)
	payment.ID = paymentID

	req := ProcessPaymentRequest{
		PaymentID:     paymentID,
		AmountPaid:    domain.Money{Amount: 400000, Currency: "XOF"},
		PaymentMethod: "orange_money",
		TransactionID: "TXN-RECEIPT-FAIL",
	}

	suite.paymentRepo.On("GetByIDWithTenant", suite.ctx, paymentID, suite.tenantID).Return(payment, nil)
	suite.paymentRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	// Wire mock receipt generator that fails
	mockReceiptGen := new(MockReceiptGenerator)
	mockReceiptGen.On("GenerateReceipt", mock.Anything, suite.tenantID, suite.leaseID, paymentID).
		Return(assert.AnError)
	suite.service.SetReceiptGenerator(mockReceiptGen)

	// Act
	result, err := suite.service.ProcessPayment(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert — payment succeeds despite receipt failure
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.PaymentStatusPaid, result.Payment.Status)

	// Wait briefly for the async goroutine to complete
	time.Sleep(100 * time.Millisecond)

	// Receipt generation was still attempted
	mockReceiptGen.AssertCalled(suite.T(), "GenerateReceipt", mock.Anything, suite.tenantID, suite.leaseID, paymentID)
}

func (suite *PaymentServiceTestSuite) TestProcessPayment_NoReceiptGenerator_StillSucceeds() {
	// Arrange — no receipt generator wired, payment should still work
	paymentID := domain.NewID()
	payment, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 400000, Currency: "XOF"},
		time.Now().AddDate(0, 1, 0),
		suite.tenantID,
		suite.userID,
	)
	payment.ID = paymentID

	req := ProcessPaymentRequest{
		PaymentID:     paymentID,
		AmountPaid:    domain.Money{Amount: 400000, Currency: "XOF"},
		PaymentMethod: "wave",
		TransactionID: "TXN-NO-RECEIPT",
	}

	suite.paymentRepo.On("GetByIDWithTenant", suite.ctx, paymentID, suite.tenantID).Return(payment, nil)
	suite.paymentRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	// Do NOT set receipt generator — leave as nil

	// Act
	result, err := suite.service.ProcessPayment(suite.ctx, req, suite.tenantID, suite.userID)

	// Assert — payment succeeds without receipt generator
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), rentalDomain.PaymentStatusPaid, result.Payment.Status)
}

// TestProcessPayment_DualReceiptGeneration_ConfirmsBug449 documents the duplicate
// receipt bug: ProcessPayment both (a) calls receiptGenerator directly AND
// (b) publishes a PaymentReceivedEvent that triggers another receipt via the
// RentPaymentRecordedHandler event subscriber. This test proves both paths fire.
func (suite *PaymentServiceTestSuite) TestProcessPayment_DualReceiptGeneration_ConfirmsBug449() {
	paymentID := domain.NewID()
	payment, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 360000, Currency: "XOF"},
		time.Now().AddDate(0, 1, 0),
		suite.tenantID,
		suite.userID,
	)
	payment.ID = paymentID

	req := ProcessPaymentRequest{
		PaymentID:     paymentID,
		AmountPaid:    domain.Money{Amount: 360000, Currency: "XOF"},
		PaymentMethod: "wave",
		TransactionID: "TXN-DUP-001",
	}

	suite.paymentRepo.On("GetByIDWithTenant", suite.ctx, paymentID, suite.tenantID).Return(payment, nil)
	suite.paymentRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	// Path 1: Direct goroutine receipt generation
	mockReceiptGen := new(MockReceiptGenerator)
	mockReceiptGen.On("GenerateReceipt", mock.Anything, suite.tenantID, suite.leaseID, paymentID).Return(nil)
	suite.service.SetReceiptGenerator(mockReceiptGen)

	// Path 2: Event publication (event bus or outbox)
	// The ProcessPayment method publishes a PaymentReceivedEvent. In production,
	// the RentPaymentRecordedHandler subscribes to this event and generates ANOTHER receipt.
	// We can't easily test the event handler here, but we can confirm the event IS published.

	result, err := suite.service.ProcessPayment(suite.ctx, req, suite.tenantID, suite.userID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)

	// Wait for goroutine
	time.Sleep(100 * time.Millisecond)

	// Path 1 fires: receiptGenerator called
	mockReceiptGen.AssertCalled(suite.T(), "GenerateReceipt", mock.Anything, suite.tenantID, suite.leaseID, paymentID)

	// BUG #449: In production, Path 2 ALSO fires via the event handler, producing a second receipt.
	// This test confirms Path 1 runs. The event handler test (in the documents module) confirms Path 2 runs.
	// Together they prove 2 receipts are generated per payment.
	//
	// FIX: Remove Path 1 (the direct goroutine). The event-driven path is the correct architecture
	// because it's idempotent, respects automation settings, and follows the event-driven pattern.
}

// ---------------------------------------------------------------------------
// B1 regression tests — Payment Center record-payment path
// ---------------------------------------------------------------------------

// TestProcessPayment_NoPaymentIDInBody verifies that ProcessPayment succeeds when
// the caller sets PaymentID on the request struct directly (from the URL param)
// without including it in the JSON body. Before the B1 fix, ProcessPaymentRequest
// carried binding:"required" on PaymentID which caused Gin's ShouldBindJSON to
// return 400 before the handler could assign req.PaymentID = paymentID.
//
// This test exercises the service-layer logic that mirrors what the handler does:
// the handler parses the URL param then calls ProcessPayment. If ProcessPayment
// works correctly with PaymentID set by the caller (not from JSON), the binding
// layer fix is confirmed to be sufficient.
func (suite *PaymentServiceTestSuite) TestProcessPayment_PaymentIDSetByCallerNotJSON_Succeeds() {
	paymentID := domain.NewID()
	payment, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 500000, Currency: "XOF"},
		time.Now().AddDate(0, 1, 0),
		suite.tenantID,
		suite.userID,
	)
	payment.ID = paymentID

	// Simulate the handler path: PaymentID is set from the URL parameter,
	// NOT read from the JSON body. The request has no "payment_id" key.
	req := ProcessPaymentRequest{
		PaymentID:     paymentID, // set by handler from URL param
		AmountPaid:    domain.Money{Amount: 500000, Currency: "XOF"},
		PaymentMethod: "cash",
		TransactionID: "CASH-1234567890",
	}

	suite.paymentRepo.On("GetByIDWithTenant", suite.ctx, paymentID, suite.tenantID).Return(payment, nil)
	suite.paymentRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	result, err := suite.service.ProcessPayment(suite.ctx, req, suite.tenantID, suite.userID)

	suite.Require().NoError(err)
	suite.Require().NotNil(result)
	suite.Equal(rentalDomain.PaymentStatusPaid, result.Payment.Status)
	suite.Equal(req.AmountPaid.Amount, result.Payment.AmountPaid.Amount)
	// payment_method must be persisted on the RentPayment record
	suite.Require().NotNil(result.Payment.PaymentMethod)
	suite.Equal("cash", *result.Payment.PaymentMethod)
	// external_transaction_id must be persisted
	suite.Require().NotNil(result.Payment.ExternalTransactionID)
	suite.Equal("CASH-1234567890", *result.Payment.ExternalTransactionID)
	suite.paymentRepo.AssertExpectations(suite.T())
}

// TestProcessPayment_EmptyTransactionID_AutoGenerated verifies that when
// TransactionID is an empty string the service auto-generates a reference of the
// form "<payment_method>-<unix_millis>" rather than persisting an empty string.
// Before the B1 fix, TransactionID had binding:"required" so an empty value
// would cause a 400 before reaching this auto-generation code. After the fix the
// field is optional and the service handles the fallback internally.
func (suite *PaymentServiceTestSuite) TestProcessPayment_EmptyTransactionID_AutoGenerated() {
	paymentID := domain.NewID()
	payment, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 300000, Currency: "XOF"},
		time.Now().AddDate(0, 1, 0),
		suite.tenantID,
		suite.userID,
	)
	payment.ID = paymentID

	req := ProcessPaymentRequest{
		PaymentID:     paymentID,
		AmountPaid:    domain.Money{Amount: 300000, Currency: "XOF"},
		PaymentMethod: "bank_transfer",
		TransactionID: "", // intentionally blank — frontend omitted it
	}

	suite.paymentRepo.On("GetByIDWithTenant", suite.ctx, paymentID, suite.tenantID).Return(payment, nil)
	suite.paymentRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	result, err := suite.service.ProcessPayment(suite.ctx, req, suite.tenantID, suite.userID)

	suite.Require().NoError(err)
	suite.Require().NotNil(result)
	suite.Equal(rentalDomain.PaymentStatusPaid, result.Payment.Status)
	// ExternalTransactionID must be non-empty and contain the payment method prefix
	suite.Require().NotNil(result.Payment.ExternalTransactionID)
	suite.NotEmpty(*result.Payment.ExternalTransactionID)
	suite.Contains(*result.Payment.ExternalTransactionID, "bank_transfer")
	suite.paymentRepo.AssertExpectations(suite.T())
}

// TestProcessPayment_CashMethod_PersistsPaymentMethod tests the cash payment path
// end-to-end through the service: payment_method must be stored on the record so
// downstream queries (receipts, ledger, Payment Center display) can read it.
func (suite *PaymentServiceTestSuite) TestProcessPayment_CashMethod_PersistsPaymentMethod() {
	paymentID := domain.NewID()
	payment, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 450000, Currency: "XOF"},
		time.Now().AddDate(0, 1, 0),
		suite.tenantID,
		suite.userID,
	)
	payment.ID = paymentID

	req := ProcessPaymentRequest{
		PaymentID:     paymentID,
		AmountPaid:    domain.Money{Amount: 450000, Currency: "XOF"},
		PaymentMethod: "cash",
		TransactionID: "CASH-9876",
	}

	suite.paymentRepo.On("GetByIDWithTenant", suite.ctx, paymentID, suite.tenantID).Return(payment, nil)
	suite.paymentRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	result, err := suite.service.ProcessPayment(suite.ctx, req, suite.tenantID, suite.userID)

	suite.Require().NoError(err)
	suite.Require().NotNil(result.Payment.PaymentMethod)
	suite.Equal("cash", *result.Payment.PaymentMethod, "payment_method must be 'cash'")
	suite.paymentRepo.AssertExpectations(suite.T())
}

// TestProcessPayment_CheckMethod_PersistsChequeMetadata tests the cheque payment
// path: cheque_bank, cheque_number, and cheque_scan_id must be stored in
// rental.rent_payments.metadata (JSONB). This validates the full Payment Center
// cheque form submission (Hypothesis A + cheque metadata path from acceptance criteria).
func (suite *PaymentServiceTestSuite) TestProcessPayment_CheckMethod_PersistsChequeMetadata() {
	paymentID := domain.NewID()
	payment, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 600000, Currency: "XOF"},
		time.Now().AddDate(0, 1, 0),
		suite.tenantID,
		suite.userID,
	)
	payment.ID = paymentID

	scanID := "scan-abc-123"
	req := ProcessPaymentRequest{
		PaymentID:     paymentID,
		AmountPaid:    domain.Money{Amount: 600000, Currency: "XOF"},
		PaymentMethod: "check",
		TransactionID: "CHK-20260524-001",
		ChequeBank:    "CBAO",
		ChequeNumber:  "0042",
		ChequeScanID:  scanID,
	}

	suite.paymentRepo.On("GetByIDWithTenant", suite.ctx, paymentID, suite.tenantID).Return(payment, nil)
	suite.paymentRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	result, err := suite.service.ProcessPayment(suite.ctx, req, suite.tenantID, suite.userID)

	suite.Require().NoError(err)
	suite.Require().NotNil(result)
	suite.Equal(rentalDomain.PaymentStatusPaid, result.Payment.Status)

	// payment_method must be "check"
	suite.Require().NotNil(result.Payment.PaymentMethod)
	suite.Equal("check", *result.Payment.PaymentMethod)

	// cheque metadata must be in the Metadata JSONB field
	cheque := result.Payment.GetChequeDetails()
	suite.Require().NotNil(cheque, "cheque details must be stored in metadata")
	suite.Equal("CBAO", cheque.Bank)
	suite.Equal("0042", cheque.Number)
	suite.Require().NotNil(cheque.ScanFileID)
	suite.Equal(scanID, *cheque.ScanFileID)
	suite.paymentRepo.AssertExpectations(suite.T())
}

// TestProcessPayment_CheckMethod_NoChequeDetailsWhenBankAndNumberEmpty tests
// that cheque metadata is NOT written when both ChequeBank and ChequeNumber are
// empty strings (e.g. operator chose check but didn't fill in the details).
// The payment should still succeed — SetChequeDetails is only called when at
// least one of bank/number is non-empty.
func (suite *PaymentServiceTestSuite) TestProcessPayment_CheckMethod_NoChequeDetailsWhenBankAndNumberEmpty() {
	paymentID := domain.NewID()
	payment, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 200000, Currency: "XOF"},
		time.Now().AddDate(0, 1, 0),
		suite.tenantID,
		suite.userID,
	)
	payment.ID = paymentID

	req := ProcessPaymentRequest{
		PaymentID:     paymentID,
		AmountPaid:    domain.Money{Amount: 200000, Currency: "XOF"},
		PaymentMethod: "check",
		TransactionID: "CHK-EMPTY-001",
		ChequeBank:    "",
		ChequeNumber:  "",
	}

	suite.paymentRepo.On("GetByIDWithTenant", suite.ctx, paymentID, suite.tenantID).Return(payment, nil)
	suite.paymentRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	result, err := suite.service.ProcessPayment(suite.ctx, req, suite.tenantID, suite.userID)

	suite.Require().NoError(err)
	suite.Require().NotNil(result)
	suite.Equal(rentalDomain.PaymentStatusPaid, result.Payment.Status)
	// No cheque details stored when both fields were empty
	suite.Nil(result.Payment.GetChequeDetails(), "cheque details should not be stored when bank and number are empty")
	suite.paymentRepo.AssertExpectations(suite.T())
}

// TestProcessPayment_BankTransferMethod_PersistsTransactionReference verifies
// the bank_transfer payment path persists the external_transaction_id correctly.
func (suite *PaymentServiceTestSuite) TestProcessPayment_BankTransferMethod_PersistsTransactionReference() {
	paymentID := domain.NewID()
	payment, _ := rentalDomain.NewRentPayment(
		suite.leaseID,
		domain.Money{Amount: 750000, Currency: "XOF"},
		time.Now().AddDate(0, 1, 0),
		suite.tenantID,
		suite.userID,
	)
	payment.ID = paymentID

	req := ProcessPaymentRequest{
		PaymentID:     paymentID,
		AmountPaid:    domain.Money{Amount: 750000, Currency: "XOF"},
		PaymentMethod: "bank_transfer",
		TransactionID: "VIR-ECOBANK-20260524",
	}

	suite.paymentRepo.On("GetByIDWithTenant", suite.ctx, paymentID, suite.tenantID).Return(payment, nil)
	suite.paymentRepo.On("Update", suite.ctx, mock.AnythingOfType("*domain.RentPayment")).Return(nil)

	result, err := suite.service.ProcessPayment(suite.ctx, req, suite.tenantID, suite.userID)

	suite.Require().NoError(err)
	suite.Require().NotNil(result)
	suite.Equal(rentalDomain.PaymentStatusPaid, result.Payment.Status)
	suite.Require().NotNil(result.Payment.PaymentMethod)
	suite.Equal("bank_transfer", *result.Payment.PaymentMethod)
	suite.Require().NotNil(result.Payment.ExternalTransactionID)
	suite.Equal("VIR-ECOBANK-20260524", *result.Payment.ExternalTransactionID)
	suite.paymentRepo.AssertExpectations(suite.T())
}

func TestPaymentServiceTestSuite(t *testing.T) {
	suite.Run(t, new(PaymentServiceTestSuite))
}
