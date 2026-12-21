package repositories

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	taxdomain "maagi/internal/modules/tax/domain"
	"maagi/internal/shared/infrastructure/database"
)

// LoadRulesCatalogs returns every country's fiscal rules catalog (config.country_profiles,
// `tax.rules_catalog`) with its context (`tax.rules_context`), keyed by ISO-2 code. A catalog that fails
// validation, or a context that is unreadable, is skipped and reported in the last return value, so one
// bad country never hides the others. The catalog is platform-managed through the pack and migrations;
// nothing writes it at runtime.
func (r *CountryTaxConfigL1Reader) LoadRulesCatalogs(ctx context.Context) (map[string][]taxdomain.CatalogEntry, map[string]taxdomain.RulesContext, []string, error) {
	catalogs := make(map[string][]taxdomain.CatalogEntry)
	contexts := make(map[string]taxdomain.RulesContext)
	var skipped []string
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT country_code, config->'tax'->'rules_catalog', COALESCE(config->'tax'->'rules_context', '{}'::jsonb)
			FROM config.country_profiles
			WHERE scope_level = 'country' AND is_active
			  AND jsonb_typeof(config->'tax'->'rules_catalog') = 'array'`)
		if err != nil {
			return fmt.Errorf("country_profiles rules_catalog load: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var code string
			var rawCatalog, rawContext []byte
			if err := rows.Scan(&code, &rawCatalog, &rawContext); err != nil {
				return fmt.Errorf("country_profiles rules_catalog scan: %w", err)
			}
			var entries []taxdomain.CatalogEntry
			if err := json.Unmarshal(rawCatalog, &entries); err != nil {
				skipped = append(skipped, fmt.Sprintf("%s: unreadable rules_catalog: %v", code, err))
				continue
			}
			var rc taxdomain.RulesContext
			if err := json.Unmarshal(rawContext, &rc); err != nil {
				skipped = append(skipped, fmt.Sprintf("%s: unreadable rules_context: %v", code, err))
				continue
			}
			if err := taxdomain.ValidateCatalog(entries); err != nil {
				skipped = append(skipped, fmt.Sprintf("%s: %v", code, err))
				continue
			}
			catalogs[code], contexts[code] = entries, rc
		}
		return rows.Err()
	})
	if err != nil {
		return nil, nil, nil, err
	}
	return catalogs, contexts, skipped, nil
}
