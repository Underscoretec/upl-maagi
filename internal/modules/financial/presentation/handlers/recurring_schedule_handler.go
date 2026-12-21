package handlers

import (
	"log"
	"net/http"

	"time"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// PatchSchedule is the PATCH /recurring-schedules/:id dispatcher (no action verbs
// in URLs — API item 8). It peeks the `action` field and routes to the matching
// lifecycle handler, or to a partial field update when absent. Supersedes the
// POST /recurring-schedules/:id/{pause,resume,cancel} routes.
//
// @Summary Update recurring invoice schedule or perform an action
// @Description PATCH with `{"action":"pause|resume|cancel"}` to transition; omit `action` for a partial field update. Supersedes the POST /recurring-schedules/:id/{pause,resume,cancel} verbs.
// @Tags recurring-schedules
// @Accept json
// @Produce json
// @Param id path string true "Schedule ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /recurring-schedules/{id} [patch]
func (h *RecurringScheduleHandler) PatchSchedule(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	// ShouldBindBodyWith caches the body so the delegated handler can re-read it.
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	switch peek.Action {
	case "":
		h.UpdateSchedule(c) // no action → partial field update
	case "pause":
		h.PauseSchedule(c)
	case "resume":
		h.ResumeSchedule(c)
	case "cancel":
		h.CancelSchedule(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected pause, resume, or cancel", nil)
	}
}

// RecurringScheduleHandler handles HTTP requests for recurring invoice schedules
type RecurringScheduleHandler struct {
	scheduleService   *services.RecurringScheduleService
	generationService *services.RecurringInvoiceGenerationService
	logger            sharedDomain.Logger
}

// NewRecurringScheduleHandler creates a new recurring schedule handler
func NewRecurringScheduleHandler(
	scheduleService *services.RecurringScheduleService,
	generationService *services.RecurringInvoiceGenerationService,
	logger sharedDomain.Logger,
) *RecurringScheduleHandler {
	return &RecurringScheduleHandler{
		scheduleService:   scheduleService,
		generationService: generationService,
		logger:            logger,
	}
}

// CreateSchedule creates a new recurring invoice schedule
// @Summary Create recurring invoice schedule
// @Description Create a new recurring invoice schedule
// @Tags recurring-schedules
// @Accept json
// @Produce json
// @Param request body CreateScheduleRequest true "Schedule creation request"
// @Success 201 {object} RecurringScheduleResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /recurring-schedules [post]
func (h *RecurringScheduleHandler) CreateSchedule(c *gin.Context) {
	var request CreateScheduleRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Get tenant and user from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	// Parse IDs
	log.Println("tenantID:", tenantID, "userID:", userID)
	tenant, ok := tenantID.(sharedDomain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", nil)
		return
	}

	user, ok := userID.(sharedDomain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	// Convert request to service request
	serviceRequest := services.CreateScheduleRequest{
		Name:               request.Name,
		Description:        request.Description,
		ClientID:           request.ClientID,
		ClientName:         request.ClientName,
		ClientEmail:        request.ClientEmail,
		ClientPhone:        request.ClientPhone,
		InvoiceTitle:       request.InvoiceTitle,
		InvoiceDescription: request.InvoiceDescription,
		Currency:           request.Currency,
		Frequency:          request.Frequency,
		Interval:           request.Interval,
		StartDate:          request.StartDate,
		EndDate:            request.EndDate,
		DaysInAdvance:      request.DaysInAdvance,
		DueDaysOffset:      request.DueDaysOffset,
		AutoSend:           request.AutoSend,
		MaxOccurrences:     request.MaxOccurrences,
		PropertyID:         request.PropertyID,
		ContractID:         request.ContractID,
		ProjectID:          request.ProjectID,
		Items:              request.Items,
		TaxRate:            request.TaxRate,
		PaymentTerms:       request.PaymentTerms,
		PaymentMethods:     request.PaymentMethods,
		Template:           request.Template,
		Language:           request.Language,
		Notes:              request.Notes,
		Terms:              request.Terms,
		Tags:               request.Tags,
	}

	// Create schedule
	schedule, err := h.scheduleService.CreateSchedule(c.Request.Context(), serviceRequest, tenant, user)
	if err != nil {
		h.logger.Error("Failed to create recurring schedule",
			sharedDomain.Field{Key: "tenant_id", Value: tenant.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})

		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, domainErr)
			return
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create recurring schedule", err)
		return
	}

	// Return response
	response := h.toScheduleResponse(schedule)
	presentation.SendSuccessResponse(c, http.StatusCreated, "Recurring schedule created successfully", response)
}

// GetSchedule retrieves a recurring schedule by ID
// @Summary Get recurring invoice schedule
// @Description Get a specific recurring invoice schedule by ID
// @Tags recurring-schedules
// @Produce json
// @Param id path string true "Schedule ID"
// @Success 200 {object} RecurringScheduleResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /recurring-schedules/{id} [get]
func (h *RecurringScheduleHandler) GetSchedule(c *gin.Context) {
	scheduleID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid schedule ID", err)
		return
	}

	tenantID, tenant, err := h.getTenantFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	schedule, err := h.scheduleService.GetScheduleByID(c.Request.Context(), scheduleID, tenant)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok && domainErr.Type == "schedule_not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Schedule not found", err)
			return
		}

		h.logger.Error("Failed to get recurring schedule",
			sharedDomain.Field{Key: "schedule_id", Value: scheduleID.String()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get recurring schedule", err)
		return
	}

	response := h.toScheduleResponse(schedule)
	presentation.SendSuccessResponse(c, http.StatusOK, "Schedule retrieved successfully", response)
}

