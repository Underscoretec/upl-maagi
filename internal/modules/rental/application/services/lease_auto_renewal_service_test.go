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

// Note: MockLeaseRepository and MockLeaseAmendmentRepository are defined in test_mocks.go

// Helper function to create a test lease with auto-renewal settings
func createTestAutoRenewalLease(tenantID, leaseID, propertyID, createdBy domain.ID, status rentalDomain.LeaseStatus, autoRenewal bool, renewalMode string, noticeDays int) *rentalDomain.Lease {
	now := time.Now()
	startDate := now.AddDate(-1, 0, 0) // Started 1 year ago
	// Make the lease expire within the notice period (15 days from now, well within 30 day notice)
	endDate := now.AddDate(0, 0, 15)

	rentIncreaseBPS := 200 // 2% increase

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
		LeaseTerms: rentalDomain.LeaseTerms{
			AutoRenewal:             autoRenewal,
			AutoRenewalMode:         renewalMode,
			RenewalNoticePeriodDays: noticeDays,
			RentIncreaseOnRenewal:   &rentIncreaseBPS,
		},
		CreatedBy: createdBy,
		UpdatedBy: createdBy,
	}
	lease.ID = leaseID

	return lease
}

// FindAutoRenewableLeases Tests

func TestAutoRenewal_FindAutoRenewableLeases_Success(t *testing.T) {
	tenantID, userID, leaseID, propertyID, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	config := AutoRenewalConfig{
		DefaultRenewalDurationMonths: 12,
		MaxConsecutiveAutoRenewals:   5,
		RequireAgencyConfirmation:    false,
	}

	service := NewLeaseAutoRenewalService(mockLeaseRepo, mockAmendmentRepo, nil, nil, nil, config)

	// Create a lease that is eligible for auto-renewal
	testLease := createTestAutoRenewalLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusActive, true, AutoRenewalModeNewLease, 30)

	mockLeaseRepo.On("FindExpiringLeases", mock.Anything, 60, tenantID).Return([]*rentalDomain.Lease{testLease}, nil)

	leases, err := service.FindAutoRenewableLeases(context.Background(), tenantID)

	require.NoError(t, err)
	assert.Len(t, leases, 1)
	if len(leases) > 0 {
		assert.Equal(t, leaseID, leases[0].ID)
	}

	mockLeaseRepo.AssertExpectations(t)
}

func TestAutoRenewal_FindAutoRenewableLeases_FiltersNonAutoRenewal(t *testing.T) {
	tenantID, userID, leaseID, propertyID, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	config := AutoRenewalConfig{}
	service := NewLeaseAutoRenewalService(mockLeaseRepo, mockAmendmentRepo, nil, nil, nil, config)

	// Create a lease with auto-renewal disabled
	testLease := createTestAutoRenewalLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusActive, false, "", 30)

	mockLeaseRepo.On("FindExpiringLeases", mock.Anything, 60, tenantID).Return([]*rentalDomain.Lease{testLease}, nil)

	leases, err := service.FindAutoRenewableLeases(context.Background(), tenantID)

	require.NoError(t, err)
	assert.Len(t, leases, 0)

	mockLeaseRepo.AssertExpectations(t)
}

func TestAutoRenewal_FindAutoRenewableLeases_FiltersInactiveLeases(t *testing.T) {
	tenantID, userID, leaseID, propertyID, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	config := AutoRenewalConfig{}
	service := NewLeaseAutoRenewalService(mockLeaseRepo, mockAmendmentRepo, nil, nil, nil, config)

	// Create a lease that is expired (not active)
	testLease := createTestAutoRenewalLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusExpired, true, AutoRenewalModeNewLease, 30)

	mockLeaseRepo.On("FindExpiringLeases", mock.Anything, 60, tenantID).Return([]*rentalDomain.Lease{testLease}, nil)

	leases, err := service.FindAutoRenewableLeases(context.Background(), tenantID)

	require.NoError(t, err)
	assert.Len(t, leases, 0)

	mockLeaseRepo.AssertExpectations(t)
}

