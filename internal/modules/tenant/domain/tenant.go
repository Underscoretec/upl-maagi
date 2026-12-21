package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/scheduling"
)

// Tenant represents an organizational tenant (agency) in the multi-tenant system
type Tenant struct {
	domain.AggregateRoot
	Name   string  `json:"name"`
	Slug   string  `json:"slug"`             // URL-friendly identifier (partial unique index in DB, excludes soft-deleted)
	Domain *string `json:"domain,omitempty"` // optional subdomain or custom domain (partial unique index in DB)
	// Country is the ISO 3166-1 alpha-2 code for this agency's primary jurisdiction
	// (e.g. "CI", "GH", "SN"). Set at tenant creation, immutable thereafter.
	// Drives country-pack (L1) selection in the customizations resolver.
	// See docs/architecture/customizations-resolver.md.
	//
	// Pointer + omitempty: nil during the rollout window (pre-backfill); once
	// populated everywhere, a follow-up migration sets NOT NULL and this can
	// change to a plain string field.
	Country         *string         `json:"country,omitempty"`
	AgencyType      AgencyType      `json:"agency_type"`
	AdminUserID     *domain.ID      `json:"admin_user_id,omitempty"`
	Status          TenantStatus    `json:"status"`
	DeletedAt       *time.Time      `json:"deleted_at,omitempty"`
	Subscription    Subscription    `json:"subscription"`
	OnboardingState OnboardingState `json:"onboarding_state"`
	Settings        TenantSettings  `json:"settings"`
	CompanyInfo     CompanyInfo     `json:"company_info"`
	BillingInfo     BillingInfo     `json:"billing_info"`
	PaymentMethods  PaymentMethods  `json:"payment_methods"`
	Localization    Localization    `json:"localization"`
	Branding        *Branding       `json:"branding,omitempty"`
	Integrations    Integrations    `json:"integrations"`
}

// TableName overrides the table name used by Tenant to include schema
func (Tenant) TableName() string {
	return domain.GetTableName("tenant.organizations", "organizations")
}

// TenantStatus represents the status of a tenant
type TenantStatus string

const (
	TenantStatusActive     TenantStatus = "active"
	TenantStatusSuspended  TenantStatus = "suspended"
	TenantStatusInactive   TenantStatus = "inactive"
	TenantStatusOnboarding TenantStatus = "onboarding"
	TenantStatusTrial      TenantStatus = "trial"
)

// AgencyType represents the type of real estate agency
type AgencyType string

const (
	AgencyTypeIndependent AgencyType = "independent_agency"
	AgencyTypeFranchise   AgencyType = "franchise"
	AgencyTypeNetwork     AgencyType = "network"
	AgencyTypeBrokerage   AgencyType = "brokerage"
)

// OnboardingStage represents the current stage of tenant onboarding
type OnboardingStage string

const (
	OnboardingStageCompanyInfo   OnboardingStage = "company_info"
	OnboardingStageAdminUser     OnboardingStage = "admin_user"
	OnboardingStagePayment       OnboardingStage = "payment"
	OnboardingStageConfiguration OnboardingStage = "configuration"
	OnboardingStageCompleted     OnboardingStage = "completed"
)

// OnboardingState represents the current state of tenant onboarding
type OnboardingState struct {
	Stage          OnboardingStage `json:"stage"`
	CompletedSteps []string        `json:"completed_steps"`
	PendingSteps   []string        `json:"pending_steps"`
	StartedAt      time.Time       `json:"started_at"`
	CompletedAt    *time.Time      `json:"completed_at,omitempty"`
	ErrorMessage   string          `json:"error_message,omitempty"`
}

// Subscription represents tenant subscription information
type Subscription struct {
	PlanID    string     `json:"plan_id"`
	PlanName  string     `json:"plan_name"`
	Status    string     `json:"status"`
	StartDate time.Time  `json:"start_date"`
	EndDate   *time.Time `json:"end_date,omitempty"`
	AutoRenew bool       `json:"auto_renew"`
	// MaxUsers / MaxProperties are DISPLAY-ONLY legacy hints and are NOT
	// authoritative for enforcement (and never were — pre-S3 quotas were stored
	// here but never checked). The authoritative per-plan limits live in
	// config.plan_quotas and are enforced by the shared EntitlementService; the
	// current usage + caps are served by GET /api/v1/entitlements/usage. Kept here
	// only for the existing API/JSON contract (FE still reads these fields).
	MaxUsers      int `json:"max_users"`
	MaxProperties int `json:"max_properties"`
}

// SubscriptionPlan represents available subscription plans
type SubscriptionPlan string

const (
	SubscriptionPlanStarter      SubscriptionPlan = "starter"
	SubscriptionPlanProfessional SubscriptionPlan = "professional"
	SubscriptionPlanEnterprise   SubscriptionPlan = "enterprise"
)

