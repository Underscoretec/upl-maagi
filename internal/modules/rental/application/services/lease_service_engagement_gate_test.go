package services

// Engagement-gate decision-table tests for LeaseService.CreateLease.
//
// These tests cover all 12 branches of the status-aware engagement gate
// introduced to allow historical lease imports (KCRA: 90 terminated leases
// on closed engagements) while still blocking accidental live-lease creation
// on properties whose rental mandate has ended.
//
// The tests are pure unit tests — no database, no NATS, no real repositories.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// engGateUnitRepo is a unit repo stub for engagement-gate tests. It satisfies
// FindByID and Save so the service can run past the gate without panicking,
// while every other method is left as a nil-embedded panic guard.
type engGateUnitRepo struct {
	propertyDomain.UnitRepository
	unit *propertyDomain.Unit
}

func (r *engGateUnitRepo) FindByID(_ context.Context, _ domain.ID) (*propertyDomain.Unit, error) {
	return r.unit, nil
}

// Save is a no-op — we don't care about unit-status side effects in gate tests.
func (r *engGateUnitRepo) Save(_ context.Context, _ *propertyDomain.Unit) error {
	return nil
}

// FindByPropertyID is called by the property-status recalculation path.
func (r *engGateUnitRepo) FindByPropertyID(_ context.Context, _ domain.ID) ([]propertyDomain.Unit, error) {
	return []propertyDomain.Unit{*r.unit}, nil
}

// engGateBaseRequest returns a minimal CreateLeaseRequest targeting a given
// unit/property pair with the supplied lease status. Renter is left nil so
// the test exercises the engagement gate without hitting the renter-lookup path.
// Using a terminal or draft status avoids the "renter required for non-draft
// leases" check that runs before the engagement gate.
func engGateBaseRequest(unitID, propertyID domain.ID, status rentalDomain.LeaseStatus) CreateLeaseRequest {
	return CreateLeaseRequest{
		UnitID:          &unitID,
		PropertyID:      &propertyID,
		MonthlyRent:     domain.Money{Amount: 100000, Currency: "XOF"},
		SecurityDeposit: domain.Money{Amount: 200000, Currency: "XOF"},
		StartDate:       time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
		Status:          status,
	}
}

// engGateService builds a LeaseService wired with stub repos and the supplied
// engagement checker. The lease repo is set up with:
//   - FindByUnit → empty slice (no overlapping leases)
//   - Create      → success (nil error)
//
// This lets "allow" cases run all the way through CreateLease without panicking
// on an unregistered mock call. The test assertions for allow cases only care
// that the gate sentinels were NOT returned.
func engGateService(_ *testing.T, propertyID, unitID domain.ID, tenantID domain.ID, checker *stubEngagementChecker) *LeaseService {
	unit := propertyDomain.NewUnit(tenantID, propertyID, "A1", propertyDomain.UnitTypeStudio, domain.NewID())
	unit.ID = unitID

	unitRepo := &engGateUnitRepo{unit: unit}

	leaseRepo := new(MockLeaseRepository)
	// Allow FindByUnit — overlap check.
	leaseRepo.On("FindByUnit", mock.Anything, mock.Anything, mock.Anything).
		Return([]*rentalDomain.Lease{}, nil).Maybe()
	// Allow Create — persist the lease.
	leaseRepo.On("Create", mock.Anything, mock.Anything).
		Return(nil).Maybe()

	paymentRepo := new(MockRentPaymentRepository)
	// Allow FindByLeaseAndDueDate — dedup check inside generatePaymentSchedule.
	paymentRepo.On("FindByLeaseAndDueDate", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil, nil).Maybe()
	// Allow Create and CreateMultiple — payment schedule persistence.
	paymentRepo.On("Create", mock.Anything, mock.Anything).
		Return(nil).Maybe()
	paymentRepo.On("CreateMultiple", mock.Anything, mock.Anything).
		Return(nil).Maybe()

	svc := NewLeaseServiceFull(
		leaseRepo, paymentRepo, nil, unitRepo, nil, nil, nil,
	).WithEngagementChecker(checker)

	return svc
}

// isLiveLeaseStatus returns true for statuses that require a renter
// (non-draft: active, pending).
func isLiveLeaseStatus(s rentalDomain.LeaseStatus) bool {
	return s == rentalDomain.LeaseStatusActive || s == rentalDomain.LeaseStatusPending
}

