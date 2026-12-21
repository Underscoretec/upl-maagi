// Package handlers — customizations_config_handler.go
//
// Registry-driven config reads (config-endpoints consolidation, Phase 1).
//
// This file adds the schema-discovery endpoint that exposes the typed knob
// registry (`customizations.Registry()`) over HTTP so the Settings UI can
// render forms from schema instead of hand-building one editor per knob
// (see docs/proposals/api-simplification/config-endpoints-consolidation.md
// §Phase 1 and docs/proposals/customizations/13-config-schema-versioning.md).
//
// Read-only and dependency-free: the registry is a static, in-code catalog,
// so this endpoint resolves nothing per-tenant. The per-tenant effective
// read (`GET /customizations/config/effective`) is a separate, follow-up
// endpoint that resolves each knob across the 4 layers.
package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// configSchemaKnob is the wire shape of one registry entry. It mirrors
// customizations.ConfigDef, flattening the typed fields to JSON-friendly
// primitives and resolving the default MinRole. snake_case per API convention.
type configSchemaKnob struct {
	Key         string   `json:"key"`
	Type        string   `json:"type"`
	Group       string   `json:"group"`
	Description string   `json:"description"`
	Impact      string   `json:"impact,omitempty"`
	Default     any      `json:"default,omitempty"`
	Enum        []string `json:"enum,omitempty"`
	Min         *float64 `json:"min,omitempty"`
	Max         *float64 `json:"max,omitempty"`
	Secret      bool     `json:"secret,omitempty"`
	// MinRole is the lowest persona allowed to change the knob
	// ("agency_admin" | "platform_admin"). The UI uses it to disable (not
	// hide) editors the caller cannot change — a tenant admin still sees a
	// platform-admin knob's resolved value, just read-only.
	MinRole string `json:"min_role"`
}

type configSchemaResponse struct {
	Knobs []configSchemaKnob `json:"knobs"`
}

