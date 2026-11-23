// Package resolvers — currency_resolver.go
//
// CurrencyResolver returns the ISO 4217 currency code that applies to a
// given tenant. Third concrete resolver on top of the generic
// customizations.Resolve[T] machinery (after FeeCatalogResolver and
// UISchemaResolver).
//
// Two layers today:
//
//	L0 — Platform default (PlatformDefaultCurrency constant, "XOF").
//	     The floor every tenant sees when no higher layer contributes.
//	L1 — Country pack. pack.Config.Defaults.currency, if declared, wins.
//
// L2 (tenant-level currency override) and L3 (per-entity override) are
// deferred — a tenant explicitly picking a currency that differs from
// its country pack is a rare enough case that we're waiting for a real
// requirement before designing the merge semantics.
//
// Contract: Resolve never returns an empty string. Consumers can rely on
// the value without their own fallback branch (that's the whole point of
// this resolver — replacing ~15 hardcoded "XOF" literals across
// invoice/property/notifications with a single call).
package resolvers

import (
	"context"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// PlatformDefaultCurrency is the L0 floor currency returned when no
// country pack contributes. XOF matches the CFA franc used by MAAGI's
// founding deployment region. Load-bearing constant: changing this
// changes every tenant's default. Tests pin the value.
const PlatformDefaultCurrency = "XOF"

// CurrencyResolver resolves the default currency for a tenant. Composes
// a pack reader with the generic Resolve[string].
type CurrencyResolver struct {
	pack countryPackCurrencyReader
	l0   *customizations.PlatformConfigProvider // L0 from config.platform_configs; nil = PlatformDefaultCurrency
}

// SetL0Provider wires the DB-backed L0 provider (CFG.1c). Optional / nil-safe.
func (r *CurrencyResolver) SetL0Provider(p *customizations.PlatformConfigProvider) { r.l0 = p }

// countryPackCurrencyReader is the narrow slice of CountryPackReader
// this resolver needs. Kept local so tests can substitute a fake without
// pulling in the full pack reader.
type countryPackCurrencyReader interface {
	GetDefaultCurrencyForTenant(ctx context.Context, tenantID sharedDomain.ID) (string, error)
}

// NewCurrencyResolver constructs a resolver. Panic on nil so bootstrap
// wiring bugs surface at startup, not at first request.
func NewCurrencyResolver(pack countryPackCurrencyReader) *CurrencyResolver {
	if pack == nil {
		panic("resolvers.NewCurrencyResolver: pack reader is required")
	}
	return &CurrencyResolver{pack: pack}
}

// Resolve returns the currency for the given tenant.
//
//   - Pack declares a currency  → that value
//   - Pack contributes nothing  → PlatformDefaultCurrency (XOF)
//   - Pack read fails            → error propagated
//
// The return value is guaranteed non-empty on success.
func (r *CurrencyResolver) Resolve(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
	initial, _ := customizations.ResolveL0(ctx, r.l0, "localization.default_currency", PlatformDefaultCurrency)
	return customizations.Resolve[string](ctx, customizations.Spec[string]{
		Initial: initial,
		Layers: []customizations.LayerFunc[string]{
			r.l1PackLayer(tenantID),
		},
		Merge: func(_, override string) string { return override },
		Name:  "localization.default_currency",
	})
}

// l1PackLayer captures the tenant and returns a closure the generic
// Resolve invokes with a context. Empty pack value → nil contribution
// (Resolve skips it); non-empty → override applied.
func (r *CurrencyResolver) l1PackLayer(tenantID sharedDomain.ID) customizations.LayerFunc[string] {
	return func(ctx context.Context) (*string, error) {
		currency, err := r.pack.GetDefaultCurrencyForTenant(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		if currency == "" {
			return nil, nil
		}
		return &currency, nil
	}
}
