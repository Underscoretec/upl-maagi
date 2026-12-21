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

// The rules migration that adds renter withholding at source (property tax redesign §6.2): Up adds the
// catalog entry and the rule sets carry the rule; Down removes the entry and restores the previous rule
// sets.
func TestTaxRulesCIRentWithholdingMigration_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const generated, previous = int64(20261220065213), int64(20261219181041)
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

	state := func() (entry bool, companyRate sql.NullInt64, catalog int) {
		require.NoError(t, db.QueryRowContext(ctx, `
			SELECT EXISTS (SELECT 1 FROM jsonb_array_elements(config->'tax'->'rules_catalog') e WHERE e->>'id' = 'ci.withholding.rent_at_source.v1'),
			       (SELECT (r->'rent_withholding'->'rate_bps_by_rate_category'->>'legal_entity')::bigint FROM jsonb_array_elements(config->'tax'->'rule_sets') r WHERE r->>'id' = 'ci-2026'),
			       jsonb_array_length(config->'tax'->'rules_catalog')
			FROM config.country_profiles WHERE scope_level = 'country' AND country_code = 'CI'`).Scan(&entry, &companyRate, &catalog))
		return entry, companyRate, catalog
	}

	entry, rate, n := state()
	assert.True(t, entry)
	assert.Equal(t, int64(1500), rate.Int64, "a company owner's rent is withheld at 15%")

	require.NoError(t, migrator.DownTo(previous), "down")
	entry, rate, n2 := state()
	assert.False(t, entry, "the entry is removed")
	assert.False(t, rate.Valid, "the previous rule sets are back")
	assert.Less(t, n2, n, "the catalog shrinks (later rules migrations roll back too)")

	require.NoError(t, migrator.Up(), "up again")
	entry, rate, n3 := state()
	assert.True(t, entry)
	assert.Equal(t, int64(1500), rate.Int64)
	assert.Equal(t, n, n3, "running Up again adds nothing twice")
}
