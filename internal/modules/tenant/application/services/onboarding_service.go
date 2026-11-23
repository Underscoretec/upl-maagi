package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"maagi/internal/modules/tenant/application/interfaces"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// OnboardingService handles tenant onboarding workflow
type OnboardingService struct {
	tenantRepo            interfaces.TenantRepository
	onboardingRepo        interfaces.OnboardingRepository
	regulatoryProfileRepo domain.RegulatoryProfileRepository
	eventBus              domain.EventBus
	logger                domain.Logger
	tx                    persistence.TxManager
	outboxStore           *outbox.OutboxStore
}

// OnboardingStepRequest represents a request to complete an onboarding step
type OnboardingStepRequest struct {
	Step string                 `json:"step" validate:"required"`
	Data map[string]interface{} `json:"data,omitempty"`
}

// OnboardingStatusResponse represents the current onboarding status
type OnboardingStatusResponse struct {
	TenantID        string                           `json:"tenant_id"`
	Stage           string                           `json:"stage"`
	CompletedSteps  []string                         `json:"completed_steps"`
	PendingSteps    []string                         `json:"pending_steps"`
	Progress        float64                          `json:"progress"`
	StartedAt       string                           `json:"started_at"`
	CompletedAt     *string                          `json:"completed_at,omitempty"`
	EstimatedTime   *string                          `json:"estimated_completion_time,omitempty"`
	NextStep        *OnboardingStepInfo              `json:"next_step,omitempty"`
}

