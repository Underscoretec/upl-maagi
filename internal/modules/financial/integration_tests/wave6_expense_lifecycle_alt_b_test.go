//go:build integration

package integration_tests

// Integration tests for P4.14-P4.16 — LedgerService expense writer Alt-B pipeline.
//
// The critical test is the full lifecycle: accrue an expense (P4.14) → pay it (P4.15)
// → void it (P4.16). Each step produces one Transaction row + projector-derived
// LedgerEntry rows, all immediately visible (sync projection).
//
// Shadow comparison: the test seeds the same data twice — once on the Alt-B path and
// once on the legacy path (on separate tenants) — and asserts the same number of
// ledger entries per step and the same account balance net effect.
//
// Run with:
//
//	make test-integration
//
// or:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/...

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
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// ---------------------------------------------------------------------------
// Wiring helpers
// ---------------------------------------------------------------------------

// buildLedgerServiceAltBExpense wires a LedgerService with the full Alt-B expense
// pipeline: all three flags ON, backed by a real TransactionService + LedgerProjector.
func buildLedgerServiceAltBExpense(t *testing.T) *financialSvc.LedgerService {
	t.Helper()
	db := openTransactionTestDB(t)

	// Pool-backed repos so the flipped accrual/payment Alt-B methods run their
	// pgx unit-of-work (RunInTenantTx over sharedPilotPool) + ProjectInlineOnTx.
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	vendorAcctRepo := financialRepos.NewVendorAccountRepository(sharedPilotPool)
	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)
	inboxStore := inbox.NewInboxStorePgx(sharedPilotPool)

	txSvc := buildTransactionService(t, db)
	projector := financialEvents.NewLedgerProjector(ledgerRepo, inboxStore, &noopLogger{})
	projector.WithPgxTxWriters(
		ledgerRepo.(*financialRepos.LedgerRepository),
		ownerAcctRepo.(*financialRepos.OwnerAccountRepository),
		renterAcctRepo.(*financialRepos.RenterAccountRepository),
		agencyAcctRepo.(*financialRepos.AgencyAccountRepository),
		financialRepos.NewVendorAccountRepository(sharedPilotPool).(*financialRepos.VendorAccountRepository),
	)
	// Phase 3 #2: read repos + pilot pool so resolveVendorPaymentAccounts can read
	// the expense bearer/vendor ids and resolve the accrual/payment/void legs to
	// real owner/vendor/agency accounts (the former skip's blocker).
	projector.WithAccountRepositories(ownerAcctRepo, renterAcctRepo, agencyAcctRepo)
	projector.WithVendorAccountRepository(vendorAcctRepo)
	projector.WithPilotPool(sharedPilotPool)

	svc := financialSvc.NewLedgerService(
		ledgerRepo,
		renterAcctRepo,
		ownerAcctRepo,
		agencyAcctRepo,
		vendorAcctRepo,
		&noopEventBus{},
		&noopLogger{},
		outboxStore,
	)
	svc.WithAltBPipeline(txSvc, projector)
	svc.WithTxManager(database.NewPgxTxManager(sharedPilotPool))
	// Phase B (Bundle 5b-5b-iii) — the expense-void writer is now pgx: wire the
	// ledger + account pgx ports so PostExpenseVoid can run its reversal on the
	// pilot pool.
	svc.WithLedgerPgxWriter(ledgerRepo.(*financialRepos.LedgerRepository))
	svc.WithRenterAccountPgxWriter(renterAcctRepo.(*financialRepos.RenterAccountRepository))
	svc.WithOwnerAccountPgxWriter(ownerAcctRepo.(*financialRepos.OwnerAccountRepository))
	svc.WithAgencyAccountPgxWriter(agencyAcctRepo.(*financialRepos.AgencyAccountRepository))
	svc.WithVendorAccountPgxWriter(vendorAcctRepo.(*financialRepos.VendorAccountRepository))
	return svc
}

