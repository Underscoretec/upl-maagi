package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/tenant/application/interfaces"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/numbering"
)

// CreateTenant creates a new tenant
func (s *TenantService) CreateTenant(ctx context.Context, req CreateTenantRequest) (*TenantDTO, error) {
	s.logger.Info("Creating new tenant", domain.Field{Key: "name", Value: req.Name})

	// Check if domain already exists
	exists, err := s.tenantRepo.ExistsByDomain(ctx, req.Domain)
	if err != nil {
		s.logger.Error("Failed to check domain existence", domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to validate domain: %w", err)
	}
	if exists {
		return nil, domain.NewValidationError("domain", "domain already exists")
	}

	// Determine agency type and subscription plan
	agencyType := tenantDomain.AgencyTypeIndependent
	if req.AgencyType != "" {
		agencyType = tenantDomain.AgencyType(req.AgencyType)
	}

	subscriptionPlan := tenantDomain.SubscriptionPlanStarter
	if req.SubscriptionPlan != "" {
		subscriptionPlan = tenantDomain.SubscriptionPlan(req.SubscriptionPlan)
	}

	// Create tenant with options
	tenant, err := tenantDomain.NewTenantWithOptions(req.Name, req.Domain, agencyType, req.CompanyInfo, subscriptionPlan)
	if err != nil {
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}

	// Apply localization if provided
	if req.Localization != nil {
		tenant.UpdateLocalization(*req.Localization)
	}

	// Apply optional settings
	if req.Country != "" {
		if err := tenant.SetCountry(req.Country); err != nil {
			return nil, err
		}
	}
	tenant.ApplyLocalizationFallbacks()
	if req.Settings != nil {
		if err := tenant.UpdateSettings(*req.Settings); err != nil {
			return nil, fmt.Errorf("failed to apply settings: %w", err)
		}
	}

	// Apply billing info if provided
	if req.BillingInfo != nil {
		tenant.BillingInfo = *req.BillingInfo
	}

	// Add payment method if provided
	if req.PaymentMethod != nil {
		tenant.AddPaymentMethod(*req.PaymentMethod)
	}

	// TODO: Create admin user if provided
	// This would involve calling the auth service to create the user
	// and then linking it to the tenant
	if req.AdminEmail != "" && req.AdminPassword != "" {
		// adminUserID := createAdminUser(...)
		// tenant.SetAdminUser(adminUserID)
		s.logger.Info("Admin user creation pending integration with auth service",
			domain.Field{Key: "admin_email", Value: req.AdminEmail})
	}

	// Start transaction for atomic tenant creation and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	err = s.tx.WithinTenantTx(ctx, tenant.ID.String(), func(txCtx context.Context) error {
		// Save tenant within transaction (repository uses GetDB to pick up tx from context)
		if err := s.tenantRepo.Create(txCtx, tenant); err != nil {
			s.logger.Error("Failed to save tenant", domain.Field{Key: "error", Value: err.Error()})
			return fmt.Errorf("failed to save tenant: %w", err)
		}

		// If admin email is provided, publish enhanced event for user provisioning
		if req.AdminEmail != "" {
			// Use admin name from request, or derive from tenant name
			adminFirstName := req.AdminFirstName
			adminLastName := req.AdminLastName
			if adminFirstName == "" {
				// Fallback: use tenant name parts
				nameParts := strings.Split(req.Name, " ")
				if len(nameParts) >= 2 {
					adminFirstName = nameParts[0]
					adminLastName = strings.Join(nameParts[1:], " ")
				} else {
					adminFirstName = req.Name
					adminLastName = "Admin"
				}
			}
			if adminLastName == "" {
				adminLastName = "Admin"
			}

			// Determine plan type
			planType := "starter"
			if req.SubscriptionPlan != "" {
				planType = req.SubscriptionPlan
			}

			// Create enhanced tenant created event for async user provisioning
			preferredLanguage := "en"
			if req.Localization != nil && req.Localization.PrimaryLanguage != "" {
				preferredLanguage = req.Localization.PrimaryLanguage
			}
			enhancedEvent := tenantDomain.NewEnhancedTenantCreatedEvent(
				tenant.ID,
				tenant.Name,
				req.Domain,
				req.AdminEmail,
				adminFirstName,
				adminLastName,
				planType,
				"real-estate", // Default template
				"system_admin",
				preferredLanguage,
			)

			if err := s.outboxStore.SaveEventCtx(txCtx, enhancedEvent); err != nil {
				s.logger.Error("Failed to save enhanced tenant created event to outbox", domain.Field{Key: "error", Value: err.Error()})
				return fmt.Errorf("failed to save enhanced event: %w", err)
			}

			s.logger.Info("Enhanced tenant created event saved for user provisioning",
				domain.Field{Key: "tenant_id", Value: tenant.ID.String()},
				domain.Field{Key: "admin_email", Value: req.AdminEmail},
				domain.Field{Key: "admin_first_name", Value: adminFirstName},
				domain.Field{Key: "admin_last_name", Value: adminLastName})
		} else {
			// Publish basic domain events (no user provisioning needed)
			if err := s.publishTenantEvents(txCtx, tenant); err != nil {
				s.logger.Error("Failed to save tenant events to outbox", domain.Field{Key: "error", Value: err.Error()})
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Tenant created successfully",
		domain.Field{Key: "tenant_id", Value: tenant.ID.String()},
		domain.Field{Key: "name", Value: tenant.Name},
		domain.Field{Key: "agency_type", Value: string(tenant.AgencyType)},
		domain.Field{Key: "subscription_plan", Value: tenant.Subscription.PlanID})

	return s.tenantToDTO(tenant), nil
}

// CreateTenantExpress creates a new tenant using streamlined express flow
func (s *TenantService) CreateTenantExpress(ctx context.Context, req ExpressTenantRequest) (*ExpressTenantResponse, error) {
	start := time.Now()
	s.logger.Info("Starting express tenant creation",
		domain.Field{Key: "organization_name", Value: req.OrganizationName},
		domain.Field{Key: "admin_email", Value: req.AdminEmail},
		domain.Field{Key: "plan_type", Value: req.PlanType})

	// Generate domain if not provided with uniqueness guarantee
	tenantDomainName := req.Domain
	if tenantDomainName == "" {
		var err error
		tenantDomainName, err = s.generateUniqueDomainFromName(ctx, req.OrganizationName)
		if err != nil {
			return nil, fmt.Errorf("failed to generate unique domain: %w", err)
		}
	} else {
		// Validate domain uniqueness for provided domains
		exists, err := s.tenantRepo.ExistsByDomain(ctx, tenantDomainName)
		if err != nil {
			return nil, fmt.Errorf("failed to validate domain: %w", err)
		}
		if exists {
			return nil, domain.NewValidationError("domain", "domain already exists")
		}
	}

	// Apply template configuration
	template := s.getTemplateConfig(req.Template)

	// Create basic company info from organization name
	adminEmail, err := domain.NewEmail(req.AdminEmail)
	if err != nil {
		return nil, fmt.Errorf("invalid admin email: %w", err)
	}

	companyInfo := tenantDomain.CompanyInfo{
		LegalName: req.OrganizationName,
		Address:   domain.Address{}, // Default empty address
		Email:     adminEmail,
	}

	// Determine subscription plan (optional — defaults to starter when omitted).
	if req.PlanType == "" {
		req.PlanType = string(tenantDomain.SubscriptionPlanStarter)
	}
	subscriptionPlan := tenantDomain.SubscriptionPlan(req.PlanType)

	// Set agency type based on template or provided value
	agencyType := tenantDomain.AgencyTypeIndependent
	if req.AgencyType != "" {
		agencyType = tenantDomain.AgencyType(req.AgencyType)
	} else if template.AgencyType != "" {
		agencyType = tenantDomain.AgencyType(template.AgencyType)
	}

	// Create tenant with template configuration
	tenant, err := tenantDomain.NewTenantWithOptions(req.OrganizationName, tenantDomainName, agencyType, companyInfo, subscriptionPlan)
	if err != nil {
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}
	if req.Country != "" {
		if err := tenant.SetCountry(req.Country); err != nil {
			return nil, err
		}
	}

	// Apply template settings
	if template.Settings != nil {
		if err := tenant.UpdateSettings(*template.Settings); err != nil {
			s.logger.Error("Failed to apply template settings", domain.Field{Key: "error", Value: err.Error()})
		}
	}

	// Apply localization settings
	localization := s.buildLocalizationConfig(req.Country, req.Language, req.Timezone, req.Currency)
	tenant.UpdateLocalization(localization)

	// Start transaction for atomic tenant creation and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	err = s.tx.WithinTenantTx(ctx, tenant.ID.String(), func(txCtx context.Context) error {
		// Save tenant within transaction (repository uses GetDB to pick up tx from context)
		if err := s.tenantRepo.Create(txCtx, tenant); err != nil {
			s.logger.Error("Failed to save express tenant", domain.Field{Key: "error", Value: err.Error()})
			return fmt.Errorf("failed to save tenant: %w", err)
		}

		// Clear any auto-generated domain events from tenant entity creation
		// We'll use the enhanced event instead which has admin user details
		tenant.ClearEvents()

		// Publish enhanced tenant created event for async user provisioning
		s.logger.Info("🔄 DEBUG: About to call publishEnhancedTenantCreatedEvent",
			domain.Field{Key: "tenant_id", Value: tenant.ID.String()},
			domain.Field{Key: "admin_email", Value: req.AdminEmail})
		if err := s.publishEnhancedTenantCreatedEvent(txCtx, tenant, &req); err != nil {
			s.logger.Error("Failed to save enhanced tenant created event to outbox", domain.Field{Key: "error", Value: err.Error()})
			return err
		}

		// Note: We don't publish regular tenant events for express creation
		// The enhanced event contains all necessary data for async user provisioning

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	duration := time.Since(start)
	s.logger.Info("Express tenant created successfully",
		domain.Field{Key: "tenant_id", Value: tenant.ID.String()},
		domain.Field{Key: "organization_name", Value: tenant.Name},
		domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
		domain.Field{Key: "template", Value: req.Template})

	// Build response
	domainValue := ""
	if tenant.Domain != nil {
		domainValue = *tenant.Domain
	}

	loginDomain := "app"
	if tenant.Domain != nil {
		loginDomain = *tenant.Domain
	}

	response := &ExpressTenantResponse{
		TenantID:         tenant.ID.String(),
		OrganizationName: tenant.Name,
		Domain:           domainValue,
		AdminEmail:       req.AdminEmail,
		Status:           string(tenant.Status),
		LoginURL:         fmt.Sprintf("https://%s.maagi.com", loginDomain),
		SetupProgress: ExpressTenantProgress{
			Step:        "complete",
			Progress:    100.0,
			Message:     "Tenant created successfully",
			EstimatedMs: int(duration.Milliseconds()),
		},
		CreatedAt:    tenant.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		Subscription: tenant.Subscription,
		Features:     template.Features,
	}

	return response, nil
}

// UpdateTenant updates an existing tenant
func (s *TenantService) UpdateTenant(ctx context.Context, id domain.ID, req UpdateTenantRequest) (*TenantDTO, error) {
	s.logger.Info("Updating tenant", domain.Field{Key: "tenant_id", Value: id.String()})

	tenant, err := s.tenantRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return nil, domain.NewNotFoundError("tenant", "tenant not found")
	}

	// Update fields
	if req.Name != nil {
		tenant.Name = *req.Name
	}
	if req.CompanyInfo != nil {
		// short_code has its own endpoint (PUT /tenants/current/agency-code); a
		// full company_info replacement that omits it must not erase it.
		// Same for the legal details (PUT /tenants/current/legal-details).
		keepShortCode := tenant.CompanyInfo.ShortCode
		keepLegal := tenant.CompanyInfo.Legal
		tenant.CompanyInfo = *req.CompanyInfo
		if tenant.CompanyInfo.ShortCode == "" {
			tenant.CompanyInfo.ShortCode = keepShortCode
		}
		tenant.CompanyInfo.Legal = keepLegal
	}
	if req.BillingInfo != nil {
		tenant.BillingInfo = *req.BillingInfo
	}
	if req.Country != nil {
		if err := tenant.SetCountry(*req.Country); err != nil {
			return nil, err
		}
	}
	if req.Settings != nil {
		if err := tenant.UpdateSettings(*req.Settings); err != nil {
			return nil, fmt.Errorf("failed to update settings: %w", err)
		}
	}

	// Start transaction for atomic tenant update and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	err = s.tx.WithinTenantTx(ctx, tenant.ID.String(), func(txCtx context.Context) error {
		// Save updates within transaction (repository uses GetDB to pick up tx from context)
		if err := s.tenantRepo.Update(txCtx, tenant); err != nil {
			s.logger.Error("Failed to update tenant", domain.Field{Key: "error", Value: err.Error()})
			return fmt.Errorf("failed to update tenant: %w", err)
		}

		// Publish events to outbox (within same transaction)
		if err := s.publishTenantEvents(txCtx, tenant); err != nil {
			s.logger.Error("Failed to save tenant events to outbox", domain.Field{Key: "error", Value: err.Error()})
			return err
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Tenant updated successfully", domain.Field{Key: "tenant_id", Value: tenant.ID.String()})

	return s.tenantToDTO(tenant), nil
}

// SuspendTenant suspends a tenant
func (s *TenantService) SuspendTenant(ctx context.Context, id domain.ID, reason string) error {
	s.logger.Info("Suspending tenant",
		domain.Field{Key: "tenant_id", Value: id.String()},
		domain.Field{Key: "reason", Value: reason})

	tenant, err := s.tenantRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return domain.NewNotFoundError("tenant", "tenant not found")
	}

	if err := tenant.Suspend(reason); err != nil {
		return fmt.Errorf("failed to suspend tenant: %w", err)
	}

	// Start transaction for atomic tenant suspension and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	err = s.tx.WithinTenantTx(ctx, tenant.ID.String(), func(txCtx context.Context) error {
		// Save suspension within transaction (repository uses GetDB to pick up tx from context)
		if err := s.tenantRepo.Update(txCtx, tenant); err != nil {
			s.logger.Error("Failed to update suspended tenant", domain.Field{Key: "error", Value: err.Error()})
			return fmt.Errorf("failed to save tenant suspension: %w", err)
		}

		// Publish events to outbox (within same transaction)
		if err := s.publishTenantEvents(txCtx, tenant); err != nil {
			s.logger.Error("Failed to save tenant suspension events to outbox", domain.Field{Key: "error", Value: err.Error()})
			return err
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Tenant suspended successfully", domain.Field{Key: "tenant_id", Value: tenant.ID.String()})
	return nil
}

// ActivateIfOnboarding activates a new agency once its owner has access (owner
// account activated, or auto-approved at signup). Only an agency still in
// onboarding is activated; one that is already active, suspended or inactive is
// left as it is (a suspension must never be lifted by an owner activation).
// Returns whether it was activated. Goes through ActivateTenant, so
// tenant.activated is saved to the outbox and the status cache is cleared.
func (s *TenantService) ActivateIfOnboarding(ctx context.Context, id domain.ID) (bool, error) {
	tenant, err := s.tenantRepo.FindByID(ctx, id)
	if err != nil {
		return false, fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return false, domain.NewNotFoundError("tenant", "tenant not found")
	}
	if tenant.Status != tenantDomain.TenantStatusOnboarding {
		return false, nil
	}
	if err := s.ActivateTenant(ctx, id); err != nil {
		return false, err
	}
	return true, nil
}

// ActivateTenant activates a tenant
func (s *TenantService) ActivateTenant(ctx context.Context, id domain.ID) error {
	s.logger.Info("Activating tenant", domain.Field{Key: "tenant_id", Value: id.String()})

	tenant, err := s.tenantRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return domain.NewNotFoundError("tenant", "tenant not found")
	}

	if err := tenant.Activate(); err != nil {
		return fmt.Errorf("failed to activate tenant: %w", err)
	}

	// Start transaction for atomic tenant activation and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	err = s.tx.WithinTenantTx(ctx, tenant.ID.String(), func(txCtx context.Context) error {
		// Save activation within transaction (repository uses GetDB to pick up tx from context)
		if err := s.tenantRepo.Update(txCtx, tenant); err != nil {
			s.logger.Error("Failed to update activated tenant", domain.Field{Key: "error", Value: err.Error()})
			return fmt.Errorf("failed to save tenant activation: %w", err)
		}

		// Publish events to outbox (within same transaction)
		if err := s.publishTenantEvents(txCtx, tenant); err != nil {
			s.logger.Error("Failed to save tenant activation events to outbox", domain.Field{Key: "error", Value: err.Error()})
			return err
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Tenant activated successfully", domain.Field{Key: "tenant_id", Value: tenant.ID.String()})
	return nil
}

// DeleteTenant soft-deletes a tenant by setting its status to inactive.
func (s *TenantService) DeleteTenant(ctx context.Context, id domain.ID, reason string) error {
	s.logger.Info("Deactivating tenant (soft delete)",
		domain.Field{Key: "tenant_id", Value: id.String()},
		domain.Field{Key: "reason", Value: reason})

	tenant, err := s.tenantRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return domain.NewNotFoundError("tenant", "tenant not found")
	}

	if tenant.Status == tenantDomain.TenantStatusInactive {
		return domain.NewBusinessLogicError("already_inactive", "tenant is already inactive")
	}

	// Set status to inactive (soft delete)
	tenant.Deactivate(reason)

	// Start transaction for atomic update and event publishing
	err = s.tx.WithinTenantTx(ctx, tenant.ID.String(), func(txCtx context.Context) error {
		// Publish events to outbox
		if err := s.publishTenantEvents(txCtx, tenant); err != nil {
			s.logger.Error("Failed to save tenant deactivation events to outbox", domain.Field{Key: "error", Value: err.Error()})
			return err
		}

		// Delete users belonging to this tenant so their emails can be reused
		if deleted, delErr := s.resetter.DeleteTenantUsers(txCtx, id.String()); delErr != nil {
			s.logger.Error("Failed to delete tenant users", domain.Field{Key: "error", Value: delErr.Error()})
			return fmt.Errorf("failed to delete tenant users: %w", delErr)
		} else if deleted > 0 {
			s.logger.Info("Deleted tenant users",
				domain.Field{Key: "tenant_id", Value: id.String()},
				domain.Field{Key: "count", Value: deleted})
		}

		// Update tenant (soft delete — status set to inactive)
		if err := s.tenantRepo.Update(txCtx, tenant); err != nil {
			s.logger.Error("Failed to deactivate tenant", domain.Field{Key: "error", Value: err.Error()})
			return fmt.Errorf("failed to deactivate tenant: %w", err)
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Tenant deactivated successfully",
		domain.Field{Key: "tenant_id", Value: tenant.ID.String()},
		domain.Field{Key: "reason", Value: reason})
	return nil
}

// ResetTenantData deletes all data belonging to the given tenant across every
// module while preserving the tenant record itself, user accounts, roles, and
// auth sessions. The operation runs inside a single raw database transaction so
// it either succeeds fully or rolls back.
//
// Bug-fix notes vs. the previous implementation:
//
//  1. RLS isolation: uses a raw sql.Tx with explicit SET ROLE + set_config so
//     RLS policies see the correct tenant for every DELETE in the loop. The old
//     GORM SavepointConnPool approach let the ConnPool override silently fall
//     back to the parent connection on subsequent Exec calls, causing every
//     DELETE to affect 0 rows under app_user (non-superuser) in production.
//
//  2. Table list: aligned with scripts/clear_tenant_data.sh (118 tables). The
//     old list included 21 tables the script intentionally preserves (auth.*,
//     identity.*, health.*, audit.audit_events,
//     etc.) and was missing 21 tables the script deletes (messaging.event_outbox,
//     messaging.event_inbox, financial.bank_accounts, ocr.*, etc.).
//
//  3. Zero-rows guard: if the transaction commits but no rows were deleted AND
//     the tenant provably has data in a sentinel table, a fatal error is
//     returned so callers are not misled by a silent no-op.
func (s *TenantService) ResetTenantData(ctx context.Context, id domain.ID, reason string) (*TenantResetResult, error) {
	s.logger.Info("Starting tenant data reset",
		domain.Field{Key: "tenant_id", Value: id.String()},
		domain.Field{Key: "reason", Value: reason})

	// Verify tenant exists.
	tenant, err := s.tenantRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return nil, domain.NewNotFoundError("tenant", "tenant not found")
	}

	// Refuse to reset the system tenant.
	systemTenantID := "00000000-0000-0000-0000-000000000001"
	if id.String() == systemTenantID {
		return nil, domain.NewBusinessLogicError("system_tenant", "cannot reset the system tenant")
	}

	result := &TenantResetResult{
		TenantID:    id.String(),
		RowsDeleted: make(map[string]int64),
	}

	// Build the driver-agnostic table list for the infrastructure resetter, which
	// owns the RLS context (SET LOCAL ROLE + tenant GUC), the per-table SAVEPOINT
	// isolation, and the zero-rows sentinel guard.
	tables := tablesForReset()
	resetTables := make([]interfaces.ResetTable, len(tables))
	for i, t := range tables {
		resetTables[i] = interfaces.ResetTable{Schema: t.schema, Table: t.table, KeepWhere: resetKeepWhere[t.schema+"."+t.table]}
	}

	rowsDeleted, err := s.resetter.ResetTenantData(ctx, id.String(), resetTables)
	if err != nil {
		return nil, err
	}

	result.RowsDeleted = rowsDeleted
	result.TablesReset = len(rowsDeleted)
	for key, rows := range rowsDeleted {
		s.logger.Info("Deleted rows from table",
			domain.Field{Key: "table", Value: key},
			domain.Field{Key: "rows", Value: rows})
	}

	s.logger.Info("Tenant data reset completed",
		domain.Field{Key: "tenant_id", Value: id.String()},
		domain.Field{Key: "tables_reset", Value: result.TablesReset},
		domain.Field{Key: "reason", Value: reason})

	return result, nil
}

// ErrInvalidAgencyShortCode is returned when a short code is malformed (the
// handler maps it to the AGENCY_SHORT_CODE_INVALID error code).
var ErrInvalidAgencyShortCode = errors.New("invalid agency short code")

// SetAgencyShortCode sets (or, with an empty code, clears) the agency's short
// code used by the {TENANT_CODE} numbering token. The code is normalized to
// upper case and must be 2-10 characters of A-Z, 0-9 and "-".
// SetLegalDetails stores the agency's legal details, already validated
// against its country's business_registration form (LegalDetailsService).
func (s *TenantService) SetLegalDetails(ctx context.Context, id domain.ID, legal map[string]any) (*TenantDTO, error) {
	tenant, err := s.tenantRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return nil, domain.NewNotFoundError("tenant", "tenant not found")
	}
	tenant.CompanyInfo.Legal = legal
	if err := s.tx.WithinTenantTx(ctx, tenant.ID.String(), func(txCtx context.Context) error {
		return s.tenantRepo.Update(txCtx, tenant)
	}); err != nil {
		return nil, fmt.Errorf("failed to update legal details: %w", err)
	}
	return s.tenantToDTO(tenant), nil
}

func (s *TenantService) SetAgencyShortCode(ctx context.Context, id domain.ID, code string) (*TenantDTO, error) {
	code = numbering.NormalizeAgencyShortCode(code)
	if code != "" && !numbering.ValidateAgencyShortCode(code) {
		return nil, ErrInvalidAgencyShortCode
	}
	tenant, err := s.tenantRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return nil, domain.NewNotFoundError("tenant", "tenant not found")
	}
	tenant.CompanyInfo.ShortCode = code
	if err := s.tx.WithinTenantTx(ctx, tenant.ID.String(), func(txCtx context.Context) error {
		return s.tenantRepo.Update(txCtx, tenant)
	}); err != nil {
		return nil, fmt.Errorf("failed to update agency short code: %w", err)
	}
	return s.tenantToDTO(tenant), nil
}
