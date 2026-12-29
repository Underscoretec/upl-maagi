package services

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"maagi/internal/modules/tenant/application/interfaces"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// TenantService handles tenant business logic
type TenantService struct {
	tenantRepo       interfaces.TenantRepository
	onboardingRepo   interfaces.OnboardingRepository
	subscriptionRepo interfaces.SubscriptionRepository
	eventBus         domain.EventBus
	logger           domain.Logger
	tx               persistence.TxManager
	resetter         interfaces.TenantResetter
	outboxStore      *outbox.OutboxStore
}

// TenantDTO represents tenant data transfer object
type TenantDTO struct {
	ID              string                       `json:"id"`
	Name            string                       `json:"name"`
	Slug            string                       `json:"slug"`
	Domain          string                       `json:"domain"`
	AgencyType      string                       `json:"agency_type"`
	AdminUserID     *string                      `json:"admin_user_id,omitempty"`
	Status          string                       `json:"status"`
	// Country is the ISO 3166-1 alpha-2 code for this agency's primary
	// jurisdiction (the country-pack identity). Surfaced from the tenant's
	// own `country` column; distinct from company_info.address.country, which
	// is the postal address name.
	Country *string `json:"country,omitempty"`
	// Currency is the agency's ISO 4217 currency, resolved the same way the
	// rest of the platform does (settings, then localization, then XOF). Only
	// set on the single-tenant read (GET /tenants/current, GET /tenants/:id).
	Currency        string                       `json:"currency,omitempty"`
	Subscription    tenantDomain.Subscription    `json:"subscription"`
	OnboardingState tenantDomain.OnboardingState `json:"onboarding_state"`
	Settings        tenantDomain.TenantSettings  `json:"settings"`
	CompanyInfo     tenantDomain.CompanyInfo     `json:"company_info"`
	BillingInfo     tenantDomain.BillingInfo     `json:"billing_info"`
	PaymentMethods  []tenantDomain.PaymentMethod `json:"payment_methods"`
	Localization    tenantDomain.Localization    `json:"localization"`
	Branding        *tenantDomain.Branding       `json:"branding,omitempty"`
	Integrations    []tenantDomain.Integration   `json:"integrations"`
	CreatedAt       string                       `json:"created_at"`
	UpdatedAt       string                       `json:"updated_at"`
}

// CreateTenantRequest represents a request to create a new tenant
type CreateTenantRequest struct {
	Name             string                       `json:"name" validate:"required"`
	Domain           string                       `json:"domain" validate:"required"`
	AgencyType       string                       `json:"agency_type,omitempty"`
	CompanyInfo      tenantDomain.CompanyInfo     `json:"company_info" validate:"required"`
	BillingInfo      *tenantDomain.BillingInfo    `json:"billing_info,omitempty"`
	Settings         *tenantDomain.TenantSettings `json:"settings,omitempty"`
	SubscriptionPlan string                       `json:"subscription_plan,omitempty"`
	Localization     *tenantDomain.Localization   `json:"localization,omitempty"`
	PaymentMethod    *tenantDomain.PaymentMethod  `json:"payment_method,omitempty"`
	// Admin user fields for registration
	AdminEmail     string `json:"admin_email,omitempty"`
	AdminFirstName string `json:"admin_first_name,omitempty"`
	AdminLastName  string `json:"admin_last_name,omitempty"`
	AdminPassword  string `json:"admin_password,omitempty"`
	// Country is the agency's ISO 3166-1 alpha-2 country (e.g. "CI"): it selects
	// the country's settings (payment methods, documents, regulatory defaults).
	Country string `json:"country,omitempty"`
}

