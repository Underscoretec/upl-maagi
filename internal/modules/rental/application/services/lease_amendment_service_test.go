package services

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// MockLeaseAmendmentRepository implements the LeaseAmendmentRepository interface
type MockLeaseAmendmentRepository struct {
	mock.Mock
}

func (m *MockLeaseAmendmentRepository) Create(ctx context.Context, amendment *rentalDomain.LeaseAmendment) error {
	args := m.Called(ctx, amendment)
	return args.Error(0)
}

func (m *MockLeaseAmendmentRepository) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.LeaseAmendment, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.LeaseAmendment), args.Error(1)
}

func (m *MockLeaseAmendmentRepository) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.LeaseAmendment, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.LeaseAmendment), args.Error(1)
}

func (m *MockLeaseAmendmentRepository) Update(ctx context.Context, amendment *rentalDomain.LeaseAmendment) error {
	args := m.Called(ctx, amendment)
	return args.Error(0)
}

func (m *MockLeaseAmendmentRepository) FindByLeaseID(ctx context.Context, leaseID, tenantID domain.ID) ([]*rentalDomain.LeaseAmendment, error) {
	args := m.Called(ctx, leaseID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.LeaseAmendment), args.Error(1)
}

func (m *MockLeaseAmendmentRepository) FindByStatus(ctx context.Context, status rentalDomain.AmendmentStatus, tenantID domain.ID) ([]*rentalDomain.LeaseAmendment, error) {
	args := m.Called(ctx, status, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*rentalDomain.LeaseAmendment), args.Error(1)
}

func (m *MockLeaseAmendmentRepository) CountByLeaseID(ctx context.Context, leaseID, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, leaseID, tenantID)
	return args.Get(0).(int64), args.Error(1)
}

// Test helper functions

func createTestIDs() (tenantID, userID, leaseID, propertyID, amendmentID domain.ID) {
	tenantID = domain.NewID()
	userID = domain.NewID()
	leaseID = domain.NewID()
	propertyID = domain.NewID()
	amendmentID = domain.NewID()
	return
}

func createTestLease(tenantID, leaseID, propertyID, createdBy domain.ID, status rentalDomain.LeaseStatus) *rentalDomain.Lease {
	now := time.Now()
	startDate := now
	endDate := now.AddDate(1, 0, 0)

	lease := &rentalDomain.Lease{
		AggregateRoot: domain.NewAggregateRoot(leaseID, tenantID, createdBy),
		LeaseNumber:   "LSE-2024-001",
		PropertyID:    propertyID,
		Status:        status,
		StartDate:     startDate,
		EndDate:       endDate,
		MonthlyRent: domain.Money{
			Amount:   1000.00,
			Currency: "CAD",
		},
		SecurityDeposit: domain.Money{
			Amount:   1000.00,
			Currency: "CAD",
		},
		CreatedBy: createdBy,
		UpdatedBy: createdBy,
	}
	lease.ID = leaseID

	return lease
}

func createTestAmendment(tenantID, leaseID, amendmentID, createdBy domain.ID, status rentalDomain.AmendmentStatus) *rentalDomain.LeaseAmendment {
	effectiveDate := time.Now().AddDate(0, 1, 0)

	amendment := &rentalDomain.LeaseAmendment{
		AggregateRoot:   domain.NewAggregateRoot(amendmentID, tenantID, createdBy),
		LeaseID:         leaseID,
		AmendmentNumber: "AMD-0001",
		EffectiveDate:   effectiveDate,
		Description:     "Test amendment",
		AmendmentType:   rentalDomain.AmendmentTypeRentChange,
		Status:          status,
		CreatedBy:       createdBy,
		UpdatedBy:       createdBy,
	}
	amendment.ID = amendmentID

	return amendment
}

// CreateAmendment Tests

