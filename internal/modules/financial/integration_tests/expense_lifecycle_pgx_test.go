//go:build integration

package integration_tests

// End-to-end integration tests for the Expense lifecycle after Phase B
// (Bundle 3): ExpenseRepository is now GORM-free (pgx/sqlc, bound to
// sharedPilotPool), while LedgerService still writes via GORM. These tests
// exercise the FULL ExpenseService — real pgx expense writes + real GORM
// ledger posting — to prove the hybrid write ordering documented in
// expense_sqlc_writer.go and expense_service.go: the pgx expense-row write is
// always the LAST statement, so
//   - a ledger failure never reaches it (no orphaned status transition), and
//   - a successful ledger post is always paired with the matching row update
//     (accrual/payment/void transaction IDs land atomically with the
//     status change and its domain event).
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run "Expense"

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// buildExpenseService wires a real ExpenseService: pgx ExpenseRepository
// (sharedPilotPool — Phase B, Bundle 3) + pgx VendorRepository/
// VendorAccountRepository + a LedgerService with the full Alt-B pgx pipeline
// (accrual/payment/void all run their unit-of-work on the pilot pool) + a GORM
// outbox store for the non-expense-repo dependency (unused by ExpenseService
// itself post-migration, but still required by its constructor signature).
func buildExpenseService(t *testing.T) *financialSvc.ExpenseService {
	t.Helper()

	expenseRepo := financialRepos.NewExpenseRepository(sharedPilotPool)
	vendorRepo := financialRepos.NewVendorRepository(sharedPilotPool, financialRepos.NewPartyAccountRepository(sharedPilotPool, nil))
	vendorAccountRepo := financialRepos.NewVendorAccountRepository(sharedPilotPool)
	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)

	ledgerSvc := buildLedgerServiceAltBExpense(t)

	return financialSvc.NewExpenseService(
		expenseRepo,
		vendorRepo,
		vendorAccountRepo,
		ledgerSvc,
		&noopEventBus{},
		&noopLogger{},
		financialRepos.NewPropertyOwnerReader(sharedPilotPool),
		outboxStore,
	)
}

