//go:build integration

package integration_tests

// Integration tests for the ledger figures that explain the agency's trust cash:
// the cash flow over a period (AgencyPeriodSummaryReader.AgencyCashFlow) and the
// to-date totals (AgencyBucketBalanceReader.TrustTotals).

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

type agencyLeg struct {
	bucket     financialDomain.AgencyBucket // "" = no bucket
	entryType  financialDomain.LedgerEntryType
	category   string
	sourceType string
	amount     int64
	on         time.Time
}

func postAgencyLegs(t *testing.T, ctx context.Context, tenantID, by sharedDomain.ID, legs []agencyLeg) {
	t.Helper()
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	acctID := sharedDomain.NewID()
	for _, l := range legs {
		e, err := financialDomain.NewLedgerEntry(
			acctID, financialDomain.AccountTypeAgency, l.entryType,
			l.category, "agency cash flow test",
			sharedDomain.NewMoneyFromMinorUnits(l.amount, "XOF"),
			sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
			sharedDomain.NewID(), tenantID, by, l.on,
		)
		require.NoError(t, err)
		if l.bucket != "" {
			b := l.bucket
			e.AgencyBucket = &b
		}
		if l.sourceType != "" {
			e.WithSource(l.sourceType, sharedDomain.NewID())
		}
		require.NoError(t, ledgerRepo.PostEntries(ctx, []*financialDomain.LedgerEntry{e}))
	}
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 12, 0, 0, 0, time.UTC) }

func TestAgencyCashFlow_OpeningPlusInMinusOutIsClosing(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID, by := sharedDomain.NewID(), sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, by)
	defer dbExec(db, "DELETE FROM financial.ledger_entries WHERE tenant_id = ?", tenantID.String())
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	cash := financialDomain.AgencyBucketCash
	postAgencyLegs(t, ctx, tenantID, by, []agencyLeg{
		// before the period: 300k in, 100k out → opening 200k
		{cash, financialDomain.LedgerEntryTypeCredit, "trust_cash_in", "", 300_000, day(2025, 12, 20)},
		{cash, financialDomain.LedgerEntryTypePayment, "owner_period_payout", "", -100_000, day(2025, 12, 28)},
		// in the period
		{cash, financialDomain.LedgerEntryTypeCredit, "trust_cash_in", "", 500_000, day(2026, 1, 5)},
		{cash, financialDomain.LedgerEntryTypeCredit, "trust_cash_in", "", 250_000, day(2026, 2, 5)},
		{cash, financialDomain.LedgerEntryTypeCredit, "overpayment_cash_held", "", 120_000, day(2026, 2, 6)},
		{cash, financialDomain.LedgerEntryTypePayment, "owner_period_payout", "", -400_000, day(2026, 2, 10)},
		{cash, financialDomain.LedgerEntryTypeDebit, "renter_refund", "", 20_000, day(2026, 2, 11)},
		// not cash: excluded
		{financialDomain.AgencyBucketCommission, financialDomain.LedgerEntryTypeCredit, "commission_income", "", 75_000, day(2026, 1, 5)},
		// after the period: excluded
		{cash, financialDomain.LedgerEntryTypeCredit, "trust_cash_in", "", 999_000, day(2026, 3, 1)},
	})

	reader := financialRepos.NewAgencyPeriodSummaryReader(sharedPilotPool)
	flow, err := reader.AgencyCashFlow(ctx, tenantID,
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 28, 23, 59, 59, 0, time.UTC))
	require.NoError(t, err)

	assert.Equal(t, int64(200_000), flow.OpeningCash)
	assert.Equal(t, []financialDomain.AgencyCashFlowLine{
		{Category: "trust_cash_in", Amount: 750_000},
		{Category: "overpayment_cash_held", Amount: 120_000},
	}, flow.MoneyIn, "money in per category, largest first")
	assert.Equal(t, []financialDomain.AgencyCashFlowLine{
		{Category: "owner_period_payout", Amount: 400_000},
		{Category: "renter_refund", Amount: 20_000},
	}, flow.MoneyOut, "money out as positive amounts, largest first")
	assert.Equal(t, int64(200_000+870_000-420_000), flow.ClosingCash)
}

func TestAgencyCashFlow_EmptyTenant(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	flow, err := financialRepos.NewAgencyPeriodSummaryReader(sharedPilotPool).AgencyCashFlow(ctx, tenantID,
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC))
	require.NoError(t, err)
	assert.Equal(t, int64(0), flow.OpeningCash)
	assert.Equal(t, int64(0), flow.ClosingCash)
	assert.NotNil(t, flow.MoneyIn)
	assert.NotNil(t, flow.MoneyOut)
}

func TestAgencyTrustTotals_ToDate(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID, by := sharedDomain.NewID(), sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, by)
	defer dbExec(db, "DELETE FROM financial.ledger_entries WHERE tenant_id = ?", tenantID.String())
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	cash := financialDomain.AgencyBucketCash
	postAgencyLegs(t, ctx, tenantID, by, []agencyLeg{
		{cash, financialDomain.LedgerEntryTypeCredit, "trust_cash_in", "", 500_000, day(2026, 1, 5)},
		{cash, financialDomain.LedgerEntryTypeCredit, "overpayment_cash_held", "", 100_000, day(2026, 1, 6)},
		{cash, financialDomain.LedgerEntryTypePayment, "owner_period_payout", "", -350_000, day(2026, 1, 20)},
		{cash, financialDomain.LedgerEntryTypeDebit, "renter_refund", "", 30_000, day(2026, 1, 21)},
		// owner opening balances: no bucket, credit adds, debit takes away
		{"", financialDomain.LedgerEntryTypeCredit, "manual_adjustment", "owner_opening_balance", 80_000, day(2025, 12, 31)},
		{"", financialDomain.LedgerEntryTypeDebit, "manual_adjustment", "owner_opening_balance", 5_000, day(2025, 12, 31)},
	})

	owing := seedOwnerAccountWithRate(t, tenantID, sharedDomain.NewID(), by, 10.0, "XOF")
	inCredit := seedOwnerAccountWithRate(t, tenantID, sharedDomain.NewID(), by, 10.0, "XOF")
	defer dbExec(db, "DELETE FROM financial.owner_accounts WHERE tenant_id = ?", tenantID.String())
	dbExec(db, `UPDATE financial.owner_accounts SET balance = '{"amount": -40000, "currency": "XOF"}' WHERE id = ?`, owing.GetID().String())
	dbExec(db, `UPDATE financial.owner_accounts SET balance = '{"amount": 190000, "currency": "XOF"}' WHERE id = ?`, inCredit.GetID().String())

	totals, err := financialRepos.NewAgencyBucketBalanceReader(sharedPilotPool).TrustTotals(ctx, tenantID)
	require.NoError(t, err)

	assert.Equal(t, int64(600_000), totals.Collected)
	assert.Equal(t, int64(350_000), totals.PaidToOwners)
	assert.Equal(t, int64(30_000), totals.OtherPaidOut)
	assert.Equal(t, int64(75_000), totals.OwnerOpeningBalances)
	assert.Equal(t, int64(190_000), totals.OwnersInCredit)
	assert.Equal(t, int64(-40_000), totals.OwnersOwing)
}
