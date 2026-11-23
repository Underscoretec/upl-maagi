package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// Phase 8 (lease-activation-flow design §9) — materialize the pre-activation
// First Invoice at lease sign time. fakeFirstInvoiceOnSign records every call
// so tests can assert it fires exactly once per genuine sign transition, and
// never for an already-signed lease.
type fakeFirstInvoiceOnSign struct {
	calls []domain.ID // leaseIDs OnLeaseSigned was invoked with
}

func (f *fakeFirstInvoiceOnSign) OnLeaseSigned(_ context.Context, leaseID, _, _ domain.ID) error {
	f.calls = append(f.calls, leaseID)
	return nil
}

func TestSignLease_TriggersFirstInvoiceOnSign(t *testing.T) {
	leaseRepo := new(MockLeaseRepository)
	svc := NewLeaseService(leaseRepo, nil, nil, nil, nil, nil)
	fake := &fakeFirstInvoiceOnSign{}
	svc.WithFirstInvoiceOnSign(fake)

	ctx := context.Background()
	tenantID := domain.NewID()
	leaseID := domain.NewID()
	signedBy := domain.NewID()

	lease := newTestLease(rentalDomain.LeaseStatusDraft, tenantID)
	lease.ID = leaseID
	lease.SignedDate = nil
	lease.SignedContractURL = nil

	leaseRepo.On("GetByIDWithTenant", ctx, leaseID, tenantID).Return(lease, nil)
	leaseRepo.On("Update", ctx, mock.Anything).Return(nil)

	_, err := svc.SignLease(ctx, leaseID, SignLeaseRequest{SignedContractURL: "https://example.com/contract.pdf"}, tenantID, signedBy)

	assert.NoError(t, err)
	assert.Equal(t, []domain.ID{leaseID}, fake.calls, "SignLease must trigger the Phase 8 first-invoice-on-sign hook exactly once")
}

func TestLinkRenter_TriggersFirstInvoiceOnSign_WhenJustSigned(t *testing.T) {
	leaseRepo := new(MockLeaseRepository)
	svc := NewLeaseService(leaseRepo, nil, nil, nil, nil, nil)
	fake := &fakeFirstInvoiceOnSign{}
	svc.WithFirstInvoiceOnSign(fake)

	ctx := context.Background()
	tenantID := domain.NewID()
	leaseID := domain.NewID()
	renterID := domain.NewID()
	updatedBy := domain.NewID()

	lease := newTestLease(rentalDomain.LeaseStatusDraft, tenantID)
	lease.ID = leaseID
	lease.SignedDate = nil
	lease.SignedContractURL = nil
	lease.RenterID = nil

	leaseRepo.On("GetByIDWithTenant", ctx, leaseID, tenantID).Return(lease, nil)
	leaseRepo.On("Update", ctx, mock.Anything).Return(nil)

	err := svc.LinkRenter(ctx, leaseID, tenantID, renterID, updatedBy, nil)

	assert.NoError(t, err)
	assert.Equal(t, []domain.ID{leaseID}, fake.calls, "LinkRenter capturing a signature must trigger the Phase 8 hook")
}

func TestLinkRenter_DoesNotTriggerFirstInvoiceOnSign_WhenAlreadySigned(t *testing.T) {
	leaseRepo := new(MockLeaseRepository)
	svc := NewLeaseService(leaseRepo, nil, nil, nil, nil, nil)
	fake := &fakeFirstInvoiceOnSign{}
	svc.WithFirstInvoiceOnSign(fake)

	ctx := context.Background()
	tenantID := domain.NewID()
	leaseID := domain.NewID()
	renterID := domain.NewID()

	lease := newTestLease(rentalDomain.LeaseStatusPending, tenantID) // pre-signed by helper
	lease.ID = leaseID

	leaseRepo.On("GetByIDWithTenant", ctx, leaseID, tenantID).Return(lease, nil)
	leaseRepo.On("Update", ctx, mock.Anything).Return(nil)

	err := svc.LinkRenter(ctx, leaseID, tenantID, renterID, domain.NewID(), nil)

	assert.NoError(t, err)
	assert.Empty(t, fake.calls, "re-linking an already-signed lease must not re-trigger first-invoice-on-sign")
}
