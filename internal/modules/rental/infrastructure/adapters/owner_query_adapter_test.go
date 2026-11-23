package adapters

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	ownerInterfaces "maagi/internal/modules/owner/application/interfaces"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Mock: LeaseRepository
// ---------------------------------------------------------------------------

type mockLeaseRepository struct {
	mock.Mock
}

func (m *mockLeaseRepository) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.Lease, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.Lease), args.Error(1)
}

// Remaining LeaseRepository methods — not exercised by OwnerQueryAdapter.

func (m *mockLeaseRepository) Create(ctx context.Context, lease *rentalDomain.Lease) error {
	return m.Called(ctx, lease).Error(0)
}
func (m *mockLeaseRepository) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.Lease, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) Update(ctx context.Context, lease *rentalDomain.Lease) error {
	return m.Called(ctx, lease).Error(0)
}
func (m *mockLeaseRepository) Delete(ctx context.Context, id domain.ID) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockLeaseRepository) FindByLeaseNumber(ctx context.Context, leaseNumber string, tenantID domain.ID) (*rentalDomain.Lease, error) {
	args := m.Called(ctx, leaseNumber, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) FindByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, propertyID, tenantID)
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) FindByUnit(ctx context.Context, unitID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, unitID, tenantID)
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) FindByTenant(ctx context.Context, tenantUserID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, tenantUserID, tenantID)
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) FindByLandlord(ctx context.Context, landlordID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, landlordID, tenantID)
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) FindByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, status, tenantID)
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) FindActiveLeases(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) FindExpiringLeases(ctx context.Context, withinDays int, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, withinDays, tenantID)
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) FindRenewableLeases(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) FindByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) FindStartingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) FindEndingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, startDate, endDate, tenantID)
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, tenantID, offset, limit)
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) ListWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters, offset, limit int) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, tenantID, filters, offset, limit)
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}
func (m *mockLeaseRepository) CountWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.LeaseListFilters) (int64, error) {
	args := m.Called(ctx, tenantID, filters)
	return args.Get(0).(int64), args.Error(1)
}
func (m *mockLeaseRepository) CountByStatus(ctx context.Context, status rentalDomain.LeaseStatus, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, status, tenantID)
	return args.Get(0).(int64), args.Error(1)
}
func (m *mockLeaseRepository) Search(ctx context.Context, criteria rentalDomain.LeaseSearchCriteria) ([]*rentalDomain.Lease, error) {
	args := m.Called(ctx, criteria)
	return args.Get(0).([]*rentalDomain.Lease), args.Error(1)
}
func (m *mockLeaseRepository) UpdateLeaseParty(ctx context.Context, party *rentalDomain.LeaseParty) error {
	return m.Called(ctx, party).Error(0)
}
func (m *mockLeaseRepository) FindActiveByRenterID(ctx context.Context, renterID, tenantID domain.ID) ([]*rentalDomain.Lease, error) {
	return nil, nil
}
func (m *mockLeaseRepository) GetLeaseStats(ctx context.Context, tenantID domain.ID) (*rentalDomain.LeaseStats, error) {
	return &rentalDomain.LeaseStats{}, nil
}

// ---------------------------------------------------------------------------
// Mock: RenterProfileRepository
// ---------------------------------------------------------------------------

type mockRenterProfileRepository struct {
	mock.Mock
}

func (m *mockRenterProfileRepository) GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, id, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RenterProfile), args.Error(1)
}

// Remaining RenterProfileRepository methods — not exercised by OwnerQueryAdapter.

