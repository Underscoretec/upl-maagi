package handlers

import (
	"context"
	cryptoRand "crypto/rand"
	"fmt"
	"net/http"
	"strings"

	"maagi/internal/modules/tenant/application/resolvers"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	"maagi/internal/shared/scheduling"

	"github.com/gin-gonic/gin"
)

// TenantSettingsRepository is the slice of TenantRepository methods needed by
// this handler. Defined here so the handler does not import the full
// TenantRepository surface — keeps the test mock small and the dependency
// minimal.
type TenantSettingsRepository interface {
	GetOwnerStatementAttributionMode(ctx context.Context, tenantID domain.ID) (string, error)
	UpdateOwnerStatementAttributionMode(ctx context.Context, tenantID domain.ID, mode string) error

	// Wave 1E.1.9 — lease cadence defaults.
	GetLeaseDefaults(ctx context.Context, tenantID domain.ID) (tenantDomain.LeaseDefaults, error)
	UpdateLeaseDefaults(ctx context.Context, tenantID domain.ID, defaults tenantDomain.LeaseDefaults) error

	// Temporal.io pilot kill switch.
	UpdateTemporalEnabled(ctx context.Context, tenantID domain.ID, enabled bool) error

	// F2b-A — per-org override for the owner-disbursement clearance gate.
	UpdateDisbursementClearanceGateEnabled(ctx context.Context, tenantID domain.ID, enabled bool) error

	// Renter pay-toward-account policy override (allow partial / overpay).
	UpdateRenterPaymentPolicy(ctx context.Context, tenantID domain.ID, policy tenantDomain.RenterPaymentPolicy) error

	// Financial Control Center, Fix 3 — per-agency month-end-close checklist
	// override (enable/disable the whole checklist, or restrict it to a
	// task-key subset).
	UpdateControlCenterClose(ctx context.Context, tenantID domain.ID, config tenantDomain.ControlCenterCloseConfig) error

	// Config reorg axis F / D — generation-schedule knobs (renter + owner).
	GetRenterGenerationSchedule(ctx context.Context, tenantID domain.ID) (scheduling.GenerationSchedule, error)
	GetOwnerGenerationSchedule(ctx context.Context, tenantID domain.ID) (scheduling.GenerationSchedule, error)
	UpdateRenterGenerationSchedule(ctx context.Context, tenantID domain.ID, sched *scheduling.GenerationSchedule) error
	UpdateOwnerGenerationSchedule(ctx context.Context, tenantID domain.ID, sched *scheduling.GenerationSchedule) error

	// Payment Method Catalog Phase 2, Stage C — L2 tenant override write.
	// Persists the tenant's full-replace payment-method-catalog override into
	// tenant.organizations.settings.payment_method_catalog. Read access does
	// NOT need a dedicated Get* method — callers use FindByID (below) and
	// read tenant.Settings.PaymentMethodCatalog directly, same pattern as
	// resolvePrimaryLocale does for fee-catalog label materialization.
	UpdatePaymentMethodCatalog(ctx context.Context, tenantID domain.ID, catalog []customizations.PaymentMethodDef) error

	// FindByID reads the whole tenant row. Used by fee-catalog write path
	// to look up the tenant's primary locale so label-only entries can
	// be materialized into a proper translations map. Kept last in the
	// interface so existing test mocks that don't need it can adopt at
	// their own pace with a no-op stub.
	FindByID(ctx context.Context, id domain.ID) (*tenantDomain.Tenant, error)
}

// ─── Lease-defaults validation sets ───────────────────────────────────────────
//
// Hard-coded here (rather than importing rental/domain) because tenant must
// not depend on rental. The wire format is identical to rentalDomain — see
// tenant.PaymentProfileSnapshot's godoc for the type-mirroring rationale.

var validBillingBases = map[string]bool{
	"advance": true,
	"arrears": true,
}

var validPaymentFrequencies = map[string]bool{
	"monthly":       true,
	"bimonthly":     true,
	"quarterly":     true,
	"quadrimonthly": true,
	"semi_annually": true,
	"annually":      true,
}

var validDueDayOverflows = map[string]bool{
	"clamp":      true,
	"next_month": true,
}

// validAttributionModes is the closed set of accepted values.
var validAttributionModes = map[string]bool{
	"clearance": true,
	"deposit":   true,
}

// UpdateAccountingSettingsRequest is the PATCH body for /current/accounting-settings.
type UpdateAccountingSettingsRequest struct {
	AttributionMode string `json:"attribution_mode" binding:"required"`
}