// AccountingSettings holds per-tenant accounting policy knobs stored inside
// TenantSettings.Accounting. "clearance" (default) gates owner-statement
// aggregation by cheque clearance; "deposit" uses PaidDate (or DueDate
// fallback) as the in-period anchor. See aggregator.AttributionMode for full
// semantics.
type AccountingSettings struct {
	OwnerStatementAttributionMode string `json:"owner_statement_attribution_mode,omitempty"`
}

// DefaultOwnerStatementAttributionMode is the L0 platform-default owner-statement
// attribution mode (the floor returned when no tenant override is set). Config
// reorg axis A1: this is the Initial of the owner_statement_attribution_mode
// resolver — see SqlcTenantRepository.GetOwnerStatementAttributionMode.
const DefaultOwnerStatementAttributionMode = "clearance"

// GenerationSettings holds the two L2 generation-timing knobs stored inside
// TenantSettings.Generation. Each is a pointer so "nil" means "unset → inherit
// the L0 platform default" (DefaultRenterGenerationSchedule /
// DefaultOwnerGenerationSchedule). Config reorg axis F — resolved by
// SqlcTenantRepository.GetRenterGenerationSchedule / GetOwnerGenerationSchedule.
// See docs/proposals/customizations/generation-scheduling-unification.md.
type GenerationSettings struct {
	RenterGenerationSchedule *scheduling.GenerationSchedule `json:"renter_generation_schedule,omitempty"`
	OwnerGenerationSchedule  *scheduling.GenerationSchedule `json:"owner_generation_schedule,omitempty"`
}

