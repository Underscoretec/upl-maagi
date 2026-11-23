package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"maagi/internal/modules/maintenance/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// CreateMaintenanceRequest creates a new maintenance request
// @Summary Create a new maintenance request
// @Description Create a new maintenance request in the system (supports both JSON and multipart form data). For multi-unit properties, optionally specify unit_id, location_type (unit, common_area, exterior, building_system), and cost_allocation (owner, tenant, shared, hoa).
// @Tags Maintenance Requests
// @Accept json,multipart/form-data
// @Produce json
// @Param request body services.CreateMaintenanceRequestRequest true "Maintenance request data (JSON)"
// @Success 201 {object} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests [post]
func (h *MaintenanceRequestHandler) CreateMaintenanceRequest(c *gin.Context) {
	contentType := c.GetHeader("Content-Type")
	var req services.CreateMaintenanceRequestRequest
	var err error

	// Handle different content types
	if strings.HasPrefix(contentType, "multipart/form-data") {
		// Parse multipart form data
		req, err = h.parseFormDataRequest(c)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid form data", err)
			return
		}
	} else {
		// Parse JSON data
		if err := c.ShouldBindJSON(&req); err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
			return
		}
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not identified", nil)
		return
	}

	userIDParsed, ok := userID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	// Set requestor ID from authenticated user if not provided
	if req.RequestorID.IsEmpty() {
		req.RequestorID = userIDParsed
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.maintenanceRequestService.CreateMaintenanceRequest(c.Request.Context(), &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	// Process uploaded files (multipart only)
	if strings.HasPrefix(contentType, "multipart/form-data") && h.fileService != nil {
		h.processUploadedFiles(c, response.ID, tenantIDParsed, userIDParsed)
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Maintenance request created successfully", response)
}

// UpdateMaintenanceRequest updates a maintenance request
// @Summary Update a maintenance request
// @Description Update an existing maintenance request
// @Tags Maintenance Requests
// @Accept json
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Param request body services.UpdateMaintenanceRequestRequest true "Updated maintenance request data"
// @Success 200 {object} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/{id} [put]
func (h *MaintenanceRequestHandler) UpdateMaintenanceRequest(c *gin.Context) {
	requestID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request ID", err)
		return
	}

	var req services.UpdateMaintenanceRequestRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchMaintenanceRequest's action dispatcher before this handler runs.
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

	response, err := h.maintenanceRequestService.UpdateMaintenanceRequest(c.Request.Context(), requestID, &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// PatchMaintenanceRequest handles PATCH /api/v1/maintenance/requests/:id.
//
// PATCH-with-action dispatcher: when the body carries an `action`
// (approve | reject | assign | complete | cancel) it performs that state
// transition; otherwise it falls through to a partial field update. Supersedes
// the POST /maintenance/requests/:id/{approve,reject,assign,complete,cancel}
// routes (API simplification item 6).
//
// @Summary Update a maintenance request or perform a lifecycle action
// @Description PATCH-with-action dispatcher. With no "action" field, performs a partial field update (same as PUT). With action=approve|reject|assign|complete|cancel, performs that transition.
// @Tags Maintenance Requests
// @Accept json
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Success 200 {object} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/{id} [patch]
func (h *MaintenanceRequestHandler) PatchMaintenanceRequest(c *gin.Context) {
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
		h.UpdateMaintenanceRequest(c) // no action → partial field update
	case "approve":
		h.ApproveMaintenanceRequest(c)
	case "reject":
		h.RejectMaintenanceRequest(c)
	case "assign":
		h.AssignMaintenanceRequest(c)
	case "complete":
		h.CompleteMaintenanceRequest(c)
	case "cancel":
		h.CancelMaintenanceRequest(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected approve, reject, assign, complete, or cancel", nil)
	}
}

// ApproveMaintenanceRequest approves a maintenance request
// @Summary Approve a maintenance request
// @Description Approve a maintenance request that requires approval
// @Tags Maintenance Requests
// @Accept json
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Param request body services.ApproveMaintenanceRequestRequest true "Approval data"
// @Success 200 {object} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/{id}/approve [post]
func (h *MaintenanceRequestHandler) ApproveMaintenanceRequest(c *gin.Context) {
	requestID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request ID", err)
		return
	}

	var req services.ApproveMaintenanceRequestRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchMaintenanceRequest's action dispatcher before this handler runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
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

	response, err := h.maintenanceRequestService.ApproveMaintenanceRequest(c.Request.Context(), requestID, &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// RejectMaintenanceRequest rejects a maintenance request
// @Summary Reject a maintenance request
// @Description Reject a maintenance request with a reason
// @Tags Maintenance Requests
// @Accept json
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Param request body services.RejectMaintenanceRequestRequest true "Rejection data"
// @Success 200 {object} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/{id}/reject [post]
func (h *MaintenanceRequestHandler) RejectMaintenanceRequest(c *gin.Context) {
	requestID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request ID", err)
		return
	}

	var req services.RejectMaintenanceRequestRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchMaintenanceRequest's action dispatcher before this handler runs.
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Set rejected by from authenticated user if not provided
	if req.RejectedBy.IsEmpty() {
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
		req.RejectedBy = userIDParsed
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

	response, err := h.maintenanceRequestService.RejectMaintenanceRequest(c.Request.Context(), requestID, &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// AssignMaintenanceRequest assigns a maintenance request
// @Summary Assign a maintenance request
// @Description Assign a maintenance request to a worker or contractor
// @Tags Maintenance Requests
// @Accept json
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Param request body services.AssignMaintenanceRequestRequest true "Assignment data"
// @Success 200 {object} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/{id}/assign [post]
func (h *MaintenanceRequestHandler) AssignMaintenanceRequest(c *gin.Context) {
	requestID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request ID", err)
		return
	}

	var req services.AssignMaintenanceRequestRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchMaintenanceRequest's action dispatcher before this handler runs.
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

	response, err := h.maintenanceRequestService.AssignMaintenanceRequest(c.Request.Context(), requestID, &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// CompleteMaintenanceRequest completes a maintenance request
// @Summary Complete a maintenance request
// @Description Mark a maintenance request as completed
// @Tags Maintenance Requests
// @Accept json
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Param request body services.CompleteMaintenanceRequestRequest true "Completion data"
// @Success 200 {object} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/{id}/complete [post]
func (h *MaintenanceRequestHandler) CompleteMaintenanceRequest(c *gin.Context) {
	requestID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request ID", err)
		return
	}

	var req services.CompleteMaintenanceRequestRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchMaintenanceRequest's action dispatcher before this handler runs.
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

	response, err := h.maintenanceRequestService.CompleteMaintenanceRequest(c.Request.Context(), requestID, &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// CancelMaintenanceRequest cancels a maintenance request
// @Summary Cancel a maintenance request
// @Description Cancel a maintenance request with a reason
// @Tags Maintenance Requests
// @Accept json
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Param reason body string true "Cancellation reason"
// @Success 200 {object} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/{id}/cancel [post]
func (h *MaintenanceRequestHandler) CancelMaintenanceRequest(c *gin.Context) {
	requestID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request ID", err)
		return
	}

	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	// ShouldBindBodyWith (not ShouldBindJSON) so the body can also be peeked by
	// PatchMaintenanceRequest's action dispatcher before this handler runs.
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

	response, err := h.maintenanceRequestService.CancelMaintenanceRequest(c.Request.Context(), requestID, req.Reason, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// SetSatisfactionRating sets satisfaction rating for a completed request
// @Summary Set satisfaction rating
// @Description Set customer satisfaction rating for a completed maintenance request
// @Tags Maintenance Requests
// @Accept json
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Param request body services.SetSatisfactionRatingRequest true "Rating data"
// @Success 200 {object} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/{id}/rating [post]
func (h *MaintenanceRequestHandler) SetSatisfactionRating(c *gin.Context) {
	requestID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request ID", err)
		return
	}

	var req services.SetSatisfactionRatingRequest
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

	response, err := h.maintenanceRequestService.SetSatisfactionRating(c.Request.Context(), requestID, &req, tenantIDParsed)
	if err != nil {
		sendMaintenanceServiceError(c, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// TransitionMaintenanceRequest performs a unified status transition
// @Summary Transition maintenance request status
// @Description Perform a status transition on a maintenance request using the unified transition API.
// @Description This endpoint consolidates all status transitions (approve, reject, assign, complete, cancel, start_review, start_assessment, put_on_hold, resume, require_follow_up, start_work).
// @Description The existing individual endpoints (POST /:id/approve, etc.) are deprecated in favor of this unified endpoint.
// @Tags Maintenance Requests
// @Accept json
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Param request body services.TransitionMaintenanceRequestRequest true "Transition data"
// @Success 200 {object} services.MaintenanceRequestResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/{id}/transition [post]
func (h *MaintenanceRequestHandler) TransitionMaintenanceRequest(c *gin.Context) {
	requestID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request ID", err)
		return
	}

	var req services.TransitionMaintenanceRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user ID from authenticated context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	var userIDParsed domain.ID
	switch v := userID.(type) {
	case domain.ID:
		userIDParsed = v
	case string:
		var parseErr error
		userIDParsed, parseErr = domain.ParseID(v)
		if parseErr != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", parseErr)
			return
		}
	default:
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

	response, err := h.maintenanceRequestService.TransitionMaintenanceRequest(c.Request.Context(), requestID, &req, userIDParsed, tenantIDParsed)
	if err != nil {
		// Check for specific error types to return appropriate status codes
		switch {
		case err.Error() == services.ErrMaintenanceRequestNotFound.Error():
			presentation.SendErrorResponse(c, http.StatusNotFound, "Maintenance request not found", err)
		case strings.Contains(err.Error(), "invalid"):
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid transition", err)
		default:
			sendMaintenanceServiceError(c, err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Status transition completed successfully", response)
}

// AddAttachments adds file attachments to an existing maintenance request
// @Summary Add attachments to a maintenance request
// @Description Upload one or more files and attach them to an existing maintenance request
// @Tags Maintenance Requests
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "Maintenance request ID"
// @Param before_images formData file false "Files to attach (also accepted as 'attachments' or 'files')"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/requests/{id}/attachments [post]
func (h *MaintenanceRequestHandler) AddAttachments(c *gin.Context) {
	requestID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request ID", err)
		return
	}

	userID, _ := c.Get("user_id")
	tenantID, _ := c.Get("tenant_id")

	userIDParsed, ok := userID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	// Verify the maintenance request exists and belongs to this tenant.
	_, getErr := h.maintenanceRequestService.GetMaintenanceRequest(c.Request.Context(), requestID, tenantIDParsed)
	if getErr != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Maintenance request not found", getErr)
		return
	}

	if h.fileService == nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "File service not available", nil)
		return
	}

	h.processUploadedFiles(c, requestID, tenantIDParsed, userIDParsed)

	// Return the updated file list for the request.
	files, _ := h.fileService.GetFilesByEntity(c.Request.Context(), "maintenance_request", requestID, tenantIDParsed)
	presentation.SendSuccessResponse(c, http.StatusOK, "Attachments uploaded successfully", map[string]interface{}{
		"files": files,
	})
}
