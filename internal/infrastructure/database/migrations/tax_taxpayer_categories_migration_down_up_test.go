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

// The taxpayer categories migration (property tax P0.2b) moves Côte d'Ivoire's categories into the pack,
// drops the database checks and renames the DGE/DME sector; its down section restores the checks, the
// column and the previous rule sets.
func TestTaxTaxpayerCategoriesMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const categories, previous = int64(20261219161932), int64(20261219105831)
	const beforeRules = int64(20261213180537) // before the pack received its rules (20261214001632)
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, categories)

	// The migrations ran before any pack row existed (the seeder comes later): add Côte d'Ivoire's pack as
	// the seeder leaves it, and replay the rules migrations so they find it.
	require.NoError(t, migrator.DownTo(beforeRules))
	_, err = db.ExecContext(ctx, `
		INSERT INTO config.country_profiles (scope_level, region, country_code, currency, legal_system, language, config)
		VALUES ('country', 'west_africa', 'CI', 'XOF', 'civil_law', 'fr', '{"tax": {"tax_rates": {"default": null}}}')`)
	require.NoError(t, err)
	require.NoError(t, migrator.Up())

	column := func(name string) bool {
		var n int
		require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM information_schema.columns
			WHERE table_schema = 'tax' AND table_name = 'property_tax_accounts' AND column_name = $1`, name).Scan(&n))
		return n == 1
	}
	checks := func() int {
		var n int
		require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM pg_constraint WHERE conname IN
			('property_tax_accounts_taxpayer_type_check', 'property_tax_accounts_dge_dme_sector_check')`).Scan(&n))
		return n
	}
	pack := func() (entry bool, withCategories, withOldField int) {
		require.NoError(t, db.QueryRowContext(ctx, `
			SELECT EXISTS (SELECT 1 FROM jsonb_array_elements(config->'tax'->'rules_catalog') e WHERE e->>'id' = 'ci.taxpayer.categories.v1'),
			       (SELECT count(*) FROM jsonb_array_elements(config->'tax'->'rule_sets') r WHERE jsonb_array_length(r->'taxpayer_categories') = 5),
			       (SELECT count(*) FROM jsonb_array_elements(config->'tax'->'rule_sets') r WHERE r->'calendar' ? 'dge_dme_without_sector')
			FROM config.country_profiles WHERE scope_level = 'country' AND country_code = 'CI'`).Scan(&entry, &withCategories, &withOldField))
		return
	}

	// Up (as migrated): the pack has the categories, the database lists none.
	entry, withCats, withOld := pack()
	assert.True(t, entry)
	assert.Equal(t, 3, withCats, "every yearly rule set carries the categories")
	assert.Equal(t, 0, withOld)
	assert.True(t, column("taxpayer_subcategory"))
	assert.Equal(t, 0, checks())

	require.NoError(t, migrator.DownTo(previous), "down")
	entry, withCats, withOld = pack()
	assert.False(t, entry, "the catalog entry is removed")
	assert.Equal(t, 0, withCats)
	assert.Equal(t, 3, withOld, "the previous rule sets are back")
	assert.True(t, column("dge_dme_sector"))
	assert.Equal(t, 2, checks())

	tenant, large, other := uuid.New(), uuid.New(), uuid.New()
	_, err = db.ExecContext(ctx, `INSERT INTO tax.property_tax_accounts (id, tenant_id, owner_id, jurisdiction_code, taxpayer_type, dge_dme_sector)
		VALUES ($1, $2, $3, 'CI', 'large_enterprise', 'services')`, large, tenant, uuid.New())
	require.NoError(t, err)

	require.NoError(t, migrator.Up(), "up: the sector becomes the subcategory")
	var sub string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT taxpayer_subcategory FROM tax.property_tax_accounts WHERE id = $1`, large).Scan(&sub))
	assert.Equal(t, "services", sub)
	_, err = db.ExecContext(ctx, `INSERT INTO tax.property_tax_accounts (id, tenant_id, owner_id, jurisdiction_code, taxpayer_type, taxpayer_subcategory)
		VALUES ($1, $2, $3, 'XX', 'corporation', 'bank')`, other, tenant, uuid.New())
	require.NoError(t, err, "another country's codes are accepted by the database")

	require.NoError(t, migrator.DownTo(previous), "down again")
	var typ, sector sql.NullString
	require.NoError(t, db.QueryRowContext(ctx, `SELECT taxpayer_type, dge_dme_sector FROM tax.property_tax_accounts WHERE id = $1`, other).Scan(&typ, &sector))
	assert.False(t, typ.Valid, "values the old checks refuse become unknown")
	assert.False(t, sector.Valid)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT dge_dme_sector FROM tax.property_tax_accounts WHERE id = $1`, large).Scan(&sector))
	assert.Equal(t, "services", sector.String)

	require.NoError(t, migrator.Up(), "up again")
}
