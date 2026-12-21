package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	ownerServices "maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// GetOwnerHomeDashboard retrieves aggregated dashboard data for the authenticated owner
// GET /api/v1/owners/me/home
func (h *OwnerPortalHandler) GetOwnerHomeDashboard(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	dashboard, err := h.portalService.GetOwnerHomeDashboard(c.Request.Context(), ownerID, tenantID)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get owner home dashboard", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Home dashboard retrieved successfully", dashboard)
}

// GetMyProperties retrieves all properties owned by the authenticated owner
// GET /api/v1/owners/me/properties
func (h *OwnerPortalHandler) GetMyProperties(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	// Parse pagination and filter parameters
	filters := ownerDomain.PropertyFilters{
		Page:   parseIntQuery(c, "page", 1),
		Limit:  parseIntQuery(c, "limit", 20),
		Status: c.DefaultQuery("status", ""),
	}

	// Get owner properties
	request := ownerServices.GetOwnerPropertiesRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters:  filters,
	}

	result, err := h.portalService.GetOwnerProperties(c.Request.Context(), request)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get owner properties", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Properties retrieved successfully",
		result.Properties, result.Total, result.Page, result.Limit)
}

// GetMyAgreements retrieves paginated agreements for the authenticated owner
// @Summary Get owner agreements
// @Description Get paginated list of management agreements with optional filters
// @Tags Owner Portal - Agreements
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Param status query string false "Filter by status: active, pending, expired, terminated"
// @Param property_id query string false "Filter by property ID"
// @Success 200 {object} map[string]interface{} "Agreements retrieved successfully"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/owners/me/agreements [get]
func (h *OwnerPortalHandler) GetMyAgreements(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	// Parse filters
	filters := ownerDomain.PortalAgreementFilters{
		Page:   parseIntQuery(c, "page", 1),
		Limit:  parseIntQuery(c, "limit", 20),
		Status: c.DefaultQuery("status", ""),
	}

	// Parse property_id if provided
	if propIDStr := c.Query("property_id"); propIDStr != "" {
		if propID, err := sharedDomain.ParseID(propIDStr); err == nil {
			filters.PropertyID = &propID
		}
	}

	request := ownerServices.GetOwnerAgreementsRequest{
		OwnerID:  ownerID,
		TenantID: tenantID,
		Filters:  filters,
	}

	result, err := h.portalService.GetOwnerAgreements(c.Request.Context(), request)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve agreements", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Agreements retrieved successfully",
		result.Agreements, result.Total, result.Page, result.Limit)
}

// GetMyAgreementByID retrieves detailed information about a specific agreement
// @Summary Get agreement by ID
// @Description Get detailed information about a specific management agreement
// @Tags Owner Portal - Agreements
// @Accept json
// @Produce json
// @Param id path string true "Agreement ID"
// @Success 200 {object} map[string]interface{} "Agreement retrieved successfully"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "Agreement not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/owners/me/agreements/{id} [get]
func (h *OwnerPortalHandler) GetMyAgreementByID(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusNotFound, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", nil)
		return
	}

	// Parse agreement ID from path
	agreementIDStr := c.Param("id")
	agreementID, err := sharedDomain.ParseID(agreementIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid agreement ID", nil)
		return
	}

	result, err := h.portalService.GetOwnerAgreementByID(c.Request.Context(), ownerID, tenantID, agreementID)
	if err != nil {
		// Check if it's a "not found" error
		if err.Error() == "agreement not found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Agreement not found", nil)
			return
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve agreement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Agreement retrieved successfully", result)
}

// GetMyEngagements returns the authenticated owner's engagements with the agency (rental, sales and tax),
// optionally narrowed by type (rental, sales, tax) and status (scheduled, active, paused, closed).
// GET /api/v1/owners/me/engagements
func (h *OwnerPortalHandler) GetMyEngagements(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", err)
		return
	}

	filter := ownerDomain.OwnerEngagementFilter{Type: c.Query("type"), Status: c.Query("status")}
	switch filter.Type {
	case "", "rental", "sales", "tax":
	default:
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "owner.engagements.invalid_type", "owner.engagements.invalid_type", nil)
		return
	}
	switch filter.Status {
	case "", "scheduled", "active", "paused", "closed":
	default:
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "owner.engagements.invalid_status", "owner.engagements.invalid_status", nil)
		return
	}
	engagements, err := h.portalService.GetOwnerEngagements(c.Request.Context(), ownerID, tenantID, filter)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve engagements", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Engagements retrieved successfully", engagements)
}

// GetMyAnalytics returns revenue and occupancy trends for the authenticated owner's properties.
// GET /api/v1/owners/me/analytics
func (h *OwnerPortalHandler) GetMyAnalytics(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", err)
		return
	}

	analytics, err := h.portalService.GetOwnerAnalytics(c.Request.Context(), ownerID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve analytics", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Analytics retrieved successfully", analytics)
}

// GetMyMaintenance returns maintenance requests across all properties owned by the authenticated owner.
// GET /api/v1/owners/me/maintenance
func (h *OwnerPortalHandler) GetMyMaintenance(c *gin.Context) {
	ownerID, tenantID, err := h.getOwnerIDFromUserContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Owner not found in context", err)
		return
	}

	// Optional property_id filter (passed to SQL-level query)
	var propertyID *sharedDomain.ID
	if propertyIDStr := c.Query("property_id"); propertyIDStr != "" {
		if pid, parseErr := sharedDomain.ParseID(propertyIDStr); parseErr == nil {
			propertyID = &pid
		}
	}

	requests, err := h.portalService.GetOwnerMaintenance(c.Request.Context(), ownerID, tenantID, propertyID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve maintenance requests", err)
		return
	}

	// Apply limit if provided
	limit := parseIntQuery(c, "limit", 50)
	total := int64(len(requests))
	if limit > 0 && limit < len(requests) {
		requests = requests[:limit]
	}

	presentation.SendPaginatedResponse(c, "Maintenance requests retrieved successfully", requests, total, 1, limit)
}
