//go:build integration

package integration_tests

// G4 — charge-leg on invoice issue (invoice-first close-out, docs/BACKLOG.md
// §A IF-4). These tests exercise the real Postgres-backed path: a renter CHARGE
// posted from the invoice.created event, and a renter PAYMENT posted per
// settlement allocation from PaymentCorrelationService.CorrelatePayment — both
// flag-gated on IsInvoiceGenerationEnabled-equivalent boolean gates injected
// directly (no global flag mutation needed) and idempotent by
// (source_type, source_id).
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run InvoiceLedgerPosting

import (
	"context"
	"database/sql"
	"testing"
	"time"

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

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// buildInvoiceLedgerPoster wires a real InvoiceLedgerPoster + LedgerService
// backed by the shared migrated testcontainer.
//
// Phase B: the renter charge/payment legs (PostChargeToRenter / PostPaymentToRenter)
// have had their legacy GORM bodies deleted — they run exclusively on the Alt-B pgx
// pipeline now (the flag is permanently ON in production). So the LedgerService here
// is wired with the full Alt-B pipeline (TransactionService + LedgerProjector + pgx
// writers over sharedPilotPool), exactly as production wires it. The owner/agency
// split (PostRentCollectionSplit) is not flag-gated and still runs on GORM via db.
func buildInvoiceLedgerPoster(t *testing.T, db *sql.DB, enabled func() bool) (
	*financialSvc.InvoiceLedgerPoster,
	financialDomain.RenterAccountRepository,
	financialDomain.LedgerRepository,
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

	txSvc := buildTransactionService(t, db)
	projector := financialEvents.NewLedgerProjector(ledgerRepo, inboxStore, &noopLogger{})
	projector.WithAccountRepositories(
		financialRepos.NewOwnerAccountRepository(sharedPilotPool),
		financialRepos.NewRenterAccountRepository(sharedPilotPool),
		financialRepos.NewAgencyAccountRepository(sharedPilotPool),
	)
	projector.WithPgxTxWriters(
		ledgerRepo.(*financialRepos.LedgerRepository),
		ownerAcctRepo.(*financialRepos.OwnerAccountRepository),
		renterAcctRepo.(*financialRepos.RenterAccountRepository),
		agencyAcctRepo.(*financialRepos.AgencyAccountRepository),
		financialRepos.NewVendorAccountRepository(sharedPilotPool).(*financialRepos.VendorAccountRepository),
	)

	ledgerSvc := financialSvc.NewLedgerService(
		ledgerRepo, renterAcctRepo, ownerAcctRepo, agencyAcctRepo, vendorAcctRepo,
		&noopEventBus{}, &noopLogger{}, outboxStore,
	)
	ledgerSvc.WithAltBPipeline(txSvc, projector)
	ledgerSvc.WithTxManager(database.NewPgxTxManager(sharedPilotPool))
	ledgerSvc.WithRenterAccountPgxWriter(renterAcctRepo.(*financialRepos.RenterAccountRepository))
	ledgerSvc.WithOwnerAccountPgxWriter(ownerAcctRepo.(*financialRepos.OwnerAccountRepository))
	ledgerSvc.WithLedgerPgxWriter(ledgerRepo.(financialSvc.LedgerPgxWriter))
	ledgerSvc.WithAgencyAccountPgxWriter(agencyAcctRepo.(financialSvc.AgencyAccountPgxWriter))

	poster := financialSvc.NewInvoiceLedgerPoster(invoiceRepo, renterAcctRepo, ownerAcctRepo, ledgerRepo, ledgerSvc, enabled, &noopLogger{})
	return poster, renterAcctRepo, ledgerRepo
}

// seedIssuedInvoice persists a "sent" (issued) rent invoice linked to a lease,
// mirroring how the real invoice lifecycle issues an invoice (draft -> sent)
// before the invoice.created event fires.
func seedIssuedInvoice(
	t *testing.T, db *sql.DB,
	tenantID, clientID, leaseID, propertyID, by sharedDomain.ID,
	totalMinorUnits int64, currency string,
) *financialDomain.Invoice {
	t.Helper()
	inv := financialDomain.NewInvoice(clientID, tenantID, by, "Jean Dupont", "Loyer",
		time.Now().UTC().Add(720*time.Hour), currency, financialDomain.InvoiceTypeRental)
	inv.LeaseID = &leaseID
	inv.PropertyID = &propertyID
	require.NoError(t, inv.AddItem("Loyer", 1, sharedDomain.NewMoneyFromMinorUnits(totalMinorUnits, currency), 0))
	require.NoError(t, inv.Send(time.Now().UTC(), "renter@test.local", by))

	require.NoError(t, financialRepos.NewInvoiceRepository(sharedPilotPool).Create(context.Background(), inv))
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.invoices WHERE id = ?", inv.ID) })
	return inv
}

// dbTransactor adapts a GORM transaction to the services.Transactor port for the
// real, DB-backed PaymentCorrelationService in these tests. The service's repos
// run on the pgx pilot pool, so the GORM tx is just the test's atomicity seam.
type dbTransactor struct{ db *sql.DB }

func (t dbTransactor) RunInTransaction(ctx context.Context, fn func(context.Context) error) error {
	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// buildPaymentCorrelationService wires a real, DB-backed PaymentCorrelationService.
func buildPaymentCorrelationService(t *testing.T, db *sql.DB) *financialSvc.PaymentCorrelationService {
	t.Helper()
	invoiceRepoIface := financialRepos.NewInvoiceRepository(sharedPilotPool)
	concreteInv, ok := invoiceRepoIface.(*financialRepos.InvoiceRepository)
	require.True(t, ok, "NewInvoiceRepository must return *InvoiceRepository to satisfy OpenInvoiceRepository")

	return financialSvc.NewPaymentCorrelationService(
		concreteInv,
		financialRepos.NewPaymentAllocationRepository(sharedPilotPool),
		financialRepos.NewRenterCreditRepository(sharedPilotPool),
		dbTransactor{db: db},
	)
}

func cleanupInvoiceLedgerFixtures(t *testing.T, db *sql.DB, tenantID, invoiceID, accountID sharedDomain.ID) {
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.payment_allocations WHERE invoice_id = ?", invoiceID)
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.renter_accounts WHERE id = ?", accountID)
		// Phase B: the poster now drives the Alt-B pgx pipeline, which writes a
		// financial.transactions row + a transaction.created outbox event per
		// charge/payment. Drain them so leftover pending events don't pollute the
		// shared messaging.event_outbox that global processors (e.g. the DLQ test's
		// ProcessEventsWithLock drain) scan.
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ?", tenantID)
	})
}

