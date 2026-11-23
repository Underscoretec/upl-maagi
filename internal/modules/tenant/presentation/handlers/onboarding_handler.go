package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"maagi/internal/modules/tenant/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// OnboardingServiceInterface defines the methods used by the handler from OnboardingService
type OnboardingServiceInterface interface {
	SaveSetupPreferences(ctx context.Context, tenantID domain.ID, prefs services.SetupPreferences) error
	GetOnboardingState(ctx context.Context, tenantID domain.ID) (*services.OnboardingStatusResponse, error)
	UpdateAgencyBasics(ctx context.Context, tenantID domain.ID, basics services.AgencyBasics) error
	SelectSubscriptionPlan(ctx context.Context, tenantID domain.ID, planID string) error
	CompleteOnboarding(ctx context.Context, tenantID domain.ID) error
}

// OnboardingProgressServiceInterface defines the methods used by the handler from OnboardingProgressService
type OnboardingProgressServiceInterface interface {
	UpdateTeamSize(ctx context.Context, userID, tenantID domain.ID, teamSize userDomain.TeamSize) error
}

// OnboardingResponse represents a standardized onboarding response
type OnboardingResponse struct {
	TenantID        string                            `json:"tenant_id"`
	OnboardingState *services.OnboardingStatusResponse `json:"onboarding_state,omitempty"`
}

// SubscriptionResponse represents a subscription selection response
type SubscriptionResponse struct {
	TenantID        string                            `json:"tenant_id"`
	PlanID          string                            `json:"plan_id"`
	OnboardingState *services.OnboardingStatusResponse `json:"onboarding_state,omitempty"`
}

// CompletionResponse represents an onboarding completion response
type CompletionResponse struct {
	TenantID        string                            `json:"tenant_id"`
	Status          string                            `json:"status"`
	OnboardingState *services.OnboardingStatusResponse `json:"onboarding_state,omitempty"`
}

// OnboardingHandler handles HTTP requests for tenant onboarding operations
type OnboardingHandler struct {
	onboardingService         OnboardingServiceInterface
	onboardingProgressService OnboardingProgressServiceInterface
	logger                    domain.Logger
}

// NewOnboardingHandler creates a new onboarding handler
func NewOnboardingHandler(
	onboardingService OnboardingServiceInterface,
	onboardingProgressService OnboardingProgressServiceInterface,
	logger domain.Logger,
) *OnboardingHandler {
	return &OnboardingHandler{
		onboardingService:         onboardingService,
		onboardingProgressService: onboardingProgressService,
		logger:                    logger,
	}
}

// SaveSetupPreferences handles PUT /api/v1/tenants/current/setup-preferences
func (h *OnboardingHandler) SaveSetupPreferences(c *gin.Context) {
	// CRITICAL: Get tenant_id from JWT context (tenant isolation)
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	// Get user_id from JWT context (needed for onboarding progress update)
	userIDValue, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in context", nil)
		return
	}

	userID, ok := userIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid user ID type", nil)
		return
	}

	var req services.SetupPreferences
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate setup preferences
	if req.SetupType != "guided" && req.SetupType != "quick" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid setup type. Must be 'guided' or 'quick'", nil)
		return
	}

	if req.PreferredLanguage != "" && req.PreferredLanguage != "en" && req.PreferredLanguage != "fr" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid language. Must be 'en' or 'fr'", nil)
		return
	}

	// Save setup preferences
	if err := h.onboardingService.SaveSetupPreferences(c.Request.Context(), tenantID, req); err != nil {
		h.handleError(c, err)
		return
	}

	// Update team size in onboarding progress if provided
	if req.TeamSize > 0 {
		// Convert TeamSize int to domain TeamSize enum
		var teamSize userDomain.TeamSize
		if req.TeamSize == 1 {
			teamSize = userDomain.TeamSizeSolo
		} else if req.TeamSize >= 2 && req.TeamSize <= 10 {
			teamSize = userDomain.TeamSizeSmall
		} else {
			teamSize = userDomain.TeamSizeLarge
		}

		// Update onboarding progress team size
		if err := h.onboardingProgressService.UpdateTeamSize(c.Request.Context(), userID, tenantID, teamSize); err != nil {
			h.logger.Error("Failed to update onboarding progress team size",
				domain.Field{Key: "user_id", Value: userID.String()},
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "team_size", Value: teamSize},
				domain.Field{Key: "error", Value: err.Error()})
			// Don't fail the request, just log the error
		}
	}

	// Get updated onboarding state
	state, err := h.onboardingService.GetOnboardingState(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get onboarding state after saving preferences",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail the request, just return success
		presentation.SendSuccessResponse(c, http.StatusOK,
			"Setup preferences saved successfully",
			OnboardingResponse{
				TenantID: tenantID.String(),
			})
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Setup preferences saved successfully",
		OnboardingResponse{
			TenantID:        tenantID.String(),
			OnboardingState: state,
		})
}

