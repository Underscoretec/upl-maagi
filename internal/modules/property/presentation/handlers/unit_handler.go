package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// UnitHandler handles HTTP requests for unit operations
type UnitHandler struct {
	unitService *services.UnitService
}

// NewUnitHandler creates a new unit handler
func NewUnitHandler(unitService *services.UnitService) *UnitHandler {
	return &UnitHandler{
		unitService: unitService,
	}
}

// CreateUnit creates a new unit for a property
// @Summary Create a new unit
// @Description Create a new unit for a multi-unit property
// @Tags Units
// @Accept json
// @Produce json
// @Param propertyId path string true "Property ID"
// @Param unit body services.CreateUnitRequest true "Unit data"
// @Success 201 {object} services.UnitResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/{propertyId}/units [post]
func (h *UnitHandler) CreateUnit(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	var req services.CreateUnitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	userID, tenantID, err := extractUserAndTenantContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	response, err := h.unitService.CreateUnit(c.Request.Context(), propertyID, req, userID, tenantID)
	if err != nil {
		statusCode := getUnitErrorStatusCode(err)
		presentation.SendErrorResponse(c, statusCode, "Failed to create unit", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Unit created successfully", response)
}

// CreateBulkUnits creates multiple units for a property in a single operation
// @Summary Create multiple units
// @Description Create multiple units for a multi-unit property in a single batch operation
// @Tags Units
// @Accept json
// @Produce json
// @Param propertyId path string true "Property ID"
// @Param units body services.BulkCreateUnitsRequest true "Units data (max 100 units per request)"
// @Success 201 {object} services.BulkCreateUnitsResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/{propertyId}/units/bulk [post]
func (h *UnitHandler) CreateBulkUnits(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	var req services.BulkCreateUnitsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate unit count
	if len(req.Units) == 0 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "At least one unit is required", nil)
		return
	}
	if len(req.Units) > 100 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Maximum 100 units per request", nil)
		return
	}

	userID, tenantID, err := extractUserAndTenantContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	response, err := h.unitService.CreateBulkUnits(c.Request.Context(), propertyID, req, userID, tenantID)
	if err != nil {
		statusCode := getUnitErrorStatusCode(err)
		presentation.SendErrorResponse(c, statusCode, "Failed to create units", err)
		return
	}

	// Return 201 if all succeeded, 207 (Multi-Status) if some failed
	statusCode := http.StatusCreated
	message := "Units created successfully"
	if response.FailedCount > 0 {
		statusCode = http.StatusMultiStatus
		message = "Some units created with errors"
	}

	presentation.SendSuccessResponse(c, statusCode, message, response)
}

