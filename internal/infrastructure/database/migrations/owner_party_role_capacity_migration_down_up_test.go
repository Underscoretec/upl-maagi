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

// The capacity migration: Up adds owner.party_roles.capacity; Down removes it; Up again works.
func TestOwnerPartyRoleCapacityMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const generated, previous = int64(20261220182555), int64(20261220182524)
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

	column := func() bool {
		var ok bool
		require.NoError(t, db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.columns
			WHERE table_schema = 'owner' AND table_name = 'party_roles' AND column_name = 'capacity')`).Scan(&ok))
		return ok
	}
	assert.True(t, column())
	require.NoError(t, migrator.DownTo(previous), "down")
	assert.False(t, column())
	require.NoError(t, migrator.Up(), "up again")
	assert.True(t, column())
}
