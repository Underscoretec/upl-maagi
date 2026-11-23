package services

// Unit tests for the per-property commission rate resolution added to
// InvoiceLedgerPoster.postOwnerAgencyLegsForAllocation (#1171). The active
// rental engagement's rate is authoritative; a nil engagement rate falls back
// to the owner-account rate, and an explicit 0.0 on the engagement is honoured
// (owner keeps the full rent portion, no agency leg).

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// engagementRateStub implements the ActiveRentalEngagementReader port: rate nil →
// an active engagement with no property-specific rate (falls back to the owner-
// account rate); errReturned → lookup failure. id is nil (not needed by these
// rate-fallback tests).
type engagementRateStub struct {
	rate        *float64
	errReturned error
}

func (r *engagementRateStub) ActiveRentalEngagement(_ context.Context, _, _ sharedDomain.ID) (*sharedDomain.ID, *float64, bool, error) {
	if r.errReturned != nil {
		return nil, nil, false, r.errReturned
	}
	return nil, r.rate, true, nil
}

// Engagement rate (10%) overrides the owner-account rate (8%).
func TestPostOwnerAgencyLegs_EngagementRateOverridesOwnerAccountRate(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 8.0)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })
	poster.SetEngagementReader(&engagementRateStub{rate: floatPtr(10.0)})

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	require.Len(t, ledgerRepo.entries, 2)
	var ownerEntry, agencyEntry *domain.LedgerEntry
	for _, e := range ledgerRepo.entries {
		switch e.AccountType {
		case domain.AccountTypeOwner:
			ownerEntry = e
		case domain.AccountTypeAgency:
			agencyEntry = e
		}
	}
	require.NotNil(t, ownerEntry)
	require.NotNil(t, agencyEntry)
	assert.Equal(t, int64(10_000), agencyEntry.Amount.Amount, "commission = engagement 10%% of 100_000, not owner-account 8%%")
	assert.Equal(t, int64(90_000), ownerEntry.Amount.Amount, "owner credit = 100_000 - 10_000")
}

// A nil engagement rate falls back to the owner-account rate (8%).
func TestPostOwnerAgencyLegs_NilEngagementRate_FallsBackToOwnerAccount(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 8.0)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })
	poster.SetEngagementReader(&engagementRateStub{rate: nil}) // active engagement, but no property-specific rate

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	require.Len(t, ledgerRepo.entries, 2)
	var agencyEntry *domain.LedgerEntry
	for _, e := range ledgerRepo.entries {
		if e.AccountType == domain.AccountTypeAgency {
			agencyEntry = e
		}
	}
	require.NotNil(t, agencyEntry)
	assert.Equal(t, int64(8_000), agencyEntry.Amount.Amount, "falls back to owner-account 8%% when engagement has no rate")
}

// An explicit 0% on the engagement is honoured over the owner-account rate:
// owner keeps the full rent portion and no agency leg is posted.
func TestPostOwnerAgencyLegs_ExplicitZeroEngagementRate_Honoured(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 8.0) // owner-account says 8%
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })
	poster.SetEngagementReader(&engagementRateStub{rate: floatPtr(0.0)}) // engagement explicitly 0%

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	require.Len(t, ledgerRepo.entries, 1, "explicit 0%% engagement → owner-only, no agency leg")
	assert.Equal(t, domain.AccountTypeOwner, ledgerRepo.entries[0].AccountType)
	assert.Equal(t, int64(100_000), ledgerRepo.entries[0].Amount.Amount, "owner gets the full rent portion at 0%%")
}

// A lookup error is non-fatal: the poster falls back to the owner-account rate.
func TestPostOwnerAgencyLegs_EngagementLookupError_FallsBackToOwnerAccount(t *testing.T) {
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	renterRepo := newMockRenterAccountRepo()
	ownerRepo := newMockOwnerAccountRepo()
	agencyRepo := newMockAgencyAccountRepo()
	ledgerRepo := newMockLedgerRepo()

	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 8.0)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)

	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })
	poster.SetEngagementReader(&engagementRateStub{errReturned: assertErr{}})

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	require.Len(t, ledgerRepo.entries, 2)
	var agencyEntry *domain.LedgerEntry
	for _, e := range ledgerRepo.entries {
		if e.AccountType == domain.AccountTypeAgency {
			agencyEntry = e
		}
	}
	require.NotNil(t, agencyEntry)
	assert.Equal(t, int64(8_000), agencyEntry.Amount.Amount, "lookup error → fall back to owner-account 8%%")
}

type assertErr struct{}

func (assertErr) Error() string { return "engagement lookup failed" }
