package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/maintenance/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// CreateWorkOrder creates a new work order
// @Summary Create a new work order
// @Description Create a new work order in the system
// @Tags Work Orders
// @Accept json
// @Produce json
// @Param workorder body services.CreateWorkOrderRequest true "Work order data"
// @Success 201 {object} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders [post]
func (h *WorkOrderHandler) CreateWorkOrder(c *gin.Context) {
	var req services.CreateWorkOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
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

	response, err := h.workOrderService.CreateWorkOrder(c.Request.Context(), &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Work order created successfully", response)
}

// UpdateWorkOrder updates a work order
// @Summary Update a work order
// @Description Update an existing work order
// @Tags Work Orders
// @Accept json
// @Produce json
// @Param id path string true "Work order ID"
// @Param workorder body services.UpdateWorkOrderRequest true "Updated work order data"
// @Success 200 {object} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/{id} [put]
func (h *WorkOrderHandler) UpdateWorkOrder(c *gin.Context) {
	workOrderID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid work order ID", err)
		return
	}

	var req services.UpdateWorkOrderRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchWorkOrder's action dispatcher before this handler runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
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

	response, err := h.workOrderService.UpdateWorkOrder(c.Request.Context(), workOrderID, &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// PatchWorkOrder handles PATCH /api/v1/maintenance/work-orders/:id.
//
// PATCH-with-action dispatcher: when the body carries an `action`
// (assign | schedule | start | complete | cancel | suspend | resume) it
// performs that state transition; otherwise it falls through to a partial
// field update. Supersedes the
// POST /maintenance/work-orders/:id/{assign,schedule,start,complete,cancel,suspend,resume}
// routes (API simplification item 6).
//
// @Summary Update a work order or perform a lifecycle action
// @Description PATCH-with-action dispatcher. With no "action" field, performs a partial field update (same as PUT). With action=assign|schedule|start|complete|cancel|suspend|resume, performs that transition.
// @Tags Work Orders
// @Accept json
// @Produce json
// @Param id path string true "Work order ID"
// @Success 200 {object} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/{id} [patch]
func (h *WorkOrderHandler) PatchWorkOrder(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	// ShouldBindBodyWith caches the body so the delegated handler can re-read it.
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	switch peek.Action {
	case "":
		h.UpdateWorkOrder(c) // no action → partial field update
	case "assign":
		h.AssignWorkOrder(c)
	case "schedule":
		h.ScheduleWorkOrder(c)
	case "start":
		h.StartWorkOrder(c)
	case "complete":
		h.CompleteWorkOrder(c)
	case "cancel":
		h.CancelWorkOrder(c)
	case "suspend":
		h.SuspendWorkOrder(c)
	case "resume":
		h.ResumeWorkOrder(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected assign, schedule, start, complete, cancel, suspend, or resume", nil)
	}
}

// AssignWorkOrder assigns a work order to a contractor
// @Summary Assign a work order
// @Description Assign a work order to a contractor
// @Tags Work Orders
// @Accept json
// @Produce json
// @Param id path string true "Work order ID"
// @Param assignment body services.AssignWorkOrderRequest true "Assignment data"
// @Success 200 {object} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/{id}/assign [post]
func (h *WorkOrderHandler) AssignWorkOrder(c *gin.Context) {
	workOrderID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid work order ID", err)
		return
	}

	var req services.AssignWorkOrderRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchWorkOrder's action dispatcher before this handler runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Set assigned by from authenticated user if not provided
	if req.AssignedBy.IsEmpty() {
		userID, exists := c.Get("user_id")
		if !exists {
			presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
			return
		}
		userIDParsed, ok := userID.(domain.ID)
		if !ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
			return
		}
		req.AssignedBy = userIDParsed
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

	response, err := h.workOrderService.AssignWorkOrder(c.Request.Context(), workOrderID, &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ScheduleWorkOrder schedules a work order
// @Summary Schedule a work order
// @Description Schedule a work order with start and end dates
// @Tags Work Orders
// @Accept json
// @Produce json
// @Param id path string true "Work order ID"
// @Param schedule body services.ScheduleWorkOrderRequest true "Schedule data"
// @Success 200 {object} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/{id}/schedule [post]
func (h *WorkOrderHandler) ScheduleWorkOrder(c *gin.Context) {
	workOrderID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid work order ID", err)
		return
	}

	var req services.ScheduleWorkOrderRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchWorkOrder's action dispatcher before this handler runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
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

	response, err := h.workOrderService.ScheduleWorkOrder(c.Request.Context(), workOrderID, &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// StartWorkOrder starts a work order
// @Summary Start a work order
// @Description Start work on a work order
// @Tags Work Orders
// @Accept json
// @Produce json
// @Param id path string true "Work order ID"
// @Param start body services.StartWorkOrderRequest true "Start data"
// @Success 200 {object} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/{id}/start [post]
func (h *WorkOrderHandler) StartWorkOrder(c *gin.Context) {
	workOrderID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid work order ID", err)
		return
	}

	var req services.StartWorkOrderRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchWorkOrder's action dispatcher before this handler runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Set started by from authenticated user if not provided
	if req.StartedBy.IsEmpty() {
		userID, exists := c.Get("user_id")
		if !exists {
			presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
			return
		}
		userIDParsed, ok := userID.(domain.ID)
		if !ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
			return
		}
		req.StartedBy = userIDParsed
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

	response, err := h.workOrderService.StartWorkOrder(c.Request.Context(), workOrderID, &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// CompleteWorkOrder completes a work order
// @Summary Complete a work order
// @Description Complete a work order with work details and costs
// @Tags Work Orders
// @Accept json
// @Produce json
// @Param id path string true "Work order ID"
// @Param completion body services.CompleteWorkOrderRequest true "Completion data"
// @Success 200 {object} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/{id}/complete [post]
func (h *WorkOrderHandler) CompleteWorkOrder(c *gin.Context) {
	workOrderID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid work order ID", err)
		return
	}

	var req services.CompleteWorkOrderRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchWorkOrder's action dispatcher before this handler runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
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

	response, err := h.workOrderService.CompleteWorkOrder(c.Request.Context(), workOrderID, &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// CancelWorkOrder cancels a work order
// @Summary Cancel a work order
// @Description Cancel a work order with a reason
// @Tags Work Orders
// @Accept json
// @Produce json
// @Param id path string true "Work order ID"
// @Param reason body string true "Cancellation reason"
// @Success 200 {object} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/{id}/cancel [post]
func (h *WorkOrderHandler) CancelWorkOrder(c *gin.Context) {
	workOrderID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid work order ID", err)
		return
	}

	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchWorkOrder's action dispatcher before this handler runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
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

	response, err := h.workOrderService.CancelWorkOrder(c.Request.Context(), workOrderID, req.Reason, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// SetQualityRating sets quality rating for a completed work order
// @Summary Set quality rating
// @Description Set quality rating for a completed work order
// @Tags Work Orders
// @Accept json
// @Produce json
// @Param id path string true "Work order ID"
// @Param rating body services.SetQualityRatingRequest true "Quality rating data"
// @Success 200 {object} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/{id}/rating [post]
func (h *WorkOrderHandler) SetQualityRating(c *gin.Context) {
	workOrderID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid work order ID", err)
		return
	}

	var req services.SetQualityRatingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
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

	response, err := h.workOrderService.SetQualityRating(c.Request.Context(), workOrderID, &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ApproveBudget approves the budget for a work order
// @Summary Approve budget
// @Description Approve the budget for a work order
// @Tags Work Orders
// @Accept json
// @Produce json
// @Param id path string true "Work order ID"
// @Param approval body services.ApproveBudgetRequest true "Budget approval data"
// @Success 200 {object} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/{id}/approve-budget [post]
func (h *WorkOrderHandler) ApproveBudget(c *gin.Context) {
	workOrderID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid work order ID", err)
		return
	}

	var req services.ApproveBudgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Set approved by from authenticated user if not provided
	if req.ApprovedBy.IsEmpty() {
		userID, exists := c.Get("user_id")
		if !exists {
			presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
			return
		}
		userIDParsed, ok := userID.(domain.ID)
		if !ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
			return
		}
		req.ApprovedBy = userIDParsed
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

	response, err := h.workOrderService.ApproveBudget(c.Request.Context(), workOrderID, &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// UpdateWorkOrderProgress updates work order progress
// @Summary Update work order progress
// @Description Update the progress of an active work order
// @Tags Work Orders
// @Accept json
// @Produce json
// @Param id path string true "Work order ID"
// @Param progress body object true "Progress update data"
// @Success 200 {object} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/{id}/progress [post]
func (h *WorkOrderHandler) UpdateWorkOrderProgress(c *gin.Context) {
	workOrderID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid work order ID", err)
		return
	}

	// var update services.WorkOrderProgressUpdate
	var update struct {
		WorkOrderID domain.ID `json:"work_order_id"`
		UpdatedBy   domain.ID `json:"updated_by"`
		Notes       string    `json:"notes"`
	}
	if err := c.ShouldBindJSON(&update); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Set work order ID and updated by from context
	update.WorkOrderID = workOrderID
	if update.UpdatedBy.IsEmpty() {
		userID, exists := c.Get("user_id")
		if !exists {
			presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
			return
		}
		userIDParsed, ok := userID.(domain.ID)
		if !ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
			return
		}
		update.UpdatedBy = userIDParsed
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
	_ = tenantIDParsed
	err = fmt.Errorf("service not implemented")
	presentation.SendErrorResponse(c, http.StatusNotImplemented, "Service not implemented", err)
	return
	// response, err := h.lifecycleService.UpdateWorkOrderProgress(c.Request.Context(), &update, tenantIDParsed)
	// if err != nil {
	//	sendMaintenanceServiceError(c, err)
	//	return
	// }

	// c.JSON(http.StatusOK, response)
}

// SuspendWorkOrder suspends a work order
// @Summary Suspend work order
// @Description Temporarily suspend a work order
// @Tags Work Orders
// @Accept json
// @Produce json
// @Param id path string true "Work order ID"
// @Param suspension body object true "Suspension data"
// @Success 200 {object} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/{id}/suspend [post]
func (h *WorkOrderHandler) SuspendWorkOrder(c *gin.Context) {
	workOrderID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid work order ID", err)
		return
	}

	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchWorkOrder's action dispatcher before this handler runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	userIDParsed, ok := userID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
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
	_ = userIDParsed
	_ = tenantIDParsed
	err = fmt.Errorf("service not implemented")
	presentation.SendErrorResponse(c, http.StatusNotImplemented, "Service not implemented", err)
	return
	// response, err := h.lifecycleService.SuspendWorkOrder(c.Request.Context(), workOrderID, userIDParsed, tenantIDParsed, req.Reason)
	// if err != nil {
	//	sendMaintenanceServiceError(c, err)
	//	return
	// }

	// c.JSON(http.StatusOK, response)
}

// ResumeWorkOrder resumes a suspended work order
// @Summary Resume work order
// @Description Resume a suspended work order
// @Tags Work Orders
// @Accept json
// @Produce json
// @Param id path string true "Work order ID"
// @Param resume body object true "Resume data"
// @Success 200 {object} services.WorkOrderResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/work-orders/{id}/resume [post]
func (h *WorkOrderHandler) ResumeWorkOrder(c *gin.Context) {
	workOrderID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid work order ID", err)
		return
	}

	var req struct {
		Notes string `json:"notes"`
	}
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchWorkOrder's action dispatcher before this handler runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	userIDParsed, ok := userID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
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
	_ = userIDParsed
	_ = tenantIDParsed
	_ = req
	err = fmt.Errorf("service not implemented")
	presentation.SendErrorResponse(c, http.StatusNotImplemented, "Service not implemented", err)
	return
	// response, err := h.lifecycleService.ResumeWorkOrder(c.Request.Context(), workOrderID, userIDParsed, tenantIDParsed, req.Notes)
	// if err != nil {
	//	sendMaintenanceServiceError(c, err)
	//	return
	// }

	// c.JSON(http.StatusOK, response)
}