// GetConfigSchema returns the full typed knob registry: every declared knob's
// type, group, default, validation bounds, blast-radius impact, and the role
// required to change it. Drives schema-generated Settings forms.
//
// The same registry is returned regardless of caller tier — MinRole tells the
// client what the caller may edit. Secrets are flagged (never a value here;
// this endpoint carries no resolved values).
//
// Route: GET /api/v1/customizations/config/schema
func (h *CustomizationsHandler) GetConfigSchema(c *gin.Context) {
	defs := customizations.Registry()
	knobs := make([]configSchemaKnob, 0, len(defs))
	for _, d := range defs {
		knobs = append(knobs, configSchemaKnob{
			Key:         d.Key,
			Type:        string(d.Type),
			Group:       string(d.Group),
			Description: d.Description,
			Impact:      d.Impact,
			Default:     d.Default,
			Enum:        d.Enum,
			Min:         d.Min,
			Max:         d.Max,
			Secret:      d.Secret,
			MinRole:     string(d.EffectiveMinRole()),
		})
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Config schema", configSchemaResponse{Knobs: knobs})
}

// ─── Effective-config read (self) ──────────────────────────────────────────────
//
// The winning layer a knob resolves to for the calling tenant. The country (L1)
// layer only exists for the payment_profile family; the attribution + generation
// knobs resolve L0→L2 only. Entity (L3) is a lease-scoped concept not applicable
// to a tenant-wide read.
const (
	levelPlatform = "platform" // L0 — code default
	levelCountry  = "country"  // L1 — regulatory profile pack
	levelTenant   = "tenant"   // L2 — tenant override
	levelEntity   = "entity"   // L3 — per-entity (lease) override
)

// effectiveKnob is one resolved knob: its value, which layer won, and whether
// that makes it inherited (L0/L1) or a tenant's own override (L2). Mirrors the
// EffectiveKnob contract in docs/proposals/customizations/13- §3.4.
type effectiveKnob struct {
	Key    string `json:"key"`
	Type   string `json:"type"`
	Group  string `json:"group"`
	Value  any    `json:"value"`
	Level  string `json:"level"`  // platform | country | tenant
	Origin string `json:"origin"` // inherited (L0/L1) | custom (L2)
	Impact string `json:"impact,omitempty"`
	Secret bool   `json:"secret,omitempty"`
}

// effectiveCompositeEntry is one member of a composite config (e.g. one fee rule
// in the fee catalog): the RULE itself (kind/amount/applies_when) plus the layer
// that defined it. Rent-free — this is the rule, not a computed amount.
type effectiveCompositeEntry struct {
	Code           string          `json:"code"`
	Label          string          `json:"label,omitempty"`
	Kind           string          `json:"kind,omitempty"`   // fixed | percent_of_monthly_rent | percent_of_base | fixed_per_unit | operator_input
	Amount         string          `json:"amount,omitempty"` // minor units (fixed) or basis points (percent)
	Base           string          `json:"base,omitempty"`
	Currency       string          `json:"currency,omitempty"`
	AppliesWhen    json.RawMessage `json:"applies_when,omitempty"`
	Level          string          `json:"level"`  // platform | country | tenant — provenance
	Origin         string          `json:"origin"` // inherited (L0/L1) | custom (L2)
	InFirstPayment bool            `json:"in_first_payment"`
	InRenewal      bool            `json:"in_renewal"`
}

// effectiveComposite is a non-scalar config entry — a collection/rule-set resolved
// for the tenant (vs. a scalar knob). Today: billing.fee_catalog. Each entry
// carries its own provenance, so the Settings UI / simulator can show which layer
// defined each rule without a separate endpoint or a sample rent.
type effectiveComposite struct {
	Key     string                    `json:"key"`
	Type    string                    `json:"type"`  // "composite"
	Group   string                    `json:"group"`
	Count   int                       `json:"count"`
	Entries []effectiveCompositeEntry `json:"entries"`
}

type configEffectiveResponse struct {
	// TenantID is the tenant this config resolves for (the JWT tenant on the
	// self endpoint; the ?tenant_id= target on the admin endpoint).
	TenantID string `json:"tenant_id"`
	// Country is the tenant's ISO code — the L1 country pack that applies.
	// Empty when the tenant has no country set.
	Country string `json:"country,omitempty"`
	// EntityType / EntityID are set when the read is scoped to an entity (L3) via
	// ?entity_type=&entity_id= — the response then resolves L0→L3 and tags entity wins.
	EntityType string `json:"entity_type,omitempty"`
	EntityID   string `json:"entity_id,omitempty"`
	// Count is the number of knobs returned (== len(knobs)).
	Count int             `json:"count"`
	Knobs []effectiveKnob `json:"knobs"`
	// Composites are the non-scalar config entries (fee catalog, …) resolved for
	// the tenant, each member rule tagged with the layer that defined it.
	Composites []effectiveComposite `json:"composites,omitempty"`
}

func originFor(level string) string {
	if level == levelTenant || level == levelEntity {
		return originCustom
	}
	return originInherited
}

// GetConfigEffective returns every registry knob resolved for the calling
// tenant: the effective value, the winning layer, and inherited/custom origin.
// Generalizes GET /customizations/financial/effective beyond the Financial
// section to the whole registry. Self-only — the tenant is the JWT, never a
// parameter (the cross-tenant admin variant is a separate SystemAdminOnly
// endpoint; see 13- §3.4).
//
// Route: GET /api/v1/customizations/config/effective
func (h *CustomizationsHandler) GetConfigEffective(c *gin.Context) {
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "AUTH_REQUIRED", "Authentication required", nil)
		return
	}
	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "AUTH_INVALID_TENANT", "Invalid tenant context", nil)
		return
	}

	// Optional entity scope (L3): ?entity_type=&entity_id= resolves through the entity's own overrides.
	entityType, entityID, entityOv, ok := h.resolveEntityScope(c, tenantID)
	if !ok {
		return // error already sent
	}

	resp, err := h.effectiveForTenant(c.Request.Context(), tenantID, entityType, entityID, entityOv)
	if err != nil {
		sendEffectiveReadError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Effective configuration", resp)
}