// runEngGateCase is the shared assertion helper for engagement-gate tests.
func runEngGateCase(t *testing.T, label string, engStatus string, found bool, leaseStatus rentalDomain.LeaseStatus, wantErr error) {
	t.Helper()
	t.Run(label, func(t *testing.T) {
		tenantID := domain.NewID()
		propertyID := domain.NewID()
		unitID := domain.NewID()
		userID := domain.NewID()

		checker := &stubEngagementChecker{
			statusResult: engStatus,
			foundResult:  found,
		}

		svc := engGateService(t, propertyID, unitID, tenantID, checker)
		req := engGateBaseRequest(unitID, propertyID, leaseStatus)

		// Non-draft statuses (active, pending) require a renter. Wire one so the
		// renter-check passes and we isolate the engagement-gate behaviour.
		if isLiveLeaseStatus(leaseStatus) {
			renterID := domain.NewID()
			req.RenterID = &renterID
			svc.renterRepo = makeVerifiedRenterRepo(t, renterID, tenantID, userID)
		}

		result, err := svc.CreateLease(context.Background(), req, tenantID, userID)

		if wantErr != nil {
			assert.ErrorIs(t, err, wantErr, "expected error sentinel")
			assert.Nil(t, result)
		} else {
			// For success cases the service may still fail further down the
			// pipeline (e.g. lease-number generator not wired). We only care
			// that the engagement gate itself did NOT reject the call, so we
			// check that the error is NOT one of the gate sentinels.
			assert.NotErrorIs(t, err, ErrNoRentalEngagement)
			assert.NotErrorIs(t, err, ErrCannotAttachLiveLeaseToClosedEngagement)
		}
	})
}

// makeVerifiedRenterRepo returns a MockRenterProfileRepository with a single
// verified, active renter already registered.
func makeVerifiedRenterRepo(t *testing.T, renterID, tenantID, userID domain.ID) *MockRenterProfileRepository {
	t.Helper()
	renter, _ := rentalDomain.NewRenterProfile(
		domain.NewID(), "Jean", "Dupont", "jean@test.com", "771234567", tenantID, userID,
	)
	renter.ID = renterID
	renter.Verify(userID, "OK")

	repo := new(MockRenterProfileRepository)
	repo.On("GetByIDWithTenant", mock.Anything, renterID, tenantID).Return(renter, nil).Maybe()
	return repo
}

// TestEngagementGate_DecisionTable exercises all 12 branches of the gate.
func TestEngagementGate_DecisionTable(t *testing.T) {
	// Case 1: no engagement at all → ErrNoRentalEngagement.
	// Using draft status to avoid the "renter required for non-draft leases" check
	// that runs before the engagement gate. The gate blocks on found=false regardless
	// of what lease status is requested.
	runEngGateCase(t, "1_no_engagement_any_status",
		"", false, rentalDomain.LeaseStatusDraft,
		ErrNoRentalEngagement)

	// Case 2: active engagement + active lease → allow
	runEngGateCase(t, "2_active_eng_active_lease",
		"active", true, rentalDomain.LeaseStatusActive,
		nil)

	// Case 3: active engagement + terminated lease → allow
	runEngGateCase(t, "3_active_eng_terminated_lease",
		"active", true, rentalDomain.LeaseStatusTerminated,
		nil)

	// Case 4: active engagement + draft lease → allow
	runEngGateCase(t, "4_active_eng_draft_lease",
		"active", true, rentalDomain.LeaseStatusDraft,
		nil)

	// Case 5: closed engagement + terminated lease → allow  (KCRA fix)
	runEngGateCase(t, "5_closed_eng_terminated_lease",
		"closed", true, rentalDomain.LeaseStatusTerminated,
		nil)

	// Case 6: closed engagement + expired lease → allow
	runEngGateCase(t, "6_closed_eng_expired_lease",
		"closed", true, rentalDomain.LeaseStatusExpired,
		nil)

	// Case 7: closed engagement + cancelled lease → allow
	runEngGateCase(t, "7_closed_eng_cancelled_lease",
		"closed", true, rentalDomain.LeaseStatusCancelled,
		nil)

	// Case 8: closed engagement + renewed lease → allow
	runEngGateCase(t, "8_closed_eng_renewed_lease",
		"closed", true, rentalDomain.LeaseStatusRenewed,
		nil)

	// Case 9: closed engagement + active lease → ErrCannotAttachLiveLeaseToClosedEngagement
	runEngGateCase(t, "9_closed_eng_active_lease",
		"closed", true, rentalDomain.LeaseStatusActive,
		ErrCannotAttachLiveLeaseToClosedEngagement)

	// Case 10: closed engagement + draft lease → ErrCannotAttachLiveLeaseToClosedEngagement
	runEngGateCase(t, "10_closed_eng_draft_lease",
		"closed", true, rentalDomain.LeaseStatusDraft,
		ErrCannotAttachLiveLeaseToClosedEngagement)

	// Case 11: closed engagement + pending lease → ErrCannotAttachLiveLeaseToClosedEngagement
	runEngGateCase(t, "11_closed_eng_pending_lease",
		"closed", true, rentalDomain.LeaseStatusPending,
		ErrCannotAttachLiveLeaseToClosedEngagement)

	// Case 12: closed engagement + empty status (defaults to active downstream)
	//          → ErrCannotAttachLiveLeaseToClosedEngagement
	runEngGateCase(t, "12_closed_eng_empty_status",
		"closed", true, rentalDomain.LeaseStatus(""),
		ErrCannotAttachLiveLeaseToClosedEngagement)
}