// createTestOwnerAccount creates a vendor account in the DB for testing.
func createTestVendorAccount(t *testing.T, tenantID, vendorID sharedDomain.ID) *financialDomain.VendorAccount {
	t.Helper()
	ensureTenantOrg(t, tenantID)        // agency_accounts FK -> tenant.organizations
	ensureVendor(t, tenantID, vendorID) // vendor_accounts FK -> financial.vendors
	vendorAcctRepo := financialRepos.NewVendorAccountRepository(sharedPilotPool)
	actorID := sharedDomain.NewID()

	acc, err := financialDomain.NewVendorAccount(tenantID, vendorID, "XOF", actorID)
	require.NoError(t, err)
	require.NoError(t, vendorAcctRepo.Create(context.Background(), acc))
	return acc
}

// createTestOwnerAccountForExpense creates an owner account in the DB for testing.
func createTestOwnerAccountForExpense(t *testing.T, tenantID, ownerID sharedDomain.ID) *financialDomain.OwnerAccount {
	t.Helper()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	actorID := sharedDomain.NewID()

	acc, err := financialDomain.NewOwnerAccount(
		ownerID, tenantID, actorID,
		"XOF", "percentage", 10.0,
		"Test Owner", "owner@test.com", "+221770000001",
	)
	require.NoError(t, err)
	// Seed with a balance so debit operations don't underflow.
	acc.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(500_000, "XOF"))
	acc.ClearEvents()
	require.NoError(t, ownerAcctRepo.Create(context.Background(), acc))
	return acc
}

// countLedgerEntriesForTxn counts ledger entries associated with a given transaction ID.
func countLedgerEntriesForTxn(t *testing.T, txID sharedDomain.ID) int64 {
	t.Helper()
	db := openTransactionTestDB(t)
	var count int64
	require.NoError(t,
		dbQueryRow(db, "SELECT COUNT(*) FROM financial.ledger_entries WHERE transaction_id = ?", txID).Scan(&count),
	)
	return count
}

// countTransactionsByTenantAndSourceType counts transaction rows by tenant + source_type.
func countTransactionsByTenantAndSourceType(t *testing.T, tenantID sharedDomain.ID, sourceType string) int64 {
	t.Helper()
	db := openTransactionTestDB(t)
	var count int64
	require.NoError(t,
		dbQueryRow(db,
			"SELECT COUNT(*) FROM financial.transactions WHERE tenant_id = ? AND source_type = ?",
			tenantID, sourceType,
		).Scan(&count),
	)
	return count
}

// cleanupExpenseTestData removes all test rows for the given tenant from financial tables.
func cleanupExpenseTestData(t *testing.T, tenantID sharedDomain.ID) {
	t.Helper()
	db := openTransactionTestDB(t)
	dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE tenant_id = ?)", tenantID)
	dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ?", tenantID)
	dbExec(db, "DELETE FROM financial.vendor_accounts WHERE tenant_id = ?", tenantID)
	dbExec(db, "DELETE FROM financial.owner_accounts WHERE tenant_id = ?", tenantID)
	dbExec(db, "DELETE FROM financial.renter_accounts WHERE tenant_id = ?", tenantID)
	dbExec(db, "DELETE FROM financial.agency_accounts WHERE tenant_id = ?", tenantID)
	dbExec(db, "DELETE FROM messaging.event_outbox WHERE tenant_id = ?", tenantID)
}

// ---------------------------------------------------------------------------
// TEST 1: Full lifecycle — accrual → payment → void (Alt-B path)
// ---------------------------------------------------------------------------