// resolveEntityScope reads + authorizes an optional ?entity_type=&entity_id= on the effective read. When
// both are absent → ("", zero, empty, true): a plain tenant-level read. On any validation/authorization
// failure it writes the error response and returns ok=false. On success (both present + authorized) it
// returns the entity's L3 override map.
func (h *CustomizationsHandler) resolveEntityScope(c *gin.Context, tenantID domain.ID) (string, domain.ID, customizations.EntityOverrides, bool) {
	et := c.Query("entity_type")
	eid := c.Query("entity_id")
	if et == "" && eid == "" {
		return "", domain.ID{}, customizations.EntityOverrides{}, true
	}
	if et == "" || eid == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_ENTITY_PARAMS", "entity_type and entity_id must both be provided", nil)
		return "", domain.ID{}, customizations.EntityOverrides{}, false
	}
	if !customizations.KnownEntityKind(et) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_ENTITY_KIND", "unknown entity_type "+et, nil)
		return "", domain.ID{}, customizations.EntityOverrides{}, false
	}
	id, err := domain.ParseID(eid)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_ENTITY_ID", "entity_id is not a valid id", err)
		return "", domain.ID{}, customizations.EntityOverrides{}, false
	}
	if h.entityConfig == nil || h.ownership == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Entity-scoped config is not available", nil)
		return "", domain.ID{}, customizations.EntityOverrides{}, false
	}
	ctx := c.Request.Context()
	exists, known, err := h.ownership.Exists(ctx, et, tenantID, id)
	if err != nil {
		sendEffectiveReadError(c, err)
		return "", domain.ID{}, customizations.EntityOverrides{}, false
	}
	if !known {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "entity_type "+et+" is not yet supported", nil)
		return "", domain.ID{}, customizations.EntityOverrides{}, false
	}
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "CONFIG_ENTITY_NOT_FOUND", "no "+et+" "+eid+" in this tenant", nil)
		return "", domain.ID{}, customizations.EntityOverrides{}, false
	}
	ov, err := h.entityConfig.GetEntityOverrides(ctx, customizations.EntityRef{TenantID: tenantID, Type: et, ID: id})
	if err != nil {
		sendEffectiveReadError(c, err)
		return "", domain.ID{}, customizations.EntityOverrides{}, false
	}
	return et, id, ov, true
}

// GetConfigEffectiveAdmin returns the same effective-config dump as the self
// endpoint, but for ANY tenant named by the ?tenant_id= query param. Gated by
// SystemAdminOnlyMiddleware at the route — the operator addresses other tenants
// explicitly rather than via an optional param on the self endpoint (which would
// be an IDOR footgun; see 13- §3.4). The explicit-tenant readers scope each read
// to the target tenant's RLS context, so no separate pool is needed for a
// single-target read.
//
// Route: GET /api/v1/admin/config/effective?tenant_id={id}
func (h *CustomizationsHandler) GetConfigEffectiveAdmin(c *gin.Context) {
	raw := c.Query("tenant_id")
	if raw == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_TENANT_ID_REQUIRED", "tenant_id query parameter is required", nil)
		return
	}
	tenantID, err := domain.ParseID(raw)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_TENANT_ID_INVALID", "tenant_id is not a valid id", err)
		return
	}

	resp, err := h.effectiveForTenant(c.Request.Context(), tenantID, "", domain.ID{}, customizations.EntityOverrides{})
	if err != nil {
		sendEffectiveReadError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Effective configuration", resp)
}

// effectiveForTenant resolves every registry knob for the given tenant across
// the layers and wraps them with metadata (tenant_id, L1 country, count). Shared
// by the self + admin handlers — they differ only in where the tenant id comes
// from (JWT vs query param) and the middleware that gates them. Each reader
// scopes to tenantID explicitly, so this works for the caller's own tenant or
// (system-admin) any target tenant. When entityType is non-empty the resolution
// runs through L3 (entityOv wins per key), tagged "entity".
func (h *CustomizationsHandler) effectiveForTenant(ctx context.Context, tenantID domain.ID, entityType string, entityID domain.ID, entityOv customizations.EntityOverrides) (configEffectiveResponse, error) {
	// Payment-profile family: tenant (L2) over country pack (L1) over platform (L0).
	ld, err := h.tenant.GetLeaseDefaults(ctx, tenantID)
	if err != nil {
		return configEffectiveResponse{}, fmt.Errorf("read tenant lease defaults: %w", err)
	}
	packProfile, err := h.pack.GetPaymentProfileForTenant(ctx, tenantID)
	if err != nil {
		return configEffectiveResponse{}, fmt.Errorf("read country pack payment profile: %w", err)
	}
	// Attribution + generation knobs: tenant (L2) over platform (L0); the raw L2
	// override snapshot tells us whether the tenant explicitly overrode (vs
	// resolving to L0). Provenance read lives in the repo (architecture contract).
	snap, err := h.tenant.GetConfigLayerSnapshot(ctx, tenantID)
	if err != nil {
		return configEffectiveResponse{}, fmt.Errorf("read tenant config overrides: %w", err)
	}
	// L1 country code — best-effort metadata; a read hiccup must not fail the dump.
	country, _ := h.tenant.GetCountry(ctx, tenantID)
	countryValues := h.countryScalarValues(ctx, tenantID)

	defs := customizations.Registry()
	knobs := make([]effectiveKnob, 0, len(defs))
	for _, d := range defs {
		value, level := resolveKnob(d, ld.PaymentProfile, packProfile, snap, entityOv, countryValues)
		k := effectiveKnob{
			Key:    d.Key,
			Type:   string(d.Type),
			Group:  string(d.Group),
			Value:  value,
			Level:  level,
			Origin: originFor(level),
			Impact: d.Impact,
			Secret: d.Secret,
		}
		if d.Secret {
			k.Value = nil // redact on read (write-only)
		}
		knobs = append(knobs, k)
	}
	// Composites — the non-scalar config (today: the fee catalog). Resolved with
	// per-fee provenance so the rules show WHERE each comes from, rent-free. A read
	// hiccup here must not fail the scalar dump: log-less best-effort, composite
	// simply omitted on error.
	var composites []effectiveComposite
	if h.resolver != nil {
		if comp, ok := h.feeCatalogComposite(ctx, tenantID, ld.PaymentProfile, packProfile, snap, entityOv); ok {
			composites = append(composites, comp)
		}
	}

	resp := configEffectiveResponse{
		TenantID:   tenantID.String(),
		Country:    country,
		Count:      len(knobs),
		Knobs:      knobs,
		Composites: composites,
	}
	if entityType != "" {
		resp.EntityType = entityType
		resp.EntityID = entityID.String()
	}
	return resp, nil
}

