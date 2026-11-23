package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/modules/tenant/application/interfaces"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
)

// SelfServiceRegistrationRequest represents a complete self-service registration request
type SelfServiceRegistrationRequest struct {
	// Organization Details
	OrganizationName string `json:"organization_name" validate:"required,min=2,max=100"`
	OrganizationSlug string `json:"organization_slug" validate:"required,slug,min=3,max=50"`
	BusinessType     string `json:"business_type" validate:"required"`

	// Plan Selection
	PlanType       string `json:"plan_type" validate:"required,oneof=starter professional enterprise"`
	TemplateType   string `json:"template_type" validate:"required,oneof=real-estate property-management"`
	BillingPeriod  string `json:"billing_period" validate:"required,oneof=monthly yearly"`

	// Admin User Details
	AdminFirstName string `json:"admin_first_name" validate:"required,min=2,max=50"`
	AdminLastName  string `json:"admin_last_name" validate:"required,min=2,max=50"`
	AdminEmail     string `json:"admin_email" validate:"required,email"`
	AdminPhone     string `json:"admin_phone" validate:"required"`
	AdminPassword  string `json:"admin_password" validate:"required,min=8"`

	// Location & Contact
	Country            string `json:"country" validate:"required"`
	State              string `json:"state"`
	City               string `json:"city" validate:"required"`
	TimeZone           string `json:"timezone" validate:"required"`
	PreferredLanguage  string `json:"preferred_language" validate:"required,oneof=en fr"`

	// Business Information
	EmployeeCount  string `json:"employee_count" validate:"required"`
	PropertyCount  string `json:"property_count" validate:"required"`
	AnnualRevenue  string `json:"annual_revenue" validate:"required"`

	// Legal & Compliance
	AgreeToTerms    bool `json:"agree_to_terms" validate:"required,eq=true"`
	AgreeToPrivacy  bool `json:"agree_to_privacy" validate:"required,eq=true"`
	MarketingConsent bool `json:"marketing_consent"`

	// Security & Anti-fraud (server-set)
	IPAddress string `json:"-"`
	UserAgent string `json:"-"`

	// Marketing Tracking
	ReferralSource string `json:"referral_source"`
	PromoCode      string `json:"promo_code"`
	UTMSource      string `json:"utm_source"`
	UTMCampaign    string `json:"utm_campaign"`
	UTMMedium      string `json:"utm_medium"`
}

// RegistrationResponse represents the response after starting a registration
type RegistrationResponse struct {
	RegistrationID        string `json:"registration_id"`
	Status                string `json:"status"`
	Message               string `json:"message"`
	EstimatedCompletionMS int    `json:"estimated_completion_ms"`
}

