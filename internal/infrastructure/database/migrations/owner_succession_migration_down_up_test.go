//go:build integration

package migrations

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"

	appdb "maagi/internal/infrastructure/database"
)

// The succession migrations: Up adds the succession owner category (and the CI pack option) and
// owner.succession_cases; Down removes them; Up again works.
func TestOwnerSuccessionMigrations_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const generated, previous = int64(20261220170812), int64(20261220161848)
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
		require.NoError(t, db.QueryRowContext(ctx, `SELECT to_regclass('owner.succession_cases') IS NOT NULL`).Scan(&ok))
		return ok
	}
	accepts := func() bool {
		var def string
		require.NoError(t, db.QueryRowContext(ctx, `SELECT pg_get_constraintdef(oid) FROM pg_constraint
			WHERE conrelid = 'owner.owners'::regclass AND conname = 'owners_owner_type_check'`).Scan(&def))
		return strings.Contains(def, "succession")
	}
	assert.True(t, table())
	assert.True(t, accepts(), "the owner type accepts succession")
	require.NoError(t, migrator.DownTo(previous), "down")
	assert.False(t, table())
	assert.False(t, accepts())
	require.NoError(t, migrator.Up(), "up again")
	assert.True(t, table())
	assert.True(t, accepts())
}
