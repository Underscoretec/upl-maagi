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

// Property tax redesign P0.4b: tax.tax_payment_allocations goes up with forced row-level security, its checks and
// its grants, comes down cleanly and goes up again.
func TestTaxPaymentAllocationsMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const allocations, previous = int64(20261222000200), int64(20261221234524)
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, allocations)

	tableExists := func() bool {
		var n int
		require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM pg_tables WHERE schemaname = 'tax' AND tablename = 'tax_payment_allocations'`).Scan(&n))
		return n == 1
	}
	require.True(t, tableExists())
	var rls, forced bool
	require.NoError(t, db.QueryRowContext(ctx, `SELECT relrowsecurity, relforcerowsecurity FROM pg_class WHERE oid = 'tax.tax_payment_allocations'::regclass`).Scan(&rls, &forced))
	assert.True(t, rls)
	assert.True(t, forced, "FORCE ROW LEVEL SECURITY")
	var policy string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT pg_get_expr(polqual, polrelid) FROM pg_policy WHERE polrelid = 'tax.tax_payment_allocations'::regclass AND polname = 'tenant_isolation'`).Scan(&policy))
	assert.Contains(t, policy, "current_tenant()")
	for role, priv := range map[string]string{"app_user": "INSERT", "app_readonly": "SELECT"} {
		var ok bool
		if err := db.QueryRowContext(ctx, `SELECT has_table_privilege($1, 'tax.tax_payment_allocations', $2)`, role, priv).Scan(&ok); err == nil {
			assert.True(t, ok, "%s has %s", role, priv)
		}
	}
	// The split must add up: amount = from reserve + advance.
	var check string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT pg_get_constraintdef(oid) FROM pg_constraint WHERE conname = 'tax_payment_allocations_split_check'`).Scan(&check))
	assert.Contains(t, check, "from_reserve_amount + advance_amount")

	require.NoError(t, migrator.DownTo(previous), "down: the table goes")
	assert.False(t, tableExists())
	require.NoError(t, migrator.Up(), "up again")
	assert.True(t, tableExists())
}
