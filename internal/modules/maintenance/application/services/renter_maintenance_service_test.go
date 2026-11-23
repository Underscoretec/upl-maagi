package services

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// --- fakes ---

type fakeMRRepo struct {
	maintenanceDomain.MaintenanceRequestRepository // unimplemented methods panic if used
	rows                                           map[domain.ID]*maintenanceDomain.MaintenanceRequest
}

func newFakeMRRepo() *fakeMRRepo {
	return &fakeMRRepo{rows: map[domain.ID]*maintenanceDomain.MaintenanceRequest{}}
}

func (f *fakeMRRepo) Create(_ context.Context, r *maintenanceDomain.MaintenanceRequest) error {
	f.rows[r.ID] = r
	return nil
}
func (f *fakeMRRepo) Update(_ context.Context, r *maintenanceDomain.MaintenanceRequest) error {
	f.rows[r.ID] = r
	return nil
}
func (f *fakeMRRepo) GetByIDWithTenant(_ context.Context, id, tenantID domain.ID) (*maintenanceDomain.MaintenanceRequest, error) {
	r, ok := f.rows[id]
	if !ok || r.TenantID != tenantID {
		return nil, domain.ErrNotFound
	}
	return r, nil
}

func (f *fakeMRRepo) match(c maintenanceDomain.MaintenanceRequestSearchCriteria) []*maintenanceDomain.MaintenanceRequest {
	var out []*maintenanceDomain.MaintenanceRequest
	for _, r := range f.rows {
		if r.TenantID != c.TenantID {
			continue
		}
		if c.ScopeRequestorIDs != nil || c.ScopeUnitIDs != nil {
			in := false
			for _, id := range c.ScopeRequestorIDs {
				if r.RequestorID == id {
					in = true
				}
			}
			if r.UnitID != nil {
				for _, id := range c.ScopeUnitIDs {
					if *r.UnitID == id {
						in = true
					}
				}
			}
			if !in {
				continue
			}
		}
		if c.Status != nil && r.Status != *c.Status {
			continue
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RequestedAt.After(out[j].RequestedAt) })
	return out
}
func (f *fakeMRRepo) Search(_ context.Context, c maintenanceDomain.MaintenanceRequestSearchCriteria) ([]*maintenanceDomain.MaintenanceRequest, error) {
	return f.match(c), nil
}
func (f *fakeMRRepo) SearchCount(_ context.Context, c maintenanceDomain.MaintenanceRequestSearchCriteria) (int64, error) {
	return int64(len(f.match(c))), nil
}

type fakeWORepo struct {
	maintenanceDomain.WorkOrderRepository
}

func (fakeWORepo) GetNextSequenceNumber(context.Context, maintenanceDomain.MaintenanceCategory, domain.ID) (int, error) {
	return 1, nil
}
func (fakeWORepo) Create(context.Context, *maintenanceDomain.WorkOrder) error { return nil }

type fakeScope struct {
	identity *RenterIdentity
	leases   []RenterLeaseUnit
}

func (f fakeScope) ResolveRenter(context.Context, domain.ID, domain.ID) (*RenterIdentity, error) {
	if f.identity == nil {
		return nil, ErrRenterNotLinked
	}
	return f.identity, nil
}
func (f fakeScope) LeaseUnits(context.Context, domain.ID, domain.ID) ([]RenterLeaseUnit, error) {
	return f.leases, nil
}

// --- fixture ---

type renterFixture struct {
	svc                    *RenterMaintenanceService
	repo                   *fakeMRRepo
	tenant, user, profile  domain.ID
	property, unitA, unitB domain.ID
}

func newRenterFixture(t *testing.T) *renterFixture {
	t.Helper()
	f := &renterFixture{
		repo: newFakeMRRepo(), tenant: domain.NewID(), user: domain.NewID(), profile: domain.NewID(),
		property: domain.NewID(), unitA: domain.NewID(), unitB: domain.NewID(),
	}
	unitA := f.unitA
	scope := fakeScope{
		identity: &RenterIdentity{ProfileID: f.profile, Name: "Rita Renter", Email: "rita@example.com", Phone: "770000000"},
		leases:   []RenterLeaseUnit{{LeaseID: domain.NewID(), PropertyID: f.property, UnitID: &unitA, Status: RenterLeaseStatusActive}},
	}
	f.svc = NewRenterMaintenanceService(NewMaintenanceRequestService(f.repo, fakeWORepo{}, nil, nil), scope)
	return f
}

