package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// RenterIdentityHandler handles renter identity-related endpoints
type RenterIdentityHandler struct {
	renterProfileService      *services.RenterProfileService
	renterSensitiveDataService *services.RenterSensitiveDataService
}

// NewRenterIdentityHandler creates a new renter identity handler
func NewRenterIdentityHandler(
	renterProfileService *services.RenterProfileService,
	renterSensitiveDataService *services.RenterSensitiveDataService,
) *RenterIdentityHandler {
	return &RenterIdentityHandler{
		renterProfileService:       renterProfileService,
		renterSensitiveDataService: renterSensitiveDataService,
	}
}

// GetRenterIdentityMasked retrieves masked identity data for a renter profile
// @Summary Get masked renter identity
// @Description Get renter identity data with sensitive fields masked
// @Tags Renter Profiles
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Success 200 {object} rentalDomain.RenterIdentityMaskedResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/identity [get]
func (h *RenterIdentityHandler) GetRenterIdentityMasked(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", err)
		return
	}

	userRoles := getUserRolesFromContext(c)

	// Get the renter profile
	profile, err := h.renterProfileService.GetRenterProfileEntity(c.Request.Context(), profileID, tenantID)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to retrieve renter profile"

		if err == services.ErrRenterProfileNotFound {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	// Build access context
	accessCtx := services.RenterSensitiveDataAccessContext{
		TenantID:    tenantID,
		UserID:      userID,
		UserRoles:   userRoles,
		AccessLevel: services.RenterAccessLevelMasked,
	}

	// Get masked identity data
	response := h.renterSensitiveDataService.GetRenterIdentityMasked(c.Request.Context(), accessCtx, profile)

	presentation.SendSuccessResponse(c, http.StatusOK, "Masked identity data retrieved successfully", response)
}

// GetRenterIdentityFull retrieves full unmasked identity data for a renter profile
// @Summary Get full renter identity
// @Description Get renter identity data with full unmasked sensitive fields (requires elevated permissions)
// @Tags Renter Profiles
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Success 200 {object} rentalDomain.RenterIdentityFullResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse "Access denied - insufficient permissions"
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/identity/full [get]
func (h *RenterIdentityHandler) GetRenterIdentityFull(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", err)
		return
	}

	userRoles := getUserRolesFromContext(c)

	// Get the renter profile
	profile, err := h.renterProfileService.GetRenterProfileEntity(c.Request.Context(), profileID, tenantID)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to retrieve renter profile"

		if err == services.ErrRenterProfileNotFound {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	// Build access context
	accessCtx := services.RenterSensitiveDataAccessContext{
		TenantID:    tenantID,
		UserID:      userID,
		UserRoles:   userRoles,
		AccessLevel: services.RenterAccessLevelFull,
	}

	// Get full identity data (will check permissions internally)
	response, err := h.renterSensitiveDataService.GetRenterIdentityFull(c.Request.Context(), accessCtx, profile)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to retrieve full identity data"

		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			if domainErr.Type == "ACCESS_DENIED" {
				statusCode = http.StatusForbidden
				message = domainErr.Message
			}
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Full identity data retrieved successfully", response)
}

// UpdateRenterIdentity updates renter identity data
// @Summary Update renter identity
// @Description Update renter identity data including encrypted fields
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Param identity body services.UpdateRenterIdentityRequest true "Identity data"
// @Success 200 {object} rentalDomain.RenterIdentityMaskedResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/identity [put]
func (h *RenterIdentityHandler) UpdateRenterIdentity(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	var req services.UpdateRenterIdentityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", err)
		return
	}

	userRoles := getUserRolesFromContext(c)

	// Get the renter profile
	profile, err := h.renterProfileService.GetRenterProfileEntity(c.Request.Context(), profileID, tenantID)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to retrieve renter profile"

		if err == services.ErrRenterProfileNotFound {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	// Build access context
	accessCtx := services.RenterSensitiveDataAccessContext{
		TenantID:    tenantID,
		UserID:      userID,
		UserRoles:   userRoles,
		AccessLevel: services.RenterAccessLevelFull,
	}

	// Update identity data
	if err := h.renterSensitiveDataService.UpdateRenterIdentity(c.Request.Context(), accessCtx, profile, &req); err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to update identity data"

		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			if domainErr.Type == "ACCESS_DENIED" {
				statusCode = http.StatusForbidden
				message = domainErr.Message
			}
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	// Save the updated profile
	if err := h.renterProfileService.SaveRenterProfileEntity(c.Request.Context(), profile, tenantID); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to save profile", err)
		return
	}

	// Return masked response
	maskedResponse := h.renterSensitiveDataService.GetRenterIdentityMasked(c.Request.Context(), accessCtx, profile)
	presentation.SendSuccessResponse(c, http.StatusOK, "Identity data updated successfully", maskedResponse)
}