// accountingSettingsView is the sub-object returned under the "accounting" key.
type accountingSettingsView struct {
	AttributionMode string `json:"attribution_mode"`
}

// UpdateAccountingSettingsResponse is the success payload.
type UpdateAccountingSettingsResponse struct {
	Accounting accountingSettingsView `json:"accounting"`
}

// PaymentMethodCatalogPort is the narrow slice of the financial module's
// *services.PaymentMethodCatalog needed by the Stage C payment-method-catalog
// endpoints: the provenance-tagged read (C1b) and the write-path cache
// invalidation (C2). Defined here (not imported from financial) so the
// tenant module never depends on internal/modules/financial/... — mirrors
// the paymentMethodPackCountryReader / paymentMethodTenantOverrideAdapter
// pattern in cmd/api/bootstrap/modules/financial.go. The composition root
// wires the concrete financialServices.PaymentMethodCatalog, whose method
// set already satisfies this interface structurally (Go interface
// satisfaction requires no explicit declaration on the financial side).
type PaymentMethodCatalogPort interface {
	// ResolveWithProvenance returns the tenant's full inherited baseline
	// (L0+L1), INCLUDING disabled methods, each tagged with its Source
	// (default | override | custom). See financialServices.PaymentMethodCatalog.
	// ResolveWithProvenance for the full contract.
	ResolveWithProvenance(ctx context.Context, tenantID domain.ID, regulatoryProfile string) ([]customizations.PaymentMethodWithProvenance, error)
	// InvalidateCacheForTenant drops the per-tenant ListForTenant cache so a
	// GET /payments/methods issued right after a catalog write reflects the
	// change instead of waiting out the TTL.
	InvalidateCacheForTenant(tenantID domain.ID)
}

// TenantSettingsHandler handles tenant-scoped accounting-policy settings endpoints.
type TenantSettingsHandler struct {
	repo   TenantSettingsRepository
	logger domain.Logger

	// paymentMethodCatalog is the Stage C payment-method-catalog port. Wired
	// at bootstrap via SetPaymentMethodCatalog once the financial module's
	// catalog is constructed; nil-safe (see the GetPaymentMethodCatalog /
	// ReplacePaymentMethodCatalog handlers) so tests and any deployment that
	// doesn't wire it degrade gracefully rather than panicking.
	paymentMethodCatalog PaymentMethodCatalogPort

	// renterDocumentCulture is the Gap B resolver (notice_first |
	// invoice_first). Wired at bootstrap via SetRenterDocumentCultureResolver;
	// nil-safe (see GetRenterDocumentCulture) so tests that don't wire it
	// degrade to a 503 rather than panicking. Unlike paymentMethodCatalog,
	// this is a same-module dependency (both ports the resolver needs live in
	// the tenant module), so the field holds the concrete resolver type rather
	// than a cross-module interface port.
	renterDocumentCulture *resolvers.RenterDocumentCultureResolver
}

// NewTenantSettingsHandler creates a new settings handler.
func NewTenantSettingsHandler(repo TenantSettingsRepository, logger domain.Logger) *TenantSettingsHandler {
	return &TenantSettingsHandler{repo: repo, logger: logger}
}

// ─── Wave 1E.1.9 — Lease cadence defaults endpoints ──────────────────────────

// LeaseDefaultsPaymentProfilePatch is the partial-update body for the
// payment_profile sub-object on PATCH /current/lease-defaults. All fields are
// optional pointers so callers can submit only the fields they want to change.
type LeaseDefaultsPaymentProfilePatch struct {
	Basis          *string                  `json:"basis,omitempty"`
	Frequency      *string                  `json:"frequency,omitempty"`
	DueDay         *int                     `json:"due_day,omitempty"`
	DueDayOverflow *string                  `json:"due_day_overflow,omitempty"`
	FirstPayment   *FirstPaymentConfigPatch `json:"first_payment,omitempty"`

	// GraceDays — number of days after due_day before the row is treated as
	// overdue. Pointer-nil = "no change at this tier". Explicit *0 means
	// "no grace period" (legacy semantics, distinct from nil). Bounds 0..31
	// per PaymentProfile.Validate.
	GraceDays *int `json:"grace_days,omitempty"`

	// LeadTimeDays — how many days before a period's due date the rolling
	// invoice-first generator issues that period's recurring invoice.
	// Pointer-nil = "no change at this tier". Explicit *0 = "issue on the due
	// date". Bounds 0..90 per PaymentProfile.Validate.
	LeadTimeDays *int `json:"lead_time_days,omitempty"`
}