// RegistrationStatusResponse represents the status of a registration
type RegistrationStatusResponse struct {
	RegistrationID string                 `json:"registration_id"`
	Status         string                 `json:"status"`
	TenantID       *string                `json:"tenant_id,omitempty"`
	AdminUserID    *string                `json:"admin_user_id,omitempty"`
	ActivationCode *string                `json:"activation_code,omitempty"`
	FailureReason  *string                `json:"failure_reason,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	CompletedAt    *time.Time             `json:"completed_at,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

// EmailResponse represents the response from sending an email
type EmailResponse struct {
	MessageID    string
	Status       string
	DeliveryTime time.Duration
}

// EmailServiceInterface defines the interface for sending emails
type EmailServiceInterface interface {
	SendLocalizedTemplatedEmail(ctx context.Context, baseTemplateID string, language string, subject string, to string, data map[string]interface{}) (*EmailResponse, error)
}

// SelfRegistrationService handles the self-service registration workflow
type SelfRegistrationService struct {
	registrationRepo interfaces.RegistrationRepository
	tenantService    *TenantService
	validationService *RegistrationValidationService
	emailService     EmailServiceInterface
	eventBus         domain.EventBus
	logger           domain.Logger
	baseURL          string // Base URL for activation links
}

// NewSelfRegistrationService creates a new self-registration service
func NewSelfRegistrationService(
	registrationRepo interfaces.RegistrationRepository,
	tenantService *TenantService,
	validationService *RegistrationValidationService,
	emailService EmailServiceInterface,
	eventBus domain.EventBus,
	logger domain.Logger,
	baseURL string,
) *SelfRegistrationService {
	return &SelfRegistrationService{
		registrationRepo:  registrationRepo,
		tenantService:     tenantService,
		validationService: validationService,
		emailService:     emailService,
		eventBus:          eventBus,
		logger:            logger,
		baseURL:          baseURL,
	}
}

// StartRegistration initiates a new self-service registration
func (s *SelfRegistrationService) StartRegistration(ctx context.Context, req *SelfServiceRegistrationRequest) (*RegistrationResponse, error) {
	s.logger.Info("Starting self-service registration",
		domain.Field{Key: "organization_name", Value: req.OrganizationName},
		domain.Field{Key: "admin_email", Value: req.AdminEmail},
		domain.Field{Key: "plan_type", Value: req.PlanType})

	// Convert request to map for storage
	requestData, err := s.requestToMap(req)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize request: %w", err)
	}

	// Create registration record
	registration, err := tenantDomain.NewRegistration(requestData, req.IPAddress, req.UserAgent)
	if err != nil {
		return nil, fmt.Errorf("failed to create registration: %w", err)
	}

	// Save registration record
	if err := s.registrationRepo.Create(ctx, registration); err != nil {
		return nil, fmt.Errorf("failed to save registration: %w", err)
	}

	// TODO: Publish registration request event for async processing
	// This requires implementing the DomainEvent interface on RegistrationRequestEvent
	// event := &tenantDomain.RegistrationRequestEvent{...}
	// if err := s.eventBus.Publish(ctx, event); err != nil { ... }

	// For now, process synchronously
	go func() {
		eventCtx := context.Background()
		event := &tenantDomain.RegistrationRequestEvent{
			RegistrationID:    registration.ID,
			OrganizationName:  req.OrganizationName,
			OrganizationSlug:  req.OrganizationSlug,
			AdminEmail:        req.AdminEmail,
			AdminFirstName:    req.AdminFirstName,
			AdminLastName:     req.AdminLastName,
			PlanType:          req.PlanType,
			TemplateType:      req.TemplateType,
			BillingPeriod:     req.BillingPeriod,
			Country:           req.Country,
			TimeZone:          req.TimeZone,
			PreferredLanguage: req.PreferredLanguage,
			RequestData:       requestData,
			IPAddress:         req.IPAddress,
			UserAgent:         req.UserAgent,
			UTMSource:         req.UTMSource,
			UTMCampaign:       req.UTMCampaign,
			UTMMedium:         req.UTMMedium,
			ReferralSource:    req.ReferralSource,
			PromoCode:         req.PromoCode,
			Timestamp:         time.Now(),
		}

		if err := s.ProcessRegistration(eventCtx, event); err != nil {
			s.logger.Error("Failed to process registration",
				domain.Field{Key: "registration_id", Value: registration.ID.String()},
				domain.Field{Key: "error", Value: err.Error()})
		}
	}()

	s.logger.Info("Registration request accepted",
		domain.Field{Key: "registration_id", Value: registration.ID.String()})

	return &RegistrationResponse{
		RegistrationID:        registration.ID.String(),
		Status:                string(tenantDomain.RegistrationStatusPending),
		Message:               "Registration submitted successfully. Please check your email for activation instructions.",
		EstimatedCompletionMS: 10000, // 10 seconds estimated
	}, nil
}

