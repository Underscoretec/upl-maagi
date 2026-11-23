package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/modules/rental/infrastructure/repositories"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
)

// ─── Mock portal repository ───────────────────────────────────────────────────

// MockRenterPortalRepo is a testify mock that satisfies the RenterPortalRepo interface.
type MockRenterPortalRepo struct {
	mock.Mock
}

func (m *MockRenterPortalRepo) GetRenterDashboard(ctx context.Context, renterID, tenantID domain.ID) (*repositories.RenterDashboardData, error) {
	args := m.Called(ctx, renterID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repositories.RenterDashboardData), args.Error(1)
}

func (m *MockRenterPortalRepo) GetRenterLeases(ctx context.Context, renterID, tenantID domain.ID, filters repositories.LeaseFilters) (*repositories.PaginatedRenterLeases, error) {
	args := m.Called(ctx, renterID, tenantID, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repositories.PaginatedRenterLeases), args.Error(1)
}

func (m *MockRenterPortalRepo) GetRenterPayments(ctx context.Context, renterID, tenantID domain.ID, filters repositories.PaymentFilters) (*repositories.PaginatedRenterPayments, error) {
	args := m.Called(ctx, renterID, tenantID, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repositories.PaginatedRenterPayments), args.Error(1)
}

func (m *MockRenterPortalRepo) GetRenterMessages(ctx context.Context, renterUserID, tenantID domain.ID, filters repositories.MessageFilters) (*repositories.PaginatedRenterMessages, error) {
	args := m.Called(ctx, renterUserID, tenantID, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repositories.PaginatedRenterMessages), args.Error(1)
}

func (m *MockRenterPortalRepo) GetAgencyAdminForTenant(ctx context.Context, tenantID domain.ID) (domain.ID, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(domain.ID), args.Error(1)
}

func (m *MockRenterPortalRepo) CreateMessage(ctx context.Context, input repositories.CreateMessageInput) (string, error) {
	args := m.Called(ctx, input)
	return args.String(0), args.Error(1)
}

func (m *MockRenterPortalRepo) GetRenterDocuments(ctx context.Context, renterID, tenantID domain.ID, filters repositories.DocumentFilters) (*repositories.PaginatedRenterDocuments, error) {
	args := m.Called(ctx, renterID, tenantID, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repositories.PaginatedRenterDocuments), args.Error(1)
}

func (m *MockRenterPortalRepo) GetDocumentDownloadURL(ctx context.Context, renterID, tenantID domain.ID, documentID string, documentType string) (string, error) {
	args := m.Called(ctx, renterID, tenantID, documentID, documentType)
	return args.String(0), args.Error(1)
}

// ─── Test suite ───────────────────────────────────────────────────────────────

type RenterPortalServiceTestSuite struct {
	suite.Suite
	service    *RenterPortalService
	portalRepo *MockRenterPortalRepo
	renterRepo *MockRenterProfileRepository
	logger     *MockLogger
	ctx        context.Context
	renterID   domain.ID
	tenantID   domain.ID
	propertyID domain.ID
}

func (s *RenterPortalServiceTestSuite) SetupTest() {
	s.portalRepo = new(MockRenterPortalRepo)
	s.renterRepo = new(MockRenterProfileRepository)
	s.logger = new(MockLogger)
	s.service = NewRenterPortalService(s.portalRepo, s.renterRepo, s.logger)
	s.ctx = context.Background()
	s.renterID = domain.NewID()
	s.tenantID = domain.NewID()
	s.propertyID = domain.NewID()
}

// ─── GetRenterDashboard ───────────────────────────────────────────────────────