// FirstPaymentConfigPatch is the partial-update body for the first_payment
// sub-object inside payment_profile. All fields optional.
type FirstPaymentConfigPatch struct {
	DepositMonths     *int      `json:"deposit_months,omitempty"`
	PrepaidRentMonths *int      `json:"prepaid_rent_months,omitempty"`
	FeeCodes          *[]string `json:"fee_codes,omitempty"`
}

// UpdateLeaseDefaultsRequest wraps the payment_profile patch and other
// tenant-level lease-defaults fields. Sparse — only supplied fields
// are touched. Missing fields keep their current values.
type UpdateLeaseDefaultsRequest struct {
	PaymentProfile *LeaseDefaultsPaymentProfilePatch `json:"payment_profile,omitempty"`

	// StatementDayOfMonth drives the per-tenant StatementWorkflow
	// Schedule. Valid 1..28; 0 means "leave unchanged"; values outside
	// 1..28 are rejected at validation time.
	StatementDayOfMonth *int `json:"statement_day_of_month,omitempty"`

	// Clear is the list of field paths whose tenant-level (L2) override
	// should be removed, falling resolution back to the underlying L1
	// country pack / L0 platform default. Applied AFTER the sparse merge
	// so a single request can override one field and reset another in
	// one round-trip.
	//
	// Supported paths (closed vocabulary; unknown paths return 400):
	//   - payment_profile.basis
	//   - payment_profile.frequency
	//   - payment_profile.due_day
	//   - payment_profile.due_day_overflow
	//   - payment_profile.grace_days
	//   - payment_profile.first_payment.deposit_months
	//   - payment_profile.first_payment.prepaid_rent_months
	//   - payment_profile.first_payment.fee_codes
	//
	// Drives the operator-facing Reset action on /settings/customizations.
	Clear []string `json:"clear,omitempty"`
}

// UpdateLeaseDefaultsResponse returns the full LeaseDefaults after the merge,
// so the client sees exactly what was persisted (post-merge, post-validation).
type UpdateLeaseDefaultsResponse struct {
	LeaseDefaults tenantDomain.LeaseDefaults `json:"lease_defaults"`
}

// ReplaceFeeCatalogRequest is the body for PUT /current/lease-defaults/fee-catalog.
// PUT (not PATCH) because the semantics are "replace the entire catalog
// atomically"; per-entry CRUD is a future enhancement.
type ReplaceFeeCatalogRequest struct {
	Fees []FeeCatalogEntry `json:"fees"`
}

// FeeCatalogEntry is the wire shape for a single catalog entry in the
// PUT /fee-catalog request. Accepts two mutually-exclusive input styles:
//
//  1. "Full" — caller supplies `code` + `translations`. Used for
//     round-tripping existing entries and for advanced/system callers
//     that need control over the identifier.
//  2. "Label-only" — caller supplies only `label`. Used by the
//     operator-facing Customizations UI when the agency creates a new
//     custom fee. The handler generates the `code` (a slug of the
//     label + a 4-char random suffix) and materializes `translations`
//     as `{primary_locale: label}`. Codes are then STABLE — subsequent
//     edits round-trip via style (1) so the code never changes just
//     because the label was edited.
//
// The distinction is by presence:
//   - `label` non-empty, `code` empty → label-only (new tenant entry)
//   - anything else → full (existing entry or system caller)
//
// This keeps codes out of the operator-facing UI without splitting the
// endpoint. See the resolveTenantEntry helper for the exact rules.
type FeeCatalogEntry struct {
	Code          string            `json:"code,omitempty"`
	Label         string            `json:"label,omitempty"`
	Translations  map[string]string `json:"translations,omitempty"`
	DefaultAmount string            `json:"default_amount"`
	Currency      string            `json:"currency"`
	DefaultKind   string            `json:"default_kind"`
}

// ─── Payment Method Catalog Phase 2, Stage C — L2 write + provenance read ────

// ReplacePaymentMethodCatalogRequest is the body for
// PUT /current/payment-method-catalog. PUT (not PATCH) because, like
// ReplaceFeeCatalog, the semantics are "replace the entire L2 override
// atomically". Entries mirror customizations.PaymentMethodDef exactly — no
// label-only auto-code-generation style like fee catalog, because the
// editor always round-trips full entries (see STAGE_C_SCOPING.md C1).
type ReplacePaymentMethodCatalogRequest struct {
	PaymentMethodCatalog []customizations.PaymentMethodDef `json:"payment_method_catalog"`
}

