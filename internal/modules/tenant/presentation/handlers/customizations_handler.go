// Package handlers — customizations_handler.go
//
// HTTP handler for the agency customizations framework.
//
// PR-4 (initial): GET /api/v1/customizations/fee-catalog/effective —
// returned the L0+L1+L2 merged fee catalog with per-fee provenance.
//
// PR-4 (rethink): replaced the engineering-facing per-layer view with
// a richer endpoint that powers the operator-facing "Financial" page.
// One request returns everything the page needs:
//   - the effective fee catalog with per-entry origin (Inherited / Custom)
//   - the effective payment_profile with per-FIELD origin
//   - the effective first_payment composition with per-FIELD origin
//
// Per-field provenance matters: an operator may override only `due_day`
// while inheriting `basis`, `frequency`, and `grace_days` from the
// country pack. The UI renders a separate affordance per field.
//
// Read-only on purpose. Writes continue through the existing
// PATCH /tenants/current/lease-defaults and
// PUT /tenants/current/lease-defaults/fee-catalog endpoints.
package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tenant/application/resolvers"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// ─── Narrow ports the handler depends on ──────────────────────────────────────

type feeCatalogResolver interface {
	Resolve(ctx context.Context, tenantID domain.ID) ([]tenantDomain.CatalogFee, error)
	// ResolveWithProvenance returns the merged L0→L2 catalog plus, per fee code,
	// the layer that last defined it (platform|country|tenant). Powers the
	// fee_catalog composite in GET /config/effective (rules + provenance).
	ResolveWithProvenance(ctx context.Context, tenantID domain.ID) ([]tenantDomain.CatalogFee, map[string]customizations.Layer, error)
}

type leaseDefaultsReader interface {
	GetLeaseDefaults(ctx context.Context, tenantID domain.ID) (tenantDomain.LeaseDefaults, error)
	// GetConfigLayerSnapshot returns the raw L2 tenant overrides for the
	// resolver-managed knobs so the effective-config read can label the winning
	// layer without the presentation layer touching the settings struct. A
	// missing tenant row yields the zero value, not an error.
	GetConfigLayerSnapshot(ctx context.Context, tenantID domain.ID) (tenantDomain.ConfigLayerSnapshot, error)
	// GetCountry returns the tenant's ISO country code — the L1 country pack that
	// applies. Surfaced as metadata on the effective-config read.
	GetCountry(ctx context.Context, tenantID domain.ID) (string, error)
}

type countryPackReader interface {
	GetFeeCatalogForTenant(ctx context.Context, tenantID domain.ID) ([]tenantDomain.CatalogFee, error)
	GetPaymentProfileForTenant(ctx context.Context, tenantID domain.ID) (*tenantDomain.PaymentProfileSnapshot, error)
}

// regulatoryProfileReader is the narrow slice of the RegulatoryProfileRepository
// the per-layer config reads need: list all country packs (L1) and fetch the pack
// covering one country code. Read-only; nil-safe (the per-layer country endpoints
// return 501 when unset).
type regulatoryProfileReader interface {
	List(ctx context.Context) ([]domain.RegulatoryProfile, error)
	GetMostSpecificByCountry(ctx context.Context, country string) (*domain.RegulatoryProfile, error)
}

// countryTaxReader surfaces a country's L1 tax sub-tree (config.country_profiles.config.tax) in the admin
// country read (CFG.2b inspection). Optional — nil omits `tax` from the response. Satisfied by
// *repositories.CountryProfileRepository.ResolveCountryTaxRaw.
type countryTaxReader interface {
	ResolveCountryTaxRaw(ctx context.Context, country string) (json.RawMessage, bool, error)
}

// WithCountryTaxReader wires the L1 tax reader for the admin country read (nil-safe; returns the receiver).
func (h *CustomizationsHandler) WithCountryTaxReader(r countryTaxReader) *CustomizationsHandler {
	h.countryTax = r
	return h
}

