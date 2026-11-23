// Package resolvers — renter_document_culture_resolver.go
//
// RenterDocumentCultureResolver resolves the renter document-culture knob
// (notice_first | invoice_first) for a tenant — Gap B of
// docs/proposals/agency/renter-statements-and-document-culture.md §2: making
// the system's current de-facto notice-first behaviour an explicit,
// resolvable setting instead of an unstated assumption.
//
// Three layers, mirroring TaxLinePolicyResolver (L0→L1) extended with the
// FeeCatalogResolver's L2 tenant-override layer:
//
//	L0 — Platform default: customizations.DefaultRenterDocumentCulture
//	     (notice_first).
//	L1 — Country pack. pack.Config.Defaults.renter_document_culture, if
//	     declared, wins (e.g. "notice_first" explicitly for FR/OHADA packs).
//	L2 — Tenant override. TenantSettings.RenterDocumentCulture, if set,
//	     wins over both.
//
// This increment is config + resolver + read ONLY — no consumer wires its
// avis/invoice rendering or sending decision off this value yet. See the
// package-level doc comment on customizations.RenterDocumentCulture.
package resolvers

import (
	"context"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// countryPackRenterDocumentCultureReader is the narrow L1 port the resolver
// needs. Kept local (mirrors countryPackTaxLineReader) so tests can
// substitute a fake without pulling in the full pack reader.
type countryPackRenterDocumentCultureReader interface {
	GetRenterDocumentCultureForTenant(ctx context.Context, tenantID sharedDomain.ID) (customizations.RenterDocumentCulture, error)
}

// tenantRenterDocumentCultureReader is the narrow L2 port the resolver needs
// — just the tenant's own override. Satisfied structurally by
// *repositories.SqlcTenantRepository's GetRenterDocumentCulture method; NOT
// part of the broad domain.TenantRepository interface (see that method's
// doc comment), so wiring this resolver touches no existing mock.
type tenantRenterDocumentCultureReader interface {
	GetRenterDocumentCulture(ctx context.Context, tenantID sharedDomain.ID) (customizations.RenterDocumentCulture, error)
}

// Source tags for ResolveWithSource — which layer the resolved value came
// from. Values match the GET /tenants/current/renter-document-culture wire
// contract (source: "tenant" | "country" | "default").
const (
	RenterDocumentCultureSourceTenant  = "tenant"
	RenterDocumentCultureSourceCountry = "country"
	RenterDocumentCultureSourceDefault = "default"
)

// RenterDocumentCultureResolver resolves the effective renter
// document-culture for a tenant. Construct once at bootstrap and reuse — the
// resolver is stateless aside from its injected ports.
type RenterDocumentCultureResolver struct {
	tenant tenantRenterDocumentCultureReader
	pack   countryPackRenterDocumentCultureReader
	l0     *customizations.PlatformConfigProvider // L0 from config.platform_configs; nil = DefaultRenterDocumentCulture
}

// SetL0Provider wires the DB-backed L0 provider (CFG.1c). Optional / nil-safe.
func (r *RenterDocumentCultureResolver) SetL0Provider(p *customizations.PlatformConfigProvider) {
	r.l0 = p
}

// NewRenterDocumentCultureResolver constructs a resolver. Panics on a nil
// port so bootstrap wiring bugs surface at startup, not at first request —
// matches NewTaxLinePolicyResolver / NewCurrencyResolver.
func NewRenterDocumentCultureResolver(tenant tenantRenterDocumentCultureReader, pack countryPackRenterDocumentCultureReader) *RenterDocumentCultureResolver {
	if tenant == nil {
		panic("resolvers.NewRenterDocumentCultureResolver: tenant reader is required")
	}
	if pack == nil {
		panic("resolvers.NewRenterDocumentCultureResolver: pack reader is required")
	}
	return &RenterDocumentCultureResolver{tenant: tenant, pack: pack}
}

// Resolve returns the effective renter document-culture for tenantID.
// Never returns an invalid/empty value on success — falls back to the L0
// default. Convenience wrapper over ResolveWithSource for callers that don't
// need provenance.
func (r *RenterDocumentCultureResolver) Resolve(ctx context.Context, tenantID sharedDomain.ID) (customizations.RenterDocumentCulture, error) {
	value, _, err := r.ResolveWithSource(ctx, tenantID)
	return value, err
}

// ResolveWithSource returns the effective renter document-culture AND the
// layer that won (RenterDocumentCultureSourceTenant | ...Country |
// ...Default) — the read model
// GET /api/v1/tenants/current/renter-document-culture needs.
//
// Layer order: L2 (tenant) first; if unset or invalid, L1 (country pack);
// if unset or invalid, L0 (platform default). An L1/L2 value that fails
// IsValid() (corrupt/legacy data) is treated as "not set" — it is skipped
// rather than returned or treated as an error, so a bad stored value can
// never break resolution; the chain just falls through to the next layer.
func (r *RenterDocumentCultureResolver) ResolveWithSource(ctx context.Context, tenantID sharedDomain.ID) (customizations.RenterDocumentCulture, string, error) {
	tenantValue, err := r.tenant.GetRenterDocumentCulture(ctx, tenantID)
	if err != nil {
		return "", "", err
	}
	if tenantValue.IsValid() {
		return tenantValue, RenterDocumentCultureSourceTenant, nil
	}

	packValue, err := r.pack.GetRenterDocumentCultureForTenant(ctx, tenantID)
	if err != nil {
		return "", "", err
	}
	if packValue.IsValid() {
		return packValue, RenterDocumentCultureSourceCountry, nil
	}

	l0Value, _ := customizations.ResolveL0(ctx, r.l0, "documents.renter.default_locale", customizations.DefaultRenterDocumentCulture)
	return l0Value, RenterDocumentCultureSourceDefault, nil
}
