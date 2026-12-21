// Package resolvers — dial_code_resolver.go
//
// DialCodeResolver returns the default E.164 dial code (e.g. "+225" for
// Côte d'Ivoire, "+33" for France) that applies to a tenant. Fourth
// concrete resolver on top of the generic customizations.Resolve[T]
// machinery (after FeeCatalog, UISchema, Currency).
//
// One layer today:
//
//	L1 — Country pack. pack.Config.Defaults.default_dial_code, if
//	     declared, wins.
//
// No L0 platform default. If the pack contributes nothing, Resolve
// returns "" — signalling to consumers that they should require full
// E.164 input from the user (leading + and country code), NOT silently
// prefix an arbitrary country's dial code. This is deliberate — the
// phone-mangling bug fixed in item #1 was caused by exactly that class
// of silent-prefix heuristic. Give tenants without a pack no default;
// force them into unambiguous E.164 input.
//
// L2 (tenant-level override) and L3 (per-entity) are deferred until a
// real requirement surfaces.
package resolvers

import (
	"context"
	"strings"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// DialCodeResolver resolves the default E.164 dial code for a tenant.
type DialCodeResolver struct {
	pack countryPackDialCodeReader
	l0   *customizations.PlatformConfigProvider // L0 from config.platform_configs; nil = "" (no L0 floor)
}

// SetL0Provider wires the DB-backed L0 provider (CFG.1c). Optional / nil-safe.
func (r *DialCodeResolver) SetL0Provider(p *customizations.PlatformConfigProvider) { r.l0 = p }

// countryPackDialCodeReader is the narrow slice of CountryPackReader
// this resolver needs. Kept local so tests can substitute a fake without
// pulling in the full pack reader.
type countryPackDialCodeReader interface {
	GetDefaultDialCodeForTenant(ctx context.Context, tenantID sharedDomain.ID) (string, error)
	GetPhoneDefaultsForTenant(ctx context.Context, tenantID sharedDomain.ID) (country string, preferred []string, err error)
}

// NewDialCodeResolver constructs a resolver. Panic on nil so bootstrap
// wiring bugs surface at startup, not at first request.
func NewDialCodeResolver(pack countryPackDialCodeReader) *DialCodeResolver {
	if pack == nil {
		panic("resolvers.NewDialCodeResolver: pack reader is required")
	}
	return &DialCodeResolver{pack: pack}
}

// Resolve returns the default dial code for the given tenant, or "" when
// no pack contributes.
//
//   - Pack declares a dial code → that value ("+225", "+33", etc.)
//   - Pack contributes nothing  → "" (empty; caller decides how to handle)
//   - Pack read fails           → error propagated
func (r *DialCodeResolver) Resolve(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
	initial, _ := customizations.ResolveL0(ctx, r.l0, "localization.default_dial_code", "")
	return customizations.Resolve[string](ctx, customizations.Spec[string]{
		Initial: initial, // L0 from config.platform_configs else "" (no L0 floor)
		Layers: []customizations.LayerFunc[string]{
			r.l1PackLayer(tenantID),
		},
		Merge: func(_, override string) string { return override },
		Name:  "localization.default_dial_code",
	})
}

// l1PackLayer wraps the pack read as a LayerFunc — empty return means
// "no contribution" (Resolve skips it and keeps the Initial value).
func (r *DialCodeResolver) l1PackLayer(tenantID sharedDomain.ID) customizations.LayerFunc[string] {
	return func(ctx context.Context) (*string, error) {
		dial, err := r.pack.GetDefaultDialCodeForTenant(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		if dial == "" {
			return nil, nil
		}
		return &dial, nil
	}
}

// PhoneDefaults is what phone fields start from: the dial code for numbers
// typed without one, the agency's country, and the countries listed first in
// the picker (the agency's own country leads).
type PhoneDefaults struct {
	DialCode           string   `json:"dial_code"`
	Country            string   `json:"country,omitempty"`
	PreferredCountries []string `json:"preferred_countries"`
}

// ResolvePhoneDefaults resolves a tenant's phone defaults: the dial code as
// Resolve does; preferred countries from its country pack, else the platform
// list; and the tenant's own country put first.
func (r *DialCodeResolver) ResolvePhoneDefaults(ctx context.Context, tenantID sharedDomain.ID) (PhoneDefaults, error) {
	dial, err := r.Resolve(ctx, tenantID)
	if err != nil {
		return PhoneDefaults{}, err
	}
	country, preferred, err := r.pack.GetPhoneDefaultsForTenant(ctx, tenantID)
	if err != nil {
		return PhoneDefaults{}, err
	}
	if len(preferred) == 0 {
		preferred = r.platformPreferred(ctx)
	}
	return PhoneDefaults{DialCode: dial, Country: country, PreferredCountries: preferredWithOwnFirst(country, preferred)}, nil
}

// PlatformPhoneDefaults are the defaults before any agency is known (the
// sign-in screen): the platform's dial code and preferred countries.
func (r *DialCodeResolver) PlatformPhoneDefaults(ctx context.Context) PhoneDefaults {
	dial, _ := customizations.ResolveL0(ctx, r.l0, "localization.default_dial_code", "")
	return PhoneDefaults{DialCode: dial, PreferredCountries: preferredWithOwnFirst("", r.platformPreferred(ctx))}
}

func (r *DialCodeResolver) platformPreferred(ctx context.Context) []string {
	list, _ := customizations.ResolveL0(ctx, r.l0, "localization.preferred_phone_countries", []string{})
	return list
}

// preferredWithOwnFirst normalizes the codes (upper case, no blanks or repeats)
// and puts the agency's own country first.
func preferredWithOwnFirst(own string, list []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, c := range append([]string{own}, list...) {
		c = strings.ToUpper(strings.TrimSpace(c))
		if len(c) != 2 || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}
