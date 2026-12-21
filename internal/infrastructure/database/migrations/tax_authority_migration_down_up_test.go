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

// The tax authority migration (property tax P0.2b) adds Côte d'Ivoire's authority to the pack, renames the
// DGI-named columns and gives tax-file notices a neutral title; its down section undoes all three.
func TestTaxAuthorityMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const authority, previous = int64(20261219165822), int64(20261219161932)
	const beforeRules = int64(20261213180537)
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, authority)

	// The migrations ran before any pack row existed: add Côte d'Ivoire's pack and replay them.
	require.NoError(t, migrator.DownTo(beforeRules))
	_, err = db.ExecContext(ctx, `
		INSERT INTO config.country_profiles (scope_level, region, country_code, currency, legal_system, language, config)
		VALUES ('country', 'west_africa', 'CI', 'XOF', 'civil_law', 'fr', '{"tax": {"tax_rates": {"default": null}}}')`)
	require.NoError(t, err)
	require.NoError(t, migrator.Up())

	column := func(table, name string) bool {
		var n int
		require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM information_schema.columns
			WHERE table_schema = 'tax' AND table_name = $1 AND column_name = $2`, table, name).Scan(&n))
		return n == 1
	}
	short := func() string {
		var v sql.NullString
		require.NoError(t, db.QueryRowContext(ctx, `SELECT config->'tax'->'authority'->'short_name'->>'en'
			FROM config.country_profiles WHERE scope_level = 'country' AND country_code = 'CI'`).Scan(&v))
		return v.String
	}

	assert.Equal(t, "DGI", short())
	assert.True(t, column("property_fiscal_profiles", "authority_fiscal_reference"))
	assert.True(t, column("taxable_assets", "authority_reference"))

	require.NoError(t, migrator.DownTo(previous), "down")
	assert.Equal(t, "", short(), "the authority is removed")
	assert.True(t, column("property_fiscal_profiles", "dgi_fiscal_reference"))
	assert.True(t, column("taxable_assets", "dgi_reference"))

	// A tax-file notice titled the old way gets the neutral title, and back.
	tenant, year, asset, dossier, notice := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for _, stmt := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tax.fiscal_years (id, tenant_id, country_code, fiscal_year, rule_set_id) VALUES ($1, $2, 'CI', 2027, 'ci-2027')`, []any{year, tenant}},
		{`INSERT INTO tax.taxable_assets (id, tenant_id, kind, label, dgi_reference) VALUES ($1, $2, 'parcel', 'Villa', 'REF-1')`, []any{asset, tenant}},
		{`INSERT INTO tax.annual_dossiers (id, tenant_id, fiscal_year_id, taxable_asset_id, taxpayer_owner_id, currency) VALUES ($1, $2, $3, $4, $5, 'XOF')`,
			[]any{dossier, tenant, year, asset, uuid.New()}},
		{`INSERT INTO tax.tax_notices (id, tenant_id, tax_account_id, dossier_id, notice_number, status, issue_date, title, created_by, currency)
		  VALUES ($1, $2, $3, $4, 'AV-9', 'recorded', '2027-02-10', 'DGI notice AV-9', $5, 'XOF')`, []any{notice, tenant, uuid.New(), dossier, uuid.New()}},
	} {
		_, err := db.ExecContext(ctx, stmt.sql, stmt.args...)
		require.NoError(t, err, stmt.sql)
	}

	require.NoError(t, migrator.Up(), "up again")
	var title, ref string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT title FROM tax.tax_notices WHERE id = $1`, notice).Scan(&title))
	assert.Equal(t, "AV-9", title)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT authority_reference FROM tax.taxable_assets WHERE id = $1`, asset).Scan(&ref))
	assert.Equal(t, "REF-1", ref, "the value survives the rename")
	assert.Equal(t, "DGI", short())

	require.NoError(t, migrator.DownTo(previous), "down again")
	require.NoError(t, db.QueryRowContext(ctx, `SELECT title FROM tax.tax_notices WHERE id = $1`, notice).Scan(&title))
	assert.Equal(t, "DGI notice AV-9", title)
	require.NoError(t, migrator.Up(), "up a last time")
}
