//go:build integration

package migrations

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"

	appdb "maagi/internal/infrastructure/database"
)

// Property tax redesign P0.4a: going up turns each paid tax expense into the payment row of its instalment (the
// amount already added from it keeps counting once paid amounts are recomputed), allows payments without a
// property and plan records of kind payment; going down removes what the old shape cannot hold.
func TestTaxInstallmentPaidFromPaymentsMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const records, previous = int64(20261221232550), int64(20261221224221)
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, records)

	require.NoError(t, migrator.DownTo(previous), "down to incremented paid amounts")

	tenant, account, inst, expense, user := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for _, stmt := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tax.property_tax_accounts (id, tenant_id, owner_id) VALUES ($1, $2, $3)`, []any{account, tenant, uuid.New()}},
		{`INSERT INTO tax.tax_installments (id, tenant_id, tax_account_id, installment_number, due_date, tax_year, created_by,
		    amount, paid_amount, payment_status)
		  VALUES ($1, $2, $3, 2, '2026-06-15', 2026, $4, '{"amount": 500000, "currency": "XOF"}', '{"amount": 500000, "currency": "XOF"}', 'paid')`,
			[]any{inst, tenant, account, user}},
		{`INSERT INTO financial.expenses (id, tenant_id, category, description, amount, total_amount, bearer_type, incurred_date,
		    created_by, source_type, source_id, status, paid_date)
		  VALUES ($1, $2, 'property_tax', 'Property tax Q2', '{"amount": 500000, "currency": "XOF"}', '{"amount": 500000, "currency": "XOF"}',
		    'owner', '2026-06-01', $3, 'tax', $4, 'paid', '2026-06-10')`, []any{expense, tenant, user, inst}},
	} {
		_, err := db.ExecContext(ctx, stmt.sql, stmt.args...)
		require.NoError(t, err, stmt.sql)
	}

	require.NoError(t, migrator.Up(), "up: the paid expense becomes the instalment's payment")
	var payments int
	var amount int64
	var reference string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*), COALESCE(SUM(payment_amount_amount), 0), COALESCE(MAX(payment_reference), '')
		FROM tax.tax_payments WHERE installment_id = $1`, inst).Scan(&payments, &amount, &reference))
	assert.Equal(t, 1, payments)
	assert.Equal(t, int64(500000), amount)
	assert.Equal(t, "expense:"+expense.String(), reference)

	_, err = db.ExecContext(ctx, `INSERT INTO tax.funding_plan_set_asides (tenant_id, plan_id, version_id, owner_id, kind, period_start,
		fiscal_year, amount, currency) VALUES ($1, $2, $3, $4, 'payment', '2026-06-01', 2026, 1, 'XOF')`,
		tenant, uuid.New(), uuid.New(), uuid.New())
	require.Error(t, err, "plan and version must exist (foreign keys) — the kind itself is accepted")
	assert.NotContains(t, err.Error(), "funding_plan_set_asides_kind_check")

	require.NoError(t, migrator.DownTo(previous), "down: expense payment rows removed, property required again")
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM tax.tax_payments WHERE tenant_id = $1`, tenant).Scan(&payments))
	assert.Equal(t, 0, payments)
	require.NoError(t, migrator.Up())
}