// UpdateSchedule updates an existing recurring schedule
// @Summary Update recurring invoice schedule
// @Description Update an existing recurring invoice schedule
// @Tags recurring-schedules
// @Accept json
// @Produce json
// @Param id path string true "Schedule ID"
// @Param request body UpdateScheduleRequest true "Schedule update request"
// @Success 200 {object} RecurringScheduleResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /recurring-schedules/{id} [put]
func (h *RecurringScheduleHandler) UpdateSchedule(c *gin.Context) {
	scheduleID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid schedule ID", err)
		return
	}

	var request UpdateScheduleRequest
	// ShouldBindBodyWith (not ShouldBindJSON) so this works when reached via the
	// PatchSchedule dispatcher, which has already consumed+cached the body.
	if err := c.ShouldBindBodyWith(&request, binding.JSON); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	tenantID, tenant, err := h.getTenantFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	_, user, err := h.getUserFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Convert request to service request
	serviceRequest := services.UpdateScheduleRequest{
		Name:               request.Name,
		Description:        request.Description,
		ClientEmail:        request.ClientEmail,
		ClientPhone:        request.ClientPhone,
		InvoiceTitle:       request.InvoiceTitle,
		InvoiceDescription: request.InvoiceDescription,
		Currency:           request.Currency,
		Frequency:          request.Frequency,
		Interval:           request.Interval,
		EndDate:            request.EndDate,
		DaysInAdvance:      request.DaysInAdvance,
		DueDaysOffset:      request.DueDaysOffset,
		AutoSend:           request.AutoSend,
		MaxOccurrences:     request.MaxOccurrences,
		Items:              request.Items,
		TaxRate:            request.TaxRate,
		PaymentTerms:       request.PaymentTerms,
		PaymentMethods:     request.PaymentMethods,
		Template:           request.Template,
		Language:           request.Language,
		Notes:              request.Notes,
		Terms:              request.Terms,
		Tags:               request.Tags,
	}

	schedule, err := h.scheduleService.UpdateSchedule(c.Request.Context(), scheduleID, serviceRequest, tenant, user)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok && domainErr.Type == "schedule_not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Schedule not found", err)
			return
		}

		h.logger.Error("Failed to update recurring schedule",
			sharedDomain.Field{Key: "schedule_id", Value: scheduleID.String()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update recurring schedule", err)
		return
	}

	response := h.toScheduleResponse(schedule)
	presentation.SendSuccessResponse(c, http.StatusOK, "Schedule updated successfully", response)
}

