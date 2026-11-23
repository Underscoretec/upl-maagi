// Package customizations — payment_method.go
//
// Type definitions for the payment-method catalog's L1 (country pack) / L2
// (tenant override) contract. Mirrors the ui_schema.go pattern: this package
// owns the shared wire shape so neither the tenant module (L1/L2 sources) nor
// the financial module (L0 platform default + DTO owner) has to import the
// other. See docs/proposals/customizations/01-framework-proposal.md
// §"Payment Method Catalog Phase 2 alignment" and
// docs/implementation/agency/payments/payment-method-catalog-phase-2/IMPLEMENTATION_PLAN.md
// (Stage B).
package customizations

// PaymentMethodRequiredField describes a supplementary data field that must
// be captured when a payment method is used (e.g. bank name + cheque number
// for "check"). Same shape as financial's RequiredField descriptor —
// duplicated here (not imported) because this package is the shared kernel;
// financial owns the canonical descriptor type used by the catalog service +
// DTO, this one is the wire shape carried inside country-pack / tenant-
// settings JSONB.
type PaymentMethodRequiredField struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}

// PaymentMethodDef is one payment-method catalog entry as it lives in a
// country pack (L1, tenant.regulatory_profiles.config.defaults.payment_methods)
// or a tenant override (L2, tenant.organizations.settings.payment_method_catalog).
type PaymentMethodDef struct {
	Code           string                       `json:"code"`
	LabelEN        string                       `json:"label_en"`
	LabelFR        string                       `json:"label_fr"`
	SortOrder      int                          `json:"sort_order"`
	SettlesAsync   bool                         `json:"settles_async,omitempty"`
	RequiresFields []PaymentMethodRequiredField `json:"requires_fields,omitempty"`

	// Enabled is a tri-state toggle read by the financial module's merge
	// function (MergePaymentMethodsByCode): nil means "this layer isn't
	// expressing an opinion" (implicitly enabled unless nothing later
	// replaces the entry), true means explicitly enabled, false means
	// explicitly hidden. Merge is full-record replacement by Code (mirrors
	// tenant/application/resolvers.MergeFeeCatalogByCode) — so a layer that
	// only wants to hide an earlier method can submit a minimal entry
	// ({code, enabled: false}); the other zero-valued fields are irrelevant
	// because the consumer drops disabled entries before mapping to the DTO.
	Enabled *bool `json:"enabled,omitempty"`
}

// PaymentMethodSet is the top-level list shape as it lives inside the country
// pack / tenant settings JSONB. A slice (not a map keyed by code) because
// order matters for the merge/append semantics and for tie-breaking equal
// SortOrder values in a stable way.
type PaymentMethodSet []PaymentMethodDef

// Payment Method Catalog Phase 2, Stage C (C1b) — provenance-tagged read.
//
// The tenant-facing editor (PUT /tenants/current/payment-method-catalog) needs
// to render the FULL inherited baseline (L0 + L1), INCLUDING methods the
// tenant has disabled, tagged with where each entry came from. This differs
// from the financial module's GET /payments/methods (enabled-only, no
// provenance) — that endpoint's shape is deliberately unchanged by Stage C.
const (
	// PaymentMethodSourceDefault marks an entry inherited unchanged from L0
	// (platform default) or L1 (country pack) — the tenant has no L2 entry
	// for this code.
	PaymentMethodSourceDefault = "default"
	// PaymentMethodSourceOverride marks an entry that exists at L0/L1 AND has
	// an L2 tenant entry for the same code — the L2 entry's fields win.
	PaymentMethodSourceOverride = "override"
	// PaymentMethodSourceCustom marks an L2-only entry: a code the tenant
	// added that is not present in L0 or L1.
	PaymentMethodSourceCustom = "custom"
)

// PaymentMethodWithProvenance is one entry in the provenance-tagged read
// (GET /tenants/current/payment-method-catalog). Unlike PaymentMethodDef,
// Enabled is a concrete bool (not a tri-state pointer) — this is the
// RESOLVED view for a specific tenant, so "no opinion" has already been
// collapsed to its effective value (true, unless an L1/L2 layer explicitly
// disabled the method).
type PaymentMethodWithProvenance struct {
	Code           string                       `json:"code"`
	LabelEN        string                       `json:"label_en"`
	LabelFR        string                       `json:"label_fr"`
	SortOrder      int                          `json:"sort_order"`
	SettlesAsync   bool                         `json:"settles_async"`
	RequiresFields []PaymentMethodRequiredField `json:"requires_fields,omitempty"`
	Enabled        bool                         `json:"enabled"`
	// Source is one of PaymentMethodSourceDefault | PaymentMethodSourceOverride
	// | PaymentMethodSourceCustom.
	Source string `json:"source"`
}
