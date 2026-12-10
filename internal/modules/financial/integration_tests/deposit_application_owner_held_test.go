//go:build integration

package integration_tests

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

type ownerHeldCustody struct{}

func (ownerHeldCustody) LeaseDepositCustody(context.Context, sharedDomain.ID, sharedDomain.ID) (string, error) {
	return "held_by_owner", nil
}

// The renter stops paying the last two months and asks for the deposit the owner
// holds to cover them: the owner keeps the deposit as that rent, the agency's
// commission is charged to the owner's balance, and no trust money moves.
func TestDepositApplication_OwnerHeld_LastMonthsCoveredByTheDeposit(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ensureAgencyAccount(t, tenantID)
	renterID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	ownerAcct := seedOwnerAccountWithBalance(t, tenantID, ownerID, actorID, 0, "XOF") // 10% commission
	renterAcct := seedRenterAccountWithBalance(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, 400_000, "XOF")
	cleanupSettlement(t, tenantID, renterAcct.GetID(), ownerAcct.GetID())

	svc := buildRenterAccountServiceAltBSettlement(t).
		WithOwnerAccountReader(financialRepos.NewOwnerAccountRepository(sharedPilotPool)).
		WithDepositCustodyReader(ownerHeldCustody{})
	_, err := svc.ProcessSettlement(context.Background(), financialSvc.ProcessSettlementRequest{
		LeaseID: leaseID, RenterID: renterID, OwnerID: ownerID, PropertyID: propertyID, TenantID: tenantID,
		TerminationDate:     time.Now().UTC(),
		SecurityDepositHeld: sharedDomain.NewMoneyFromMinorUnits(400_000, "XOF"),
		Deductions: []financialSvc.SettlementDeductionItem{
			{Type: "unpaid_rent", Description: "Two unpaid months", Amount: sharedDomain.NewMoneyFromMinorUnits(400_000, "XOF")},
		},
		CalculatedBy: actorID,
	})
	require.NoError(t, err)

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	gotRenter, err := financialRepos.NewRenterAccountRepository(sharedPilotPool).GetByID(ctx, renterAcct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), gotRenter.Balance.Amount, "the renter owes nothing")

	gotOwner, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByID(ctx, ownerAcct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(-40_000), gotOwner.Balance.Amount, "−400,000 deposit kept + 360,000 rent net")

	bal, err := financialRepos.NewAgencyBucketBalanceReader(sharedPilotPool).BucketBalances(ctx, tenantID, "XOF")
	require.NoError(t, err)
	assert.Zero(t, bal.DepositLiability.Amount, "the agency never held this deposit")
	assert.Zero(t, bal.Cash.Amount, "no trust cash moves")
	assert.Equal(t, int64(40_000), bal.Commission.Amount)
}

// A refund is paid from the owner's available funds only; the rest is the
// owner's to pay the renter.
func TestDepositApplication_OwnerHeld_RefundCappedByTheOwnersFunds(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ensureAgencyAccount(t, tenantID)
	renterID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	ownerAcct := seedOwnerAccountWithBalance(t, tenantID, ownerID, actorID, 250_000, "XOF")
	renterAcct := seedRenterAccountWithBalance(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, 100_000, "XOF")
	cleanupSettlement(t, tenantID, renterAcct.GetID(), ownerAcct.GetID())

	svc := buildRenterAccountServiceAltBSettlement(t).
		WithOwnerAccountReader(financialRepos.NewOwnerAccountRepository(sharedPilotPool)).
		WithDepositCustodyReader(ownerHeldCustody{})
	_, err := svc.ProcessSettlement(context.Background(), financialSvc.ProcessSettlementRequest{
		LeaseID: leaseID, RenterID: renterID, OwnerID: ownerID, PropertyID: propertyID, TenantID: tenantID,
		TerminationDate:     time.Now().UTC(),
		SecurityDepositHeld: sharedDomain.NewMoneyFromMinorUnits(400_000, "XOF"),
		Deductions: []financialSvc.SettlementDeductionItem{
			{Type: "restoration", Description: "Repairs", Amount: sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")},
		},
		CalculatedBy: actorID,
	})
	require.NoError(t, err)

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	gotOwner, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByID(ctx, ownerAcct.GetID(), tenantID)
	require.NoError(t, err)
	// 250,000 − 100,000 applied = 150,000 available → the agency pays 150,000 of the 300,000 refund.
	assert.Equal(t, int64(0), gotOwner.Balance.Amount, "the owner's funds pay what they can")

	bal, err := financialRepos.NewAgencyBucketBalanceReader(sharedPilotPool).BucketBalances(ctx, tenantID, "XOF")
	require.NoError(t, err)
	assert.Equal(t, int64(-150_000), bal.Cash.Amount, "the agency pays only from the owner's funds")
	assert.Zero(t, bal.DepositLiability.Amount)
}