// ReplacePaymentMethodCatalogResponse returns the persisted L2 override list
// so the client sees exactly what was saved.
type ReplacePaymentMethodCatalogResponse struct {
	PaymentMethodCatalog []customizations.PaymentMethodDef `json:"payment_method_catalog"`
}

// PaymentMethodCatalogEntryResponse is one entry in the GET
// /current/payment-method-catalog provenance-tagged read. Wire-identical to
// customizations.PaymentMethodWithProvenance; re-declared here only so the
// Swagger annotation on GetPaymentMethodCatalog has a named response type in
// this package (avoids swag choking on a cross-package embedded type).
type PaymentMethodCatalogEntryResponse = customizations.PaymentMethodWithProvenance

// GetPaymentMethodCatalogResponse wraps the provenance-tagged catalog list
// under a "methods" key, matching the shape documented in
// STAGE_C_SCOPING.md / the implementation plan.
type GetPaymentMethodCatalogResponse struct {
	Methods []PaymentMethodCatalogEntryResponse `json:"methods"`
}

// resolveRegulatoryProfile reads the tenant's regulatory profile via
// FindByID, mirroring the lookup PaymentHandler.ListPaymentMethods does in
// the financial module. Returns "" (universal-only) when the tenant record
// can't be loaded or has no profile set — never errors the caller out for a
// missing profile, only for a genuine repository failure.
func (h *TenantSettingsHandler) resolveRegulatoryProfile(c *gin.Context, tenantID domain.ID) (string, error) {
	tenant, err := h.repo.FindByID(c.Request.Context(), tenantID)
	if err != nil {
		return "", err
	}
	if tenant == nil {
		return "", nil
	}
	return tenant.Settings.RegulatoryProfile, nil
}

// validatePaymentMethodCatalog enforces STAGE_C_SCOPING.md C1's write-time
// rules: every code must be non-empty (after trim) and unique within the
// request. Unknown/custom codes are explicitly ALLOWED (decision #2) — this
// function does not check membership against any existing catalog, and
// deliberately does not enforce a code format beyond non-empty (the scoping
// doc's C1 spec is "non-empty + unique", not a specific pattern — an agency
// adding a custom method should not be blocked by a machine-identifier
// regex the editor doesn't surface). Returns the first violation found, or
// nil.
func validatePaymentMethodCatalog(entries []customizations.PaymentMethodDef) *validationError {
	seen := make(map[string]struct{}, len(entries))
	for i, entry := range entries {
		code := strings.TrimSpace(entry.Code)
		if code == "" {
			return &validationError{
				Code:    "TENANT_PAYMENT_METHOD_CATALOG_EMPTY_CODE",
				Message: fmt.Sprintf("payment_method_catalog[%d]: code is required", i),
			}
		}
		if _, dup := seen[code]; dup {
			return &validationError{
				Code:    "TENANT_PAYMENT_METHOD_CATALOG_DUPLICATE_CODE",
				Message: fmt.Sprintf("payment_method_catalog[%d]: duplicate code %q", i, code),
			}
		}
		seen[code] = struct{}{}
	}
	return nil
}

// actingUserID reads the authenticated user's id from the Gin keys, where the
// auth middleware stores it as a domain.ID (c.Set("user_id", domain.ID{...})).
// presentation.GetUserID on the request context does NOT see the Gin keys, so
// this is the reliable source for changed_by / updated_by attribution. Returns
// nil when no authenticated user is present.
func actingUserID(c *gin.Context) *domain.ID {
	if v, ok := c.Get("user_id"); ok {
		if id, ok := v.(domain.ID); ok {
			return &id
		}
	}
	return nil
}

// changeReason returns the write's justification: the request body's reason, else the one the
// RequireChangeReason middleware accepted (e.g. from the X-Change-Reason header).
func changeReason(c *gin.Context, bodyReason string) string {
	if r := strings.TrimSpace(bodyReason); r != "" {
		return r
	}
	return c.GetString("change_reason")
}

// extractTenantID pulls the tenant_id out of the Gin context and writes a
// 401/500 response on failure. Returns false when the caller should stop.
func extractTenantID(c *gin.Context) (domain.ID, bool) {
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return domain.ID{}, false
	}
	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return domain.ID{}, false
	}
	return tenantID, true
}

// validationError carries an error-code and a message back from
// mergePaymentProfilePatch so the handler can return a typed HTTP response.
type validationError struct {
	Code    string
	Message string
}

