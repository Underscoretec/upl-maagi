//go:build integration

package integration_tests

// History detail of a disbursement: the ledger legs it and its partial payments posted, the owner
// statement it is on, and the History period filter on the day the money left.
//
// Run with: make test-integration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

func TestDisbursementDetail_LedgerStatementAndPaidPeriod(t *testing.T) {
	f := newFundsFixture(t)
	ctx := context.Background()
	repo := financialRepos.NewDisbursementDetailRepository(sharedPilotPool)

	paid := f.disbursement(t, 300_000, "2026-09-01", "confirmed", "confirmed_at", "2026-09-05")
	_, err := f.db.Exec(`UPDATE financial.disbursement SET deposited_at = $2 WHERE id = $1`, paid.String(), fundsDay("2026-09-03"))
	require.NoError(t, err)
	later := f.disbursement(t, 100_000, "2026-10-01", "confirmed", "confirmed_at", "2026-10-04")

	// Its own transaction and one partial payment's.
	txMain, txPart := sharedDomain.NewID(), sharedDomain.NewID()
	_, err = f.db.Exec(`UPDATE financial.disbursement SET ledger_transaction_id = $2 WHERE id = $1`, paid.String(), txMain.String())
	require.NoError(t, err)
	_, err = f.db.Exec(`INSERT INTO financial.disbursement_payments (tenant_id, disbursement_id, amount, channel, paid_at, created_by, transaction_id)
		VALUES ($1, $2, jsonb_build_object('amount', 100000, 'currency', 'XOF'), 'bank_transfer', $3, $4, $5)`,
		f.tenantID.String(), paid.String(), fundsDay("2026-09-04"), f.actorID.String(), txPart.String())
	require.NoError(t, err)
	leg := func(tx sharedDomain.ID, account, entry string, amount int64, day string) {
		_, err := f.db.Exec(`INSERT INTO financial.ledger_entries
			(tenant_id, created_by, updated_by, account_id, account_type, entry_type, category, description, amount, balance, transaction_id, occurred_at)
			VALUES ($1, $2, $2, gen_random_uuid(), $3, $4, 'owner_period_payout', 'Payout',
			 jsonb_build_object('amount', $5::bigint, 'currency', 'XOF'), jsonb_build_object('amount', 0, 'currency', 'XOF'), $6, $7)`,
			f.tenantID.String(), f.actorID.String(), account, entry, amount, tx.String(), fundsDay(day))
		require.NoError(t, err)
	}
	leg(txMain, "owner", "debit", 200_000, "2026-09-03")
	leg(txMain, "agency", "credit", 200_000, "2026-09-03")
	leg(txPart, "owner", "debit", 100_000, "2026-09-04")
	leg(sharedDomain.NewID(), "owner", "debit", 999, "2026-09-03") // another transaction: not this payout's
	t.Cleanup(func() { dbExec(f.db, "DELETE FROM financial.ledger_entries WHERE tenant_id = ?", f.tenantID.String()) })

	entries, err := repo.LedgerEntries(ctx, f.tenantID, paid)
	require.NoError(t, err)
	require.Len(t, entries, 3)
	assert.Equal(t, int64(200_000), entries[0].Amount)
	assert.Equal(t, "owner_period_payout", entries[0].Category)
	assert.Equal(t, "2026-09-04", entries[2].OccurredAt.Format("2006-01-02"), "the partial payment's leg")

	none, err := repo.OwnerStatement(ctx, f.tenantID, paid)
	require.NoError(t, err)
	assert.Nil(t, none, "no statement yet")

	// Statements belong to a real owner record.
	_, err = f.db.Exec(`INSERT INTO owner.owners (id, tenant_id, owner_type, company_name, email, created_by)
		VALUES ($1, $2, 'company', 'SCI Riviera', 'sci@test.ci', $3) ON CONFLICT (id) DO NOTHING`,
		f.ownerID.String(), f.tenantID.String(), f.actorID.String())
	require.NoError(t, err)
	t.Cleanup(func() { dbExec(f.db, "DELETE FROM owner.owners WHERE id = ?", f.ownerID.String()) })

	statement := func(number, from, to string) sharedDomain.ID {
		id := sharedDomain.NewID()
		_, err := f.db.Exec(`INSERT INTO owner.owner_statements
			(id, tenant_id, statement_number, statement_type, owner_id, owner_name, period_start_date, period_end_date,
			 period_month, period_year, issued_date, due_date, created_by, status)
			VALUES ($1, $2, $3, 'monthly', $4, 'Owner', $5, $6, 9, 2026, $6, $6, $7, 'sent')`,
			id.String(), f.tenantID.String(), number, f.ownerID.String(), fundsDay(from), fundsEndOfDay(to), f.actorID.String())
		require.NoError(t, err)
		return id
	}
	statement("REL-2026-08", "2026-08-01", "2026-08-31")
	september := statement("REL-2026-09", "2026-09-01", "2026-09-30")
	t.Cleanup(func() { dbExec(f.db, "DELETE FROM owner.owner_statements WHERE tenant_id = ?", f.tenantID.String()) })
	// Cleanups run last-in first-out: statements go before their owner.

	st, err := repo.OwnerStatement(ctx, f.tenantID, paid)
	require.NoError(t, err)
	require.NotNil(t, st)
	assert.Equal(t, september.String(), st.ID, "the statement whose period contains the day it left")
	assert.Equal(t, "REL-2026-09", st.StatementNumber)

	// History period: by the day the money left, not the day it was created.
	from, to := fundsDay("2026-09-01"), fundsEndOfDay("2026-09-30")
	list, total, err := financialRepos.NewDisbursementRepository(sharedPilotPool).List(ctx, financialDomain.DisbursementFilters{
		LeftFrom: &from, LeftTo: &to,
	}, f.tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, list, 1)
	assert.Equal(t, paid, list[0].ID)
	_ = later
}