func (f *renterFixture) seed(t *testing.T, requestor domain.ID, unit *domain.ID, age time.Duration) *maintenanceDomain.MaintenanceRequest {
	t.Helper()
	r, err := maintenanceDomain.NewMaintenanceRequest(f.property, requestor, maintenanceDomain.RequestorTypeTenant,
		maintenanceDomain.RequestorContactInfo{Email: "x@example.com", Phone: "1", PreferredContact: maintenanceDomain.ContactMethodEmail},
		maintenanceDomain.MaintenanceCategoryPlumbing, maintenanceDomain.MaintenancePriorityMedium,
		"Leak", "Water everywhere", false, f.tenant)
	require.NoError(t, err)
	r.UnitID = unit
	r.RequestedAt = time.Now().Add(-age)
	require.NoError(t, f.repo.Create(context.Background(), r))
	return r
}

func (f *renterFixture) createReq(unit *domain.ID, property domain.ID) *CreateMaintenanceRequestRequest {
	return &CreateMaintenanceRequestRequest{
		PropertyID: property, UnitID: unit, Title: "Tap", Description: "Dripping",
		Category: maintenanceDomain.MaintenanceCategoryPlumbing, Priority: maintenanceDomain.MaintenancePriorityMedium,
		// hostile client-supplied values that must be ignored
		RequestorID: domain.NewID(), RequestorType: maintenanceDomain.RequestorTypeOwner,
		IsWarrantyClaim: true, CostAllocation: maintenanceDomain.CostAllocationTenant,
	}
}

// --- tests ---

func TestRenterList_OwnScopeOnly(t *testing.T) {
	f := newRenterFixture(t)
	ctx := context.Background()
	other := domain.NewID()
	otherUnit := f.unitB

	mine := f.seed(t, f.user, nil, time.Hour)           // filed by me (user id)
	byProfile := f.seed(t, f.profile, nil, 2*time.Hour) // filed under my profile id
	onMyUnit := f.seed(t, other, &f.unitA, 3*time.Hour) // agency request on my unit
	f.seed(t, other, &otherUnit, time.Minute)           // other flat, same building
	f.seed(t, other, nil, time.Minute)                  // someone else's property-level request

	res, err := f.svc.List(ctx, f.tenant, f.user, "", 1, 20)
	require.NoError(t, err)
	assert.Equal(t, 3, res.Total)
	require.Len(t, res.Items, 3)
	// newest first
	assert.Equal(t, mine.ID, res.Items[0].ID)
	assert.Equal(t, byProfile.ID, res.Items[1].ID)
	assert.Equal(t, onMyUnit.ID, res.Items[2].ID)
}

func TestRenterList_NoRenterProfile(t *testing.T) {
	f := newRenterFixture(t)
	f.svc = NewRenterMaintenanceService(f.svc.requests, fakeScope{})
	_, err := f.svc.List(context.Background(), f.tenant, f.user, "", 1, 20)
	assert.ErrorIs(t, err, ErrRenterNotLinked)
}

func TestRenterCreate_ForcesRequestorAndResolvesUnit(t *testing.T) {
	f := newRenterFixture(t)
	resp, err := f.svc.Create(context.Background(), f.tenant, f.user, f.createReq(nil, f.property))
	require.NoError(t, err)
	assert.Equal(t, f.user, resp.RequestorID)
	assert.Equal(t, maintenanceDomain.RequestorTypeTenant, resp.RequestorType)
	require.NotNil(t, resp.UnitID)
	assert.Equal(t, f.unitA, *resp.UnitID)
	assert.False(t, resp.IsWarrantyClaim)
	assert.Equal(t, maintenanceDomain.CostAllocationOwner, resp.CostAllocation)
	assert.Equal(t, "Rita Renter", resp.ContactInfo.Name)
	assert.Equal(t, "rita@example.com", resp.ContactInfo.Email)
}

