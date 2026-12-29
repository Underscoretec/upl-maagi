package customizations

import "fmt"

// scope.go — the per-key OVERRIDE SCOPE (docs/proposals/architecture/config-schema-consolidation.md
// §"The override-scope model"). Each config key declares which layers of the L0→L3 ladder may SET it.
// L0 (the platform default-of-record) is ALWAYS allowed; this maps the optional overrides at L1
// (country), L2 (tenant), L3 (entity/lease). The write boundary enforces it — a set at a non-scoped
// layer is rejected — and the resolver merges only the scoped layers. This replaces the overloaded
// single MinRole as the "which layer / who" governance primitive.

// Layer identifies a tier of the L0→L3 resolution ladder.
type Layer string

const (
	LayerPlatform Layer = "platform" // L0 — seeded default of record (always allowed)
	LayerCountry  Layer = "country"  // L1 — jurisdiction (country/region) pack
	LayerTenant   Layer = "tenant"   // L2 — per-tenant override
	LayerEntity   Layer = "entity"   // L3 — per-entity (lease/property) override
)

// LayerScope is the set of OVERRIDE layers a key allows. L0 is implicit (always allowed) and is not a
// field — every key has a default of record.
type LayerScope struct {
	Country bool // L1
	Tenant  bool // L2
	Entity  bool // L3
	// EntityKinds restricts WHICH entity kinds may override an Entity-scoped key. Empty + Entity=true
	// means the key's default kind (DefaultEntityKind, "lease" today) — so existing billing keys need no
	// change. A key targeting a different kind (e.g. a property-scoped knob) lists it here.
	EntityKinds []string
}

// Allows reports whether the key may be SET at layer l. L0 is always allowed.
func (s LayerScope) Allows(l Layer) bool {
	switch l {
	case LayerPlatform:
		return true
	case LayerCountry:
		return s.Country
	case LayerTenant:
		return s.Tenant
	case LayerEntity:
		return s.Entity
	default:
		return false
	}
}

// AllowsEntityKind reports whether the key may be overridden at the entity layer for a specific entity
// kind. An Entity-scoped key with no explicit EntityKinds applies to DefaultEntityKind only.
func (s LayerScope) AllowsEntityKind(kind string) bool {
	if !s.Entity {
		return false
	}
	if len(s.EntityKinds) == 0 {
		return kind == DefaultEntityKind
	}
	for _, k := range s.EntityKinds {
		if k == kind {
			return true
		}
	}
	return false
}

// defaultScope applies to a registered key with no explicit entry in knobScope: the minimal ladder
// L0 + L2 (a tenant may override; no country/entity). A key opts into L1/L3 only by declaring it — so
// we never accidentally over-expose a new key to country/entity overrides.
var defaultScope = LayerScope{Tenant: true}

