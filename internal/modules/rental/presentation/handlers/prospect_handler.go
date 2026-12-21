package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// ProspectHandler handles HTTP requests for prospect management
type ProspectHandler struct {
	prospectService *rentalServices.ProspectService
	vettingService  *rentalServices.VettingWorkflowService
	logger          domain.Logger
}

// NewProspectHandler creates a new prospect handler
func NewProspectHandler(
	prospectService *rentalServices.ProspectService,
	vettingService *rentalServices.VettingWorkflowService,
	logger domain.Logger,
) *ProspectHandler {
	return &ProspectHandler{
		prospectService: prospectService,
		vettingService:  vettingService,
		logger:          logger,
	}
}

// CreateProspect creates a new prospect
// @Summary Create new prospect
// @Description Create a new rental prospect with initial contact information
// @Tags Prospects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body rentalServices.CreateProspectRequest true "Prospect creation request"
// @Success 201 {object} presentation.SuccessResponse{data=rentalServices.ProspectResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse "Duplicate email or phone"
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /prospects [post]
func (h *ProspectHandler) CreateProspect(c *gin.Context) {
	var req rentalServices.CreateProspectRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	if !req.SalutationValid() {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, domain.ErrCodeInvalidSalutation, "Invalid salutation", nil)
		return
	}

	// Extract tenant ID and user ID from JWT claims
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in token", nil)
		return
	}

	createdBy, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in token", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := h.prospectService.CreateProspect(
		ctx,
		req,
		tenantID.(domain.ID),
		createdBy.(domain.ID),
	)

	if err != nil {
		h.logger.Error("Failed to create prospect",
			domain.Field{Key: "email", Value: req.Email},
			domain.Field{Key: "error", Value: err.Error()})

		switch err {
		case rentalServices.ErrProspectAlreadyExists,
			rentalServices.ErrDuplicateProspectEmail,
			rentalServices.ErrDuplicateProspectPhone:
			presentation.SendErrorResponse(c, http.StatusConflict, err.Error(), err)
		case rentalServices.ErrInvalidProspectData:
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create prospect", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Prospect created successfully", result)
}