func TestCreateAmendment_Success_WithRentChange(t *testing.T) {
	tenantID, userID, leaseID, propertyID, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, mockLeaseRepo, nil)

	testLease := createTestLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusActive)

	newRent := domain.Money{Amount: 1200.00, Currency: "CAD"}
	effectiveDate := time.Now().AddDate(0, 1, 0)

	req := CreateAmendmentRequest{
		LeaseID:       leaseID,
		AmendmentType: rentalDomain.AmendmentTypeRentChange,
		EffectiveDate: effectiveDate,
		Description:   "Rent increase for year 2",
		NewRent:       &newRent,
	}

	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(testLease, nil)
	mockAmendmentRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.LeaseAmendment")).Return(nil)

	amendment, err := service.CreateAmendment(context.Background(), req, tenantID, userID)

	require.NoError(t, err)
	require.NotNil(t, amendment)
	assert.Equal(t, leaseID, amendment.LeaseID)
	assert.Equal(t, rentalDomain.AmendmentTypeRentChange, amendment.AmendmentType)
	assert.Equal(t, rentalDomain.AmendmentStatusDraft, amendment.Status)
	assert.NotNil(t, amendment.NewRent)
	assert.Equal(t, newRent.Amount, amendment.NewRent.Amount)
	assert.NotNil(t, amendment.PreviousRent)
	assert.Equal(t, testLease.MonthlyRent.Amount, amendment.PreviousRent.Amount)

	mockLeaseRepo.AssertExpectations(t)
	mockAmendmentRepo.AssertExpectations(t)
}

func TestCreateAmendment_Success_WithTermExtension(t *testing.T) {
	tenantID, userID, leaseID, propertyID, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, mockLeaseRepo, nil)

	testLease := createTestLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusActive)

	newEndDate := testLease.EndDate.AddDate(1, 0, 0)
	effectiveDate := time.Now().AddDate(0, 1, 0)

	req := CreateAmendmentRequest{
		LeaseID:       leaseID,
		AmendmentType: rentalDomain.AmendmentTypeTermExtension,
		EffectiveDate: effectiveDate,
		Description:   "Extend lease by one year",
		NewEndDate:    &newEndDate,
	}

	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(testLease, nil)
	mockAmendmentRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.LeaseAmendment")).Return(nil)

	amendment, err := service.CreateAmendment(context.Background(), req, tenantID, userID)

	require.NoError(t, err)
	require.NotNil(t, amendment)
	assert.Equal(t, rentalDomain.AmendmentTypeTermExtension, amendment.AmendmentType)
	assert.NotNil(t, amendment.NewEndDate)
	assert.Equal(t, newEndDate, *amendment.NewEndDate)
	assert.NotNil(t, amendment.PreviousEndDate)

	mockLeaseRepo.AssertExpectations(t)
	mockAmendmentRepo.AssertExpectations(t)
}

func TestCreateAmendment_LeaseNotFound(t *testing.T) {
	tenantID, userID, leaseID, _, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, mockLeaseRepo, nil)

	req := CreateAmendmentRequest{
		LeaseID:       leaseID,
		AmendmentType: rentalDomain.AmendmentTypeRentChange,
		EffectiveDate: time.Now().AddDate(0, 1, 0),
		Description:   "Test amendment",
	}

	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(nil, fmt.Errorf("not found"))

	amendment, err := service.CreateAmendment(context.Background(), req, tenantID, userID)

	assert.Error(t, err)
	assert.Equal(t, ErrLeaseNotFound, err)
	assert.Nil(t, amendment)

	mockLeaseRepo.AssertExpectations(t)
}

func TestCreateAmendment_LeaseNotActive(t *testing.T) {
	tenantID, userID, leaseID, propertyID, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, mockLeaseRepo, nil)

	testLease := createTestLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusExpired)

	req := CreateAmendmentRequest{
		LeaseID:       leaseID,
		AmendmentType: rentalDomain.AmendmentTypeRentChange,
		EffectiveDate: time.Now().AddDate(0, 1, 0),
		Description:   "Test amendment",
	}

	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(testLease, nil)

	amendment, err := service.CreateAmendment(context.Background(), req, tenantID, userID)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrAmendmentLeaseNotActive)
	assert.Nil(t, amendment)

	mockLeaseRepo.AssertExpectations(t)
}

