package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// GetWorkOrder retrieves a work order by ID
// @Summary Get a work order
// @Description Get a work order by its ID
// @Tags Work Orders
// @Produce json
// @Param id path string true "Work order ID"
// @Success 200 {object} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/{id} [get]
func (h *WorkOrderHandler) GetWorkOrder(c *gin.Context) {
	workOrderID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid work order ID", err)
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

	response, err := h.workOrderService.GetWorkOrder(c.Request.Context(), workOrderID, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ListWorkOrders retrieves work orders with pagination
// @Summary List work orders
// @Description Get a paginated list of work orders
// @Tags Work Orders
// @Produce json
// @Param offset query int false "Offset for pagination" default(0)
// @Param limit query int false "Limit for pagination" default(20)
// @Success 200 {array} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders [get]
func (h *WorkOrderHandler) ListWorkOrders(c *gin.Context) {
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

	responses, err := h.workOrderService.ListWorkOrders(c.Request.Context(), tenantIDParsed, pp.Offset(), pp.PageSize)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	// TODO: workOrderService.ListWorkOrders does not return a total count; service should be
	// updated to also return the total so accurate pagination metadata can be provided.
	presentation.SendPaginatedResponse(c, "Work orders retrieved successfully", responses, int64(len(responses)), pp.Page, pp.PageSize)
}

// SearchWorkOrders searches for work orders
// @Summary Search work orders
// @Description Search work orders based on various criteria
// @Tags Work Orders
// @Accept json
// @Produce json
// @Param search body maintenanceDomain.WorkOrderSearchCriteria true "Search criteria"
// @Success 200 {array} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/search [post]
func (h *WorkOrderHandler) SearchWorkOrders(c *gin.Context) {
	var criteria maintenanceDomain.WorkOrderSearchCriteria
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

	responses, err := h.workOrderService.SearchWorkOrders(c.Request.Context(), criteria)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", responses)
}

// GetOverdueWorkOrders retrieves overdue work orders
// @Summary Get overdue work orders
// @Description Get work orders that are overdue
// @Tags Work Orders
// @Produce json
// @Success 200 {array} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/overdue [get]
func (h *WorkOrderHandler) GetOverdueWorkOrders(c *gin.Context) {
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

	responses, err := h.workOrderService.GetOverdueWorkOrders(c.Request.Context(), tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", responses)
}

// GetWorkOrderTimeline retrieves work order timeline
// @Summary Get work order timeline
// @Description Get the complete timeline of events for a work order
// @Tags Work Orders
// @Produce json
// @Param id path string true "Work order ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/{id}/timeline [get]
func (h *WorkOrderHandler) GetWorkOrderTimeline(c *gin.Context) {
	workOrderID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid work order ID", err)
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

	// TODO: Implement when WorkOrderLifecycleService is available
	_ = workOrderID
	_ = tenantIDParsed
	err = fmt.Errorf("service not implemented")
	presentation.SendErrorResponse(c, http.StatusNotImplemented, "Service not implemented", err)
	return
	// timeline, err := h.lifecycleService.GetWorkOrderTimeline(c.Request.Context(), workOrderID, tenantIDParsed)
	// if err != nil {
	//	sendMaintenanceServiceError(c, err)
	//	return
	// }

	// c.JSON(http.StatusOK, timeline)
	// c.JSON(http.StatusNotImplemented, gin.H{"message": "Timeline service not implemented"})
}
