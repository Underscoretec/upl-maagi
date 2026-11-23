//go:build integration

package integration_tests

// Integration test for AgencyBucketBalanceReader (Model B M2): per-bucket agency
// balances are projected from bucket-tagged ledger legs, independent of how many
// agency_accounts rows exist. Proves the projection used by the M2 readers after
// the row-collapse computes each bucket from SUM(balanceDelta) correctly.

import (
	"context"
	"time"

	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

func TestAgencyBucketBalanceReader_ProjectsPerBucket(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	by := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, by)
	defer dbExec(db, "DELETE FROM financial.ledger_entries WHERE tenant_id = ?", tenantID.String())

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)

	// All legs share one canonical agency account id (post-collapse shape).
	acctID := sharedDomain.NewID()
	post := func(bucket financialDomain.AgencyBucket, entryType financialDomain.LedgerEntryType, category string, amt int64) {
		t.Helper()
		e, err := financialDomain.NewLedgerEntry(
			acctID, financialDomain.AccountTypeAgency, entryType,
			category, "m2 bucket projection test",
			sharedDomain.NewMoneyFromMinorUnits(amt, "XOF"),
			sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
			sharedDomain.NewID(), tenantID, by, time.Now().UTC(),
		)
		require.NoError(t, err)
		b := bucket
		e.AgencyBucket = &b
		require.NoError(t, ledgerRepo.PostEntries(ctx, []*financialDomain.LedgerEntry{e}))
	}

	// cash: +500k receipt, −450k payout → 50k; commission: +90k; deposit: +50k.
	post(financialDomain.AgencyBucketCash, financialDomain.LedgerEntryTypeCredit, "trust_cash_in", 500_000)
	post(financialDomain.AgencyBucketCash, financialDomain.LedgerEntryTypeDebit, "owner_period_payout", 450_000)
	post(financialDomain.AgencyBucketCommission, financialDomain.LedgerEntryTypeCredit, "commission_income", 90_000)
	post(financialDomain.AgencyBucketDepositLiability, financialDomain.LedgerEntryTypeCredit, "deposit_held", 50_000)

	reader := financialRepos.NewAgencyBucketBalanceReader(sharedPilotPool)
	bal, err := reader.BucketBalances(ctx, tenantID, "XOF")
	require.NoError(t, err)

	assert.Equal(t, int64(50_000), bal.Cash.Amount, "cash = 500k credit − 450k debit")
	assert.Equal(t, int64(90_000), bal.Commission.Amount)
	assert.Equal(t, int64(50_000), bal.DepositLiability.Amount)
	assert.Equal(t, int64(0), bal.Other.Amount, "no other-bucket legs")

	// Trust identity sanity: cash == owner(0 here) + deposit + other + commission?
	// Not asserted here (owner payables live outside); covered by the domain VO test.
}