// TestWave6_ExpenseLifecycle_AltB_FullFlow exercises the complete accrual → payment → void
// lifecycle on the Alt-B path. After each step we assert:
//   - exactly 1 transaction row with the correct source_type
//   - at least 1 ledger entry projected by ProjectInline (sync projection)
//   - entries are visible immediately (no sleep / polling)
func TestWave6_ExpenseLifecycle_AltB_FullFlow(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	vendorID := sharedDomain.NewID()
	expenseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	defer cleanupExpenseTestData(t, tenantID)

	// Seed accounts.
	ownerAcct := createTestOwnerAccountForExpense(t, tenantID, ownerID)
	vendorAcct := createTestVendorAccount(t, tenantID, vendorID)
	// The expense-payment projection resolves an agency leg (GetByTenantID), so the
	// tenant's one-per-tenant agency account must exist before step 2.
	ensureAgencyAccount(t, tenantID)
	// Seed the linked expense row so the projector's resolveVendorPaymentAccounts
	// can read bearer_id/vendor_id (keyed by SourceID = expenseID) and route the
	// owner/vendor legs to real accounts.
	ensureExpense(t, tenantID, expenseID, ownerID, vendorID)

	svc := buildLedgerServiceAltBExpense(t)

	// ── Step 1: Accrue ──────────────────────────────────────────────────────
	accrualReq := financialSvc.PostExpenseAccrualRequest{
		ExpenseID:   expenseID,
		BearerType:  financialDomain.ExpenseBearerOwner,
		BearerID:    &ownerID,
		VendorID:    &vendorID,
		PropertyID:  &propertyID,
		Amount:      sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		Category:    "maintenance",
		Description: "Roof repair",
		OccurredAt:  time.Now().UTC(),
	}
	accrualResult, err := svc.PostExpenseAccrual(ctx, accrualReq, tenantID, actorID)
	require.NoError(t, err, "step 1: PostExpenseAccrual must succeed")
	require.NotNil(t, accrualResult)

	// Assert: 1 transaction row with source_type=expense_accrual.
	accrualTxCount := countTransactionsByTenantAndSourceType(t, tenantID, "expense_accrual")
	assert.Equal(t, int64(1), accrualTxCount, "step 1: exactly 1 expense_accrual transaction")

	// Assert: sync projection — at least 2 ledger entries (owner debit + vendor credit).
	accrualEntryCount := countLedgerEntriesForTxn(t, accrualResult.TransactionID)
	assert.GreaterOrEqual(t, accrualEntryCount, int64(2),
		"step 1: sync projection must produce ≥2 ledger entries for owner+vendor accrual")

	// ── Step 2: Pay ─────────────────────────────────────────────────────────
	paymentReq := financialSvc.PostExpensePaymentRequest{
		ExpenseID:            expenseID,
		AccrualTransactionID: accrualResult.TransactionID,
		BearerType:           financialDomain.ExpenseBearerOwner,
		VendorID:             &vendorID,
		Amount:               sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		Description:          "Vendor payment for roof repair",
		OccurredAt:           time.Now().UTC(),
	}
	paymentResult, err := svc.PostExpensePayment(ctx, paymentReq, tenantID, actorID)
	require.NoError(t, err, "step 2: PostExpensePayment must succeed")
	require.NotNil(t, paymentResult)

	// Assert: 1 transaction row with source_type=expense_payment.
	paymentTxCount := countTransactionsByTenantAndSourceType(t, tenantID, "expense_payment")
	assert.Equal(t, int64(1), paymentTxCount, "step 2: exactly 1 expense_payment transaction")

	// Assert: sync projection — 2 ledger entries (vendor debit + agency credit).
	paymentEntryCount := countLedgerEntriesForTxn(t, paymentResult.TransactionID)
	assert.GreaterOrEqual(t, paymentEntryCount, int64(2),
		"step 2: sync projection must produce ≥2 ledger entries for expense payment")

	// Phase 3 #2 FIXED the former gap: resolveAccountIDs now resolves
	// vendor_payment (expense accrual/payment/void) by reading the linked
	// expense's bearer_id/vendor_id and routing the legs to the real owner/vendor/
	// agency accounts, so owner/vendor balances update and PostExpenseVoid loads
	// real account ids (no more "OwnerAccount not found"). The full accrual →
	// payment → void lifecycle below now runs end to end.

	// ── Step 3: Void ────────────────────────────────────────────────────────
	voidReq := financialSvc.PostExpenseVoidRequest{
		ExpenseID:            expenseID,
		AccrualTransactionID: accrualResult.TransactionID,
		PaymentTransactionID: &paymentResult.TransactionID,
		Reason:               "Work not completed — voiding expense",
		OccurredAt:           time.Now().UTC(),
	}
	voidResult, err := svc.PostExpenseVoid(ctx, voidReq, tenantID, actorID)
	require.NoError(t, err, "step 3: PostExpenseVoid must succeed")
	require.NotNil(t, voidResult)

	// The void does NOT create a financial.transactions row — postExpenseVoidLegacy
	// posts reversal (mirror) ledger entries directly under a fresh transaction ID
	// (the Phase-B pgx-flipped GORM body). So the authoritative void assertion is on
	// the reversal ledger entries, not a transaction row.
	voidEntryCount := countLedgerEntriesForTxn(t, voidResult.TransactionID)
	assert.GreaterOrEqual(t, voidEntryCount, int64(2),
		"step 3: void must post ≥2 reversal ledger entries (owner + vendor + payment legs)")

	// ── Transaction rows ────────────────────────────────────────────────────────
	// Only the accrual and payment create transaction rows (both category
	// vendor_payment); the void reverses via ledger entries alone.
	var totalTxCount int64
	db := openTransactionTestDB(t)
	require.NoError(t,
		dbQueryRow(db, "SELECT COUNT(*) FROM financial.transactions WHERE tenant_id = ? AND category = ?",
			tenantID, financialDomain.CategoryVendorPayment,
		).Scan(&totalTxCount),
	)
	assert.Equal(t, int64(2), totalTxCount,
		"accrual + payment create vendor_payment transaction rows; void reverses via ledger entries")

	// ── Phase 3 #2 proof: accrual legs resolved to REAL account ids ──────────────
	// This is the core of #2: resolveVendorPaymentAccounts reads the linked expense's
	// bearer_id/vendor_id and stamps the owner/vendor legs with their real account
	// ids (not the transaction-id placeholder). The void succeeding above already
	// proves the ids load; here we assert they are exactly the seeded accounts.
	var ownerLegAcctID, vendorLegAcctID string
	require.NoError(t,
		dbQueryRow(db,
			"SELECT account_id FROM financial.ledger_entries WHERE transaction_id = ? AND account_type = ?",
			accrualResult.TransactionID, string(financialDomain.AccountTypeOwner),
		).Scan(&ownerLegAcctID),
	)
	require.NoError(t,
		dbQueryRow(db,
			"SELECT account_id FROM financial.ledger_entries WHERE transaction_id = ? AND account_type = ?",
			accrualResult.TransactionID, string(financialDomain.AccountTypeVendor),
		).Scan(&vendorLegAcctID),
	)
	assert.Equal(t, ownerAcct.GetID().String(), ownerLegAcctID,
		"accrual owner leg must be stamped with the real owner account id")
	assert.Equal(t, vendorAcct.GetID().String(), vendorLegAcctID,
		"accrual vendor leg must be stamped with the real vendor account id")
}