func (s *RenterPortalServiceTestSuite) TestGetRenterDashboard_Success() {
	expected := &repositories.RenterDashboardData{
		Leases:             []repositories.RenterLeaseInfo{},
		RecentPayments:     []repositories.RecentPaymentInfo{},
		MaintenanceCount:   2,
		UnreadMessageCount: 1,
	}
	s.portalRepo.On("GetRenterDashboard", s.ctx, s.renterID, s.tenantID).Return(expected, nil)

	result, err := s.service.GetRenterDashboard(s.ctx, s.renterID, s.tenantID)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), expected, result)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetRenterDashboard_RepoError() {
	repoErr := errors.New("database error")
	s.portalRepo.On("GetRenterDashboard", s.ctx, s.renterID, s.tenantID).Return(nil, repoErr)
	s.logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	result, err := s.service.GetRenterDashboard(s.ctx, s.renterID, s.tenantID)

	assert.Error(s.T(), err)
	assert.Nil(s.T(), result)
	assert.Equal(s.T(), repoErr, err)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetRenterDashboard_EmptyRenterID() {
	result, err := s.service.GetRenterDashboard(s.ctx, domain.ID{}, s.tenantID)

	assert.Error(s.T(), err)
	assert.Nil(s.T(), result)
	assert.Contains(s.T(), err.Error(), "required")
}

func (s *RenterPortalServiceTestSuite) TestGetRenterDashboard_EmptyTenantID() {
	result, err := s.service.GetRenterDashboard(s.ctx, s.renterID, domain.ID{})

	assert.Error(s.T(), err)
	assert.Nil(s.T(), result)
	assert.Contains(s.T(), err.Error(), "required")
}

// ─── GetRenterLeases ──────────────────────────────────────────────────────────

func (s *RenterPortalServiceTestSuite) TestGetRenterLeases_Success() {
	filters := repositories.LeaseFilters{
		Status: "active",
		Page:   1,
		Limit:  10,
	}
	expected := &repositories.PaginatedRenterLeases{
		Leases: []repositories.RenterLeaseDetail{
			{LeaseID: "lease-1", Status: "active", MonthlyRent: 500000},
		},
		Page:  1,
		Limit: 10,
		Total: 1,
	}
	s.portalRepo.On("GetRenterLeases", s.ctx, s.renterID, s.tenantID, filters).Return(expected, nil)

	result, err := s.service.GetRenterLeases(s.ctx, s.renterID, s.tenantID, filters)

	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), result)
	assert.Len(s.T(), result.Leases, 1)
	assert.Equal(s.T(), "active", result.Leases[0].Status)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetRenterLeases_NoFilters() {
	filters := repositories.LeaseFilters{}
	expected := &repositories.PaginatedRenterLeases{
		Leases: []repositories.RenterLeaseDetail{},
		Total:  0,
	}
	s.portalRepo.On("GetRenterLeases", s.ctx, s.renterID, s.tenantID, filters).Return(expected, nil)

	result, err := s.service.GetRenterLeases(s.ctx, s.renterID, s.tenantID, filters)

	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), result)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetRenterLeases_RepoError() {
	filters := repositories.LeaseFilters{Page: 1, Limit: 20}
	repoErr := errors.New("connection failed")
	s.portalRepo.On("GetRenterLeases", s.ctx, s.renterID, s.tenantID, filters).Return(nil, repoErr)
	s.logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	result, err := s.service.GetRenterLeases(s.ctx, s.renterID, s.tenantID, filters)

	assert.Error(s.T(), err)
	assert.Nil(s.T(), result)
	assert.Equal(s.T(), repoErr, err)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetRenterLeases_EmptyIDs() {
	result, err := s.service.GetRenterLeases(s.ctx, domain.ID{}, s.tenantID, repositories.LeaseFilters{})

	assert.Error(s.T(), err)
	assert.Nil(s.T(), result)
}

// ─── GetRenterPayments ────────────────────────────────────────────────────────

func (s *RenterPortalServiceTestSuite) TestGetRenterPayments_Success() {
	leaseID := domain.NewID()
	filters := repositories.PaymentFilters{
		Year:    2025,
		LeaseID: &leaseID,
		Status:  "paid",
		Page:    1,
		Limit:   20,
	}
	expected := &repositories.PaginatedRenterPayments{
		Payments: []repositories.RenterPaymentDetail{
			{PaymentID: "pay-1", Amount: 500000, Status: "paid"},
		},
		Page:  1,
		Limit: 20,
		Total: 1,
	}
	s.portalRepo.On("GetRenterPayments", s.ctx, s.renterID, s.tenantID, filters).Return(expected, nil)

	result, err := s.service.GetRenterPayments(s.ctx, s.renterID, s.tenantID, filters)

	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), result)
	assert.Len(s.T(), result.Payments, 1)
	assert.Equal(s.T(), "paid", result.Payments[0].Status)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetRenterPayments_MinimalFilters() {
	filters := repositories.PaymentFilters{Page: 2, Limit: 5}
	expected := &repositories.PaginatedRenterPayments{
		Payments: []repositories.RenterPaymentDetail{},
		Page:     2,
		Limit:    5,
		Total:    0,
	}
	s.portalRepo.On("GetRenterPayments", s.ctx, s.renterID, s.tenantID, filters).Return(expected, nil)

	result, err := s.service.GetRenterPayments(s.ctx, s.renterID, s.tenantID, filters)

	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), result)
	assert.Equal(s.T(), 2, result.Page)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetRenterPayments_RepoError() {
	filters := repositories.PaymentFilters{}
	repoErr := errors.New("query failed")
	s.portalRepo.On("GetRenterPayments", s.ctx, s.renterID, s.tenantID, filters).Return(nil, repoErr)
	s.logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	result, err := s.service.GetRenterPayments(s.ctx, s.renterID, s.tenantID, filters)

	assert.Error(s.T(), err)
	assert.Nil(s.T(), result)
	s.portalRepo.AssertExpectations(s.T())
}

