package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// Leasing consolidation — conversion ≠ activation.
// LinkRenter links the renter and captures signature but stops at "ready to
// activate"; it must NOT activate the lease (activation is a separate gated step
// that derives the renter to Active).

func TestLinkRenter_CapturesSignatureButDoesNotActivate(t *testing.T) {
	leaseRepo := new(MockLeaseRepository)
	svc := NewLeaseService(leaseRepo, nil, nil, nil, nil, nil)
	ctx := context.Background()
	tenantID := domain.NewID()
	leaseID := domain.NewID()
	renterID := domain.NewID()
	updatedBy := domain.NewID()

	lease := newTestLease(rentalDomain.LeaseStatusDraft, tenantID)
	lease.ID = leaseID
	lease.SignedDate = nil // unsigned → LinkRenter captures signature
	lease.SignedContractURL = nil
	lease.RenterID = nil

	leaseRepo.On("GetByIDWithTenant", ctx, leaseID, tenantID).Return(lease, nil)
	leaseRepo.On("Update", ctx, mock.Anything).Return(nil)

	err := svc.LinkRenter(ctx, leaseID, tenantID, renterID, updatedBy, nil)

	assert.NoError(t, err)
	if assert.NotNil(t, lease.RenterID) {
		assert.Equal(t, renterID, *lease.RenterID)
	}
	assert.NotNil(t, lease.SignedDate, "LinkRenter should capture signature")
	assert.Equal(t, rentalDomain.LeaseStatusPending, lease.Status, "signed lease moves to pending")
	assert.NotEqual(t, rentalDomain.LeaseStatusActive, lease.Status, "LinkRenter must NOT activate the lease")
	leaseRepo.AssertExpectations(t)
}

func TestLinkRenter_AlreadySigned_DoesNotReSignOrActivate(t *testing.T) {
	leaseRepo := new(MockLeaseRepository)
	svc := NewLeaseService(leaseRepo, nil, nil, nil, nil, nil)
	ctx := context.Background()
	tenantID := domain.NewID()
	leaseID := domain.NewID()
	renterID := domain.NewID()

	lease := newTestLease(rentalDomain.LeaseStatusPending, tenantID) // pre-signed by helper
	lease.ID = leaseID
	signedBefore := *lease.SignedDate

	leaseRepo.On("GetByIDWithTenant", ctx, leaseID, tenantID).Return(lease, nil)
	leaseRepo.On("Update", ctx, mock.Anything).Return(nil)

	err := svc.LinkRenter(ctx, leaseID, tenantID, renterID, domain.NewID(), nil)

	assert.NoError(t, err)
	assert.Equal(t, signedBefore, *lease.SignedDate, "already-signed lease keeps its signed date")
	assert.Equal(t, rentalDomain.LeaseStatusPending, lease.Status, "stays pending — not activated")
	leaseRepo.AssertExpectations(t)
}
