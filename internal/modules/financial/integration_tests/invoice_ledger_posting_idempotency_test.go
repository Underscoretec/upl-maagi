//go:build integration

package integration_tests

// IF-14 — race-proof idempotent invoice-first charge posting
// (docs/BACKLOG.md §A IF-14). A live smoke test found TWO financial.transactions
// rows for a single invoice (source_type=invoice, same amount, 38ms apart)
// after activating one invoice-mode lease — doubling renter_accounts.balance
// (1,200,000 posted for a 600,000 invoice).
//
// Root cause: InvoiceLedgerPoster.PostCharge (and the sibling owner/agency leg
// poster, LedgerService.PostRentCollectionSplit) guarded against double-posting
// with a check-then-act LedgerRepository.ExistsBySource query and NO DB-level
// uniqueness. Under the Alt-B ledger pipeline
// (event_driven_ledger_for_post_charge_to_renter=true — the default in
// configs/features/feature_flags.json, and the pipeline these tests wire
// explicitly to match production) the derived ledger_entries never even carry
// source_type/source_id (LedgerProjector.newEntry does not call WithSource),
// so ExistsBySource's own fast-path check silently never matches under that
// pipeline — the check-then-act gap was strictly worse than "racy": it was a
// permanent no-op for the write path production actually runs.
//
// These tests reproduce the double-post deterministically (sequential double
// call needs no goroutines to trigger it under Alt-B) and prove the fix: the
// partial unique index (migration 20260809031929, on
// financial.transactions(tenant_id, source_type, source_id)) makes the second
// insert fail, and the write path (TransactionService.CreateTransactionInTx +
// LedgerService.postChargeToRenterAltB) converts that failure into an
// idempotent no-op instead of a duplicate row / doubled balance.
//
// See invoice_ledger_posting_g4_test.go for the equivalent legacy
// (non-Alt-B) coverage — that suite predates this fix and, because it never
// wires the Alt-B pipeline, never exercised the pathway the live bug actually
// occurred under.
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run InvoiceLedgerPostingIdempotency -v

import (
	"context"
	"database/sql"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialEvents "maagi/internal/modules/financial/infrastructure/events"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	sharedEvents "maagi/internal/shared/events"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// buildInvoiceLedgerPosterAltB wires InvoiceLedgerPoster + LedgerService with
// the Alt-B pipeline (TransactionService + LedgerProjector) enabled for both
// PostChargeToRenter and PostPaymentToRenter — matching the real defaults in
// configs/features/feature_flags.json ("event_driven_ledger_for_post_charge_
// to_renter": true). buildInvoiceLedgerPoster (invoice_ledger_posting_g4_test.go)
// never wires this pipeline, so it exercises only the legacy write path — not
// what production actually runs, and not the pathway the live IF-14 double-
// charge occurred under.
func buildInvoiceLedgerPosterAltB(t *testing.T, db *sql.DB, enabled func() bool) (
	*financialSvc.InvoiceLedgerPoster,
	financialDomain.RenterAccountRepository,
	financialDomain.LedgerRepository,
	*inbox.InboxStore,
) {
	t.Helper()
	invoiceRepo := financialRepos.NewInvoiceRepository(sharedPilotPool)
	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	vendorAcctRepo := financialRepos.NewVendorAccountRepository(sharedPilotPool)
	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)
	inboxStore := inbox.NewInboxStorePgx(sharedPilotPool)

	ledgerSvc := financialSvc.NewLedgerService(
		ledgerRepo, renterAcctRepo, ownerAcctRepo, agencyAcctRepo, vendorAcctRepo,
		&noopEventBus{}, &noopLogger{}, outboxStore,
	)
	txSvc := buildTransactionService(t, db)
	projector := financialEvents.NewLedgerProjector(ledgerRepo, inboxStore, &noopLogger{})
	projector.WithAccountRepositories(ownerAcctRepo, renterAcctRepo, agencyAcctRepo)
	// The Alt-B charge/payment-to-renter methods now run on pgx (RunInTenantTx +
	// ProjectInlineOnTx + account UpdateOnTx), so the projector needs its pgx
	// tx-writers and the service needs the pilot pool + account pgx-writer ports.
	projector.WithPgxTxWriters(
		ledgerRepo.(*financialRepos.LedgerRepository),
		ownerAcctRepo.(*financialRepos.OwnerAccountRepository),
		renterAcctRepo.(*financialRepos.RenterAccountRepository),
		agencyAcctRepo.(*financialRepos.AgencyAccountRepository),
		financialRepos.NewVendorAccountRepository(sharedPilotPool).(*financialRepos.VendorAccountRepository),
	)
	ledgerSvc.WithAltBPipeline(txSvc, projector)
	ledgerSvc.WithTxManager(database.NewPgxTxManager(sharedPilotPool))
	ledgerSvc.WithRenterAccountPgxWriter(renterAcctRepo.(financialSvc.RenterAccountPgxWriter))
	ledgerSvc.WithOwnerAccountPgxWriter(ownerAcctRepo.(financialSvc.OwnerAccountPgxWriter))
	ledgerSvc.WithLedgerPgxWriter(ledgerRepo.(financialSvc.LedgerPgxWriter))
	ledgerSvc.WithAgencyAccountPgxWriter(agencyAcctRepo.(financialSvc.AgencyAccountPgxWriter))

	poster := financialSvc.NewInvoiceLedgerPoster(invoiceRepo, renterAcctRepo, ownerAcctRepo, ledgerRepo, ledgerSvc, enabled, &noopLogger{})
	return poster, renterAcctRepo, ledgerRepo, inboxStore
}