// stubRenterInvoicePayments is a test double for the IF-11 G2b invoice-native
// renter payment-history reader.
type stubRenterInvoicePayments struct {
	result *repositories.PaginatedRenterPayments
	called bool
}

func (s *stubRenterInvoicePayments) RenterPayments(_ context.Context, _, _ domain.ID, _ repositories.PaymentFilters) (*repositories.PaginatedRenterPayments, error) {
	s.called = true
	return s.result, nil
}

// stubRenterInvoiceDashboard is a test double for the IF-11 G2c invoice-native
// dashboard payment-cards reader.
type stubRenterInvoiceDashboard struct {
	next   *repositories.NextPaymentInfo
	recent []repositories.RecentPaymentInfo
	called bool
}

func (s *stubRenterInvoiceDashboard) DashboardPayments(_ context.Context, _, _ domain.ID) (*repositories.NextPaymentInfo, []repositories.RecentPaymentInfo, error) {
	s.called = true
	return s.next, s.recent, nil
}

// IF-11 G2c — an all-invoice renter's dashboard (no rent_payments cards) is
// populated with invoice-native next/recent payment cards.
func (s *RenterPortalServiceTestSuite) TestGetRenterDashboard_NoRentPayments_PopulatesInvoiceCards() {
	// schedule path returns a dashboard with no payment cards
	s.portalRepo.On("GetRenterDashboard", s.ctx, s.renterID, s.tenantID).
		Return(&repositories.RenterDashboardData{NextPayment: nil, RecentPayments: []repositories.RecentPaymentInfo{}}, nil)

	stub := &stubRenterInvoiceDashboard{
		next:   &repositories.NextPaymentInfo{PaymentID: "inv-next", Status: "pending", Amount: 500000},
		recent: []repositories.RecentPaymentInfo{{PaymentID: "inv-1", Status: "paid"}},
	}
	s.service.SetInvoiceDashboardReader(stub)

	result, err := s.service.GetRenterDashboard(s.ctx, s.renterID, s.tenantID)

	assert.NoError(s.T(), err)
	assert.True(s.T(), stub.called, "invoice dashboard reader should be used when schedule cards are empty")
	assert.NotNil(s.T(), result.NextPayment)
	assert.Equal(s.T(), "inv-next", result.NextPayment.PaymentID)
	assert.Len(s.T(), result.RecentPayments, 1)
	s.portalRepo.AssertExpectations(s.T())
}

// IF-11 G2c — a renter with schedule payment cards keeps them (invoice reader
// not consulted).
func (s *RenterPortalServiceTestSuite) TestGetRenterDashboard_HasScheduleCards_KeepsThem() {
	s.portalRepo.On("GetRenterDashboard", s.ctx, s.renterID, s.tenantID).
		Return(&repositories.RenterDashboardData{
			NextPayment:    &repositories.NextPaymentInfo{PaymentID: "sched-next"},
			RecentPayments: []repositories.RecentPaymentInfo{{PaymentID: "sched-1"}},
		}, nil)

	stub := &stubRenterInvoiceDashboard{}
	s.service.SetInvoiceDashboardReader(stub)

	result, err := s.service.GetRenterDashboard(s.ctx, s.renterID, s.tenantID)

	assert.NoError(s.T(), err)
	assert.False(s.T(), stub.called, "invoice reader must not be used when schedule cards exist")
	assert.Equal(s.T(), "sched-next", result.NextPayment.PaymentID)
	s.portalRepo.AssertExpectations(s.T())
}

