//go:build integration

package integration_tests

// Integration test for the renter-credit lifecycle consume path
// (renter-credit-lifecycle.md, Phase 3). RenterCreditApplicationService.
// ApplyAvailableCredit draws a renter's standing credit down against their open
// invoices by posting ONE projector-authoritative CategoryCreditApplication
// transaction per invoice (renter payment −A, agency renter_credit −A, owner +net,
// agency commission +comm, NO cash), recording the negative drawdown, and reducing
// the invoice outstanding. This exercises the real Postgres-backed projector so the
// account balances + bucket projections + invoice row are all verified end to end.
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run RenterCreditApplication

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialEvents "maagi/internal/modules/financial/infrastructure/events"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// buildRenterCreditApplicationService wires the service against the shared
// migrated testcontainer, with a full Alt-B projector (account repos + pgx tx
// writers) exactly as production wires it, so ProjectInlineCtx updates balances.
func buildRenterCreditApplicationService(t *testing.T) *financialSvc.RenterCreditApplicationService {
	t.Helper()
	db := openTransactionTestDB(t)

	creditRepo := financialRepos.NewRenterCreditRepository(sharedPilotPool)
	invoiceRepo := financialRepos.NewInvoiceRepository(sharedPilotPool).(*financialRepos.InvoiceRepository)
	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	ownerRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	agencyRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	inboxStore := inbox.NewInboxStorePgx(sharedPilotPool)

	txSvc := buildTransactionService(t, db)
	projector := financialEvents.NewLedgerProjector(ledgerRepo, inboxStore, &noopLogger{})
	projector.WithAccountRepositories(
		financialRepos.NewOwnerAccountRepository(sharedPilotPool),
		financialRepos.NewRenterAccountRepository(sharedPilotPool),
		financialRepos.NewAgencyAccountRepository(sharedPilotPool),
	)
	projector.WithPgxTxWriters(
		ledgerRepo.(*financialRepos.LedgerRepository),
		ownerRepo.(*financialRepos.OwnerAccountRepository),
		renterAcctRepo.(*financialRepos.RenterAccountRepository),
		agencyRepo.(*financialRepos.AgencyAccountRepository),
		financialRepos.NewVendorAccountRepository(sharedPilotPool).(*financialRepos.VendorAccountRepository),
	)

	return financialSvc.NewRenterCreditApplicationService(
		creditRepo,
		invoiceRepo,
		renterAcctRepo,
		ownerRepo.(*financialRepos.OwnerAccountRepository),
		txSvc,
		projector,
		database.NewPgxTxManager(sharedPilotPool),
		&noopLogger{},
	)
}

// TestRenterCreditApplication_SettlesOpenInvoiceFromCredit: a renter holds a
// 30,000 standing credit over a single open 100,000 rent invoice (owner at 10%).
// After ApplyAvailableCredit: invoice outstanding 70,000, credit balance 0, renter
// AR down 30,000, owner payable +27,000, agency renter_credit −30,000, commission
// +3,000, no cash movement.
func TestRenterCreditApplication_SettlesOpenInvoiceFromCredit(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ensureAgencyAccount(t, tenantID)

	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ensureUser(t, tenantID, actorID) // financial.invoice_items.created_by FK

	const (
		AR       = int64(100_000)
		credit   = int64(30_000)
		commMinr = int64(3_000)  // 10% of 30_000
		ownerNet = int64(27_000) // credit − commission
		residual = int64(70_000) // AR − credit
	)

	ownerAcct := seedOwnerAccountWithRate(t, tenantID, ownerID, actorID, 10.0, "XOF")
	renterAcct := seedRenterAccountWithBalance(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, AR, "XOF")
	cleanupSettlement(t, tenantID, renterAcct.GetID(), ownerAcct.GetID())

	db := openTransactionTestDB(t)
	inv := seedIssuedInvoice(t, db, tenantID, renterID, leaseID, propertyID, actorID, AR, "XOF")

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	// Seed a standing credit for the client (renter-profile id = invoice client id).
	creditRepo := financialRepos.NewRenterCreditRepository(sharedPilotPool)
	require.NoError(t, creditRepo.AddCredit(ctx, tenantID, renterID,
		sharedDomain.NewMoneyFromMinorUnits(credit, "XOF"), "legacy import — prior credit", actorID))
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.renter_credit_entries WHERE tenant_id = ?", tenantID.String())
	})

	svc := buildRenterCreditApplicationService(t)
	apps, err := svc.ApplyAvailableCredit(ctx, tenantID, renterID, actorID, time.Now().UTC())
	require.NoError(t, err)
	require.Len(t, apps, 1)
	assert.Equal(t, credit, apps[0].Amount.Amount)

	// Invoice outstanding reduced by the applied credit.
	gotInv, err := financialRepos.NewInvoiceRepository(sharedPilotPool).(*financialRepos.InvoiceRepository).FindByID(ctx, tenantID, inv.ID)
	require.NoError(t, err)
	require.NotNil(t, gotInv)
	assert.Equal(t, residual, gotInv.OutstandingAmount.Amount, "invoice outstanding reduced by the applied credit")

	// Standing credit fully consumed.
	bal, err := creditRepo.BalanceByClient(ctx, tenantID, renterID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), bal.Amount, "standing credit drawn down to 0")

	// Renter AR down by A.
	gotRenter, err := financialRepos.NewRenterAccountRepository(sharedPilotPool).GetByID(ctx, renterAcct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, residual, gotRenter.Balance.Amount, "renter AR reduced by the applied credit")

	// Owner payable up by the net (credit − commission).
	gotOwner, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByID(ctx, ownerAcct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, ownerNet, gotOwner.Balance.Amount, "owner payable up by credit net of commission")

	// Agency buckets: renter_credit −A, commission +comm, NO cash.
	buckets, err := financialRepos.NewAgencyBucketBalanceReader(sharedPilotPool).BucketBalances(ctx, tenantID, "XOF")
	require.NoError(t, err)
	assert.Equal(t, -credit, buckets.RenterCredit.Amount, "renter_credit liability released by A")
	assert.Equal(t, commMinr, buckets.Commission.Amount, "agency commission on the applied amount")
	assert.Equal(t, int64(0), buckets.Cash.Amount, "credit application moves no cash")

	// Trust identity: owner net + commission = A = −renter_credit; Δcash = 0.
	assert.Equal(t, credit, gotOwner.Balance.Amount+buckets.Commission.Amount,
		"owner net + commission equals the applied amount (offsets renter_credit)")
}