// VerifyRenterIdentity verifies a renter's identity document
// @Summary Verify renter identity
// @Description Mark a renter's identity document as verified
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Success 200 {object} rentalDomain.RenterIdentityMaskedResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/identity/verify [post]
func (h *RenterIdentityHandler) VerifyRenterIdentity(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", err)
		return
	}

	userRoles := getUserRolesFromContext(c)

	// Get the renter profile
	profile, err := h.renterProfileService.GetRenterProfileEntity(c.Request.Context(), profileID, tenantID)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to retrieve renter profile"

		if err == services.ErrRenterProfileNotFound {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	// Build access context
	accessCtx := services.RenterSensitiveDataAccessContext{
		TenantID:  tenantID,
		UserID:    userID,
		UserRoles: userRoles,
	}

	// Verify identity
	if err := h.renterSensitiveDataService.VerifyRenterIdentity(c.Request.Context(), accessCtx, profile); err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to verify identity"

		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			if domainErr.Type == "ACCESS_DENIED" {
				statusCode = http.StatusForbidden
				message = domainErr.Message
			}
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	// Save the updated profile
	if err := h.renterProfileService.SaveRenterProfileEntity(c.Request.Context(), profile, tenantID); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to save profile", err)
		return
	}

	// Return masked response
	maskedResponse := h.renterSensitiveDataService.GetRenterIdentityMasked(c.Request.Context(), accessCtx, profile)
	presentation.SendSuccessResponse(c, http.StatusOK, "Identity verified successfully", maskedResponse)
}

// RejectRenterIdentity rejects a renter's identity document
// @Summary Reject renter identity
// @Description Mark a renter's identity document as rejected
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Param request body services.RenterIdentityVerificationRequest true "Rejection reason"
// @Success 200 {object} rentalDomain.RenterIdentityMaskedResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/identity/reject [post]
func (h *RenterIdentityHandler) RejectRenterIdentity(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	var req services.RenterIdentityVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	if req.Reason == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Rejection reason is required", nil)
		return
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", err)
		return
	}

	userRoles := getUserRolesFromContext(c)

	// Get the renter profile
	profile, err := h.renterProfileService.GetRenterProfileEntity(c.Request.Context(), profileID, tenantID)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to retrieve renter profile"

		if err == services.ErrRenterProfileNotFound {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	// Build access context
	accessCtx := services.RenterSensitiveDataAccessContext{
		TenantID:  tenantID,
		UserID:    userID,
		UserRoles: userRoles,
	}

	// Reject identity
	if err := h.renterSensitiveDataService.RejectRenterIdentity(c.Request.Context(), accessCtx, profile, req.Reason); err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to reject identity"

		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			if domainErr.Type == "ACCESS_DENIED" {
				statusCode = http.StatusForbidden
				message = domainErr.Message
			}
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	// Save the updated profile
	if err := h.renterProfileService.SaveRenterProfileEntity(c.Request.Context(), profile, tenantID); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to save profile", err)
		return
	}

	// Return masked response
	maskedResponse := h.renterSensitiveDataService.GetRenterIdentityMasked(c.Request.Context(), accessCtx, profile)
	presentation.SendSuccessResponse(c, http.StatusOK, "Identity rejected successfully", maskedResponse)
}

// Helper function to get user roles from context
func getUserRolesFromContext(c *gin.Context) []string {
	userRolesVal, _ := c.Get("user_roles")
	var userRoles []string
	if ur, ok := userRolesVal.([]string); ok {
		userRoles = ur
	} else if urIface, ok := userRolesVal.([]interface{}); ok {
		userRoles = make([]string, len(urIface))
		for i, r := range urIface {
			if s, ok := r.(string); ok {
				userRoles[i] = s
			}
		}
	}
	return userRoles
}

// Ensure unused import is used
var _ = rentalDomain.RenterIdentityMaskedResponse{}