// IF-11 G2b — a renter with zero rent_payments (all invoice-mode) serves the
// payment history from invoices instead of the empty schedule result.
func (s *RenterPortalServiceTestSuite) TestGetRenterPayments_NoRentPayments_SourcesFromInvoices() {
	filters := repositories.PaymentFilters{Page: 1, Limit: 20}
	// schedule repo returns empty (no rent_payments rows)
	s.portalRepo.On("GetRenterPayments", s.ctx, s.renterID, s.tenantID, filters).
		Return(&repositories.PaginatedRenterPayments{Payments: []repositories.RenterPaymentDetail{}, Total: 0, Page: 1, Limit: 20}, nil)

	stub := &stubRenterInvoicePayments{result: &repositories.PaginatedRenterPayments{
		Payments: []repositories.RenterPaymentDetail{{PaymentID: "inv-1", Status: "paid", Amount: 500000}},
		Total:    1, Page: 1, Limit: 20,
	}}
	s.service.SetInvoicePaymentsReader(stub)

	result, err := s.service.GetRenterPayments(s.ctx, s.renterID, s.tenantID, filters)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), int64(1), result.Total)
	assert.Len(s.T(), result.Payments, 1)
	assert.True(s.T(), stub.called, "invoice reader should be used when there are no rent_payments")
	s.portalRepo.AssertExpectations(s.T())
}

// IF-11 G2b — a renter with rent_payments (mixed / schedule) keeps the schedule
// history even when the invoice reader is wired.
func (s *RenterPortalServiceTestSuite) TestGetRenterPayments_HasRentPayments_KeepsSchedule() {
	filters := repositories.PaymentFilters{Page: 1, Limit: 20}
	s.portalRepo.On("GetRenterPayments", s.ctx, s.renterID, s.tenantID, filters).
		Return(&repositories.PaginatedRenterPayments{
			Payments: []repositories.RenterPaymentDetail{{PaymentID: "sched-1", Status: "paid"}},
			Total:    1, Page: 1, Limit: 20,
		}, nil)

	stub := &stubRenterInvoicePayments{}
	s.service.SetInvoicePaymentsReader(stub)

	result, err := s.service.GetRenterPayments(s.ctx, s.renterID, s.tenantID, filters)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), "sched-1", result.Payments[0].PaymentID)
	assert.False(s.T(), stub.called, "invoice reader must not be used when rent_payments exist")
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetRenterPayments_EmptyIDs() {
	result, err := s.service.GetRenterPayments(s.ctx, s.renterID, domain.ID{}, repositories.PaymentFilters{})

	assert.Error(s.T(), err)
	assert.Nil(s.T(), result)
}

// ─── GetRenterMessages ────────────────────────────────────────────────────────