// GetAmendment Tests

func TestGetAmendment_Success(t *testing.T) {
	tenantID, userID, leaseID, _, amendmentID := createTestIDs()

	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, nil, nil)

	testAmendment := createTestAmendment(tenantID, leaseID, amendmentID, userID, rentalDomain.AmendmentStatusDraft)

	mockAmendmentRepo.On("GetByIDWithTenant", mock.Anything, amendmentID, tenantID).Return(testAmendment, nil)

	amendment, err := service.GetAmendment(context.Background(), amendmentID, tenantID)

	require.NoError(t, err)
	require.NotNil(t, amendment)
	assert.Equal(t, amendmentID, amendment.ID)
	assert.Equal(t, leaseID, amendment.LeaseID)

	mockAmendmentRepo.AssertExpectations(t)
}

func TestGetAmendment_NotFound(t *testing.T) {
	tenantID, _, _, _, amendmentID := createTestIDs()

	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, nil, nil)

	mockAmendmentRepo.On("GetByIDWithTenant", mock.Anything, amendmentID, tenantID).Return(nil, fmt.Errorf("not found"))

	amendment, err := service.GetAmendment(context.Background(), amendmentID, tenantID)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrAmendmentNotFound)
	assert.Nil(t, amendment)

	mockAmendmentRepo.AssertExpectations(t)
}

// ListAmendments Tests

func TestListAmendments_Success(t *testing.T) {
	tenantID, userID, leaseID, _, amendmentID1 := createTestIDs()
	amendmentID2 := domain.NewID()

	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, nil, nil)

	testAmendment1 := createTestAmendment(tenantID, leaseID, amendmentID1, userID, rentalDomain.AmendmentStatusDraft)
	testAmendment2 := createTestAmendment(tenantID, leaseID, amendmentID2, userID, rentalDomain.AmendmentStatusApproved)

	expectedAmendments := []*rentalDomain.LeaseAmendment{testAmendment1, testAmendment2}

	mockAmendmentRepo.On("FindByLeaseID", mock.Anything, leaseID, tenantID).Return(expectedAmendments, nil)

	amendments, err := service.ListAmendments(context.Background(), leaseID, tenantID)

	require.NoError(t, err)
	require.NotNil(t, amendments)
	assert.Len(t, amendments, 2)

	mockAmendmentRepo.AssertExpectations(t)
}

// UpdateAmendment Tests

func TestUpdateAmendment_Success(t *testing.T) {
	tenantID, userID, leaseID, propertyID, amendmentID := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, mockLeaseRepo, nil)

	testAmendment := createTestAmendment(tenantID, leaseID, amendmentID, userID, rentalDomain.AmendmentStatusDraft)
	testLease := createTestLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusActive)

	newDescription := "Updated description"
	newRent := domain.Money{Amount: 1300.00, Currency: "CAD"}

	req := UpdateAmendmentRequest{
		Description: &newDescription,
		NewRent:     &newRent,
	}

	mockAmendmentRepo.On("GetByIDWithTenant", mock.Anything, amendmentID, tenantID).Return(testAmendment, nil)
	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(testLease, nil)
	mockAmendmentRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.LeaseAmendment")).Return(nil)

	amendment, err := service.UpdateAmendment(context.Background(), amendmentID, tenantID, userID, req)

	require.NoError(t, err)
	require.NotNil(t, amendment)
	assert.Equal(t, newDescription, amendment.Description)
	assert.NotNil(t, amendment.NewRent)
	assert.Equal(t, newRent.Amount, amendment.NewRent.Amount)

	mockLeaseRepo.AssertExpectations(t)
	mockAmendmentRepo.AssertExpectations(t)
}

