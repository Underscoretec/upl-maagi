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

// Property tax redesign P0.4d, R7: the owner tax notice log goes up with forced row-level security, grants and the
// one-message-per-owner-subject-channel key, and everything comes down cleanly and goes up again.
func TestTaxOwnerTaxNoticesMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const notices, previous = int64(20261222174746), int64(20261222171937)
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, notices)

	exists := func() bool {
		var n int
		require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM pg_tables WHERE schemaname = 'tax' AND tablename = 'owner_tax_notices'`).Scan(&n))
		return n == 1
	}
	require.True(t, exists())
	var rls, forced bool
	require.NoError(t, db.QueryRowContext(ctx, `SELECT relrowsecurity, relforcerowsecurity FROM pg_class WHERE oid = 'tax.owner_tax_notices'::regclass`).Scan(&rls, &forced))
	assert.True(t, rls)
	assert.True(t, forced, "FORCE ROW LEVEL SECURITY")
	var policy string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT pg_get_expr(polqual, polrelid) FROM pg_policy WHERE polrelid = 'tax.owner_tax_notices'::regclass AND polname = 'tenant_isolation'`).Scan(&policy))
	assert.Contains(t, policy, "current_tenant()")
	for role, priv := range map[string]string{"app_user": "INSERT", "app_readonly": "SELECT"} {
		var ok bool
		if err := db.QueryRowContext(ctx, `SELECT has_table_privilege($1, 'tax.owner_tax_notices', $2)`, role, priv).Scan(&ok); err == nil {
			assert.True(t, ok, "%s has %s", role, priv)
		}
	}
	var unique string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT pg_get_constraintdef(oid) FROM pg_constraint WHERE conrelid = 'tax.owner_tax_notices'::regclass AND contype = 'u'`).Scan(&unique))
	assert.Contains(t, unique, "tenant_id, kind, owner_id, subject_id, channel")

	require.NoError(t, migrator.DownTo(previous), "down: the table goes")
	assert.False(t, exists())
	require.NoError(t, migrator.Up(), "up again")
	assert.True(t, exists())
}
