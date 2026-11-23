package services

// Unit tests (fakes) for OwnerBalanceReconciliationService.ReconcileForTenant
// — the one-time, operator-invoked remediation for the KCRA owner-balance
// non-accumulation defect (see applyRentCollectionSplit's doc comment,
// ledger_service_rent.go). These tests exercise the service's scan/recompute/
// persist-only-if-changed logic in isolation, using the same mock repos as
// the rest of the LedgerService unit tests.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// appendOwnerLeg registers a fake posted ledger entry for an owner account in
// the mock ledger repo, so RecomputeOwnerBalanceFromLedger's in-memory sum
// (sumLedgerEntriesForOwnerAccount) picks it up exactly like a real
// financial.ledger_entries row would.
func appendOwnerLeg(t *testing.T, ledgerRepo *mockLedgerRepo, ownerAccountID, tenantID sharedDomain.ID, amountMinor int64) {
	t.Helper()
	entry, err := domain.NewLedgerEntry(
		ownerAccountID, domain.AccountTypeOwner, domain.LedgerEntryTypeCredit,
		"rent_income", "test leg",
		sharedDomain.NewMoneyFromMinorUnits(amountMinor, "XOF"),
		sharedDomain.NewMoneyFromMinorUnits(0, "XOF"), // Balance snapshot — irrelevant to the recompute
		sharedDomain.NewID(), tenantID, sharedDomain.NewID(), time.Now().UTC(),
	)
	require.NoError(t, err)
	ledgerRepo.entries = append(ledgerRepo.entries, entry)
}

func TestOwnerBalanceReconciliationService_ReconcileForTenant_FixesDriftedAccountOnly(t *testing.T) {
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	tenantID := sharedDomain.NewID()

	// Account A: cached balance is STALE (0) — simulates the KCRA defect,
	// where only the ledger (not the cache) ever reflected every leg.
	acctA := createOwnerAccountForLedger(t, ownerRepo)
	acctA.TenantID = tenantID
	ownerRepo.accounts[acctA.GetID()] = acctA
	appendOwnerLeg(t, ledgerRepo, acctA.GetID(), tenantID, 405_000)
	appendOwnerLeg(t, ledgerRepo, acctA.GetID(), tenantID, 270_000)
	appendOwnerLeg(t, ledgerRepo, acctA.GetID(), tenantID, 180_000)
	// acctA.Balance stays at its construction-time 0 — never updated.

	// Account B: cached balance is ALREADY correct — must be scanned but not
	// reported as an adjustment (idempotency: a healthy account is a no-op).
	acctB := createOwnerAccountForLedger(t, ownerRepo)
	acctB.TenantID = tenantID
	ownerRepo.accounts[acctB.GetID()] = acctB
	appendOwnerLeg(t, ledgerRepo, acctB.GetID(), tenantID, 100_000)
	acctB.Balance = sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")

	svc := NewOwnerBalanceReconciliationService(ownerRepo, ownerRepo, ledgerRepo, fakeTxManager{}, &mockLogger{})

	report, err := svc.ReconcileForTenant(context.Background(), tenantID)
	require.NoError(t, err)
	require.NotNil(t, report)

	assert.Equal(t, 2, report.AccountsScanned)
	assert.Equal(t, 1, report.AccountsFixed)
	require.Len(t, report.Adjustments, 1)
	assert.Equal(t, acctA.GetID(), report.Adjustments[0].OwnerAccountID)
	assert.Equal(t, int64(0), report.Adjustments[0].BeforeBalanceMinor)
	assert.Equal(t, int64(855_000), report.Adjustments[0].AfterBalanceMinor)

	updatedA, err := ownerRepo.GetByID(context.Background(), acctA.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(855_000), updatedA.Balance.Amount,
		"account A's balance must now equal the sum of all three ledger legs")

	updatedB, err := ownerRepo.GetByID(context.Background(), acctB.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(100_000), updatedB.Balance.Amount, "account B was already correct — unchanged")
}

func TestOwnerBalanceReconciliationService_ReconcileForTenant_Idempotent(t *testing.T) {
	ownerRepo := newMockOwnerAccountRepo()
	ledgerRepo := newMockLedgerRepo()
	tenantID := sharedDomain.NewID()

	acct := createOwnerAccountForLedger(t, ownerRepo)
	acct.TenantID = tenantID
	ownerRepo.accounts[acct.GetID()] = acct
	appendOwnerLeg(t, ledgerRepo, acct.GetID(), tenantID, 500_000)

	svc := NewOwnerBalanceReconciliationService(ownerRepo, ownerRepo, ledgerRepo, fakeTxManager{}, &mockLogger{})

	// First run fixes it.
	report1, err := svc.ReconcileForTenant(context.Background(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, 1, report1.AccountsFixed)

	// Second run (no new ledger activity) must be a no-op.
	report2, err := svc.ReconcileForTenant(context.Background(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, 1, report2.AccountsScanned)
	assert.Equal(t, 0, report2.AccountsFixed, "re-running after convergence must be a no-op")
	assert.Empty(t, report2.Adjustments)
}

func TestOwnerBalanceReconciliationService_ReconcileForTenant_NotWired_FailsLoud(t *testing.T) {
	svc := &OwnerBalanceReconciliationService{}
	_, err := svc.ReconcileForTenant(context.Background(), sharedDomain.NewID())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not fully wired")
}