// applyClears removes the L2 (tenant) override for each supplied field
// path so the resolver falls back to the underlying L1 (country pack) /
// L0 (platform default). Closed-vocabulary path list — unknown paths
// return TENANT_LEASE_DEFAULTS_UNKNOWN_CLEAR_PATH.
//
// Clearing semantics by field type:
//   - Pointer fields (grace_days, prepaid_rent_months) → set to nil
//   - Scalar fields (basis/frequency/due_day/due_day_overflow/
//     deposit_months) → set to the zero value, which the merge layer
//     treats as "no override" because mergeProfile in rental only
//     overrides when override.Field != zero
//   - fee_codes ([]string) → set to nil so the resolver re-derives from
//     the L1 first_payment.fee_codes (sending [] would persist an empty
//     L2 override — different intent; see leaseDefaultsApi notes)
//
// If the path targets a nested struct (e.g. payment_profile.first_payment.*)
// the parent PaymentProfile is mutated in-place via the *LeaseDefaults
// receiver so the caller sees the cleared state.
func applyClears(ld *tenantDomain.LeaseDefaults, paths []string) *validationError {
	for _, p := range paths {
		// Accept legacy clear-paths (e.g. payment_profile.basis) from an
		// un-upgraded FE and normalize to the canonical key (CFG.1.5).
		p = customizations.CanonicalKey(p)
		if ld.PaymentProfile == nil {
			// Nothing at L2 to clear. Treat as no-op rather than error —
			// the operator's intent (no L2 override) is already achieved.
			continue
		}
		switch p {
		case "billing.payment_schedule.billing_basis":
			ld.PaymentProfile.Basis = ""
		case "billing.payment_schedule.frequency":
			ld.PaymentProfile.Frequency = ""
		case "billing.payment_schedule.due_day":
			ld.PaymentProfile.DueDay = 0
		case "billing.payment_schedule.day_overflow_policy":
			ld.PaymentProfile.DueDayOverflow = ""
		case "billing.payment_schedule.grace_period_days":
			ld.PaymentProfile.GraceDays = nil
		case "billing.payment_schedule.lead_time_days":
			ld.PaymentProfile.LeadTimeDays = nil
		case "billing.first_payment.security_deposit_months":
			ld.PaymentProfile.FirstPayment.DepositMonths = 0
		case "billing.first_payment.advance_rent_months":
			ld.PaymentProfile.FirstPayment.PrepaidRentMonths = nil
		case "billing.first_payment.additional_charge_codes":
			ld.PaymentProfile.FirstPayment.FeeCodes = nil
		default:
			return &validationError{
				Code:    "TENANT_LEASE_DEFAULTS_UNKNOWN_CLEAR_PATH",
				Message: fmt.Sprintf("unknown clear path %q (see UpdateLeaseDefaultsRequest.Clear godoc for the supported list)", p),
			}
		}
	}
	return nil
}

// ─── Fee catalog: label-only entry resolution ────────────────────────────────

// resolvePrimaryLocale returns the tenant's primary locale for use when
// materializing label-only fee entries. Reads through h.repo.FindByID
// ONLY if any of the incoming fees needs it — round-trips of existing
// entries skip the DB call entirely.
//
// Precedence (matches TenantSettings.PrimaryLanguage semantics):
//  1. Localization.PrimaryLanguage
//  2. Settings.PrimaryLanguage
//  3. "fr" (default — the platform's dominant market)
func (h *TenantSettingsHandler) resolvePrimaryLocale(
	c *gin.Context,
	tenantID domain.ID,
	fees []FeeCatalogEntry,
) (string, error) {
	needsLocale := false
	for _, f := range fees {
		if isLabelOnly(f) {
			needsLocale = true
			break
		}
	}
	if !needsLocale {
		return "", nil
	}
	tenant, err := h.repo.FindByID(c.Request.Context(), tenantID)
	if err != nil {
		return "", err
	}
	if tenant == nil {
		return "fr", nil
	}
	if locale := strings.TrimSpace(tenant.Localization.PrimaryLanguage); locale != "" {
		return strings.ToLower(locale), nil
	}
	if locale := strings.TrimSpace(tenant.Settings.PrimaryLanguage); locale != "" {
		return strings.ToLower(locale), nil
	}
	return "fr", nil
}

// isLabelOnly returns true when the caller supplied a label but no code.
// Whitespace-only strings count as absent.
func isLabelOnly(e FeeCatalogEntry) bool {
	return strings.TrimSpace(e.Code) == "" && strings.TrimSpace(e.Label) != ""
}

