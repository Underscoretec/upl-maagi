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

// The renter representatives migration: Up creates rental.renter_party_roles; Down drops it; Up again works.
func TestRenterPartyRolesMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const generated, previous = int64(20261220161848), int64(20261220155507)
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, generated)

	table := func() bool {
		var ok bool
		require.NoError(t, db.QueryRowContext(ctx, `SELECT to_regclass('rental.renter_party_roles') IS NOT NULL`).Scan(&ok))
		return ok
	}
	assert.True(t, table())
	require.NoError(t, migrator.DownTo(previous), "down")
	assert.False(t, table())
	require.NoError(t, migrator.Up(), "up again")
	assert.True(t, table())
}
