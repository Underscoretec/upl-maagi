package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// postgres_country_profile_repository.go — CFG.2a L1 reader over config.country_profiles (one row per
// country + region-scoped rows). Resolves a country's L1 regulatory config as merge(region row, country
// row) with the country winning per top-level sub-tree (defaults / workflows / ui_schemas), matching the
// old most-specific-single-profile semantics of tenant.regulatory_profiles. The `tax` sub-tree is ignored
// here (not a field of RegulatoryProfileConfig) — it is read separately in CFG.2b. See
// docs/proposals/architecture/country-profiles-l1-consolidation.md.
//
// config.country_profiles is GLOBAL reference data (no tenant_id / RLS) — read on the pilot pool via a
// system tx, like PostgresRegulatoryProfileRepository.

// CountryProfileRepository reads the L1 config from config.country_profiles.
type CountryProfileRepository struct {
	pool *pgxpool.Pool
}

// NewCountryProfileRepository constructs the country-profiles reader over the pilot pool.
func NewCountryProfileRepository(pool *pgxpool.Pool) *CountryProfileRepository {
	return &CountryProfileRepository{pool: pool}
}

// ResolveCountry returns the L1 regulatory profile for a country, merging its region row (base) with its
// country row (overlay, per top-level sub-tree). Returns domain.ErrNotFound when neither a region nor a
// country row covers the code (so a caller can fall back to the legacy regulatory repo).
func (r *CountryProfileRepository) ResolveCountry(ctx context.Context, country string) (*domain.RegulatoryProfile, error) {
	var out *domain.RegulatoryProfile
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		// Region row by membership (base config).
		var regionName string
		var regionCountries []string
		var regionCfgRaw []byte
		regionFound := false
		switch scanErr := tx.QueryRow(ctx,
			`SELECT region, countries, config FROM config.country_profiles
			 WHERE scope_level = 'region' AND is_active AND $1 = ANY(countries) LIMIT 1`, country).
			Scan(&regionName, &regionCountries, &regionCfgRaw); {
		case scanErr == nil:
			regionFound = true
		case errors.Is(scanErr, pgx.ErrNoRows):
			// no region covers this country
		default:
			return fmt.Errorf("country_profiles: region lookup for %s: %w", country, scanErr)
		}

		// Country row (overlay).
		var ccRegion, ccCode string
		var ccCfgRaw []byte
		countryFound := false
		switch scanErr := tx.QueryRow(ctx,
			`SELECT region, country_code, config FROM config.country_profiles
			 WHERE scope_level = 'country' AND is_active AND country_code = $1 LIMIT 1`, country).
			Scan(&ccRegion, &ccCode, &ccCfgRaw); {
		case scanErr == nil:
			countryFound = true
		case errors.Is(scanErr, pgx.ErrNoRows):
			// no country-specific row
		default:
			return fmt.Errorf("country_profiles: country lookup for %s: %w", country, scanErr)
		}

		if !regionFound && !countryFound {
			return fmt.Errorf("%w: no country_profiles row for country %s", domain.ErrNotFound, country)
		}

		// Base = region config; overlay the country config per top-level sub-tree (country wins). The `tax`
		// key in the JSONB is not a RegulatoryProfileConfig field, so Unmarshal drops it — regulatory-only.
		merged := domain.RegulatoryProfileConfig{}
		if regionFound && len(regionCfgRaw) > 0 {
			if err := json.Unmarshal(regionCfgRaw, &merged); err != nil {
				return fmt.Errorf("country_profiles: unmarshal region config for %s: %w", country, err)
			}
		}
		id, region, countries := regionName, regionName, regionCountries
		if countryFound {
			var cc domain.RegulatoryProfileConfig
			if len(ccCfgRaw) > 0 {
				if err := json.Unmarshal(ccCfgRaw, &cc); err != nil {
					return fmt.Errorf("country_profiles: unmarshal country config for %s: %w", country, err)
				}
			}
			if cc.Workflows != nil {
				merged.Workflows = cc.Workflows
			}
			if len(cc.Defaults) > 0 {
				merged.Defaults = cc.Defaults
			}
			if len(cc.UISchemas) > 0 {
				merged.UISchemas = cc.UISchemas
			}
			id, region, countries = ccCode, ccRegion, []string{ccCode}
		}

		out = &domain.RegulatoryProfile{
			ID:        id,
			Name:      id,
			Region:    region,
			Countries: countries,
			Config:    merged,
			IsActive:  true,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetByCountry returns the L1 profile covering a country (config.country_profiles). For the consolidated
// store this is the same most-specific merge as GetMostSpecificByCountry (region base + country overlay).
func (r *CountryProfileRepository) GetByCountry(ctx context.Context, country string) (*domain.RegulatoryProfile, error) {
	return r.ResolveCountry(ctx, country)
}

// GetMostSpecificByCountry returns the most-specific L1 profile for a country. In the consolidated store the
// specificity is inherent in ResolveCountry's region-base + country-overlay merge (a country row wins over
// its region row per sub-tree), so it delegates to ResolveCountry.
func (r *CountryProfileRepository) GetMostSpecificByCountry(ctx context.Context, country string) (*domain.RegulatoryProfile, error) {
	return r.ResolveCountry(ctx, country)
}

// List returns every active L1 row (region + country) as a RegulatoryProfile — the admin country-pack
// listing (GET /admin/config/countries). Region rows are keyed by region name + carry their countries[];
// country rows are keyed by country_code. The `tax` sub-tree is not part of RegulatoryProfileConfig and is
// dropped on unmarshal (regulatory-only, matching ResolveCountry).
func (r *CountryProfileRepository) List(ctx context.Context) ([]domain.RegulatoryProfile, error) {
	var out []domain.RegulatoryProfile
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT scope_level, region, country_code, countries, config FROM config.country_profiles
			 WHERE is_active ORDER BY scope_level, region, country_code`)
		if err != nil {
			return fmt.Errorf("country_profiles: list: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var scopeLevel, region string
			var countryCode *string
			var countries []string
			var cfgRaw []byte
			if scanErr := rows.Scan(&scopeLevel, &region, &countryCode, &countries, &cfgRaw); scanErr != nil {
				return fmt.Errorf("country_profiles: scan list row: %w", scanErr)
			}
			cfg := domain.RegulatoryProfileConfig{}
			if len(cfgRaw) > 0 {
				if err := json.Unmarshal(cfgRaw, &cfg); err != nil {
					return fmt.Errorf("country_profiles: unmarshal list config: %w", err)
				}
			}
			id, profCountries := region, countries
			if scopeLevel == "country" && countryCode != nil {
				id, profCountries = *countryCode, []string{*countryCode}
			}
			out = append(out, domain.RegulatoryProfile{
				ID: id, Name: id, Region: region, Countries: profCountries, Config: cfg, IsActive: true,
			})
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ResolveCountryTaxRaw returns a country's raw `tax` sub-tree (config->'tax') for L1 inspection — the
// admin country read (GET /admin/config/countries/{code}) surfaces it so operators can see the per-country
// tax config, including `_needs_review` placeholders. ok=false when the country has no tax sub-tree.
func (r *CountryProfileRepository) ResolveCountryTaxRaw(ctx context.Context, country string) (json.RawMessage, bool, error) {
	var raw []byte
	found := false
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		switch scanErr := tx.QueryRow(ctx,
			`SELECT config->'tax' FROM config.country_profiles
			 WHERE scope_level = 'country' AND is_active AND country_code = $1 AND config ? 'tax' LIMIT 1`, country).
			Scan(&raw); {
		case scanErr == nil:
			found = true
			return nil
		case errors.Is(scanErr, pgx.ErrNoRows):
			return nil
		default:
			return fmt.Errorf("country_profiles: tax lookup for %s: %w", country, scanErr)
		}
	})
	if err != nil {
		return nil, false, err
	}
	return json.RawMessage(raw), found, nil
}

// CountryProfileRepository is the sole L1 regulatory repository (CFG regulatory cutover): reads +
// listing resolve from config.country_profiles; the legacy tenant.regulatory_profiles dual-read is
// retired. Writes/versioning are handled by PostgresCountryConfigStore (the /admin/config/countries
// write path), not this reader.
var _ domain.RegulatoryProfileRepository = (*CountryProfileRepository)(nil)
