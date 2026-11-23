package seed

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/lib/pq"
)

// countryProfilesFile holds the GLOBAL regulatory country/region profiles
// (config.country_profiles — the L0/L1 regulatory config). Unlike the immutable
// catalogs, these ARE edited at runtime via the control-plane admin UI, so the
// seeder is **seed-once**: it inserts a profile only when its natural key is
// absent and never touches an existing row — a deploy must not clobber
// control-plane edits. The natural key is (scope_level, country_code) for
// country rows and (scope_level, region) for region rows (the two partial unique
// indexes uq_country_profiles_country / _region).
const countryProfilesFile = "country_profiles.json"

type countryProfileRow struct {
	ScopeLevel  string          `json:"scope_level"` // 'country' | 'region'
	Region      string          `json:"region"`
	CountryCode *string         `json:"country_code"` // NULL for region rows
	Countries   *[]string       `json:"countries"`    // populated for region rows
	Currency    *string         `json:"currency"`
	LegalSystem *string         `json:"legal_system"`
	Language    *string         `json:"language"`
	Config      json.RawMessage `json:"config"`
	IsActive    bool            `json:"is_active"`
	Version     int             `json:"version"`
}

const insertCountryProfileSQL = `
INSERT INTO config.country_profiles
    (scope_level, region, country_code, countries, currency, legal_system, language, config, is_active, version)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8::jsonb,$9,$10)`

// seedCountryProfiles inserts any missing country/region profile (seed-once).
// Returns the number of rows in the file; absent file → (0, nil).
func (s *ReferenceSeeder) seedCountryProfiles(ctx context.Context) (int, error) {
	path := filepath.Join(s.dir, countryProfilesFile)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("⚠️ reference seed: %s absent — skipping country profiles", path)
			return 0, nil
		}
		return 0, fmt.Errorf("read %s: %w", path, err)
	}

	var rows []countryProfileRow
	if err := json.Unmarshal(data, &rows); err != nil {
		return 0, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(rows) == 0 {
		return 0, fmt.Errorf("%s contains no country profiles", path)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	inserted := 0
	for _, r := range rows {
		switch r.ScopeLevel {
		case "country":
			if r.CountryCode == nil || *r.CountryCode == "" {
				return 0, fmt.Errorf("country-scoped profile (region %q) missing country_code", r.Region)
			}
		case "region":
			if r.Region == "" {
				return 0, fmt.Errorf("region-scoped profile missing region")
			}
		default:
			return 0, fmt.Errorf("profile has invalid scope_level %q", r.ScopeLevel)
		}

		// Seed-once: skip if the natural key already exists (never overwrite
		// runtime/control-plane edits).
		var exists bool
		if r.ScopeLevel == "country" {
			err = tx.QueryRowContext(ctx,
				`SELECT EXISTS(SELECT 1 FROM config.country_profiles WHERE scope_level='country' AND country_code=$1)`,
				*r.CountryCode).Scan(&exists)
		} else {
			err = tx.QueryRowContext(ctx,
				`SELECT EXISTS(SELECT 1 FROM config.country_profiles WHERE scope_level='region' AND region=$1)`,
				r.Region).Scan(&exists)
		}
		if err != nil {
			return 0, fmt.Errorf("existence check (%s/%s): %w", r.ScopeLevel, r.Region, err)
		}
		if exists {
			continue
		}

		var countries any // NULL when absent; text[] otherwise
		if r.Countries != nil {
			countries = pq.Array(*r.Countries)
		}
		if _, err := tx.ExecContext(ctx, insertCountryProfileSQL,
			r.ScopeLevel, r.Region, r.CountryCode, countries, r.Currency, r.LegalSystem, r.Language,
			jsonOr(r.Config, "{}"), r.IsActive, r.Version,
		); err != nil {
			return 0, fmt.Errorf("insert country profile (%s/%s): %w", r.ScopeLevel, r.Region, err)
		}
		inserted++
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	log.Printf("🌱 reference seed: country_profiles — %d inserted, %d already present (seed-once)", inserted, len(rows)-inserted)
	return len(rows), nil
}
