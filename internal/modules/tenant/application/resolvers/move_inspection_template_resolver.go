// Package resolvers — move_inspection_template_resolver.go
//
// MoveInspectionTemplateResolver resolves the effective move-in/move-out
// inspection template for a tenant by merging three layers in order:
//
//	L0 — Platform default: customizations.DefaultInspectionTemplate(furnished).
//	L1 — Country pack:      config.defaults.move_inspection_template.
//	L2 — Tenant override:   tenant.organizations.settings.move_inspection_template.
//
// Merge semantics are per-SECTION replacement (customizations.MergeInspectionTemplate):
// a later layer's non-empty condition_scale / meters / rooms replaces that whole
// section; empty sections inherit the layer below. furnished is a property of the
// request, carried by the L0 base — an override never changes it.
//
// Built on the generic customizations.Resolve[T] machinery, mirroring
// FeeCatalogResolver (the other composite-value resolver).
package resolvers

import (
	"context"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Ports ───────────────────────────────────────────────────────────────────

// MoveInspectionTemplateL2Reader exposes the narrow slice of the tenant
// repository the resolver needs for the L2 override. Defined here so the
// resolver's tests can substitute a fake. Returns an all-empty-section template
// (+ nil) when the tenant has no override.
type MoveInspectionTemplateL2Reader interface {
	GetMoveInspectionTemplateOverride(ctx context.Context, tenantID sharedDomain.ID) (customizations.MoveInspectionTemplate, error)
}

// MoveInspectionTemplateL1Reader exposes the country-pack (L1) contribution.
// Satisfied by *PostgresCountryPackReader. Narrow local port — same reason as
// the L2 reader — so this resolver doesn't depend on the broad CountryPackReader
// interface or force a stub method onto NoOpCountryPackReader.
type MoveInspectionTemplateL1Reader interface {
	GetMoveInspectionTemplateForTenant(ctx context.Context, tenantID sharedDomain.ID) (customizations.MoveInspectionTemplate, error)
}

// ─── Resolver ────────────────────────────────────────────────────────────────

// MoveInspectionTemplateResolver resolves the effective inspection template for a
// tenant. Construct once at bootstrap and reuse — stateless aside from its ports.
type MoveInspectionTemplateResolver struct {
	tenant MoveInspectionTemplateL2Reader
	pack   MoveInspectionTemplateL1Reader
	l0     *customizations.PlatformConfigProvider // L0 from config.platform_configs; nil = DefaultInspectionTemplate
}

// SetL0Provider wires the DB-backed L0 provider (CFG.1c). Optional / nil-safe.
func (r *MoveInspectionTemplateResolver) SetL0Provider(p *customizations.PlatformConfigProvider) {
	r.l0 = p
}

// NewMoveInspectionTemplateResolver constructs the resolver. Either reader may be
// nil — a nil reader simply contributes nothing to its layer.
func NewMoveInspectionTemplateResolver(tenant MoveInspectionTemplateL2Reader, pack MoveInspectionTemplateL1Reader) *MoveInspectionTemplateResolver {
	return &MoveInspectionTemplateResolver{tenant: tenant, pack: pack}
}

// Resolve walks L0 → L1 → L2 for the given tenant and furnished flag and returns
// the merged template. The L0 base is furnished-aware; overrides are not.
func (r *MoveInspectionTemplateResolver) Resolve(ctx context.Context, tenantID sharedDomain.ID, furnished bool) (customizations.MoveInspectionTemplate, error) {
	// Variant key so the furnished/unfurnished platform defaults are overridable
	// independently; each falls back to the Go default for that variant.
	variant := "unfurnished"
	if furnished {
		variant = "furnished"
	}
	initial, _ := customizations.ResolveL0(ctx, r.l0, "inspections.move_in.templates."+variant, customizations.DefaultInspectionTemplate(furnished))
	return customizations.Resolve(ctx, customizations.Spec[customizations.MoveInspectionTemplate]{
		Initial: initial,
		Layers: []customizations.LayerFunc[customizations.MoveInspectionTemplate]{
			r.l1FromPack(tenantID),
			r.l2FromTenant(tenantID),
		},
		Merge: customizations.MergeInspectionTemplate,
		Name:  "inspections.move_in.templates",
	})
}

// l1FromPack reads the country-pack override; nil (skip) when the pack
// contributes nothing (all sections empty).
func (r *MoveInspectionTemplateResolver) l1FromPack(tenantID sharedDomain.ID) customizations.LayerFunc[customizations.MoveInspectionTemplate] {
	return func(ctx context.Context) (*customizations.MoveInspectionTemplate, error) {
		if r.pack == nil {
			return nil, nil
		}
		ov, err := r.pack.GetMoveInspectionTemplateForTenant(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		if ov.IsEmptyOverride() {
			return nil, nil
		}
		return &ov, nil
	}
}

// l2FromTenant reads the tenant-level override; nil (skip) when the tenant has no
// override set (all sections empty).
func (r *MoveInspectionTemplateResolver) l2FromTenant(tenantID sharedDomain.ID) customizations.LayerFunc[customizations.MoveInspectionTemplate] {
	return func(ctx context.Context) (*customizations.MoveInspectionTemplate, error) {
		if r.tenant == nil {
			return nil, nil
		}
		ov, err := r.tenant.GetMoveInspectionTemplateOverride(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		if ov.IsEmptyOverride() {
			return nil, nil
		}
		return &ov, nil
	}
}