func (s *RenterPortalServiceTestSuite) TestGetRenterMessages_Success() {
	filters := repositories.MessageFilters{
		Unread: true,
		Page:   1,
		Limit:  10,
	}
	topic := "Lease renewal"
	expected := &repositories.PaginatedRenterMessages{
		Messages: []repositories.RenterMessageInfo{
			{MessageID: "msg-1", Topic: &topic, MessageText: "Please sign the renewal"},
		},
		Page:  1,
		Limit: 10,
		Total: 1,
	}
	s.portalRepo.On("GetRenterMessages", s.ctx, s.renterID, s.tenantID, filters).Return(expected, nil)

	result, err := s.service.GetRenterMessages(s.ctx, s.renterID, s.tenantID, filters)

	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), result)
	assert.Len(s.T(), result.Messages, 1)
	assert.Equal(s.T(), "Please sign the renewal", result.Messages[0].MessageText)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetRenterMessages_AllMessages() {
	filters := repositories.MessageFilters{Unread: false, Page: 1, Limit: 20}
	expected := &repositories.PaginatedRenterMessages{
		Messages: []repositories.RenterMessageInfo{},
		Page:     1,
		Limit:    20,
		Total:    0,
	}
	s.portalRepo.On("GetRenterMessages", s.ctx, s.renterID, s.tenantID, filters).Return(expected, nil)

	result, err := s.service.GetRenterMessages(s.ctx, s.renterID, s.tenantID, filters)

	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), result)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetRenterMessages_RepoError() {
	filters := repositories.MessageFilters{Page: 1, Limit: 10}
	repoErr := errors.New("messages query error")
	s.portalRepo.On("GetRenterMessages", s.ctx, s.renterID, s.tenantID, filters).Return(nil, repoErr)
	s.logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	result, err := s.service.GetRenterMessages(s.ctx, s.renterID, s.tenantID, filters)

	assert.Error(s.T(), err)
	assert.Nil(s.T(), result)
	assert.Equal(s.T(), repoErr, err)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetRenterMessages_EmptyIDs() {
	result, err := s.service.GetRenterMessages(s.ctx, domain.ID{}, s.tenantID, repositories.MessageFilters{})

	assert.Error(s.T(), err)
	assert.Nil(s.T(), result)
}

// ─── SendMessage ──────────────────────────────────────────────────────────────

func (s *RenterPortalServiceTestSuite) TestSendMessage_ValidationEmptyTopic() {
	id, err := s.service.SendMessage(s.ctx, s.renterID, s.tenantID, "", "Hello agency!", nil)

	assert.Error(s.T(), err)
	assert.Empty(s.T(), id)
	assert.Contains(s.T(), err.Error(), "topic")
}

func (s *RenterPortalServiceTestSuite) TestSendMessage_ValidationEmptyMessage() {
	id, err := s.service.SendMessage(s.ctx, s.renterID, s.tenantID, "Lease query", "", nil)

	assert.Error(s.T(), err)
	assert.Empty(s.T(), id)
	assert.Contains(s.T(), err.Error(), "message_text")
}

func (s *RenterPortalServiceTestSuite) TestSendMessage_AgencyAdminNotFound() {
	lookupErr := errors.New("no agency admin found for tenant")
	s.portalRepo.On("GetAgencyAdminForTenant", s.ctx, s.tenantID).Return(domain.ID{}, lookupErr)
	s.logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	id, err := s.service.SendMessage(s.ctx, s.renterID, s.tenantID, "Lease query", "When can I renew?", nil)

	assert.Error(s.T(), err)
	assert.Empty(s.T(), id)
	assert.Contains(s.T(), err.Error(), "agency recipient")
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestSendMessage_Success() {
	adminID := domain.NewID()
	expectedMsgID := "created-message-id"

	s.portalRepo.On("GetAgencyAdminForTenant", s.ctx, s.tenantID).Return(adminID, nil)
	s.portalRepo.On("CreateMessage", s.ctx, repositories.CreateMessageInput{
		TenantID:    s.tenantID,
		SenderID:    s.renterID,
		RecipientID: adminID,
		Topic:       "Lease query",
		MessageText: "When can I renew my lease?",
		PropertyID:  nil,
	}).Return(expectedMsgID, nil)

	id, err := s.service.SendMessage(s.ctx, s.renterID, s.tenantID, "Lease query", "When can I renew my lease?", nil)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), expectedMsgID, id)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestSendMessage_SuccessWithPropertyID() {
	adminID := domain.NewID()
	propID := domain.NewID()
	expectedMsgID := "created-message-id-2"

	s.portalRepo.On("GetAgencyAdminForTenant", s.ctx, s.tenantID).Return(adminID, nil)
	s.portalRepo.On("CreateMessage", s.ctx, repositories.CreateMessageInput{
		TenantID:    s.tenantID,
		SenderID:    s.renterID,
		RecipientID: adminID,
		Topic:       "Maintenance follow-up",
		MessageText: "Has my request been processed?",
		PropertyID:  &propID,
	}).Return(expectedMsgID, nil)

	id, err := s.service.SendMessage(s.ctx, s.renterID, s.tenantID, "Maintenance follow-up", "Has my request been processed?", &propID)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), expectedMsgID, id)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestSendMessage_CreateMessageError() {
	adminID := domain.NewID()
	createErr := errors.New("insert message failed")

	s.portalRepo.On("GetAgencyAdminForTenant", s.ctx, s.tenantID).Return(adminID, nil)
	s.portalRepo.On("CreateMessage", s.ctx, mock.AnythingOfType("repositories.CreateMessageInput")).Return("", createErr)
	s.logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	id, err := s.service.SendMessage(s.ctx, s.renterID, s.tenantID, "Topic", "Message body", nil)

	assert.Error(s.T(), err)
	assert.Empty(s.T(), id)
	assert.Equal(s.T(), createErr, err)
	s.portalRepo.AssertExpectations(s.T())
}

