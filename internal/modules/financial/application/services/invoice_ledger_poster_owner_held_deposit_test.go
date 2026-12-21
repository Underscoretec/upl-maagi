package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fixedLeaseCustody string

func (f fixedLeaseCustody) LeaseDepositCustody(context.Context, sharedDomain.ID, sharedDomain.ID) (string, error) {
	return string(f), nil
}

// A deposit the owner holds is credited to the owner, with no commission, and
// nothing lands in the agency's deposit bucket.
func TestPostItemTypeRecognition_OwnerHeldDepositGoesToTheOwner(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	renterRepo, ownerRepo, agencyRepo, ledgerRepo := newMockRenterAccountRepo(), newMockOwnerAccountRepo(), newMockAgencyAccountRepo(), newMockLedgerRepo()
	comm, _ := domain.NewAgencyAccount(tenantID, actorID, "XOF")
	comm.ClearEvents()
	agencyRepo.accounts[domain.AgencyAccountKindCommissionRevenue] = comm
	owner := seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 10)
	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)

	inv := seedDepositOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)
	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })
	poster.SetDepositCustodyReader(fixedLeaseCustody("held_by_owner"))

	deposit := inv.Items[0].TotalPrice
	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID, deposit, time.Now().UTC())
	poster.postItemTypeRecognitionForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	var ownerEntry *domain.LedgerEntry
	for _, e := range ledgerRepo.entries {
		require.NotEqual(t, "deposit_held", e.Category, "an owner-held deposit is not held by the agency")
		if e.AccountType == domain.AccountTypeOwner {
			ownerEntry = e
		} else {
			t.Fatalf("unexpected %s leg: an owner-held deposit carries no commission", e.AccountType)
		}
	}
	require.NotNil(t, ownerEntry, "the deposit is credited to the owner")
	assert.Equal(t, owner.GetID(), ownerEntry.AccountID)
	assert.Equal(t, deposit.Amount, ownerEntry.Amount.Amount, "the whole deposit, no commission")
}

// The agency pays an owner-held deposit's refund only from the owner's funds.
func TestOwnerHeldRefundPaid(t *testing.T) {
	assert.Equal(t, int64(300_000), ownerHeldRefundPaid(300_000, 1_000_000, 100_000, 0), "enough funds: the whole refund")
	assert.Equal(t, int64(150_000), ownerHeldRefundPaid(300_000, 250_000, 100_000, 0), "partly: what the owner has left")
	assert.Equal(t, int64(0), ownerHeldRefundPaid(300_000, 50_000, 100_000, 0), "no funds: the owner refunds the renter")
	assert.Equal(t, int64(60_000), ownerHeldRefundPaid(300_000, 0, 400_000, 460_000), "rent recovered from the deposit counts")
}
