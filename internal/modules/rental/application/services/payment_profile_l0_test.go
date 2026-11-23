package services

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
)

// fakeL0Store is a customizations.PlatformConfigStore returning a fixed override.
type fakeL0Store struct {
	val   json.RawMessage
	found bool
}

func (f fakeL0Store) GetOverride(context.Context, string) (json.RawMessage, bool, error) {
	return f.val, f.found, nil
}

// TestResolveL0_PaymentProfile_Neutral is the behaviour-neutrality guarantee for the
// hot payment-profile path (CFG.1c, approach a): with no provider or an empty store,
// the resolved L0 is byte-identical to DefaultPaymentProfile() — so lease creation and
// the import matcher are unaffected until an admin sets a "payment_profile" override.
func TestResolveL0_PaymentProfile_Neutral(t *testing.T) {
	def := rentalDomain.DefaultPaymentProfile()

	got, err := customizations.ResolveL0(context.Background(), nil, "payment_profile", def)
	require.NoError(t, err)
	assert.Equal(t, def, got, "nil provider → DefaultPaymentProfile() (neutral)")

	// Empty store: "payment_profile" is a composite key with no registry Default, so
	// the provider reports not-found → ResolveL0 returns the Go constructor default.
	p := customizations.NewPlatformConfigProvider(fakeL0Store{found: false})
	got, err = customizations.ResolveL0(context.Background(), p, "payment_profile", def)
	require.NoError(t, err)
	assert.Equal(t, def, got, "empty store → DefaultPaymentProfile() (neutral)")
}

// TestResolveL0_PaymentProfile_OverrideApplied proves an admin-set composite override
// in config.platform_configs changes the resolved L0 payment profile.
func TestResolveL0_PaymentProfile_OverrideApplied(t *testing.T) {
	def := rentalDomain.DefaultPaymentProfile()
	override := def
	override.DueDay = 15
	raw, err := json.Marshal(override)
	require.NoError(t, err)

	p := customizations.NewPlatformConfigProvider(fakeL0Store{val: raw, found: true})
	got, err := customizations.ResolveL0(context.Background(), p, "payment_profile", def)
	require.NoError(t, err)
	assert.Equal(t, 15, got.DueDay, "composite override is unmarshaled into PaymentProfile")
	// Non-overridden fields stay as the default's.
	assert.Equal(t, def.Basis, got.Basis)
	assert.Equal(t, def.Frequency, got.Frequency)
}