// PauseSchedule pauses a recurring schedule
// @Summary Pause recurring invoice schedule
// @Description Pause a recurring invoice schedule
// @Tags recurring-schedules
// @Produce json
// @Param id path string true "Schedule ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /recurring-schedules/{id}/pause [post]
func (h *RecurringScheduleHandler) PauseSchedule(c *gin.Context) {
	scheduleID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid schedule ID", err)
		return
	}

	tenantID, tenant, err := h.getTenantFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	_, user, err := h.getUserFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	err = h.scheduleService.PauseSchedule(c.Request.Context(), scheduleID, tenant, user)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok && domainErr.Type == "schedule_not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Schedule not found", err)
			return
		}

		h.logger.Error("Failed to pause recurring schedule",
			sharedDomain.Field{Key: "schedule_id", Value: scheduleID.String()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to pause recurring schedule", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Schedule paused successfully", nil)
}

// ResumeSchedule resumes a paused recurring schedule
// @Summary Resume recurring invoice schedule
// @Description Resume a paused recurring invoice schedule
// @Tags recurring-schedules
// @Produce json
// @Param id path string true "Schedule ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /recurring-schedules/{id}/resume [post]
func (h *RecurringScheduleHandler) ResumeSchedule(c *gin.Context) {
	scheduleID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid schedule ID", err)
		return
	}

	tenantID, tenant, err := h.getTenantFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	_, user, err := h.getUserFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	err = h.scheduleService.ResumeSchedule(c.Request.Context(), scheduleID, tenant, user)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok && domainErr.Type == "schedule_not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Schedule not found", err)
			return
		}

		h.logger.Error("Failed to resume recurring schedule",
			sharedDomain.Field{Key: "schedule_id", Value: scheduleID.String()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to resume recurring schedule", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Schedule resumed successfully", nil)
}

// CancelSchedule cancels a recurring schedule permanently
// @Summary Cancel recurring invoice schedule
// @Description Cancel a recurring invoice schedule permanently
// @Tags recurring-schedules
// @Produce json
// @Param id path string true "Schedule ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /recurring-schedules/{id}/cancel [post]
func (h *RecurringScheduleHandler) CancelSchedule(c *gin.Context) {
	scheduleID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid schedule ID", err)
		return
	}

	tenantID, tenant, err := h.getTenantFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	_, user, err := h.getUserFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	err = h.scheduleService.CancelSchedule(c.Request.Context(), scheduleID, tenant, user)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok && domainErr.Type == "schedule_not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Schedule not found", err)
			return
		}

		h.logger.Error("Failed to cancel recurring schedule",
			sharedDomain.Field{Key: "schedule_id", Value: scheduleID.String()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to cancel recurring schedule", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Schedule cancelled successfully", nil)
}