// ─── GetRenterDocuments ───────────────────────────────────────────────────────

func (s *RenterPortalServiceTestSuite) TestGetRenterDocuments_Success() {
	filters := repositories.DocumentFilters{Page: 1, Limit: 20}
	amount := 350000.0
	currency := "XOF"
	leaseID := "550e8400-e29b-41d4-a716-446655440500"
	leaseNum := "LEASE-2024-001"
	expected := &repositories.PaginatedRenterDocuments{
		Documents: []repositories.RenterDocumentInfo{
			{
				DocumentID:   "doc-1",
				DocumentType: "invoice",
				Title:        "Rent Invoice — Mar 2026",
				Amount:       &amount,
				Currency:     &currency,
				Status:       "sent",
				DocumentDate: "2026-03-01",
				LeaseID:      &leaseID,
				LeaseNumber:  &leaseNum,
			},
		},
		Page:       1,
		Limit:      20,
		Total:      1,
		TotalPages: 1,
	}
	s.portalRepo.On("GetRenterDocuments", s.ctx, s.renterID, s.tenantID, filters).Return(expected, nil)

	result, err := s.service.GetRenterDocuments(s.ctx, s.renterID, s.tenantID, filters)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), expected, result)
	assert.Len(s.T(), result.Documents, 1)
	assert.Equal(s.T(), "invoice", result.Documents[0].DocumentType)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetRenterDocuments_RepoError() {
	filters := repositories.DocumentFilters{Page: 1, Limit: 20}
	repoErr := errors.New("database error")
	s.portalRepo.On("GetRenterDocuments", s.ctx, s.renterID, s.tenantID, filters).Return(nil, repoErr)
	s.logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	result, err := s.service.GetRenterDocuments(s.ctx, s.renterID, s.tenantID, filters)

	assert.Error(s.T(), err)
	assert.Nil(s.T(), result)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetRenterDocuments_EmptyIDs() {
	result, err := s.service.GetRenterDocuments(s.ctx, domain.ID{}, s.tenantID, repositories.DocumentFilters{})

	assert.Error(s.T(), err)
	assert.Nil(s.T(), result)
	assert.Contains(s.T(), err.Error(), "required")
}

func (s *RenterPortalServiceTestSuite) TestGetRenterDocuments_WithLeaseFilter() {
	leaseID := domain.NewID()
	filters := repositories.DocumentFilters{
		LeaseID: &leaseID,
		Page:    1,
		Limit:   20,
	}
	expected := &repositories.PaginatedRenterDocuments{
		Documents: []repositories.RenterDocumentInfo{},
		Page:      1,
		Limit:     20,
		Total:     0,
	}
	s.portalRepo.On("GetRenterDocuments", s.ctx, s.renterID, s.tenantID, filters).Return(expected, nil)

	result, err := s.service.GetRenterDocuments(s.ctx, s.renterID, s.tenantID, filters)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), expected, result)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetRenterDocuments_WithTypeFilter() {
	filters := repositories.DocumentFilters{
		DocumentType: "receipt",
		Page:         1,
		Limit:        20,
	}
	expected := &repositories.PaginatedRenterDocuments{
		Documents:  []repositories.RenterDocumentInfo{},
		Page:       1,
		Limit:      20,
		Total:      0,
		TotalPages: 0,
	}
	s.portalRepo.On("GetRenterDocuments", s.ctx, s.renterID, s.tenantID, filters).Return(expected, nil)

	result, err := s.service.GetRenterDocuments(s.ctx, s.renterID, s.tenantID, filters)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), expected, result)
	s.portalRepo.AssertExpectations(s.T())
}

// ─── GetDocumentDownloadURL ──────────────────────────────────────────────────

