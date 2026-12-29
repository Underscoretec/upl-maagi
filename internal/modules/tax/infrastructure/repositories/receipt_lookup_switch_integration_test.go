//go:build integration

package repositories_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/infrastructure/repositories"
)

// The platform's switch per country: on unless the country's profile says tax.receipt_lookup.enabled is false.
func TestTaxReceipt_LookupPlatformSwitch_Integration(t *testing.T) {
	pool, closeFn := itPool(t)
	defer closeFn()
	l1 := repositories.NewCountryTaxConfigL1Reader(pool)
	ctx := context.Background()

	on, err := l1.ReceiptLookupEnabled(ctx, "ci")
	require.NoError(t, err)
	assert.True(t, on, "on by default: the country's pack has the capability")
	on, err = l1.ReceiptLookupEnabled(ctx, "ZZ")
	require.NoError(t, err)
	assert.True(t, on, "no profile, no switch")

	setSwitch := func(value string) {
		_, err := pool.Exec(ctx, `UPDATE config.country_profiles
			SET config = jsonb_set(config, '{tax,receipt_lookup}', $1::jsonb, true)
			WHERE scope_level = 'country' AND country_code = 'CI'`, value)
		require.NoError(t, err)
	}
	setSwitch(`{"enabled": false}`)
	on, err = l1.ReceiptLookupEnabled(ctx, "CI")
	require.NoError(t, err)
	assert.False(t, on, "the platform switched the country off")

	setSwitch(`{"enabled": true}`)
	on, err = l1.ReceiptLookupEnabled(ctx, "CI")
	require.NoError(t, err)
	assert.True(t, on)
}