// ─── Provenance constants ─────────────────────────────────────────────────────
//
// Two values reach the UI — "inherited" (covers both L0 platform and L1
// country pack) and "custom" (L2 tenant override). The L0/L1 distinction
// is engineering plumbing the operator can't act on; it's collapsed in
// the response. A platform-admin audit endpoint (future) keeps the raw
// L0/L1/L2 view for debugging.

const (
	originInherited = "inherited"
	originCustom    = "custom"
	originOverride  = "override" // L0 admin override (platform_configs row) on top of the registry default
)

// ─── Handler ──────────────────────────────────────────────────────────────────

type CustomizationsHandler struct {
	resolver     feeCatalogResolver
	tenant       leaseDefaultsReader
	pack         countryPackReader
	platform     []tenantDomain.CatalogFee
	profiles     regulatoryProfileReader           // L1 country packs; nil → country endpoints 501
	countryTax   countryTaxReader                  // L1 tax sub-tree for the admin country read; nil → omit `tax`
	entityConfig customizations.EntityConfigReader // L3 entity overrides (read); nil → ?entity_id= 501
	entityWriter customizations.EntityConfigWriter // L3 entity overrides (write); nil → PATCH ?entity_id= 501
	ownership    *customizations.EntityOwnership   // entity ownership/authorization; nil → ?entity_id= 501

	// platformWriter + platformValidators back the platform-admin L0 write path (CFG.6):
	// PATCH /admin/config/platform. nil writer → 501. Empty table stays the Go floor.
	platformWriter     platformConfigWriter
	platformValidators *customizations.PlatformOverrideValidators

	// countryWriter backs the platform-admin L1 write path (CFG.6-country): PATCH/history/rollback on
	// /admin/config/countries/:code. nil → 501. Satisfied by repositories.PostgresCountryConfigStore.
	countryWriter countryConfigWriter
}

// countryConfigWriter is the slice of the L1 store the country write path needs (CFG.6-country): section
// set/clear + whole-row version history + restore-to-version rollback. Satisfied by
// repositories.PostgresCountryConfigStore.
type countryConfigWriter interface {
	UpdateCountrySection(ctx context.Context, countryCode, section string, value json.RawMessage, actor *domain.ID, reason string) (int, error)
	ListCountryConfigVersions(ctx context.Context, countryCode string) ([]customizations.CountryConfigVersion, error)
	RollbackCountryConfig(ctx context.Context, countryCode string, toVersion int, actor *domain.ID, reason string) (int, error)
	// GetCountryProfileRaw returns the country's OWN row raw (config sub-trees + jurisdictional columns +
	// version) — the editable surface the control-plane country editor binds to.
	GetCountryProfileRaw(ctx context.Context, countryCode string) (customizations.RawCountryProfile, error)
}

// WithCountryWrite wires the platform-admin L1 country write path (CFG.6-country). Nil-safe; returns the receiver.
func (h *CustomizationsHandler) WithCountryWrite(w countryConfigWriter) *CustomizationsHandler {
	h.countryWriter = w
	return h
}

// platformConfigWriter is the slice of the L0 store the platform read/write paths need (CFG.6 write +
// override overlay + Go-baseline versioning). Satisfied by repositories.PostgresPlatformConfigStore.
type platformConfigWriter interface {
	SetOverride(ctx context.Context, key string, value json.RawMessage, actor *domain.ID, reason string) error
	DeleteOverride(ctx context.Context, key string, actor *domain.ID, reason string) (bool, error)
	ListOverrides(ctx context.Context) (map[string]json.RawMessage, error)
	LatestBaseline(ctx context.Context) (customizations.BaselineVersion, bool, error)
	ListBaselines(ctx context.Context) ([]customizations.BaselineVersion, error)
}

// WithPlatformWrite wires the platform-admin L0 write path (CFG.6). Nil-safe; returns the receiver.
func (h *CustomizationsHandler) WithPlatformWrite(w platformConfigWriter, v *customizations.PlatformOverrideValidators) *CustomizationsHandler {
	h.platformWriter = w
	h.platformValidators = v
	return h
}

