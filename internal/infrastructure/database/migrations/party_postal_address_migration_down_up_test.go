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

// The postal address migration: Up adds owner.owners.postal_address and rental.renters.postal_address;
// Down removes them; Up again works.
func TestPartyPostalAddressMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const generated, previous = int64(20261220174532), int64(20261220174454)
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

	columns := func() int {
		var n int
		require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM information_schema.columns
			WHERE column_name = 'postal_address' AND ((table_schema = 'owner' AND table_name = 'owners')
			OR (table_schema = 'rental' AND table_name = 'renters'))`).Scan(&n))
		return n
	}
	assert.Equal(t, 2, columns())
	require.NoError(t, migrator.DownTo(previous), "down")
	assert.Equal(t, 0, columns())
	require.NoError(t, migrator.Up(), "up again")
	assert.Equal(t, 2, columns())
}
