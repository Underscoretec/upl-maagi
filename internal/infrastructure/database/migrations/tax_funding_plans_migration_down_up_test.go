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

// The funding plan migration and the owner tax reserve bucket migration (property tax redesign P0.3) must roll
// back and apply again cleanly, including the tax:plan_propose permission.
func TestTaxFundingPlansMigrations_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const plans, previous = int64(20261219085129), int64(20261219084249)
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, plans)

	present := func() (tables, bucketCols, perms int) {
		require.NoError(t, db.QueryRowContext(ctx, `
			SELECT (SELECT count(*) FROM information_schema.tables WHERE table_schema = 'tax'
			          AND table_name IN ('funding_plans', 'funding_plan_versions')),
			       (SELECT count(*) FROM information_schema.columns WHERE table_schema = 'financial'
			          AND table_name = 'ledger_entries' AND column_name = 'owner_bucket'),
			       (SELECT count(*) FROM identity.permissions WHERE slug = 'tax:plan_propose')`).Scan(&tables, &bucketCols, &perms))
		return
	}
	tables, cols, perms := present()
	assert.Equal(t, 2, tables)
	assert.Equal(t, 1, cols)
	assert.Equal(t, 1, perms)

	require.NoError(t, migrator.DownTo(previous), "down")
	tables, cols, perms = present()
	assert.Equal(t, 0, tables)
	assert.Equal(t, 0, cols)
	assert.Equal(t, 0, perms)

	require.NoError(t, migrator.Up(), "up again")
	tables, cols, perms = present()
	assert.Equal(t, 2, tables)
	assert.Equal(t, 1, cols)
	assert.Equal(t, 1, perms)
}