// GetUnitsByProperty retrieves all units for a property
// @Summary List units for a property
// @Description Get all units belonging to a specific property
// @Tags Units
// @Produce json
// @Param propertyId path string true "Property ID"
// @Success 200 {object} services.UnitsResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/{propertyId}/units [get]
func (h *UnitHandler) GetUnitsByProperty(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	_, tenantID, err := extractUserAndTenantContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	// Optional ?status= filter (e.g. available, reserved, maintenance). Supersedes
	// the former /units/available convenience route.
	var response *services.UnitsResponse
	if statusParam := c.Query("status"); statusParam != "" {
		if !propertyDomain.IsValidUnitStatus(statusParam) {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_UNIT_STATUS", "Invalid unit status", nil)
			return
		}
		response, err = h.unitService.GetUnitsByPropertyAndStatus(c.Request.Context(), propertyID, tenantID, propertyDomain.UnitStatus(statusParam))
	} else {
		response, err = h.unitService.GetUnitsByProperty(c.Request.Context(), propertyID, tenantID)
	}
	if err != nil {
		statusCode := getUnitErrorStatusCode(err)
		presentation.SendErrorResponse(c, statusCode, "Failed to retrieve units", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Units retrieved successfully", response)
}

// ListUnits lists a tenant's managed units filtered by status (the dashboard
// portfolio drill-down). A status is required — the tenant-wide unfiltered set
// would be unbounded.
// @Summary List tenant units by status
// @Description List managed units with a given status across all of the tenant's properties
// @Tags Units
// @Produce json
// @Param status query string true "Unit status (e.g. reserved, available, rented, maintenance)"
// @Param page query int false "1-based page (default 1)"
// @Param limit query int false "Page size (default 20, max 200)"
// @Success 200 {object} presentation.APIResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /units [get]
func (h *UnitHandler) ListUnits(c *gin.Context) {
	_, tenantID, err := extractUserAndTenantContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	statusParam := c.Query("status")
	if statusParam == "" || !propertyDomain.IsValidUnitStatus(statusParam) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_UNIT_STATUS", "A valid ?status= is required", nil)
		return
	}

	page := 1
	if v, e := strconv.Atoi(c.Query("page")); e == nil && v > 0 {
		page = v
	}
	pageSize := 20
	if v, e := strconv.Atoi(c.Query("limit")); e == nil && v > 0 {
		pageSize = v
	}

	items, total, err := h.unitService.GetUnitsByTenantAndStatus(c.Request.Context(), tenantID, propertyDomain.UnitStatus(statusParam), page, pageSize)
	if err != nil {
		statusCode := getUnitErrorStatusCode(err)
		presentation.SendErrorResponse(c, statusCode, "Failed to retrieve units", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Units retrieved successfully", items, total, page, pageSize)
}

// GetUnit retrieves a specific unit by ID
// @Summary Get unit by ID
// @Description Get a specific unit by its ID
// @Tags Units
// @Produce json
// @Param id path string true "Unit ID"
// @Success 200 {object} services.UnitResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /units/{id} [get]
func (h *UnitHandler) GetUnit(c *gin.Context) {
	unitID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid unit ID", err)
		return
	}

	_, tenantID, err := extractUserAndTenantContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	response, err := h.unitService.GetUnit(c.Request.Context(), unitID, tenantID)
	if err != nil {
		statusCode := getUnitErrorStatusCode(err)
		presentation.SendErrorResponse(c, statusCode, "Failed to retrieve unit", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Unit retrieved successfully", response)
}

// UpdateUnit updates a unit
// @Summary Update a unit
// @Description Update an existing unit
// @Tags Units
// @Accept json
// @Produce json
// @Param id path string true "Unit ID"
// @Param unit body services.UpdateUnitRequest true "Unit data"
// @Success 200 {object} services.UnitResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /units/{id} [put]
func (h *UnitHandler) UpdateUnit(c *gin.Context) {
	unitID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid unit ID", err)
		return
	}

	var req services.UpdateUnitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	userID, tenantID, err := extractUserAndTenantContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	response, err := h.unitService.UpdateUnit(c.Request.Context(), unitID, req, userID, tenantID)
	if err != nil {
		statusCode := getUnitErrorStatusCode(err)
		presentation.SendErrorResponse(c, statusCode, "Failed to update unit", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Unit updated successfully", response)
}

// UpdateUnitStatus updates the status of a unit
// @Summary Update unit status
// @Description Update the status of a unit (e.g., available, rented, maintenance)
// @Tags Units
// @Accept json
// @Produce json
// @Param id path string true "Unit ID"
// @Param status body services.UpdateUnitStatusRequest true "Status data"
// @Success 200 {object} services.UnitResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /units/{id}/status [patch]
func (h *UnitHandler) UpdateUnitStatus(c *gin.Context) {
	unitID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid unit ID", err)
		return
	}

	var req services.UpdateUnitStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate status
	if !propertyDomain.IsValidUnitStatus(string(req.Status)) {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid unit status", nil)
		return
	}

	userID, tenantID, err := extractUserAndTenantContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	response, err := h.unitService.UpdateUnitStatus(c.Request.Context(), unitID, req.Status, userID, tenantID)
	if err != nil {
		statusCode := getUnitErrorStatusCode(err)
		presentation.SendErrorResponse(c, statusCode, "Failed to update unit status", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Unit status updated successfully", response)
}

// DeleteUnit deletes a unit
// @Summary Delete a unit
// @Description Delete an existing unit (cannot delete rented units)
// @Tags Units
// @Produce json
// @Param id path string true "Unit ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /units/{id} [delete]
func (h *UnitHandler) DeleteUnit(c *gin.Context) {
	unitID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid unit ID", err)
		return
	}

	userID, tenantID, err := extractUserAndTenantContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	err = h.unitService.DeleteUnit(c.Request.Context(), unitID, userID, tenantID)
	if err != nil {
		statusCode := getUnitErrorStatusCode(err)
		presentation.SendErrorResponse(c, statusCode, "Failed to delete unit", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Unit deleted successfully", nil)
}

// GetUnitStatistics retrieves statistics for units of a property
// @Summary Get unit statistics
// @Description Get statistics for units belonging to a specific property
// @Tags Units
// @Produce json
// @Param propertyId path string true "Property ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/{propertyId}/units/statistics [get]
func (h *UnitHandler) GetUnitStatistics(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	_, tenantID, err := extractUserAndTenantContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	stats, err := h.unitService.GetUnitStatistics(c.Request.Context(), propertyID, tenantID)
	if err != nil {
		statusCode := getUnitErrorStatusCode(err)
		presentation.SendErrorResponse(c, statusCode, "Failed to retrieve unit statistics", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Unit statistics retrieved successfully", stats)
}

// Helper functions

// extractUserAndTenantContext extracts user and tenant IDs from the gin context
func extractUserAndTenantContext(c *gin.Context) (domain.ID, domain.ID, error) {
	userIDStr, exists := c.Get("user_id")
	if !exists {
		return domain.ID{}, domain.ID{}, errUserNotAuthenticated
	}

	tenantIDStr, exists := c.Get("tenant_id")
	if !exists {
		return domain.ID{}, domain.ID{}, errTenantNotFound
	}

	userID, err := domain.ParseID(userIDStr.(string))
	if err != nil {
		return domain.ID{}, domain.ID{}, errInvalidUserID
	}

	tenantID, err := domain.ParseID(tenantIDStr.(string))
	if err != nil {
		return domain.ID{}, domain.ID{}, errInvalidTenantID
	}

	return userID, tenantID, nil
}

// Error sentinel values for handler
var (
	errUserNotAuthenticated = &handlerError{"User not authenticated"}
	errTenantNotFound       = &handlerError{"Tenant not found"}
	errInvalidUserID        = &handlerError{"Invalid user ID"}
	errInvalidTenantID      = &handlerError{"Invalid tenant ID"}
)

type handlerError struct {
	message string
}

func (e *handlerError) Error() string {
	return e.message
}

// getUnitErrorStatusCode returns the appropriate HTTP status code for an error
func getUnitErrorStatusCode(err error) int {
	if err == nil {
		return http.StatusOK
	}

	switch err {
	case services.ErrUnitNotFound:
		return http.StatusNotFound
	case services.ErrPropertyNotFound:
		return http.StatusNotFound
	case services.ErrUnauthorizedUnitAccess:
		return http.StatusForbidden
	case services.ErrUnitAlreadyExists:
		return http.StatusConflict
	case services.ErrInvalidUnitData:
		return http.StatusBadRequest
	case services.ErrPropertyNotMultiUnit:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