// ExpressTenantRequest represents a streamlined request for quick tenant creation
type ExpressTenantRequest struct {
	OrganizationName string `json:"organization_name" validate:"required,min=2,max=100"`
	AdminEmail       string `json:"admin_email" validate:"required,email"`
	AdminFirstName   string `json:"admin_first_name,omitempty"`
	AdminLastName    string `json:"admin_last_name,omitempty"`
	PlanType         string `json:"plan_type,omitempty" validate:"omitempty,oneof=starter professional enterprise"` // optional; defaults to starter
	Template         string `json:"template,omitempty" validate:"omitempty,oneof=real-estate property-owner management custom"`
	Domain           string `json:"domain,omitempty"`
	AgencyType       string `json:"agency_type,omitempty" validate:"omitempty,oneof=independent_agency franchise network brokerage"`
	Country          string `json:"country,omitempty"` // ISO 3166-1 alpha-2 (e.g. "CI"); selects the country's settings
	Timezone         string `json:"timezone,omitempty"`
	Currency         string `json:"currency,omitempty"`
	Language         string `json:"language,omitempty" validate:"omitempty,oneof=fr en"`
	CreatedBy        string `json:"created_by,omitempty"` // Who created this tenant (e.g., "system_admin", "wizard:{correlation_id}")
}

// ExpressTenantResponse represents the response from express tenant creation
type ExpressTenantResponse struct {
	TenantID         string                    `json:"tenant_id"`
	OrganizationName string                    `json:"organization_name"`
	Domain           string                    `json:"domain"`
	AdminEmail       string                    `json:"admin_email"`
	Status           string                    `json:"status"`
	LoginURL         string                    `json:"login_url"`
	SetupProgress    ExpressTenantProgress     `json:"setup_progress"`
	CreatedAt        string                    `json:"created_at"`
	Subscription     tenantDomain.Subscription `json:"subscription"`
	Features         []string                  `json:"features"`
}

// ExpressTenantProgress tracks the progress of express tenant creation
type ExpressTenantProgress struct {
	Step        string  `json:"step"`
	Progress    float64 `json:"progress"`
	Message     string  `json:"message"`
	EstimatedMs int     `json:"estimated_ms"`
}

// UpdateTenantRequest represents a request to update a tenant
type UpdateTenantRequest struct {
	Name        *string                      `json:"name,omitempty"`
	CompanyInfo *tenantDomain.CompanyInfo    `json:"company_info,omitempty"`
	BillingInfo *tenantDomain.BillingInfo    `json:"billing_info,omitempty"`
	Settings    *tenantDomain.TenantSettings `json:"settings,omitempty"`
	// Country can only be set on an agency that has none (immutable once set).
	Country *string `json:"country,omitempty"`
}

// TenantListResponse represents a paginated list of tenants
type TenantListResponse struct {
	Tenants []TenantDTO `json:"tenants"`
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	Limit   int         `json:"limit"`
}

// NewTenantService creates a new tenant service
func NewTenantService(
	tenantRepo interfaces.TenantRepository,
	onboardingRepo interfaces.OnboardingRepository,
	subscriptionRepo interfaces.SubscriptionRepository,
	eventBus domain.EventBus,
	logger domain.Logger,
	tx persistence.TxManager,
	resetter interfaces.TenantResetter,
	outboxStore *outbox.OutboxStore,
) *TenantService {
	return &TenantService{
		tenantRepo:       tenantRepo,
		onboardingRepo:   onboardingRepo,
		subscriptionRepo: subscriptionRepo,
		eventBus:         eventBus,
		logger:           logger,
		tx:               tx,
		resetter:         resetter,
		outboxStore:      outboxStore,
	}
}

// TenantResetResult contains the summary of a tenant data reset operation.
type TenantResetResult struct {
	TenantID    string           `json:"tenant_id"`
	TablesReset int              `json:"tables_reset"`
	RowsDeleted map[string]int64 `json:"rows_deleted"`
}

// tableRef identifies a single PostgreSQL table by schema and name.
type tableRef struct {
	schema string
	table  string
}

// resetKeepWhere lists, per "schema.table", the rows a reset keeps — the same
// condition clear_tenant_data.sh uses. The agency default commission rule
// (scope = 'tenant') is tenant configuration, like the numbering schemes.
var resetKeepWhere = map[string]string{
	"financial.commission_rules": "scope = 'tenant'",
}

