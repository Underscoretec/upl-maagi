package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/maintenance/application/services"
	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// GetMaintenanceRequest retrieves a maintenance request by ID
// @Summary Get a maintenance request
// @Description Get a maintenance request by its ID
// @Tags Maintenance Requests
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Success 200 {object} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/{id} [get]
func (h *MaintenanceRequestHandler) GetMaintenanceRequest(c *gin.Context) {
	requestID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.maintenanceRequestService.GetMaintenanceRequest(c.Request.Context(), requestID, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// GetAvailableTransitions returns the valid transitions for a request
// @Summary Get available transitions
// @Description Get the list of valid status transitions for a maintenance request based on its current status
// @Tags Maintenance Requests
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Success 200 {object} presentation.SuccessResponse{data=object{transitions=[]services.TransitionAction,current_status=string}}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/{id}/transitions [get]
func (h *MaintenanceRequestHandler) GetAvailableTransitions(c *gin.Context) {
	requestID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	// Get the request to find its current status
	response, err := h.maintenanceRequestService.GetMaintenanceRequest(c.Request.Context(), requestID, tenantIDParsed)
	if err != nil {
		if err.Error() == services.ErrMaintenanceRequestNotFound.Error() {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Maintenance request not found", err)
			return
		}
		sendMaintenanceServiceError(c, err)
		return
	}

	// Get available transitions for the current status using config-driven logic.
	transitions := h.maintenanceRequestService.GetAvailableTransitions(
		c.Request.Context(), response.Status, tenantIDParsed,
	)

	presentation.SendSuccessResponse(c, http.StatusOK, "Available transitions retrieved", map[string]interface{}{
		"current_status": response.Status,
		"workflow_type":  "maintenance_request",
		"transitions":    transitions,
	})
}

// ListMaintenanceRequests retrieves maintenance requests with pagination
// @Summary List maintenance requests
// @Description Get a paginated list of maintenance requests
// @Tags Maintenance Requests
// @Produce json
// @Param offset query int false "Offset for pagination" default(0)
// @Param limit query int false "Limit for pagination" default(20)
// @Param page query int false "Page number for pagination" default(1)
// @Param unitId query string false "Filter by unit ID"
// @Success 200 {object} presentation.SuccessResponse{data=object{requests=[]services.MaintenanceRequestResponse,total=int,page=int,limit=int,total_pages=int,has_next=bool,has_previous=bool}}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests [get]
func (h *MaintenanceRequestHandler) ListMaintenanceRequests(c *gin.Context) {
	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	// Check for filter query parameters
	statusFilter := c.Query("status")
	urgencyFilter := c.Query("urgency")
	isOverdue := c.Query("isOverdue")
	isEmergency := c.Query("isEmergency")
	propertyIDFilter := c.Query("propertyId")
	unitIDFilter := c.Query("unitId")
	categoryFilter := c.Query("category")
	priorityFilter := c.Query("priority")
	searchFilter := c.Query("search")
	sortBy := c.Query("sortBy")
	sortOrder := c.Query("sortOrder")

	// Support isEmergency=true as alternative to urgency=emergency
	if isEmergency == "true" && urgencyFilter == "" {
		urgencyFilter = "emergency"
	}

	// If any filter is provided, use search instead of simple list
	hasFilters := statusFilter != "" || urgencyFilter != "" || isOverdue == "true" ||
		propertyIDFilter != "" || unitIDFilter != "" || categoryFilter != "" || priorityFilter != "" ||
		searchFilter != "" || sortBy != "" || sortOrder != ""
	if hasFilters {
		h.listWithFilters(c, tenantIDParsed, pp.Page, pp.PageSize, pp.Offset())
		return
	}

	// Get total count for pagination
	total, err := h.maintenanceRequestService.CountMaintenanceRequests(c.Request.Context(), tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to count requests", err)
		return
	}

	responses, err := h.maintenanceRequestService.ListMaintenanceRequests(c.Request.Context(), tenantIDParsed, pp.Offset(), pp.PageSize)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendPaginatedResponse(c, "Maintenance requests retrieved successfully", responses, total, pp.Page, pp.PageSize)
}

// SearchMaintenanceRequests searches for maintenance requests
// @Summary Search maintenance requests
// @Description Search maintenance requests based on various criteria
// @Tags Maintenance Requests
// @Accept json
// @Produce json
// @Param search body maintenanceDomain.MaintenanceRequestSearchCriteria true "Search criteria"
// @Success 200 {array} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/search [post]
func (h *MaintenanceRequestHandler) SearchMaintenanceRequests(c *gin.Context) {
	var criteria maintenanceDomain.MaintenanceRequestSearchCriteria
	if err := c.ShouldBindJSON(&criteria); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid search criteria", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	criteria.TenantID = tenantIDParsed

	// Set default pagination if not provided
	if criteria.Limit <= 0 {
		criteria.Limit = 20
	}
	if criteria.Limit > 100 {
		criteria.Limit = 100
	}

	responses, err := h.maintenanceRequestService.SearchMaintenanceRequests(c.Request.Context(), criteria)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", responses)
}

// GetOverdueMaintenanceRequests retrieves overdue maintenance requests
// @Summary Get overdue maintenance requests
// @Description Get maintenance requests that are overdue
// @Tags Maintenance Requests
// @Produce json
// @Success 200 {array} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/overdue [get]
func (h *MaintenanceRequestHandler) GetOverdueMaintenanceRequests(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	responses, err := h.maintenanceRequestService.GetOverdueMaintenanceRequests(c.Request.Context(), tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", responses)
}

// GetEmergencyMaintenanceRequests retrieves emergency maintenance requests
// @Summary Get emergency maintenance requests
// @Description Get maintenance requests with emergency priority
// @Tags Maintenance Requests
// @Produce json
// @Success 200 {array} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/emergency [get]
func (h *MaintenanceRequestHandler) GetEmergencyMaintenanceRequests(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	responses, err := h.maintenanceRequestService.GetEmergencyMaintenanceRequests(c.Request.Context(), tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", responses)
}