// feeCatalogComposite resolves the tenant's fee catalog (L0→L2) with per-fee
// provenance and renders it as the billing.fee_catalog composite: each fee's RULE
// (kind/amount/base/applies_when) + the winning layer + whether it's selected for
// the first invoice (billing.first_payment.additional_charge_codes). Rent-free —
// these are the rules, not computed amounts. ok=false on any read error (the
// scalar dump still returns).
func (h *CustomizationsHandler) feeCatalogComposite(
	ctx context.Context,
	tenantID domain.ID,
	tp, pp *tenantDomain.PaymentProfileSnapshot,
	snap tenantDomain.ConfigLayerSnapshot,
	entityOv customizations.EntityOverrides,
) (effectiveComposite, bool) {
	catalog, provenance, err := h.resolver.ResolveWithProvenance(ctx, tenantID)
	if err != nil {
		return effectiveComposite{}, false
	}

	// First-payment selection — the lease's entity override wins; else the tenant/pack resolution the
	// scalar knob uses (so the composite and billing.first_payment.additional_charge_codes agree).
	selected := make(map[string]bool)
	firstCodes := coerceStringList(entityOrScalarFeeCodes(entityOv, "billing.first_payment.additional_charge_codes", func() any {
		codes, _ := ppFeeCodes(customizations.ConfigDef{}, tp, pp)
		return codes
	}))
	for _, c := range firstCodes {
		selected[c] = true
	}

	// Renewal selection — entity override wins; else the L2/L0 resolution.
	renewalSel := make(map[string]bool)
	for _, c := range coerceStringList(entityOrScalarFeeCodes(entityOv, "billing.renewal.fee_codes", func() any { return nil })) {
		renewalSel[c] = true
	}
	for c := range renewalFeeCodes(snap) {
		if len(renewalSel) == 0 { // entity didn't set renewal codes → fall back to L2/L0
			renewalSel[c] = true
		}
	}

	levelFor := func(code string) string {
		if l, ok := provenance[code]; ok {
			return string(l)
		}
		return string(customizations.LayerPlatform)
	}
	return buildFeeComposite(catalog, levelFor, selected, renewalSel), true
}

// entityOrScalarFeeCodes returns the entity override for a fee-codes key when present, else the result of
// the scalar fallback resolver.
func entityOrScalarFeeCodes(entityOv customizations.EntityOverrides, key string, fallback func() any) any {
	if raw, ok := entityOv.Get(key); ok {
		return raw // json.RawMessage; coerceStringList handles it
	}
	return fallback()
}

// renewalFeeCodes resolves billing.renewal.fee_codes (L0 registry default → L2 override) into a set.
func renewalFeeCodes(snap tenantDomain.ConfigLayerSnapshot) map[string]bool {
	out := map[string]bool{}
	var raw any
	if v, ok := snap.Override("billing.renewal.fee_codes"); ok {
		raw = v
	} else if d, ok := customizations.Def("billing.renewal.fee_codes"); ok {
		raw = d.Default
	}
	for _, c := range coerceStringList(raw) {
		out[c] = true
	}
	return out
}

