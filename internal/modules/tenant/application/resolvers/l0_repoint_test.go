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

// fakeCurrencyPack / fakeDialPack contribute no L1 so Resolve returns the L0 Initial.
type fakeCurrencyPack struct{}

func (fakeCurrencyPack) GetDefaultCurrencyForTenant(context.Context, sharedDomain.ID) (string, error) {
	return "", nil
}

type fakeDialPack struct{}

func (fakeDialPack) GetDefaultDialCodeForTenant(context.Context, sharedDomain.ID) (string, error) {
	return "", nil
}

func (fakeDialPack) GetPhoneDefaultsForTenant(context.Context, sharedDomain.ID) (string, []string, error) {
	return "", nil, nil
}

// TestCurrencyResolver_L0 — key "currency": neutral when unseeded, override applied.
func TestCurrencyResolver_L0(t *testing.T) {
	r := NewCurrencyResolver(fakeCurrencyPack{})

	got, err := r.Resolve(context.Background(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, PlatformDefaultCurrency, got, "no provider → Go const (neutral)")

	r.SetL0Provider(customizations.NewPlatformConfigProvider(fakeL0Store{found: false}))
	got, err = r.Resolve(context.Background(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, PlatformDefaultCurrency, got, "empty store → registry Default == Go const (neutral)")

	r.SetL0Provider(customizations.NewPlatformConfigProvider(fakeL0Store{val: json.RawMessage(`"EUR"`), found: true}))
	got, err = r.Resolve(context.Background(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, "EUR", got, "L0 override (key 'currency') applied")
}

// TestDialCodeResolver_L0 — key "dial_code": neutral ("") when unseeded, override applied.
func TestDialCodeResolver_L0(t *testing.T) {
	r := NewDialCodeResolver(fakeDialPack{})

	got, err := r.Resolve(context.Background(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, "", got, "no provider → '' (no L0 floor, neutral)")

	r.SetL0Provider(customizations.NewPlatformConfigProvider(fakeL0Store{val: json.RawMessage(`"+225"`), found: true}))
	got, err = r.Resolve(context.Background(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, "+225", got, "L0 override (key 'dial_code') applied")
}
