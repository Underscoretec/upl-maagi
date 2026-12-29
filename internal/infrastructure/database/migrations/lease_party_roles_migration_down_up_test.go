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

// The lease party roles migration: Up lets a party be a named person (no renter) and adds the new roles;
// Down removes person parties and new roles and puts the old shape back; Up again works.
func TestLeasePartyRolesMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const generated, previous = int64(20261220155507), int64(20261220153757)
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

	column := func(name string) bool {
		var ok bool
		require.NoError(t, db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.columns
			WHERE table_schema = 'rental' AND table_name = 'lease_parties' AND column_name = $1)`, name).Scan(&ok))
		return ok
	}
	nullable := func() string {
		var v string
		require.NoError(t, db.QueryRowContext(ctx, `SELECT is_nullable FROM information_schema.columns
			WHERE table_schema = 'rental' AND table_name = 'lease_parties' AND column_name = 'renter_id'`).Scan(&v))
		return v
	}
	assert.True(t, column("full_name"))
	assert.Equal(t, "YES", nullable(), "a named person party has no renter")

	require.NoError(t, migrator.DownTo(previous), "down")
	assert.False(t, column("full_name"))
	assert.Equal(t, "NO", nullable())

	require.NoError(t, migrator.Up(), "up again")
	assert.True(t, column("email"))
}
