//go:build integration

package sharedcfg

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/infrastructure/database"
	repos "maagi/internal/shared/infrastructure/repositories"
)

// country_profile_equivalence_test.go — regulatory L1 cutover: the legacy tenant.regulatory_profiles
// reader is retired, so this is now a config-only resolution test over config.country_profiles
// (CountryProfileRepository.ResolveCountry). It proves the L1 reader resolves every seeded country —
// own country row (CI, FR) and region-default via membership (SN→WA, US/CA→NA) — and that a tax-only
// country with no region membership resolves with empty regulatory sub-trees.

func newCountryRepo(t *testing.T) *repos.CountryProfileRepository {
	t.Helper()
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err, "open pgx pool over migrated clone")
	t.Cleanup(pool.Close)
	return repos.NewCountryProfileRepository(pool)
}

func TestCountryProfiles_Resolution(t *testing.T) {
	country := newCountryRepo(t)
	ctx := context.Background()

	// Seeded countries spanning every resolution case: own country row (CI, FR), region default via
	// membership (SN→west_africa, US/CA→north_america).
	for _, code := range []string{"CI", "FR", "SN", "US", "CA"} {
		t.Run(code, func(t *testing.T) {
			p, err := country.ResolveCountry(ctx, code)
			require.NoError(t, err, "country_profiles ResolveCountry(%s)", code)
			require.NotNil(t, p)
			assert.NotEmpty(t, p.Region, "country %s: region", code)
			// A covered country must carry at least one regulatory sub-tree (workflows or defaults),
			// resolved from its own row and/or its region row.
			hasRegulatory := p.Config.Workflows != nil || len(p.Config.Defaults) > 0 || len(p.Config.UISchemas) > 0
			assert.True(t, hasRegulatory, "country %s: expected non-empty regulatory config", code)
		})
	}
}

// A country with a tax-only country row and no region membership (anglophone WA) resolves with EMPTY
// regulatory sub-trees — the reader does not invent francophone WA config for it.
func TestCountryProfiles_TaxOnlyCountry_NoRegulatory(t *testing.T) {
	country := newCountryRepo(t)
	ctx := context.Background()

	p, err := country.ResolveCountry(ctx, "GH")
	require.NoError(t, err)
	assert.Nil(t, p.Config.Workflows, "GH: no workflows")
	assert.Empty(t, string(p.Config.Defaults), "GH: no defaults")
	assert.Empty(t, string(p.Config.UISchemas), "GH: no ui_schemas")
}