// GetProspect retrieves a prospect by ID
// @Summary Get prospect by ID
// @Description Retrieve detailed information about a specific prospect
// @Tags Prospects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Prospect ID"
// @Success 200 {object} presentation.SuccessResponse{data=rentalServices.ProspectResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /prospects/{id} [get]
func (h *ProspectHandler) GetProspect(c *gin.Context) {
	prospectIDStr := c.Param("id")
	prospectID, err := domain.ParseID(prospectIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid prospect ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in token", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := h.prospectService.GetProspectByID(ctx, prospectID, tenantID.(domain.ID))
	if err != nil {
		h.logger.Error("Failed to retrieve prospect",
			domain.Field{Key: "prospect_id", Value: prospectIDStr},
			domain.Field{Key: "error", Value: err.Error()})

		if err == rentalServices.ErrProspectNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Prospect not found", err)
		} else {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve prospect", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Prospect retrieved successfully", result)
}

// PatchProspect is the canonical PATCH /prospects/:id entrypoint (API item 6).
// The body's optional "action" selects a workflow transition; absent/empty falls
// through to a partial update. Sub-handlers re-read the cached body via
// ShouldBindBodyWith, so the dispatcher's action peek doesn't consume it.
func (h *ProspectHandler) PatchProspect(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	switch peek.Action {
	case "":
		h.UpdateProspect(c)
	case "submit_application":
		h.SubmitApplication(c)
	case "start_vetting":
		h.StartVetting(c)
	case "approve":
		h.ApproveProspect(c)
	case "reject":
		h.RejectProspect(c)
	case "convert_to_renter":
		h.ConvertToRenter(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected submit_application, start_vetting, approve, reject, or convert_to_renter", nil)
	}
}

// UpdateProspect updates an existing prospect
// @Summary Update prospect
// @Description Update prospect information (excluding application data)
// @Tags Prospects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Prospect ID"
// @Param request body rentalServices.UpdateProspectRequest true "Prospect update request"
// @Success 200 {object} presentation.SuccessResponse{data=rentalServices.ProspectResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse "Duplicate email or phone"
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /prospects/{id} [put]
func (h *ProspectHandler) UpdateProspect(c *gin.Context) {
	prospectIDStr := c.Param("id")
	prospectID, err := domain.ParseID(prospectIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid prospect ID", err)
		return
	}

	var req rentalServices.UpdateProspectRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	if !req.SalutationValid() {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, domain.ErrCodeInvalidSalutation, "Invalid salutation", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in token", nil)
		return
	}

	updatedBy, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in token", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := h.prospectService.UpdateProspect(
		ctx,
		prospectID,
		tenantID.(domain.ID),
		updatedBy.(domain.ID),
		req,
	)

	if err != nil {
		h.logger.Error("Failed to update prospect",
			domain.Field{Key: "prospect_id", Value: prospectIDStr},
			domain.Field{Key: "error", Value: err.Error()})

		switch err {
		case rentalServices.ErrProspectNotFound:
			presentation.SendErrorResponse(c, http.StatusNotFound, "Prospect not found", err)
		case rentalServices.ErrDuplicateProspectEmail,
			rentalServices.ErrDuplicateProspectPhone:
			presentation.SendErrorResponse(c, http.StatusConflict, err.Error(), err)
		case rentalServices.ErrInvalidProspectData:
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update prospect", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Prospect updated successfully", result)
}

// DeleteProspect deletes a prospect
// @Summary Delete prospect
// @Description Delete a prospect (soft delete)
// @Tags Prospects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Prospect ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse "Cannot delete prospect"
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /prospects/{id} [delete]
func (h *ProspectHandler) DeleteProspect(c *gin.Context) {
	prospectIDStr := c.Param("id")
	prospectID, err := domain.ParseID(prospectIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid prospect ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in token", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	err = h.prospectService.DeleteProspect(ctx, prospectID, tenantID.(domain.ID))
	if err != nil {
		h.logger.Error("Failed to delete prospect",
			domain.Field{Key: "prospect_id", Value: prospectIDStr},
			domain.Field{Key: "error", Value: err.Error()})

		switch err {
		case rentalServices.ErrProspectNotFound:
			presentation.SendErrorResponse(c, http.StatusNotFound, "Prospect not found", err)
		case rentalServices.ErrProspectCannotBeDeleted:
			presentation.SendErrorResponse(c, http.StatusConflict, err.Error(), err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to delete prospect", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Prospect deleted successfully", nil)
}

// SubmitApplication submits a rental application for a prospect
// @Summary Submit rental application
// @Description Submit complete rental application with personal info, employment, references, and documents
// @Tags Prospects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Prospect ID"
// @Param request body rentalServices.SubmitApplicationRequest true "Application submission request"
// @Success 200 {object} presentation.SuccessResponse{data=rentalServices.ProspectResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse "Application already submitted"
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /prospects/{id}/submit-application [post]
func (h *ProspectHandler) SubmitApplication(c *gin.Context) {
	prospectIDStr := c.Param("id")
	prospectID, err := domain.ParseID(prospectIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid prospect ID", err)
		return
	}

	var req rentalServices.SubmitApplicationRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in token", nil)
		return
	}

	submittedBy, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in token", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := h.prospectService.SubmitApplication(
		ctx,
		prospectID,
		tenantID.(domain.ID),
		submittedBy.(domain.ID),
		req,
	)

	if err != nil {
		h.logger.Error("Failed to submit application",
			domain.Field{Key: "prospect_id", Value: prospectIDStr},
			domain.Field{Key: "error", Value: err.Error()})

		switch {
		case errors.Is(err, rentalServices.ErrProspectNotFound):
			presentation.SendErrorResponse(c, http.StatusNotFound, "Prospect not found", err)
		case errors.Is(err, rentalServices.ErrApplicationAlreadySubmitted):
			presentation.SendErrorResponse(c, http.StatusConflict, err.Error(), err)
		case errors.Is(err, rentalServices.ErrInvalidProspectData), errors.Is(err, rentalDomain.ErrApplicationValidation):
			// Missing/invalid application input is a client error, not a 500.
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to submit application", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Application submitted successfully", result)
}

// ApproveProspect approves a prospect for rental
// @Summary Approve prospect
// @Description Approve prospect after successful vetting
// @Tags Prospects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Prospect ID"
// @Param request body rentalServices.ApproveProspectRequest true "Approval request"
// @Success 200 {object} presentation.SuccessResponse{data=rentalServices.ProspectResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse "Invalid status transition"
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /prospects/{id}/approve [post]
func (h *ProspectHandler) ApproveProspect(c *gin.Context) {
	prospectIDStr := c.Param("id")
	prospectID, err := domain.ParseID(prospectIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid prospect ID", err)
		return
	}

	var req rentalServices.ApproveProspectRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in token", nil)
		return
	}

	approvedBy, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in token", nil)
		return
	}

	req.ApprovedBy = approvedBy.(domain.ID)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := h.prospectService.ApproveProspect(
		ctx,
		prospectID,
		tenantID.(domain.ID),
		req,
	)

	if err != nil {
		h.logger.Error("Failed to approve prospect",
			domain.Field{Key: "prospect_id", Value: prospectIDStr},
			domain.Field{Key: "error", Value: err.Error()})

		switch err {
		case rentalServices.ErrProspectNotFound:
			presentation.SendErrorResponse(c, http.StatusNotFound, "Prospect not found", err)
		case rentalServices.ErrInvalidStatusTransition,
			rentalServices.ErrApplicationNotSubmitted:
			presentation.SendErrorResponse(c, http.StatusConflict, err.Error(), err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to approve prospect", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Prospect approved successfully", result)
}

// RejectProspect rejects a prospect
// @Summary Reject prospect
// @Description Reject prospect after vetting or review
// @Tags Prospects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Prospect ID"
// @Param request body rentalServices.RejectProspectRequest true "Rejection request"
// @Success 200 {object} presentation.SuccessResponse{data=rentalServices.ProspectResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse "Invalid status transition"
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /prospects/{id}/reject [post]
func (h *ProspectHandler) RejectProspect(c *gin.Context) {
	prospectIDStr := c.Param("id")
	prospectID, err := domain.ParseID(prospectIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid prospect ID", err)
		return
	}

	var req rentalServices.RejectProspectRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in token", nil)
		return
	}

	rejectedBy, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in token", nil)
		return
	}

	req.RejectedBy = rejectedBy.(domain.ID)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := h.prospectService.RejectProspect(
		ctx,
		prospectID,
		tenantID.(domain.ID),
		req,
	)

	if err != nil {
		h.logger.Error("Failed to reject prospect",
			domain.Field{Key: "prospect_id", Value: prospectIDStr},
			domain.Field{Key: "error", Value: err.Error()})

		switch err {
		case rentalServices.ErrProspectNotFound:
			presentation.SendErrorResponse(c, http.StatusNotFound, "Prospect not found", err)
		case rentalServices.ErrInvalidStatusTransition:
			presentation.SendErrorResponse(c, http.StatusConflict, err.Error(), err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to reject prospect", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Prospect rejected successfully", result)
}

// ListProspects lists and searches prospects
// @Summary List/search prospects
// @Description List all prospects with optional filtering and pagination
// @Tags Prospects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "Filter by status" Enums(new, contacted, application_submitted, in_vetting, approved, rejected, converted)
// @Param source query string false "Filter by source" Enums(website, agent, referral, walk_in)
// @Param property_id query string false "Filter by interested property ID"
// @Param email query string false "Filter by email (partial match)"
// @Param phone query string false "Filter by phone (partial match)"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Success 200 {object} presentation.SuccessResponse{data=rentalServices.ProspectsListResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /prospects [get]
func (h *ProspectHandler) ListProspects(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in token", nil)
		return
	}

	// Parse query parameters
	status := c.Query("status")
	source := c.Query("source")
	propertyIDStr := c.Query("property_id")
	email := c.Query("email")
	phone := c.Query("phone")

	var page, limit int = 1, 20
	if pageParam := c.Query("page"); pageParam != "" {
		if p, err := strconv.Atoi(pageParam); err == nil && p > 0 {
			page = p
		}
	}
	if limitParam := c.Query("limit"); limitParam != "" {
		if l, err := strconv.Atoi(limitParam); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	// Build search criteria using domain type
	criteria := rentalDomain.ProspectSearchCriteria{
		TenantID: tenantID.(domain.ID),
		Limit:    limit,
		Offset:   (page - 1) * limit,
	}

	if status != "" {
		prospectStatus := rentalDomain.ProspectStatus(status)
		criteria.Status = &prospectStatus
	}
	if source != "" {
		criteria.Source = &source
	}
	if email != "" {
		criteria.Email = &email
	}
	if phone != "" {
		criteria.Phone = &phone
	}
	if propertyIDStr != "" {
		propertyID, err := domain.ParseID(propertyIDStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
			return
		}
		criteria.InterestedPropertyID = &propertyID
	}

	result, err := h.prospectService.SearchProspects(ctx, criteria)
	if err != nil {
		h.logger.Error("Failed to list prospects",
			domain.Field{Key: "tenant_id", Value: tenantID},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list prospects", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Prospects retrieved successfully", result)
}

// GetVettingStatus retrieves vetting workflow status for a prospect
// @Summary Get vetting status
// @Description Get detailed vetting workflow status and progress for a prospect
// @Tags Prospects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Prospect ID"
// @Success 200 {object} presentation.SuccessResponse{data=rentalServices.VettingStatusResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /prospects/{id}/vetting-status [get]
func (h *ProspectHandler) GetVettingStatus(c *gin.Context) {
	prospectIDStr := c.Param("id")
	prospectID, err := domain.ParseID(prospectIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid prospect ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in token", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := h.prospectService.GetVettingStatus(ctx, prospectID, tenantID.(domain.ID))
	if err != nil {
		h.logger.Error("Failed to get vetting status",
			domain.Field{Key: "prospect_id", Value: prospectIDStr},
			domain.Field{Key: "error", Value: err.Error()})

		if err == rentalServices.ErrProspectNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Prospect not found", err)
		} else {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get vetting status", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Vetting status retrieved successfully", result)
}

// StartVetting transitions an applicant to in_vetting status
// @Summary Start vetting process
// @Description Move an applicant into the vetting process
// @Tags Prospects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Prospect ID"
// @Param request body rentalServices.StartVettingRequest true "Start vetting request"
// @Success 200 {object} presentation.SuccessResponse{data=rentalServices.VettingWorkflowResponse}
// @Router /prospects/{id}/start-vetting [post]
func (h *ProspectHandler) StartVetting(c *gin.Context) {
	prospectIDStr := c.Param("id")
	prospectID, err := domain.ParseID(prospectIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid prospect ID", err)
		return
	}

	var req rentalServices.StartVettingRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		// Default to standard workflow if no body provided
		req = rentalServices.StartVettingRequest{
			WorkflowType: rentalDomain.WorkflowTypeStandard,
		}
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in token", nil)
		return
	}

	startedBy, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in token", nil)
		return
	}

	req.ProspectID = prospectID
	req.StartedBy = startedBy.(domain.ID)
	if req.WorkflowType == "" {
		req.WorkflowType = rentalDomain.WorkflowTypeStandard
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := h.vettingService.StartVetting(ctx, req, tenantID.(domain.ID))
	if err != nil {
		h.logger.Error("Failed to start vetting",
			domain.Field{Key: "prospect_id", Value: prospectIDStr},
			domain.Field{Key: "error", Value: err.Error()})

		switch err {
		case rentalServices.ErrVettingCannotBeStarted:
			presentation.SendErrorResponse(c, http.StatusConflict, "Cannot start vetting: application not submitted", err)
		case rentalServices.ErrVettingAlreadyInProgress:
			presentation.SendErrorResponse(c, http.StatusConflict, "Vetting is already in progress", err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to start vetting", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Vetting started successfully", result)
}

// TransitionProspect performs a unified status transition on a prospect using the
// config-driven workflow engine.
// @Summary Transition prospect status
// @Description Perform a workflow-driven status transition on a prospect. Use GET /{id}/transitions to discover which actions are currently available.
// @Tags Prospects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Prospect ID"
// @Param request body rentalServices.TransitionProspectRequest true "Transition request"
// @Success 200 {object} presentation.SuccessResponse{data=rentalServices.ProspectResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse "Action not available for current status"
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /prospects/{id}/transition [post]
func (h *ProspectHandler) TransitionProspect(c *gin.Context) {
	prospectIDStr := c.Param("id")
	prospectID, err := domain.ParseID(prospectIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid prospect ID", err)
		return
	}

	var req rentalServices.TransitionProspectRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in token", nil)
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in token", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := h.prospectService.TransitionProspect(
		ctx,
		prospectID,
		tenantID.(domain.ID),
		userID.(domain.ID),
		&req,
	)

	if err != nil {
		h.logger.Error("Failed to transition prospect",
			domain.Field{Key: "prospect_id", Value: prospectIDStr},
			domain.Field{Key: "action", Value: req.Action},
			domain.Field{Key: "error", Value: err.Error()})

		// Use errors.Is for wrapped sentinels (createDraftLeaseForProspect wraps
		// lease-service errors with fmt.Errorf("failed to create draft lease: %w", …)).
		switch {
		case errors.Is(err, rentalServices.ErrProspectNotFound):
			presentation.SendErrorResponse(c, http.StatusNotFound, "Prospect not found", err)
		case errors.Is(err, rentalServices.ErrTransitionActionNotAvailable),
			errors.Is(err, rentalServices.ErrInvalidStatusTransition):
			presentation.SendErrorResponse(c, http.StatusConflict, err.Error(), err)
		case errors.Is(err, rentalServices.ErrInvalidProspectData):
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		case errors.Is(err, rentalServices.ErrNoRentalEngagement),
			errors.Is(err, rentalServices.ErrNoActiveRentalEngagement):
			// The selected property has no rental engagement of its own — the prospect
			// can't be converted to a renter for this property. Surface as 409 with a
			// stable code the FE maps to a localized message.
			presentation.SendErrorResponseWithCode(c, http.StatusConflict,
				"PROPERTY_NO_RENTAL_ENGAGEMENT",
				"Selected property has no active rental engagement; lease cannot be created",
				err)
		default:
			if sendProformaDomainError(c, err) { // e.g. PROFORMA_NOT_AGREED at create_lease
				return
			}
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to transition prospect", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Prospect transitioned successfully", result)
}

// GetAvailableTransitions returns the list of workflow actions available for the
// prospect's current status.
// @Summary Get available transitions
// @Description List the workflow actions that can be applied to a prospect given its current status and the tenant's effective workflow configuration.
// @Tags Prospects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Prospect ID"
// @Success 200 {object} presentation.SuccessResponse{data=map[string]interface{}}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /prospects/{id}/transitions [get]
func (h *ProspectHandler) GetAvailableTransitions(c *gin.Context) {
	prospectIDStr := c.Param("id")
	prospectID, err := domain.ParseID(prospectIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid prospect ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in token", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	prospect, err := h.prospectService.GetProspectByID(ctx, prospectID, tenantID.(domain.ID))
	if err != nil {
		h.logger.Error("Failed to retrieve prospect for transitions",
			domain.Field{Key: "prospect_id", Value: prospectIDStr},
			domain.Field{Key: "error", Value: err.Error()})

		if err == rentalServices.ErrProspectNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Prospect not found", err)
		} else {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve prospect", err)
		}
		return
	}

	transitions, err := h.prospectService.GetAvailableTransitions(ctx, prospect.Prospect.Status, tenantID.(domain.ID))
	if err != nil {
		h.logger.Error("Failed to get available transitions",
			domain.Field{Key: "prospect_id", Value: prospectIDStr},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get available transitions", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Available transitions retrieved successfully", gin.H{
		"current_status": prospect.Prospect.Status,
		"workflow_type":  "prospect_to_renter",
		"transitions":    transitions,
	})
}

// ConvertToRenter converts an approved prospect to an active renter
// @Summary Convert prospect to renter
// @Description Convert an approved prospect to an active renter profile
// @Tags Prospects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Prospect ID"
// @Param request body rentalServices.ConvertToRenterRequest true "Conversion request"
// @Success 200 {object} presentation.SuccessResponse{data=rentalServices.ProspectResponse}
// @Router /prospects/{id}/convert-to-renter [post]
func (h *ProspectHandler) ConvertToRenter(c *gin.Context) {
	prospectIDStr := c.Param("id")
	prospectID, err := domain.ParseID(prospectIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid prospect ID", err)
		return
	}

	var req rentalServices.ConvertToRenterRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in token", nil)
		return
	}

	convertedBy, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in token", nil)
		return
	}

	req.ConvertedBy = convertedBy.(domain.ID)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := h.prospectService.ConvertToRenter(ctx, prospectID, tenantID.(domain.ID), req)
	if err != nil {
		h.logger.Error("Failed to convert prospect to renter",
			domain.Field{Key: "prospect_id", Value: prospectIDStr},
			domain.Field{Key: "error", Value: err.Error()})

		switch err {
		case rentalServices.ErrProspectNotFound:
			presentation.SendErrorResponse(c, http.StatusNotFound, "Prospect not found", err)
		case rentalServices.ErrInvalidStatusTransition, rentalServices.ErrProspectNotApproved, rentalServices.ErrProspectAlreadyConverted:
			// Domain state guards are client conflicts (409), not server errors —
			// consistent with Approve/StartVetting (which already return 409).
			presentation.SendErrorResponse(c, http.StatusConflict, err.Error(), err)
		default:
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to convert prospect to renter", err)
		}
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Prospect converted to renter successfully", result)
}