// tablesForReset returns the ordered list of tables that ResetTenantData will
// delete from, in FK-dependency order (children before parents). Exposed as a
// package-level function so that parity tests can compare this list against the
// reference shell script without instantiating a full TenantService.
//
// The list mirrors scripts/clear_tenant_data.sh exactly. The script comment
// documents the intentionally preserved tables:
//
//	tenant.lease_numbering_schemes, tenant.organizations,
//	all of identity.* (users, roles, memberships) and auth.* (sessions, keys).
//	(tenant.tenant_settings was dropped in CFG.5c+3c — L2 config lives in config.tenant_settings.)
//
// Note on documents.template_versions and template_variables: both
// columns have FK REFERENCES documents.templates(id) ON DELETE CASCADE,
// so they are wiped automatically when templates is deleted. They are therefore
// NOT in this list (and not in the script either).
func tablesForReset() []tableRef {
	return []tableRef{
		// Generated to mirror scripts/clear_tenant_data.sh exactly (FK-dependency
		// order, children before parents). Parity is enforced by
		// TestResetTableListParityWithScript. Intentionally preserved (NOT here):
		// tenant.organizations, tenant.tenant_settings, identity.* , auth.* .
		{"financial", "ledger_entries"},
		{"financial", "renter_accounts"},
		{"financial", "owner_accounts"},
		{"financial", "agency_accounts"},
		{"financial", "commissions"},
		{"financial", "revenues"},
		{"financial", "budget_items"},
		{"financial", "budgets"},
		{"financial", "transactions"},
		{"financial", "recurring_invoice_schedules"},
		{"financial", "recurring_expense_schedules"},
		{"financial", "ledger_adjustments"},
		{"financial", "owner_advance_recoupments"},
		{"financial", "owner_advances"},
		{"financial", "review_items"},
		{"financial", "disbursement_bills"}, // references expenses
		{"financial", "expenses"},
		{"financial", "vendor_accounts"},
		{"financial", "vendors"},
		{"financial", "payment_allocations"},
		{"financial", "renter_credit_entries"},
		{"financial", "renter_statements"},
		{"financial", "receipts"},
		{"financial", "invoice_items"},
		{"financial", "payments"},
		{"financial", "invoices"},
		{"financial", "expense_categories"},
		{"financial", "historical_commission_rates"},
		{"financial", "owner_recovery_plan_instalments"},
		{"financial", "owner_recovery_plans"},
		{"financial", "payment_exception_assignments"},
		{"financial", "payment_batch_rows"},
		{"financial", "payment_batches"},
		{"financial", "payout_notices"},
		{"financial", "disbursement"},
		{"financial", "party_account_changes"},
		{"financial", "party_accounts"},
		{"financial", "invoice_html_templates"},
		// Keep the agency default (scope = 'tenant'): tenant configuration.
		{"financial", "commission_rules"},
		{"financial", "payment_links"},
		{"financial", "payment_promises"},
		{"financial", "renter_payment_preferences"},
		{"financial", "reconciliation_runs"},
		{"sales", "transactions"},
		{"sales", "viewings"},
		{"sales", "offers"},
		{"sales", "listings"},
		{"maintenance", "work_orders"},
		{"maintenance", "maintenance_requests"},
		{"maintenance", "preventive_schedules"},
		{"maintenance", "contractors"},
		{"rental", "lease_renewals"},
		{"rental", "lease_settlement_lines"},
		{"rental", "lease_settlements"},
		{"rental", "condition_report_items"},
		{"rental", "condition_report_signatures"},
		{"rental", "condition_reports"},
		{"rental", "meter_readings"},
		{"rental", "key_custody"},
		{"rental", "move_events"},
		{"rental", "lease_party_events"},
		{"rental", "lease_amendments"},
		{"rental", "lease_transfers"},
		{"rental", "lease_parties"},
		{"rental", "leases"},
		{"rental", "bulk_import_validation_reports"},
		{"rental", "bulk_import_records"},
		{"rental", "bulk_import_jobs"},
		{"rental", "renter_activation_notifications"},
		{"rental", "renter_activation_attempts"},
		{"rental", "renter_activations"},
		{"rental", "vetting_workflows"},
		{"rental", "renters"},
		{"rental", "prospect_lifecycle_events"},
		{"rental", "prospect_proformas"},
		{"rental", "prospects"},
		{"tax", "tax_documents"},
		{"tax", "tax_declarations"},
		{"tax", "tax_expense_links"},
		{"tax", "tax_receipt_lines"},
		{"tax", "tax_payment_allocations"},
		{"tax", "tax_payments"},
		{"tax", "tax_installments"},
		{"tax", "tax_notice_lines"},
		{"tax", "tax_notices"},
		{"tax", "annual_dossiers"},
		{"tax", "dgi_account_statement_payments"},
		{"tax", "dgi_account_statement_rows"},
		{"tax", "dgi_account_statement_withholdings"},
		{"tax", "dgi_account_statements"},
		{"tax", "fiscal_years"},
		{"tax", "funding_plan_set_asides"},
		{"tax", "funding_plan_versions"},
		{"tax", "funding_plans"},
		{"tax", "owner_tax_notices"},
		{"tax", "owner_tax_reports"},
		{"tax", "tax_payment_schedules"},
		{"tax", "tax_reminders"},
		{"tax", "property_assessments"},
		{"tax", "property_fiscal_profiles"},
		{"tax", "tax_account_management_periods"},
		{"tax", "tax_arrears_plan_dates"},
		{"tax", "tax_arrears_plans"},
		{"tax", "tax_authorizations"},
		{"tax", "tax_certificates"},
		{"tax", "tax_document_items"},
		{"tax", "tax_document_requests"},
		{"tax", "tax_receipts"},
		{"tax", "property_tax_accounts"},
		{"tax", "tax_exemptions"},
		{"tax", "tax_legal_proceedings"},
		{"tax", "tax_accounts"},
		{"tax", "tax_credits"},
		{"tax", "tax_owner_services"},
		{"tax", "tax_service_items"},
		{"tax", "tax_service_prices"},
		{"tax", "taxable_asset_properties"},
		{"tax", "taxable_assets"},
		{"tax", "withholding_proof_documents"},
		{"tax", "withholding_proof_requests"},
		{"tax", "withholding_proofs"},
		{"engagement", "engagements"},
		{"property", "property_viewings"},
		{"property", "property_documents"},
		{"property", "property_images"},
		{"property", "rental_applications"},
		{"property", "rental_listings"},
		{"property", "sales_offers"},
		{"property", "sales_listings"},
		{"property", "property_code_audit"},
		{"property", "units"},
		{"property", "properties"},
		{"owner", "encryption_audit"},
		{"owner", "renter_payment_status"},
		{"owner", "owner_documents"},
		{"owner", "owner_activities"},
		{"owner", "owner_communications"},
		{"owner", "owner_messages"},
		{"owner", "owner_payments"},
		{"owner", "owner_rental_incomes"},
		{"owner", "owner_adjustments"},
		{"owner", "owner_expenses"},
		{"owner", "owner_statements"},
		{"owner", "legal_documents"},
		{"owner", "agreement_amendments"},
		{"owner", "agreement_metrics"},
		{"owner", "agreement_notifications"},
		{"owner", "management_agreements"},
		{"owner", "agreement_templates"},
		{"owner", "owner_group_members"},
		{"owner", "owner_groups"},
		{"owner", "property_owners"},
		{"owner", "payment_schedules"},
		{"owner", "revenue_sharing_rules"},
		{"owner", "owners"},
		{"import", "import_skipped_rows"},
		{"import", "import_jobs"},
		{"documents", "documents"},
		{"documents", "document_sequences"},
		{"storage", "files"},
		{"documents", "brand_settings"},
		{"documents", "templates"},
		{"documents", "document_automation_settings"},
		{"messaging", "event_outbox"},
		{"messaging", "event_inbox"},
		{"messaging", "conversation_participants"},
		{"messaging", "messages"},
		{"messaging", "conversations"},
		{"messaging", "announcement_acknowledgments"},
		{"messaging", "announcements"},
		{"messaging", "message_templates"},
		{"messaging", "schedule_execution_history"},
		{"messaging", "tenant_schedules"},
		{"notifications", "notifications"},
		{"notifications", "notification_preferences"},
		{"ocr", "ocr_jobs"},
		{"ocr", "ocr_cache"},
		{"reporting", "report_executions"},
		{"reporting", "tenant_usage_analytics"},
		{"reporting", "agency_kpi_snapshots"},
		{"reporting", "period_close"},
		{"task", "tasks"},
		{"identity", "user_activities"},
		{"tenant", "lease_sequence_counters"},
		{"tenant", "numbering_sequence_counters"},
		{"tenant", "registrations"},
		// L3 entity config (C2/C3) — versions (child) before configs (parent).
		// Mirrors clear_tenant_data.sh; a reset must clear these or L3 overrides orphan.
		{"config", "entity_config_versions"},
		{"config", "entity_configs"},
	}
}