func (s *RenterPortalServiceTestSuite) TestGetDocumentDownloadURL_Success() {
	expectedURL := "https://s3.example.com/receipts/doc-123.pdf"
	s.portalRepo.On("GetDocumentDownloadURL", s.ctx, s.renterID, s.tenantID, "doc-123", "receipt").Return(expectedURL, nil)

	url, err := s.service.GetDocumentDownloadURL(s.ctx, s.renterID, s.tenantID, "doc-123", "receipt")

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), expectedURL, url)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetDocumentDownloadURL_NotFound() {
	repoErr := errors.New("receipt not found")
	s.portalRepo.On("GetDocumentDownloadURL", s.ctx, s.renterID, s.tenantID, "nonexistent", "receipt").Return("", repoErr)
	s.logger.On("Error", mock.AnythingOfType("string"), mock.Anything).Maybe()

	url, err := s.service.GetDocumentDownloadURL(s.ctx, s.renterID, s.tenantID, "nonexistent", "receipt")

	assert.Error(s.T(), err)
	assert.Empty(s.T(), url)
	s.portalRepo.AssertExpectations(s.T())
}

func (s *RenterPortalServiceTestSuite) TestGetDocumentDownloadURL_EmptyIDs() {
	url, err := s.service.GetDocumentDownloadURL(s.ctx, domain.ID{}, s.tenantID, "doc-123", "receipt")

	assert.Error(s.T(), err)
	assert.Empty(s.T(), url)
	assert.Contains(s.T(), err.Error(), "required")
}

func (s *RenterPortalServiceTestSuite) TestGetDocumentDownloadURL_EmptyDocumentID() {
	url, err := s.service.GetDocumentDownloadURL(s.ctx, s.renterID, s.tenantID, "", "receipt")

	assert.Error(s.T(), err)
	assert.Empty(s.T(), url)
	assert.Contains(s.T(), err.Error(), "document_id")
}

func (s *RenterPortalServiceTestSuite) TestGetDocumentDownloadURL_LeaseAgreement() {
	expectedURL := "https://s3.example.com/contracts/lease-villa.pdf"
	s.portalRepo.On("GetDocumentDownloadURL", s.ctx, s.renterID, s.tenantID, "lease-1", "lease_agreement").Return(expectedURL, nil)

	url, err := s.service.GetDocumentDownloadURL(s.ctx, s.renterID, s.tenantID, "lease-1", "lease_agreement")

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), expectedURL, url)
	s.portalRepo.AssertExpectations(s.T())
}

// ─── IF-7: billing-mode-routed outstanding re-point ──────────────────────────

// Flag ON + resolver wired: the dashboard's TotalOutstanding is recomputed from
// the arrears resolver (an invoice-mode lease reads the invoice ledger), not the
// legacy rent_payments figure the repository returned.
func (s *RenterPortalServiceTestSuite) TestGetRenterDashboard_RepointsOutstandingWhenFlagOn() {
	leaseID := domain.NewID()
	dashboard := &repositories.RenterDashboardData{
		AccountSummary: &repositories.RenterAccountSummary{TotalOutstanding: 999_000}, // legacy
		Leases:         []repositories.RenterLeaseInfo{{LeaseID: leaseID.String(), Status: "active"}},
	}
	s.portalRepo.On("GetRenterDashboard", s.ctx, s.renterID, s.tenantID).Return(dashboard, nil)

	leaseRepo := new(MockLeaseRepository)
	payRepo := new(MockRentPaymentRepository)
	leaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, s.tenantID).
		Return(&rentalDomain.Lease{BillingMode: rentalDomain.BillingModeInvoice}, nil)
	reader := &fakeInvoiceOutstandingReader{amount: domain.Money{Amount: 500_000, Currency: "XOF"}}
	resolver := NewLeaseArrearsResolver(leaseRepo, payRepo).WithInvoiceReader(reader)

	s.service.SetArrearsResolver(resolver)
	s.service.SetFeatureFlags(&config.FeatureFlags{InvoiceGenerationEnabled: true})

	result, err := s.service.GetRenterDashboard(s.ctx, s.renterID, s.tenantID)
	s.Require().NoError(err)
	s.Equal(float64(500_000), result.AccountSummary.TotalOutstanding, "re-pointed to invoice outstanding")
	s.True(reader.called, "invoice-mode lease must read the invoice ledger")
}

