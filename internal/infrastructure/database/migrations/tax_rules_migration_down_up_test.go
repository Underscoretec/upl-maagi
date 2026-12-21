//go:build integration

package migrations

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"

	appdb "maagi/internal/infrastructure/database"
)

// The property tax fiscal profiles migration (20261214001632) must roll back and apply again cleanly,
// including its country-pack merge, which Down removes and Up re-adds.
func TestTaxFiscalProfilesMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const taxMigration, previous = int64(20261214001632), int64(20261213180537)
	ctx := context.Background()
	container, dsn := startMigratedPostgres(ctx, t)
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	// A Côte d'Ivoire pack with a tax section, as the seeder leaves it before the rules arrive.
	_, err = db.ExecContext(ctx, `
		INSERT INTO config.country_profiles (scope_level, region, country_code, currency, legal_system, language, config)
		VALUES ('country', 'west_africa', 'CI', 'XOF', 'civil_law', 'fr', '{"tax": {"tax_rates": {"default": null}}}')`)
	require.NoError(t, err)

	migrator := appdb.NewGooseMigrator(db, nil)
	version, err := migrator.Version()
	require.NoError(t, err)
	require.GreaterOrEqual(t, version, taxMigration, "the tax migration is applied")

	present := func() (tables int, columns int, keys string) {
		require.NoError(t, db.QueryRowContext(ctx, `
			SELECT (SELECT count(*) FROM information_schema.tables WHERE table_schema = 'tax'
			          AND table_name IN ('property_fiscal_profiles', 'taxable_assets', 'taxable_asset_properties')),
			       (SELECT count(*) FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'property_tax_accounts'
			          AND column_name IN ('taxpayer_type', 'tax_regime', 'origin', 'dge_dme_sector', 'taxpayer_subcategory',
			                              'declaration_fee_policy', 'declaration_fee_discount_percent'))`).Scan(&tables, &columns))
		require.NoError(t, db.QueryRowContext(ctx, `
			SELECT concat_ws(',',
				CASE WHEN config->'tax' ? 'rules_catalog' THEN 'rules_catalog' END,
				CASE WHEN config->'tax' ? 'rules_context' THEN 'rules_context' END,
				CASE WHEN config->'tax' ? 'rule_sets' THEN 'rule_sets' END)
			FROM config.country_profiles WHERE scope_level = 'country' AND country_code = 'CI'`).Scan(&keys))
		return
	}

	// Up has already run (before the pack row existed): the schema is there, the pack keys are not.
	tables, columns, keys := present()
	assert.Equal(t, 3, tables)
	assert.Equal(t, 6, columns)
	assert.Equal(t, "", keys)

	// Down to the previous migration, then Up again: the merge now finds the pack and adds the rules.
	require.NoError(t, migrator.DownTo(previous), "down")
	tables, columns, keys = present()
	assert.Equal(t, 0, tables, "tables dropped")
	assert.Equal(t, 0, columns, "columns dropped")
	assert.Equal(t, "", keys)

	require.NoError(t, migrator.Up(), "up again")
	tables, columns, keys = present()
	assert.Equal(t, 3, tables)
	assert.Equal(t, 6, columns)
	assert.Equal(t, "rules_catalog,rules_context,rule_sets", keys)
	var catalog, sets int
	require.NoError(t, db.QueryRowContext(ctx, `
		SELECT jsonb_array_length(config->'tax'->'rules_catalog'), jsonb_array_length(config->'tax'->'rule_sets')
		FROM config.country_profiles WHERE country_code = 'CI'`).Scan(&catalog, &sets))
	assert.Equal(t, referenceCatalogSize(t, "CI"), catalog, "the migrations deliver the reference pack's whole catalog")
	assert.Equal(t, 3, sets)

	// A second Down removes the pack keys it added and leaves the rest of the pack alone.
	require.NoError(t, migrator.DownTo(previous), "down again")
	tables, _, keys = present()
	assert.Equal(t, 0, tables)
	assert.Equal(t, "", keys)
	var taxRates string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT config->'tax'->>'tax_rates' FROM config.country_profiles WHERE country_code = 'CI'`).Scan(&taxRates))
	assert.JSONEq(t, `{"default": null}`, taxRates)

	require.NoError(t, migrator.Up(), "up a last time")
	tables, columns, keys = present()
	assert.Equal(t, 3, tables)
	assert.Equal(t, 6, columns)
	assert.Equal(t, "rules_catalog,rules_context,rule_sets", keys)
}

// referenceCatalogSize is the number of catalog entries a country has in the reference pack.
func referenceCatalogSize(t *testing.T, country string) int {
	t.Helper()
	raw, err := os.ReadFile("../../../../configs/reference/country_profiles.json")
	require.NoError(t, err)
	var profiles []struct {
		CountryCode string `json:"country_code"`
		Config      struct {
			Tax struct {
				Catalog []json.RawMessage `json:"rules_catalog"`
			} `json:"tax"`
		} `json:"config"`
	}
	require.NoError(t, json.Unmarshal(raw, &profiles))
	for _, p := range profiles {
		if p.CountryCode == country {
			return len(p.Config.Tax.Catalog)
		}
	}
	t.Fatalf("no %s in the reference pack", country)
	return 0
}
