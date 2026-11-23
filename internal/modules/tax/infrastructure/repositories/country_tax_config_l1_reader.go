package repositories

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taxdomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/infrastructure/database"
)

// country_tax_config_l1_reader.go — CFG.2b. Loads the country tax config from L1 (config.country_profiles,
// the `tax` sub-tree) into the tax domain's CountryTaxConfig shape, so bootstrap can make L1 the source of
// record via taxdomain.SetCountryTaxConfigs (the hardcoded Go map becomes a startup fallback, retired in
// CFG.2c). _needs_review placeholder countries are skipped — they carry no usable fiscal config, so
// GetCountryTaxConfig keeps returning nil for them (unchanged behaviour).
//
// config.country_profiles is GLOBAL reference data (no tenant RLS) — read on the pilot pool via a system tx.

// CountryTaxConfigL1Reader reads the L1 tax config from config.country_profiles.
type CountryTaxConfigL1Reader struct {
	pool *pgxpool.Pool
}

// NewCountryTaxConfigL1Reader constructs the reader over the pilot pool.
func NewCountryTaxConfigL1Reader(pool *pgxpool.Pool) *CountryTaxConfigL1Reader {
	return &CountryTaxConfigL1Reader{pool: pool}
}

// LoadAll returns every country's real tax config (keyed by ISO-2 code), skipping _needs_review
// placeholders. The `tax` JSONB unmarshals straight into CountryTaxConfig (matching json tags, incl. the
// TaxRateMap / PaymentDeadlineList / Money custom unmarshalers); currency/legal_system/language come from
// the row's top-level columns.
func (r *CountryTaxConfigL1Reader) LoadAll(ctx context.Context) (map[string]*taxdomain.CountryTaxConfig, error) {
	out := make(map[string]*taxdomain.CountryTaxConfig)
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT country_code, currency, legal_system, language, config->'tax'
			FROM config.country_profiles
			WHERE scope_level = 'country' AND is_active
			  AND config ? 'tax'
			  AND COALESCE((config->'tax'->>'_needs_review')::boolean, false) = false`)
		if err != nil {
			return fmt.Errorf("country_profiles tax load: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var code string
			var currency, legal, lang *string
			var taxRaw []byte
			if err := rows.Scan(&code, &currency, &legal, &lang, &taxRaw); err != nil {
				return fmt.Errorf("country_profiles tax scan: %w", err)
			}
			var cfg taxdomain.CountryTaxConfig
			if len(taxRaw) > 0 {
				if err := json.Unmarshal(taxRaw, &cfg); err != nil {
					return fmt.Errorf("country_profiles tax unmarshal (%s): %w", code, err)
				}
			}
			cfg.CountryCode = code
			if currency != nil {
				cfg.Currency = *currency
			}
			if legal != nil {
				cfg.LegalSystem = taxdomain.LegalSystemType(*legal)
			}
			if lang != nil {
				cfg.Language = *lang
			}
			out[code] = &cfg
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