func (m *mockRenterProfileRepository) Create(ctx context.Context, profile *rentalDomain.RenterProfile) error {
	return m.Called(ctx, profile).Error(0)
}
func (m *mockRenterProfileRepository) GetByID(ctx context.Context, id domain.ID) (*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RenterProfile), args.Error(1)
}
func (m *mockRenterProfileRepository) Update(ctx context.Context, profile *rentalDomain.RenterProfile) error {
	return m.Called(ctx, profile).Error(0)
}
func (m *mockRenterProfileRepository) Delete(ctx context.Context, id domain.ID) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockRenterProfileRepository) GetByUserID(ctx context.Context, userID, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, userID, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RenterProfile), args.Error(1)
}
func (m *mockRenterProfileRepository) GetByIDs(ctx context.Context, tenantID domain.ID, ids []domain.ID) (map[string]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, tenantID, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]*rentalDomain.RenterProfile), args.Error(1)
}
func (m *mockRenterProfileRepository) FindByVerificationStatus(ctx context.Context, status rentalDomain.VerificationStatus, tenantID domain.ID) ([]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, status, tenantID)
	return args.Get(0).([]*rentalDomain.RenterProfile), args.Error(1)
}
func (m *mockRenterProfileRepository) FindPendingVerification(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).([]*rentalDomain.RenterProfile), args.Error(1)
}
func (m *mockRenterProfileRepository) FindVerified(ctx context.Context, tenantID domain.ID) ([]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).([]*rentalDomain.RenterProfile), args.Error(1)
}
func (m *mockRenterProfileRepository) GetByRenterCode(ctx context.Context, renterCode string, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, renterCode, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RenterProfile), args.Error(1)
}
func (m *mockRenterProfileRepository) RenterCodeExists(ctx context.Context, tenantID domain.ID, renterCode string) (bool, error) {
	args := m.Called(ctx, tenantID, renterCode)
	return args.Bool(0), args.Error(1)
}
func (m *mockRenterProfileRepository) GetByEmail(ctx context.Context, email string, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, email, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RenterProfile), args.Error(1)
}
func (m *mockRenterProfileRepository) GetByPhone(ctx context.Context, phone string, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, phone, tenantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RenterProfile), args.Error(1)
}
func (m *mockRenterProfileRepository) GetByInvitationToken(ctx context.Context, token string) (*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*rentalDomain.RenterProfile), args.Error(1)
}
func (m *mockRenterProfileRepository) LookupInvitationTenant(ctx context.Context, token string) (domain.ID, domain.ID, error) {
	args := m.Called(ctx, token)
	return args.Get(0).(domain.ID), args.Get(1).(domain.ID), args.Error(2)
}
func (m *mockRenterProfileRepository) FindByInvitationStatus(ctx context.Context, status string, tenantID domain.ID) ([]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, status, tenantID)
	return args.Get(0).([]*rentalDomain.RenterProfile), args.Error(1)
}
func (m *mockRenterProfileRepository) Search(ctx context.Context, criteria rentalDomain.RenterSearchCriteria) ([]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, criteria)
	return args.Get(0).([]*rentalDomain.RenterProfile), args.Error(1)
}
func (m *mockRenterProfileRepository) List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, tenantID, offset, limit)
	return args.Get(0).([]*rentalDomain.RenterProfile), args.Error(1)
}
func (m *mockRenterProfileRepository) ListWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.RenterListFilters, offset, limit int) ([]*rentalDomain.RenterProfile, error) {
	args := m.Called(ctx, tenantID, filters, offset, limit)
	return args.Get(0).([]*rentalDomain.RenterProfile), args.Error(1)
}
func (m *mockRenterProfileRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(int64), args.Error(1)
}
func (m *mockRenterProfileRepository) CountWithFilters(ctx context.Context, tenantID domain.ID, filters *rentalDomain.RenterListFilters) (int64, error) {
	args := m.Called(ctx, tenantID, filters)
	return args.Get(0).(int64), args.Error(1)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// newTestLease builds a minimal Lease suitable for unit-test assertions.
func newTestLease(leaseID, propertyID, renterID, tenantID domain.ID, rent domain.Money) *rentalDomain.Lease {
	l := &rentalDomain.Lease{}
	l.ID = leaseID
	l.TenantID = tenantID
	l.PropertyID = propertyID
	l.RenterID = &renterID
	l.MonthlyRent = rent
	l.Status = rentalDomain.LeaseStatusActive
	return l
}

// newTestRenter builds a minimal Renter suitable for unit-test assertions.
func newTestRenter(renterID, tenantID domain.ID, firstName, lastName string) *rentalDomain.RenterProfile {
	rp := &rentalDomain.RenterProfile{}
	rp.ID = renterID
	rp.TenantID = tenantID
	rp.FirstName = &firstName
	rp.LastName = &lastName
	return rp
}

// ---------------------------------------------------------------------------
// Tests: GetLeaseByID
// ---------------------------------------------------------------------------

func TestOwnerQueryAdapter_GetLeaseByID_ReturnsCorrectMapping(t *testing.T) {
	leaseID := domain.NewID()
	propertyID := domain.NewID()
	renterID := domain.NewID()
	tenantID := domain.NewID()
	rent := domain.Money{Amount: 150000, Currency: "XOF"}

	lease := newTestLease(leaseID, propertyID, renterID, tenantID, rent)

	leaseRepo := new(mockLeaseRepository)
	renterRepo := new(mockRenterProfileRepository)
	leaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(lease, nil)

	adapter := NewOwnerQueryAdapter(leaseRepo, renterRepo)

	got, err := adapter.GetLeaseByID(context.Background(), leaseID, tenantID)

	assert.NoError(t, err)
	assert.Equal(t, &ownerInterfaces.LeaseInfo{
		LeaseID:     leaseID,
		PropertyID:  propertyID,
		RenterID:    renterID,
		MonthlyRent: rent,
		Status:      string(rentalDomain.LeaseStatusActive),
	}, got)

	leaseRepo.AssertExpectations(t)
	renterRepo.AssertExpectations(t)
}

func TestOwnerQueryAdapter_GetLeaseByID_NilRenterID_DefaultsToZero(t *testing.T) {
	leaseID := domain.NewID()
	tenantID := domain.NewID()

	lease := &rentalDomain.Lease{}
	lease.ID = leaseID
	lease.TenantID = tenantID
	lease.PropertyID = domain.NewID()
	lease.RenterID = nil // draft lease without renter
	lease.MonthlyRent = domain.Money{Amount: 80000, Currency: "XOF"}
	lease.Status = rentalDomain.LeaseStatusDraft

	leaseRepo := new(mockLeaseRepository)
	renterRepo := new(mockRenterProfileRepository)
	leaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(lease, nil)

	adapter := NewOwnerQueryAdapter(leaseRepo, renterRepo)

	got, err := adapter.GetLeaseByID(context.Background(), leaseID, tenantID)

	assert.NoError(t, err)
	assert.Equal(t, domain.ID{}, got.RenterID, "RenterID should be zero value when lease has no renter")

	leaseRepo.AssertExpectations(t)
}

func TestOwnerQueryAdapter_GetLeaseByID_ReturnsErrorWhenLeaseNotFound(t *testing.T) {
	leaseID := domain.NewID()
	tenantID := domain.NewID()
	repoErr := errors.New("record not found")

	leaseRepo := new(mockLeaseRepository)
	renterRepo := new(mockRenterProfileRepository)
	leaseRepo.On("GetByIDWithTenant", mock.Anything, leaseID, tenantID).Return(nil, repoErr)

	adapter := NewOwnerQueryAdapter(leaseRepo, renterRepo)

	got, err := adapter.GetLeaseByID(context.Background(), leaseID, tenantID)

	assert.Nil(t, got)
	assert.Error(t, err)
	assert.ErrorIs(t, err, repoErr)

	leaseRepo.AssertExpectations(t)
}

// ---------------------------------------------------------------------------
// Tests: GetRenterName
// ---------------------------------------------------------------------------

func TestOwnerQueryAdapter_GetRenterName_ReturnsFullName(t *testing.T) {
	renterID := domain.NewID()
	tenantID := domain.NewID()
	firstName := "Amara"
	lastName := "Diallo"

	profile := newTestRenter(renterID, tenantID, firstName, lastName)

	leaseRepo := new(mockLeaseRepository)
	renterRepo := new(mockRenterProfileRepository)
	renterRepo.On("GetByIDWithTenant", mock.Anything, renterID, tenantID).Return(profile, nil)

	adapter := NewOwnerQueryAdapter(leaseRepo, renterRepo)

	name, err := adapter.GetRenterName(context.Background(), renterID, tenantID)

	assert.NoError(t, err)
	// The exact format depends on RenterProfile.GetFullName() / DisplayName().
	// We assert the result is non-empty and contains both name parts.
	assert.NotEmpty(t, name)
	assert.Contains(t, name, firstName)
	assert.Contains(t, name, lastName)

	renterRepo.AssertExpectations(t)
}

func TestOwnerQueryAdapter_GetRenterName_ReturnsErrorWhenRenterNotFound(t *testing.T) {
	renterID := domain.NewID()
	tenantID := domain.NewID()
	repoErr := errors.New("renter not found")

	leaseRepo := new(mockLeaseRepository)
	renterRepo := new(mockRenterProfileRepository)
	renterRepo.On("GetByIDWithTenant", mock.Anything, renterID, tenantID).Return(nil, repoErr)

	adapter := NewOwnerQueryAdapter(leaseRepo, renterRepo)

	name, err := adapter.GetRenterName(context.Background(), renterID, tenantID)

	assert.Empty(t, name)
	assert.Error(t, err)
	assert.ErrorIs(t, err, repoErr)

	renterRepo.AssertExpectations(t)
}
