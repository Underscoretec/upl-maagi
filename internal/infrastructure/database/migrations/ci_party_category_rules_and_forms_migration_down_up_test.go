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

// The Côte d'Ivoire pack changes of the shared party categories: the rules migration makes sole
// proprietors and the new organisation categories withhold and gives a sole proprietor owner the
// individual enterprise taxpayer category; the forms migration adds the owner and renter category schemas.
// Down removes both; Up again restores them once.
func TestCIPartyCategoryRulesAndFormsMigrations_DownThenUp(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	const forms, previous = int64(20261220120229), int64(20261220115722)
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
	require.GreaterOrEqual(t, version, forms)

	// The migrations ran before any pack row existed: add Côte d'Ivoire's pack and replay them.
	require.NoError(t, migrator.DownTo(beforeRules))
	_, err = db.ExecContext(ctx, `
		INSERT INTO config.country_profiles (scope_level, region, country_code, currency, legal_system, language, config)
		VALUES ('country', 'west_africa', 'CI', 'XOF', 'civil_law', 'fr', '{"tax": {"tax_rates": {"default": null}}}')`)
	require.NoError(t, err)
	require.NoError(t, migrator.Up())

	state := func() (soleWithholds, soleDefault, ngoWithholds, ownerForm, renterForm bool) {
		require.NoError(t, db.QueryRowContext(ctx, `
			WITH rs AS (SELECT r FROM config.country_profiles cp, jsonb_array_elements(cp.config->'tax'->'rule_sets') r
			            WHERE cp.scope_level = 'country' AND cp.country_code = 'CI' AND r->>'id' = 'ci-2026')
			SELECT COALESCE((SELECT r->'rent_withholding'->'renter_types' ? 'individual_enterprise' FROM rs), false),
			       COALESCE((SELECT c->'default_for_party_categories' ? 'individual_enterprise' FROM rs, jsonb_array_elements(r->'taxpayer_categories') c
			                 WHERE c->>'code' = 'individual_enterprise'), false),
			       COALESCE((SELECT r->'rent_withholding'->'renter_types' ? 'nonprofit' FROM rs), false),
			       (SELECT config->'ui_schemas' ? 'owner_category' FROM config.country_profiles WHERE scope_level = 'country' AND country_code = 'CI'),
			       (SELECT config->'ui_schemas' ? 'renter_category' FROM config.country_profiles WHERE scope_level = 'country' AND country_code = 'CI')`).
			Scan(&soleWithholds, &soleDefault, &ngoWithholds, &ownerForm, &renterForm))
		return
	}

	sole, def, ngo, ownerForm, renterForm := state()
	assert.True(t, sole, "a sole proprietor renter withholds")
	assert.True(t, def, "a sole proprietor owner defaults to Entreprise individuelle")
	assert.True(t, ngo, "an association / NGO renter withholds")
	assert.True(t, ownerForm)
	assert.True(t, renterForm)

	require.NoError(t, migrator.DownTo(previous), "down")
	sole, def, ngo, ownerForm, renterForm = state()
	assert.False(t, sole)
	assert.False(t, def)
	assert.False(t, ngo)
	assert.False(t, ownerForm)
	assert.False(t, renterForm)

	require.NoError(t, migrator.Up(), "up again")
	sole, def, ngo, ownerForm, renterForm = state()
	assert.True(t, sole && def && ngo && ownerForm && renterForm)
}
