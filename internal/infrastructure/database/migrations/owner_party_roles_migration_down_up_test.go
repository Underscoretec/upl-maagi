//go:build integration

package migrations

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"

	appdb "maagi/internal/infrastructure/database"
)

// The owner representatives migration: Up creates owner.party_roles and turns each manager_name into the
// primary legal representative and contact of an organisation, the contact of a natural person; Down drops
// the table; Up again backfills once.
func TestOwnerPartyRolesMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const generated, previous = int64(20261220153757), int64(20261220150716)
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

	require.NoError(t, migrator.DownTo(previous))
	tenant := uuid.NewString()
	owner := func(ownerType, first, last, company, manager, managerTitle string) string {
		id := uuid.NewString()
		_, err := db.ExecContext(ctx, `INSERT INTO owner.owners (id, tenant_id, owner_type, first_name, last_name, company_name, manager_name, manager_salutation, email, created_by)
			VALUES ($1::uuid, $2::uuid, $3, NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, ''), NULLIF($8, ''), $1::text || '@x.test', $2::uuid)`,
			id, tenant, ownerType, first, last, company, manager, managerTitle)
		require.NoError(t, err)
		return id
	}
	sci := owner("company", "", "", "SCI Les Palmiers", "Jean Kouassi", "mr")
	person := owner("individual", "Awa", "Koné", "", "Paul Yao", "")
	plain := owner("company", "", "", "SARL Sans Gérant", "", "")

	roles := func(id string) map[string]string {
		rows, err := db.QueryContext(ctx, `SELECT role, full_name || '|' || COALESCE(salutation, '') || '|' || is_primary::text FROM owner.party_roles WHERE owner_id = $1::uuid`, id)
		require.NoError(t, err)
		defer rows.Close()
		out := map[string]string{}
		for rows.Next() {
			var role, v string
			require.NoError(t, rows.Scan(&role, &v))
			out[role] = v
		}
		return out
	}

	require.NoError(t, migrator.Up())
	assert.Equal(t, map[string]string{"legal_representative": "Jean Kouassi|mr|true", "contact": "Jean Kouassi|mr|true"}, roles(sci))
	assert.Equal(t, map[string]string{"contact": "Paul Yao||true"}, roles(person), "a person's designated contact")
	assert.Empty(t, roles(plain), "no manager, no representative")

	require.NoError(t, migrator.DownTo(previous), "down")
	var exists bool
	require.NoError(t, db.QueryRowContext(ctx, `SELECT to_regclass('owner.party_roles') IS NOT NULL`).Scan(&exists))
	assert.False(t, exists)

	require.NoError(t, migrator.Up(), "up again")
	assert.Len(t, roles(sci), 2, "backfilled once")
}