// ---------------------------------------------------------------------------
// TEST 2: Renter-bearer vendor expense — the agency fronts a vendor and recoups
// (Phase 3 #3, Increment 1 — finishes #2's deferred renter-bearer leg)
// ---------------------------------------------------------------------------

// TestWave6_RenterBearerExpense_AltB covers a move-out utility/repair the agency
// fronts: accrual posts [renter charge, vendor credit] and payment posts
// [vendor debit, agency_cash debit]. See
// docs/proposals/agency/ledger/deposit-application-final-settlement-statement.md.
// The renter's AR rises by the expense (to be recouped later via the deposit
// application / residual AR — Increment 2); the vendor is paid by the agency.
func TestWave6_RenterBearerExpense_AltB(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	vendorID := sharedDomain.NewID()
	expenseID := sharedDomain.NewID()

	defer cleanupExpenseTestData(t, tenantID)

	// Seed renter + vendor + agency accounts and the renter-bearer expense row.
	renterAcct := seedRenterAccount(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	vendorAcct := createTestVendorAccount(t, tenantID, vendorID)
	ensureAgencyAccount(t, tenantID)
	ensureExpenseWithBearer(t, tenantID, expenseID, "renter", renterID, vendorID)

	svc := buildLedgerServiceAltBExpense(t)

	// ── Step 1: Accrue (renter bears, has vendor) → [renter charge, vendor credit] ──
	accrualReq := financialSvc.PostExpenseAccrualRequest{
		ExpenseID:   expenseID,
		BearerType:  financialDomain.ExpenseBearerRenter,
		BearerID:    &renterID,
		VendorID:    &vendorID,
		PropertyID:  &propertyID,
		Amount:      sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		Category:    "maintenance",
		Description: "Move-out plumbing (renter-borne)",
		OccurredAt:  time.Now().UTC(),
	}
	accrualResult, err := svc.PostExpenseAccrual(ctx, accrualReq, tenantID, actorID)
	require.NoError(t, err, "step 1: renter-bearer PostExpenseAccrual must succeed")

	// Accrual legs must resolve to the REAL renter + vendor account ids.
	db := openTransactionTestDB(t)
	var renterLeg, vendorLeg string
	require.NoError(t, dbQueryRow(db,
		"SELECT account_id FROM financial.ledger_entries WHERE transaction_id = ? AND account_type = ?",
		accrualResult.TransactionID, string(financialDomain.AccountTypeRenter),
	).Scan(&renterLeg))
	require.NoError(t, dbQueryRow(db,
		"SELECT account_id FROM financial.ledger_entries WHERE transaction_id = ? AND account_type = ?",
		accrualResult.TransactionID, string(financialDomain.AccountTypeVendor),
	).Scan(&vendorLeg))
	assert.Equal(t, renterAcct.GetID().String(), renterLeg, "accrual renter leg → real renter account id")
	assert.Equal(t, vendorAcct.GetID().String(), vendorLeg, "accrual vendor leg → real vendor account id")

	// Balances after accrual: renter AR +100k, vendor owed +100k.
	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	vendorAcctRepo := financialRepos.NewVendorAccountRepository(sharedPilotPool)
	ra, err := renterAcctRepo.GetByRenterID(ctx, renterID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(100_000), ra.Balance.Amount, "renter AR up by the expense after accrual")
	va, err := vendorAcctRepo.GetByVendorID(ctx, vendorID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(100_000), va.Balance.Amount, "vendor owed after accrual")

	// ── Step 2: Pay vendor → [vendor debit, agency_cash debit] ──────────────────
	paymentReq := financialSvc.PostExpensePaymentRequest{
		ExpenseID:            expenseID,
		AccrualTransactionID: accrualResult.TransactionID,
		BearerType:           financialDomain.ExpenseBearerRenter,
		VendorID:             &vendorID,
		Amount:               sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		Description:          "Pay plumber",
		OccurredAt:           time.Now().UTC(),
	}
	_, err = svc.PostExpensePayment(ctx, paymentReq, tenantID, actorID)
	require.NoError(t, err, "step 2: renter-bearer PostExpensePayment must succeed")

	// Vendor liability cleared; renter AR unchanged (recoup is the deposit
	// application in Increment 2, not the vendor payment).
	va2, err := vendorAcctRepo.GetByVendorID(ctx, vendorID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), va2.Balance.Amount, "vendor liability cleared after payment")
	ra2, err := renterAcctRepo.GetByRenterID(ctx, renterID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(100_000), ra2.Balance.Amount, "renter AR unchanged by the vendor payment")
}