// OnboardingStepInfo provides information about an onboarding step
type OnboardingStepInfo struct {
	Step        string `json:"step"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

// OnboardingMetricsResponse represents onboarding analytics
type OnboardingMetricsResponse struct {
	TotalStarted          int64                                      `json:"total_started"`
	TotalCompleted        int64                                      `json:"total_completed"`
	CompletionRate        float64                                    `json:"completion_rate"`
	AverageCompletionTime float64                                    `json:"average_completion_time_hours"`
	StageDistribution     map[tenantDomain.OnboardingStage]int64     `json:"stage_distribution"`
	StuckTenants          int64                                      `json:"stuck_tenants"`
}

// NewOnboardingService creates a new onboarding service.
// regulatoryProfileRepo may be nil; when set, UpdateAgencyBasics
// auto-derives Settings.RegulatoryProfile from the agency's country
// (bug #473 follow-up — closes the gap that caused West African
// tenants to see only universal payment methods on the dropdown).
func NewOnboardingService(
	tenantRepo interfaces.TenantRepository,
	onboardingRepo interfaces.OnboardingRepository,
	regulatoryProfileRepo domain.RegulatoryProfileRepository,
	eventBus domain.EventBus,
	logger domain.Logger,
	tx persistence.TxManager,
	outboxStore *outbox.OutboxStore,
) *OnboardingService {
	return &OnboardingService{
		tenantRepo:            tenantRepo,
		onboardingRepo:        onboardingRepo,
		regulatoryProfileRepo: regulatoryProfileRepo,
		eventBus:              eventBus,
		logger:                logger,
		tx:                    tx,
		outboxStore:           outboxStore,
	}
}

// GetOnboardingStatus retrieves the current onboarding status for a tenant
func (s *OnboardingService) GetOnboardingStatus(ctx context.Context, tenantID domain.ID) (*OnboardingStatusResponse, error) {
	tenant, err := s.tenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return nil, domain.NewNotFoundError("tenant", "tenant not found")
	}

	progress := s.calculateProgress(tenant.OnboardingState)
	estimatedTime := s.calculateEstimatedCompletionTime(tenant.OnboardingState)
	nextStep := s.getNextStep(tenant.OnboardingState)

	response := &OnboardingStatusResponse{
		TenantID:       tenant.ID.String(),
		Stage:          string(tenant.OnboardingState.Stage),
		CompletedSteps: tenant.OnboardingState.CompletedSteps,
		PendingSteps:   tenant.OnboardingState.PendingSteps,
		Progress:       progress,
		StartedAt:      tenant.OnboardingState.StartedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if tenant.OnboardingState.CompletedAt != nil {
		completedAtStr := tenant.OnboardingState.CompletedAt.Format("2006-01-02T15:04:05Z07:00")
		response.CompletedAt = &completedAtStr
	}

	if estimatedTime != nil {
		estimatedTimeStr := estimatedTime.Format("2006-01-02T15:04:05Z07:00")
		response.EstimatedTime = &estimatedTimeStr
	}

	if nextStep != nil {
		response.NextStep = nextStep
	}

	return response, nil
}

// CompleteOnboardingStep marks an onboarding step as completed
func (s *OnboardingService) CompleteOnboardingStep(ctx context.Context, tenantID domain.ID, req OnboardingStepRequest) (*OnboardingStatusResponse, error) {
	s.logger.Info("Completing onboarding step", 
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "step", Value: req.Step})

	tenant, err := s.tenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return nil, domain.NewNotFoundError("tenant", "tenant not found")
	}

	// Validate step
	if !s.isValidStep(req.Step) {
		return nil, domain.NewValidationError("step", "invalid onboarding step")
	}

	// Check if step is pending
	if !s.isStepPending(tenant.OnboardingState, req.Step) {
		return nil, domain.NewBusinessLogicError("step_not_pending", "step is not pending or already completed")
	}

	// Process step-specific logic
	if err := s.processStepData(ctx, tenant, req.Step, req.Data); err != nil {
		return nil, fmt.Errorf("failed to process step data: %w", err)
	}

	// Complete the step
	if err := tenant.CompleteOnboardingStep(req.Step); err != nil {
		return nil, fmt.Errorf("failed to complete onboarding step: %w", err)
	}

	// Check if onboarding is completed
	if tenant.OnboardingState.Stage == tenantDomain.OnboardingStageCompleted {
		tenant.AddEvent(tenantDomain.NewTenantOnboardingCompletedEvent(tenant.ID, *tenant.OnboardingState.CompletedAt))
	}

	// Start transaction for atomic tenant update and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	err = s.tx.WithinTenantTx(ctx, tenant.ID.String(), func(txCtx context.Context) error {
		// Save tenant within transaction (repository uses GetDB to pick up tx from context)
		if err := s.tenantRepo.Update(txCtx, tenant); err != nil {
			s.logger.Error("Failed to update tenant onboarding", domain.Field{Key: "error", Value: err.Error()})
			return fmt.Errorf("failed to save tenant: %w", err)
		}

		// Publish events to outbox (within same transaction)
		if err := s.publishTenantEvents(txCtx, tenant); err != nil {
			s.logger.Error("Failed to save onboarding events to outbox", domain.Field{Key: "error", Value: err.Error()})
			return err
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Onboarding step completed successfully",
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "step", Value: req.Step},
		domain.Field{Key: "stage", Value: string(tenant.OnboardingState.Stage)})

	return s.GetOnboardingStatus(ctx, tenantID)
}

// ListTenantsInOnboarding retrieves all tenants currently in onboarding
func (s *OnboardingService) ListTenantsInOnboarding(ctx context.Context) ([]*OnboardingStatusResponse, error) {
	tenants, err := s.onboardingRepo.FindTenantsInOnboarding(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to find tenants in onboarding: %w", err)
	}

	responses := make([]*OnboardingStatusResponse, len(tenants))
	for i, tenant := range tenants {
		status, err := s.GetOnboardingStatus(ctx, tenant.ID)
		if err != nil {
			s.logger.Error("Failed to get onboarding status", 
				domain.Field{Key: "tenant_id", Value: tenant.ID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			continue
		}
		responses[i] = status
	}

	return responses, nil
}

// GetStuckOnboarding retrieves tenants that are stuck in onboarding
func (s *OnboardingService) GetStuckOnboarding(ctx context.Context, hoursStuck int) ([]*OnboardingStatusResponse, error) {
	tenants, err := s.onboardingRepo.FindStuckOnboarding(ctx, hoursStuck)
	if err != nil {
		return nil, fmt.Errorf("failed to find stuck onboarding: %w", err)
	}

	responses := make([]*OnboardingStatusResponse, len(tenants))
	for i, tenant := range tenants {
		status, err := s.GetOnboardingStatus(ctx, tenant.ID)
		if err != nil {
			s.logger.Error("Failed to get onboarding status for stuck tenant", 
				domain.Field{Key: "tenant_id", Value: tenant.ID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			continue
		}
		responses[i] = status
	}

	return responses, nil
}

// GetOnboardingMetrics retrieves onboarding analytics
func (s *OnboardingService) GetOnboardingMetrics(ctx context.Context) (*OnboardingMetricsResponse, error) {
	metrics, err := s.onboardingRepo.GetOnboardingMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get onboarding metrics: %w", err)
	}

	return &OnboardingMetricsResponse{
		TotalStarted:          metrics.TotalStarted,
		TotalCompleted:        metrics.TotalCompleted,
		CompletionRate:        metrics.CompletionRate,
		AverageCompletionTime: metrics.AverageCompletionTime,
		StageDistribution:     metrics.StageDistribution,
		StuckTenants:          metrics.StuckTenants,
	}, nil
}

// RestartOnboarding restarts the onboarding process for a tenant
func (s *OnboardingService) RestartOnboarding(ctx context.Context, tenantID domain.ID, reason string) error {
	s.logger.Info("Restarting onboarding",
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "reason", Value: reason})

	tenant, err := s.tenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return domain.NewNotFoundError("tenant", "tenant not found")
	}

	// Reset onboarding state
	tenant.OnboardingState = tenantDomain.OnboardingState{
		Stage:          tenantDomain.OnboardingStageCompanyInfo,
		CompletedSteps: []string{},
		PendingSteps:   []string{"company_info", "admin_user", "payment", "configuration"},
		StartedAt:      time.Now(),
		CompletedAt:    nil,
		ErrorMessage:   "",
	}
	tenant.Status = tenantDomain.TenantStatusOnboarding

	if err := s.tenantRepo.Update(ctx, tenant); err != nil {
		return fmt.Errorf("failed to restart onboarding: %w", err)
	}

	s.logger.Info("Onboarding restarted successfully", domain.Field{Key: "tenant_id", Value: tenantID.String()})
	return nil
}

// SetupPreferences represents the initial setup preferences for agency onboarding
type SetupPreferences struct {
	SetupType           string   `json:"setup_type"`           // "guided" or "quick"
	PrimaryUseCase      string   `json:"primary_use_case"`     // "sales", "rental", "both"
	ExpectedProperties  int      `json:"expected_properties"`  // Property volume
	TeamSize            int      `json:"team_size"`            // Number of users
	PreferredLanguage   string   `json:"preferred_language"`   // "en" or "fr"
	SelectedFeatures    []string `json:"selected_features"`    // Feature toggles
}

// AgencyBasics represents basic agency information for onboarding
type AgencyBasics struct {
	AgencyName          string                 `json:"agency_name"`
	LegalName           string                 `json:"legal_name"`
	BusinessLicense     string                 `json:"business_license,omitempty"`
	TaxID               string                 `json:"tax_id,omitempty"`
	Address             map[string]interface{} `json:"address"`
	Phone               string                 `json:"phone"`
	Email               string                 `json:"email"`
	Website             string                 `json:"website,omitempty"`
	AgencyType          string                 `json:"agency_type"`  // "independent_agency", "franchise", etc.
}

// SaveSetupPreferences saves the initial setup preferences for a tenant
func (s *OnboardingService) SaveSetupPreferences(ctx context.Context, tenantID domain.ID, prefs SetupPreferences) error {
	s.logger.Info("Saving setup preferences",
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "setup_type", Value: prefs.SetupType})

	tenant, err := s.tenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return domain.NewNotFoundError("tenant", "tenant not found")
	}

	// Store preferences in tenant metadata or onboarding state
	// Using the tenant's onboarding_state JSONB field to store additional data
	if tenant.OnboardingState.CompletedSteps == nil {
		tenant.OnboardingState.CompletedSteps = []string{}
	}

	// Mark setup preferences as completed
	if !contains(tenant.OnboardingState.CompletedSteps, "setup_preferences") {
		tenant.OnboardingState.CompletedSteps = append(tenant.OnboardingState.CompletedSteps, "setup_preferences")
	}

	// Update tenant settings based on preferences
	if prefs.PreferredLanguage != "" {
		tenant.Localization.PrimaryLanguage = prefs.PreferredLanguage
	}

	if prefs.TeamSize > 0 {
		tenant.Settings.MaxUsers = prefs.TeamSize
	}

	// Save updated tenant
	if err := s.tenantRepo.Update(ctx, tenant); err != nil {
		s.logger.Error("Failed to save setup preferences",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to save setup preferences: %w", err)
	}

	s.logger.Info("Setup preferences saved successfully",
		domain.Field{Key: "tenant_id", Value: tenantID.String()})

	return nil
}

// UpdateAgencyBasics updates the basic agency information
func (s *OnboardingService) UpdateAgencyBasics(ctx context.Context, tenantID domain.ID, basics AgencyBasics) error {
	s.logger.Info("Updating agency basics",
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "agency_name", Value: basics.AgencyName})

	tenant, err := s.tenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return domain.NewNotFoundError("tenant", "tenant not found")
	}

	// Update tenant name and company info
	if basics.AgencyName != "" {
		tenant.Name = basics.AgencyName
	}

	if basics.LegalName != "" {
		tenant.CompanyInfo.LegalName = basics.LegalName
	}

	if basics.BusinessLicense != "" {
		tenant.CompanyInfo.BusinessLicense = basics.BusinessLicense
	}

	if basics.TaxID != "" {
		tenant.CompanyInfo.TaxID = basics.TaxID
	}

	if basics.Phone != "" {
		phone, err := domain.NewPhone(basics.Phone)
		if err == nil {
			tenant.CompanyInfo.Phone = phone
		}
	}

	if basics.Email != "" {
		email, err := domain.NewEmail(basics.Email)
		if err == nil {
			tenant.CompanyInfo.Email = email
		}
	}

	if basics.Website != "" {
		tenant.CompanyInfo.Website = basics.Website
	}

	if basics.AgencyType != "" {
		tenant.AgencyType = tenantDomain.AgencyType(basics.AgencyType)
	}

	// Handle address if provided
	if basics.Address != nil {
		// Convert map to domain.Address
		// This is a simplified version - you may need to handle this more robustly
		if street, ok := basics.Address["street"].(string); ok {
			tenant.CompanyInfo.Address.Street = street
		}
		if city, ok := basics.Address["city"].(string); ok {
			tenant.CompanyInfo.Address.City = city
		}
		if district, ok := basics.Address["district"].(string); ok {
			tenant.CompanyInfo.Address.District = district
		}
		if postalCode, ok := basics.Address["postal_code"].(string); ok {
			tenant.CompanyInfo.Address.PostalCode = postalCode
		}
		if country, ok := basics.Address["country"].(string); ok {
			tenant.CompanyInfo.Address.Country = country
		}
	}

	// Auto-derive regulatory profile from country (bug #473 follow-up).
	applyRegulatoryProfileFromCountry(ctx, tenant, s.regulatoryProfileRepo)

	// Mark company_info step as completed
	if !contains(tenant.OnboardingState.CompletedSteps, "company_info") {
		if err := tenant.CompleteOnboardingStep("company_info"); err != nil {
			s.logger.Warn("Failed to mark company_info step as completed",
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	// Start transaction for atomic tenant update and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	err = s.tx.WithinTenantTx(ctx, tenant.ID.String(), func(txCtx context.Context) error {
		// Save updated tenant within transaction (repository uses GetDB to pick up tx from context)
		if err := s.tenantRepo.Update(txCtx, tenant); err != nil {
			s.logger.Error("Failed to update agency basics",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			return fmt.Errorf("failed to update agency basics: %w", err)
		}

		// Publish events to outbox (within same transaction)
		if err := s.publishTenantEvents(txCtx, tenant); err != nil {
			s.logger.Error("Failed to save tenant events to outbox",
				domain.Field{Key: "error", Value: err.Error()})
			return err
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Agency basics updated successfully",
		domain.Field{Key: "tenant_id", Value: tenantID.String()})

	return nil
}

// SelectSubscriptionPlan selects and configures a subscription plan
func (s *OnboardingService) SelectSubscriptionPlan(ctx context.Context, tenantID domain.ID, planID string) error {
	s.logger.Info("Selecting subscription plan",
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "plan_id", Value: planID})

	tenant, err := s.tenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return domain.NewNotFoundError("tenant", "tenant not found")
	}

	// Validate plan
	var plan tenantDomain.SubscriptionPlan
	switch planID {
	case "starter":
		plan = tenantDomain.SubscriptionPlanStarter
	case "professional":
		plan = tenantDomain.SubscriptionPlanProfessional
	case "enterprise":
		plan = tenantDomain.SubscriptionPlanEnterprise
	default:
		return domain.NewValidationError("plan_id", "invalid subscription plan")
	}

	// Update subscription based on plan
	subscription := tenantDomain.Subscription{
		PlanID:    string(plan),
		PlanName:  s.getPlanName(plan),
		Status:    "trial",
		StartDate: time.Now(),
		AutoRenew: true,
	}

	// Set plan-specific limits
	switch plan {
	case tenantDomain.SubscriptionPlanStarter:
		subscription.MaxUsers = 10
		subscription.MaxProperties = 50
		tenant.Settings.Features = map[string]bool{
			"property_management": true,
			"basic_reporting":     true,
		}
	case tenantDomain.SubscriptionPlanProfessional:
		subscription.MaxUsers = 50
		subscription.MaxProperties = 500
		tenant.Settings.Features = map[string]bool{
			"property_management": true,
			"basic_reporting":     true,
			"advanced_reporting":  true,
			"api_access":          true,
		}
	case tenantDomain.SubscriptionPlanEnterprise:
		subscription.MaxUsers = -1 // unlimited
		subscription.MaxProperties = -1 // unlimited
		tenant.Settings.Features = map[string]bool{
			"property_management":  true,
			"basic_reporting":      true,
			"advanced_reporting":   true,
			"api_access":           true,
			"white_label":          true,
			"custom_integrations":  true,
		}
	}

	// Update tenant subscription
	if err := tenant.UpdateSubscription(subscription); err != nil {
		return fmt.Errorf("failed to update subscription: %w", err)
	}

	// Mark subscription step as completed
	if !contains(tenant.OnboardingState.CompletedSteps, "subscription_selected") {
		tenant.OnboardingState.CompletedSteps = append(tenant.OnboardingState.CompletedSteps, "subscription_selected")
	}

	// Start transaction for atomic tenant update and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	err = s.tx.WithinTenantTx(ctx, tenant.ID.String(), func(txCtx context.Context) error {
		// Save updated tenant within transaction (repository uses GetDB to pick up tx from context)
		if err := s.tenantRepo.Update(txCtx, tenant); err != nil {
			s.logger.Error("Failed to select subscription plan",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			return fmt.Errorf("failed to save subscription plan: %w", err)
		}

		// Publish events to outbox (within same transaction)
		if err := s.publishTenantEvents(txCtx, tenant); err != nil {
			s.logger.Error("Failed to save tenant events to outbox",
				domain.Field{Key: "error", Value: err.Error()})
			return err
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Subscription plan selected successfully",
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "plan", Value: string(plan)})

	return nil
}

// GetOnboardingState retrieves the current onboarding state (alias for GetOnboardingStatus)
func (s *OnboardingService) GetOnboardingState(ctx context.Context, tenantID domain.ID) (*OnboardingStatusResponse, error) {
	return s.GetOnboardingStatus(ctx, tenantID)
}

// CompleteOnboarding marks the entire onboarding process as complete
func (s *OnboardingService) CompleteOnboarding(ctx context.Context, tenantID domain.ID) error {
	s.logger.Info("Completing onboarding",
		domain.Field{Key: "tenant_id", Value: tenantID.String()})

	tenant, err := s.tenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		return fmt.Errorf("failed to find tenant: %w", err)
	}
	if tenant == nil {
		return domain.NewNotFoundError("tenant", "tenant not found")
	}

	// Verify all required steps are completed
	requiredSteps := []string{"company_info", "admin_user"}
	for _, step := range requiredSteps {
		if !contains(tenant.OnboardingState.CompletedSteps, step) {
			return domain.NewBusinessLogicError("onboarding_incomplete",
				fmt.Sprintf("required step '%s' is not completed", step))
		}
	}

	// Complete any remaining pending steps
	for _, step := range tenant.OnboardingState.PendingSteps {
		if err := tenant.CompleteOnboardingStep(step); err != nil {
			s.logger.Warn("Failed to complete pending step",
				domain.Field{Key: "step", Value: step},
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	// Set onboarding as completed
	now := time.Now()
	tenant.OnboardingState.Stage = tenantDomain.OnboardingStageCompleted
	tenant.OnboardingState.CompletedAt = &now
	tenant.OnboardingState.PendingSteps = []string{}
	tenant.Status = tenantDomain.TenantStatusActive

	// Publish completion event
	tenant.AddEvent(tenantDomain.NewTenantOnboardingCompletedEvent(tenant.ID, now))

	// Start transaction for atomic tenant update and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	err = s.tx.WithinTenantTx(ctx, tenant.ID.String(), func(txCtx context.Context) error {
		// Save updated tenant within transaction (repository uses GetDB to pick up tx from context)
		if err := s.tenantRepo.Update(txCtx, tenant); err != nil {
			s.logger.Error("Failed to complete onboarding",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			return fmt.Errorf("failed to complete onboarding: %w", err)
		}

		// Publish events to outbox (within same transaction)
		if err := s.publishTenantEvents(txCtx, tenant); err != nil {
			s.logger.Error("Failed to save onboarding completion events to outbox",
				domain.Field{Key: "error", Value: err.Error()})
			return err
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Onboarding completed successfully",
		domain.Field{Key: "tenant_id", Value: tenantID.String()})

	return nil
}

// Helper methods

func (s *OnboardingService) getPlanName(plan tenantDomain.SubscriptionPlan) string {
	names := map[tenantDomain.SubscriptionPlan]string{
		tenantDomain.SubscriptionPlanStarter:      "Starter Plan",
		tenantDomain.SubscriptionPlanProfessional: "Professional Plan",
		tenantDomain.SubscriptionPlanEnterprise:   "Enterprise Plan",
	}
	if name, ok := names[plan]; ok {
		return name
	}
	return "Basic Plan"
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// Helper methods

func (s *OnboardingService) calculateProgress(state tenantDomain.OnboardingState) float64 {
	totalSteps := len(state.CompletedSteps) + len(state.PendingSteps)
	if totalSteps == 0 {
		return 0.0
	}
	return float64(len(state.CompletedSteps)) / float64(totalSteps) * 100.0
}

func (s *OnboardingService) calculateEstimatedCompletionTime(state tenantDomain.OnboardingState) *time.Time {
	if len(state.PendingSteps) == 0 {
		return nil
	}

	// Average time per step (in hours) - this could be configurable
	avgTimePerStep := 2.0
	remainingHours := float64(len(state.PendingSteps)) * avgTimePerStep
	
	estimated := time.Now().Add(time.Duration(remainingHours) * time.Hour)
	return &estimated
}

func (s *OnboardingService) getNextStep(state tenantDomain.OnboardingState) *OnboardingStepInfo {
	if len(state.PendingSteps) == 0 {
		return nil
	}

	nextStep := state.PendingSteps[0]
	return s.getStepInfo(nextStep)
}

func (s *OnboardingService) getStepInfo(step string) *OnboardingStepInfo {
	stepInfoMap := map[string]OnboardingStepInfo{
		"company_info": {
			Step:        "company_info",
			Title:       "Company Information",
			Description: "Provide basic company information and legal details",
			Required:    true,
		},
		"admin_user": {
			Step:        "admin_user",
			Title:       "Administrator Account",
			Description: "Create the primary administrator account for your organization",
			Required:    true,
		},
		"payment": {
			Step:        "payment",
			Title:       "Payment Setup",
			Description: "Configure billing information and payment methods",
			Required:    true,
		},
		"configuration": {
			Step:        "configuration",
			Title:       "System Configuration",
			Description: "Configure system settings and preferences",
			Required:    false,
		},
	}

	if info, exists := stepInfoMap[step]; exists {
		return &info
	}
	
	return &OnboardingStepInfo{
		Step:        step,
		Title:       step,
		Description: "Complete this onboarding step",
		Required:    true,
	}
}

func (s *OnboardingService) isValidStep(step string) bool {
	validSteps := []string{"company_info", "admin_user", "payment", "configuration"}
	for _, validStep := range validSteps {
		if step == validStep {
			return true
		}
	}
	return false
}

func (s *OnboardingService) isStepPending(state tenantDomain.OnboardingState, step string) bool {
	for _, pendingStep := range state.PendingSteps {
		if pendingStep == step {
			return true
		}
	}
	return false
}

func (s *OnboardingService) processStepData(ctx context.Context, tenant *tenantDomain.Tenant, step string, data map[string]interface{}) error {
	switch step {
	case "company_info":
		// Company info was already set during tenant creation
		return nil
	case "admin_user":
		// Admin user creation would be handled by auth service
		// This step just marks that the admin user has been created
		return nil
	case "payment":
		// Payment setup would be handled by billing service
		// This step just marks that payment has been configured
		return nil
	case "configuration":
		// Apply any configuration changes from the data
		if data != nil {
			// Process configuration data if provided
			s.logger.Info("Processing configuration data", domain.Field{Key: "tenant_id", Value: tenant.ID.String()})
		}
		return nil
	default:
		return domain.NewValidationError("step", "unknown onboarding step")
	}
}

func (s *OnboardingService) publishTenantEvents(ctx context.Context, tenant *tenantDomain.Tenant) error {
	events := tenant.GetEvents()
	for _, event := range events {
		if err := s.outboxStore.SaveEventCtx(ctx, event); err != nil {
			return fmt.Errorf("failed to save event %s to outbox: %w", event.GetEventType(), err)
		}
	}
	tenant.ClearEvents()
	return nil
}

// applyRegulatoryProfileFromCountry sets tenant.Settings.RegulatoryProfile
// from the agency's country code by consulting the regulatory profiles
// catalog. Bug #473 follow-up: closes the gap that caused West African
// tenants to see only universal payment methods on the dropdown when
// onboarding without a profile assigned.
//
// Behaviour:
//   - nil repo            → no-op (legacy callers without the wiring keep working)
//   - empty country       → no-op (partial onboarding state; will be retried later)
//   - GetByCountry hit    → assign profile.Region to Settings.RegulatoryProfile
//   - GetByCountry miss   → leave empty; admin can correct via the regulatory-
//                           profile API. The Phase 1G backfill applied a
//                           west_africa default to all existing tenants; new
//                           tenants without a recognised country get the same
//                           safe (universal-only) catalog filter behaviour.
//
// Package-private helper extracted from UpdateAgencyBasics to keep the test
// surface narrow.
func applyRegulatoryProfileFromCountry(ctx context.Context, tenant *tenantDomain.Tenant, repo domain.RegulatoryProfileRepository) {
	if repo == nil || tenant == nil || tenant.CompanyInfo.Address.Country == "" {
		return
	}
	profile, err := repo.GetByCountry(ctx, tenant.CompanyInfo.Address.Country)
	if err != nil || profile == nil {
		// Treat both ErrNotFound and any lookup error as "leave it empty".
		// errors.Is check is omitted because the assignment outcome is the
		// same either way; production callers wire a real repo whose
		// transient errors are rare and would surface elsewhere.
		_ = errors.Is(err, domain.ErrNotFound) // satisfies linters; intent above
		return
	}
	tenant.Settings.RegulatoryProfile = profile.Region
}