func TestAutoRenewal_FindAutoRenewableLeases_FiltersAlreadyRenewed(t *testing.T) {
	tenantID, userID, leaseID, propertyID, _ := createTestIDs()
	newLeaseID := domain.NewID()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	config := AutoRenewalConfig{}
	service := NewLeaseAutoRenewalService(mockLeaseRepo, mockAmendmentRepo, nil, nil, nil, config)

	// Create a lease that has already been renewed
	testLease := createTestAutoRenewalLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusActive, true, AutoRenewalModeNewLease, 30)
	testLease.RenewedToLeaseID = &newLeaseID

	mockLeaseRepo.On("FindExpiringLeases", mock.Anything, 60, tenantID).Return([]*rentalDomain.Lease{testLease}, nil)

	leases, err := service.FindAutoRenewableLeases(context.Background(), tenantID)

	require.NoError(t, err)
	assert.Len(t, leases, 0)

	mockLeaseRepo.AssertExpectations(t)
}

func TestAutoRenewal_FindAutoRenewableLeases_FiltersBeforeNoticeWindow(t *testing.T) {
	tenantID, userID, leaseID, propertyID, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	config := AutoRenewalConfig{}
	service := NewLeaseAutoRenewalService(mockLeaseRepo, mockAmendmentRepo, nil, nil, nil, config)

	// Create a lease that expires in 90 days (outside the notice window)
	now := time.Now()
	testLease := createTestAutoRenewalLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusActive, true, AutoRenewalModeNewLease, 30)
	testLease.EndDate = now.AddDate(0, 0, 90) // Expires in 90 days

	mockLeaseRepo.On("FindExpiringLeases", mock.Anything, 60, tenantID).Return([]*rentalDomain.Lease{testLease}, nil)

	leases, err := service.FindAutoRenewableLeases(context.Background(), tenantID)

	require.NoError(t, err)
	assert.Len(t, leases, 0)

	mockLeaseRepo.AssertExpectations(t)
}

// ProcessAutoRenewal Tests

func TestAutoRenewal_ProcessAutoRenewal_LeaseNotFound(t *testing.T) {
	tenantID, _, leaseID, _, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	config := AutoRenewalConfig{}
	service := NewLeaseAutoRenewalService(mockLeaseRepo, mockAmendmentRepo, nil, nil, nil, config)

	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(nil, fmt.Errorf("not found"))

	result, err := service.ProcessAutoRenewal(context.Background(), leaseID, tenantID)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrLeaseNotFound)
	assert.Nil(t, result)

	mockLeaseRepo.AssertExpectations(t)
}

func TestAutoRenewal_ProcessAutoRenewal_AutoRenewalNotEnabled(t *testing.T) {
	tenantID, userID, leaseID, propertyID, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	config := AutoRenewalConfig{}
	service := NewLeaseAutoRenewalService(mockLeaseRepo, mockAmendmentRepo, nil, nil, nil, config)

	// Create a lease with auto-renewal disabled
	testLease := createTestAutoRenewalLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusActive, false, "", 30)

	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(testLease, nil)

	result, err := service.ProcessAutoRenewal(context.Background(), leaseID, tenantID)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrAutoRenewalNotEnabled)
	assert.Nil(t, result)

	mockLeaseRepo.AssertExpectations(t)
}

func TestAutoRenewal_ProcessAutoRenewal_LeaseNotActive(t *testing.T) {
	tenantID, userID, leaseID, propertyID, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	config := AutoRenewalConfig{}
	service := NewLeaseAutoRenewalService(mockLeaseRepo, mockAmendmentRepo, nil, nil, nil, config)

	// Create a lease that is not active
	testLease := createTestAutoRenewalLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusExpired, true, AutoRenewalModeNewLease, 30)

	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(testLease, nil)

	result, err := service.ProcessAutoRenewal(context.Background(), leaseID, tenantID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "lease status must be active")
	assert.Nil(t, result)

	mockLeaseRepo.AssertExpectations(t)
}

