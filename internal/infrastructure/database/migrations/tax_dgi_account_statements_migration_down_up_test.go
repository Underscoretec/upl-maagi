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

// Property tax redesign P0.4f: the DGI account statement tables go up with forced row-level security and grants, the
// payment columns and the in_progress status are added, and everything comes down cleanly and goes up again.
func TestTaxDgiAccountStatementsMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const statements, previous = int64(20261222121643), int64(20261222090433)
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, statements)

	tables := []string{"dgi_account_statements", "dgi_account_statement_rows"}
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
	for _, c := range [][2]string{{"tax_payments", "source"}, {"tax_payments", "dossier_id"}, {"tax_payments", "payment_group_id"}, {"tax_payments", "receipt_status"},
		{"tax_installments", "kind"}, {"tax_notices", "accounting_post"}} {
		assert.True(t, column(c[0], c[1]), c[0]+"."+c[1])
	}
	var check string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT pg_get_constraintdef(oid) FROM pg_constraint WHERE conname = 'tax_payments_status_check'`).Scan(&check))
	assert.Contains(t, check, "in_progress")

	require.NoError(t, migrator.DownTo(previous), "down: the tables and columns go")
	for _, table := range tables {
		assert.False(t, exists(table), table)
	}
	assert.False(t, column("tax_payments", "source"))
	assert.False(t, column("tax_notices", "accounting_post"))
	require.NoError(t, migrator.Up(), "up again")
	for _, table := range tables {
		assert.True(t, exists(table), table)
	}
	assert.True(t, column("tax_notices", "accounting_post"))
}