// coerceStringList turns a config value (json.RawMessage, []string, []any) into []string.
func coerceStringList(v any) []string {
	switch arr := v.(type) {
	case []string:
		return arr
	case []any:
		out := make([]string, 0, len(arr))
		for _, e := range arr {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case json.RawMessage:
		var out []string
		if json.Unmarshal(arr, &out) == nil {
			return out
		}
	}
	return nil
}

// buildFeeComposite renders a fee catalog as the billing.fee_catalog composite:
// each fee's rule (kind/amount/base/applies_when) + its layer (via levelFor) +
// whether it's selected for the first invoice / a renewal. Shared by the effective
// read (per-fee provenance) and the per-layer reads (a fixed layer). Rent-free.
func buildFeeComposite(catalog []tenantDomain.CatalogFee, levelFor func(code string) string, selectedFirst, selectedRenewal map[string]bool) effectiveComposite {
	entries := make([]effectiveCompositeEntry, 0, len(catalog))
	for _, f := range catalog {
		level := levelFor(f.Code)
		entries = append(entries, effectiveCompositeEntry{
			Code:           f.Code,
			Label:          catalogFeeLabel(f),
			Kind:           f.DefaultKind,
			Amount:         f.DefaultAmount,
			Base:           f.Base,
			Currency:       f.Currency,
			AppliesWhen:    f.AppliesWhen,
			Level:          level,
			Origin:         originFor(level),
			InFirstPayment: selectedFirst[f.Code],
			InRenewal:      selectedRenewal[f.Code],
		})
	}
	return effectiveComposite{
		Key:     "billing.fee_catalog",
		Type:    "composite",
		Group:   string(customizations.GroupFinancial),
		Count:   len(entries),
		Entries: entries,
	}
}

// catalogFeeLabel picks a human label for a fee: English, then French, then any.
func catalogFeeLabel(f tenantDomain.CatalogFee) string {
	for _, loc := range []string{"en", "fr"} {
		if v := f.Translations[loc]; v != "" {
			return v
		}
	}
	for _, v := range f.Translations {
		if v != "" {
			return v
		}
	}
	return ""
}

func sendEffectiveReadError(c *gin.Context, err error) {
	presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "CONFIG_EFFECTIVE_READ_FAILED", "Failed to resolve effective configuration", err)
}

// resolveKnob returns the effective value + winning layer for one knob. The
// "set" test per field matches the existing LeaseSettingsResolver merge
// semantics (tenant beats pack when non-zero / non-nil / non-empty), so the
// values here are identical to what /financial/effective already reports.
// Unknown keys (a knob declared without a resolver here) fall back to the
// registry default at platform level — the dump is never silently incomplete.
func resolveKnob(
	d customizations.ConfigDef,
	tp *tenantDomain.PaymentProfileSnapshot,
	pp *tenantDomain.PaymentProfileSnapshot,
	snap tenantDomain.ConfigLayerSnapshot,
	entityOv customizations.EntityOverrides,
	countryValues map[string]any,
) (any, string) {
	// L3 wins for any key the entity overrides — the generic map is keyed by canonical config key, so
	// this is uniform across the payment-profile family and the scalar knobs.
	if raw, ok := entityOv.Get(d.Key); ok {
		var v any
		if json.Unmarshal(raw, &v) == nil {
			return v, levelEntity
		}
	}
	switch d.Key {
	case "billing.payment_schedule.billing_basis":
		return ppString(d, tp, pp, func(p *tenantDomain.PaymentProfileSnapshot) string { return p.Basis })
	case "billing.payment_schedule.frequency":
		return ppString(d, tp, pp, func(p *tenantDomain.PaymentProfileSnapshot) string { return p.Frequency })
	case "billing.payment_schedule.due_day":
		return ppInt(d, tp, pp, func(p *tenantDomain.PaymentProfileSnapshot) int { return p.DueDay })
	case "billing.payment_schedule.day_overflow_policy":
		return ppString(d, tp, pp, func(p *tenantDomain.PaymentProfileSnapshot) string { return p.DueDayOverflow })
	case "billing.payment_schedule.grace_period_days":
		return ppIntPtr(d, tp, pp, func(p *tenantDomain.PaymentProfileSnapshot) *int { return p.GraceDays })
	case "billing.payment_schedule.lead_time_days":
		return ppIntPtr(d, tp, pp, func(p *tenantDomain.PaymentProfileSnapshot) *int { return p.LeadTimeDays })
	case "billing.first_payment.security_deposit_months":
		return ppInt(d, tp, pp, func(p *tenantDomain.PaymentProfileSnapshot) int { return p.FirstPayment.DepositMonths })
	case "billing.first_payment.advance_rent_months":
		return ppIntPtr(d, tp, pp, func(p *tenantDomain.PaymentProfileSnapshot) *int { return p.FirstPayment.PrepaidRentMonths })
	case "billing.first_payment.additional_charge_codes":
		return ppFeeCodes(d, tp, pp)

	default:
		// Every other knob: an explicit tenant override (L2) wins, then a
		// country-pack scalar (L1, countryScalarValues), then the registry
		// default (platform L0).
		if v, ok := snap.Override(d.Key); ok {
			return v, levelTenant
		}
		if v, ok := countryValues[d.Key]; ok {
			return v, levelCountry
		}
		return d.Default, levelPlatform
	}
}

