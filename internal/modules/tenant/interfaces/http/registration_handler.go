package http

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	tenantServices "maagi/internal/modules/tenant/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// RegistrationValidationServiceInterface defines the interface for validation service
type RegistrationValidationServiceInterface interface {
	ValidateEmail(ctx context.Context, req tenantServices.ValidateEmailRequest) (*tenantServices.ValidationResult, error)
	ValidateOrganization(ctx context.Context, req tenantServices.ValidateOrganizationRequest) (*tenantServices.ValidationResult, error)
	ValidateCompleteRegistration(ctx context.Context, req *tenantServices.RegistrationRequest) (*tenantServices.ValidationResult, error)
}

// RegistrationHandler handles self-service registration endpoints
type RegistrationHandler struct {
	validationService    RegistrationValidationServiceInterface
	registrationService  *tenantServices.SelfRegistrationService
	logger               domain.Logger
}

// NewRegistrationHandler creates a new registration handler
func NewRegistrationHandler(
	validationService RegistrationValidationServiceInterface,
	registrationService *tenantServices.SelfRegistrationService,
	logger domain.Logger,
) *RegistrationHandler {
	return &RegistrationHandler{
		validationService:   validationService,
		registrationService: registrationService,
		logger:              logger,
	}
}

// ValidateEmailRequest represents the request body for email validation
type ValidateEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ValidateOrganizationRequest represents the request body for organization validation
type ValidateOrganizationRequest struct {
	OrganizationName string `json:"organization_name" binding:"required,min=2,max=100"`
	OrganizationSlug string `json:"organization_slug" binding:"required,min=3,max=50"`
}

// CompleteRegistrationRequest represents the complete registration request
type CompleteRegistrationRequest struct {
	// Organization details
	OrganizationName string `json:"organization_name" binding:"required,min=2,max=100"`
	OrganizationSlug string `json:"organization_slug" binding:"required,min=3,max=50"`

	// Admin user details
	AdminEmail     string `json:"admin_email" binding:"required,email"`
	AdminFirstName string `json:"admin_first_name" binding:"required,min=2,max=50"`
	AdminLastName  string `json:"admin_last_name" binding:"required,min=2,max=50"`
	AdminPassword  string `json:"admin_password" binding:"required,min=8,max=100"`

	// Plan selection
	PlanType string `json:"plan_type" binding:"required,oneof=starter professional enterprise"`

	// Terms and conditions
	AgreeToTerms   bool `json:"agree_to_terms"`
	AgreeToPrivacy bool `json:"agree_to_privacy"`

	// Optional metadata
	CompanySize    string `json:"company_size,omitempty"`
	ReferralSource string `json:"referral_source,omitempty"`
	PhoneNumber    string `json:"phone_number,omitempty"`
}

// ValidationResponse represents the validation result response
type ValidationResponse struct {
	Valid       bool     `json:"valid"`
	Available   bool     `json:"available"`
	Errors      []string `json:"errors,omitempty"`
	Suggestions []string `json:"suggestions,omitempty"`
	Message     string   `json:"message,omitempty"`
}

// RegistrationResponse represents the successful registration response
type RegistrationResponse struct {
	TenantID       string `json:"tenant_id"`
	OrganizationID string `json:"organization_id"`
	AdminUserID    string `json:"admin_user_id"`
	NextSteps      string `json:"next_steps,omitempty"`
}