// publishTenantEvents publishes domain events from the tenant using outbox pattern
func (s *TenantService) publishTenantEvents(ctx context.Context, tenant *tenantDomain.Tenant) error {
	events := tenant.GetEvents()
	for _, event := range events {
		if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
			return fmt.Errorf("failed to save event %s to outbox: %w", event.GetEventType(), err)
		}
	}
	tenant.ClearEvents()
	return nil
}

// publishEnhancedTenantCreatedEvent publishes an enhanced tenant created event for async user provisioning using outbox pattern
func (s *TenantService) publishEnhancedTenantCreatedEvent(ctx context.Context, tenant *tenantDomain.Tenant, req *ExpressTenantRequest) error {
	// Use admin first and last name from request if provided, otherwise use fallback heuristic
	adminFirstName := req.AdminFirstName
	adminLastName := req.AdminLastName

	// Fallback: split organization name by space and use as first/last name
	if adminFirstName == "" || adminLastName == "" {
		orgNameParts := strings.Split(req.OrganizationName, " ")
		if len(orgNameParts) >= 2 {
			if adminFirstName == "" {
				adminFirstName = orgNameParts[0]
			}
			if adminLastName == "" {
				adminLastName = strings.Join(orgNameParts[1:], " ")
			}
		} else {
			if adminFirstName == "" {
				adminFirstName = req.OrganizationName
			}
			if adminLastName == "" {
				adminLastName = "Admin"
			}
		}
	}

	// Get domain value
	domainValue := ""
	if tenant.Domain != nil {
		domainValue = *tenant.Domain
	}

	// Determine who created this tenant (for wizard signups vs admin-created tenants)
	createdBy := req.CreatedBy
	if createdBy == "" {
		createdBy = "system_admin" // Default for admin-created tenants
	}

	// Create enhanced tenant created event with admin user data for async provisioning
	expressLanguage := req.Language
	if expressLanguage == "" {
		expressLanguage = "en"
	}
	enhancedEvent := tenantDomain.NewEnhancedTenantCreatedEvent(
		tenant.ID,
		tenant.Name,
		domainValue,
		req.AdminEmail,
		adminFirstName,
		adminLastName,
		req.PlanType,
		req.Template,
		createdBy, // "wizard:{correlation_id}" for wizard signups, "system_admin" for admin-created
		expressLanguage,
	)

	// Debug the enhanced event before publishing
	s.logger.Info("DEBUG: Enhanced tenant created event data",
		domain.Field{Key: "tenant_id", Value: tenant.ID.String()},
		domain.Field{Key: "admin_email", Value: enhancedEvent.AdminEmail},
		domain.Field{Key: "tenant_name", Value: enhancedEvent.TenantName},
		domain.Field{Key: "admin_first_name", Value: enhancedEvent.AdminFirstName},
		domain.Field{Key: "admin_last_name", Value: enhancedEvent.AdminLastName},
		domain.Field{Key: "payload", Value: enhancedEvent.GetPayload()})

	// Save enhanced event to outbox for async user provisioning
	if err := s.outboxStore.SaveEventCtx(ctx, enhancedEvent); err != nil {
		return fmt.Errorf("failed to save enhanced tenant created event to outbox: %w", err)
	}

	s.logger.Info("Enhanced tenant created event saved to outbox for async user provisioning",
		domain.Field{Key: "tenant_id", Value: tenant.ID.String()},
		domain.Field{Key: "admin_email", Value: req.AdminEmail},
		domain.Field{Key: "plan_type", Value: req.PlanType})

	return nil
}

