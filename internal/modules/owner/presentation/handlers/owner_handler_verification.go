package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// VerifyOwner marks an owner's profile verification as verified
// @Summary Verify owner profile
// @Description Mark an owner's profile as verified
// @Tags Owners
// @Produce json
// @Param id path string true "Owner ID"
// @Success 200 {object} presentation.APIResponse{data=services.OwnerResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 401 {object} presentation.APIResponse
// @Failure 404 {object} presentation.APIResponse
// @Router /owners/{id}/verify [post]
func (h *OwnerHandler) VerifyOwner(c *gin.Context) {
	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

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
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.ownerService.VerifyOwner(c.Request.Context(), ownerID, userIDParsed, tenantIDParsed)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, domainErr.Type, domainErr.Message, nil)
			return
		}
		if isNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to verify owner", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner verified successfully", response)
}

// RejectOwner marks an owner's profile verification as rejected
// @Summary Reject owner profile
// @Description Mark an owner's profile verification as rejected
// @Tags Owners
// @Produce json
// @Param id path string true "Owner ID"
// @Success 200 {object} presentation.APIResponse{data=services.OwnerResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 401 {object} presentation.APIResponse
// @Failure 404 {object} presentation.APIResponse
// @Router /owners/{id}/reject [post]
func (h *OwnerHandler) RejectOwner(c *gin.Context) {
	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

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
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.ownerService.RejectOwner(c.Request.Context(), ownerID, userIDParsed, tenantIDParsed)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, domainErr.Type, domainErr.Message, nil)
			return
		}
		if isNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reject owner", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner rejected successfully", response)
}

// VerifyOwnerIdentity marks an owner's government ID as verified
// @Summary Verify owner identity document
// @Description Mark an owner's government ID as verified
// @Tags Owners
// @Produce json
// @Param id path string true "Owner ID"
// @Success 200 {object} presentation.APIResponse{data=services.OwnerResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 401 {object} presentation.APIResponse
// @Failure 404 {object} presentation.APIResponse
// @Router /owners/{id}/identity/verify [post]
func (h *OwnerHandler) VerifyOwnerIdentity(c *gin.Context) {
	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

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
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.ownerService.VerifyOwnerIdentity(c.Request.Context(), ownerID, userIDParsed, tenantIDParsed)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, domainErr.Type, domainErr.Message, nil)
			return
		}
		if isNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to verify owner identity", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner identity verified successfully", response)
}

// RejectOwnerIdentity marks an owner's government ID as rejected
// @Summary Reject owner identity document
// @Description Mark an owner's government ID as rejected
// @Tags Owners
// @Produce json
// @Param id path string true "Owner ID"
// @Success 200 {object} presentation.APIResponse{data=services.OwnerResponse}
// @Failure 400 {object} presentation.APIResponse
// @Failure 401 {object} presentation.APIResponse
// @Failure 404 {object} presentation.APIResponse
// @Router /owners/{id}/identity/reject [post]
func (h *OwnerHandler) RejectOwnerIdentity(c *gin.Context) {
	ownerID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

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
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.ownerService.RejectOwnerIdentity(c.Request.Context(), ownerID, userIDParsed, tenantIDParsed)
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, domainErr.Type, domainErr.Message, nil)
			return
		}
		if isNotFoundError(err) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reject owner identity", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner identity rejected successfully", response)
}