// TenantSettings represents tenant-specific settings
type TenantSettings struct {
	AllowSelfRegistration bool                                      `json:"allow_self_registration"`
	DefaultUserRole       string                                    `json:"default_user_role"`
	PrimaryLanguage       string                                    `json:"primary_language,omitempty"`
	SupportedLanguages    []string                                  `json:"supported_languages"`
	Timezone              string                                    `json:"timezone"`
	Currency              string                                    `json:"currency"`
	MaxUsers              int                                       `json:"max_users"`
	Features              map[string]bool                           `json:"features"`
	RegulatoryProfile     string                                    `json:"regulatory_profile,omitempty"`
	Workflows             map[string]domain.TenantWorkflowOverrides `json:"workflows,omitempty"`
	Accounting            AccountingSettings                        `json:"accounting,omitempty"`
	// Generation holds the per-tenant generation-timing knobs (renter/owner
	// schedules). Config reorg axis F — see GenerationSettings.
	Generation GenerationSettings `json:"generation,omitempty"`
	// LeaseDefaults holds tenant-level payment profile and fee catalog defaults
	// for new leases. Kept as a sibling of Accounting (owner-side policy) so
	// the lease lifecycle and the owner-statement aggregator have separate read
	// paths. See lease_defaults.go for the full type definition.
	LeaseDefaults LeaseDefaults `json:"lease_defaults,omitempty"`
	// PaymentMethodCatalog holds this tenant's L2 override for the payment-
	// method catalog (Payment Method Catalog Phase 2, Stage B) — add /
	// disable (Enabled=false) / relabel / reorder a method for THIS tenant
	// only. Resolved on top of the platform default (L0) and country pack
	// (L1) by financialServices.PaymentMethodCatalog.ListForTenant via the
	// customizations resolver (internal/shared/customizations.Resolve[T]).
	// Empty (the default) contributes nothing — the tenant inherits L0+L1
	// unchanged. See docs/proposals/customizations/01-framework-proposal.md
	// §"Payment Method Catalog Phase 2 alignment".
	//
	// NOT the same concept as the sibling PaymentMethods field on Tenant
	// (below) — that one is the agency's own billing instruments (their
	// card / bank account on file with MAAGI), unrelated to the renter-
	// facing catalog of accepted payment methods this field customizes.
	PaymentMethodCatalog []customizations.PaymentMethodDef `json:"payment_method_catalog,omitempty"`
	// TemporalEnabled is the per-tenant opt-OUT for Temporal workflow
	// orchestration. Default TRUE (set by NewTenant). When false for a tenant,
	// the Workflow Starter Consumer skips dispatch and the legacy
	// fire-and-forget handlers (PortalInviteEventHandler, RenterStatusEventHandler,
	// etc.) stay authoritative for that tenant.
	//
	// Gate stack (see docs/architecture/temporal-workflow-orchestration.md §7):
	//   1. TEMPORAL_GLOBAL_DISABLED env var (emergency cluster-wide off)
	//   2. Per-workflow registration (implicit, via WorkflowStarter routes)
	//   3. THIS flag (per-tenant opt-out)
	//
	// Tri-state (*bool, CFG.3c-prep: homed to config.tenant_settings key
	// "workflows.temporal.enabled"): nil = inherit the default-true floor,
	// &false = per-tenant opt-OUT, &true = explicit on. NOTE: deliberately NO
	// `omitempty` — the flag always appears in the JSON serialization (null when
	// nil) so callers reading GET /api/v1/tenants/:id see it unambiguously.
	TemporalEnabled *bool `json:"temporal_enabled"`

	// RenterPayment holds this tenant's renter-payment policy overrides
	// (pay-toward-account). Both flags default ON platform-wide; an agency opts
	// OUT by setting a flag to false. Pointers so "not set" (nil) is
	// distinguishable from an explicit false — see AllowPartialPayments /
	// AllowOverpayment accessors below.
	RenterPayment RenterPaymentPolicy `json:"renter_payment,omitempty"`

	// RenterDocumentCulture holds this tenant's L2 override for the renter
	// document-culture knob (notice_first | invoice_first) — see
	// customizations.RenterDocumentCulture. Empty (the default) contributes
	// nothing — the tenant inherits the country pack (L1) or the platform
	// default (L0) unchanged. Resolved by
	// tenantResolvers.RenterDocumentCultureResolver via the customizations
	// framework. Gap B of docs/proposals/agency/renter-statements-and-document-culture.md
	// — config + resolver + read only, no behavioral gating.
	RenterDocumentCulture customizations.RenterDocumentCulture `json:"renter_document_culture,omitempty"`

	// MoveInspectionTemplate holds this tenant's L2 override for the move-in/
	// move-out inspection template (rooms/items checklist, condition scale,
	// meters) — see customizations.MoveInspectionTemplate. An all-empty-section
	// value (the default) contributes nothing — the tenant inherits the country
	// pack (L1) or the platform default (L0) unchanged. Resolved by
	// tenantResolvers.MoveInspectionTemplateResolver via the customizations
	// framework; merged by section (non-empty section replaces).
	MoveInspectionTemplate customizations.MoveInspectionTemplate `json:"move_inspection_template,omitempty"`

	// ChargeSchedule holds this tenant's L2 additions/overrides to the move-out
	// standard-charge schedule (barème). Merged by code on top of the country
	// pack (L1) by ChargeScheduleResolver. Empty (the default) contributes
	// nothing.
	ChargeSchedule customizations.ChargeSchedule `json:"charge_schedule,omitempty"`

	// DisbursementClearanceGateEnabled is this tenant's L2 override for the
	// F2b owner-disbursement clearance gate (see
	// financial/application/services.DisbursementService.Create and
	// config.FeatureFlags.DisbursementClearanceGateEnabled, the L0 platform
	// default — OFF). A pointer so "unset" (nil) is distinguishable from an
	// explicit true/false: when nil, the tenant inherits the global flag
	// unchanged; when set, this value wins regardless of the global flag's
	// value. Resolved by DisbursementService.effectiveClearanceGateEnabled
	// via a TTL-cached adapter wired in
	// cmd/api/bootstrap/modules/financial_routes.go (mirrors how
	// TemporalEnabled is read, but tri-state rather than default-true).
	DisbursementClearanceGateEnabled *bool `json:"disbursement_clearance_gate_enabled,omitempty"`

	// ControlCenterClose is this tenant's L2 override for the Financial
	// Control Center's month-end-close checklist (reporting's
	// KPITrackerService.GetControlCenter — see
	// reportingServices.ControlCenterMonthEndClose). Default (the zero
	// value, i.e. unset) = enabled, every standard task — see
	// ControlCenterCloseEnabled/ControlCenterCloseTaskKeys below. Set via
	// PATCH /api/v1/tenants/current/control-center-close.
	ControlCenterClose ControlCenterCloseConfig `json:"control_center_close,omitempty"`
}

// ControlCenterCloseConfig is the per-tenant override for the Financial
// Control Center's month-end close checklist. Enabled is a pointer so
// "unset" (nil) is distinguishable from an explicit false — mirrors
// DisbursementClearanceGateEnabled's tri-state pattern above; default
// (unset) is enabled=true. TaskKeys, when non-empty, restricts the checklist
// to that subset of reportingServices.StandardCloseTasks' keys (bare keys,
// e.g. "receipts_reconciled"), always rendered in the standard order; empty
// (the default) means "all standard tasks".
type ControlCenterCloseConfig struct {
	Enabled  *bool    `json:"enabled,omitempty"`
	TaskKeys []string `json:"task_keys,omitempty"`
}

// ControlCenterCloseEnabled reports whether this tenant's month-end close
// checklist is enabled. Default (unset) = true.
func (s TenantSettings) ControlCenterCloseEnabled() bool {
	return s.ControlCenterClose.Enabled == nil || *s.ControlCenterClose.Enabled
}