// tenantToDTO converts a tenant domain model to DTO
func (s *TenantService) tenantToDTO(tenant *tenantDomain.Tenant) *TenantDTO {
	domainValue := ""
	if tenant.Domain != nil {
		domainValue = *tenant.Domain
	}

	dto := &TenantDTO{
		ID:              tenant.ID.String(),
		Name:            tenant.Name,
		Slug:            tenant.Slug,
		Domain:          domainValue,
		AgencyType:      string(tenant.AgencyType),
		Status:          string(tenant.Status),
		Country:         tenant.Country,
		Subscription:    tenant.Subscription,
		OnboardingState: tenant.OnboardingState,
		Settings:        tenant.Settings,
		CompanyInfo:     tenant.CompanyInfo,
		BillingInfo:     tenant.BillingInfo,
		PaymentMethods:  tenant.PaymentMethods,
		Localization:    tenant.Localization,
		Branding:        tenant.Branding,
		Integrations:    tenant.Integrations,
		CreatedAt:       tenant.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:       tenant.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	// Add admin user ID if set
	if tenant.AdminUserID != nil {
		adminUserIDStr := tenant.AdminUserID.String()
		dto.AdminUserID = &adminUserIDStr
	}

	return dto
}

// Template configuration for express tenant creation
type TenantTemplate struct {
	Name       string                       `json:"name"`
	AgencyType string                       `json:"agency_type"`
	Settings   *tenantDomain.TenantSettings `json:"settings"`
	Features   []string                     `json:"features"`
}

// generateDomainFromName generates a domain-safe string from organization name
func (s *TenantService) generateDomainFromName(name string) string {
	// Convert to lowercase and replace spaces/special chars with hyphens
	domain := strings.ToLower(name)
	domain = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(domain, "-")
	domain = strings.Trim(domain, "-")

	// Ensure minimum length
	if len(domain) < 3 {
		domain = domain + "-org"
	}

	// Ensure maximum length
	if len(domain) > 30 {
		domain = domain[:30]
		domain = strings.TrimSuffix(domain, "-")
	}

	return domain
}

// generateUniqueDomainFromName generates a unique domain-safe string from organization name
func (s *TenantService) generateUniqueDomainFromName(ctx context.Context, name string) (string, error) {
	baseDomain := s.generateDomainFromName(name)

	// First, try the base domain
	exists, err := s.tenantRepo.ExistsByDomain(ctx, baseDomain)
	if err != nil {
		return "", fmt.Errorf("failed to check domain existence: %w", err)
	}
	if !exists {
		return baseDomain, nil
	}

	// If base domain exists, try adding a counter
	for i := 2; i <= 100; i++ {
		candidateDomain := fmt.Sprintf("%s-%d", baseDomain, i)

		// Ensure the candidate doesn't exceed maximum length
		if len(candidateDomain) > 30 {
			// Truncate the base domain to make room for the suffix
			maxBaseLen := 30 - len(fmt.Sprintf("-%d", i))
			if maxBaseLen < 3 {
				// If we can't fit even a 3-character base, use timestamp
				timestamp := time.Now().Unix()
				candidateDomain = fmt.Sprintf("tenant-%d", timestamp)
			} else {
				truncatedBase := baseDomain[:maxBaseLen]
				truncatedBase = strings.TrimSuffix(truncatedBase, "-")
				candidateDomain = fmt.Sprintf("%s-%d", truncatedBase, i)
			}
		}

		exists, err := s.tenantRepo.ExistsByDomain(ctx, candidateDomain)
		if err != nil {
			return "", fmt.Errorf("failed to check domain existence for candidate %s: %w", candidateDomain, err)
		}
		if !exists {
			return candidateDomain, nil
		}
	}

	// If all numbered attempts fail, use timestamp as fallback
	timestamp := time.Now().Unix()
	fallbackDomain := fmt.Sprintf("tenant-%d", timestamp)

	exists, err = s.tenantRepo.ExistsByDomain(ctx, fallbackDomain)
	if err != nil {
		return "", fmt.Errorf("failed to check fallback domain existence: %w", err)
	}
	if exists {
		// Very unlikely, but add microseconds if timestamp conflicts
		timestamp = time.Now().UnixMicro()
		fallbackDomain = fmt.Sprintf("tenant-%d", timestamp)
	}

	return fallbackDomain, nil
}

// getTemplateConfig returns configuration for a specific template
func (s *TenantService) getTemplateConfig(templateName string) TenantTemplate {
	switch templateName {
	case "real-estate":
		return TenantTemplate{
			Name:       "Real Estate Agency",
			AgencyType: "independent_agency",
			Settings: &tenantDomain.TenantSettings{
				AllowSelfRegistration: true,
				DefaultUserRole:       "agent",
				SupportedLanguages:    []string{"fr", "en"},
				MaxUsers:              25,
				Features: map[string]bool{
					"property_management":  true,
					"listing_management":   true,
					"client_portal":        true,
					"transaction_tracking": true,
					"commission_tracking":  true,
					"marketing_tools":      true,
					"basic_reporting":      true,
				},
			},
			Features: []string{
				"Property listings management",
				"Client relationship tools",
				"Transaction tracking",
				"Marketing automation",
				"Commission management",
			},
		}
	case "property-owner":
		return TenantTemplate{
			Name:       "Property Owner",
			AgencyType: "independent_agency",
			Settings: &tenantDomain.TenantSettings{
				AllowSelfRegistration: false,
				DefaultUserRole:       "owner",
				SupportedLanguages:    []string{"fr", "en"},
				MaxUsers:              5,
				Features: map[string]bool{
					"property_management":  true,
					"rental_management":    true,
					"maintenance_tracking": true,
					"financial_reporting":  true,
					"tenant_portal":        true,
					"basic_reporting":      true,
				},
			},
			Features: []string{
				"Portfolio management",
				"Rental income tracking",
				"Maintenance scheduling",
				"Tenant communications",
				"Financial reporting",
			},
		}
	case "management":
		return TenantTemplate{
			Name:       "Property Management Company",
			AgencyType: "brokerage",
			Settings: &tenantDomain.TenantSettings{
				AllowSelfRegistration: true,
				DefaultUserRole:       "manager",
				SupportedLanguages:    []string{"fr", "en"},
				MaxUsers:              50,
				Features: map[string]bool{
					"property_management":  true,
					"rental_management":    true,
					"maintenance_tracking": true,
					"financial_reporting":  true,
					"client_portal":        true,
					"vendor_management":    true,
					"bulk_operations":      true,
					"advanced_reporting":   true,
					"api_access":           true,
				},
			},
			Features: []string{
				"Multi-client management",
				"Bulk operations",
				"Advanced reporting",
				"Vendor management",
				"Compliance tracking",
			},
		}
	default: // "custom" or empty
		return TenantTemplate{
			Name:       "Custom Setup",
			AgencyType: "independent_agency",
			Settings: &tenantDomain.TenantSettings{
				AllowSelfRegistration: false,
				DefaultUserRole:       "user",
				SupportedLanguages:    []string{"fr", "en"},
				MaxUsers:              10,
				Features: map[string]bool{
					"property_management": true,
					"basic_reporting":     true,
				},
			},
			Features: []string{
				"Basic property management",
				"User management",
				"Essential reporting",
			},
		}
	}
}

// buildLocalizationConfig creates the localization of a new agency: the
// request's values, else the country's, else the platform fallbacks (no time
// zone fallback).
func (s *TenantService) buildLocalizationConfig(country, language, timezone, currency string) tenantDomain.Localization {
	if l, ok := domain.LocalizationForCountry(country); ok {
		language = firstNonEmpty(language, l.Language)
		timezone = firstNonEmpty(timezone, l.Timezone)
		currency = firstNonEmpty(currency, l.Currency)
	}
	language = firstNonEmpty(language, tenantDomain.FallbackLanguage)
	currency = firstNonEmpty(currency, tenantDomain.FallbackCurrency)

	localization := tenantDomain.Localization{
		PrimaryLanguage: language,
		Timezone:        timezone,
		Currency:        currency,
		NumberFormat: tenantDomain.NumberFormat{
			DecimalSeparator:   ",",
			ThousandsSeparator: " ",
			CurrencyPosition:   "suffix",
		},
		AddressFormat: tenantDomain.AddressFormat{
			StreetFirst:      true,
			PostalCodeFormat: "\\d{5}",
			RequiredFields:   []string{"street", "city", "region"},
		},
	}

	// Adjust number format for English language. Civil date format is
	// no longer stored here — it derives from the tenant's country via
	// shared/domain.FormatDateForCountry. Number formatting is a
	// separate follow-up to move onto the same country-derived model.
	if language == "en" {
		localization.NumberFormat.DecimalSeparator = "."
		localization.NumberFormat.ThousandsSeparator = ","
		localization.NumberFormat.CurrencyPosition = "prefix"
	}

	return localization
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
