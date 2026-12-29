package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Cancelling a part-paid invoice keeps what was paid and asks for nothing more.
func TestInvoiceCancel_ZeroesOutstandingKeepsPaid(t *testing.T) {
	by := sharedDomain.NewID()
	inv := seedRentOnlyInvoice(t, sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), by)
	inv.Status = domain.InvoiceStatusSent
	inv.PaidAmount = sharedDomain.NewMoneyFromMinorUnits(40_000, "XOF")
	inv.OutstandingAmount = sharedDomain.NewMoneyFromMinorUnits(60_000, "XOF")

	require.NoError(t, inv.Cancel("test", by))

	assert.Equal(t, domain.InvoiceStatusCancelled, inv.Status)
	assert.Equal(t, int64(0), inv.OutstandingAmount.Amount)
	assert.Equal(t, int64(40_000), inv.PaidAmount.Amount)
	assert.Equal(t, "XOF", inv.OutstandingAmount.Currency)
}

// With no charge on the ledger there is nothing to release: no entry is posted.
func TestReverseUnpaidCharge_NoChargePosted_PostsNothing(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	renterRepo, ownerRepo, agencyRepo, ledgerRepo := newMockRenterAccountRepo(), newMockOwnerAccountRepo(), newMockAgencyAccountRepo(), newMockLedgerRepo()
	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })

	require.NoError(t, poster.ReverseUnpaidCharge(context.Background(), inv, tenantID, actorID))
	assert.Empty(t, ledgerRepo.entries)
}

// Fully paid (nothing unpaid) or a disabled ledger: no release either.
func TestReverseUnpaidCharge_NothingUnpaidOrDisabled_PostsNothing(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	renterRepo, ownerRepo, agencyRepo, ledgerRepo := newMockRenterAccountRepo(), newMockOwnerAccountRepo(), newMockAgencyAccountRepo(), newMockLedgerRepo()
	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	enabled := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })
	inv.PaidAmount = inv.TotalAmount
	require.NoError(t, enabled.ReverseUnpaidCharge(context.Background(), inv, tenantID, actorID))

	inv.PaidAmount = sharedDomain.NewMoneyFromMinorUnits(0, "XOF")
	disabled := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return false })
	require.NoError(t, disabled.ReverseUnpaidCharge(context.Background(), inv, tenantID, actorID))

	assert.Empty(t, ledgerRepo.entries)
}