func TestUpdateAmendment_FailsForNonDraft(t *testing.T) {
	tenantID, userID, leaseID, _, amendmentID := createTestIDs()

	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, nil, nil)

	testAmendment := createTestAmendment(tenantID, leaseID, amendmentID, userID, rentalDomain.AmendmentStatusApproved)

	newDescription := "Updated description"
	req := UpdateAmendmentRequest{
		Description: &newDescription,
	}

	mockAmendmentRepo.On("GetByIDWithTenant", mock.Anything, amendmentID, tenantID).Return(testAmendment, nil)

	amendment, err := service.UpdateAmendment(context.Background(), amendmentID, tenantID, userID, req)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrAmendmentNotEditable)
	assert.Nil(t, amendment)

	mockAmendmentRepo.AssertExpectations(t)
}

// ApproveAmendment Tests

func TestApproveAmendment_Success_RentChange(t *testing.T) {
	tenantID, userID, leaseID, propertyID, amendmentID := createTestIDs()
	approvedBy := domain.NewID()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, mockLeaseRepo, nil)

	testAmendment := createTestAmendment(tenantID, leaseID, amendmentID, userID, rentalDomain.AmendmentStatusDraft)
	testLease := createTestLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusActive)

	// Set rent change on amendment
	newRent := domain.Money{Amount: 1200.00, Currency: "CAD"}
	testAmendment.SetRentChange(testLease.MonthlyRent, newRent)

	req := ApproveAmendmentRequest{}

	mockAmendmentRepo.On("GetByIDWithTenant", mock.Anything, amendmentID, tenantID).Return(testAmendment, nil)
	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(testLease, nil)
	mockLeaseRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.Lease")).Return(nil)
	mockAmendmentRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.LeaseAmendment")).Return(nil)

	amendment, err := service.ApproveAmendment(context.Background(), amendmentID, tenantID, approvedBy, req)

	require.NoError(t, err)
	require.NotNil(t, amendment)
	assert.Equal(t, rentalDomain.AmendmentStatusApproved, amendment.Status)
	assert.NotNil(t, amendment.ApprovedBy)
	assert.Equal(t, approvedBy, *amendment.ApprovedBy)
	assert.NotNil(t, amendment.ApprovedAt)

	mockLeaseRepo.AssertExpectations(t)
	mockAmendmentRepo.AssertExpectations(t)

	// Verify that the lease was updated with new rent
	mockLeaseRepo.AssertCalled(t, "Update", mock.Anything, mock.MatchedBy(func(lease *rentalDomain.Lease) bool {
		return lease.MonthlyRent.Amount == newRent.Amount
	}))
}

func TestApproveAmendment_Success_EndDateChange(t *testing.T) {
	tenantID, userID, leaseID, propertyID, amendmentID := createTestIDs()
	approvedBy := domain.NewID()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, mockLeaseRepo, nil)

	testAmendment := createTestAmendment(tenantID, leaseID, amendmentID, userID, rentalDomain.AmendmentStatusDraft)
	testLease := createTestLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusActive)

	// Set end date change on amendment
	newEndDate := testLease.EndDate.AddDate(1, 0, 0)
	testAmendment.SetEndDateChange(testLease.EndDate, newEndDate)

	req := ApproveAmendmentRequest{}

	mockAmendmentRepo.On("GetByIDWithTenant", mock.Anything, amendmentID, tenantID).Return(testAmendment, nil)
	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(testLease, nil)
	mockLeaseRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.Lease")).Return(nil)
	mockAmendmentRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.LeaseAmendment")).Return(nil)

	amendment, err := service.ApproveAmendment(context.Background(), amendmentID, tenantID, approvedBy, req)

	require.NoError(t, err)
	require.NotNil(t, amendment)
	assert.Equal(t, rentalDomain.AmendmentStatusApproved, amendment.Status)

	mockLeaseRepo.AssertExpectations(t)
	mockAmendmentRepo.AssertExpectations(t)

	// Verify that the lease was updated with new end date
	mockLeaseRepo.AssertCalled(t, "Update", mock.Anything, mock.MatchedBy(func(lease *rentalDomain.Lease) bool {
		return lease.EndDate.Equal(newEndDate)
	}))
}

