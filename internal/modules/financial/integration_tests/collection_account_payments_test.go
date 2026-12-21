//go:build integration

package integration_tests

// Payments record the agency collection account they arrived in, and each
// account lists what it received over a period — on the real schema, running
// as app_user so row-level security keeps each agency to its own payments.

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

func TestCollectionAccountPayments(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	require.NotNil(t, sharedTestDB, "sharedTestDB must be provisioned by TestMain")
	prevRole := database.GetExecutionRole()
	database.SetExecutionRole("app_user")
	defer database.SetExecutionRole(prevRole)

	actor := uuid.New()
	agencyA, agencyB := uuid.New(), uuid.New()
	insertPaymentMethodTenant(t, sharedTestDB, agencyA, actor, "collect_a_"+agencyA.String()[:8], "west_africa")
	insertPaymentMethodTenant(t, sharedTestDB, agencyB, actor, "collect_b_"+agencyB.String()[:8], "west_africa")
	tenantA, tenantB := sharedDomain.MustParseID(agencyA.String()), sharedDomain.MustParseID(agencyB.String())
	by := sharedDomain.MustParseID(actor.String())

	partyRepo := financialRepos.NewPartyAccountRepository(sharedPilotPool, nil)
	partySvc := financialSvc.NewPartyAccountService(partyRepo, partyRepo, database.NewPgxTxManager(sharedPilotPool), &noopLogger{})
	ctxA := database.ContextWithTenant(context.Background(), agencyA.String())
	account, err := partySvc.Create(ctxA, financialSvc.CreatePartyAccountRequest{
		HolderType: string(financialDomain.HolderTypeAgency), HolderID: tenantA, HolderName: "Agency A",
		DestinationKind: string(financialDomain.DestinationKindMobileMoney), DisplayLabel: "Orange Money",
		IsPrimary: true, ShowOnDocuments: true,
		Details: map[string]interface{}{"provider": "orange_money", "phone": "0700000000", "account_name": "AGENCY A"},
	}, tenantA, by)
	require.NoError(t, err)

	payments := financialRepos.NewPaymentRepository(sharedPilotPool)
	record := func(tenant sharedDomain.ID, amount int64, paidAt time.Time, status financialDomain.PaymentStatus, accountID *sharedDomain.ID) sharedDomain.ID {
		ctx := database.ContextWithTenant(context.Background(), tenant.String())
		p := financialDomain.NewPayment(sharedDomain.NewMoneyFromMinorUnits(amount, "XOF"), "rent",
			sharedDomain.NewID(), tenant, tenant, financialDomain.PaymentMethod("orange_money"), "manual", financialDomain.PaymentTypeRent)
		p.CollectionAccountID = accountID
		if status == financialDomain.PaymentStatusCompleted {
			require.NoError(t, p.UpdateStatus(status, &by, "test", ""))
		}
		p.SetCompletionTime(paidAt)
		require.NoError(t, payments.Create(ctx, p))
		return p.ID
	}
	accountID := account.ID
	nov5 := time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC)
	inNov := record(tenantA, 150000, nov5, financialDomain.PaymentStatusCompleted, &accountID)
	// A pending payment is dated the day it is recorded (today).
	pending := record(tenantA, 50000, time.Now().UTC(), financialDomain.PaymentStatusPending, &accountID)
	record(tenantA, 99000, nov5.AddDate(3, 0, 0), financialDomain.PaymentStatusCompleted, &accountID) // after the period
	record(tenantA, 77000, nov5, financialDomain.PaymentStatusCompleted, nil)                         // not recorded against an account

	// Stored on the payment.
	stored, err := payments.GetByID(ctxA, inNov)
	require.NoError(t, err)
	require.NotNil(t, stored.CollectionAccountID)
	assert.Equal(t, accountID, *stored.CollectionAccountID)

	reader, ok := payments.(financialDomain.CollectionAccountPaymentReader)
	require.True(t, ok, "the payment repository lists collection account payments")
	from, to := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), time.Now().UTC().AddDate(0, 0, 1)

	got, err := reader.ListByCollectionAccount(ctxA, tenantA, accountID, from, to)
	require.NoError(t, err)
	ids := []sharedDomain.ID{}
	for _, p := range got {
		ids = append(ids, p.ID)
	}
	assert.ElementsMatch(t, []sharedDomain.ID{inNov, pending}, ids, "this account's payments in the period only")
	for _, p := range got {
		if p.ID == inNov {
			assert.Equal(t, int64(150000), p.Amount.Amount)
			assert.Equal(t, "completed", p.Status)
			assert.Equal(t, "2026-11-05", p.PaymentDate.Format("2006-01-02"))
		}
	}

	// Another agency sees nothing of it.
	ctxB := database.ContextWithTenant(context.Background(), agencyB.String())
	other, err := reader.ListByCollectionAccount(ctxB, tenantB, accountID, from, to)
	require.NoError(t, err)
	assert.Empty(t, other)
}