func TestRenterCreate_RejectsForeignPropertyOrUnit(t *testing.T) {
	f := newRenterFixture(t)
	ctx := context.Background()

	_, err := f.svc.Create(ctx, f.tenant, f.user, f.createReq(nil, domain.NewID()))
	assert.ErrorIs(t, err, ErrNotYourUnit, "other property")

	otherUnit := f.unitB
	_, err = f.svc.Create(ctx, f.tenant, f.user, f.createReq(&otherUnit, f.property))
	assert.ErrorIs(t, err, ErrNotYourUnit, "other unit of my property")
	assert.Empty(t, f.repo.rows)
}

func TestRenterCreate_PendingLeaseCannotFile(t *testing.T) {
	f := newRenterFixture(t)
	f.svc.scope = fakeScope{
		identity: &RenterIdentity{ProfileID: f.profile},
		leases:   []RenterLeaseUnit{{PropertyID: f.property, Status: RenterLeaseStatusPending}},
	}
	_, err := f.svc.Create(context.Background(), f.tenant, f.user, f.createReq(nil, f.property))
	assert.ErrorIs(t, err, ErrNotYourUnit)
}

func TestRenterCreate_AmbiguousUnitRequiresChoice(t *testing.T) {
	f := newRenterFixture(t)
	a, b := f.unitA, f.unitB
	f.svc.scope = fakeScope{
		identity: &RenterIdentity{ProfileID: f.profile},
		leases: []RenterLeaseUnit{
			{PropertyID: f.property, UnitID: &a, Status: RenterLeaseStatusActive},
			{PropertyID: f.property, UnitID: &b, Status: RenterLeaseStatusActive},
		},
	}
	_, err := f.svc.Create(context.Background(), f.tenant, f.user, f.createReq(nil, f.property))
	assert.ErrorIs(t, err, ErrUnitRequired)
}

func TestRenterGetCancelRate_OutsideScopeIsNotFound(t *testing.T) {
	f := newRenterFixture(t)
	ctx := context.Background()
	otherUnit := f.unitB
	foreign := f.seed(t, domain.NewID(), &otherUnit, time.Hour)

	_, err := f.svc.Get(ctx, f.tenant, f.user, foreign.ID)
	assert.ErrorIs(t, err, ErrMaintenanceRequestNotFound)
	_, err = f.svc.Cancel(ctx, f.tenant, f.user, foreign.ID, "x")
	assert.ErrorIs(t, err, ErrMaintenanceRequestNotFound)
	_, err = f.svc.Rate(ctx, f.tenant, f.user, foreign.ID, &SetSatisfactionRatingRequest{Rating: 5})
	assert.ErrorIs(t, err, ErrMaintenanceRequestNotFound)
	assert.NotEqual(t, maintenanceDomain.MaintenanceRequestStatusCancelled, foreign.Status, "foreign request untouched")
}

func TestRenterCancel_OwnAndInvalidState(t *testing.T) {
	f := newRenterFixture(t)
	ctx := context.Background()
	mine := f.seed(t, f.user, nil, time.Hour)

	resp, err := f.svc.Cancel(ctx, f.tenant, f.user, mine.ID, "fixed it myself")
	require.NoError(t, err)
	assert.Equal(t, maintenanceDomain.MaintenanceRequestStatusCancelled, resp.Status)

	_, err = f.svc.Cancel(ctx, f.tenant, f.user, mine.ID, "again")
	assert.True(t, errors.Is(err, ErrInvalidMaintenanceRequestTransition))
}

func TestRenterRate_RequiresCompleted(t *testing.T) {
	f := newRenterFixture(t)
	ctx := context.Background()
	mine := f.seed(t, f.user, nil, time.Hour)

	_, err := f.svc.Rate(ctx, f.tenant, f.user, mine.ID, &SetSatisfactionRatingRequest{Rating: 4})
	assert.ErrorIs(t, err, ErrRatingNotAllowed)

	mine.Status = maintenanceDomain.MaintenanceRequestStatusCompleted
	resp, err := f.svc.Rate(ctx, f.tenant, f.user, mine.ID, &SetSatisfactionRatingRequest{Rating: 4, Feedback: "good"})
	require.NoError(t, err)
	require.NotNil(t, resp.SatisfactionRating)
	assert.Equal(t, 4, *resp.SatisfactionRating)
}