// Flag OFF: the legacy rent_payments-derived TotalOutstanding is left untouched
// even with the resolver wired (zero behaviour change in prod).
func (s *RenterPortalServiceTestSuite) TestGetRenterDashboard_FlagOffLeavesOutstandingUntouched() {
	dashboard := &repositories.RenterDashboardData{
		AccountSummary: &repositories.RenterAccountSummary{TotalOutstanding: 999_000},
		Leases:         []repositories.RenterLeaseInfo{{LeaseID: domain.NewID().String(), Status: "active"}},
	}
	s.portalRepo.On("GetRenterDashboard", s.ctx, s.renterID, s.tenantID).Return(dashboard, nil)

	s.service.SetArrearsResolver(NewLeaseArrearsResolver(new(MockLeaseRepository), new(MockRentPaymentRepository)))
	s.service.SetFeatureFlags(&config.FeatureFlags{InvoiceGenerationEnabled: false})

	result, err := s.service.GetRenterDashboard(s.ctx, s.renterID, s.tenantID)
	s.Require().NoError(err)
	s.Equal(float64(999_000), result.AccountSummary.TotalOutstanding, "flag OFF → legacy value untouched")
}

// portalFakeFigures is a LeaseInvoiceFiguresReader stub for the G2 summary re-point.
type portalFakeFigures struct {
	arrears, rentDue, recovered, unpaid int64
	called                              bool
}

func (f *portalFakeFigures) FiguresForLease(_ context.Context, _, _ domain.ID, _, _ time.Time) (int64, int64, int64, int64, error) {
	f.called = true
	return f.arrears, f.rentDue, f.recovered, f.unpaid, nil
}

// IF-11 G2: for an invoice-mode lease the account-summary money fields
// (due/paid/arrears) — zero from the schedule SQL — are re-pointed from the
// invoice ledger.
func (s *RenterPortalServiceTestSuite) TestGetRenterDashboard_RepointsSummaryMoneyForInvoiceMode() {
	leaseID := domain.NewID()
	dashboard := &repositories.RenterDashboardData{
		AccountSummary: &repositories.RenterAccountSummary{
			TotalOutstanding: 0, CurrentMonthDue: 0, CurrentMonthPaid: 0, TotalArrears: 0, // schedule SQL saw no rows
		},
		Leases: []repositories.RenterLeaseInfo{{
			LeaseID: leaseID.String(), Status: "active", BillingMode: string(rentalDomain.BillingModeInvoice),
		}},
	}
	s.portalRepo.On("GetRenterDashboard", s.ctx, s.renterID, s.tenantID).Return(dashboard, nil)

	leaseRepo := new(MockLeaseRepository)
	leaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, s.tenantID).
		Return(&rentalDomain.Lease{BillingMode: rentalDomain.BillingModeInvoice}, nil)
	resolver := NewLeaseArrearsResolver(leaseRepo, new(MockRentPaymentRepository)).
		WithInvoiceReader(&fakeInvoiceOutstandingReader{amount: domain.Money{Amount: 350_000, Currency: "XOF"}})
	figs := &portalFakeFigures{arrears: 300_000, rentDue: 200_000, recovered: 150_000, unpaid: 50_000}

	s.service.SetArrearsResolver(resolver)
	s.service.SetFeatureFlags(&config.FeatureFlags{InvoiceGenerationEnabled: true})
	s.service.SetInvoiceFiguresReader(figs)

	result, err := s.service.GetRenterDashboard(s.ctx, s.renterID, s.tenantID)
	s.Require().NoError(err)
	s.True(figs.called, "invoice-mode lease must read invoice figures for the summary")
	s.Equal(float64(200_000), result.AccountSummary.CurrentMonthDue)
	s.Equal(float64(150_000), result.AccountSummary.CurrentMonthPaid)
	s.Equal(float64(300_000), result.AccountSummary.TotalArrears)
	s.Equal(float64(350_000), result.AccountSummary.TotalOutstanding) // from the arrears resolver
}

// ─── Suite runner ─────────────────────────────────────────────────────────────

func TestRenterPortalServiceTestSuite(t *testing.T) {
	suite.Run(t, new(RenterPortalServiceTestSuite))
}