// countLedgerEntriesBySource counts financial.ledger_entries rows for a given
// source_type/source_id pair (the same shape PostExpenseAccrual/Payment/Void
// use for idempotency + linkage).
func countLedgerEntriesBySource(t *testing.T, sourceType string, sourceID sharedDomain.ID) int64 {
	t.Helper()
	db := openTransactionTestDB(t)
	var count int64
	err := dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries WHERE source_type = ? AND source_id = ?`,
		sourceType, sourceID,
	).Scan(&count)
	require.NoError(t, err)
	return count
}

// TestExpenseLifecycle_HappyPath_PgxWriteLedgerHybrid drives an agency-bearer
// expense through Create → Submit → Approve → MarkPaid → Void, asserting the
// row status and ledger footprint at every step.
func TestExpenseLifecycle_HappyPath_PgxWriteLedgerHybrid(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations
	// Phase B: buildExpenseService now drives the Alt-B pgx pipeline, which writes
	// financial.transactions rows + transaction.created outbox events for the
	// accrual/payment legs. Drain them so leftover pending events don't pollute the
	// shared messaging.event_outbox scanned by global processors (e.g. the DLQ test).
	defer cleanupExpenseTestData(t, tenantID)

	svc := buildExpenseService(t)

	// ── Create (draft) ──────────────────────────────────────────────────────
	createReq := financialSvc.CreateExpenseRequest{
		Category:     financialDomain.CategoryOfficeSupplies,
		Description:  "Lifecycle integration test expense",
		Amount:       sharedDomain.Money{Amount: 25000, Currency: "XOF"},
		BearerType:   financialDomain.ExpenseBearerAgency,
		IncurredDate: time.Now().UTC().Add(-time.Hour),
	}
	expense, err := svc.Create(ctx, createReq, tenantID, actorID)
	require.NoError(t, err, "Create must succeed")
	assert.Equal(t, financialDomain.ExpenseStatusDraft, expense.Status)

	// RLS/tenant isolation: another tenant must not be able to read it back
	// via the service (GetByID scoped by tenantID).
	_, err = svc.GetByID(ctx, expense.ID, sharedDomain.NewID())
	require.Error(t, err, "a different tenant must not read the just-created expense")

	// ── Submit ──────────────────────────────────────────────────────────────
	expense, err = svc.Submit(ctx, expense.ID, tenantID, actorID)
	require.NoError(t, err, "Submit must succeed")
	assert.Equal(t, financialDomain.ExpenseStatusPendingApproval, expense.Status)

	// ── Approve — posts the accrual ledger transaction ─────────────────────
	expense, err = svc.Approve(ctx, expense.ID, tenantID, actorID)
	require.NoError(t, err, "Approve must succeed")
	assert.Equal(t, financialDomain.ExpenseStatusApproved, expense.Status)
	require.NotNil(t, expense.AccrualTransactionID, "AccrualTransactionID must be stamped atomically with the status change")

	// Alt-B projects the accrual legs keyed by the transaction id (the projector
	// does not restamp the caller's source_type/source_id onto derived legs), so
	// count by the accrual transaction id — the canonical Alt-B accrual coverage
	// lives in wave6_expense_lifecycle_alt_b_test.go.
	accrualEntries := countLedgerEntriesForTxn(t, *expense.AccrualTransactionID)
	assert.GreaterOrEqual(t, accrualEntries, int64(1), "Approve must post at least one ledger entry")

	// Reload from the pgx repo directly to confirm the write landed (not just
	// the in-memory struct the service handed back).
	reloaded, err := svc.GetByID(ctx, expense.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.ExpenseStatusApproved, reloaded.Status)
	require.NotNil(t, reloaded.AccrualTransactionID)
	assert.Equal(t, *expense.AccrualTransactionID, *reloaded.AccrualTransactionID)

	// ── MarkPaid — posts the payment ledger transaction ────────────────────
	expense, err = svc.MarkPaid(ctx, expense.ID, financialSvc.MarkExpensePaidRequest{PaidAt: time.Now().UTC()}, tenantID, actorID)
	require.NoError(t, err, "MarkPaid must succeed")
	assert.Equal(t, financialDomain.ExpenseStatusPaid, expense.Status)
	require.NotNil(t, expense.PaymentTransactionID)

	paymentEntries := countLedgerEntriesForTxn(t, *expense.PaymentTransactionID)
	assert.GreaterOrEqual(t, paymentEntries, int64(1), "MarkPaid must post at least one ledger entry")

	// ── Void — posts the reversal ledger transaction ───────────────────────
	expense, err = svc.Void(ctx, expense.ID, financialSvc.VoidExpenseRequest{Reason: "Integration test cleanup"}, tenantID, actorID)
	require.NoError(t, err, "Void must succeed")
	assert.Equal(t, financialDomain.ExpenseStatusVoided, expense.Status)
	require.NotNil(t, expense.VoidTransactionID)

	voidEntries := countLedgerEntriesBySource(t, "expense_void", expense.ID)
	assert.GreaterOrEqual(t, voidEntries, int64(1), "Void must post at least one reversal ledger entry")
}

// TestExpenseLifecycle_Approve_LedgerFailure_LeavesRowUnchanged proves the
// core Phase B (Bundle 3) safety property: when the GORM ledger call fails,
// the pgx expense-row write (ordered last in the closure) is never reached,
// so the row stays exactly as Submit left it — no orphaned status transition,
// no AccrualTransactionID stamped without a matching ledger entry.
func TestExpenseLifecycle_Approve_LedgerFailure_LeavesRowUnchanged(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	svc := buildExpenseService(t)

	// Passthrough bearer is rejected by LedgerService.PostExpenseAccrual
	// ("passthrough_bearer_not_yet_supported") before any DB write — the
	// cleanest reproducible ledger failure for this test.
	createReq := financialSvc.CreateExpenseRequest{
		Category:     financialDomain.CategoryOther,
		Description:  "Passthrough expense — ledger must reject",
		Amount:       sharedDomain.Money{Amount: 1000, Currency: "XOF"},
		BearerType:   financialDomain.ExpenseBearerPassthrough,
		IncurredDate: time.Now().UTC().Add(-time.Hour),
	}
	expense, err := svc.Create(ctx, createReq, tenantID, actorID)
	require.NoError(t, err)

	expense, err = svc.Submit(ctx, expense.ID, tenantID, actorID)
	require.NoError(t, err)
	require.Equal(t, financialDomain.ExpenseStatusPendingApproval, expense.Status)

	_, err = svc.Approve(ctx, expense.ID, tenantID, actorID)
	require.Error(t, err, "Approve must fail for a passthrough-bearer expense")
	var domainErr *sharedDomain.DomainError
	require.True(t, errors.As(err, &domainErr), "expected a DomainError, got %T: %v", err, err)
	assert.Equal(t, "passthrough_bearer_not_yet_supported", domainErr.Type)

	// The row must be UNCHANGED — still pending_approval, no accrual txn id —
	// proving the pgx write (ordered last) was never reached.
	reloaded, err := svc.GetByID(ctx, expense.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.ExpenseStatusPendingApproval, reloaded.Status,
		"expense must remain pending_approval after a ledger failure")
	assert.Nil(t, reloaded.AccrualTransactionID,
		"AccrualTransactionID must not be set when the ledger call failed")

	accrualEntries := countLedgerEntriesBySource(t, "expense_accrual", expense.ID)
	assert.Equal(t, int64(0), accrualEntries, "no ledger entry may exist for a rejected accrual")
}

// TestExpenseLifecycle_Reject_NoLedgerDependency covers the pure-pgx path
// (Create/Submit/Reject have no ledger dependency — ONE pgx transaction per
// op via ExpenseRepository, see expense_service.go).
func TestExpenseLifecycle_Reject_NoLedgerDependency(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	svc := buildExpenseService(t)

	expense, err := svc.Create(ctx, financialSvc.CreateExpenseRequest{
		Category:     financialDomain.CategoryOther,
		Description:  "Reject path test",
		Amount:       sharedDomain.Money{Amount: 500, Currency: "XOF"},
		BearerType:   financialDomain.ExpenseBearerAgency,
		IncurredDate: time.Now().UTC().Add(-time.Hour),
	}, tenantID, actorID)
	require.NoError(t, err)

	expense, err = svc.Submit(ctx, expense.ID, tenantID, actorID)
	require.NoError(t, err)

	expense, err = svc.Reject(ctx, expense.ID, financialSvc.RejectExpenseRequest{Reason: "Not a valid business expense"}, tenantID, actorID)
	require.NoError(t, err, "Reject must succeed")
	assert.Equal(t, financialDomain.ExpenseStatusRejected, expense.Status)
	assert.NotNil(t, expense.RejectedAt)
	require.NotNil(t, expense.RejectedBy)
	assert.Equal(t, actorID, *expense.RejectedBy)

	reloaded, err := svc.GetByID(ctx, expense.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.ExpenseStatusRejected, reloaded.Status)
	assert.Equal(t, "Not a valid business expense", reloaded.RejectionNote)
}

// TestExpenseLifecycle_Delete_DraftOnly covers the pgx-only Delete path.
func TestExpenseLifecycle_Delete_DraftOnly(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	svc := buildExpenseService(t)

	expense, err := svc.Create(ctx, financialSvc.CreateExpenseRequest{
		Category:     financialDomain.CategoryOther,
		Description:  "Delete path test",
		Amount:       sharedDomain.Money{Amount: 250, Currency: "XOF"},
		BearerType:   financialDomain.ExpenseBearerAgency,
		IncurredDate: time.Now().UTC().Add(-time.Hour),
	}, tenantID, actorID)
	require.NoError(t, err)

	require.NoError(t, svc.Delete(ctx, expense.ID, tenantID, actorID))

	_, err = svc.GetByID(ctx, expense.ID, tenantID)
	require.Error(t, err, "deleted expense must no longer be readable")
}