func NewCustomizationsHandler(
	resolver feeCatalogResolver,
	tenant leaseDefaultsReader,
	pack countryPackReader,
	platformDefault []tenantDomain.CatalogFee,
	profiles regulatoryProfileReader,
	entityConfig customizations.EntityConfigReader,
	entityWriter customizations.EntityConfigWriter,
	ownership *customizations.EntityOwnership,
) *CustomizationsHandler {
	if resolver == nil {
		panic("handlers.NewCustomizationsHandler: resolver is required")
	}
	if tenant == nil {
		panic("handlers.NewCustomizationsHandler: tenant reader is required")
	}
	if pack == nil {
		panic("handlers.NewCustomizationsHandler: country pack reader is required")
	}
	return &CustomizationsHandler{
		resolver:     resolver,
		tenant:       tenant,
		pack:         pack,
		platform:     platformDefault,
		profiles:     profiles,
		entityConfig: entityConfig,
		entityWriter: entityWriter,
		ownership:    ownership,
	}
}

// ─── Response shapes ──────────────────────────────────────────────────────────

type effectiveFeeResponse struct {
	Code          string            `json:"code"`
	Translations  map[string]string `json:"translations"`
	DefaultAmount string            `json:"default_amount"`
	Currency      string            `json:"currency"`
	DefaultKind   string            `json:"default_kind"`
	Origin        string            `json:"origin"` // "inherited" | "custom"
}

// effectivePaymentProfileResponse carries the merged values plus a
// parallel map of per-field origins. Field name in the map matches the
// JSON key of the corresponding effective field (snake_case).
type effectivePaymentProfileResponse struct {
	Effective    map[string]any    `json:"effective"`
	FieldOrigins map[string]string `json:"field_origins"`
}

// effectiveFirstPaymentResponse — same shape, separate section because
// first_payment is conceptually a distinct policy (what gets collected
// at lease signing) even though it nests inside PaymentProfile in the
// data model.
type effectiveFirstPaymentResponse struct {
	Effective    map[string]any    `json:"effective"`
	FieldOrigins map[string]string `json:"field_origins"`
}

type financialEffectiveResponse struct {
	FeeCatalog     []effectiveFeeResponse          `json:"fee_catalog"`
	PaymentProfile effectivePaymentProfileResponse `json:"payment_profile"`
	FirstPayment   effectiveFirstPaymentResponse   `json:"first_payment"`
}

// ─── Endpoint ─────────────────────────────────────────────────────────────────

// GetFinancialEffective returns everything the Financial section of the
// customizations UI needs in one call:
//   - effective fee catalog
//   - effective payment profile with per-field origin
//   - effective first-payment composition with per-field origin
//
// Route: GET /api/v1/customizations/financial/effective
//
// (PR-4 initial shipped GET /customizations/fee-catalog/effective —
// renamed here to reflect the broader Financial-group scope and avoid
// surfacing the per-layer plumbing the operator can't act on.)
func (h *CustomizationsHandler) GetFinancialEffective(c *gin.Context) {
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

	ctx := c.Request.Context()

	ld, err := h.tenant.GetLeaseDefaults(ctx, tenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "CUSTOMIZATIONS_TENANT_READ_FAILED", "Failed to read tenant lease defaults", err)
		return
	}

	packFees, err := h.pack.GetFeeCatalogForTenant(ctx, tenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "CUSTOMIZATIONS_PACK_READ_FAILED", "Failed to read country pack", err)
		return
	}

	packProfile, err := h.pack.GetPaymentProfileForTenant(ctx, tenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "CUSTOMIZATIONS_PACK_READ_FAILED", "Failed to read country pack payment profile", err)
		return
	}

	merged, err := h.resolver.Resolve(ctx, tenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "CUSTOMIZATIONS_RESOLVE_FAILED", "Failed to resolve effective fee catalog", err)
		return
	}

	resp := financialEffectiveResponse{
		FeeCatalog:     buildFeeCatalog(merged, packFees, h.platform, ld.FeeCatalog),
		PaymentProfile: buildPaymentProfile(packProfile, ld.PaymentProfile),
		FirstPayment:   buildFirstPayment(packProfile, ld.PaymentProfile),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Financial customizations resolved", resp)
}

// ─── Per-section builders ────────────────────────────────────────────────────