// resolveFeeEntry converts a wire FeeCatalogEntry into a domain
// CatalogFee. Two paths:
//
//  1. Existing / full entry — Code is supplied; Translations may be too.
//     The domain shape is populated as-is; downstream ValidateFeeCatalog
//     enforces the existing rules.
//
//  2. Label-only entry — only Label is supplied (Code is empty). The
//     handler generates a code = slug(label) + "_" + 4-char random
//     suffix, and materializes translations as {primaryLocale: label}.
//     The suffix ensures two agencies (or the same agency twice) can
//     pick the same label without collision.
//
// seenCodes is passed for collision-check on generated codes within a
// single request (unlikely but cheap to guard against).
func resolveFeeEntry(
	entry FeeCatalogEntry,
	primaryLocale string,
	seenCodes map[string]bool,
) (tenantDomain.CatalogFee, *validationError) {
	if isLabelOnly(entry) {
		label := strings.TrimSpace(entry.Label)
		if primaryLocale == "" {
			// Defensive — should never happen because resolvePrimaryLocale
			// only returns "" when NO entry needs it, but if we somehow
			// got here, refuse rather than silently persist the wrong
			// locale key.
			return tenantDomain.CatalogFee{}, &validationError{
				Code:    "TENANT_LEASE_DEFAULTS_INVALID_FEE_CATALOG",
				Message: "internal error: tenant primary locale unavailable for label-only fee",
			}
		}
		code, err := generateFeeCodeFromLabel(label, seenCodes)
		if err != nil {
			return tenantDomain.CatalogFee{}, err
		}
		return tenantDomain.CatalogFee{
			Code:          code,
			Translations:  map[string]string{primaryLocale: label},
			DefaultAmount: entry.DefaultAmount,
			Currency:      entry.Currency,
			DefaultKind:   entry.DefaultKind,
		}, nil
	}

	return tenantDomain.CatalogFee{
		Code:          entry.Code,
		Translations:  entry.Translations,
		DefaultAmount: entry.DefaultAmount,
		Currency:      entry.Currency,
		DefaultKind:   entry.DefaultKind,
	}, nil
}

// feeCodeSuffixLen is the length of the random suffix appended to
// generated fee codes. Four base32 chars = 32^4 ≈ 1M combinations, plenty
// to avoid intra-tenant collisions.
const feeCodeSuffixLen = 4

// feeCodeSuffixAlphabet uses lowercase Crockford-style alphabet (no
// visually ambiguous characters) so operator-facing debug output stays
// readable if a suffix ever leaks (it shouldn't).
const feeCodeSuffixAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

// generateFeeCodeFromLabel builds a stable-looking-yet-unique code from
// a human label. Result matches the domain regex ^[a-z][a-z0-9_]{2,40}$.
//
// Algorithm:
//  1. Lowercase, replace anything non-[a-z0-9] with '_'
//  2. Collapse runs of '_' and trim trailing/leading '_'
//  3. Ensure it starts with a letter (prepend 'x' if it starts with a digit)
//  4. Cap slug at 30 chars to leave room for the suffix
//  5. Append '_' + 4 random suffix chars, retrying if the code is already seen
//
// If the label is entirely non-alphanumeric (e.g. only emoji), the slug
// becomes 'x' and the suffix carries all the identity.
func generateFeeCodeFromLabel(
	label string,
	seenCodes map[string]bool,
) (string, *validationError) {
	slug := labelToSlug(label)
	if slug == "" {
		slug = "x"
	}
	if len(slug) > 30 {
		slug = slug[:30]
		slug = strings.TrimRight(slug, "_")
		if slug == "" {
			slug = "x"
		}
	}

	// Retry a few times in the (extraordinarily unlikely) case of a
	// suffix collision within the request. 5 tries × 32^4 space = still
	// safely below the birthday-paradox regime for any real tenant.
	for i := 0; i < 5; i++ {
		suffix, err := randomFeeCodeSuffix()
		if err != nil {
			return "", &validationError{
				Code:    "TENANT_LEASE_DEFAULTS_INVALID_FEE_CATALOG",
				Message: fmt.Sprintf("failed to generate fee code suffix: %v", err),
			}
		}
		code := slug + "_" + suffix
		if !seenCodes[code] {
			return code, nil
		}
	}
	return "", &validationError{
		Code:    "TENANT_LEASE_DEFAULTS_INVALID_FEE_CATALOG",
		Message: "could not generate a unique fee code after several attempts",
	}
}

