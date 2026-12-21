//go:build integration

package integration_tests

// The invoice.created auto-apply of renter credit must give way to an import. An
// import runs its whole job in one transaction, so once it has posted a payment it
// holds the agency accounts until the job commits. The auto-apply locks the renter's
// account and then waits for an agency account; when the import then needs that
// renter's account, the two wait on each other. Postgres cancelled the import row
// (KCRA re-import: 6 payments lost). The auto-apply now stops waiting first.
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run RenterCreditAutoApply

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialEvents "maagi/internal/modules/financial/infrastructure/events"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	sharedEvents "maagi/internal/shared/events"
	"maagi/internal/shared/infrastructure/database"
)

// noopChargePoster stands in for the charge leg, which isn't under test here.
type noopChargePoster struct{}

func (noopChargePoster) PostCharge(context.Context, sharedDomain.ID, sharedDomain.ID, sharedDomain.ID) error {
	return nil
}

func TestRenterCreditAutoApply_YieldsToImportHoldingAgencyAccounts(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ensureAgencyAccount(t, tenantID)

	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ensureUser(t, tenantID, actorID)

	ownerAcct := seedOwnerAccountWithRate(t, tenantID, ownerID, actorID, 10.0, "XOF")
	renterAcct := seedRenterAccountWithBalance(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, 100_000, "XOF")
	cleanupSettlement(t, tenantID, renterAcct.GetID(), ownerAcct.GetID())

	db := openTransactionTestDB(t)
	inv := seedIssuedInvoice(t, db, tenantID, renterID, leaseID, propertyID, actorID, 100_000, "XOF")

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	creditRepo := financialRepos.NewRenterCreditRepository(sharedPilotPool)
	require.NoError(t, creditRepo.AddCredit(ctx, tenantID, renterID,
		sharedDomain.NewMoneyFromMinorUnits(30_000, "XOF"), "legacy import — prior credit", actorID))
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.renter_credit_entries WHERE tenant_id = ?", tenantID.String())
	})

	// The "import": a long transaction that already holds the agency accounts.
	importTx, err := sharedPilotPool.Begin(ctx)
	require.NoError(t, err)
	defer func() { _ = importTx.Rollback(context.Background()) }()
	_, err = importTx.Exec(ctx, "SELECT id FROM financial.agency_accounts WHERE tenant_id = $1 FOR UPDATE", tenantID.String())
	require.NoError(t, err)
	// In the KCRA import the import started waiting before the auto-apply did, so its
	// deadlock check ran first and it was cancelled. Reproduce that order: the import
	// checks for a deadlock after 800ms, the auto-apply after the default 1s.
	_, err = importTx.Exec(ctx, "SET LOCAL deadlock_timeout = '800ms'")
	require.NoError(t, err)
	var importPID int
	require.NoError(t, importTx.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&importPID))

	handler := financialEvents.NewInvoiceLedgerPostingHandler(noopChargePoster{}, sharedPilotPool, &noopLogger{}, nil).
		WithCreditApplier(buildRenterCreditApplicationService(t))
	evt := sharedEvents.NewInvoiceCreatedEvent(
		inv.ID, inv.InvoiceNumber, tenantID, renterID, inv.ClientName, inv.ClientEmail,
		inv.TotalAmount.Amount, "XOF", inv.DueDate, string(financialDomain.InvoiceTypeRental),
		true, false, actorID,
	)
	handled := make(chan error, 1)
	go func() { handled <- handler.Handle(context.Background(), evt) }()

	// Once the auto-apply holds the renter's account and waits for the agency account,
	// the import asks for the renter's account.
	require.Eventually(t, func() bool {
		var waiting bool
		_ = sharedPilotPool.QueryRow(context.Background(),
			`SELECT EXISTS (SELECT 1 FROM pg_stat_activity
			  WHERE pid <> $1 AND wait_event_type = 'Lock' AND query ILIKE '%agency_accounts%FOR UPDATE%')`,
			importPID).Scan(&waiting)
		return waiting
	}, 5*time.Second, 10*time.Millisecond, "the auto-apply never waited for the agency account")
	_, err = importTx.Exec(ctx, "SELECT id FROM financial.renter_accounts WHERE id = $1 FOR UPDATE", renterAcct.GetID().String())
	require.NoError(t, err, "the import must get the renter's account, not be cancelled as a deadlock victim")

	select {
	case err := <-handled:
		assert.NoError(t, err, "auto-apply is best-effort: the handler still succeeds")
	case <-time.After(10 * time.Second):
		t.Fatal("the invoice.created handler did not return")
	}
	require.NoError(t, importTx.Rollback(ctx))

	bal, err := creditRepo.BalanceByClient(ctx, tenantID, renterID)
	require.NoError(t, err)
	assert.Equal(t, int64(30_000), bal.Amount, "the credit stays standing, to be applied later")
}