// ListSchedules retrieves recurring schedules with pagination and filtering
// @Summary List recurring invoice schedules
// @Description Get a list of recurring invoice schedules with pagination and filtering
// @Tags recurring-schedules
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Param status query string false "Filter by status"
// @Param client_id query string false "Filter by client ID"
// @Success 200 {object} presentation.SuccessResponse{data=[]RecurringScheduleResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /recurring-schedules [get]
func (h *RecurringScheduleHandler) ListSchedules(c *gin.Context) {
	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	// Parse filters
	var status *domain.RecurringScheduleStatus
	if statusStr := c.Query("status"); statusStr != "" {
		parsedStatus, err := domain.ParseRecurringScheduleStatus(statusStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid status filter", err)
			return
		}
		status = &parsedStatus
	}

	var clientID *sharedDomain.ID
	if clientIDStr := c.Query("client_id"); clientIDStr != "" {
		parsedClientID, err := sharedDomain.ParseID(clientIDStr)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid client ID filter", err)
			return
		}
		clientID = &parsedClientID
	}

	tenantID, tenant, err := h.getTenantFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	schedules, total, err := h.scheduleService.GetSchedules(c.Request.Context(), tenant, pp.PageSize, pp.Offset(), status, clientID)
	if err != nil {
		h.logger.Error("Failed to list recurring schedules",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list recurring schedules", err)
		return
	}

	// Convert to response
	responses := make([]RecurringScheduleResponse, 0, len(schedules))
	for _, schedule := range schedules {
		responses = append(responses, h.toScheduleResponse(schedule))
	}

	presentation.SendPaginatedResponse(c, "Schedules retrieved successfully", responses, total, pp.Page, pp.PageSize)
}

// PreviewInvoice generates a preview of the next invoice for a schedule
// @Summary Preview next invoice
// @Description Generate a preview of what the next invoice would look like for a schedule
// @Tags recurring-schedules
// @Produce json
// @Param id path string true "Schedule ID"
// @Success 200 {object} InvoicePreviewResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /recurring-schedules/{id}/preview [get]
func (h *RecurringScheduleHandler) PreviewInvoice(c *gin.Context) {
	scheduleID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid schedule ID", err)
		return
	}

	tenantID, tenant, err := h.getTenantFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	preview, err := h.generationService.PreviewInvoiceFromSchedule(c.Request.Context(), scheduleID, tenant)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok && domainErr.Type == "unauthorized" {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Schedule not found", err)
			return
		}

		h.logger.Error("Failed to preview invoice from schedule",
			sharedDomain.Field{Key: "schedule_id", Value: scheduleID.String()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to preview invoice", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invoice preview generated successfully", preview)
}

// GetScheduleStats retrieves statistics for recurring schedules
// @Summary Get schedule statistics
// @Description Get statistics about recurring invoice schedules
// @Tags recurring-schedules
// @Produce json
// @Success 200 {object} ScheduleStatsResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /recurring-schedules/stats [get]
func (h *RecurringScheduleHandler) GetScheduleStats(c *gin.Context) {
	tenantID, tenant, err := h.getTenantFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	stats, err := h.scheduleService.GetScheduleStats(c.Request.Context(), tenant)
	if err != nil {
		h.logger.Error("Failed to get schedule stats",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get schedule statistics", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Schedule statistics retrieved successfully", stats)
}

// Helper methods

func (h *RecurringScheduleHandler) getTenantFromContext(c *gin.Context) (string, sharedDomain.ID, error) {
	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		return "", sharedDomain.ID{}, sharedDomain.NewDomainError("unauthorized", "tenant_id not found")
	}

	// Try to get as domain.ID first
	if tenantID, ok := tenantIDVal.(sharedDomain.ID); ok {
		return tenantID.String(), tenantID, nil
	}

	// Fallback to string and parse
	tenantIDStr, ok := tenantIDVal.(string)
	if !ok {
		return "", sharedDomain.ID{}, sharedDomain.NewDomainError("invalid_tenant", "tenant_id is not a valid type")
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		return "", sharedDomain.ID{}, sharedDomain.NewDomainError("invalid_tenant", "Invalid tenant ID")
	}

	return tenantIDStr, tenantID, nil
}

func (h *RecurringScheduleHandler) getUserFromContext(c *gin.Context) (string, sharedDomain.ID, error) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		return "", sharedDomain.ID{}, sharedDomain.NewDomainError("unauthorized", "user_id not found")
	}

	// Try to get as domain.ID first
	if userID, ok := userIDVal.(sharedDomain.ID); ok {
		return userID.String(), userID, nil
	}

	// Fallback to string and parse
	userIDStr, ok := userIDVal.(string)
	if !ok {
		return "", sharedDomain.ID{}, sharedDomain.NewDomainError("invalid_user", "user_id is not a valid type")
	}

	userID, err := sharedDomain.ParseID(userIDStr)
	if err != nil {
		return "", sharedDomain.ID{}, sharedDomain.NewDomainError("invalid_user", "Invalid user ID")
	}

	return userIDStr, userID, nil
}