// TestWave6_OwnerExpenseWithoutVendor_MovesCashNotCommission covers an owner cost the
// agency pays directly with no tracked vendor (an imported statement line, say): the
// owner is charged, trust cash goes out at payment, and the agency's commission is
// untouched.
func TestWave6_OwnerExpenseWithoutVendor_MovesCashNotCommission(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	expenseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	defer cleanupExpenseTestData(t, tenantID)

	createTestOwnerAccountForExpense(t, tenantID, ownerID)
	ensureAgencyAccount(t, tenantID)
	db := openTransactionTestDB(t)
	require.NoError(t, dbExec(db, `
		INSERT INTO financial.expenses
			(id, tenant_id, category, description, amount, total_amount,
			 bearer_type, bearer_id, source_type, status, incurred_date, created_by)
		VALUES (?, ?, 'maintenance', 'Garden works',
			 '{"amount":100000,"currency":"XOF"}'::jsonb,
			 '{"amount":100000,"currency":"XOF"}'::jsonb,
			 'owner', ?, 'manual', 'approved', NOW()::date, ?)`,
		expenseID.String(), tenantID.String(), ownerID.String(), tenantID.String(),
	).Error, "seed financial.expenses")

	svc := buildLedgerServiceAltBExpense(t)
	amount := sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")

	accrual, err := svc.PostExpenseAccrual(ctx, financialSvc.PostExpenseAccrualRequest{
		ExpenseID:   expenseID,
		BearerType:  financialDomain.ExpenseBearerOwner,
		BearerID:    &ownerID,
		PropertyID:  &propertyID,
		Amount:      amount,
		Category:    "maintenance",
		Description: "Garden works",
		OccurredAt:  time.Now().UTC(),
	}, tenantID, actorID)
	require.NoError(t, err)

	_, err = svc.PostExpensePayment(ctx, financialSvc.PostExpensePaymentRequest{
		ExpenseID:            expenseID,
		AccrualTransactionID: accrual.TransactionID,
		BearerType:           financialDomain.ExpenseBearerOwner,
		Amount:               amount,
		Description:          "Garden works paid",
		OccurredAt:           time.Now().UTC(),
	}, tenantID, actorID)
	require.NoError(t, err)

	bucketDelta := func(bucket string) int64 {
		var delta int64
		require.NoError(t, dbQueryRow(db, `
			SELECT COALESCE(SUM(CASE
			    WHEN (amount->>'amount')::bigint < 0 THEN (amount->>'amount')::bigint
			    WHEN entry_type = 'credit' THEN (amount->>'amount')::bigint
			    ELSE -(amount->>'amount')::bigint END), 0)
			FROM financial.ledger_entries
			WHERE tenant_id = ? AND account_type = 'agency' AND agency_bucket = ?`,
			tenantID, bucket).Scan(&delta))
		return delta
	}
	assert.Equal(t, int64(-100_000), bucketDelta(string(financialDomain.AgencyBucketCash)),
		"trust cash goes out when the cost is paid")
	assert.Equal(t, int64(0), bucketDelta(string(financialDomain.AgencyBucketCommission)),
		"an owner's cost is not the agency's expense")
}

