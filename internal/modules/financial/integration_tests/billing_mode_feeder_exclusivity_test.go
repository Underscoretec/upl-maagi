//go:build integration

package integration_tests

// IF-9 — per-lease ledger-feeder exclusivity (docs/BACKLOG.md §A IF-9;
// docs/proposals/agency/financial/invoice/05-invoice-first-target-model.md §9).
//
// Guarantees EXACTLY ONE ledger feeder posts per lease so legacy
// (schedule-fed) and go-forward (invoice-fed) leases coexist without
// double-counting financial.renter_accounts:
//
//   - BillingModeSchedule (the default): PaymentReceivedEventHandler (the
//     schedule-driven 4-leg projection) feeds the account; InvoiceLedgerPoster
//     must no-op EVEN WHEN an invoice + allocation exist for the same lease.
//   - BillingModeInvoice: InvoiceLedgerPoster (charge on issue + payment on
//     allocation) feeds the account; PaymentReceivedEventHandler must no-op.
//
// Both tests assert "fed exactly once" directly off financial.renter_accounts
// — the thing that would silently double-count in production if either gate
// regressed.
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run TestBillingModeFeederExclusivity -v

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialEvents "maagi/internal/modules/financial/infrastructure/events"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// setBillingMode updates financial.renter_accounts.billing_mode directly —
// the seed helpers (seedRenterAccount) always default to "schedule" via
// domain.NewRenterAccount, so tests that need "invoice" flip it explicitly
// after seeding, mirroring how RenterAccountService.CreateRenterAccount
// copies it from the lease at creation time (renter_account_service.go
// resolveLeaseBillingMode).
func setBillingMode(t *testing.T, tenantID, accountID sharedDomain.ID, mode financialDomain.BillingMode) {
	t.Helper()
	db := openTransactionTestDB(t)
	require.NoError(t, dbExec(db,
		`UPDATE financial.renter_accounts SET billing_mode = ? WHERE id = ? AND tenant_id = ?`,
		string(mode), accountID, tenantID,
	).Error)
}

// buildPaymentReceivedHandler wires a real PaymentReceivedEventHandler backed
// by the shared migrated testcontainer — the schedule-driven feeder (gate #3,
// payment_received_event_handler.go). Wires the Alt-B pipeline (TransactionService
// + LedgerProjector) with EventDrivenLedgerForRentCollectionRuntime enabled,
// matching the real default in configs/features/feature_flags.json
// ("event_driven_ledger_for_rent_collection_runtime": true) — the legacy,
// non-Alt-B branch of PostRentPaymentDoubleEntry only posts a single payment
// leg (no charge leg) and is not what production actually runs.
func buildPaymentReceivedHandler(t *testing.T) *financialEvents.PaymentReceivedEventHandler {
	t.Helper()
	db := openTransactionTestDB(t)
	// Phase B (Bundle 5b-5c-ii): postRentPaymentDoubleEntryAltB now runs its
	// unit-of-work on the pgx pilot pool (database.RunInTenantTx over
	// sharedPilotPool) — CreateTransactionOnTx + ProjectInlineOnTx + the
	// renter/owner-account pgx writers + outbox.SaveEventOnTx. So the repos are
	// built against sharedPilotPool, the projector gets its pgx tx-writers (so
	// ProjectInlineOnTx can lock + write the 3 rent-collection balances), and the
	// LedgerService gets WithPilotPool + WithRenterAccountPgxWriter +
	// WithOwnerAccountPgxWriter. Without this the flipped path hits
	// "RunInTenantTx: nil pool".
	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	vendorAcctRepo := financialRepos.NewVendorAccountRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)
	inboxStore := inbox.NewInboxStorePgx(sharedPilotPool)

	ledgerSvc := financialSvc.NewLedgerService(
		ledgerRepo, renterAcctRepo, ownerAcctRepo, agencyAcctRepo, vendorAcctRepo,
		&noopEventBus{}, &noopLogger{}, outboxStore,
	)
	txSvc := buildTransactionService(t, db)
	projector := financialEvents.NewLedgerProjector(ledgerRepo, inboxStore, &noopLogger{})
	// Mirrors cmd/api/bootstrap/modules/financial.go's real wiring — without
	// this, the projector can't resolve rent_collection entries to real
	// account IDs and skips balance updates entirely (see resolveAccountIDs).
	projector.WithAccountRepositories(
		financialRepos.NewOwnerAccountRepository(sharedPilotPool),
		financialRepos.NewRenterAccountRepository(sharedPilotPool),
		financialRepos.NewAgencyAccountRepository(sharedPilotPool),
	)
	// pgx tx-writers so ProjectInlineOnTx locks (FOR UPDATE, sorted) and writes
	// the renter/owner/agency balances on the caller's tx.
	projector.WithPgxTxWriters(
		ledgerRepo.(*financialRepos.LedgerRepository),
		ownerAcctRepo.(*financialRepos.OwnerAccountRepository),
		renterAcctRepo.(*financialRepos.RenterAccountRepository),
		agencyAcctRepo.(*financialRepos.AgencyAccountRepository),
		financialRepos.NewVendorAccountRepository(sharedPilotPool).(*financialRepos.VendorAccountRepository),
	)
	ledgerSvc.WithAltBPipeline(txSvc, projector)
	ledgerSvc.WithTxManager(database.NewPgxTxManager(sharedPilotPool)).
		WithRenterAccountPgxWriter(renterAcctRepo.(financialSvc.RenterAccountPgxWriter)).
		WithOwnerAccountPgxWriter(ownerAcctRepo.(financialSvc.OwnerAccountPgxWriter)).
		WithLedgerPgxWriter(ledgerRepo.(financialSvc.LedgerPgxWriter)).
		WithAgencyAccountPgxWriter(agencyAcctRepo.(financialSvc.AgencyAccountPgxWriter))

	renterAcctSvc := financialSvc.NewRenterAccountService(renterAcctRepo, ledgerRepo, &noopEventBus{}, &noopLogger{}, outboxStore)
	renterAcctSvc.
		WithRenterAccountPgxWriter(renterAcctRepo.(*financialRepos.RenterAccountRepository)).
		WithTxManager(database.NewPgxTxManager(sharedPilotPool)).
		WithLeaseBillingModeReader(financialRepos.NewLeaseBillingModeReader(sharedPilotPool)).
		WithRenterLanguageReader(financialRepos.NewRenterLanguageReader(sharedPilotPool))
	ownerAcctSvc := financialSvc.NewOwnerAccountService(ownerAcctRepo, ledgerRepo, &noopEventBus{}, &noopLogger{}, outboxStore)

	return financialEvents.NewPaymentReceivedEventHandler(ledgerSvc, renterAcctSvc, ownerAcctSvc, &noopLogger{}, inboxStore, sharedPilotPool)
}