// ValidateEmail validates if an email is available for registration
// @Summary Validate email availability
// @Description Check if an email address is available and valid for registration
// @Tags Registration
// @Accept json
// @Produce json
// @Param request body ValidateEmailRequest true "Email validation request"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/registration/validate-email [post]
func (h *RegistrationHandler) ValidateEmail(c *gin.Context) {
	var req ValidateEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := h.validationService.ValidateEmail(ctx, tenantServices.ValidateEmailRequest{
		Email: req.Email,
	})
	if err != nil {
		h.logger.Error("Failed to validate email",
			domain.Field{Key: "email", Value: req.Email},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Email validation failed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, result.Message, ValidationResponse{
		Valid:       result.Valid,
		Available:   result.Available,
		Errors:      result.Errors,
		Suggestions: result.Suggestions,
	})
}

// ValidateOrganization validates if an organization name/slug is available
// @Summary Validate organization availability
// @Description Check if an organization name and slug are available for registration
// @Tags Registration
// @Accept json
// @Produce json
// @Param request body ValidateOrganizationRequest true "Organization validation request"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/registration/validate-organization [post]
func (h *RegistrationHandler) ValidateOrganization(c *gin.Context) {
	var req ValidateOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := h.validationService.ValidateOrganization(ctx, tenantServices.ValidateOrganizationRequest{
		OrganizationName: req.OrganizationName,
		OrganizationSlug: req.OrganizationSlug,
	})
	if err != nil {
		h.logger.Error("Failed to validate organization",
			domain.Field{Key: "organization_name", Value: req.OrganizationName},
			domain.Field{Key: "organization_slug", Value: req.OrganizationSlug},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Organization validation failed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, result.Message, ValidationResponse{
		Valid:       result.Valid,
		Available:   result.Available,
		Errors:      result.Errors,
		Suggestions: result.Suggestions,
	})
}

// ValidateCompleteRegistration validates the complete registration request
// @Summary Validate complete registration
// @Description Validate all fields for a complete registration request
// @Tags Registration
// @Accept json
// @Produce json
// @Param request body CompleteRegistrationRequest true "Complete registration request"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/registration/validate [post]
func (h *RegistrationHandler) ValidateCompleteRegistration(c *gin.Context) {
	var req CompleteRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	// Validate the complete registration request
	result, err := h.validationService.ValidateCompleteRegistration(ctx, &tenantServices.RegistrationRequest{
		OrganizationName: req.OrganizationName,
		OrganizationSlug: req.OrganizationSlug,
		AdminEmail:       req.AdminEmail,
		PlanType:         req.PlanType,
		AgreeToTerms:     req.AgreeToTerms,
		AgreeToPrivacy:   req.AgreeToPrivacy,
	})
	if err != nil {
		h.logger.Error("Failed to validate complete registration",
			domain.Field{Key: "organization_name", Value: req.OrganizationName},
			domain.Field{Key: "admin_email", Value: req.AdminEmail},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Complete registration validation failed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, result.Message, ValidationResponse{
		Valid:       result.Valid,
		Available:   result.Available,
		Errors:      result.Errors,
		Suggestions: result.Suggestions,
	})
}

// Register handles the complete self-service registration
// @Summary Complete registration
// @Description Complete the self-service registration process (placeholder - full implementation pending)
// @Tags Registration
// @Accept json
// @Produce json
// @Param request body CompleteRegistrationRequest true "Complete registration request"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/registration/register [post]
func (h *RegistrationHandler) Register(c *gin.Context) {
	var req CompleteRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	// First, validate the complete registration
	result, err := h.validationService.ValidateCompleteRegistration(ctx, &tenantServices.RegistrationRequest{
		OrganizationName: req.OrganizationName,
		OrganizationSlug: req.OrganizationSlug,
		AdminEmail:       req.AdminEmail,
		PlanType:         req.PlanType,
		AgreeToTerms:     req.AgreeToTerms,
		AgreeToPrivacy:   req.AgreeToPrivacy,
	})
	if err != nil {
		h.logger.Error("Validation failed during registration",
			domain.Field{Key: "organization_name", Value: req.OrganizationName},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Registration validation failed", err)
		return
	}

	if !result.Valid || !result.Available {
		h.logger.Warn("Registration rejected - validation failed",
			domain.Field{Key: "organization_name", Value: req.OrganizationName},
			domain.Field{Key: "admin_email", Value: req.AdminEmail},
			domain.Field{Key: "errors", Value: result.Errors})

		validationErrors := map[string]interface{}{
			"errors":      result.Errors,
			"suggestions": result.Suggestions,
		}
		presentation.ValidationErrorResponse(c, validationErrors)
		return
	}

	// Start the self-service registration process
	registrationReq := &tenantServices.SelfServiceRegistrationRequest{
		OrganizationName:  req.OrganizationName,
		OrganizationSlug:  req.OrganizationSlug,
		AdminFirstName:    req.AdminFirstName,
		AdminLastName:     req.AdminLastName,
		AdminEmail:        req.AdminEmail,
		AdminPassword:     req.AdminPassword,
		PlanType:          req.PlanType,
		TemplateType:      "real-estate", // Default template
		BillingPeriod:     "monthly",     // Default billing period
		TimeZone:          "America/New_York", // Default timezone
		PreferredLanguage: "en",          // Default language
		Country:           "US",          // Default country
		AgreeToTerms:      req.AgreeToTerms,
		AgreeToPrivacy:    req.AgreeToPrivacy,
		IPAddress:         c.ClientIP(),
		UserAgent:         c.Request.UserAgent(),
	}

	registrationResp, err := h.registrationService.StartRegistration(ctx, registrationReq)
	if err != nil {
		h.logger.Error("Failed to start registration",
			domain.Field{Key: "organization_name", Value: req.OrganizationName},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to start registration", err)
		return
	}

	h.logger.Info("Registration started successfully",
		domain.Field{Key: "registration_id", Value: registrationResp.RegistrationID},
		domain.Field{Key: "organization_name", Value: req.OrganizationName},
		domain.Field{Key: "admin_email", Value: req.AdminEmail})

	// Return 202 Accepted with registration ID for status tracking
	presentation.SendSuccessResponse(c, http.StatusAccepted, registrationResp.Message, RegistrationResponse{
		TenantID:       registrationResp.RegistrationID,
		OrganizationID: registrationResp.RegistrationID,
		AdminUserID:    registrationResp.RegistrationID,
		NextSteps:      "Complete registration flow will be implemented in Phase 4.3",
	})
}

// GetRegistrationStatus retrieves the status of a registration by ID
// @Summary Get registration status
// @Description Get the current status of a self-service registration
// @Tags Registration
// @Produce json
// @Param id path string true "Registration ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/registration/status/{id} [get]
func (h *RegistrationHandler) GetRegistrationStatus(c *gin.Context) {
	registrationIDStr := c.Param("id")
	if registrationIDStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Registration ID is required", nil)
		return
	}

	registrationID, err := domain.ParseID(registrationIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid registration ID format", err)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	status, err := h.registrationService.GetRegistrationStatus(ctx, registrationID)
	if err != nil {
		h.logger.Error("Failed to get registration status",
			domain.Field{Key: "registration_id", Value: registrationIDStr},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusNotFound, "Registration not found", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Registration status retrieved", status)
}

// GetAvailablePlans returns the available subscription plans
// @Summary Get available plans
// @Description Get list of available subscription plans for registration
// @Tags Registration
// @Produce json
// @Success 200 {object} presentation.SuccessResponse
// @Router /api/v1/registration/plans [get]
func (h *RegistrationHandler) GetAvailablePlans(c *gin.Context) {
	plans := []map[string]interface{}{
		{
			"id":          "starter",
			"name":        "Starter",
			"description": "Perfect for small agencies getting started",
			"price":       "$49/month",
			"features": []string{
				"Up to 50 properties",
				"4 user accounts",
				"Basic reporting",
				"Email support",
			},
			"roles": []string{"agency_admin", "agent", "owner", "renter"},
		},
		{
			"id":          "professional",
			"name":        "Professional",
			"description": "For growing agencies with advanced needs",
			"price":       "$149/month",
			"features": []string{
				"Up to 500 properties",
				"15 user accounts",
				"Advanced reporting & analytics",
				"Priority support",
				"Custom integrations",
			},
			"roles": []string{"agency_admin", "agency_manager", "agent", "finance_manager", "owner", "vendor", "renter"},
		},
		{
			"id":          "enterprise",
			"name":        "Enterprise",
			"description": "For large organizations with complex requirements",
			"price":       "Custom pricing",
			"features": []string{
				"Unlimited properties",
				"Unlimited users",
				"Custom workflows",
				"Dedicated support",
				"Advanced security",
				"API access",
			},
			"roles": []string{
				"agency_admin", "agency_manager", "office_manager", "team_leader",
				"agent", "senior_agent", "finance_manager", "accountant",
				"compliance_officer", "owner", "vendor", "renter",
			},
		},
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Available subscription plans", plans)
}

// ActivateAccount handles account activation via activation code
// @Summary Activate account
// @Description Activate a newly registered account using the activation code from email
// @Tags Registration
// @Accept json
// @Produce json
// @Param code query string true "Activation code from email"
// @Param id query string true "Registration ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 410 {object} presentation.APIErrorResponse "Activation code expired"
// @Router /api/v1/registration/activate [get]
func (h *RegistrationHandler) ActivateAccount(c *gin.Context) {
	activationCode := c.Query("code")
	registrationIDStr := c.Query("id")

	if activationCode == "" || registrationIDStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Activation code and registration ID are required", nil)
		return
	}

	registrationID, err := domain.ParseID(registrationIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid registration ID format", err)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	err = h.registrationService.ActivateAccount(ctx, activationCode, registrationID)
	if err != nil {
		h.logger.Error("Failed to activate account",
			domain.Field{Key: "registration_id", Value: registrationIDStr},
			domain.Field{Key: "error", Value: err.Error()})

		// Check if it's an expiration error
		if err.Error() == "activation code has expired" {
			presentation.SendErrorResponse(c, http.StatusGone, "Activation code has expired", err)
			return
		}

		// Check if it's an invalid code error
		if err.Error() == "invalid activation code" {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid activation code", err)
			return
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to activate account", err)
		return
	}

	h.logger.Info("Account activated successfully",
		domain.Field{Key: "registration_id", Value: registrationIDStr})

	presentation.SendSuccessResponse(c, http.StatusOK, "Account activated successfully. You can now log in.", map[string]interface{}{
		"registration_id": registrationIDStr,
		"activated":       true,
	})
}

// ResendActivationEmail resends the activation email
// @Summary Resend activation email
// @Description Resend the activation email for a registration
// @Tags Registration
// @Produce json
// @Param id path string true "Registration ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 410 {object} presentation.APIErrorResponse "Activation expired"
// @Router /api/v1/registration/resend/{id} [post]
func (h *RegistrationHandler) ResendActivationEmail(c *gin.Context) {
	registrationIDStr := c.Param("id")
	if registrationIDStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Registration ID is required", nil)
		return
	}

	registrationID, err := domain.ParseID(registrationIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid registration ID format", err)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	err = h.registrationService.ResendActivationEmail(ctx, registrationID)
	if err != nil {
		h.logger.Error("Failed to resend activation email",
			domain.Field{Key: "registration_id", Value: registrationIDStr},
			domain.Field{Key: "error", Value: err.Error()})

		// Check if it's an expiration error
		if err.Error() == "activation code has expired, please register again" {
			presentation.SendErrorResponse(c, http.StatusGone, "Activation has expired, please register again", err)
			return
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resend activation email", err)
		return
	}

	h.logger.Info("Activation email resent successfully",
		domain.Field{Key: "registration_id", Value: registrationIDStr})

	presentation.SendSuccessResponse(c, http.StatusOK, "Activation email sent successfully", map[string]interface{}{
		"registration_id": registrationIDStr,
		"email_sent":      true,
	})
}