func TestAutoRenewal_ProcessAutoRenewal_LeaseAlreadyRenewed(t *testing.T) {
	tenantID, userID, leaseID, propertyID, _ := createTestIDs()
	newLeaseID := domain.NewID()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	config := AutoRenewalConfig{}
	service := NewLeaseAutoRenewalService(mockLeaseRepo, mockAmendmentRepo, nil, nil, nil, config)

	// Create a lease that has already been renewed
	testLease := createTestAutoRenewalLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusActive, true, AutoRenewalModeNewLease, 30)
	testLease.RenewedToLeaseID = &newLeaseID

	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(testLease, nil)

	result, err := service.ProcessAutoRenewal(context.Background(), leaseID, tenantID)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrLeaseAlreadyRenewed)
	assert.Nil(t, result)

	mockLeaseRepo.AssertExpectations(t)
}

// OptOutRenewal Tests

func TestAutoRenewal_OptOutRenewal_Success(t *testing.T) {
	tenantID, userID, leaseID, propertyID, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	config := AutoRenewalConfig{}
	service := NewLeaseAutoRenewalService(mockLeaseRepo, mockAmendmentRepo, nil, nil, nil, config)

	testLease := createTestAutoRenewalLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusActive, true, AutoRenewalModeNewLease, 30)

	req := OptOutRenewalRequest{
		Reason: "Tenant requested manual renewal process",
	}

	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(testLease, nil)
	mockLeaseRepo.On("Update", mock.Anything, mock.AnythingOfType("*domain.Lease")).Return(nil)

	err := service.OptOutRenewal(context.Background(), leaseID, tenantID, userID, req)

	require.NoError(t, err)

	mockLeaseRepo.AssertExpectations(t)

	// Verify that auto-renewal was disabled
	mockLeaseRepo.AssertCalled(t, "Update", mock.Anything, mock.MatchedBy(func(lease *rentalDomain.Lease) bool {
		return !lease.LeaseTerms.AutoRenewal
	}))
}

func TestAutoRenewal_OptOutRenewal_LeaseNotFound(t *testing.T) {
	tenantID, userID, leaseID, _, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	config := AutoRenewalConfig{}
	service := NewLeaseAutoRenewalService(mockLeaseRepo, mockAmendmentRepo, nil, nil, nil, config)

	req := OptOutRenewalRequest{
		Reason: "Test reason",
	}

	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(nil, fmt.Errorf("not found"))

	err := service.OptOutRenewal(context.Background(), leaseID, tenantID, userID, req)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrLeaseNotFound)

	mockLeaseRepo.AssertExpectations(t)
}

func TestAutoRenewal_OptOutRenewal_AutoRenewalNotEnabled(t *testing.T) {
	tenantID, userID, leaseID, propertyID, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	config := AutoRenewalConfig{}
	service := NewLeaseAutoRenewalService(mockLeaseRepo, mockAmendmentRepo, nil, nil, nil, config)

	// Create a lease with auto-renewal disabled
	testLease := createTestAutoRenewalLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusActive, false, "", 30)

	req := OptOutRenewalRequest{
		Reason: "Test reason",
	}

	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(testLease, nil)

	err := service.OptOutRenewal(context.Background(), leaseID, tenantID, userID, req)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrAutoRenewalNotEnabled)

	mockLeaseRepo.AssertExpectations(t)
}

func TestAutoRenewal_OptOutRenewal_LeaseNotActive(t *testing.T) {
	tenantID, userID, leaseID, propertyID, _ := createTestIDs()

	mockLeaseRepo := new(MockLeaseRepository)
	mockAmendmentRepo := new(MockLeaseAmendmentRepository)

	config := AutoRenewalConfig{}
	service := NewLeaseAutoRenewalService(mockLeaseRepo, mockAmendmentRepo, nil, nil, nil, config)

	// Create a lease that is not active
	testLease := createTestAutoRenewalLease(tenantID, leaseID, propertyID, userID, rentalDomain.LeaseStatusExpired, true, AutoRenewalModeNewLease, 30)

	req := OptOutRenewalRequest{
		Reason: "Test reason",
	}

	mockLeaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(testLease, nil)

	err := service.OptOutRenewal(context.Background(), leaseID, tenantID, userID, req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "can only opt out of active leases")

	mockLeaseRepo.AssertExpectations(t)
}
