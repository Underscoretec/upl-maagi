package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	engagementDomain "maagi/internal/modules/engagement/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeScheduled struct {
	waiting *engagementDomain.Engagement
	due     []engagementDomain.DueEngagement
}

func (f *fakeScheduled) FindScheduledByPropertyAndType(context.Context, sharedDomain.ID, engagementDomain.EngagementType, sharedDomain.ID) (*engagementDomain.Engagement, error) {
	return f.waiting, nil
}

func (f *fakeScheduled) FindDueScheduled(context.Context, time.Time, int) ([]engagementDomain.DueEngagement, error) {
	return f.due, nil
}

type inlineTx struct{ calls int }

func (t *inlineTx) WithinTenantTx(ctx context.Context, _ string, fn func(context.Context) error) error {
	t.calls++
	return fn(ctx)
}

type recordingLeases struct{ from, to []sharedDomain.ID }

func (r *recordingLeases) TransferCurrentLeases(_ context.Context, _, from, to sharedDomain.ID) (int, error) {
	r.from, r.to = append(r.from, from), append(r.to, to)
	return 3, nil
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func handoverService(repo *MockEngagementRepository, scheduled *fakeScheduled, today time.Time) (*EngagementService, *inlineTx, *recordingLeases) {
	tx, leases := &inlineTx{}, &recordingLeases{}
	svc := NewEngagementService(repo).WithHandover(scheduled, tx, leases)
	svc.now = func() time.Time { return today }
	return svc, tx, leases
}

// An engagement starting later waits as scheduled; nothing is closed yet.
func TestActivate_FutureStartIsScheduled(t *testing.T) {
	repo := new(MockEngagementRepository)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	incoming := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	start := day(2026, 12, 1)
	incoming.StartDate = &start
	repo.On("FindByID", ctx, incoming.ID, tenantID).Return(incoming, nil)
	repo.On("Update", ctx, incoming).Return(nil)
	svc, _, leases := handoverService(repo, &fakeScheduled{}, day(2026, 11, 27))

	resp, err := svc.ActivateEngagement(ctx, tenantID, incoming.ID, userID)
	require.NoError(t, err)
	assert.Equal(t, "scheduled", resp.Status)
	assert.Empty(t, leases.from)
	repo.AssertNotCalled(t, "FindActiveByPropertyAndType", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

// Only one engagement of a service can wait on a property.
func TestActivate_SecondScheduleIsRefused(t *testing.T) {
	repo := new(MockEngagementRepository)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	incoming := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	start := day(2026, 12, 1)
	incoming.StartDate = &start
	other := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	repo.On("FindByID", ctx, incoming.ID, tenantID).Return(incoming, nil)
	svc, _, _ := handoverService(repo, &fakeScheduled{waiting: other}, day(2026, 11, 27))

	_, err := svc.ActivateEngagement(ctx, tenantID, incoming.ID, userID)
	var de *sharedDomain.DomainError
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "ENGAGEMENT_ALREADY_SCHEDULED", de.Type)
}

// Starting today over an active engagement needs the caller to say so.
func TestActivate_ActiveExistsNeedsReplace(t *testing.T) {
	repo := new(MockEngagementRepository)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	incoming := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	current := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	require.NoError(t, current.Activate(userID))
	repo.On("FindByID", ctx, incoming.ID, tenantID).Return(incoming, nil)
	repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).Return(current, nil)
	svc, _, _ := handoverService(repo, &fakeScheduled{}, day(2026, 11, 27))

	_, err := svc.ActivateEngagement(ctx, tenantID, incoming.ID, userID)
	var de *sharedDomain.DomainError
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "ENGAGEMENT_ALREADY_ACTIVE", de.Type)
	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

// Replacing: the current engagement ends the day before, its leases move, and
// the new one is active — in one transaction.
func TestActivate_ReplacingActiveHandsOver(t *testing.T) {
	repo := new(MockEngagementRepository)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	incoming := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	start := day(2026, 11, 27)
	incoming.StartDate = &start
	current := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	require.NoError(t, current.Activate(userID))
	repo.On("FindByID", ctx, incoming.ID, tenantID).Return(incoming, nil)
	repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).Return(current, nil)
	var order []string
	repo.On("Update", ctx, mock.AnythingOfType("*domain.Engagement")).Run(func(a mock.Arguments) {
		order = append(order, string(a.Get(1).(*engagementDomain.Engagement).Status))
	}).Return(nil)
	svc, tx, leases := handoverService(repo, &fakeScheduled{}, day(2026, 11, 27))

	resp, err := svc.ActivateEngagementReplacingActive(ctx, tenantID, incoming.ID, userID)
	require.NoError(t, err)
	assert.Equal(t, "active", resp.Status)
	assert.Equal(t, engagementDomain.EngagementStatusClosed, current.Status)
	assert.Equal(t, day(2026, 11, 26), *current.EndDate, "ends the day before the new one starts")
	assert.Equal(t, []string{"closed", "active"}, order, "the old one closes before the new one activates")
	assert.Equal(t, []sharedDomain.ID{current.ID}, leases.from)
	assert.Equal(t, []sharedDomain.ID{incoming.ID}, leases.to)
	assert.Equal(t, 1, tx.calls)
}

// The daily run activates due engagements, replacing the active one; a tax
// engagement has no leases to move.
func TestRunDueHandovers(t *testing.T) {
	repo := new(MockEngagementRepository)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	rental := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	start := day(2026, 12, 1)
	rental.StartDate = &start
	require.NoError(t, rental.Schedule(userID))
	current := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	require.NoError(t, current.Activate(userID))
	tax := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeTax)
	tax.StartDate = &start
	require.NoError(t, tax.Schedule(userID))

	repo.On("FindByID", ctx, rental.ID, tenantID).Return(rental, nil)
	repo.On("FindByID", ctx, tax.ID, tenantID).Return(tax, nil)
	repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeRental, tenantID).Return(current, nil)
	repo.On("FindActiveByPropertyAndType", ctx, propertyID, engagementDomain.EngagementTypeTax, tenantID).Return(nil, nil)
	repo.On("Update", ctx, mock.AnythingOfType("*domain.Engagement")).Return(nil)
	svc, _, leases := handoverService(repo, &fakeScheduled{due: []engagementDomain.DueEngagement{
		{ID: rental.ID, TenantID: tenantID}, {ID: tax.ID, TenantID: tenantID},
	}}, day(2026, 12, 1))

	n, err := svc.RunDueHandovers(ctx, day(2026, 12, 1), 100)
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.Equal(t, engagementDomain.EngagementStatusActive, rental.Status)
	assert.Equal(t, engagementDomain.EngagementStatusActive, tax.Status)
	assert.Equal(t, engagementDomain.EngagementStatusClosed, current.Status)
	assert.Equal(t, day(2026, 11, 30), *current.EndDate)
	assert.Len(t, leases.from, 1, "only the rental handover moves leases")
}

// Cancelling a schedule returns the engagement to draft.
func TestUnscheduleEngagement(t *testing.T) {
	repo := new(MockEngagementRepository)
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	e := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	start := day(2026, 12, 1)
	e.StartDate = &start
	require.NoError(t, e.Schedule(userID))
	repo.On("FindByID", ctx, e.ID, tenantID).Return(e, nil)
	repo.On("Update", ctx, e).Return(nil)

	resp, err := NewEngagementService(repo).UnscheduleEngagement(ctx, tenantID, e.ID, userID)
	require.NoError(t, err)
	assert.Equal(t, "draft", resp.Status)
}