func (h *RecurringScheduleHandler) toScheduleResponse(schedule *domain.RecurringInvoiceSchedule) RecurringScheduleResponse {
	items, _ := schedule.GetItemsTemplate()

	return RecurringScheduleResponse{
		ID:                 schedule.ID,
		Name:               schedule.Name,
		Description:        schedule.Description,
		ClientID:           schedule.ClientID,
		ClientName:         schedule.ClientName,
		ClientSalutation:   schedule.ClientSalutation,
		ClientEmail:        schedule.ClientEmail,
		ClientPhone:        schedule.ClientPhone,
		InvoiceTitle:       schedule.InvoiceTitle,
		InvoiceDescription: schedule.InvoiceDescription,
		Currency:           schedule.Currency,
		Frequency:          schedule.Frequency,
		Interval:           schedule.Interval,
		StartDate:          schedule.StartDate,
		EndDate:            schedule.EndDate,
		NextGeneration:     schedule.NextGeneration,
		DaysInAdvance:      schedule.DaysInAdvance,
		DueDaysOffset:      schedule.DueDaysOffset,
		AutoSend:           schedule.AutoSend,
		Status:             schedule.Status,
		MaxOccurrences:     schedule.MaxOccurrences,
		CurrentOccurrence:  schedule.CurrentOccurrence,
		PropertyID:         schedule.PropertyID,
		ContractID:         schedule.ContractID,
		ProjectID:          schedule.ProjectID,
		Items:              items,
		TaxRate:            schedule.TaxRate,
		PaymentTerms:       schedule.PaymentTerms,
		PaymentMethods:     schedule.PaymentMethods,
		Template:           schedule.Template,
		Language:           schedule.Language,
		Notes:              schedule.Notes,
		Terms:              schedule.Terms,
		LastGeneratedAt:    schedule.LastGeneratedAt,
		LastInvoiceID:      schedule.LastInvoiceID,
		TotalGenerated:     schedule.TotalGenerated,
		LastError:          schedule.LastError,
		FailureCount:       schedule.FailureCount,
		Tags:               schedule.Tags,
		CreatedAt:          schedule.CreatedAt,
		UpdatedAt:          schedule.UpdatedAt,
		CreatedBy:          schedule.CreatedBy,
		UpdatedBy:          schedule.UpdatedBy,
	}
}

// TriggerGeneration manually triggers invoice generation for testing
// @Summary Manually trigger invoice generation
// @Description Manually trigger invoice generation for all due schedules (testing/admin only)
// @Tags recurring-schedules
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /recurring-schedules/trigger-generation [post]
func (h *RecurringScheduleHandler) TriggerGeneration(c *gin.Context) {
	// Get tenant context
	tenantName, tenantID, err := h.getTenantFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", err)
		return
	}

	h.logger.Info("Manual generation trigger requested",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "tenant_name", Value: tenantName},
		sharedDomain.Field{Key: "triggered_by", Value: c.GetString("user_id")})

	// Trigger generation for this tenant
	result, err := h.generationService.GenerateScheduledInvoices(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to generate scheduled invoices",
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate invoices", err)
		return
	}

	h.logger.Info("Manual generation completed successfully",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "total_schedules", Value: result.TotalSchedules},
		sharedDomain.Field{Key: "successful_generated", Value: result.SuccessfulGenerated})

	presentation.SendSuccessResponse(c, http.StatusOK, "Invoice generation triggered successfully", gin.H{
		"tenant_id":            tenantID,
		"total_schedules":      result.TotalSchedules,
		"successful_generated": result.SuccessfulGenerated,
		"failed_generated":     result.FailedGenerated,
		"generated_invoices":   result.GeneratedInvoices,
		"errors":               result.Errors,
		"duration":             result.Duration.String(),
		"triggered_by":         c.GetString("user_id"),
		"triggered_at":         time.Now().UTC(),
	})
}