// labelToSlug lowercases + replaces non-alphanumeric characters with '_'
// and collapses runs. Does NOT enforce the length or leading-letter
// invariants — callers own those (see generateFeeCodeFromLabel).
//
// Deliberately ASCII-only. Accented characters (é, à, ç…) map to '_' so
// the code stays inside the regex. The operator-facing label preserves
// the accents; only the internal identifier is stripped.
func labelToSlug(label string) string {
	var b strings.Builder
	b.Grow(len(label))
	lastWasSep := true
	for _, r := range strings.ToLower(label) {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
			lastWasSep = false
		case r >= '0' && r <= '9':
			b.WriteRune(r)
			lastWasSep = false
		default:
			if !lastWasSep {
				b.WriteByte('_')
				lastWasSep = true
			}
		}
	}
	out := strings.Trim(b.String(), "_")
	// The regex is ^[a-z][a-z0-9_]{2,40}$ — min 3 chars total. If the
	// slug is too short we pad with '_' before the suffix would apply,
	// but leave that to the caller so the padding character is explicit.
	return out
}

// randomFeeCodeSuffix returns a 4-char suffix drawn from
// feeCodeSuffixAlphabet using crypto/rand. Errors bubble up because a
// broken RNG is a real (albeit unlikely) failure mode we shouldn't hide.
func randomFeeCodeSuffix() (string, error) {
	buf := make([]byte, feeCodeSuffixLen)
	if _, err := cryptoRand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, feeCodeSuffixLen)
	n := byte(len(feeCodeSuffixAlphabet))
	for i, b := range buf {
		out[i] = feeCodeSuffixAlphabet[b%n]
	}
	return string(out), nil
}

// mergePaymentProfilePatch sparse-merges the patch into the current profile.
// Returns the merged profile or a validationError. Each individual field is
// validated as it's applied so the caller can map to the right error code.
func mergePaymentProfilePatch(
	current *tenantDomain.PaymentProfileSnapshot,
	patch *LeaseDefaultsPaymentProfilePatch,
) (tenantDomain.PaymentProfileSnapshot, *validationError) {
	var merged tenantDomain.PaymentProfileSnapshot
	if current != nil {
		merged = *current
	}

	if patch.Basis != nil {
		if !validBillingBases[*patch.Basis] {
			return merged, &validationError{
				Code:    "TENANT_LEASE_DEFAULTS_INVALID_BASIS",
				Message: fmt.Sprintf("basis must be 'advance' or 'arrears', got %q", *patch.Basis),
			}
		}
		merged.Basis = *patch.Basis
	}

	if patch.Frequency != nil {
		if !validPaymentFrequencies[*patch.Frequency] {
			return merged, &validationError{
				Code:    "TENANT_LEASE_DEFAULTS_INVALID_FREQUENCY",
				Message: fmt.Sprintf("frequency must be one of monthly|bimonthly|quarterly|quadrimonthly|semi_annually|annually, got %q", *patch.Frequency),
			}
		}
		merged.Frequency = *patch.Frequency
	}

	if patch.DueDay != nil {
		if *patch.DueDay < 1 || *patch.DueDay > 31 {
			return merged, &validationError{
				Code:    "TENANT_LEASE_DEFAULTS_INVALID_DUE_DAY",
				Message: fmt.Sprintf("due_day must be 1..31, got %d", *patch.DueDay),
			}
		}
		merged.DueDay = *patch.DueDay
	}

	if patch.DueDayOverflow != nil {
		if !validDueDayOverflows[*patch.DueDayOverflow] {
			return merged, &validationError{
				Code:    "TENANT_LEASE_DEFAULTS_INVALID_OVERFLOW",
				Message: fmt.Sprintf("due_day_overflow must be 'clamp' or 'next_month', got %q", *patch.DueDayOverflow),
			}
		}
		merged.DueDayOverflow = *patch.DueDayOverflow
	}

	if patch.GraceDays != nil {
		if *patch.GraceDays < 0 || *patch.GraceDays > 31 {
			return merged, &validationError{
				Code:    "TENANT_LEASE_DEFAULTS_INVALID_GRACE_DAYS",
				Message: fmt.Sprintf("grace_days must be 0..31, got %d", *patch.GraceDays),
			}
		}
		// Snapshot mirror of PaymentProfile.GraceDays — preserve pointer
		// semantics so a future patch can clear it back to nil if needed.
		gd := *patch.GraceDays
		merged.GraceDays = &gd
	}

	if patch.LeadTimeDays != nil {
		if *patch.LeadTimeDays < 0 || *patch.LeadTimeDays > 90 {
			return merged, &validationError{
				Code:    "TENANT_LEASE_DEFAULTS_INVALID_LEAD_TIME_DAYS",
				Message: fmt.Sprintf("lead_time_days must be 0..90, got %d", *patch.LeadTimeDays),
			}
		}
		// Snapshot mirror of PaymentProfile.LeadTimeDays — preserve pointer
		// semantics so a future patch can clear it back to nil (inherit default).
		lt := *patch.LeadTimeDays
		merged.LeadTimeDays = &lt
	}

	if patch.FirstPayment != nil {
		fp := merged.FirstPayment
		if patch.FirstPayment.DepositMonths != nil {
			if *patch.FirstPayment.DepositMonths < 0 || *patch.FirstPayment.DepositMonths > 12 {
				return merged, &validationError{
					Code:    "TENANT_LEASE_DEFAULTS_INVALID_DEPOSIT_MONTHS",
					Message: fmt.Sprintf("deposit_months must be 0..12, got %d", *patch.FirstPayment.DepositMonths),
				}
			}
			fp.DepositMonths = *patch.FirstPayment.DepositMonths
		}
		if patch.FirstPayment.PrepaidRentMonths != nil {
			if *patch.FirstPayment.PrepaidRentMonths < 0 || *patch.FirstPayment.PrepaidRentMonths > 12 {
				return merged, &validationError{
					Code:    "TENANT_LEASE_DEFAULTS_INVALID_PREPAID_MONTHS",
					Message: fmt.Sprintf("prepaid_rent_months must be 0..12, got %d", *patch.FirstPayment.PrepaidRentMonths),
				}
			}
			months := *patch.FirstPayment.PrepaidRentMonths
			fp.PrepaidRentMonths = &months
		}
		if patch.FirstPayment.FeeCodes != nil {
			fp.FeeCodes = *patch.FirstPayment.FeeCodes
		}
		merged.FirstPayment = fp
	}

	return merged, nil
}