func flagAlwaysOn() bool  { return true }
func flagAlwaysOff() bool { return false }

// ---------------------------------------------------------------------------
// 1. Charge on issue — flag ON
// ---------------------------------------------------------------------------

func TestInvoiceLedgerPosting_ChargeOnIssue_FlagOn_PostsChargeAndUpdatesBalance(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, clientID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	// IF-9 — InvoiceLedgerPoster only posts for invoice-mode accounts;
	// seedRenterAccount defaults to "schedule" (safe-by-default), so tests
	// exercising this poster must opt the fixture into "invoice" explicitly.
	setBillingMode(t, tenantID, acct.GetID(), financialDomain.BillingModeInvoice)
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 150_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())

	poster, renterAcctRepo, _ := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	handler := financialEvents.NewInvoiceLedgerPostingHandler(poster, sharedPilotPool, &noopLogger{}, inbox.NewInboxStorePgx(sharedPilotPool))

	evt := sharedEvents.NewInvoiceCreatedEvent(
		inv.ID, inv.InvoiceNumber, tenantID, clientID, inv.ClientName, inv.ClientEmail,
		inv.TotalAmount.Amount, "XOF", inv.DueDate, string(financialDomain.InvoiceTypeRental),
		true, false, actorID,
	)

	require.NoError(t, handler.Handle(context.Background(), evt))

	ctx := context.Background()
	// Under Alt-B the renter charge is balance-authoritative: it creates one
	// transaction sourced from the invoice and updates the renter AR balance; the
	// projector does not derive a standalone renter ledger row for the charge (the
	// balance is the record). Canonical Alt-B charge coverage lives in the sqlc_pilot
	// ledger_service flip test.
	require.Equal(t, int64(1), countInvoiceTransactions(t, tenantID, inv.ID),
		"charge on issue must create exactly one invoice-sourced transaction")

	updated, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(150_000), updated.Balance.Amount, "renter AR balance must reflect the invoice total as a debit")
}

// ---------------------------------------------------------------------------
// 2. Idempotency — re-delivery of invoice.created never double-posts
// ---------------------------------------------------------------------------

