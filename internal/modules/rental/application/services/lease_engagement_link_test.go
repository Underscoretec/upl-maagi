package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// createLinkedLease creates a lease of the status, with the engagement given (nil = none), on a property whose
// rental engagement is engagementIDArg and in engagementStatus. It returns the lease saved and the error.
func createLinkedLease(t *testing.T, status rentalDomain.LeaseStatus, engagementStatus string, engagementIDArg, given *domain.ID) (*rentalDomain.Lease, error) {
	t.Helper()
	tenantID, propertyID, unitID, userID := domain.NewID(), domain.NewID(), domain.NewID(), domain.NewID()
	unit := propertyDomain.NewUnit(tenantID, propertyID, "A1", propertyDomain.UnitTypeStudio, userID)
	unit.ID = unitID

	var saved *rentalDomain.Lease
	leaseRepo := new(MockLeaseRepository)
	leaseRepo.On("FindByUnit", mock.Anything, mock.Anything, mock.Anything).Return([]*rentalDomain.Lease{}, nil).Maybe()
	leaseRepo.On("Create", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		saved = args.Get(1).(*rentalDomain.Lease)
	}).Return(nil).Maybe()

	checker := &stubEngagementChecker{statusResult: engagementStatus, foundResult: true, engagementID: engagementIDArg}
	svc := NewLeaseServiceFull(leaseRepo, nil, &engGateUnitRepo{unit: unit}, nil, nil, nil).WithEngagementChecker(checker)
	req := engGateBaseRequest(unitID, propertyID, status)
	req.EngagementID = given
	if status != rentalDomain.LeaseStatusDraft {
		renterID := domain.NewID()
		req.RenterID = &renterID
		svc.renterRepo = makeVerifiedRenterRepo(t, renterID, tenantID, userID)
	}
	_, err := svc.CreateLease(context.Background(), req, tenantID, userID)
	return saved, err
}

func TestCreateLease_LinksTheActiveRentalEngagementWhenNoneIsGiven(t *testing.T) {
	engagement := domain.NewID()
	for _, status := range []rentalDomain.LeaseStatus{rentalDomain.LeaseStatusActive, rentalDomain.LeaseStatusDraft} {
		saved, err := createLinkedLease(t, status, "active", &engagement, nil)
		require.NoError(t, err, status)
		require.NotNil(t, saved)
		require.NotNil(t, saved.EngagementID, "a %s lease is linked to the engagement", status)
		assert.Equal(t, engagement, *saved.EngagementID)
	}
}

func TestCreateLease_RefusesALiveLeaseWithAnotherPropertysEngagement(t *testing.T) {
	engagement, other := domain.NewID(), domain.NewID()
	saved, err := createLinkedLease(t, rentalDomain.LeaseStatusActive, "active", &engagement, &other)
	assert.ErrorIs(t, err, ErrLeaseEngagementNotForProperty)
	assert.Nil(t, saved, "nothing is saved")

	saved, err = createLinkedLease(t, rentalDomain.LeaseStatusActive, "active", &engagement, &engagement)
	require.NoError(t, err)
	assert.Equal(t, engagement, *saved.EngagementID, "the property's own engagement is accepted")
}

func TestCreateLease_EndedLeaseKeepsTheEngagementGivenOrTakesTheClosedOne(t *testing.T) {
	closed, given := domain.NewID(), domain.NewID()
	saved, err := createLinkedLease(t, rentalDomain.LeaseStatusTerminated, "closed", &closed, &given)
	require.NoError(t, err)
	assert.Equal(t, given, *saved.EngagementID, "history keeps the engagement it was signed under")

	saved, err = createLinkedLease(t, rentalDomain.LeaseStatusTerminated, "closed", &closed, nil)
	require.NoError(t, err)
	assert.Equal(t, closed, *saved.EngagementID)
}

// renewWith renews an active renewable lease on a property whose rental engagement is in engagementStatus, and
// returns the old lease, the new lease saved and the error.
func renewWith(t *testing.T, engagementStatus string, engagementIDArg *domain.ID) (*rentalDomain.Lease, *rentalDomain.Lease, error) {
	t.Helper()
	tenantID, userID, renterID, unitID := domain.NewID(), domain.NewID(), domain.NewID(), domain.NewID()
	old := &rentalDomain.Lease{
		PropertyID:      domain.NewID(),
		UnitID:          &unitID,
		RenterID:        &renterID,
		Status:          rentalDomain.LeaseStatusActive,
		MonthlyRent:     domain.Money{Amount: 100000, Currency: "XOF"},
		SecurityDeposit: domain.Money{Amount: 200000, Currency: "XOF"},
		StartDate:       time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	old.LeaseTerms = *rentalDomain.NewLeaseTerms()
	old.LeaseTerms.Renewable = true
	old.ID = domain.NewID()

	var created *rentalDomain.Lease
	leaseRepo := new(MockLeaseRepository)
	leaseRepo.On("GetByIDWithTenant", mock.Anything, old.ID, tenantID).Return(old, nil)
	leaseRepo.On("Create", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		created = args.Get(1).(*rentalDomain.Lease)
	}).Return(nil).Maybe()
	leaseRepo.On("Update", mock.Anything, mock.Anything).Return(nil).Maybe()

	checker := &stubEngagementChecker{statusResult: engagementStatus, foundResult: engagementIDArg != nil, engagementID: engagementIDArg}
	svc := NewLeaseServiceFull(leaseRepo, nil, nil, nil, nil, nil).WithEngagementChecker(checker)
	_, err := svc.RenewLease(context.Background(), old.ID, RenewLeaseRequest{NewEndDate: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)}, tenantID, userID)
	return old, created, err
}

func TestRenewLease_LinksTheActiveEngagementAndTheUnit(t *testing.T) {
	engagement := domain.NewID()
	old, renewed, err := renewWith(t, "active", &engagement)
	require.NoError(t, err)
	require.NotNil(t, renewed)
	require.NotNil(t, renewed.EngagementID)
	assert.Equal(t, engagement, *renewed.EngagementID)
	assert.Equal(t, old.UnitID, renewed.UnitID, "the renewal is on the same unit")
	require.NotNil(t, old.RenewedToLeaseID)
	assert.Equal(t, renewed.ID, *old.RenewedToLeaseID, "the old lease points to the renewal")
	assert.Equal(t, rentalDomain.LeaseStatusRenewed, old.Status)
}

func TestRenewLease_RefusedWhenTheEngagementIsClosedOrMissing(t *testing.T) {
	engagement := domain.NewID()
	_, renewed, err := renewWith(t, "closed", &engagement)
	assert.ErrorIs(t, err, ErrCannotAttachLiveLeaseToClosedEngagement)
	assert.Nil(t, renewed, "nothing is saved")

	_, renewed, err = renewWith(t, "", nil)
	assert.ErrorIs(t, err, ErrNoRentalEngagement)
	assert.Nil(t, renewed)
}