func buildFeeCatalog(merged, packFees, platformFees, tenantFees []tenantDomain.CatalogFee) []effectiveFeeResponse {
	// Origin lookup: a code with a tenant entry → custom; otherwise
	// → inherited (covers L1 country pack + L0 platform — the operator
	// can't act on the L0/L1 distinction).
	tenantHas := make(map[string]bool, len(tenantFees))
	for _, f := range tenantFees {
		tenantHas[f.Code] = true
	}

	// Defensive accounting — make sure inherited codes really exist in
	// L0 or L1. If a code is in the merged result but in neither L1, L0,
	// nor L2, label it inherited (the safe default) but log via the
	// missing flag in tests.
	_ = packFees     // currently only used for documentation; per-fee origin
	_ = platformFees // is determined by tenantHas check above.

	out := make([]effectiveFeeResponse, 0, len(merged))
	for _, fee := range merged {
		origin := originInherited
		if tenantHas[fee.Code] {
			origin = originCustom
		}
		out = append(out, effectiveFeeResponse{
			Code:          fee.Code,
			Translations:  fee.Translations,
			DefaultAmount: fee.DefaultAmount,
			Currency:      fee.Currency,
			DefaultKind:   fee.DefaultKind,
			Origin:        origin,
		})
	}
	return out
}

// buildPaymentProfile merges country pack defaults with tenant
// overrides for the cadence-related fields (basis, frequency, due_day,
// due_day_overflow, grace_days) and returns per-field origin so the UI
// can render an Inherit/Override affordance per field.
//
// Excludes first_payment — that's its own section (see buildFirstPayment).
func buildPaymentProfile(
	pack *tenantDomain.PaymentProfileSnapshot,
	tenant *tenantDomain.PaymentProfileSnapshot,
) effectivePaymentProfileResponse {
	resp := effectivePaymentProfileResponse{
		Effective:    map[string]any{},
		FieldOrigins: map[string]string{},
	}

	// basis
	basis, origin := stringField(pack, tenant, func(p *tenantDomain.PaymentProfileSnapshot) string { return p.Basis })
	if basis != "" {
		resp.Effective["basis"] = basis
		resp.FieldOrigins["basis"] = origin
	}

	// frequency
	freq, origin := stringField(pack, tenant, func(p *tenantDomain.PaymentProfileSnapshot) string { return p.Frequency })
	if freq != "" {
		resp.Effective["frequency"] = freq
		resp.FieldOrigins["frequency"] = origin
	}

	// due_day (int)
	dd, origin := intField(pack, tenant, func(p *tenantDomain.PaymentProfileSnapshot) int { return p.DueDay })
	if dd != 0 {
		resp.Effective["due_day"] = dd
		resp.FieldOrigins["due_day"] = origin
	}

	// due_day_overflow
	overflow, origin := stringField(pack, tenant, func(p *tenantDomain.PaymentProfileSnapshot) string { return p.DueDayOverflow })
	if overflow != "" {
		resp.Effective["due_day_overflow"] = overflow
		resp.FieldOrigins["due_day_overflow"] = origin
	}

	// grace_days (*int — explicit-nil semantics; tenant *int=nil → inherit)
	gd, origin := gracePtrField(pack, tenant)
	if gd != nil {
		resp.Effective["grace_days"] = *gd
		resp.FieldOrigins["grace_days"] = origin
	}

	return resp
}

func buildFirstPayment(
	pack *tenantDomain.PaymentProfileSnapshot,
	tenant *tenantDomain.PaymentProfileSnapshot,
) effectiveFirstPaymentResponse {
	resp := effectiveFirstPaymentResponse{
		Effective:    map[string]any{},
		FieldOrigins: map[string]string{},
	}

	// deposit_months (int)
	dm, origin := firstPaymentIntField(pack, tenant, func(p *tenantDomain.PaymentProfileSnapshot) int { return p.FirstPayment.DepositMonths })
	if dm != 0 {
		resp.Effective["deposit_months"] = dm
		resp.FieldOrigins["deposit_months"] = origin
	}

	// prepaid_rent_months (*int — explicit nil = use cadence period)
	prm, origin := firstPaymentPrepaidPtrField(pack, tenant)
	if prm != nil {
		resp.Effective["prepaid_rent_months"] = *prm
		resp.FieldOrigins["prepaid_rent_months"] = origin
	}

	// fee_codes ([]string) — keep tenant if non-nil non-empty (treats
	// empty slice the same as "inherit", matching the existing
	// LeaseSettingsResolver semantics in rental).
	codes, origin := firstPaymentFeeCodesField(pack, tenant)
	if len(codes) > 0 {
		resp.Effective["fee_codes"] = codes
		resp.FieldOrigins["fee_codes"] = origin
	}

	return resp
}

