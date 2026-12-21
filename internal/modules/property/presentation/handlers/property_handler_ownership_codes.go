package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/property/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// TransferOwnership transfers property ownership
// @Summary Transfer property ownership
// @Description Transfer ownership of a property to another owner
// @Tags Properties
// @Accept json
// @Produce json
// @Param id path string true "Property ID"
// @Param request body object{new_owner_id=string,reason=string} true "Transfer request"
// @Success 200 {object} services.PropertyResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/{id}/transfer [patch]
func (h *PropertyHandler) TransferOwnership(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	var req struct {
		NewOwnerID string `json:"new_owner_id" binding:"required"`
		Reason     string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	newOwnerID, err := domain.ParseID(req.NewOwnerID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid new owner ID", err)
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
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.propertyService.TransferOwnership(c.Request.Context(), propertyID, newOwnerID, req.Reason, userIDParsed, tenantIDParsed)
	if err != nil {
		if err == services.ErrPropertyNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		if err == services.ErrUnauthorizedAccess {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to transfer ownership", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Ownership transferred successfully", response)
}

// GetPropertyOwnerStats returns statistics for a property owner
// @Summary Get property owner statistics
// @Description Get statistics for a specific property owner
// @Tags Properties
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/owner/{owner_id}/stats [get]
func (h *PropertyHandler) GetPropertyOwnerStats(c *gin.Context) {
	ownerID, err := domain.ParseID(c.Param("owner_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	// Get tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	stats, err := h.propertyService.GetPropertyOwnerStats(c.Request.Context(), ownerID, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get owner statistics", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner statistics retrieved successfully", stats)
}

// propertyStatusCounter is implemented by services that can report tenant-wide
// status counts. Kept separate from PropertyServiceInterface so the gRPC
// bridge/client implementations are unaffected.
type propertyStatusCounter interface {
	GetPropertyStatusCounts(ctx context.Context, tenantID domain.ID) (*services.PropertyStatusCounts, error)
}

// GetPropertyStats returns tenant-wide property counts by status
// @Summary Get property status counts
// @Description Tenant-wide property totals and per-status counts (independent of list pagination)
// @Tags Properties
// @Produce json
// @Success 200 {object} services.PropertyStatusCounts
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Failure 501 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/stats [get]
func (h *PropertyHandler) GetPropertyStats(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	counter, ok := h.propertyService.(propertyStatusCounter)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Property statistics not supported", nil)
		return
	}

	stats, err := counter.GetPropertyStatusCounts(c.Request.Context(), tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get property statistics", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Property statistics retrieved successfully", stats)
}

// ValidatePropertyCode validates a property code format and checksum
// @Summary Validate property code
// @Description Validates a property code format and checksum without looking up the property
// @Tags Property Codes
// @Accept json
// @Produce json
// @Param code path string true "Property code to validate"
// @Success 200 {object} services.PropertyCodeValidationResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /properties/codes/{code}/validate [get]
func (h *PropertyHandler) ValidatePropertyCode(c *gin.Context) {
	propertyCode := c.Param("code")
	if propertyCode == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Property code is required", nil)
		return
	}

	response, err := h.propertyService.ValidatePropertyCode(c.Request.Context(), propertyCode)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to validate property code", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property code validation completed", response)
}

// FindPropertyByCode finds a property by its property code
// @Summary Find property by code
// @Description Retrieves property details using a property code
// @Tags Property Codes
// @Accept json
// @Produce json
// @Param code path string true "Property code"
// @Success 200 {object} services.PropertyResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /properties/codes/{code} [get]
func (h *PropertyHandler) FindPropertyByCode(c *gin.Context) {
	propertyCode := c.Param("code")
	if propertyCode == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Property code is required", nil)
		return
	}

	response, err := h.propertyService.FindPropertyByCode(c.Request.Context(), propertyCode)
	if err != nil {
		if err == services.ErrPropertyNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to find property by code", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property found", response)
}

// GeneratePropertyCode generates a new property code for an existing property
// @Summary Generate property code
// @Description Generates a new property code for an existing property
// @Tags Property Codes
// @Accept json
// @Produce json
// @Param property_id path string true "Property ID"
// @Success 200 {object} services.PropertyCodeResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/{property_id}/generate-code [post]
func (h *PropertyHandler) GeneratePropertyCode(c *gin.Context) {
	propertyIDStr := c.Param("id")
	propertyID, err := domain.ParseID(propertyIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	// Get tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.propertyService.GeneratePropertyCode(c.Request.Context(), tenantIDParsed, propertyID)
	if err != nil {
		if err == services.ErrPropertyNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate property code", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property code generated successfully", response)
}

// GetPropertyCodeFormats returns supported property code formats and capacity information
// @Summary Get property code formats
// @Description Returns information about supported property code formats and their capacity
// @Tags Property Codes
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /properties/codes/formats [get]
func (h *PropertyHandler) GetPropertyCodeFormats(c *gin.Context) {
	formats := map[string]interface{}{
		"supported_versions": []int{1, 2},
		"current_version":    2,
		"formats": map[string]interface{}{
			"v1": map[string]interface{}{
				"pattern":     "ABC-1X2Z",
				"length":      8,
				"description": "Legacy format with 3-char tenant prefix and 4-char property suffix",
				"example":     "MAG-7K9P",
			},
			"v2": map[string]interface{}{
				"pattern":     "ABC12-XY345-K",
				"length":      13,
				"description": "Enhanced format with checksum validation",
				"example":     "MAG01-7K9P2-X",
				"features":    []string{"checksum", "collision_detection", "higher_capacity"},
			},
		},
		"capacity": map[string]interface{}{
			"v1": map[string]interface{}{
				"tenants":               32768,       // 32^3
				"properties_per_tenant": 1048576,     // 32^4
				"total_combinations":    34359738368, // 32^7
			},
			"v2": map[string]interface{}{
				"tenants":               33554432,      // 32^5
				"properties_per_tenant": 33554432,      // 32^5
				"total_combinations":    1073741824000, // 32^10
			},
		},
		"charset":        "ABCDEFGHJKLMNPQRSTUVWXYZ23456789",
		"excluded_chars": []string{"0", "O", "1", "I", "L"},
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property code formats retrieved", formats)
}