func TestApproveAmendment_NotFound(t *testing.T) {
	tenantID, _, _, _, amendmentID := createTestIDs()
	approvedBy := domain.NewID()

	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, nil, nil)

	req := ApproveAmendmentRequest{}

	mockAmendmentRepo.On("GetByIDWithTenant", mock.Anything, amendmentID, tenantID).Return(nil, fmt.Errorf("not found"))

	amendment, err := service.ApproveAmendment(context.Background(), amendmentID, tenantID, approvedBy, req)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrAmendmentNotFound)
	assert.Nil(t, amendment)

	mockAmendmentRepo.AssertExpectations(t)
}

func TestApproveAmendment_LeaseNotActive(t *testing.T) {
	tenantID, userID, leaseID, propertyID, amendmentID := createTestIDs()
	approvedBy := domain.NewID()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, mockLeaseRepo, nil)

	testAmendment := createTestAmendment(tenantID, leaseID, amendmentID, userID, rentalDomain.AmendmentStatusDraft)
	testLease := createTestLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusExpired)

	req := ApproveAmendmentRequest{}

	mockAmendmentRepo.On("GetByIDWithTenant", mock.Anything, amendmentID, tenantID).Return(testAmendment, nil)
	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(testLease, nil)

	amendment, err := service.ApproveAmendment(context.Background(), amendmentID, tenantID, approvedBy, req)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrAmendmentLeaseNotActive)
	assert.Nil(t, amendment)

	mockLeaseRepo.AssertExpectations(t)
	mockAmendmentRepo.AssertExpectations(t)
}

// RejectAmendment Tests

func TestRejectAmendment_Success(t *testing.T) {
	tenantID, userID, leaseID, _, amendmentID := createTestIDs()
	rejectedBy := domain.NewID()

	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, nil, nil)

	testAmendment := createTestAmendment(tenantID, leaseID, amendmentID, userID, rentalDomain.AmendmentStatusDraft)

	reason := "Changes not acceptable"
	req := RejectAmendmentRequest{
		Reason: reason,
	}

	mockAmendmentRepo.On("GetByIDWithTenant", mock.Anything, amendmentID, tenantID).Return(testAmendment, nil)
	mockAmendmentRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.LeaseAmendment")).Return(nil)

	amendment, err := service.RejectAmendment(context.Background(), amendmentID, tenantID, rejectedBy, req)

	require.NoError(t, err)
	require.NotNil(t, amendment)
	assert.Equal(t, rentalDomain.AmendmentStatusRejected, amendment.Status)
	assert.NotNil(t, amendment.RejectedBy)
	assert.Equal(t, rejectedBy, *amendment.RejectedBy)
	assert.NotNil(t, amendment.RejectedAt)
	assert.Equal(t, reason, amendment.RejectionReason)

	mockAmendmentRepo.AssertExpectations(t)
}

func TestRejectAmendment_NotFound(t *testing.T) {
	tenantID, _, _, _, amendmentID := createTestIDs()
	rejectedBy := domain.NewID()

	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	service := NewLeaseAmendmentService(mockAmendmentRepo, nil, nil)

	req := RejectAmendmentRequest{
		Reason: "Not applicable",
	}

	mockAmendmentRepo.On("GetByIDWithTenant", mock.Anything, amendmentID, tenantID).Return(nil, fmt.Errorf("not found"))

	amendment, err := service.RejectAmendment(context.Background(), amendmentID, tenantID, rejectedBy, req)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrAmendmentNotFound)
	assert.Nil(t, amendment)

	mockAmendmentRepo.AssertExpectations(t)
}
