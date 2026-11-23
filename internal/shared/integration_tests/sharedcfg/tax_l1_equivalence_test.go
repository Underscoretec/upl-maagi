//go:build integration

package sharedcfg

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	taxrepos "maagi/internal/modules/tax/infrastructure/repositories"
	"maagi/internal/shared/infrastructure/database"
)

// tax_l1_equivalence_test.go — CFG.2b/2c. The hardcoded Go map was retired (CFG.2c), so this asserts the
// tax config loaded from L1 (config.country_profiles, via CountryTaxConfigL1Reader) carries the expected
// per-country values for the 5 real countries, and that _needs_review placeholders are excluded.

func TestCountryProfiles_TaxLoadFromL1(t *testing.T) {
	id := testbed.CloneMigrated(t)
	pool, err := database.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err, "open pgx pool over migrated clone")
	t.Cleanup(pool.Close)

	l1, err := taxrepos.NewCountryTaxConfigL1Reader(pool).LoadAll(context.Background())
	require.NoError(t, err, "load tax config from L1")

	// Expected key values (what the retired Go map held), now sourced from the L1 seed.
	type want struct {
		currency, schedule, legal string
		defaultRate               float64
		exemptAmount              int64
	}
	cases := map[string]want{
		"SN": {"XOF", "quarterly", "civil_law", 0.02, 5000000},
		"GH": {"GHS", "annual", "common_law", 0.75, 50000},
		"NG": {"NGN", "annual", "common_law", 0.375, 40000000},
		"SL": {"SLE", "annual", "common_law", 0.50, 100000000},
		"LR": {"LRD", "annual", "common_law", 1.00, 500000},
	}
	for code, w := range cases {
		t.Run(code, func(t *testing.T) {
			c := l1[code]
			require.NotNil(t, c, "L1 has %s", code)
			assert.Equal(t, w.currency, c.Currency, "currency")
			assert.Equal(t, w.schedule, string(c.PaymentSchedule), "payment_schedule")
			assert.Equal(t, w.legal, string(c.LegalSystem), "legal_system")
			assert.Equal(t, w.defaultRate, c.TaxRates["default"], "tax_rates.default")
			assert.Equal(t, w.exemptAmount, c.ExemptionThreshold.Amount, "exemption_threshold.amount")
		})
	}

	// Placeholder countries must be absent from the L1 load (so GetCountryTaxConfig stays nil for them).
	for _, code := range []string{"CI", "CM", "ML", "BF"} {
		_, present := l1[code]
		assert.False(t, present, "placeholder %s must be excluded from the L1 tax load", code)
	}
}