// ControlCenterCloseTaskKeys reports this tenant's configured close
// task-key subset. Empty (the default/unset) means "all standard tasks" —
// callers should treat an empty slice as "no restriction", not "zero tasks".
func (s TenantSettings) ControlCenterCloseTaskKeys() []string {
	return s.ControlCenterClose.TaskKeys
}

// DisbursementClearanceGateOverride reports whether this tenant has set an
// explicit override for the disbursement clearance gate, returning the
// override value and true, or false and ok=false when unset (the caller
// should fall back to the platform-wide default — see
// config.FeatureFlags.IsDisbursementClearanceGateEnabled).
func (s TenantSettings) DisbursementClearanceGateOverride() (enabled bool, ok bool) {
	if s.DisbursementClearanceGateEnabled == nil {
		return false, false
	}
	return *s.DisbursementClearanceGateEnabled, true
}

// RenterPaymentPolicy is the per-tenant override for the renter
// pay-toward-account flow. nil pointer = inherit the platform default (ON).
type RenterPaymentPolicy struct {
	AllowPartialPayments *bool `json:"allow_partial_payments,omitempty"`
	AllowOverpayment     *bool `json:"allow_overpayment,omitempty"`
}

// AllowPartialPayments reports whether a renter may pay LESS than the lease
// balance. Default ON; an agency opts out by setting the flag to false.
func (s TenantSettings) AllowPartialPayments() bool {
	return s.RenterPayment.AllowPartialPayments == nil || *s.RenterPayment.AllowPartialPayments
}

// AllowOverpayment reports whether a renter may pay MORE than the lease balance
// (excess → renter credit). Default ON; an agency opts out with false.
func (s TenantSettings) AllowOverpayment() bool {
	return s.RenterPayment.AllowOverpayment == nil || *s.RenterPayment.AllowOverpayment
}

// PaymentMethod represents a payment method for the tenant
type PaymentMethod struct {
	ID         string                 `json:"id"`
	Type       string                 `json:"type"`     // card, bank_transfer, mobile_money
	Provider   string                 `json:"provider"` // stripe, orange_money, etc.
	IsDefault  bool                   `json:"is_default"`
	Details    map[string]interface{} `json:"details"`
	VerifiedAt *time.Time             `json:"verified_at,omitempty"`
}

// PaymentMethods is a custom slice type for JSON scanning
type PaymentMethods []PaymentMethod

// Localization represents localization settings for the tenant
type Localization struct {
	PrimaryLanguage    string   `json:"primary_language"`
	SecondaryLanguages []string `json:"secondary_languages,omitempty"`
	Timezone           string   `json:"timezone"`
	Currency           string   `json:"currency"`
	// DateFormat removed — civil date rendering is derived from the
	// tenant's ISO 3166-1 alpha-2 country code via
	// shared/domain.FormatDateForCountry, not stored per-tenant.
	NumberFormat  NumberFormat  `json:"number_format"`
	AddressFormat AddressFormat `json:"address_format"`
}

// NumberFormat represents number formatting preferences
type NumberFormat struct {
	DecimalSeparator   string `json:"decimal_separator"`
	ThousandsSeparator string `json:"thousands_separator"`
	CurrencyPosition   string `json:"currency_position"` // prefix or suffix
}

// AddressFormat represents address formatting preferences
type AddressFormat struct {
	StreetFirst      bool     `json:"street_first"`
	PostalCodeFormat string   `json:"postal_code_format"`
	RequiredFields   []string `json:"required_fields"`
}

// Branding represents branding configuration for the tenant
type Branding struct {
	LogoURL            string   `json:"logo_url,omitempty"`
	PrimaryColor       string   `json:"primary_color,omitempty"`
	SecondaryColor     string   `json:"secondary_color,omitempty"`
	AccentColor        string   `json:"accent_color,omitempty"`
	BrandFonts         []string `json:"brand_fonts,omitempty"`
	LetterheadTemplate string   `json:"letterhead_template,omitempty"`
	EmailSignature     string   `json:"email_signature,omitempty"`
}

