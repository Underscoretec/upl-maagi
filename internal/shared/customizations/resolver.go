// Package customizations provides the generic 4-layer resolution machinery
// for per-tenant configurable settings.
//
// Architecture: see docs/architecture/customizations-resolver.md
// Authoritative proposal: docs/proposals/customizations/01-framework-proposal.md
//
// The package exposes one generic function — Resolve[T] — that walks an
// ordered list of layer providers and merges their results using a
// caller-supplied merge function. The four layers are conceptually:
//
//	L0 — Platform default (Go code)
//	L1 — Country pack (RegulatoryProfile.Config JSONB)
//	L2 — Tenant override (tenant.organizations.settings JSONB)
//	L3 — Entity override (rental.leases.settings JSONB, etc.)
//
// Each layer is a LayerFunc that returns *T:
//   - nil → this layer contributes nothing (skipped)
//   - non-nil → the result is merged on top of the running result
//
// The merge function is domain-specific. PaymentProfile merges field-by-
// field (non-zero override); FeeCatalog merges by entry code (tenant entry
// with the same code overrides the country-pack entry).
//
// Late-binding via closures: a LayerFunc is invoked at resolve time, not
// at construction time. Callers can wrap database reads in the closure so
// layers that don't apply (e.g. no L3 entity in scope) don't run their
// queries. This matters when L1 and L2 are JSONB reads in hot paths.
package customizations

import (
	"context"
	"fmt"
)

// LayerFunc produces the value contributed by one layer of the 4-layer
// resolution. nil means "this layer contributes nothing — skip"; non-nil
// is merged on top of the running result.
type LayerFunc[T any] func(ctx context.Context) (*T, error)

// MergeFunc combines a base value with an override, returning the result.
// Domain-specific: a PaymentProfile merge takes non-zero fields from the
// override; a FeeCatalog merge replaces entries by code and appends new
// ones.
type MergeFunc[T any] func(base, override T) T

// Spec describes one resolver invocation. Build it once per
// resolver-instance and call Resolve repeatedly with different contexts.
type Spec[T any] struct {
	// Initial is the L0 platform default. It is ALWAYS returned (possibly
	// after L1/L2/L3 overrides) — never nil. This is the framework's
	// guarantee that resolution can never fail with "no value at all"; the
	// platform default is the floor.
	Initial T

	// Layers is the ordered list of override providers, applied in order.
	// The convention is [L1, L2, L3] (L0 is Initial). A layer's closure
	// may capture the context it needs (tenantID, leaseID, repository
	// handles) — it's invoked once per Resolve call.
	Layers []LayerFunc[T]

	// Merge combines a base value with an override-layer result.
	// Domain-specific.
	Merge MergeFunc[T]

	// Name is used in error messages and event labels. Convention: short
	// lower-snake-case (e.g. "fee_catalog", "payment_profile").
	Name string
}

// Resolve walks the Spec's layers in order, calling Merge for each layer
// that contributes a non-nil value, and returns the resulting T.
//
// Errors from any layer are wrapped and returned immediately — the
// partially-merged result up to the failing layer is NOT returned. This
// is intentional: a half-resolved value is a worse footgun than an error
// the caller has to handle.
func Resolve[T any](ctx context.Context, spec Spec[T]) (T, error) {
	if spec.Merge == nil {
		// Programming error — caught at construction sites; this is a
		// safety net for tests that build a Spec on the fly.
		return spec.Initial, fmt.Errorf("customizations.Resolve[%s]: Merge is required", spec.Name)
	}

	result := spec.Initial
	for i, layer := range spec.Layers {
		if layer == nil {
			continue
		}
		override, err := layer(ctx)
		if err != nil {
			return spec.Initial, fmt.Errorf("customizations.Resolve[%s]: layer %d returned an error: %w", spec.Name, i, err)
		}
		if override == nil {
			continue
		}
		result = spec.Merge(result, *override)
	}
	return result, nil
}
