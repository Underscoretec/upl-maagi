package countrypack

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const packFile = "../../../../../configs/reference/country_profiles.json"

func readPack(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile(packFile)
	require.NoError(t, err)
	return raw
}

// The guard over every country of the pack: each one with a rules catalog resolves, and its stored yearly
// rule sets are exactly the resolver's output (regenerate with cmd/tax-country-rules when this fails).
func TestEveryCountryRuleSetsMatchTheirCatalog(t *testing.T) {
	pack := readPack(t)
	countries, err := Countries(pack)
	require.NoError(t, err)
	require.Contains(t, countries, "CI")
	for _, cc := range countries {
		tp, err := Load(pack, cc)
		require.NoError(t, err)
		require.NotEmpty(t, tp.RuleSets, "%s has a catalog but no rule sets", cc)
		resolved, err := tp.Resolve(tp.Years())
		require.NoError(t, err, cc)
		drift, err := tp.Drift(resolved)
		require.NoError(t, err)
		assert.Empty(t, drift, "%s: stored rule sets differ from the catalog; run go run ./cmd/tax-country-rules -country %s -write-pack", cc, cc)
	}
}

// Writing the rule sets back changes nothing else in the pack, and nothing at all when they are current.
func TestSetRuleSetsTouchesOnlyTheRuleSets(t *testing.T) {
	pack := readPack(t)
	tp, err := Load(pack, "CI")
	require.NoError(t, err)
	resolved, err := tp.Resolve(tp.Years())
	require.NoError(t, err)
	out, err := SetRuleSets(pack, "CI", resolved)
	require.NoError(t, err)
	assert.Equal(t, string(pack), string(out), "current rule sets are written back byte for byte")

	// A changed rule set lands in its place only.
	resolved[0].Source = "changed source"
	out, err = SetRuleSets(pack, "CI", resolved)
	require.NoError(t, err)
	again, err := Load(out, "CI")
	require.NoError(t, err)
	assert.Equal(t, "changed source", again.RuleSets[0].Source)
	assert.Equal(t, len(tp.Catalog), len(again.Catalog))
	assert.Equal(t, strings.Count(string(pack), "\n"), strings.Count(string(out), "\n"))
}

func TestBuildMigrationReusesTheStatementsForTheCountry(t *testing.T) {
	read := func(name string) string {
		raw, err := os.ReadFile("../../../../infrastructure/database/migrations/" + name)
		require.NoError(t, err)
		return string(raw)
	}
	migs := []string{read("20261214001632_tax_fiscal_profiles_and_rule_sets.sql"), read("20261219165822_tax_authority.sql")}
	tpl, err := ReadTemplates(migs)
	require.NoError(t, err)

	pack := readPack(t)
	tp, err := Load(pack, "CI")
	require.NoError(t, err)
	tp.CountryCode = "GH" // the same rules delivered to another country code
	resolved, err := tp.Resolve(tp.Years())
	require.NoError(t, err)
	sql, err := BuildMigration(tpl, MigrationInput{Pack: tp, RuleSets: resolved, Previous: tp.RuleSets,
		NewEntryIDs: []string{"gh.rate.x.v1"}, Purpose: "test", Date: "2026-12-19"})
	require.NoError(t, err)

	up := sql[:strings.Index(sql, "-- +goose Down")]
	assert.Equal(t, 4, strings.Count(up, "-- +goose StatementBegin"), "catalog, context, rule sets, authority")
	assert.Equal(t, 4, strings.Count(up, "cp.country_code = 'GH'"))
	assert.NotContains(t, up, "country_code = 'CI'")
	assert.Contains(t, up, `"id":"gh-2027"`, "the rule sets carry the country code")
	assert.Contains(t, sql, "WHERE e.entry->>'id' NOT IN ('gh.rate.x.v1')")

	delivered := DeliveredEntryIDs(migs, "CI")
	assert.True(t, delivered["ci.rate.irf.individual.v1"])
	assert.False(t, delivered["ci.taxpayer.categories.v1"], "delivered by a migration not read here")
	assert.Empty(t, DeliveredEntryIDs(migs, "GH"))
}