// ─── Field-level merge helpers ────────────────────────────────────────────────
//
// "Tenant beats pack when tenant has a non-zero value" — matches the
// existing mergeProfile semantics from rental's LeaseSettingsResolver
// (PR-2 reroute). Origin is `custom` when tenant contributed; `inherited`
// when only pack did.

func stringField(
	pack, tenant *tenantDomain.PaymentProfileSnapshot,
	pick func(*tenantDomain.PaymentProfileSnapshot) string,
) (string, string) {
	if tenant != nil && pick(tenant) != "" {
		return pick(tenant), originCustom
	}
	if pack != nil && pick(pack) != "" {
		return pick(pack), originInherited
	}
	return "", ""
}

func intField(
	pack, tenant *tenantDomain.PaymentProfileSnapshot,
	pick func(*tenantDomain.PaymentProfileSnapshot) int,
) (int, string) {
	if tenant != nil && pick(tenant) != 0 {
		return pick(tenant), originCustom
	}
	if pack != nil && pick(pack) != 0 {
		return pick(pack), originInherited
	}
	return 0, ""
}

// gracePtrField — GraceDays is *int with explicit-nil semantics.
// Pointer-nil on the tenant side means "inherit"; non-nil (including
// *0 = "no grace") wins over the pack.
func gracePtrField(pack, tenant *tenantDomain.PaymentProfileSnapshot) (*int, string) {
	if tenant != nil && tenant.GraceDays != nil {
		v := *tenant.GraceDays
		return &v, originCustom
	}
	if pack != nil && pack.GraceDays != nil {
		v := *pack.GraceDays
		return &v, originInherited
	}
	return nil, ""
}

func firstPaymentIntField(
	pack, tenant *tenantDomain.PaymentProfileSnapshot,
	pick func(*tenantDomain.PaymentProfileSnapshot) int,
) (int, string) {
	if tenant != nil && pick(tenant) != 0 {
		return pick(tenant), originCustom
	}
	if pack != nil && pick(pack) != 0 {
		return pick(pack), originInherited
	}
	return 0, ""
}

func firstPaymentPrepaidPtrField(pack, tenant *tenantDomain.PaymentProfileSnapshot) (*int, string) {
	if tenant != nil && tenant.FirstPayment.PrepaidRentMonths != nil {
		v := *tenant.FirstPayment.PrepaidRentMonths
		return &v, originCustom
	}
	if pack != nil && pack.FirstPayment.PrepaidRentMonths != nil {
		v := *pack.FirstPayment.PrepaidRentMonths
		return &v, originInherited
	}
	return nil, ""
}

func firstPaymentFeeCodesField(pack, tenant *tenantDomain.PaymentProfileSnapshot) ([]string, string) {
	if tenant != nil && len(tenant.FirstPayment.FeeCodes) > 0 {
		out := append([]string(nil), tenant.FirstPayment.FeeCodes...)
		return out, originCustom
	}
	if pack != nil && len(pack.FirstPayment.FeeCodes) > 0 {
		out := append([]string(nil), pack.FirstPayment.FeeCodes...)
		return out, originInherited
	}
	return nil, ""
}

// Compile-time interface assertions — fail at build, not at request.
var (
	_ feeCatalogResolver = (*resolvers.FeeCatalogResolver)(nil)
	_ countryPackReader  = (*resolvers.PostgresCountryPackReader)(nil)
	_ countryPackReader  = resolvers.NoOpCountryPackReader{}
)
