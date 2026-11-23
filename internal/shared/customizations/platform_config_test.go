package customizations

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakePlatformStore struct {
	val   json.RawMessage
	found bool
	err   error
	calls int
}

func (f *fakePlatformStore) GetOverride(_ context.Context, _ string) (json.RawMessage, bool, error) {
	f.calls++
	return f.val, f.found, f.err
}

func TestPlatformConfigProvider_OverrideWins(t *testing.T) {
	store := &fakePlatformStore{val: json.RawMessage(`"custom"`), found: true}
	p := NewPlatformConfigProvider(store)

	v, found, err := p.Get(context.Background(), "invoice.tax_line")
	require.NoError(t, err)
	assert.True(t, found)
	assert.JSONEq(t, `"custom"`, string(v), "DB override wins over the registry Default")
}

func TestPlatformConfigProvider_FallsBackToRegistryDefault(t *testing.T) {
	store := &fakePlatformStore{found: false} // no override row
	p := NewPlatformConfigProvider(store)

	// invoice.tax_line has registry Default "auto".
	v, found, err := p.Get(context.Background(), "invoice.tax_line")
	require.NoError(t, err)
	assert.True(t, found)
	assert.JSONEq(t, `"auto"`, string(v), "absent override falls back to the registry Default")
	assert.Equal(t, 1, store.calls)
}

func TestPlatformConfigProvider_NilStoreUsesRegistryDefault(t *testing.T) {
	p := NewPlatformConfigProvider(nil) // no store wired

	v, found, err := p.Get(context.Background(), "owner_statement_attribution_mode")
	require.NoError(t, err)
	assert.True(t, found)
	assert.JSONEq(t, `"clearance"`, string(v))
}

func TestPlatformConfigProvider_UnknownKey(t *testing.T) {
	p := NewPlatformConfigProvider(&fakePlatformStore{found: false})

	_, found, err := p.Get(context.Background(), "not.a.registered.key")
	require.NoError(t, err)
	assert.False(t, found, "unknown key with no override and no registry Default → not found")
}

func TestPlatformConfigProvider_StoreErrorPropagates(t *testing.T) {
	p := NewPlatformConfigProvider(&fakePlatformStore{err: errors.New("db down")})

	_, _, err := p.Get(context.Background(), "invoice.tax_line")
	assert.Error(t, err, "a store error is surfaced, not masked by the registry fallback")
}

func TestResolveL0_NilProviderReturnsDefault(t *testing.T) {
	v, err := ResolveL0(context.Background(), nil, "invoice.tax_line", "auto")
	require.NoError(t, err)
	assert.Equal(t, "auto", v, "nil provider → Go default (behaviour-neutral)")
}

func TestResolveL0_AbsentKeyReturnsDefault(t *testing.T) {
	// Provider with a store that finds nothing AND a key with no registry Default.
	p := NewPlatformConfigProvider(&fakePlatformStore{found: false})
	v, err := ResolveL0(context.Background(), p, "unregistered.key", "fallback")
	require.NoError(t, err)
	assert.Equal(t, "fallback", v)
}

func TestResolveL0_OverrideUnmarshaledIntoT(t *testing.T) {
	p := NewPlatformConfigProvider(&fakePlatformStore{val: json.RawMessage(`"always"`), found: true})
	v, err := ResolveL0(context.Background(), p, "invoice.tax_line", "auto")
	require.NoError(t, err)
	assert.Equal(t, "always", v, "DB override is unmarshaled into T")
}

func TestResolveL0_StoreErrorFallsBackToDefaultWithError(t *testing.T) {
	p := NewPlatformConfigProvider(&fakePlatformStore{err: errors.New("db down")})
	v, err := ResolveL0(context.Background(), p, "invoice.tax_line", "auto")
	assert.Error(t, err, "error surfaced for observability")
	assert.Equal(t, "auto", v, "but the value is the safe default — resolution never breaks")
}