// depositCustodyPack is the optional country-pack reader for the default
// deposit holder (PostgresCountryPackReader implements it).
type depositCustodyPack interface {
	GetDepositCustodyForTenant(ctx context.Context, tenantID domain.ID) (string, error)
}

// partyTitlesPack is the optional country-pack reader for naming people with
// their title (PostgresCountryPackReader implements it).
type partyTitlesPack interface {
	GetPartyTitlesForTenant(ctx context.Context, tenantID domain.ID) (*bool, error)
}

// countryScalarValues returns the country-pack (L1) values of scalar knobs
// outside the payment-profile family, keyed by knob key. Best-effort: a read
// error leaves the knob to fall through to the platform default.
func (h *CustomizationsHandler) countryScalarValues(ctx context.Context, tenantID domain.ID) map[string]any {
	out := map[string]any{}
	if p, ok := h.pack.(depositCustodyPack); ok {
		if v, err := p.GetDepositCustodyForTenant(ctx, tenantID); err == nil && v != "" {
			out["leasing.deposit_custody_default"] = v
		}
	}
	if p, ok := h.pack.(partyTitlesPack); ok {
		if v, err := p.GetPartyTitlesForTenant(ctx, tenantID); err == nil && v != nil {
			out["localization.party_titles"] = *v
		}
	}
	return out
}

// ─── payment_profile field resolvers (tenant L2 → pack L1 → registry default L0) ──

func ppString(d customizations.ConfigDef, tp, pp *tenantDomain.PaymentProfileSnapshot, pick func(*tenantDomain.PaymentProfileSnapshot) string) (any, string) {
	if tp != nil && pick(tp) != "" {
		return pick(tp), levelTenant
	}
	if pp != nil && pick(pp) != "" {
		return pick(pp), levelCountry
	}
	return d.Default, levelPlatform
}

func ppInt(d customizations.ConfigDef, tp, pp *tenantDomain.PaymentProfileSnapshot, pick func(*tenantDomain.PaymentProfileSnapshot) int) (any, string) {
	if tp != nil && pick(tp) != 0 {
		return pick(tp), levelTenant
	}
	if pp != nil && pick(pp) != 0 {
		return pick(pp), levelCountry
	}
	return d.Default, levelPlatform
}

func ppIntPtr(d customizations.ConfigDef, tp, pp *tenantDomain.PaymentProfileSnapshot, pick func(*tenantDomain.PaymentProfileSnapshot) *int) (any, string) {
	if tp != nil && pick(tp) != nil {
		return *pick(tp), levelTenant
	}
	if pp != nil && pick(pp) != nil {
		return *pick(pp), levelCountry
	}
	return d.Default, levelPlatform
}

func ppFeeCodes(d customizations.ConfigDef, tp, pp *tenantDomain.PaymentProfileSnapshot) (any, string) {
	if tp != nil && len(tp.FirstPayment.FeeCodes) > 0 {
		return append([]string(nil), tp.FirstPayment.FeeCodes...), levelTenant
	}
	if pp != nil && len(pp.FirstPayment.FeeCodes) > 0 {
		return append([]string(nil), pp.FirstPayment.FeeCodes...), levelCountry
	}
	return d.Default, levelPlatform
}
