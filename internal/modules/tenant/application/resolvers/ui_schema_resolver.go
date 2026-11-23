// Package resolvers — ui_schema_resolver.go
//
// UISchemaResolver is the second concrete resolver on top of the
// generic customizations.Resolve[T] machinery (after FeeCatalogResolver
// from PR-3). Phase M1 (this PR) resolves country-adaptive form schemas
// from L1 (country pack) only. L2 (tenant per-field overrides) is
// deliberately deferred — see the design note at the bottom.
//
// Consumers ask "what fields for this schema for this tenant?" via
// Resolve(ctx, tenantID, schemaName). The resolver's job is:
//   1. Look up the L1 country pack for this tenant.
//   2. Return the schema with the requested name (e.g. "property_address"),
//      or an empty UISchema{} if the pack doesn't declare it.
//
// A missing schema is NOT an error — it means "the country pack doesn't
// declare a form for this concept". The consuming module falls back to
// its own defaults (Phase M3 wires each module's fallback).
package resolvers

import (
	"context"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// UISchemaResolver resolves UI schemas from L1 for a tenant.
type UISchemaResolver struct {
	pack countryPackUISchemaReader
}

// countryPackUISchemaReader is the narrow slice of CountryPackReader
// this resolver needs. Kept narrow so tests can substitute a fake
// without importing the full pack reader.
type countryPackUISchemaReader interface {
	GetUISchemasForTenant(ctx context.Context, tenantID sharedDomain.ID) (customizations.UISchemaSet, error)
}

// NewUISchemaResolver constructs a resolver. Panic on nil so bootstrap
// wiring bugs are caught at startup.
func NewUISchemaResolver(pack countryPackUISchemaReader) *UISchemaResolver {
	if pack == nil {
		panic("resolvers.NewUISchemaResolver: pack reader is required")
	}
	return &UISchemaResolver{pack: pack}
}

// Resolve returns the schema with the given name for the tenant's
// country pack. Returns:
//   - (schema, nil) — the pack declares this schema
//   - (UISchema{}, nil) — the pack does NOT declare this schema; consumer
//     falls back to its own defaults. Explicitly NOT an error.
//   - (UISchema{}, err) — genuine I/O or unmarshal failure
//
// The returned UISchema is a shallow copy — the caller can mutate the
// Fields slice without affecting the resolver's next call, though the
// individual UISchemaField values themselves are treated as immutable
// by convention.
func (r *UISchemaResolver) Resolve(
	ctx context.Context,
	tenantID sharedDomain.ID,
	schemaName string,
) (customizations.UISchema, error) {
	schemas, err := r.pack.GetUISchemasForTenant(ctx, tenantID)
	if err != nil {
		return customizations.UISchema{}, err
	}
	if schemas == nil {
		return customizations.UISchema{}, nil
	}
	schema, ok := schemas[schemaName]
	if !ok {
		return customizations.UISchema{}, nil
	}
	return schema, nil
}

// ResolveAll returns every schema the tenant's country pack declares.
// Used by the demo /schemas landing endpoint that shows what's on offer
// for a given tenant.
//
// Returns nil (not an empty map) when the pack contributes nothing.
func (r *UISchemaResolver) ResolveAll(
	ctx context.Context,
	tenantID sharedDomain.ID,
) (customizations.UISchemaSet, error) {
	schemas, err := r.pack.GetUISchemasForTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return schemas, nil
}

// ─── Design note: why L1-only in M1 ─────────────────────────────────────────
//
// Foundational invariant #4 in the framework proposal says agencies can
// override individual field defaults + tighten validation + change hint
// text at L2, but they cannot add, remove, or rename fields (that's a
// platform-admin concern via the country pack).
//
// Modelling the L2 overrides properly requires:
//   - A new tenant.organizations.settings.ui_schema_overrides field
//   - A merge function that folds the tenant's per-field overrides onto
//     the pack's schema (patching label_key, hint_key, validation, etc.,
//     but never adding/removing fields)
//   - A validator that rejects L2 overrides trying to make required
//     fields optional, or loosen the pack's validation
//   - UI to edit the L2 overrides (a per-schema editor)
//
// That's a lot for one PR. Phase M1 ships the read path (this file),
// the demo consumer (frontend preview page), and the CI pack's
// property_address schema — enough to prove the resolver contract
// end-to-end. Phase M2/M3 fills in the additional schemas + wires the
// resolver into real forms; a future phase (M4 or dedicated) adds L2
// overrides once the substrate has soaked in prod.
