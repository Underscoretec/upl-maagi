//go:build integration

package migrations

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"

	appdb "maagi/internal/infrastructure/database"
)

// Property tax redesign P0.4d: the receipt tables go up with forced row-level security, grants and their
// constraints, the allocation's duplicated receipt columns give way to receipt_id, and everything comes down
// cleanly and goes up again.
func TestTaxReceiptsMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const receipts, previous = int64(20261222171937), int64(20261222134011)
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, receipts)

	tables := []string{"tax_receipts", "tax_receipt_lines"}
	exists := func(table string) bool {
		var n int
		require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM pg_tables WHERE schemaname = 'tax' AND tablename = $1`, table).Scan(&n))
		return n == 1
	}
	column := func(table, name string) bool {
		var n int
		require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = $1 AND column_name = $2`, table, name).Scan(&n))
		return n == 1
	}
	for _, table := range tables {
		require.True(t, exists(table), table)
		var rls, forced bool
		require.NoError(t, db.QueryRowContext(ctx, `SELECT relrowsecurity, relforcerowsecurity FROM pg_class WHERE oid = ('tax.' || $1)::regclass`, table).Scan(&rls, &forced))
		assert.True(t, rls, table)
		assert.True(t, forced, "FORCE ROW LEVEL SECURITY on "+table)
		var policy string
		require.NoError(t, db.QueryRowContext(ctx, `SELECT pg_get_expr(polqual, polrelid) FROM pg_policy WHERE polrelid = ('tax.' || $1)::regclass AND polname = 'tenant_isolation'`, table).Scan(&policy))
		assert.Contains(t, policy, "current_tenant()")
		for role, priv := range map[string]string{"app_user": "INSERT", "app_readonly": "SELECT"} {
			var ok bool
			if err := db.QueryRowContext(ctx, `SELECT has_table_privilege($1, 'tax.' || $2, $3)`, role, table, priv).Scan(&ok); err == nil {
				assert.True(t, ok, "%s has %s on %s", role, priv, table)
			}
		}
	}
	assert.True(t, column("tax_payment_allocations", "receipt_id"))
	assert.True(t, column("tax_payments", "receipt_id"))
	for _, c := range []string{"receipt_number", "receipt_date", "receipt_document_id", "receipt_verified_by", "receipt_verified_at"} {
		assert.False(t, column("tax_payment_allocations", c), c+" gives way to the receipt record")
	}
	assert.True(t, column("tax_payment_allocations", "receipt_status"), "the status every screen reads stays")
	var check string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT pg_get_constraintdef(oid) FROM pg_constraint WHERE conname = 'tax_receipt_lines_one_payment'`).Scan(&check))
	assert.Contains(t, check, "allocation_id IS NULL")
	var unique string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT indexdef FROM pg_indexes WHERE schemaname = 'tax' AND indexname = 'tax_receipts_number_unique'`).Scan(&unique))
	assert.Contains(t, unique, "accounting_post")

	require.NoError(t, migrator.DownTo(previous), "down: the tables and columns go")
	for _, table := range tables {
		assert.False(t, exists(table), table)
	}
	assert.False(t, column("tax_payments", "receipt_id"))
	assert.False(t, column("tax_payment_allocations", "receipt_id"))
	assert.True(t, column("tax_payment_allocations", "receipt_number"))
	require.NoError(t, migrator.Up(), "up again")
	for _, table := range tables {
		assert.True(t, exists(table), table)
	}
	assert.False(t, column("tax_payment_allocations", "receipt_number"))
}
