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

// LoadRuleSets returns every country's versioned rule sets (config.country_profiles, `tax.rule_sets`),
// keyed by ISO-2 code. Unlike LoadAll it does NOT skip `_needs_review` countries: whether rules may be
// used is decided per rule set by its verification_status (design §3.1), not by the country flag.
// A rule set that fails validation is skipped and reported in the second return value, so one bad entry
// never hides the others.
func (r *CountryTaxConfigL1Reader) LoadRuleSets(ctx context.Context) (map[string][]taxdomain.RuleSet, []string, error) {
	out := make(map[string][]taxdomain.RuleSet)
	var skipped []string
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT country_code, config->'tax'->'rule_sets'
			FROM config.country_profiles
			WHERE scope_level = 'country' AND is_active
			  AND jsonb_typeof(config->'tax'->'rule_sets') = 'array'`)
		if err != nil {
			return fmt.Errorf("country_profiles rule_sets load: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var code string
			var raw []byte
			if err := rows.Scan(&code, &raw); err != nil {
				return fmt.Errorf("country_profiles rule_sets scan: %w", err)
			}
			var sets []taxdomain.RuleSet
			if err := json.Unmarshal(raw, &sets); err != nil {
				skipped = append(skipped, fmt.Sprintf("%s: unreadable rule_sets: %v", code, err))
				continue
			}
			for _, rs := range sets {
				if err := rs.Validate(); err != nil {
					skipped = append(skipped, fmt.Sprintf("%s/%s: %v", code, rs.ID, err))
					continue
				}
				out[code] = append(out[code], rs)
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, nil, err
	}
	return out, skipped, nil
}

// LoadTaxAuthorities returns each country's tax authority (pack key tax.authority). An authority that
// fails validation is skipped and reported in the second return value.
func (r *CountryTaxConfigL1Reader) LoadTaxAuthorities(ctx context.Context) (map[string]taxdomain.TaxAuthority, []string, error) {
	out := make(map[string]taxdomain.TaxAuthority)
	var skipped []string
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT country_code, config->'tax'->'authority'
			FROM config.country_profiles
			WHERE scope_level = 'country' AND is_active
			  AND jsonb_typeof(config->'tax'->'authority') = 'object'`)
		if err != nil {
			return fmt.Errorf("country_profiles authority load: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var code string
			var raw []byte
			if err := rows.Scan(&code, &raw); err != nil {
				return fmt.Errorf("country_profiles authority scan: %w", err)
			}
			var a taxdomain.TaxAuthority
			if err := json.Unmarshal(raw, &a); err != nil {
				skipped = append(skipped, fmt.Sprintf("%s: unreadable authority: %v", code, err))
				continue
			}
			if err := a.Validate(); err != nil {
				skipped = append(skipped, fmt.Sprintf("%s: %v", code, err))
				continue
			}
			out[code] = a
		}
		return rows.Err()
	})
	if err != nil {
		return nil, nil, err
	}
	return out, skipped, nil
}

// LoadCountryCurrencies returns the currency of every active country of the pack.
func (r *CountryTaxConfigL1Reader) LoadCountryCurrencies(ctx context.Context) (map[string]string, error) {
	out := make(map[string]string)
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT country_code, currency
			FROM config.country_profiles
			WHERE scope_level = 'country' AND is_active AND country_code IS NOT NULL AND currency IS NOT NULL`)
		if err != nil {
			return fmt.Errorf("country_profiles currency load: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var code, cur string
			if err := rows.Scan(&code, &cur); err != nil {
				return fmt.Errorf("country_profiles currency scan: %w", err)
			}
			out[code] = cur
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
