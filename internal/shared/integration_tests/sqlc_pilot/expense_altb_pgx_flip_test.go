//go:build integration

// Expense Tier-C (Alt-B) write flip — pgx integration gate (Phase B — Bundle 5b-5b-i).
// This flips three LIVE production expense write paths off GORM onto the pilot pgx pool:
//
//   - AgencyAccountService.postExpenseAltB       (PostExpense; category vendor_payment)
//   - LedgerService.postExpenseAccrualAltB       (PostExpenseAccrual; category vendor_payment)
//   - LedgerService.postExpensePaymentAltB       (PostExpensePayment; category vendor_payment)
//
// Each now runs its unit-of-work on database.RunInTenantTx via CreateTransactionOnTx +
// ProjectInlineOnTx (+ the agency-account pgx writer ports for postExpenseAltB) +
// outbox.SaveEventOnTx — no GORM tx.
//
// Projector/caller balance case (verified per method):
//
//   - vendor_payment is NOT resolved by resolveAccountIDs (only rent_collection /
//     owner_period_payout are) → the projector inserts ledger legs with PLACEHOLDER
//     account ids and SKIPS every balance update.
//   - postExpenseAltB (agency) is therefore the SOLE balance authority for the agency
//     commission_revenue account: it row-locks (GetByIDForUpdateOnTx) and Subtracts.
//     No SECOND account is caller-written (the vendor leg is a projector placeholder
//     with no balance) — single-account, no double-write.
//   - postExpenseAccrualAltB / postExpensePaymentAltB write NO account balance directly;
//     the projector's placeholder legs are the only ledger effect.
//
// NOTE ON THE VOID: the void was NOT flipped in THIS bundle (5b-5b-i). It was
// flipped later in Bundle 5b-5b-iii — postExpenseVoidLegacy now runs on pgx and
// postExpenseVoidAltB is a thin delegate to it. See
// expense_void_altb_pgx_flip_test.go for that gate.
package sqlc_pilot

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	fdomain "maagi/internal/modules/financial/domain"
	financialEvents "maagi/internal/modules/financial/infrastructure/events"
	frepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/logger"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

func TestExpenseAltBPgxFlipIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	testDB, err := setupPilotDB(t, ctx)
	require.NoError(t, err, "failed to start test postgres container")
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB, err := testDB.DB.DB()
	require.NoError(t, err, "failed to get *sql.DB from gorm")

	// Fixtures post under freshly-minted tenant UUIDs (not present in
	// tenant.organizations). These tests assert balance authority + projection, not
	// referential integrity, so drop the tenant FK — same posture as the merged flip
	// gates.
	for _, stmt := range []string{
		`ALTER TABLE financial.agency_accounts DROP CONSTRAINT IF EXISTS agency_accounts_tenant_id_fkey`,
	} {
		_, err = adminDB.ExecContext(ctx, stmt)
		require.NoError(t, err, "drop FK for the flip fixtures")
	}

	// Superuser pool (execRole empty ⇒ SET LOCAL ROLE skipped) — RLS bypassed; FOR
	// UPDATE row locking (a separate mechanism) still serializes the concurrency test.
	prevRole := database.GetExecutionRole()
	database.SetExecutionRole("")
	defer database.SetExecutionRole(prevRole)

	pool, err := database.NewPilotPgxPool(ctx, testDB.DSN)
	require.NoError(t, err, "open pilot pgx pool")
	defer pool.Close()

	log := logger.NewTestDomainLogger()
	createdBy := sharedDomain.MustParseID(actor)
	outboxStore := outbox.NewOutboxStorePgx(pool)

	// --- shared pgx repos + projector (flag-ON services under test) ---
	ledgerRepo := frepos.NewLedgerRepository(pool)
	ownerRepo := frepos.NewOwnerAccountRepository(pool)
	renterRepo := frepos.NewRenterAccountRepository(pool)
	agencyRepo := frepos.NewAgencyAccountRepository(pool)
	vendorRepo := frepos.NewVendorAccountRepository(pool)
	commissionRepo := frepos.NewCommissionRepository(pool)
	paymentRepo := frepos.NewPaymentRepository(pool)
	txnRepo := frepos.NewTransactionRepository(pool)

	txnSvc := financialServices.NewTransactionService(
		txnRepo, commissionRepo, paymentRepo, nil, log,
		financialServices.TransactionConfig{MaxCommissionRate: 100},
		outboxStore,
	).WithTransactionPgxWriter(txnRepo.(*frepos.TransactionRepository)).WithTxManager(database.NewPgxTxManager(pool))

	proj := financialEvents.NewLedgerProjector(nil, nil, log)
	// Identity-only resolution repos (GORM reads); return false for vendor_payment →
	// placeholder-id legs, no projector balance write.
	proj.WithAccountRepositories(
		frepos.NewOwnerAccountRepository(pool),
		frepos.NewRenterAccountRepository(pool),
		frepos.NewAgencyAccountRepository(pool),
	)
	proj.WithPgxTxWriters(
		ledgerRepo.(*frepos.LedgerRepository),
		ownerRepo.(*frepos.OwnerAccountRepository),
		renterRepo.(*frepos.RenterAccountRepository),
		agencyRepo.(*frepos.AgencyAccountRepository),
		frepos.NewVendorAccountRepository(pool).(*frepos.VendorAccountRepository),
	)

	// --- flag-ON (pgx) agency service under test ---
	agencySvc := financialServices.NewAgencyAccountService(agencyRepo, ledgerRepo, nil, log, outboxStore)
	agencySvc.WithAgencyAccountPgxWriter(agencyRepo.(*frepos.AgencyAccountRepository)).WithTxManager(database.NewPgxTxManager(pool))
	agencySvc.WithAltBPipeline(txnSvc, proj)

	// The pre-flip legacy GORM PostExpense body has been deleted (Phase B — the
	// pgx Alt-B path is now permanent), so the former pgx-vs-legacy parity
	// comparison is gone; the test asserts the pgx path's absolute outcome.

	// --- flag-ON (pgx) ledger service under test (accrual + payment flipped) ---
	ledgerSvc := financialServices.NewLedgerService(
		ledgerRepo, renterRepo, ownerRepo, agencyRepo, vendorRepo, nil, log, outboxStore,
	)
	ledgerSvc.WithAltBPipeline(txnSvc, proj)
	ledgerSvc.WithTxManager(database.NewPgxTxManager(pool))

	money := func(v int64) sharedDomain.Money { return sharedDomain.NewMoneyFromMinorUnits(v, "XOF") }
	now := time.Date(2026, 9, 1, 8, 0, 0, 0, time.UTC)

	// ── AGENCY PostExpense parity ────────────────────────────────────────────
	// GetAgencyAccountByKind (behind GetOrCreateOnTx) carries no tenant predicate —
	// RLS scopes it in production, but this suite's superuser pool bypasses RLS — so
	// the commission_revenue rows are cleared between the two runs to keep a single row
	// in play at a time (same posture as the merged PostIncome parity gate).
	t.Run("Parity_PostExpense_Agency", func(t *testing.T) {
		tPgx := sharedDomain.NewID()
		req := financialServices.PostExpenseRequest{
			Amount: money(50000), Category: "vendor_payment",
			Description: "office supplies", OccurredAt: now,
		}

		clearCommissionRevenueRows(t, adminDB, ctx)
		_, err := agencySvc.PostExpense(ctx, req, tPgx, createdBy)
		require.NoError(t, err, "pgx PostExpense")
		pgxBal := agencyCommissionBalanceMinor(t, adminDB, tPgx.String())

		// Expense subtracts from a create-on-first-expense 0 base: 0 - 50000 = -50000.
		require.Equal(t, int64(-50000), pgxBal)
	})

	// ── DISCRIMINATOR: a nil GORM db proves the flip is genuinely on pgx ──────
	// AgencyAccountService is now fully driver-free (no s.db at all), so proving
	// the flip means proving the collaborating transaction leg posts through the
	// ctx-only CreateTransactionCtx (pgx) and never regresses to the GORM
	// CreateTransactionInTx path. We build the collaborating TransactionService
	// with a NIL GORM db: postExpenseAltB runs its unit-of-work on the pgx
	// TxManager and posts its transaction via CreateTransactionCtx, so a nil db
	// must not matter. If the transaction leg regressed to GORM, this would fail.
	// (The projector keeps a real db — its resolveAccountIDs identity reads still
	// bridge through GORM, out of scope here.) Guards against a silently-lost flip
	// — parity assertions alone cannot distinguish GORM from pgx.
	t.Run("Discriminator_NilGormDb_ProvesPgxPath", func(t *testing.T) {
		nilDBTxnSvc := financialServices.NewTransactionService(
			txnRepo, commissionRepo, paymentRepo, nil, log,
			financialServices.TransactionConfig{MaxCommissionRate: 100},
			outboxStore,
		).WithTransactionPgxWriter(txnRepo.(*frepos.TransactionRepository)).WithTxManager(database.NewPgxTxManager(pool))

		nilDBAgencySvc := financialServices.NewAgencyAccountService(agencyRepo, ledgerRepo, nil, log, outboxStore)
		nilDBAgencySvc.WithAgencyAccountPgxWriter(agencyRepo.(*frepos.AgencyAccountRepository)).WithTxManager(database.NewPgxTxManager(pool))
		nilDBAgencySvc.WithAltBPipeline(nilDBTxnSvc, proj)

		clearCommissionRevenueRows(t, adminDB, ctx)
		tenantID := sharedDomain.NewID()
		_, err := nilDBAgencySvc.PostExpense(ctx, financialServices.PostExpenseRequest{
			Amount: money(12345), Category: "vendor_payment", Description: "nil-db discriminator", OccurredAt: now,
		}, tenantID, createdBy)
		require.NoError(t, err, "PostExpense must succeed with a nil GORM db — proves postExpenseAltB runs on pgx, not RunInTransaction(s.db)")
		require.Equal(t, int64(-12345), agencyCommissionBalanceMinor(t, adminDB, tenantID.String()))
	})

	// ── AGENCY PostExpense concurrency — two expenses to the same account serialize ──
	t.Run("Concurrency_PostExpense_Agency_NoLostUpdate", func(t *testing.T) {
		tenantID := sharedDomain.NewID()
		clearCommissionRevenueRows(t, adminDB, ctx)

		// Warm-up creates the commission_revenue row so the concurrent pair isolates the
		// GetByIDForUpdateOnTx lock (not the create-on-first race, covered elsewhere).
		_, err := agencySvc.PostExpense(ctx, financialServices.PostExpenseRequest{
			Amount: money(100000), Category: "vendor_payment", Description: "warmup", OccurredAt: now,
		}, tenantID, createdBy)
		require.NoError(t, err, "warmup PostExpense")

		errCh := make(chan error, 2)
		var wg sync.WaitGroup
		wg.Add(2)
		for i := 0; i < 2; i++ {
			go func() {
				defer wg.Done()
				_, e := agencySvc.PostExpense(ctx, financialServices.PostExpenseRequest{
					Amount: money(100000), Category: "vendor_payment",
					Description: "concurrent expense", OccurredAt: now,
				}, tenantID, createdBy)
				errCh <- e
			}()
		}
		wg.Wait()
		close(errCh)
		for e := range errCh {
			require.NoError(t, e, "concurrent PostExpense must not deadlock or error")
		}

		// warmup (-100000) + two concurrent (-100000 each) = -300000.
		require.Equal(t, int64(-300000), agencyCommissionBalanceMinor(t, adminDB, tenantID.String()),
			"lost update: the GetByIDForUpdateOnTx row lock did not serialize the two concurrent agency-balance writes")
	})

	// ── AGENCY PostExpense idempotency (documented behaviour) — unguarded source ──
	// postExpenseAltB sets NO idempotency key, and source_type "agency_expense" is
	// OUTSIDE uq_transactions_tenant_source_idempotent (which guards only invoice /
	// payment_allocation), so a re-post is a second legitimate movement — the flip
	// preserves this exactly (same as the merged PostIncome/PostCredit gates).
	t.Run("Idempotency_PostExpense_Agency_UnguardedSource_MovesTwice", func(t *testing.T) {
		tenantID := sharedDomain.NewID()
		clearCommissionRevenueRows(t, adminDB, ctx)
		sourceID := sharedDomain.NewID()

		req := financialServices.PostExpenseRequest{
			Amount: money(100000), Category: "vendor_payment", Description: "repeatable expense",
			OccurredAt: now, SourceType: "agency_expense", SourceID: &sourceID,
		}

		_, err := agencySvc.PostExpense(ctx, req, tenantID, createdBy)
		require.NoError(t, err, "first PostExpense")
		_, err = agencySvc.PostExpense(ctx, req, tenantID, createdBy)
		require.NoError(t, err, "second PostExpense with same source must succeed (not source-deduped)")

		require.Equal(t, int64(-200000), agencyCommissionBalanceMinor(t, adminDB, tenantID.String()),
			"agency_expense source is outside the transactions idempotency index — the balance moves once per call")
		require.Equal(t, 2, txnCountForTenant(t, adminDB, tenantID.String()),
			"two distinct transaction rows — no source-dedup for agency_expense")
	})

	// ── LEDGER PostExpenseAccrual — projects legs, writes no account balance ──
	// agency-bearer + no-vendor ⇒ inferExpenseAccrualLegs yields a single agency-debit
	// leg with a PLACEHOLDER account id; resolveAccountIDs returns false for
	// vendor_payment so no balance is written. Proves the pgx flip creates the
	// transaction + projects the leg without mutating any account.
	t.Run("PostExpenseAccrual_Pgx_ProjectsWithoutBalanceWrite", func(t *testing.T) {
		tenantID := sharedDomain.NewID()
		clearCommissionRevenueRows(t, adminDB, ctx)
		expenseID := sharedDomain.NewID()

		req := financialServices.PostExpenseAccrualRequest{
			ExpenseID:   expenseID,
			BearerType:  fdomain.ExpenseBearerAgency,
			Amount:      money(75000),
			Category:    "vendor_payment",
			Description: "expense accrual",
			OccurredAt:  now,
		}
		result, err := ledgerSvc.PostExpenseAccrual(ctx, req, tenantID, createdBy)
		require.NoError(t, err, "pgx PostExpenseAccrual")
		require.NotNil(t, result)

		require.Equal(t, 1, txnCountForTenant(t, adminDB, tenantID.String()),
			"accrual creates exactly one transaction row")
		require.GreaterOrEqual(t, ledgerEntryCountForTx(t, adminDB, result.TransactionID.String()), 1,
			"accrual projects at least the agency-debit leg")
		// vendor_payment is unresolved ⇒ the projector touched no account at all (it
		// neither created nor mutated an agency account row).
		require.Equal(t, 0, agencyAccountCountForTenant(t, adminDB, tenantID.String()),
			"accrual must not create/mutate any agency account (projector skips vendor_payment)")
	})

	// ── LEDGER PostExpensePayment (with vendor) — projects legs, no balance write ──
	// vendor present ⇒ Alt-B path; SourceType "expense_payment" ⇒ [vendor debit, agency
	// credit] placeholder legs, no balance mutation. Re-posting the same expense is an
	// idempotent no-op: the expense-level IdempotencyKey returns the existing
	// transaction and PostEntriesOnTx dedupes the (transaction_id, leg_index) legs.
	t.Run("PostExpensePayment_Pgx_WithVendor_IdempotentReplay", func(t *testing.T) {
		tenantID := sharedDomain.NewID()
		clearCommissionRevenueRows(t, adminDB, ctx)
		vendorID := sharedDomain.NewID()
		expenseID := sharedDomain.NewID()

		req := financialServices.PostExpensePaymentRequest{
			ExpenseID:            expenseID,
			AccrualTransactionID: sharedDomain.NewID(),
			VendorID:             &vendorID,
			Amount:               money(50000),
			Description:          "pay vendor",
			OccurredAt:           now,
		}
		result, err := ledgerSvc.PostExpensePayment(ctx, req, tenantID, createdBy)
		require.NoError(t, err, "pgx PostExpensePayment")
		require.NotNil(t, result)

		legs := ledgerEntryCountForTx(t, adminDB, result.TransactionID.String())
		require.Equal(t, 2, legs, "expense_payment with vendor projects [vendor debit, agency credit]")
		require.Equal(t, 1, txnCountForTenant(t, adminDB, tenantID.String()))

		// Idempotent replay: same expense-level key ⇒ existing transaction reused, legs deduped.
		result2, err := ledgerSvc.PostExpensePayment(ctx, req, tenantID, createdBy)
		require.NoError(t, err, "replay PostExpensePayment must be absorbed, not error")
		require.NotNil(t, result2)
		require.Equal(t, result.TransactionID, result2.TransactionID,
			"replay returns the existing transaction (expense-level idempotency key)")
		require.Equal(t, 1, txnCountForTenant(t, adminDB, tenantID.String()),
			"replay must not create a second transaction row")
		require.Equal(t, 2, ledgerEntryCountForTx(t, adminDB, result.TransactionID.String()),
			"replay must not duplicate ledger legs (transaction_id, leg_index dedup)")
		// Still no account touched.
		require.Equal(t, 0, agencyAccountCountForTenant(t, adminDB, tenantID.String()),
			"payment must not create/mutate any agency account")
	})
}

// ledgerEntryCountForTx counts financial.ledger_entries legs for a transaction.
func ledgerEntryCountForTx(t *testing.T, db *sql.DB, transactionID string) int {
	t.Helper()
	var n int
	require.NoError(t, db.QueryRow(
		`SELECT count(*) FROM financial.ledger_entries WHERE transaction_id = $1`, transactionID).Scan(&n))
	return n
}

// agencyAccountCountForTenant counts financial.agency_accounts rows for a tenant —
// used to prove the vendor_payment projector path touches no agency account.
func agencyAccountCountForTenant(t *testing.T, db *sql.DB, tenantID string) int {
	t.Helper()
	var n int
	require.NoError(t, db.QueryRow(
		`SELECT count(*) FROM financial.agency_accounts WHERE tenant_id = $1`, tenantID).Scan(&n))
	return n
}