// TestRenterCreditApplication_ConcurrentDrainsSpendTheCreditOnce: the same
// renter's credit drawn down by several callers at once (the invoice.created
// auto-apply and a reconciliation drain did this on an import) is applied once.
// Without the per-renter lock they all read the same balance: a 350,000 credit
// was applied twice and the renter's credit went negative.
func TestRenterCreditApplication_ConcurrentDrainsSpendTheCreditOnce(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ensureAgencyAccount(t, tenantID)

	renterID, leaseID, propertyID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID()
	ensureUser(t, tenantID, actorID)

	const rent, credit = int64(350_000), int64(350_000)
	ownerAcct := seedOwnerAccountWithRate(t, tenantID, ownerID, actorID, 10.0, "XOF")
	renterAcct := seedRenterAccountWithBalance(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, 2*rent, "XOF")
	cleanupSettlement(t, tenantID, renterAcct.GetID(), ownerAcct.GetID())

	db := openTransactionTestDB(t)
	first := seedIssuedInvoice(t, db, tenantID, renterID, leaseID, propertyID, actorID, rent, "XOF")
	second := seedIssuedInvoice(t, db, tenantID, renterID, leaseID, propertyID, actorID, rent, "XOF")

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	creditRepo := financialRepos.NewRenterCreditRepository(sharedPilotPool)
	require.NoError(t, creditRepo.AddCredit(ctx, tenantID, renterID,
		sharedDomain.NewMoneyFromMinorUnits(credit, "XOF"), "invoice overpayment", actorID))
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.renter_credit_entries WHERE tenant_id = ?", tenantID.String())
	})

	svc := buildRenterCreditApplicationService(t)
	const callers = 4
	var wg sync.WaitGroup
	start := make(chan struct{})
	applied := make([]int, callers)
	errs := make([]error, callers)
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			apps, err := svc.ApplyAvailableCredit(ctx, tenantID, renterID, actorID, time.Now().UTC())
			applied[i], errs[i] = len(apps), err
		}(i)
	}
	close(start)
	wg.Wait()

	total := 0
	for i := 0; i < callers; i++ {
		require.NoError(t, errs[i])
		total += applied[i]
	}
	assert.Equal(t, 1, total, "the credit is applied by exactly one caller")

	bal, err := creditRepo.BalanceByClient(ctx, tenantID, renterID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), bal.Amount, "the credit is spent once, never below zero")

	invRepo := financialRepos.NewInvoiceRepository(sharedPilotPool).(*financialRepos.InvoiceRepository)
	var outstanding int64
	for _, id := range []sharedDomain.ID{first.ID, second.ID} {
		inv, err := invRepo.FindByID(ctx, tenantID, id)
		require.NoError(t, err)
		outstanding += inv.OutstandingAmount.Amount
	}
	assert.Equal(t, 2*rent-credit, outstanding, "exactly one invoice settled from the credit")

	gotRenter, err := financialRepos.NewRenterAccountRepository(sharedPilotPool).GetByID(ctx, renterAcct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, outstanding, gotRenter.Balance.Amount, "the renter account still equals the open invoices")
}
