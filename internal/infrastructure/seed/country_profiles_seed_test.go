//go:build integration

package seed

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// countryProfilesDDL mirrors config.country_profiles incl. the two partial
// unique indexes that define the natural keys.
const countryProfilesDDL = `
CREATE SCHEMA IF NOT EXISTS config;
CREATE TABLE config.country_profiles (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    scope_level  text NOT NULL CHECK (scope_level IN ('region','country')),
    region       text NOT NULL,
    country_code text,
    countries    text[],
    currency     text,
    legal_system text,
    language     text,
    config       jsonb NOT NULL DEFAULT '{}'::jsonb,
    is_active    boolean NOT NULL DEFAULT true,
    version      integer NOT NULL DEFAULT 1,
    updated_by   uuid,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX uq_country_profiles_region  ON config.country_profiles (region)       WHERE scope_level='region';
CREATE UNIQUE INDEX uq_country_profiles_country ON config.country_profiles (country_code) WHERE scope_level='country';`

func freshCountryProfilesDB(t *testing.T) *sql.DB {
	t.Helper()
	db := newPGContainer(t)
	_, err := db.ExecContext(context.Background(), countryProfilesDDL)
	require.NoError(t, err)
	return db
}

func TestSeedCountryProfiles_RealFile(t *testing.T) {
	ctx := context.Background()
	db := freshCountryProfilesDB(t)

	refDir := filepath.Join(repoRoot(t), "configs", "reference")
	require.FileExists(t, filepath.Join(refDir, "country_profiles.json"))

	s := NewReferenceSeeder(db, refDir)
	n, err := s.seedCountryProfiles(ctx)
	require.NoError(t, err)
	assert.Equal(t, 20, n)
	assert.Equal(t, 20, count(t, db, "SELECT count(*) FROM config.country_profiles"))
	assert.Equal(t, 18, count(t, db, "SELECT count(*) FROM config.country_profiles WHERE scope_level='country'"))
	assert.Equal(t, 2, count(t, db, "SELECT count(*) FROM config.country_profiles WHERE scope_level='region'"))

	// Region rows carry their countries[] array; country rows don't.
	var naCountries int
	require.NoError(t, db.QueryRow("SELECT cardinality(countries) FROM config.country_profiles WHERE scope_level='region' AND region='north_america'").Scan(&naCountries))
	assert.Equal(t, 2, naCountries)

	// Idempotent: a second run inserts nothing.
	_, err = s.seedCountryProfiles(ctx)
	require.NoError(t, err)
	assert.Equal(t, 20, count(t, db, "SELECT count(*) FROM config.country_profiles"))
}

// TestSeedCountryProfiles_SeedOncePreservesEdits is the key editable-domain
// guarantee: a reseed must NOT overwrite a row edited at runtime.
func TestSeedCountryProfiles_SeedOncePreservesEdits(t *testing.T) {
	ctx := context.Background()
	db := freshCountryProfilesDB(t)

	dir := t.TempDir()
	write := func(json string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "country_profiles.json"), []byte(json), 0o644))
	}
	write(`[
      {"scope_level":"country","region":"west_africa","country_code":"SN","countries":null,"currency":"XOF","legal_system":"ohada","language":"fr","config":{"v":"seed"},"is_active":true,"version":1},
      {"scope_level":"region","region":"west_africa","country_code":null,"countries":["SN","CI"],"currency":null,"legal_system":null,"language":null,"config":{},"is_active":true,"version":1}
    ]`)

	s := NewReferenceSeeder(db, dir)
	_, err := s.seedCountryProfiles(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, count(t, db, "SELECT count(*) FROM config.country_profiles"))

	// Simulate a runtime/control-plane edit to the SN profile.
	_, err = db.ExecContext(ctx, `UPDATE config.country_profiles SET config='{"v":"EDITED"}'::jsonb, version=5 WHERE scope_level='country' AND country_code='SN'`)
	require.NoError(t, err)

	// Reseed with the SAME file (and a would-be change to SN's config).
	write(`[
      {"scope_level":"country","region":"west_africa","country_code":"SN","countries":null,"currency":"XOF","legal_system":"ohada","language":"fr","config":{"v":"seed-NEW"},"is_active":true,"version":1},
      {"scope_level":"region","region":"west_africa","country_code":null,"countries":["SN","CI"],"currency":null,"legal_system":null,"language":null,"config":{},"is_active":true,"version":1}
    ]`)
	_, err = s.seedCountryProfiles(ctx)
	require.NoError(t, err)

	// The runtime edit survives — seed-once never overwrote it.
	var cfg string
	var version int
	require.NoError(t, db.QueryRow(`SELECT config::text, version FROM config.country_profiles WHERE scope_level='country' AND country_code='SN'`).Scan(&cfg, &version))
	assert.JSONEq(t, `{"v":"EDITED"}`, cfg, "seed-once must preserve the runtime edit")
	assert.Equal(t, 5, version)
	assert.Equal(t, 2, count(t, db, "SELECT count(*) FROM config.country_profiles"), "no duplicate rows")
}
