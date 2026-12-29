package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"maagi/internal/shared/infrastructure/database"
)

// ReceiptLookupEnabled says whether the platform has the DGI receipt lookup on for a country (pack key
// tax.receipt_lookup.enabled in the country's profile). It is on unless the profile says false, so a country whose
// pack has the capability needs no data to have it, and the platform switches it off per country from the country
// editor (the tax section). It is read per call: a change takes effect at once.
func (r *CountryTaxConfigL1Reader) ReceiptLookupEnabled(ctx context.Context, countryCode string) (bool, error) {
	enabled := true
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		var off bool
		err := tx.QueryRow(ctx, `
			SELECT COALESCE(config->'tax'->'receipt_lookup'->>'enabled' = 'false', false)
			FROM config.country_profiles
			WHERE scope_level = 'country' AND is_active AND country_code = $1
			LIMIT 1`, strings.ToUpper(strings.TrimSpace(countryCode))).Scan(&off)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("country_profiles receipt lookup switch: %w", err)
		}
		enabled = !off
		return nil
	})
	return enabled, err
}