func TestInvoiceLedgerPosting_ChargeOnIssue_Redelivery_Idempotent(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, clientID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	// IF-9 — InvoiceLedgerPoster only posts for invoice-mode accounts;
	// seedRenterAccount defaults to "schedule" (safe-by-default), so tests
	// exercising this poster must opt the fixture into "invoice" explicitly.
	setBillingMode(t, tenantID, acct.GetID(), financialDomain.BillingModeInvoice)
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 100_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())

	poster, renterAcctRepo, _ := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	handler := financialEvents.NewInvoiceLedgerPostingHandler(poster, sharedPilotPool, &noopLogger{}, inbox.NewInboxStorePgx(sharedPilotPool))

	evt := sharedEvents.NewInvoiceCreatedEvent(
		inv.ID, inv.InvoiceNumber, tenantID, clientID, inv.ClientName, inv.ClientEmail,
		inv.TotalAmount.Amount, "XOF", inv.DueDate, string(financialDomain.InvoiceTypeRental),
		true, false, actorID,
	)

	ctx := context.Background()
	require.NoError(t, handler.Handle(ctx, evt))
	require.NoError(t, handler.Handle(ctx, evt), "re-delivery must not error")

	// Under Alt-B the charge is idempotent at the transaction level (the
	// source-keyed unique index dedups re-delivery), and the renter side is
	// balance-authoritative — so exactly one invoice-sourced transaction and a
	// single charge reflected in the balance.
	assert.Equal(t, int64(1), countInvoiceTransactions(t, tenantID, inv.ID),
		"re-delivery must not double-post the charge transaction")

	updated, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(100_000), updated.Balance.Amount, "balance must reflect exactly one charge")
}

// ---------------------------------------------------------------------------
// 3. Flag OFF — dormant, no postings
// ---------------------------------------------------------------------------

func TestInvoiceLedgerPosting_ChargeOnIssue_FlagOff_NoPosting(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, clientID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	// IF-9 — InvoiceLedgerPoster only posts for invoice-mode accounts;
	// seedRenterAccount defaults to "schedule" (safe-by-default), so tests
	// exercising this poster must opt the fixture into "invoice" explicitly.
	setBillingMode(t, tenantID, acct.GetID(), financialDomain.BillingModeInvoice)
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 75_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())

	poster, renterAcctRepo, ledgerRepo := buildInvoiceLedgerPoster(t, db, flagAlwaysOff)
	handler := financialEvents.NewInvoiceLedgerPostingHandler(poster, sharedPilotPool, &noopLogger{}, inbox.NewInboxStorePgx(sharedPilotPool))

	evt := sharedEvents.NewInvoiceCreatedEvent(
		inv.ID, inv.InvoiceNumber, tenantID, clientID, inv.ClientName, inv.ClientEmail,
		inv.TotalAmount.Amount, "XOF", inv.DueDate, string(financialDomain.InvoiceTypeRental),
		true, false, actorID,
	)

	ctx := context.Background()
	require.NoError(t, handler.Handle(ctx, evt))

	exists, err := ledgerRepo.ExistsBySource(ctx, "invoice", inv.ID, tenantID)
	require.NoError(t, err)
	assert.False(t, exists, "flag OFF must be fully dormant")

	updated, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), updated.Balance.Amount, "balance must be untouched when the flag is off")
}

// ---------------------------------------------------------------------------
// 4. Payment leg — partial then full settlement, via CorrelatePayment
// ---------------------------------------------------------------------------