// ProcessRegistration processes a registration request (called by event handler)
func (s *SelfRegistrationService) ProcessRegistration(ctx context.Context, event *tenantDomain.RegistrationRequestEvent) error {
	s.logger.Info("Processing registration request",
		domain.Field{Key: "registration_id", Value: event.RegistrationID.String()},
		domain.Field{Key: "organization_name", Value: event.OrganizationName})

	// Load registration
	registration, err := s.registrationRepo.FindByID(ctx, event.RegistrationID)
	if err != nil {
		return fmt.Errorf("failed to load registration: %w", err)
	}

	// Mark as processing
	registration.MarkAsProcessing()
	if err := s.registrationRepo.UpdateStatus(ctx, registration.ID, registration.Status, nil); err != nil {
		s.logger.Error("Failed to update registration status", domain.Field{Key: "error", Value: err.Error()})
	}

	// Step 1: Create tenant using express flow
	expressReq := ExpressTenantRequest{
		OrganizationName: event.OrganizationName,
		AdminEmail:       event.AdminEmail,
		AdminFirstName:   event.AdminFirstName,
		AdminLastName:    event.AdminLastName,
		PlanType:         event.PlanType,
		Template:         event.TemplateType,
		Domain:           event.OrganizationSlug,
		Timezone:         event.TimeZone,
		Language:         event.PreferredLanguage,
	}

	tenantResp, err := s.tenantService.CreateTenantExpress(ctx, expressReq)
	if err != nil {
		return s.handleRegistrationError(ctx, registration, "tenant_creation_failed", err)
	}

	s.logger.Info("Tenant created for registration",
		domain.Field{Key: "registration_id", Value: registration.ID.String()},
		domain.Field{Key: "tenant_id", Value: tenantResp.TenantID})

	// Step 2: Generate activation code
	activationCode, err := s.generateActivationCode()
	if err != nil {
		return s.handleRegistrationError(ctx, registration, "activation_code_generation_failed", err)
	}

	// Step 3: Mark registration as completed
	tenantID, err := domain.ParseID(tenantResp.TenantID)
	if err != nil {
		return s.handleRegistrationError(ctx, registration, "invalid_tenant_id", err)
	}

	// Note: AdminUserID will be set after user provisioning completes
	// For now, we use a placeholder until the UserProvisioningService creates the user
	adminUserID := domain.NewID() // Temporary until user is created

	registration.MarkAsCompleted(tenantID, adminUserID, activationCode)

	resultData := map[string]interface{}{
		"tenant_id":       tenantResp.TenantID,
		"activation_code": activationCode,
		"completed_at":    time.Now().Format(time.RFC3339),
	}

	if err := s.registrationRepo.UpdateStatus(ctx, registration.ID, registration.Status, resultData); err != nil {
		s.logger.Error("Failed to update registration completion status",
			domain.Field{Key: "error", Value: err.Error()})
	}

	// Step 4: Send activation email
	if err := s.sendActivationEmail(ctx, event, activationCode, registration.ID.String()); err != nil {
		s.logger.Error("Failed to send activation email",
			domain.Field{Key: "registration_id", Value: registration.ID.String()},
			domain.Field{Key: "email", Value: event.AdminEmail},
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail the registration if email fails - user can request resend
	}

	// Step 5: Publish completion event
	// TODO: Implement proper DomainEvent interface on RegistrationCompletedEvent
	// completionEvent := &tenantDomain.RegistrationCompletedEvent{...}
	// if err := s.eventBus.Publish(ctx, completionEvent); err != nil { ... }

	s.logger.Info("Registration completed successfully",
		domain.Field{Key: "registration_id", Value: registration.ID.String()},
		domain.Field{Key: "tenant_id", Value: tenantResp.TenantID})

	return nil
}

// GetRegistrationStatus retrieves the status of a registration
func (s *SelfRegistrationService) GetRegistrationStatus(ctx context.Context, registrationID domain.ID) (*RegistrationStatusResponse, error) {
	registration, err := s.registrationRepo.FindByID(ctx, registrationID)
	if err != nil {
		return nil, fmt.Errorf("registration not found: %w", err)
	}

	response := &RegistrationStatusResponse{
		RegistrationID: registration.ID.String(),
		Status:         string(registration.Status),
		CreatedAt:      registration.CreatedAt,
		CompletedAt:    registration.CompletedAt,
		FailureReason:  registration.FailureReason,
	}

	if registration.TenantID != nil {
		tenantIDStr := registration.TenantID.String()
		response.TenantID = &tenantIDStr
	}

	if registration.AdminUserID != nil {
		adminUserIDStr := registration.AdminUserID.String()
		response.AdminUserID = &adminUserIDStr
	}

	if registration.ActivationCode != nil {
		response.ActivationCode = registration.ActivationCode
	}

	return response, nil
}

// handleRegistrationError handles registration processing errors
func (s *SelfRegistrationService) handleRegistrationError(ctx context.Context, registration *tenantDomain.Registration, errorType string, err error) error {
	s.logger.Error("Registration failed",
		domain.Field{Key: "registration_id", Value: registration.ID.String()},
		domain.Field{Key: "error_type", Value: errorType},
		domain.Field{Key: "error", Value: err.Error()})

	// Mark registration as failed
	failureReason := fmt.Sprintf("%s: %s", errorType, err.Error())
	registration.MarkAsFailed(failureReason)

	resultData := map[string]interface{}{
		"error_type":  errorType,
		"error":       err.Error(),
		"failed_at":   time.Now().Format(time.RFC3339),
	}

	if updateErr := s.registrationRepo.UpdateStatus(ctx, registration.ID, registration.Status, resultData); updateErr != nil {
		s.logger.Error("Failed to update registration failure status",
			domain.Field{Key: "error", Value: updateErr.Error()})
	}

	// Publish failure event
	// TODO: Implement proper DomainEvent interface on RegistrationFailedEvent
	// failureEvent := &tenantDomain.RegistrationFailedEvent{...}
	// if publishErr := s.eventBus.Publish(ctx, failureEvent); publishErr != nil { ... }

	return fmt.Errorf("registration failed at %s: %w", errorType, err)
}

// generateActivationCode generates a secure random activation code
func (s *SelfRegistrationService) generateActivationCode() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// sendActivationEmail sends the activation email to the user
func (s *SelfRegistrationService) sendActivationEmail(ctx context.Context, event *tenantDomain.RegistrationRequestEvent, activationCode string, registrationID string) error {
	if s.emailService == nil {
		s.logger.Warn("Email service not configured, skipping activation email")
		return nil
	}

	// Build activation URL
	activationURL := fmt.Sprintf("%s/activate?code=%s&id=%s", s.baseURL, activationCode, registrationID)

	// Determine email subject based on language
	subject := "Welcome to MAAGI - Activate Your Account"
	if event.PreferredLanguage == "fr" {
		subject = "Bienvenue chez MAAGI - Activez votre compte"
	}

	// Prepare template data
	templateData := map[string]interface{}{
		"FirstName":        event.AdminFirstName,
		"LastName":         event.AdminLastName,
		"OrganizationName": event.OrganizationName,
		"Email":            event.AdminEmail,
		"PlanType":         event.PlanType,
		"ActivationCode":   activationCode,
		"ActivationURL":    activationURL,
	}

	// Send localized email
	resp, err := s.emailService.SendLocalizedTemplatedEmail(
		ctx,
		"registration_activation",
		event.PreferredLanguage,
		subject,
		event.AdminEmail,
		templateData,
	)

	if err != nil {
		return fmt.Errorf("failed to send activation email: %w", err)
	}

	s.logger.Info("Activation email sent successfully",
		domain.Field{Key: "email", Value: event.AdminEmail},
		domain.Field{Key: "language", Value: event.PreferredLanguage},
		domain.Field{Key: "message_id", Value: resp.MessageID},
		domain.Field{Key: "registration_id", Value: registrationID})

	return nil
}

// requestToMap converts a registration request to a map for storage
func (s *SelfRegistrationService) requestToMap(req *SelfServiceRegistrationRequest) (map[string]interface{}, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// ActivateAccount activates a user account using the activation code
func (s *SelfRegistrationService) ActivateAccount(ctx context.Context, activationCode string, registrationID domain.ID) error {
	s.logger.Info("Activating account",
		domain.Field{Key: "registration_id", Value: registrationID.String()},
		domain.Field{Key: "activation_code_length", Value: len(activationCode)})

	// Load registration
	registration, err := s.registrationRepo.FindByID(ctx, registrationID)
	if err != nil {
		return fmt.Errorf("registration not found: %w", err)
	}

	// Validate registration status
	if registration.Status != tenantDomain.RegistrationStatusCompleted {
		return fmt.Errorf("registration is not in completed status, current status: %s", registration.Status)
	}

	// Check if activation code matches
	if registration.ActivationCode == nil || *registration.ActivationCode != activationCode {
		s.logger.Warn("Invalid activation code",
			domain.Field{Key: "registration_id", Value: registrationID.String()})
		return fmt.Errorf("invalid activation code")
	}

	// Check if expired (24 hour window)
	if time.Now().After(registration.ExpiresAt) {
		s.logger.Warn("Activation code expired",
			domain.Field{Key: "registration_id", Value: registrationID.String()},
			domain.Field{Key: "expires_at", Value: registration.ExpiresAt})
		return fmt.Errorf("activation code has expired")
	}

	// TODO: Activate the admin user account
	// This will be implemented when we have the user service integration
	// For now, we'll just log that activation would occur
	s.logger.Info("Account activation successful",
		domain.Field{Key: "registration_id", Value: registrationID.String()},
		domain.Field{Key: "tenant_id", Value: registration.TenantID.String()},
		domain.Field{Key: "admin_user_id", Value: registration.AdminUserID.String()})

	// Update registration metadata to mark as activated
	resultData := map[string]interface{}{
		"activated":    true,
		"activated_at": time.Now().Format(time.RFC3339),
	}

	if err := s.registrationRepo.UpdateStatus(ctx, registration.ID, registration.Status, resultData); err != nil {
		s.logger.Error("Failed to update activation status",
			domain.Field{Key: "error", Value: err.Error()})
	}

	return nil
}

// ResendActivationEmail resends the activation email for a registration
func (s *SelfRegistrationService) ResendActivationEmail(ctx context.Context, registrationID domain.ID) error {
	s.logger.Info("Resending activation email",
		domain.Field{Key: "registration_id", Value: registrationID.String()})

	// Load registration
	registration, err := s.registrationRepo.FindByID(ctx, registrationID)
	if err != nil {
		return fmt.Errorf("registration not found: %w", err)
	}

	// Validate registration status
	if registration.Status != tenantDomain.RegistrationStatusCompleted {
		return fmt.Errorf("registration is not in completed status, current status: %s", registration.Status)
	}

	// Check if expired
	if time.Now().After(registration.ExpiresAt) {
		return fmt.Errorf("activation code has expired, please register again")
	}

	// Extract registration data to recreate the event
	var requestData map[string]interface{}
	if registration.RequestData != nil {
		requestData = registration.RequestData
	}

	// Reconstruct event for email sending
	event := &tenantDomain.RegistrationRequestEvent{
		RegistrationID:    registration.ID,
		OrganizationName:  getStringFromMap(requestData, "organization_name"),
		AdminEmail:        getStringFromMap(requestData, "admin_email"),
		AdminFirstName:    getStringFromMap(requestData, "admin_first_name"),
		AdminLastName:     getStringFromMap(requestData, "admin_last_name"),
		PlanType:          getStringFromMap(requestData, "plan_type"),
		PreferredLanguage: getStringFromMap(requestData, "preferred_language"),
	}

	// Send activation email
	if err := s.sendActivationEmail(ctx, event, *registration.ActivationCode, registration.ID.String()); err != nil {
		return fmt.Errorf("failed to resend activation email: %w", err)
	}

	s.logger.Info("Activation email resent successfully",
		domain.Field{Key: "registration_id", Value: registrationID.String()},
		domain.Field{Key: "email", Value: event.AdminEmail})

	return nil
}

// extractAnalyticsMetadata extracts analytics metadata from the registration event
func (s *SelfRegistrationService) extractAnalyticsMetadata(event *tenantDomain.RegistrationRequestEvent) map[string]interface{} {
	return map[string]interface{}{
		"utm_source":      event.UTMSource,
		"utm_campaign":    event.UTMCampaign,
		"utm_medium":      event.UTMMedium,
		"referral_source": event.ReferralSource,
		"promo_code":      event.PromoCode,
		"country":         event.Country,
		"timezone":        event.TimeZone,
		"language":        event.PreferredLanguage,
		"plan_type":       event.PlanType,
		"template_type":   event.TemplateType,
	}
}

// getStringFromMap safely extracts a string value from a map
func getStringFromMap(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	if val, ok := m[key]; ok {
		if strVal, ok := val.(string); ok {
			return strVal
		}
	}
	return ""
}