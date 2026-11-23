package customizations

import (
	"context"
	"encoding/json"
	"fmt"
)

// PlatformConfigStore is the driver-free port the L0 provider reads platform-default
// OVERRIDES from (config.platform_configs). Implemented in infrastructure
// (PostgresPlatformConfigStore). A nil store or an absent row falls the provider back
// to the registry Default — so an empty table is behaviour-identical to the hardcoded
// Go defaults (config consolidation CFG.1).
type PlatformConfigStore interface {
	// GetOverride returns the raw JSON value for key and whether a row exists.
	GetOverride(ctx context.Context, key string) (value json.RawMessage, found bool, err error)
}

// PlatformConfigProvider resolves the L0 (platform-default) value for a config key:
// the DB override when present, else the customizations-registry Default. It is the
// single L0 source the resolvers' Spec.Initial will read from (repointed in CFG.1b),
// replacing direct reads of the Go/registry defaults.
type PlatformConfigProvider struct {
	store PlatformConfigStore
}

// NewPlatformConfigProvider builds the provider over a store (may be nil → registry
// Default only, the safe fallback used in tests / before the store is wired).
func NewPlatformConfigProvider(store PlatformConfigStore) *PlatformConfigProvider {
	return &PlatformConfigProvider{store: store}
}

// GetOverride returns ONLY the DB override for key (no registry-Default fallback):
// the raw JSON value and whether an override row exists. This is what ResolveL0 uses
// so a resolver's own Go default — not the registry Default, which can legitimately
// differ (e.g. the `currency` knob defaults to "" "defer to country/agency", while the
// currency resolver's L0 floor is "XOF") — remains the default-of-record.
func (p *PlatformConfigProvider) GetOverride(ctx context.Context, key string) (value json.RawMessage, found bool, err error) {
	if p == nil || p.store == nil {
		return nil, false, nil
	}
	return p.store.GetOverride(ctx, key)
}

// Get returns the L0 value for key as raw JSON: the DB override if present, else the
// registry Default (JSON-marshaled). found=false means the key has neither an
// override nor a registry Default (unknown key). Use this for the KNOB-snapshot L0
// (registry Default is the floor); resolvers use GetOverride + their own goDefault.
func (p *PlatformConfigProvider) Get(ctx context.Context, key string) (value json.RawMessage, found bool, err error) {
	if p != nil && p.store != nil {
		v, ok, sErr := p.store.GetOverride(ctx, key)
		if sErr != nil {
			return nil, false, sErr
		}
		if ok {
			return v, true, nil
		}
	}
	def, ok := Def(key)
	if !ok || def.Default == nil {
		return nil, false, nil
	}
	raw, mErr := json.Marshal(def.Default)
	if mErr != nil {
		return nil, false, mErr
	}
	return raw, true, nil
}

// ResolveL0 returns the L0 (platform-default) value for key as a typed T: the DB
// override (via the provider) unmarshaled into T, else goDefault. It is the helper a
// resolver's Spec.Initial uses to source L0 from config.platform_configs while keeping
// goDefault as the safe code fallback.
//
// It NEVER fails resolution: on a nil provider, an absent key, a store error, or an
// unmarshal error it returns goDefault. A non-nil error is returned ALONGSIDE the safe
// goDefault for observability only — callers use the value and may log the error; they
// must not abort on it (the whole point is a robust L0).
func ResolveL0[T any](ctx context.Context, p *PlatformConfigProvider, key string, goDefault T) (T, error) {
	if p == nil {
		return goDefault, nil
	}
	// DB OVERRIDE only — NOT the registry Default. The resolver's goDefault is the
	// L0 default-of-record; only an explicit admin override row changes it. (The
	// registry Default can legitimately differ, so using it here would silently
	// change resolved values — see GetOverride's doc.)
	raw, found, err := p.GetOverride(ctx, key)
	if err != nil {
		return goDefault, fmt.Errorf("resolve L0 %q: %w", key, err)
	}
	if !found {
		return goDefault, nil
	}
	var out T
	if e := json.Unmarshal(raw, &out); e != nil {
		return goDefault, fmt.Errorf("resolve L0 %q: unmarshal override: %w", key, e)
	}
	return out, nil
}