// Integration represents an external service integration
type Integration struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"` // payment_gateway, property_portal, accounting
	Provider  string                 `json:"provider"`
	Config    map[string]interface{} `json:"config"`
	Enabled   bool                   `json:"enabled"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// Integrations is a custom slice type for JSON scanning
type Integrations []Integration

// CompanyInfo represents company information for a tenant
type CompanyInfo struct {
	LegalName       string `json:"legal_name"`
	BusinessLicense string `json:"business_license,omitempty"`
	TaxID           string `json:"tax_id,omitempty"`
	RegistrationNum string `json:"registration_num,omitempty"`
	// ShortCode is the agency's short code (2-10 chars, A-Z 0-9 and "-"), used as
	// the {TENANT_CODE} numbering token. Empty = a deterministic code derived
	// from the tenant id applies (numbering.DefaultAgencyCode).
	ShortCode     string         `json:"short_code,omitempty"`
	Address       domain.Address `json:"address"`
	Phone         domain.Phone   `json:"phone,omitempty"`
	Email         domain.Email   `json:"email,omitempty"`
	Website       string         `json:"website,omitempty"`
	Description   string         `json:"description,omitempty"`
	BusinessHours BusinessHours  `json:"business_hours,omitempty"`
	// Legal holds the agency's legal details (legal form, registration and
	// tax numbers, representative), keyed by the field keys of its country's
	// business_registration form and validated against it on save. Saved
	// through PUT /tenants/current/legal-details only.
	Legal map[string]any `json:"legal,omitempty"`
}

// BusinessHours represents business hours for each day
type BusinessHours struct {
	Monday    *DayHours `json:"monday,omitempty"`
	Tuesday   *DayHours `json:"tuesday,omitempty"`
	Wednesday *DayHours `json:"wednesday,omitempty"`
	Thursday  *DayHours `json:"thursday,omitempty"`
	Friday    *DayHours `json:"friday,omitempty"`
	Saturday  *DayHours `json:"saturday,omitempty"`
	Sunday    *DayHours `json:"sunday,omitempty"`
}

// DayHours represents opening and closing hours for a day
type DayHours struct {
	Open   string `json:"open"`
	Close  string `json:"close"`
	Closed bool   `json:"closed"`
}

// BillingInfo represents billing information for a tenant
type BillingInfo struct {
	BillingEmail   domain.Email   `json:"billing_email"`
	BillingAddress domain.Address `json:"billing_address"`
	PaymentMethod  string         `json:"payment_method,omitempty"`
	TaxRate        float64        `json:"tax_rate"`
	Currency       string         `json:"currency"`
}

// generateSlug creates a URL-friendly slug from a name
func generateSlug(name string) string {
	// Convert to lowercase
	slug := strings.ToLower(name)

	// Replace spaces with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")

	// Remove special characters, keep only alphanumeric and hyphens
	reg := regexp.MustCompile(`[^a-z0-9\-]`)
	slug = reg.ReplaceAllString(slug, "")

	// Remove multiple consecutive hyphens
	reg = regexp.MustCompile(`-+`)
	slug = reg.ReplaceAllString(slug, "-")

	// Remove leading/trailing hyphens
	slug = strings.Trim(slug, "-")

	// Ensure slug is not empty
	if slug == "" {
		slug = "tenant"
	}

	return slug
}

// NewTenant creates a new tenant with initial onboarding state
func NewTenant(name, tenantDomain string, companyInfo CompanyInfo) (*Tenant, error) {
	if name == "" {
		return nil, domain.NewValidationError("name", "tenant name is required")
	}

	// Domain is optional, so we can accept empty tenantDomain

	if companyInfo.LegalName == "" {
		return nil, domain.NewValidationError("legal_name", "company legal name is required")
	}

	// Handle optional domain
	var domainPtr *string
	if tenantDomain != "" {
		domainPtr = &tenantDomain
	}

	// CRITICAL: For organizations (tenants), tenant_id MUST equal id (self-referential)
	// This is the "bootstrap" case - an organization belongs to itself
	// This allows the RLS policy to permit INSERT where tenant_id = id
	tenantID := domain.NewID()
	createdByID := domain.NewID() // System-created, placeholder for now

	tenant := &Tenant{
		AggregateRoot: domain.NewAggregateRoot(tenantID, tenantID, createdByID),
		Name:          name,
		Slug:          generateSlug(name),
		Domain:        domainPtr,
		AgencyType:    AgencyTypeIndependent,
		Status:        TenantStatusOnboarding,
		CompanyInfo:   companyInfo,
		OnboardingState: OnboardingState{
			Stage:          OnboardingStageCompanyInfo,
			CompletedSteps: []string{"company_info"},
			PendingSteps:   []string{"admin_user", "payment", "configuration"},
			StartedAt:      time.Now(),
		},
		Settings: TenantSettings{
			AllowSelfRegistration: false,
			DefaultUserRole:       "agent",
			SupportedLanguages:    []string{"fr", "en"},
			// No Timezone or Currency here: set, they would override the
			// country's (Localization).
			MaxUsers: 10,
			Features: map[string]bool{"property_management": true, "basic_reporting": true},
		},
		Subscription: Subscription{
			PlanID:        string(SubscriptionPlanStarter),
			PlanName:      "Starter Plan",
			Status:        "trial",
			StartDate:     time.Now(),
			AutoRenew:     true,
			MaxUsers:      10,
			MaxProperties: 50,
		},
		// Language, time zone and currency come from the country (SetCountry),
		// then ApplyLocalizationFallbacks.
		Localization: Localization{
			NumberFormat: NumberFormat{
				DecimalSeparator:   ",",
				ThousandsSeparator: " ",
				CurrencyPosition:   "suffix",
			},
			AddressFormat: AddressFormat{
				StreetFirst:      true,
				PostalCodeFormat: "\\d{5}",
				RequiredFields:   []string{"street", "city", "region"},
			},
		},
		PaymentMethods: PaymentMethods{},
		Integrations:   Integrations{},
	}

	// Emit domain event
	domainValue := ""
	if tenant.Domain != nil {
		domainValue = *tenant.Domain
	}
	tenant.AddEvent(NewTenantCreatedEvent(tenant.ID, tenant.Name, domainValue, tenant.CompanyInfo.Email.String()))

	return tenant, nil
}

// NewTenantWithOptions creates a new tenant with additional options
func NewTenantWithOptions(name, tenantDomain string, agencyType AgencyType, companyInfo CompanyInfo, plan SubscriptionPlan) (*Tenant, error) {
	tenant, err := NewTenant(name, tenantDomain, companyInfo)
	if err != nil {
		return nil, err
	}

	tenant.AgencyType = agencyType

	// Set subscription based on plan
	switch plan {
	case SubscriptionPlanProfessional:
		tenant.Subscription.PlanID = string(plan)
		tenant.Subscription.PlanName = "Professional Plan"
		tenant.Subscription.MaxUsers = 50
		tenant.Subscription.MaxProperties = 500
		tenant.Settings.Features["advanced_reporting"] = true
		tenant.Settings.Features["api_access"] = true
	case SubscriptionPlanEnterprise:
		tenant.Subscription.PlanID = string(plan)
		tenant.Subscription.PlanName = "Enterprise Plan"
		tenant.Subscription.MaxUsers = -1      // unlimited
		tenant.Subscription.MaxProperties = -1 // unlimited
		tenant.Settings.Features["advanced_reporting"] = true
		tenant.Settings.Features["api_access"] = true
		tenant.Settings.Features["white_label"] = true
		tenant.Settings.Features["custom_integrations"] = true
	}

	return tenant, nil
}

// CompleteOnboardingStep marks an onboarding step as completed
func (t *Tenant) CompleteOnboardingStep(step string) error {
	// Check if step is already completed
	for _, completed := range t.OnboardingState.CompletedSteps {
		if completed == step {
			return domain.NewBusinessLogicError("step_already_completed", "onboarding step already completed")
		}
	}

	// Add to completed steps
	t.OnboardingState.CompletedSteps = append(t.OnboardingState.CompletedSteps, step)

	// Remove from pending steps
	newPending := make([]string, 0)
	for _, pending := range t.OnboardingState.PendingSteps {
		if pending != step {
			newPending = append(newPending, pending)
		}
	}
	t.OnboardingState.PendingSteps = newPending

	// Update stage based on completed steps
	t.updateOnboardingStage()

	// Emit domain event
	t.AddEvent(NewTenantOnboardingStepCompletedEvent(t.ID, step, string(t.OnboardingState.Stage)))

	return nil
}

// updateOnboardingStage updates the current onboarding stage
func (t *Tenant) updateOnboardingStage() {
	completedSteps := make(map[string]bool)
	for _, step := range t.OnboardingState.CompletedSteps {
		completedSteps[step] = true
	}

	switch {
	case len(t.OnboardingState.PendingSteps) == 0:
		t.OnboardingState.Stage = OnboardingStageCompleted
		now := time.Now()
		t.OnboardingState.CompletedAt = &now
		t.Status = TenantStatusActive
	case completedSteps["configuration"]:
		t.OnboardingState.Stage = OnboardingStageConfiguration
	case completedSteps["payment"]:
		t.OnboardingState.Stage = OnboardingStagePayment
	case completedSteps["admin_user"]:
		t.OnboardingState.Stage = OnboardingStageAdminUser
	default:
		t.OnboardingState.Stage = OnboardingStageCompanyInfo
	}
}

// Suspend suspends the tenant
func (t *Tenant) Suspend(reason string) error {
	if t.Status == TenantStatusSuspended {
		return domain.NewBusinessLogicError("already_suspended", "tenant is already suspended")
	}

	previousStatus := t.Status
	t.Status = TenantStatusSuspended
	t.UpdatedAt = time.Now()

	// Emit domain event
	t.AddEvent(NewTenantSuspendedEvent(t.ID, reason, string(previousStatus)))

	return nil
}

// SetCountry records the agency's country (ISO 3166-1 alpha-2, e.g. "CI"). It
// selects the country's settings (payment methods, documents, regulatory
// defaults), so it is set once: at creation, or later on an agency that has
// none. Changing an existing country is refused. The agency's language,
// currency and time zone, where not set yet, take the country's values.
func (t *Tenant) SetCountry(code string) error {
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) != 2 || code[0] < 'A' || code[0] > 'Z' || code[1] < 'A' || code[1] > 'Z' {
		return domain.NewValidationError("country", "country must be an ISO 3166-1 alpha-2 code (e.g. CI)")
	}
	if t.Country != nil && *t.Country != "" {
		if *t.Country == code {
			return nil
		}
		return domain.NewBusinessLogicError("country_immutable", "the agency's country is already set and cannot be changed")
	}
	t.Country = &code
	if l, ok := domain.LocalizationForCountry(code); ok {
		fillEmpty(&t.Localization.PrimaryLanguage, l.Language)
		fillEmpty(&t.Localization.Currency, l.Currency)
		fillEmpty(&t.Localization.Timezone, l.Timezone)
	}
	t.UpdatedAt = time.Now()
	return nil
}

// Platform fallbacks for an agency whose country gives no value.
const (
	FallbackLanguage = "fr"
	FallbackCurrency = "XOF"
)

// ApplyLocalizationFallbacks sets the platform's language and currency where
// neither the request nor the country gave one. The time zone has no fallback:
// it stays empty until the country or the agency sets it.
func (t *Tenant) ApplyLocalizationFallbacks() {
	fillEmpty(&t.Localization.PrimaryLanguage, FallbackLanguage)
	fillEmpty(&t.Localization.Currency, FallbackCurrency)
}

func fillEmpty(field *string, value string) {
	if strings.TrimSpace(*field) == "" && value != "" {
		*field = value
	}
}

// Activate activates the tenant
func (t *Tenant) Activate() error {
	if t.Status == TenantStatusActive {
		return domain.NewBusinessLogicError("already_active", "tenant is already active")
	}

	previousStatus := t.Status
	t.Status = TenantStatusActive
	t.UpdatedAt = time.Now()

	// Emit domain event
	t.AddEvent(NewTenantActivatedEvent(t.ID, string(previousStatus)))

	return nil
}

// Deactivate soft-deletes the tenant by setting status to inactive
func (t *Tenant) Deactivate(reason string) {
	previousStatus := t.Status
	t.Status = TenantStatusInactive
	now := time.Now()
	t.UpdatedAt = now
	t.DeletedAt = &now

	// Emit the existing TenantDeletedEvent (semantically: tenant was deactivated/removed)
	t.AddEvent(NewTenantDeletedEvent(t.ID, t.Name, reason))
	_ = previousStatus // logged via the event
}

// UpdateSettings updates tenant settings
func (t *Tenant) UpdateSettings(settings TenantSettings) error {
	if settings.MaxUsers < 1 {
		return domain.NewValidationError("max_users", "max users must be at least 1")
	}

	t.Settings = settings
	t.UpdatedAt = time.Now()

	// Emit domain event
	t.AddEvent(NewTenantSettingsUpdatedEvent(t.ID, settings))

	return nil
}

// UpdateSubscription updates tenant subscription
func (t *Tenant) UpdateSubscription(subscription Subscription) error {
	if subscription.PlanID == "" {
		return domain.NewValidationError("plan_id", "plan ID is required")
	}

	oldPlan := t.Subscription.PlanID
	t.Subscription = subscription
	t.UpdatedAt = time.Now()

	// Emit domain event
	t.AddEvent(NewTenantSubscriptionUpdatedEvent(t.ID, oldPlan, subscription.PlanID))

	return nil
}

// SetAdminUser sets the admin user for the tenant
func (t *Tenant) SetAdminUser(userID domain.ID) {
	t.AdminUserID = &userID
	t.CompleteOnboardingStep("admin_user")
}

// AddPaymentMethod adds a payment method to the tenant
func (t *Tenant) AddPaymentMethod(method PaymentMethod) {
	// Set as default if it's the first payment method
	if len(t.PaymentMethods) == 0 {
		method.IsDefault = true
	}

	t.PaymentMethods = append(t.PaymentMethods, method)
	t.CompleteOnboardingStep("payment")
}

// SetBranding sets the branding configuration for the tenant
func (t *Tenant) SetBranding(branding Branding) {
	t.Branding = &branding
}

// AddIntegration adds an external integration
func (t *Tenant) AddIntegration(integration Integration) {
	integration.CreatedAt = time.Now()
	integration.UpdatedAt = time.Now()
	t.Integrations = append(t.Integrations, integration)
}

// UpdateLocalization updates the localization settings
func (t *Tenant) UpdateLocalization(localization Localization) {
	t.Localization = localization
}

// GORM integration for JSONB fields
func (os *OnboardingState) Scan(value interface{}) error {
	if value == nil {
		*os = OnboardingState{}
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, os)
	}

	return fmt.Errorf("cannot scan %T into OnboardingState", value)
}

func (os OnboardingState) Value() (driver.Value, error) {
	return json.Marshal(os)
}

func (s *Subscription) Scan(value interface{}) error {
	if value == nil {
		*s = Subscription{}
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, s)
	}

	return fmt.Errorf("cannot scan %T into Subscription", value)
}

func (s Subscription) Value() (driver.Value, error) {
	return json.Marshal(s)
}

func (ts *TenantSettings) Scan(value interface{}) error {
	if value == nil {
		*ts = TenantSettings{}
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, ts)
	}

	return fmt.Errorf("cannot scan %T into TenantSettings", value)
}

func (ts TenantSettings) Value() (driver.Value, error) {
	return json.Marshal(ts)
}

func (ci *CompanyInfo) Scan(value interface{}) error {
	if value == nil {
		*ci = CompanyInfo{}
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, ci)
	}

	return fmt.Errorf("cannot scan %T into CompanyInfo", value)
}

func (ci CompanyInfo) Value() (driver.Value, error) {
	return json.Marshal(ci)
}

func (bi *BillingInfo) Scan(value interface{}) error {
	if value == nil {
		*bi = BillingInfo{}
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, bi)
	}

	return fmt.Errorf("cannot scan %T into BillingInfo", value)
}

func (bi BillingInfo) Value() (driver.Value, error) {
	return json.Marshal(bi)
}

// PaymentMethods slice JSON scanning for GORM
func (pm *PaymentMethods) Scan(value interface{}) error {
	if value == nil {
		*pm = PaymentMethods{}
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, pm)
	}

	return fmt.Errorf("cannot scan %T into PaymentMethods", value)
}

func (pm PaymentMethods) Value() (driver.Value, error) {
	return json.Marshal(pm)
}

// Integrations slice JSON scanning for GORM
func (i *Integrations) Scan(value interface{}) error {
	if value == nil {
		*i = Integrations{}
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, i)
	}

	return fmt.Errorf("cannot scan %T into Integrations", value)
}

func (i Integrations) Value() (driver.Value, error) {
	return json.Marshal(i)
}

// Scan implements the sql.Scanner interface for Localization
func (l *Localization) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	if bytes, ok := value.([]byte); ok {
		return json.Unmarshal(bytes, l)
	}

	return fmt.Errorf("cannot scan %T into Localization", value)
}

// Value implements the driver.Valuer interface for Localization
func (l Localization) Value() (driver.Value, error) {
	return json.Marshal(l)
}

// ConfigLayerSnapshot carries the raw L2 (tenant) overrides for registry knobs,
// keyed by knob key, so the effective-config read can determine each knob's
// winning layer (custom vs inherited) WITHOUT the presentation layer touching the
// settings struct directly (see internal/architecture/config_resolver_contract_test.go).
// A key is present ONLY when the tenant explicitly overrode it; an absent key
// means "no tenant override — resolves to the inherited default". The repository
// (the allowed layer) populates this from the settings struct. The
// payment_profile.* family is resolved separately (it has a country-pack layer).
type ConfigLayerSnapshot struct {
	Overrides map[string]any
}

// Override returns the L2 value for a knob and whether the tenant set it.
func (s ConfigLayerSnapshot) Override(key string) (any, bool) {
	v, ok := s.Overrides[key]
	return v, ok
}

// ConfigKnobWrite is one validated knob change for the generic config write
// (PATCH /config). The presentation layer validates each value against the knob
// registry and passes these to the repository, which maps key → settings field
// and applies them (the field access stays in the repo/domain layer — see the
// config-resolver architecture contract). Value is the raw JSON value.
type ConfigKnobWrite struct {
	Key   string
	Value json.RawMessage
}

// TenantSettingsVersion is one immutable snapshot of a tenant's settings JSONB,
// recorded on every settings write (config schema & versioning Phase 2, L2 — the
// tenant-isolated analog of domain.RegulatoryProfileVersion). Append-only; see
// migration 20261012191731_create_tenant_settings_versions.sql.
type TenantSettingsVersion struct {
	ID             domain.ID       `json:"id"`
	TenantID       domain.ID       `json:"tenant_id"`
	Version        int             `json:"version"`
	Settings       json.RawMessage `json:"settings"`
	ChangedBy      *domain.ID      `json:"changed_by,omitempty"`
	Reason         string          `json:"reason,omitempty"`
	ChangeKind     string          `json:"change_kind"` // set | rollback | backfill
	RolledBackFrom *int            `json:"rolled_back_from,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}