func TestDisbursementSummary_ExactWhateverTheNumberOfRows(t *testing.T) {
	f := newFundsFixture(t)
	ctx := context.Background()
	repo := financialRepos.NewDisbursementRepository(sharedPilotPool).(*financialRepos.DisbursementRepository)

	for i := 0; i < 105; i++ { // more than the 100 rows the old KPI loop added up
		f.disbursement(t, 1_000, "2026-12-01", "draft", "", "")
	}
	f.disbursement(t, 50_000, "2026-09-01", "confirmed", "confirmed_at", "2026-09-05")
	vendor := f.disbursement(t, 7_000, "2026-12-01", "draft", "", "")
	_, err := f.db.Exec(`UPDATE financial.disbursement SET payee_type = 'vendor' WHERE id = $1`, vendor.String())
	require.NoError(t, err)

	rows, err := repo.Summarize(ctx, financialDomain.DisbursementFilters{}, f.tenantID)
	require.NoError(t, err)
	got := map[string]int64{}
	for _, r := range rows {
		got[r.Status+"/"+r.PayeeType] = r.Total
		if r.Status == "draft" && r.PayeeType == "owner" {
			assert.Equal(t, int64(105), r.Count)
		}
	}
	assert.Equal(t, map[string]int64{"draft/owner": 105_000, "draft/vendor": 7_000, "confirmed/owner": 50_000}, got)

	owners := financialDomain.PayeeType("owner")
	from, to := fundsDay("2026-09-01"), fundsEndOfDay("2026-09-30")
	rows, err = repo.Summarize(ctx, financialDomain.DisbursementFilters{PayeeType: &owners, LeftFrom: &from, LeftTo: &to}, f.tenantID)
	require.NoError(t, err)
	require.Len(t, rows, 1, "the same filters as the list: one owner payout left in September")
	assert.Equal(t, int64(50_000), rows[0].Total)
}

func TestExpenseList_PaidPeriod(t *testing.T) {
	f := newFundsFixture(t)
	ctx := context.Background()
	bill := func(status, paid string) {
		var paidDate any
		if paid != "" {
			paidDate = paid
		}
		_, err := f.db.Exec(`INSERT INTO financial.expenses
			(tenant_id, category, description, amount, total_amount, bearer_type, status, incurred_date, paid_date, created_by)
			VALUES ($1, 'maintenance', 'Plomberie', '{"amount": 85000, "currency": "XOF"}', '{"amount": 85000, "currency": "XOF"}',
			 'owner', $2, '2026-09-01', $3, $4)`, f.tenantID.String(), status, paidDate, f.actorID.String())
		require.NoError(t, err)
	}
	bill("paid", "2026-09-10")
	bill("paid", "2026-10-02")
	bill("approved", "")
	t.Cleanup(func() { dbExec(f.db, "DELETE FROM financial.expenses WHERE tenant_id = ?", f.tenantID.String()) })

	paid := financialDomain.ExpenseStatusPaid
	from, to := fundsDay("2026-09-01"), fundsDay("2026-09-30")
	items, total, err := financialRepos.NewExpenseRepository(sharedPilotPool).List(ctx, f.tenantID,
		financialDomain.ExpenseFilter{Status: &paid, PaidFrom: &from, PaidTo: &to}, 1, 20)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, items, 1)
	require.NotNil(t, items[0].PaidDate)
	assert.Equal(t, "2026-09-10", items[0].PaidDate.Format("2006-01-02"))

	repo := financialRepos.NewExpenseRepository(sharedPilotPool).(*financialRepos.ExpenseRepository)
	n, sum, currency, err := repo.Summarize(ctx, f.tenantID, financialDomain.ExpenseFilter{Status: &paid})
	require.NoError(t, err)
	assert.Equal(t, int64(2), n)
	assert.Equal(t, int64(170_000), sum)
	assert.Equal(t, "XOF", currency)
	n, sum, _, err = repo.Summarize(ctx, f.tenantID, financialDomain.ExpenseFilter{Status: &paid, PaidFrom: &from, PaidTo: &to})
	require.NoError(t, err)
	assert.Equal(t, int64(1), n, "the same filters as the list")
	assert.Equal(t, int64(85_000), sum)
}