// knobScope is the central, auditable declaration of each config key's override scope — the
// config-schema-consolidation.md override matrix, as code. Keyed by the CANONICAL key.
var knobScope = map[string]LayerScope{
	// statements.* — tenant business policy (L0 default + L2)
	"statements.owner.attribution_basis":    {Tenant: true},
	"statements.renter.generation_schedule": {Tenant: true},
	"statements.owner.generation_schedule":  {Tenant: true},
	"statements.owner.review_rules":         {Tenant: true},

	// billing.invoice — tax law is L1-authoritative; NOT tenant-overridable (resolved product call)
	"billing.invoice.tax_line_mode": {Country: true},

	// billing.payment_schedule.* — country default + tenant policy + per-lease override
	"billing.payment_schedule.billing_basis":     {Country: true, Tenant: true, Entity: true},
	"billing.payment_schedule.frequency":         {Country: true, Tenant: true, Entity: true},
	"billing.payment_schedule.due_day":           {Country: true, Tenant: true, Entity: true},
	"billing.payment_schedule.grace_period_days": {Country: true, Tenant: true, Entity: true},
	"billing.payment_schedule.lead_time_days":    {Country: true, Tenant: true, Entity: true},
	// day-overflow is a tenant-wide policy, not a per-lease knob (gap #13)
	"billing.payment_schedule.day_overflow_policy": {Country: true, Tenant: true},

	// billing.first_payment.* — the first-invoice composition: L1 default, L2 + L3 override
	"billing.first_payment.security_deposit_months": {Country: true, Tenant: true, Entity: true},
	"billing.first_payment.advance_rent_months":     {Country: true, Tenant: true, Entity: true},
	"billing.first_payment.additional_charge_codes": {Country: true, Tenant: true, Entity: true},
	// agency-owner approval policy: tenant-wide, no entity override (a property or owner must not opt out)
	"approvals.lease_terms.mode": {Country: true, Tenant: true},
	// proforma validity: a country default, overridable per agency (no per-lease override)
	"leasing.proforma_validity_days": {Country: true, Tenant: true},
	// the agency's go-live month: set per agency (an import sets it before loading data)
	"billing.go_live_month": {Tenant: true},
	// who holds a new lease's deposit: a country default, overridable per agency (each lease keeps its own value)
	"leasing.deposit_custody_default": {Country: true, Tenant: true},
	// declaration fee policy: agency-level only; the country's fee scale is the cap (no country override)
	"tax.declaration_fee.policy":           {Tenant: true},
	"tax.declaration_fee.discount_percent": {Tenant: true},
	"tax.receipts.dgi_lookup":              {Tenant: true},
	// internal declaration calendar: the pack gives the defaults, the agency may override (statutory dates never change)
	"tax.declaration.reminder_days":               {Tenant: true},
	"tax.supplementary_declaration.internal_days": {Tenant: true},
	"tax.declaration.internal_target_overrides":   {Tenant: true},
	// whether people are named with their title: a country default, overridable per agency
	"localization.party_titles": {Country: true, Tenant: true},
	// presentation order of the first-invoice lines: a country default, overridable per agency
	"billing.first_payment.line_order": {Country: true, Tenant: true},

	// billing.renewal.* — the renewal-invoice composition: L1 default, L2 + L3 override
	"billing.renewal.recollect_deposit":   {Country: true, Tenant: true, Entity: true},
	"billing.renewal.advance_rent_months": {Country: true, Tenant: true, Entity: true},
	"billing.renewal.fee_codes":           {Country: true, Tenant: true, Entity: true},

	// payments.collection.* — tenant policy
	"payments.collection.allow_partial_payments": {Tenant: true},
	"payments.collection.allow_overpayments":     {Tenant: true},

	// payments.links.* — tenant policy for payment links
	"payments.links.auto_send_with_notice": {Tenant: true},
	"payments.links.channel":               {Tenant: true},
	"payments.links.manual_validity_hours": {Tenant: true},

	// localization.* — jurisdiction default + tenant override
	"localization.default_currency": {Country: true, Tenant: true},
	// phone fields: a platform default with a country-pack override
	"localization.default_dial_code":         {Country: true},
	"localization.preferred_phone_countries": {Country: true},
	"localization.default_timezone":          {Country: true, Tenant: true},
	"localization.primary_language":          {Country: true, Tenant: true},
	"localization.supported_languages":       {Country: true, Tenant: true},

	// identity.* — tenant policy
	"identity.allow_self_registration": {Tenant: true},
	"identity.default_user_role":       {Tenant: true},

	// limits.users.max_count — derived from the plan quota; no free-form override (L0 only). Gap #12.
	"limits.users.max_count": {},

	// compliance.regulatory_profile — the L2 pack selector (resolved product call)
	"compliance.regulatory_profile": {Tenant: true},

	// documents.renter.default_locale — jurisdictional forms contract (L0 default + L1
	// pack); NOT tenant-overridable (register-only, no L2 writer — CFG.3 composite #1).
	"documents.renter.default_locale": {Country: true},
	// documents.print.* — what documents print about the agency: tenant policy
	"documents.print.legal_line":      {Tenant: true},
	"documents.print.payment_details": {Tenant: true},

	// accounting.period_close.policy — tenant operational policy (L0 default + L2); CFG.3 composite #6.
	"accounting.period_close.policy": {Tenant: true},

	// disbursements.require_funds_clearance — per-tenant override of the global env gate; CFG.3 #5.
	"disbursements.require_funds_clearance": {Tenant: true},

	// workflows.temporal.enabled — per-tenant Temporal dispatch toggle (L0 default-true + L2 opt-out); CFG.3c-prep.
	"workflows.temporal.enabled": {Tenant: true},

	// workflows.stage_overrides — per-tenant workflow stage toggles (L0 empty + L2); CFG.3c-prep composite.
	"workflows.stage_overrides": {Tenant: true},

	// features.flags — per-tenant feature-flag map (L0 empty + L2); CFG.3c-prep composite.
	"features.flags": {Tenant: true},

	// inspections.move_in.templates — tenant override of the inspection template (L0 default +
	// L1 pack + L2); CFG.3 composite #2.
	"inspections.move_in.templates": {Country: true, Tenant: true},

	// billing.fee_catalog — tenant fee-catalog override (L0 default + L1 pack + L2); CFG.5c+3c homing.
	// L3 (entity) not applicable — a lease references catalog entries by code, it carries no catalog.
	"billing.fee_catalog": {Country: true, Tenant: true},

	// billing.charge_schedule — restoration charge barème (L0 empty + L1 pack + L2); CFG.3 composite #3.
	"billing.charge_schedule": {Country: true, Tenant: true},

	// payments.methods.available — tenant payment-method catalog override (L0 + L1 pack + L2); CFG.3 composite #4.
	"payments.methods.available": {Country: true, Tenant: true},
}

// ScopeForKey returns the override scope for a (possibly legacy) key; an unknown/undeclared key gets
// the minimal L0+L2 default.
func ScopeForKey(key string) LayerScope {
	if s, ok := knobScope[CanonicalKey(key)]; ok {
		return s
	}
	return defaultScope
}

// AllowsLayer reports whether this knob may be set at layer l (L0 always allowed).
func (d ConfigDef) AllowsLayer(l Layer) bool { return ScopeForKey(d.Key).Allows(l) }

// AssertLayerAllowed returns a non-nil error when `key` may not be SET at `layer` — the single
// write-boundary scope gate for both the L2 (tenant) and L3 (entity) write paths. For the entity layer it
// also enforces the entity kind (entityKind is ignored for other layers). nil = allowed.
func AssertLayerAllowed(key string, layer Layer, entityKind string) error {
	sc := ScopeForKey(key)
	if layer == LayerEntity {
		if !sc.AllowsEntityKind(entityKind) {
			return fmt.Errorf("config key %q is not overridable at the entity layer for kind %q", key, entityKind)
		}
		return nil
	}
	if !sc.Allows(layer) {
		return fmt.Errorf("config key %q is not overridable at the %s layer", key, layer)
	}
	return nil
}
