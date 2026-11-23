// Package resolvers — tax_line_resolver.go
//
// TaxLinePolicyResolver resolves the invoice/avis tax-line policy
// ("auto"|"hidden"|"always") that applies to a tenant, on the generic
// customizations.Resolve[T] machinery.
//
// Two layers today:
//
//	L0 — Platform default ("auto": show the tax line only when tax ≠ 0).
//	L1 — Country pack. pack.Config.Defaults.invoice_tax_line, if declared,
//	     wins (e.g. "hidden" for Côte d'Ivoire — no invoice tax).
//
// L2 (tenant override) and L3 (per-entity) are deferred until a real
// requirement; the knob `invoice.tax_line` is registered so a tenant override
// can be layered in later.
package resolvers

import (
	"context"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// PlatformDefaultTaxLinePolicy is the L0 floor: show the tax line only when the
// invoice carries tax (amount ≠ 0 or rate ≠ 0). Load-bearing constant.
const PlatformDefaultTaxLinePolicy = "auto"

// TaxLinePolicyResolver resolves the tax-line policy for a tenant.
type TaxLinePolicyResolver struct {
	pack countryPackTaxLineReader
	l0   *customizations.PlatformConfigProvider // optional; nil → the Go const L0 default
}

// SetL0Provider wires the DB-backed L0 provider (config consolidation CFG.1c) so the
// platform default is read from config.platform_configs (admin-editable) rather than the
// Go const. Optional / nil-safe — unset keeps PlatformDefaultTaxLinePolicy.
func (r *TaxLinePolicyResolver) SetL0Provider(p *customizations.PlatformConfigProvider) {
	r.l0 = p
}

// countryPackTaxLineReader is the narrow slice of the pack reader this resolver
// needs. Kept local so tests can substitute a fake.
type countryPackTaxLineReader interface {
	GetInvoiceTaxLineForTenant(ctx context.Context, tenantID sharedDomain.ID) (string, error)
}

// NewTaxLinePolicyResolver constructs a resolver. Panics on nil so bootstrap
// wiring bugs surface at startup.
func NewTaxLinePolicyResolver(pack countryPackTaxLineReader) *TaxLinePolicyResolver {
	if pack == nil {
		panic("resolvers.NewTaxLinePolicyResolver: pack reader is required")
	}
	return &TaxLinePolicyResolver{pack: pack}
}

// Resolve returns the tax-line policy for the given tenant. Never returns empty
// on success (falls back to the L0 default).
func (r *TaxLinePolicyResolver) Resolve(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
	// L0 from config.platform_configs (admin-editable) else the Go const. A read
	// failure returns the const (never breaks resolution).
	initial, _ := customizations.ResolveL0(ctx, r.l0, "billing.invoice.tax_line_mode", PlatformDefaultTaxLinePolicy)
	return customizations.Resolve[string](ctx, customizations.Spec[string]{
		Initial: initial,
		Layers: []customizations.LayerFunc[string]{
			r.l1PackLayer(tenantID),
		},
		Merge: func(_, override string) string { return override },
		Name:  "billing.invoice.tax_line_mode",
	})
}

func (r *TaxLinePolicyResolver) l1PackLayer(tenantID sharedDomain.ID) customizations.LayerFunc[string] {
	return func(ctx context.Context) (*string, error) {
		policy, err := r.pack.GetInvoiceTaxLineForTenant(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		if policy == "" {
			return nil, nil
		}
		return &policy, nil
	}
}