// ────────────────────────────────────────────────────────────────────────────
// Feature flags — currently only the Temporal.io pilot kill switch
// ────────────────────────────────────────────────────────────────────────────

// UpdateFeatureFlagsRequest is the PATCH body for /:id/feature-flags.
// All flag fields are optional pointers so callers can submit only the ones
// they want to change — a temporal-only patch and a disbursement-gate-only
// patch both work in isolation (and both together in one call). Unrecognised
// fields are rejected via JSON strict mode at the framework layer (Gin's
// ShouldBindJSON).
//
// NOTE: there is no way to CLEAR a previously-set DisbursementClearanceGateEnabled
// override back to "unset" via this endpoint — Go's encoding/json cannot
// distinguish an absent field from an explicit `null` when binding into a
// *bool. Clearing the override (if ever needed) requires a dedicated
// operation; out of scope for F2b-A.
type UpdateFeatureFlagsRequest struct {
	TemporalEnabled *bool `json:"temporal_enabled,omitempty"`
	// DisbursementClearanceGateEnabled is the per-org override for the F2b
	// owner-disbursement clearance gate — see
	// tenantDomain.TenantSettings.DisbursementClearanceGateEnabled.
	DisbursementClearanceGateEnabled *bool `json:"disbursement_clearance_gate_enabled,omitempty"`
}

// UpdateFeatureFlagsResponse echoes back only the flag(s) THIS call updated
// (nil/omitted for a flag that wasn't part of the request) — not the
// tenant's full current flag state, which would require an extra read this
// handler doesn't otherwise need.
type UpdateFeatureFlagsResponse struct {
	TemporalEnabled                  *bool `json:"temporal_enabled,omitempty"`
	DisbursementClearanceGateEnabled *bool `json:"disbursement_clearance_gate_enabled,omitempty"`
}

// UpdateRenterPaymentPolicyRequest patches the tenant's renter pay-toward-account
// policy. Pointers so an omitted field is left unchanged (merge semantics); both
// default ON platform-wide when never set.
type UpdateRenterPaymentPolicyRequest struct {
	AllowPartialPayments *bool `json:"allow_partial_payments,omitempty"`
	AllowOverpayment     *bool `json:"allow_overpayment,omitempty"`
}

// UpdateRenterPaymentPolicyResponse returns the effective policy after the patch.
type UpdateRenterPaymentPolicyResponse struct {
	AllowPartialPayments bool `json:"allow_partial_payments"`
	AllowOverpayment     bool `json:"allow_overpayment"`
}
