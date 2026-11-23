package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/user/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// OnboardingProgressHandler handles HTTP requests for onboarding progress
type OnboardingProgressHandler struct {
	progressService *services.OnboardingProgressService
}

// NewOnboardingProgressHandler creates a new onboarding progress handler
func NewOnboardingProgressHandler(progressService *services.OnboardingProgressService) *OnboardingProgressHandler {
	return &OnboardingProgressHandler{
		progressService: progressService,
	}
}

// Helper function to extract and parse user_id and tenant_id from context
func (h *OnboardingProgressHandler) getUserAndTenantIDs(c *gin.Context) (domain.ID, domain.ID, error) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		return domain.ID{}, domain.ID{}, domain.NewValidationError("user_id", "User not authenticated")
	}

	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		return domain.ID{}, domain.ID{}, domain.NewValidationError("tenant_id", "Tenant not identified")
	}

	// Auth middleware stores domain.ID directly in context, not strings
	userID, ok := userIDVal.(domain.ID)
	if !ok {
		return domain.ID{}, domain.ID{}, domain.NewValidationError("user_id", "Invalid user ID type")
	}

	tenantID, ok := tenantIDVal.(domain.ID)
	if !ok {
		return domain.ID{}, domain.ID{}, domain.NewValidationError("tenant_id", "Invalid tenant ID type")
	}

	return userID, tenantID, nil
}

// GetOnboardingProgress handles GET /api/v1/users/me/onboarding-progress
func (h *OnboardingProgressHandler) GetOnboardingProgress(c *gin.Context) {
	userID, tenantID, err := h.getUserAndTenantIDs(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	status, err := h.progressService.GetOnboardingStatus(c.Request.Context(), userID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get onboarding progress", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Onboarding progress retrieved successfully", status)
}

// InitializeOnboarding handles POST /api/v1/users/me/onboarding-progress
func (h *OnboardingProgressHandler) InitializeOnboarding(c *gin.Context) {
	userID, tenantID, err := h.getUserAndTenantIDs(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	var req InitializeOnboardingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	progress, err := h.progressService.InitializeOnboarding(
		c.Request.Context(),
		userID,
		tenantID,
		req.TeamSize,
		req.HasMigrationData,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to initialize onboarding", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Onboarding initialized successfully", progress)
}

// UpdateCurrentStep handles PATCH /api/v1/users/me/onboarding-progress/step
func (h *OnboardingProgressHandler) UpdateCurrentStep(c *gin.Context) {
	userID, tenantID, err := h.getUserAndTenantIDs(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	var req UpdateCurrentStepRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	err = h.progressService.UpdateCurrentStep(
		c.Request.Context(),
		userID,
		tenantID,
		req.CurrentStep,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update current step", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Current step updated successfully", nil)
}

// MarkMilestoneComplete handles POST /api/v1/users/me/onboarding-progress/milestones/:milestone
func (h *OnboardingProgressHandler) MarkMilestoneComplete(c *gin.Context) {
	userID, tenantID, err := h.getUserAndTenantIDs(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	milestone := c.Param("milestone")

	err = h.progressService.MarkMilestoneComplete(
		c.Request.Context(),
		userID,
		tenantID,
		milestone,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to mark milestone complete", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Milestone marked as complete", nil)
}

// UpdateMilestones handles PATCH /api/v1/users/me/onboarding-progress/milestones
func (h *OnboardingProgressHandler) UpdateMilestones(c *gin.Context) {
	userID, tenantID, err := h.getUserAndTenantIDs(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	var req UpdateMilestonesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	err = h.progressService.UpdateMilestones(
		c.Request.Context(),
		userID,
		tenantID,
		req.Milestones,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update milestones", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Milestones updated successfully", nil)
}

// DismissOnboarding handles POST /api/v1/users/me/onboarding-progress/dismiss
func (h *OnboardingProgressHandler) DismissOnboarding(c *gin.Context) {
	userID, tenantID, err := h.getUserAndTenantIDs(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	err = h.progressService.DismissOnboarding(
		c.Request.Context(),
		userID,
		tenantID,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to dismiss onboarding", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Onboarding dismissed successfully", nil)
}

// CompleteOnboarding handles POST /api/v1/users/me/onboarding-progress/complete
func (h *OnboardingProgressHandler) CompleteOnboarding(c *gin.Context) {
	userID, tenantID, err := h.getUserAndTenantIDs(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	err = h.progressService.CompleteOnboarding(
		c.Request.Context(),
		userID,
		tenantID,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to complete onboarding", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Onboarding completed successfully", nil)
}

// GetCompletionStats handles GET /api/v1/tenants/current/onboarding-stats
func (h *OnboardingProgressHandler) GetCompletionStats(c *gin.Context) {
	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	// Auth middleware stores domain.ID directly in context, not strings
	tenantID, ok := tenantIDVal.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID type", nil)
		return
	}

	stats, err := h.progressService.GetCompletionStats(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get completion stats", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Completion stats retrieved successfully", stats)
}

// Request DTOs
type InitializeOnboardingRequest struct {
	TeamSize         userDomain.TeamSize `json:"team_size" binding:"required"`
	HasMigrationData bool                `json:"has_migration_data"`
}

type UpdateCurrentStepRequest struct {
	CurrentStep userDomain.OnboardingStep `json:"current_step" binding:"required"`
}

type UpdateMilestonesRequest struct {
	Milestones userDomain.OnboardingMilestones `json:"milestones" binding:"required"`
}
