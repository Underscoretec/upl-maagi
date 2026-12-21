package services

import (
	"context"
	"fmt"
	"testing"
	"time"

	engagementDomain "maagi/internal/modules/engagement/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func dayPtr(y int, m time.Month, d int) *time.Time {
	t := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	return &t
}

func TestCreateEngagement_EndBeforeStartRefused(t *testing.T) {
	repo := new(MockEngagementRepository)
	svc := NewEngagementService(repo)
	tenantID, propertyID, ownerID, userID := newTestIDs()
	_, err := svc.CreateEngagement(context.Background(), tenantID, userID, CreateEngagementRequest{
		PropertyID: propertyID, OwnerID: ownerID, EngagementType: "rental",
		StartDate: dayPtr(2027, 3, 10), EndDate: dayPtr(2027, 3, 9),
	})
	assert.ErrorContains(t, err, "end date cannot be before")
	repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestCreateEngagement_CommissionRuleFailureFailsCreate(t *testing.T) {
	ctx := context.Background()
	repo := new(MockEngagementRepository)
	repo.On("Create", ctx, mock.Anything).Return(nil)
	svc := NewEngagementService(repo).WithCommissionSync(&recordingCommissionSync{err: fmt.Errorf("db down")})
	tenantID, propertyID, ownerID, userID := newTestIDs()
	rate := 8.0
	resp, err := svc.CreateEngagement(ctx, tenantID, userID, CreateEngagementRequest{
		PropertyID: propertyID, OwnerID: ownerID, EngagementType: "rental", CommissionRate: &rate,
	})
	assert.Error(t, err)
	assert.Nil(t, resp)
}

func TestUpdateEngagement_StartDateLockedWhenLive(t *testing.T) {
	for _, activate := range []bool{false, true} { // active, then paused
		ctx := context.Background()
		tenantID, propertyID, ownerID, userID := newTestIDs()
		eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
		eng.StartDate = dayPtr(2027, 1, 1)
		assert.NoError(t, eng.Activate(userID))
		if activate {
			assert.NoError(t, eng.Pause(userID))
		}
		repo := new(MockEngagementRepository)
		repo.On("FindByID", ctx, eng.ID, tenantID).Return(eng, nil)
		svc := NewEngagementService(repo)

		_, err := svc.UpdateEngagement(ctx, tenantID, eng.ID, userID, UpdateEngagementRequest{StartDate: dayPtr(2027, 6, 1)})
		assert.ErrorContains(t, err, "start date")
		repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
	}
}

func TestUpdateEngagement_SameStartDateOnLiveAllowed(t *testing.T) {
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	eng.StartDate = dayPtr(2027, 1, 1)
	assert.NoError(t, eng.Activate(userID))
	repo := new(MockEngagementRepository)
	repo.On("FindByID", ctx, eng.ID, tenantID).Return(eng, nil)
	repo.On("Update", ctx, mock.Anything).Return(nil)
	_, err := NewEngagementService(repo).UpdateEngagement(ctx, tenantID, eng.ID, userID, UpdateEngagementRequest{StartDate: dayPtr(2027, 1, 1)})
	assert.NoError(t, err)
}

func TestUpdateEngagement_EndBeforeStartRefused(t *testing.T) {
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	eng := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	eng.StartDate = dayPtr(2027, 1, 10)
	repo := new(MockEngagementRepository)
	repo.On("FindByID", ctx, eng.ID, tenantID).Return(eng, nil)
	_, err := NewEngagementService(repo).UpdateEngagement(ctx, tenantID, eng.ID, userID, UpdateEngagementRequest{EndDate: dayPtr(2027, 1, 5)})
	assert.ErrorContains(t, err, "end date cannot be before")
	repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestHandover_OutgoingEndClampedToItsOwnStart(t *testing.T) {
	ctx := context.Background()
	tenantID, propertyID, ownerID, userID := newTestIDs()
	outgoing := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	outgoing.StartDate = dayPtr(2027, 2, 1)
	assert.NoError(t, outgoing.Activate(userID))
	incoming := newTestEngagement(propertyID, ownerID, tenantID, userID, engagementDomain.EngagementTypeRental)
	incoming.StartDate = dayPtr(2027, 1, 15) // would end the outgoing on 14 Jan, before its 1 Feb start

	repo := new(MockEngagementRepository)
	repo.On("Update", ctx, mock.Anything).Return(nil)
	svc := NewEngagementService(repo)
	assert.NoError(t, svc.handover(ctx, tenantID, incoming, outgoing, userID, *dayPtr(2027, 3, 1)))
	if assert.NotNil(t, outgoing.EndDate) {
		assert.False(t, outgoing.EndDate.Before(*outgoing.StartDate))
	}
}