// countInvoiceTransactions returns how many financial.transactions rows carry
// source_type='invoice' for this exact invoice — the direct measure of the
// live bug (two rows, same invoice, same amount).
func countInvoiceTransactions(t *testing.T, tenantID, invoiceID sharedDomain.ID) int64 {
	t.Helper()
	db := openTransactionTestDB(t)
	var count int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.transactions WHERE tenant_id = ? AND source_type = 'invoice' AND source_id = ?`,
		tenantID, invoiceID,
	).Scan(&count))
	return count
}

// ---------------------------------------------------------------------------
// 1. Sequential double-post — the deterministic reproduction of the live bug.
// ---------------------------------------------------------------------------

func TestInvoiceLedgerPostingIdempotency_SequentialDoublePost_ExactlyOneChargeAltB(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, clientID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	setBillingMode(t, tenantID, acct.GetID(), financialDomain.BillingModeInvoice)
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 600_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())

	poster, renterAcctRepo, _, _ := buildInvoiceLedgerPosterAltB(t, db, flagAlwaysOn)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	// First post: the real charge.
	require.NoError(t, poster.PostCharge(ctx, inv.ID, tenantID, actorID))
	// Second post: simulates a redelivered invoice.created event (or a second
	// caller) landing after the first has already committed. BEFORE the fix
	// this silently created a SECOND financial.transactions row — under the
	// Alt-B pipeline, ExistsBySource never even observes the first post (see
	// file doc comment) — and doubled the renter's balance.
	require.NoError(t, poster.PostCharge(ctx, inv.ID, tenantID, actorID),
		"a duplicate post must be a silent idempotent no-op, not an error")

	assert.Equal(t, int64(1), countInvoiceTransactions(t, tenantID, inv.ID),
		"exactly one financial.transactions row must exist for this invoice")

	updated, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(600_000), updated.Balance.Amount,
		"renter AR balance must equal the invoice total, not 2x it")
}

// ---------------------------------------------------------------------------
// 2. Concurrency — two goroutines race to post the same charge. Proves the DB
//    constraint (not just the sequential check) is what makes this safe.
// ---------------------------------------------------------------------------

func TestInvoiceLedgerPostingIdempotency_ConcurrentPost_ExactlyOneChargeAltB(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, clientID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	setBillingMode(t, tenantID, acct.GetID(), financialDomain.BillingModeInvoice)
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 250_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())

	poster, renterAcctRepo, _, _ := buildInvoiceLedgerPosterAltB(t, db, flagAlwaysOn)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	const racers = 2
	var wg sync.WaitGroup
	errs := make([]error, racers)
	start := make(chan struct{})
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			errs[idx] = poster.PostCharge(ctx, inv.ID, tenantID, actorID)
		}(i)
	}
	close(start)
	wg.Wait()

	for i, err := range errs {
		assert.NoError(t, err, "concurrent post %d must not surface the duplicate as an error", i)
	}

	assert.Equal(t, int64(1), countInvoiceTransactions(t, tenantID, inv.ID),
		"the unique index — not the check-then-act guard — must be what makes this exactly one under a real race")

	updated, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(250_000), updated.Balance.Amount)
}

// ---------------------------------------------------------------------------
// 3. Full path: handler redelivery + reconciliation match/delta-0.
// ---------------------------------------------------------------------------

func TestInvoiceLedgerPostingIdempotency_HandlerRedelivery_ReconciliationMatchesAltB(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, clientID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	setBillingMode(t, tenantID, acct.GetID(), financialDomain.BillingModeInvoice)
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 400_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())

	poster, _, _, inboxStore := buildInvoiceLedgerPosterAltB(t, db, flagAlwaysOn)
	handler := financialEvents.NewInvoiceLedgerPostingHandler(poster, sharedPilotPool, &noopLogger{}, inboxStore)

	evt := sharedEvents.NewInvoiceCreatedEvent(
		inv.ID, inv.InvoiceNumber, tenantID, clientID, inv.ClientName, inv.ClientEmail,
		inv.TotalAmount.Amount, "XOF", inv.DueDate, string(financialDomain.InvoiceTypeRental),
		true, false, actorID,
	)

	ctx := context.Background()
	// Same event, delivered twice — the legitimate at-least-once JetStream
	// redelivery scenario documented in docs/BACKLOG.md IF-14. The inbox
	// dedup wired onto InvoiceLedgerPostingHandler alongside this fix
	// short-circuits the second delivery before it ever reaches PostCharge;
	// the DB constraint from part 1 is the guarantee for anything that gets
	// past inbox dedup (concurrent calls, a different event ID, etc.).
	require.NoError(t, handler.Handle(ctx, evt))
	require.NoError(t, handler.Handle(ctx, evt), "redelivery of the same invoice.created event must not error")

	assert.Equal(t, int64(1), countInvoiceTransactions(t, tenantID, inv.ID))

	concreteInvoiceRepo, ok := financialRepos.NewInvoiceRepository(sharedPilotPool).(*financialRepos.InvoiceRepository)
	require.True(t, ok, "NewInvoiceRepository must return *InvoiceRepository to satisfy ReconciliationInvoiceReader")
	reconSvc := financialSvc.NewInvoiceLedgerReconciliationService(
		financialRepos.NewRenterAccountRepository(sharedPilotPool), concreteInvoiceRepo,
		financialRepos.NewPaymentAllocationRepository(sharedPilotPool), financialRepos.NewRenterCreditRepository(sharedPilotPool),
	)
	result, err := reconSvc.Reconcile(ctx, tenantID, financialSvc.ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	assert.Equal(t, financialSvc.ReconciliationMatch, result.Rows[0].Status)
	assert.Equal(t, int64(0), result.Rows[0].Delta, "double-delivered charge must still reconcile to delta 0")
}