// UpdateAgencyBasics handles PUT /api/v1/tenants/current/basics
func (h *OnboardingHandler) UpdateAgencyBasics(c *gin.Context) {
	// CRITICAL: Get tenant_id from JWT context (tenant isolation)
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	var req services.AgencyBasics
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate required fields
	if req.AgencyName == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Agency name is required", nil)
		return
	}

	if req.LegalName == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Legal name is required", nil)
		return
	}

	if req.Email == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Email is required", nil)
		return
	}

	// Update agency basics
	if err := h.onboardingService.UpdateAgencyBasics(c.Request.Context(), tenantID, req); err != nil {
		h.handleError(c, err)
		return
	}

	// Get updated onboarding state
	state, err := h.onboardingService.GetOnboardingState(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get onboarding state after updating basics",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail the request, just return success
		presentation.SendSuccessResponse(c, http.StatusOK,
			"Agency basics updated successfully",
			OnboardingResponse{
				TenantID: tenantID.String(),
			})
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Agency basics updated successfully",
		OnboardingResponse{
			TenantID:        tenantID.String(),
			OnboardingState: state,
		})
}

// SelectSubscriptionPlan handles PUT /api/v1/tenants/current/subscription
func (h *OnboardingHandler) SelectSubscriptionPlan(c *gin.Context) {
	// CRITICAL: Get tenant_id from JWT context (tenant isolation)
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	type SubscriptionRequest struct {
		PlanID string `json:"plan_id" binding:"required"`
	}

	var req SubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate plan ID
	validPlans := []string{"starter", "professional", "enterprise"}
	isValid := false
	for _, plan := range validPlans {
		if req.PlanID == plan {
			isValid = true
			break
		}
	}

	if !isValid {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid plan ID. Must be 'starter', 'professional', or 'enterprise'", nil)
		return
	}

	// Select subscription plan
	if err := h.onboardingService.SelectSubscriptionPlan(c.Request.Context(), tenantID, req.PlanID); err != nil {
		h.handleError(c, err)
		return
	}

	// Get updated onboarding state
	state, err := h.onboardingService.GetOnboardingState(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get onboarding state after selecting plan",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail the request, just return success
		presentation.SendSuccessResponse(c, http.StatusOK,
			"Subscription plan selected successfully",
			SubscriptionResponse{
				TenantID: tenantID.String(),
				PlanID:   req.PlanID,
			})
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Subscription plan selected successfully",
		SubscriptionResponse{
			TenantID:        tenantID.String(),
			PlanID:          req.PlanID,
			OnboardingState: state,
		})
}

// GetOnboardingState handles GET /api/v1/tenants/current/onboarding-state
func (h *OnboardingHandler) GetOnboardingState(c *gin.Context) {
	// CRITICAL: Get tenant_id from JWT context (tenant isolation)
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	// Get onboarding state
	state, err := h.onboardingService.GetOnboardingState(c.Request.Context(), tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Onboarding state retrieved successfully", state)
}

// CompleteOnboarding handles POST /api/v1/tenants/current/complete-onboarding
func (h *OnboardingHandler) CompleteOnboarding(c *gin.Context) {
	// CRITICAL: Get tenant_id from JWT context (tenant isolation)
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return
	}

	tenantID, ok := tenantIDValue.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return
	}

	// Complete onboarding
	if err := h.onboardingService.CompleteOnboarding(c.Request.Context(), tenantID); err != nil {
		h.handleError(c, err)
		return
	}

	// Get final onboarding state
	state, err := h.onboardingService.GetOnboardingState(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get onboarding state after completion",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail the request, just return success
		presentation.SendSuccessResponse(c, http.StatusOK,
			"Onboarding completed successfully",
			CompletionResponse{
				TenantID: tenantID.String(),
				Status:   "completed",
			})
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Onboarding completed successfully",
		CompletionResponse{
			TenantID:        tenantID.String(),
			Status:          "completed",
			OnboardingState: state,
		})
}

// handleError handles errors and sends appropriate HTTP responses
func (h *OnboardingHandler) handleError(c *gin.Context, err error) {
	switch err.(type) {
	case *domain.ValidationError:
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
	case *domain.NotFoundError:
		presentation.SendErrorResponse(c, http.StatusNotFound, err.Error(), err)
	case *domain.BusinessLogicError:
		presentation.SendErrorResponse(c, http.StatusUnprocessableEntity, err.Error(), err)
	case *domain.AuthorizationError:
		presentation.SendErrorResponse(c, http.StatusForbidden, err.Error(), err)
	default:
		h.logger.Error("Unexpected error in onboarding handler",
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "An unexpected error occurred", err)
	}
}
