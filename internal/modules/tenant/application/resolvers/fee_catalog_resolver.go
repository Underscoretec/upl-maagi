// Package resolvers contains the tenant module's customization resolvers —
// concrete implementations on top of the generic
// internal/shared/customizations.Resolve[T] machinery.
//
// FeeCatalogResolver is the first concrete resolver to land (PR-2 of the
// MVP slice). It resolves the effective fee catalog for a tenant by
// merging four layers in order:
//
//	L0 — Platform default (today: domain.DefaultFeeCatalog())
//	L1 — Country pack (CountryPackReader — STUBBED in PR-2, wired in PR-3)
//	L2 — Tenant override (TenantSettings.LeaseDefaults.FeeCatalog)
//	L3 — Entity override (not applicable to fee catalogs in v1)
//
// Merge semantics: by `code`. A later layer's entry with the same code as
// an earlier layer's entry REPLACES it (full-field replacement, not
// field-by-field). A later layer's entry with a NEW code is APPENDED to
// the result. Order from each layer is preserved.
package resolvers

import (
	"context"

	"maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Ports ───────────────────────────────────────────────────────────────────

// LeaseDefaultsReader exposes the narrow slice of TenantRepository the
// resolver needs. Defined here so the resolver's tests can substitute a
// fake without pulling in the full repository.
type LeaseDefaultsReader interface {
	GetLeaseDefaults(ctx context.Context, tenantID sharedDomain.ID) (domain.LeaseDefaults, error)
}

// CountryPackReader returns L1 contributions from the tenant's country
// pack. Each method returns (nil, nil) — "this layer contributes
// nothing" — when the tenant has no country pack OR the pack does not
// carry the requested field. Errors are reserved for genuine I/O
// failures and malformed JSONB.
//
// Methods are added per-section as the framework expands. PR-2/PR-3
// introduced fee_catalog; PR-4's rethink adds payment_profile (cadence +
// first-payment composition); Phase M1 adds ui_schemas; Payment Method
// Catalog Phase 2 Stage B adds GetPaymentMethodsForTenant. Future PRs add
// commission_rules, allocation policy, etc. — same shape per method.
type CountryPackReader interface {
	GetFeeCatalogForTenant(ctx context.Context, tenantID sharedDomain.ID) ([]domain.CatalogFee, error)
	GetPaymentProfileForTenant(ctx context.Context, tenantID sharedDomain.ID) (*domain.PaymentProfileSnapshot, error)
	GetUISchemasForTenant(ctx context.Context, tenantID sharedDomain.ID) (customizations.UISchemaSet, error)
	// GetPaymentMethodsForTenant returns the L1 country-pack contribution to
	// the payment-method catalog (config.defaults.payment_methods). Returns
	// (nil, nil) when the tenant has no country pack in scope OR the pack
	// does not carry payment_methods — "this layer contributes nothing".
	// Consumed by financial's PaymentMethodCatalog.ListForTenant via the
	// financialServices.PaymentMethodPackReader port (adapted at the
	// composition root so financial never imports this package). See
	// docs/proposals/customizations/01-framework-proposal.md
	// §"Payment Method Catalog Phase 2 alignment".
	GetPaymentMethodsForTenant(ctx context.Context, tenantID sharedDomain.ID) (customizations.PaymentMethodSet, error)
}

// NoOpCountryPackReader is a stub implementation that contributes nothing
// to the resolver chain. Used in tests and as a safe default when the
// real reader can't be constructed.
type NoOpCountryPackReader struct{}

func (NoOpCountryPackReader) GetFeeCatalogForTenant(ctx context.Context, _ sharedDomain.ID) ([]domain.CatalogFee, error) {
	return nil, nil
}

func (NoOpCountryPackReader) GetPaymentProfileForTenant(ctx context.Context, _ sharedDomain.ID) (*domain.PaymentProfileSnapshot, error) {
	return nil, nil
}

func (NoOpCountryPackReader) GetUISchemasForTenant(ctx context.Context, _ sharedDomain.ID) (customizations.UISchemaSet, error) {
	return nil, nil
}

func (NoOpCountryPackReader) GetPaymentMethodsForTenant(ctx context.Context, _ sharedDomain.ID) (customizations.PaymentMethodSet, error) {
	return nil, nil
}

// ─── Resolver ────────────────────────────────────────────────────────────────

// FeeCatalogResolver resolves the effective fee catalog for a tenant.
// Construct once at bootstrap and reuse — the resolver is stateless aside
// from its injected ports.
type FeeCatalogResolver struct {
	tenant   LeaseDefaultsReader
	pack     CountryPackReader
	platform []domain.CatalogFee
	l0       *customizations.PlatformConfigProvider // L0 override from config.platform_configs; nil = r.platform
}

// SetL0Provider wires the DB-backed L0 provider (CFG.1c). Optional / nil-safe.
func (r *FeeCatalogResolver) SetL0Provider(p *customizations.PlatformConfigProvider) { r.l0 = p }

// NewFeeCatalogResolver constructs a FeeCatalogResolver. Pass
// NoOpCountryPackReader{} for the pack reader during the PR-2 rollout
// window; PR-3 swaps in the real implementation.
//
// The platformDefault is captured once at construction so tests can
// substitute a fixture without mutating package state.
func NewFeeCatalogResolver(
	tenant LeaseDefaultsReader,
	pack CountryPackReader,
	platformDefault []domain.CatalogFee,
) *FeeCatalogResolver {
	if pack == nil {
		pack = NoOpCountryPackReader{}
	}
	return &FeeCatalogResolver{
		tenant:   tenant,
		pack:     pack,
		platform: platformDefault,
	}
}

// Resolve walks L0 → L1 → L2 for the given tenant and returns the
// merged fee catalog. The returned slice is safe to mutate; the resolver
// always returns a fresh slice independent of the layers' internal state.
//
// L3 (entity override) is not applicable to fee catalogs in v1 — a lease
// references catalog entries by code rather than carrying its own
// catalog. If that changes, add a third layer here.
func (r *FeeCatalogResolver) Resolve(ctx context.Context, tenantID sharedDomain.ID) ([]domain.CatalogFee, error) {
	l0Catalog, _ := customizations.ResolveL0(ctx, r.l0, "billing.fee_catalog", r.platform)
	return customizations.Resolve(ctx, customizations.Spec[[]domain.CatalogFee]{
		Initial: cloneCatalog(l0Catalog),
		Layers: []customizations.LayerFunc[[]domain.CatalogFee]{
			r.l1FromPack(tenantID),
			r.l2FromTenant(tenantID),
		},
		Merge: MergeFeeCatalogByCode,
		Name:  "billing.fee_catalog",
	})
}

// ResolveWithProvenance walks L0 → L1 → L2 like Resolve, but also returns, per
// fee code, the layer that LAST defined it (platform | country | tenant). This is
// what the effective-config composite view needs to show where each fee rule
// comes from (CFG A1c.2 — per-fee layer provenance). The returned catalog is the
// same merged result Resolve produces; the map is keyed by fee code.
//
// Provenance is assigned by replaying the merge in layer order: every code an
// L0 entry introduces is tagged "platform"; L1 then re-tags (replace) or adds
// (append) its codes as "country"; L2 likewise as "tenant". A code touched by a
// later layer wins that layer — identical to MergeFeeCatalogByCode's last-writer
// semantics, so the catalog and the provenance stay consistent.
func (r *FeeCatalogResolver) ResolveWithProvenance(ctx context.Context, tenantID sharedDomain.ID) ([]domain.CatalogFee, map[string]customizations.Layer, error) {
	l0Catalog, _ := customizations.ResolveL0(ctx, r.l0, "billing.fee_catalog", r.platform)

	provenance := make(map[string]customizations.Layer)
	tag := func(fees []domain.CatalogFee, layer customizations.Layer) {
		for _, f := range fees {
			provenance[f.Code] = layer
		}
	}

	merged := cloneCatalog(l0Catalog)
	tag(merged, customizations.LayerPlatform)

	l1Fees, err := r.pack.GetFeeCatalogForTenant(ctx, tenantID)
	if err != nil {
		return nil, nil, err
	}
	if len(l1Fees) > 0 {
		merged = MergeFeeCatalogByCode(merged, l1Fees)
		tag(l1Fees, customizations.LayerCountry)
	}

	ld, err := r.tenant.GetLeaseDefaults(ctx, tenantID)
	if err != nil {
		return nil, nil, err
	}
	if len(ld.FeeCatalog) > 0 {
		merged = MergeFeeCatalogByCode(merged, ld.FeeCatalog)
		tag(ld.FeeCatalog, customizations.LayerTenant)
	}

	return merged, provenance, nil
}

// l1FromPack returns a LayerFunc that reads the L1 country-pack catalog.
// Returns nil + nil error when the pack reader contributes nothing —
// telling the generic resolver to skip this layer cleanly.
func (r *FeeCatalogResolver) l1FromPack(tenantID sharedDomain.ID) customizations.LayerFunc[[]domain.CatalogFee] {
	return func(ctx context.Context) (*[]domain.CatalogFee, error) {
		fees, err := r.pack.GetFeeCatalogForTenant(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		if len(fees) == 0 {
			return nil, nil
		}
		out := cloneCatalog(fees)
		return &out, nil
	}
}

// l2FromTenant returns a LayerFunc that reads the tenant-level catalog
// from TenantSettings.LeaseDefaults.FeeCatalog. Returns nil + nil error
// when the tenant has no override (empty catalog), letting earlier
// layers stand.
func (r *FeeCatalogResolver) l2FromTenant(tenantID sharedDomain.ID) customizations.LayerFunc[[]domain.CatalogFee] {
	return func(ctx context.Context) (*[]domain.CatalogFee, error) {
		ld, err := r.tenant.GetLeaseDefaults(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		if len(ld.FeeCatalog) == 0 {
			return nil, nil
		}
		out := cloneCatalog(ld.FeeCatalog)
		return &out, nil
	}
}

// ─── Merge function ─────────────────────────────────────────────────────────

// MergeFeeCatalogByCode merges two fee-catalog slices by entry `Code`.
// Override semantics:
//   - For each entry in `override`, if `base` has an entry with the same
//     code, REPLACE it (full-record replacement; tenant's view of that
//     code is canonical).
//   - For each entry in `override` not present in `base`, APPEND it.
//   - Entries in `base` not present in `override` are preserved.
//
// Order: entries in `base` keep their position (potentially with their
// payload replaced from `override`); new entries from `override` are
// appended in the order they appear.
//
// Exported because callers (tests, sibling resolvers, future composition
// rules) may want to merge two catalogs directly without going through
// the full Resolve path.
func MergeFeeCatalogByCode(base, override []domain.CatalogFee) []domain.CatalogFee {
	if len(override) == 0 {
		return cloneCatalog(base)
	}

	// Index base by code so we can decide replace vs append in O(n+m).
	baseIdx := make(map[string]int, len(base))
	for i, fee := range base {
		baseIdx[fee.Code] = i
	}

	result := cloneCatalog(base)
	for _, ov := range override {
		if i, found := baseIdx[ov.Code]; found {
			result[i] = ov
			continue
		}
		result = append(result, ov)
	}
	return result
}

// cloneCatalog returns a shallow copy of the slice so callers can mutate
// the returned slice without affecting the layer's internal state.
// CatalogFee values are themselves immutable for the resolver's purposes
// (Translations map is treated as read-only by all consumers).
func cloneCatalog(in []domain.CatalogFee) []domain.CatalogFee {
	if len(in) == 0 {
		return []domain.CatalogFee{}
	}
	out := make([]domain.CatalogFee, len(in))
	copy(out, in)
	return out
}
