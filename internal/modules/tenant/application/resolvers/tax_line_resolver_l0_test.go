package resolvers

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// fakeTaxLinePack returns no L1 contribution, so Resolve returns the L0 Initial —
// isolating the L0 behaviour under test.
type fakeTaxLinePack struct{}

func (fakeTaxLinePack) GetInvoiceTaxLineForTenant(context.Context, sharedDomain.ID) (string, error) {
	return "", nil
}

// fakeL0Store is a customizations.PlatformConfigStore returning a fixed override.
type fakeL0Store struct {
	val   json.RawMessage
	found bool
}

func (f fakeL0Store) GetOverride(context.Context, string) (json.RawMessage, bool, error) {
	return f.val, f.found, nil
}

// TestTaxLineResolver_L0_GoldenNeutral — the behaviour-neutrality guarantee: with no
// L0 provider wired (or an empty store), the resolved L0 equals the Go const today.
func TestTaxLineResolver_L0_GoldenNeutral(t *testing.T) {
	r := NewTaxLinePolicyResolver(fakeTaxLinePack{})

	// (a) no provider wired → Go const.
	got, err := r.Resolve(context.Background(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, PlatformDefaultTaxLinePolicy, got, "no provider → Go const (neutral)")

	// (b) provider over an EMPTY store → registry Default, which equals the Go const.
	r.SetL0Provider(customizations.NewPlatformConfigProvider(fakeL0Store{found: false}))
	got, err = r.Resolve(context.Background(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, PlatformDefaultTaxLinePolicy, got, "empty override → registry Default == Go const (neutral)")
}

// TestTaxLineResolver_L0_OverrideApplied — an admin override in platform_configs
// changes the resolved L0.
func TestTaxLineResolver_L0_OverrideApplied(t *testing.T) {
	r := NewTaxLinePolicyResolver(fakeTaxLinePack{})
	r.SetL0Provider(customizations.NewPlatformConfigProvider(fakeL0Store{val: json.RawMessage(`"always"`), found: true}))

	got, err := r.Resolve(context.Background(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, "always", got, "L0 override from config.platform_configs is applied")
}
