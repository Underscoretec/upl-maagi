package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// VerifyTenant marks a renter profile as verified
// @Summary Verify tenant
// @Description Mark a renter profile as verified
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Param verify body services.VerifyRenterRequest true "Verification notes"
// @Success 200 {object} services.RenterProfileResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/verify [post]
func (h *RenterProfileHandler) VerifyTenant(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	var req services.VerifyRenterRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.VerifyRenter(c.Request.Context(), profileID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to verify renter"

		switch err {
		case services.ErrRenterProfileNotFound:
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		case services.ErrRenterProfileAlreadyVerified:
			statusCode = http.StatusConflict
			message = "Renter profile is already verified"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// RejectTenant marks a renter profile as rejected
// @Summary Reject tenant
// @Description Mark a renter profile as rejected
// @Tags Renter Profiles
// @Accept json
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Param reject body services.RejectRenterRequest true "Rejection reason"
// @Success 200 {object} services.RenterProfileResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/reject [post]
func (h *RenterProfileHandler) RejectTenant(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	var req services.RejectRenterRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.RejectRenter(c.Request.Context(), profileID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to reject renter"

		if err == services.ErrRenterProfileNotFound {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetPendingVerification retrieves renter profiles pending verification
// @Summary Get pending verification profiles
// @Description Get all renter profiles pending verification
// @Tags Renter Profiles
// @Produce json
// @Success 200 {object} services.RenterProfilesResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/pending-verification [get]
func (h *RenterProfileHandler) GetPendingVerification(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.GetPendingVerification(c.Request.Context(), tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get pending verification profiles", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetVerifiedTenants retrieves verified renter profiles
// @Summary Get verified renter profiles
// @Description Get all verified renter profiles
// @Tags Renter Profiles
// @Produce json
// @Success 200 {object} services.RenterProfilesResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/verified [get]
func (h *RenterProfileHandler) GetVerifiedTenants(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.GetVerifiedTenants(c.Request.Context(), tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get verified renter profiles", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// VerifyTenantForLease verifies if a tenant is qualified for a specific lease
// @Summary Verify tenant for lease
// @Description Check if a tenant is qualified for a specific lease amount
// @Tags Renter Profiles
// @Produce json
// @Param id path string true "Renter Profile ID"
// @Param monthly_rent query int true "Monthly rent amount in minor currency units"
// @Param currency query string false "Currency code" default("XOF")
// @Success 200 {object} services.TenantVerificationResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{id}/verify-for-lease [get]
func (h *RenterProfileHandler) VerifyTenantForLease(c *gin.Context) {
	profileID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter profile ID", err)
		return
	}

	monthlyRentStr := c.Query("monthly_rent")
	if monthlyRentStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "monthly_rent parameter is required", nil)
		return
	}

	monthlyRentAmount, err := strconv.ParseInt(monthlyRentStr, 10, 64)
	if err != nil || monthlyRentAmount <= 0 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid monthly_rent amount", nil)
		return
	}

	currency := c.DefaultQuery("currency", "XOF")

	monthlyRent := domain.Money{
		Amount:   monthlyRentAmount,
		Currency: currency,
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	response, err := h.renterProfileService.VerifyTenantForLease(c.Request.Context(), profileID, tenantIDParsed, monthlyRent)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to verify tenant for lease"

		if err == services.ErrRenterProfileNotFound {
			statusCode = http.StatusNotFound
			message = "Renter profile not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}