func TestInvoiceLedgerPosting_PaymentLeg_PartialThenFull_ReconcilesToZero(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, clientID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	// IF-9 — InvoiceLedgerPoster only posts for invoice-mode accounts;
	// seedRenterAccount defaults to "schedule" (safe-by-default), so tests
	// exercising this poster must opt the fixture into "invoice" explicitly.
	setBillingMode(t, tenantID, acct.GetID(), financialDomain.BillingModeInvoice)
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 200_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())

	poster, renterAcctRepo, _ := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	handler := financialEvents.NewInvoiceLedgerPostingHandler(poster, sharedPilotPool, &noopLogger{}, inbox.NewInboxStorePgx(sharedPilotPool))
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	// Issue: post the charge leg first (Dr renter AR 200_000).
	evt := sharedEvents.NewInvoiceCreatedEvent(
		inv.ID, inv.InvoiceNumber, tenantID, clientID, inv.ClientName, inv.ClientEmail,
		inv.TotalAmount.Amount, "XOF", inv.DueDate, string(financialDomain.InvoiceTypeRental),
		true, false, actorID,
	)
	require.NoError(t, handler.Handle(ctx, evt))

	afterCharge, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	require.Equal(t, int64(200_000), afterCharge.Balance.Amount)

	correlation := buildPaymentCorrelationService(t, db)
	correlation.SetLedgerPosting(poster)

	// Partial settlement: 120_000 of 200_000.
	_, err = correlation.CorrelatePayment(ctx, financialSvc.CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(120_000, "XOF"), At: time.Now().UTC(),
		Method: "mobile_money", ReceiptRef: "R-partial",
	})
	require.NoError(t, err)

	afterPartial, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(80_000), afterPartial.Balance.Amount, "balance must equal the invoice remainder after a partial payment")

	reloadedAfterPartial, err := financialRepos.NewInvoiceRepository(sharedPilotPool).GetByID(ctx, inv.ID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.InvoiceStatusPartial, reloadedAfterPartial.Status)
	assert.Equal(t, int64(80_000), reloadedAfterPartial.OutstandingAmount.Amount)
	assert.Equal(t, afterPartial.Balance.Amount, reloadedAfterPartial.OutstandingAmount.Amount,
		"reconciliation: ledger balance must equal invoice outstanding after a partial payment")

	// Further payment: the remaining 80_000 — settles the invoice in full.
	_, err = correlation.CorrelatePayment(ctx, financialSvc.CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(80_000, "XOF"), At: time.Now().UTC(),
		Method: "mobile_money", ReceiptRef: "R-final",
	})
	require.NoError(t, err)

	afterFull, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), afterFull.Balance.Amount, "reconciliation: charge - payments == 0 once the invoice is fully settled")

	reloadedAfterFull, err := financialRepos.NewInvoiceRepository(sharedPilotPool).GetByID(ctx, inv.ID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.InvoiceStatusPaid, reloadedAfterFull.Status)
	assert.Equal(t, int64(0), reloadedAfterFull.OutstandingAmount.Amount)

	// Under Alt-B the renter payment leg is balance-authoritative (no standalone
	// renter ledger row); each allocation instead creates one payment-allocation
	// transaction. Two allocations (partial + final) → two payment transactions.
	var paymentTxnCount int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.transactions WHERE tenant_id = ? AND source_type = 'payment_allocation'`,
		tenantID,
	).Scan(&paymentTxnCount))
	assert.Equal(t, int64(2), paymentTxnCount, "one payment transaction per allocation (partial + final)")
}

// ---------------------------------------------------------------------------
// 5. Payment leg idempotency — reposting the same allocation never double-posts
// ---------------------------------------------------------------------------

func TestInvoiceLedgerPosting_PaymentLeg_Idempotent_SameAllocationTwice(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, clientID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	// IF-9 — InvoiceLedgerPoster only posts for invoice-mode accounts;
	// seedRenterAccount defaults to "schedule" (safe-by-default), so tests
	// exercising this poster must opt the fixture into "invoice" explicitly.
	setBillingMode(t, tenantID, acct.GetID(), financialDomain.BillingModeInvoice)
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 50_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())

	poster, renterAcctRepo, _ := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	require.NoError(t, poster.PostCharge(ctx, inv.ID, tenantID, actorID))

	alloc := financialDomain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF"), time.Now().UTC())

	require.NoError(t, poster.PostPaymentForAllocation(ctx, tenantID, actorID, inv, alloc))
	require.NoError(t, poster.PostPaymentForAllocation(ctx, tenantID, actorID, inv, alloc), "re-post of the same allocation id must not error")

	// Under Alt-B the renter payment leg is balance-authoritative (no standalone
	// renter ledger row); idempotency shows as exactly one payment-allocation
	// transaction and a single balance movement after the re-post.
	var count int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.transactions WHERE tenant_id = ? AND source_type = 'payment_allocation' AND source_id = ?`,
		tenantID, alloc.ID,
	).Scan(&count))
	assert.Equal(t, int64(1), count, "reposting the same allocation must not double-post the payment transaction")

	updated, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), updated.Balance.Amount, "charge (50_000) minus one payment (50_000) == 0")
}

// ---------------------------------------------------------------------------
// 6. Payment leg — flag OFF is dormant
// ---------------------------------------------------------------------------

func TestInvoiceLedgerPosting_PaymentLeg_FlagOff_NoPosting(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, clientID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	// IF-9 — InvoiceLedgerPoster only posts for invoice-mode accounts;
	// seedRenterAccount defaults to "schedule" (safe-by-default), so tests
	// exercising this poster must opt the fixture into "invoice" explicitly.
	setBillingMode(t, tenantID, acct.GetID(), financialDomain.BillingModeInvoice)
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 60_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())

	poster, renterAcctRepo, _ := buildInvoiceLedgerPoster(t, db, flagAlwaysOff)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	correlation := buildPaymentCorrelationService(t, db)
	correlation.SetLedgerPosting(poster)

	_, err := correlation.CorrelatePayment(ctx, financialSvc.CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(60_000, "XOF"), At: time.Now().UTC(),
	})
	require.NoError(t, err, "correlation itself (allocations/invoice settlement) proceeds regardless of the ledger flag")

	var count int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries WHERE tenant_id = ? AND source_type = 'payment_allocation'`,
		tenantID,
	).Scan(&count))
	assert.Equal(t, int64(0), count, "flag OFF must be fully dormant for the payment leg too")

	updated, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), updated.Balance.Amount, "no ledger movement when the flag is off")

	reloaded, err := financialRepos.NewInvoiceRepository(sharedPilotPool).GetByID(ctx, inv.ID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.InvoiceStatusPaid, reloaded.Status, "the invoice/allocation write path itself is unaffected by the ledger flag")
}