// GenerateImmediateAndSchedule generates an invoice immediately and creates a recurring schedule
// @Summary Generate invoice immediately and create recurring schedule
// @Description Generates a PDF invoice immediately and creates a recurring schedule for future automated invoice generation
// @Tags recurring-schedules
// @Accept json
// @Produce json
// @Param request body GenerateImmediateAndScheduleRequest true "Generate and schedule request"
// @Success 201 {object} GenerateImmediateAndScheduleResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /recurring-schedules/generate-and-schedule [post]
func (h *RecurringScheduleHandler) GenerateImmediateAndSchedule(c *gin.Context) {
	var request GenerateImmediateAndScheduleRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Get tenant and user from context
	tenantName, tenantID, err := h.getTenantFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", err)
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in context", nil)
		return
	}

	user, ok := userID.(sharedDomain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	h.logger.Info("Processing immediate invoice generation and schedule creation",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
		sharedDomain.Field{Key: "tenant_name", Value: tenantName},
		sharedDomain.Field{Key: "user_id", Value: user},
		sharedDomain.Field{Key: "client_id", Value: request.ClientID},
		sharedDomain.Field{Key: "schedule_name", Value: request.ScheduleName})

	// Convert handler request to service request
	serviceRequest := services.GenerateImmediateAndScheduleRequest{
		ClientID:            request.ClientID,
		ClientName:          request.ClientName,
		ClientEmail:         request.ClientEmail,
		ClientPhone:         request.ClientPhone,
		InvoiceTitle:        request.InvoiceTitle,
		InvoiceDescription:  request.InvoiceDescription,
		Currency:            request.Currency,
		TaxRate:             request.TaxRate,
		Items:               h.convertItemTemplateToInvoiceItems(request.Items),
		ScheduleName:        request.ScheduleName,
		ScheduleDescription: request.ScheduleDescription,
		Frequency:           request.Frequency,
		Interval:            request.Interval,
		StartDate:           request.StartDate,
		EndDate:             request.EndDate,
		DaysInAdvance:       request.DaysInAdvance,
		DueDaysOffset:       request.DueDaysOffset,
		AutoSend:            request.AutoSend,
		MaxOccurrences:      request.MaxOccurrences,
		PropertyID:          request.PropertyID,
		ContractID:          request.ContractID,
		ProjectID:           request.ProjectID,
		PaymentTerms:        request.PaymentTerms,
		PaymentMethods:      request.PaymentMethods,
		Template:            request.Template,
		Language:            request.Language,
		Notes:               request.Notes,
		Terms:               request.Terms,
		Tags:                request.Tags,
	}

	// Call the service to generate immediate invoice and create schedule
	result, err := h.generationService.GenerateImmediateInvoiceAndSchedule(
		c.Request.Context(),
		serviceRequest,
		tenantID,
		user,
	)

	if err != nil {
		h.logger.Error("Failed to generate immediate invoice and create schedule",
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate invoice and create schedule", err)
		return
	}

	h.logger.Info("Successfully generated immediate invoice and created schedule",
		sharedDomain.Field{Key: "invoice_id", Value: result.InvoiceID},
		sharedDomain.Field{Key: "invoice_number", Value: result.InvoiceNumber},
		sharedDomain.Field{Key: "schedule_id", Value: result.ScheduleID},
		sharedDomain.Field{Key: "next_generation", Value: result.NextGenerationAt})

	// Build response
	response := GenerateImmediateAndScheduleResponse{
		Success:          true,
		Message:          result.Message,
		InvoiceID:        result.InvoiceID,
		InvoiceNumber:    result.InvoiceNumber,
		ScheduleID:       result.ScheduleID,
		ScheduleName:     request.ScheduleName,
		PDFGenerated:     result.PDFGenerated,
		EmailSent:        result.EmailSent,
		NextGenerationAt: result.NextGenerationAt,
		TotalAmount:      result.TotalAmount,
		Invoice: &InvoiceResponse{
			ID:            result.Invoice.ID,
			InvoiceNumber: result.Invoice.InvoiceNumber,
			ClientName:    result.Invoice.ClientName,
			TotalAmount:   result.Invoice.TotalAmount,
			Currency:      result.Invoice.Currency,
			Status:        string(result.Invoice.Status),
			DueDate:       result.Invoice.DueDate,
			CreatedAt:     result.Invoice.CreatedAt,
		},
		Schedule: h.convertToScheduleResponse(result.Schedule),
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, response.Message, response)
}

// Helper function to convert item templates to invoice items
func (h *RecurringScheduleHandler) convertItemTemplateToInvoiceItems(templates []domain.InvoiceItemTemplate) []services.CreateInvoiceItemRequest {
	items := make([]services.CreateInvoiceItemRequest, len(templates))
	for i, template := range templates {
		items[i] = services.CreateInvoiceItemRequest{
			Description: template.Description,
			Quantity:    template.Quantity,
			UnitPrice:   template.UnitPrice,
			TaxRate:     template.TaxRate,
			Category:    template.Category,
			ProductCode: template.ProductCode,
			PropertyID:  template.PropertyID,
			ServiceID:   template.ServiceID,
		}
	}
	return items
}

// Helper function to convert schedule to response
func (h *RecurringScheduleHandler) convertToScheduleResponse(schedule *domain.RecurringInvoiceSchedule) *RecurringScheduleResponse {
	items, _ := schedule.GetItemsTemplate()
	return &RecurringScheduleResponse{
		ID:                 schedule.ID,
		Name:               schedule.Name,
		Description:        schedule.Description,
		ClientID:           schedule.ClientID,
		ClientName:         schedule.ClientName,
		ClientSalutation:   schedule.ClientSalutation,
		ClientEmail:        schedule.ClientEmail,
		ClientPhone:        schedule.ClientPhone,
		InvoiceTitle:       schedule.InvoiceTitle,
		InvoiceDescription: schedule.InvoiceDescription,
		Currency:           schedule.Currency,
		Frequency:          schedule.Frequency,
		Interval:           schedule.Interval,
		StartDate:          schedule.StartDate,
		EndDate:            schedule.EndDate,
		NextGeneration:     schedule.NextGeneration,
		DaysInAdvance:      schedule.DaysInAdvance,
		DueDaysOffset:      schedule.DueDaysOffset,
		AutoSend:           schedule.AutoSend,
		Status:             schedule.Status,
		MaxOccurrences:     schedule.MaxOccurrences,
		CurrentOccurrence:  schedule.CurrentOccurrence,
		PropertyID:         schedule.PropertyID,
		ContractID:         schedule.ContractID,
		ProjectID:          schedule.ProjectID,
		Items:              items,
		TaxRate:            schedule.TaxRate,
		PaymentTerms:       schedule.PaymentTerms,
		PaymentMethods:     schedule.PaymentMethods,
		Template:           schedule.Template,
		Language:           schedule.Language,
		Notes:              schedule.Notes,
		Terms:              schedule.Terms,
		LastGeneratedAt:    schedule.LastGeneratedAt,
		LastInvoiceID:      schedule.LastInvoiceID,
		TotalGenerated:     schedule.TotalGenerated,
		LastError:          schedule.LastError,
		FailureCount:       schedule.FailureCount,
		Tags:               schedule.Tags,
		CreatedAt:          schedule.CreatedAt,
		UpdatedAt:          schedule.UpdatedAt,
		CreatedBy:          schedule.CreatedBy,
		UpdatedBy:          schedule.UpdatedBy,
	}
}