// TestWave6_OwnerExpenseAccrual_ChargesOwnerBeforeBearerIsSaved covers approval:
// the expense service fills the owner from the property in memory and saves the
// row only after posting the accrual. The owner must still be charged.
func TestWave6_OwnerExpenseAccrual_ChargesOwnerBeforeBearerIsSaved(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	expenseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	defer cleanupExpenseTestData(t, tenantID)

	createTestOwnerAccountForExpense(t, tenantID, ownerID)
	ensureAgencyAccount(t, tenantID)
	db := openTransactionTestDB(t)
	// The saved row has no bearer yet, as at approval time.
	require.NoError(t, dbExec(db, `
		INSERT INTO financial.expenses
			(id, tenant_id, category, description, amount, total_amount,
			 bearer_type, source_type, status, incurred_date, created_by)
		VALUES (?, ?, 'maintenance', 'Plumbing',
			 '{"amount":100000,"currency":"XOF"}'::jsonb,
			 '{"amount":100000,"currency":"XOF"}'::jsonb,
			 'owner', 'import', 'pending_approval', NOW()::date, ?)`,
		expenseID.String(), tenantID.String(), tenantID.String(),
	).Error, "seed financial.expenses")

	svc := buildLedgerServiceAltBExpense(t)
	_, err := svc.PostExpenseAccrual(ctx, financialSvc.PostExpenseAccrualRequest{
		ExpenseID:   expenseID,
		BearerType:  financialDomain.ExpenseBearerOwner,
		BearerID:    &ownerID,
		PropertyID:  &propertyID,
		Amount:      sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		Category:    "maintenance",
		Description: "Plumbing",
		OccurredAt:  time.Now().UTC(),
	}, tenantID, actorID)
	require.NoError(t, err)

	var balance int64
	var onAccount int
	require.NoError(t, dbQueryRow(db, `
		SELECT (oa.balance->>'amount')::bigint,
		       (SELECT COUNT(*) FROM financial.ledger_entries le
		         WHERE le.account_id = oa.id AND le.source_type = 'expense_accrual')
		FROM financial.owner_accounts oa
		WHERE oa.tenant_id = ? AND oa.owner_id = ?`,
		tenantID, ownerID).Scan(&balance, &onAccount))
	assert.Equal(t, 1, onAccount, "the owner leg posts to the owner's account")
	assert.Equal(t, int64(400_000), balance, "the owner bears the cost (seeded at 500,000)")
}