// ---------------------------------------------------------------------------
// 1. Schedule-mode lease (default): the schedule feeder posts, the invoice
//    feeder no-ops even though an invoice + allocation exist for the SAME
//    lease — renter_accounts is fed exactly once.
// ---------------------------------------------------------------------------

// renterLegCount returns the number of financial.ledger_entries rows posted
// against a renter account — the direct measure of "how many times did a
// feeder post" that the no-double-count assertions below key off.
func renterLegCount(t *testing.T, tenantID, accountID sharedDomain.ID) int64 {
	t.Helper()
	db := openTransactionTestDB(t)
	var count int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries WHERE tenant_id = ? AND account_id = ? AND account_type = 'renter'`,
		tenantID, accountID,
	).Scan(&count))
	return count
}

func TestBillingModeFeederExclusivity_ScheduleMode_InvoiceFeederNoOpsAndFeedsOnce(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	seedOwnerAccountWithCommission(t, db, tenantID, ownerID, actorID, 10.0, "XOF")
	// The schedule feeder's ledger projector resolves accounts via
	// agencyAccountRepo.GetByTenantID (NOT GetOrCreate — unlike the
	// invoice-first path's applyRentCollectionSplit), so an agency account
	// must already exist or account-ID resolution fails and every entry is
	// written with a placeholder account ID (see LedgerProjector.
	// resolveRentCollectionAccounts / insertEntries).
	_, err := financialRepos.NewAgencyAccountRepository(sharedPilotPool).GetOrCreate(context.Background(), tenantID, actorID, "XOF")
	require.NoError(t, err)
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.agency_accounts WHERE tenant_id = ?", tenantID) })

	// Default billing_mode is "schedule" (domain.NewRenterAccount default) —
	// this test deliberately never calls setBillingMode, proving the
	// safe-by-default path.
	acct := seedRenterAccount(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	require.Equal(t, financialDomain.BillingModeSchedule, acct.BillingMode)

	// CONTROL: a second schedule-mode account, same tenant/owner, on its own
	// lease, fed ONLY by the schedule feeder (no invoice feeder attempt at
	// all). Its resulting balance/leg-count is the ground truth for "exactly
	// one feeder's contribution" — the TEST account below is compared against
	// it instead of a hand-computed number, so the assertion doesn't depend
	// on knowing PostRentPaymentDoubleEntry's internal balance arithmetic,
	// only on it being IDENTICAL with or without the invoice feeder in the mix.
	controlLeaseID := sharedDomain.NewID()
	controlAcct := seedRenterAccount(t, tenantID, renterID, controlLeaseID, propertyID, ownerID, actorID, 0, "XOF")

	ctx := context.Background()
	handler := buildPaymentReceivedHandler(t)
	postRentPayment := func(leaseID, accountLeaseID sharedDomain.ID) {
		event := rentalDomain.PaymentReceivedEvent{
			PaymentID:     sharedDomain.NewID(),
			LeaseID:       leaseID,
			TenantID:      tenantID,
			ProcessedBy:   actorID,
			AmountPaid:    sharedDomain.NewMoneyFromMinorUnits(150_000, "XOF"),
			AmountDue:     sharedDomain.NewMoneyFromMinorUnits(150_000, "XOF"),
			PaymentMethod: "cash",
			PaidAt:        time.Now().UTC(),
		}
		require.NoError(t, handler.Handle(ctx, event))
	}

	postRentPayment(controlLeaseID, controlLeaseID)
	controlBalance, err := financialRepos.NewRenterAccountRepository(sharedPilotPool).GetByID(ctx, controlAcct.GetID(), tenantID)
	require.NoError(t, err)
	controlLegCount := renterLegCount(t, tenantID, controlAcct.GetID())
	require.NotZero(t, controlLegCount, "sanity: the schedule feeder must post at least one leg in the control run")

	// TEST: an invoice + fully-settled allocation exist for the SAME lease
	// (e.g. the import's best-effort inline invoice bridge,
	// maybeSettleInlineInvoice, running alongside the legacy schedule import)
	// — this must NOT feed the ledger, because the account is schedule-mode.
	inv := seedIssuedInvoice(t, db, tenantID, renterID, leaseID, propertyID, actorID, 150_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())
	cleanupOwnerAgencyLedgerFixtures(t, db, tenantID)

	poster, renterAcctRepo, ledgerRepo := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)

	require.NoError(t, poster.PostCharge(ctx, inv.ID, tenantID, actorID),
		"PostCharge must return nil (clean no-op), not error, for a schedule-mode account")

	correlation := buildPaymentCorrelationService(t, db)
	correlation.SetLedgerPosting(poster)
	_, err = correlation.CorrelatePayment(ctx, financialSvc.CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: renterID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(150_000, "XOF"), At: time.Now().UTC(),
		Method: "mobile_money", ReceiptRef: "R-schedule-mode-invoice-noop", InvoiceID: &inv.ID,
	})
	require.NoError(t, err, "correlation itself (allocations/invoice settlement) is unaffected by billing_mode")

	// No ledger entries whatsoever came from the invoice feeder for this account.
	chargeExists, err := ledgerRepo.ExistsBySource(ctx, "invoice", inv.ID, tenantID)
	require.NoError(t, err)
	assert.False(t, chargeExists, "invoice feeder must not post a charge leg for a schedule-mode account")

	afterInvoiceAttempt, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), afterInvoiceAttempt.Balance.Amount, "balance must be untouched by the invoice feeder on a schedule-mode account")
	assert.Zero(t, renterLegCount(t, tenantID, acct.GetID()), "no renter ledger legs must exist yet — the invoice feeder attempt was a clean no-op")

	// Now the REAL schedule feeder posts a rent payment for this lease via
	// PaymentReceivedEventHandler — this is the one-and-only feeder for this
	// account.
	postRentPayment(leaseID, leaseID)

	afterSchedulePost, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)

	// No-double-count: the invoice feeder's earlier (no-op) attempts left
	// EXACTLY ZERO trace — the TEST account, after both feeders had a chance
	// to post, is byte-identical to the CONTROL account that only the
	// schedule feeder ever touched.
	assert.Equal(t, controlBalance.Balance.Amount, afterSchedulePost.Balance.Amount,
		"balance must match the control (schedule-feeder-only) run exactly — any drift would mean the invoice feeder also posted")
	assert.Equal(t, controlLegCount, renterLegCount(t, tenantID, acct.GetID()),
		"renter ledger leg count must match the control (schedule-feeder-only) run exactly — extra legs would mean double-posting")
}

// ---------------------------------------------------------------------------
// 2. Invoice-mode lease: the invoice feeder posts (charge + payment), the
//    schedule feeder (PaymentReceivedEventHandler) no-ops — renter_accounts
//    is fed exactly once via the invoice path.
// ---------------------------------------------------------------------------

func TestBillingModeFeederExclusivity_InvoiceMode_ScheduleFeederNoOpsAndFeedsOnce(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	ownerAcc := seedOwnerAccountWithCommission(t, db, tenantID, ownerID, actorID, 10.0, "XOF")

	acct := seedRenterAccount(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	setBillingMode(t, tenantID, acct.GetID(), financialDomain.BillingModeInvoice)

	inv := seedIssuedInvoice(t, db, tenantID, renterID, leaseID, propertyID, actorID, 150_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())
	cleanupOwnerAgencyLedgerFixtures(t, db, tenantID)

	poster, renterAcctRepo, _ := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	ctx := context.Background()

	// The invoice feeder is the SOLE feeder here: charge on issue.
	require.NoError(t, poster.PostCharge(ctx, inv.ID, tenantID, actorID))

	afterCharge, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	require.Equal(t, int64(150_000), afterCharge.Balance.Amount, "invoice feeder must post the charge leg for an invoice-mode account")

	// The schedule feeder (PaymentReceivedEventHandler) must no-op for this
	// lease — even though a "rental.payment.received" event fires for it
	// (e.g. a stray operational payment path still wired for this tenant).
	handler := buildPaymentReceivedHandler(t)
	event := rentalDomain.PaymentReceivedEvent{
		PaymentID:     sharedDomain.NewID(),
		LeaseID:       leaseID,
		TenantID:      tenantID,
		ProcessedBy:   actorID,
		AmountPaid:    sharedDomain.NewMoneyFromMinorUnits(150_000, "XOF"),
		AmountDue:     sharedDomain.NewMoneyFromMinorUnits(150_000, "XOF"),
		PaymentMethod: "cash",
		PaidAt:        time.Now().UTC(),
	}
	require.NoError(t, handler.Handle(ctx, event), "the schedule feeder must return nil (clean no-op), not error, for an invoice-mode account")

	afterScheduleAttempt, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(150_000), afterScheduleAttempt.Balance.Amount,
		"balance must be UNCHANGED by the schedule feeder's no-op — still exactly the invoice charge")

	var scheduleEntryCount int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries le
		 JOIN financial.transactions tx ON le.transaction_id = tx.id
		 WHERE tx.tenant_id = ? AND tx.source_type = 'rent_payment'`,
		tenantID,
	).Scan(&scheduleEntryCount))
	assert.Equal(t, int64(0), scheduleEntryCount, "the schedule feeder must not have posted any ledger entries for this invoice-mode lease")

	// Now settle via the invoice feeder (the one true feeder) and confirm the
	// account is fed exactly once, end to end.
	correlation := buildPaymentCorrelationService(t, db)
	correlation.SetLedgerPosting(poster)
	_, err = correlation.CorrelatePayment(ctx, financialSvc.CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: renterID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(150_000, "XOF"), At: time.Now().UTC(),
		Method: "mobile_money", ReceiptRef: "R-invoice-mode-full", InvoiceID: &inv.ID,
	})
	require.NoError(t, err)

	afterPayment, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	// No-double-count: fed exactly once via the invoice path — charge and
	// payment cancel out to zero, with no interference from the schedule side.
	assert.Equal(t, int64(0), afterPayment.Balance.Amount, "renter AR balance must return to zero once the invoice is fully paid via the SOLE (invoice) feeder")

	// Under Alt-B with the renter-AR audit trail (#1168), the invoice path writes
	// exactly two renter ledger legs — a charge (on issue) and a payment (on
	// settlement) — which net to zero (proven by the zero balance asserted above).
	// The schedule feeder writes none (proven by scheduleEntryCount == 0 above).
	// So "fed exactly once via the invoice path" means precisely those two
	// invoice-path audit legs and nothing from the schedule feeder.
	var invoiceEntryCount int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries WHERE tenant_id = ? AND account_id = ? AND account_type = 'renter'`,
		tenantID, acct.GetID(),
	).Scan(&invoiceEntryCount))
	assert.Equal(t, int64(2), invoiceEntryCount, "invoice path writes exactly two renter audit legs (charge + payment, netting to zero); the schedule feeder writes none")

	updatedOwner, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByID(ctx, ownerAcc.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(135_000), updatedOwner.Balance.Amount, "owner credited via the invoice feeder's cash-basis leg (150_000 - 10%% commission)")
}
