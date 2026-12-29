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

// The rules migration that gives an SCI letting its own property the individual withholding rate: Up adds
// the SCI subcategories of the company category and the rule's subcategory mapping; Down removes both
// catalog entries and restores the previous rule sets.
func TestTaxRulesCISCIWithholdingRateMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const generated, previous = int64(20261220114224), int64(20261220091032)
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
	require.GreaterOrEqual(t, version, generated)

	// The migrations ran before any pack row existed: add Côte d'Ivoire's pack and replay them.
	require.NoError(t, migrator.DownTo(beforeRules))
	_, err = db.ExecContext(ctx, `
		INSERT INTO config.country_profiles (scope_level, region, country_code, currency, legal_system, language, config)
		VALUES ('country', 'west_africa', 'CI', 'XOF', 'civil_law', 'fr', '{"tax": {"tax_rates": {"default": null}}}')`)
	require.NoError(t, err)
	require.NoError(t, migrator.Up())

	state := func() (sciRate sql.NullString, subcategories int, catalog int) {
		require.NoError(t, db.QueryRowContext(ctx, `
			SELECT (SELECT r->'rent_withholding'->'rate_category_by_subcategory'->>'sci_location' FROM jsonb_array_elements(config->'tax'->'rule_sets') r WHERE r->>'id' = 'ci-2026'),
			       (SELECT COALESCE(jsonb_array_length(c->'subcategories'), 0) FROM jsonb_array_elements(config->'tax'->'rule_sets') r,
			               jsonb_array_elements(r->'taxpayer_categories') c WHERE r->>'id' = 'ci-2026' AND c->>'code' = 'legal_entity'),
			       jsonb_array_length(config->'tax'->'rules_catalog')
			FROM config.country_profiles WHERE scope_level = 'country' AND country_code = 'CI'`).Scan(&sciRate, &subcategories, &catalog))
		return sciRate, subcategories, catalog
	}

	rate, subs, n := state()
	assert.Equal(t, "individual", rate.String, "an SCI letting its own property pays the individual rate")
	assert.Equal(t, 4, subs, "the company category lists the four kinds of SCI")

	require.NoError(t, migrator.DownTo(previous), "down")
	rate, subs, n2 := state()
	assert.False(t, rate.Valid, "the previous rule sets are back")
	assert.Equal(t, 0, subs)
	assert.LessOrEqual(t, n2, n-2, "both catalog entries are removed (later rules migrations roll back too)")

	require.NoError(t, migrator.Up(), "up again")
	rate, subs, n3 := state()
	assert.Equal(t, "individual", rate.String)
	assert.Equal(t, 4, subs)
	assert.Equal(t, n, n3, "running Up again adds nothing twice")
}
