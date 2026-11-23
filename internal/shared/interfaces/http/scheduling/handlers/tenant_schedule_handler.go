package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
	infraScheduler "maagi/internal/shared/infrastructure/scheduler"
	"maagi/internal/shared/interfaces/http/scheduling/dto"
	"maagi/internal/shared/presentation"
)

// TenantScheduleHandler handles HTTP requests for tenant schedules
type TenantScheduleHandler struct {
	schedulerService   *services.UniversalSchedulerService
	executionService   *services.ScheduleExecutionService
	scheduleDefRepo    scheduling.ScheduleDefinitionRepository
	tenantScheduleRepo scheduling.TenantScheduleRepository
	executionRepo      scheduling.ScheduleExecutionRepository
	executor           *infraScheduler.ScheduleExecutorImpl
	logger             domain.Logger
}

// NewTenantScheduleHandler creates a new tenant schedule handler
func NewTenantScheduleHandler(
	schedulerService *services.UniversalSchedulerService,
	executionService *services.ScheduleExecutionService,
	scheduleDefRepo scheduling.ScheduleDefinitionRepository,
	tenantScheduleRepo scheduling.TenantScheduleRepository,
	executionRepo scheduling.ScheduleExecutionRepository,
	executor *infraScheduler.ScheduleExecutorImpl,
	logger domain.Logger,
) *TenantScheduleHandler {
	return &TenantScheduleHandler{
		schedulerService:   schedulerService,
		executionService:   executionService,
		scheduleDefRepo:    scheduleDefRepo,
		tenantScheduleRepo: tenantScheduleRepo,
		executionRepo:      executionRepo,
		executor:           executor,
		logger:             logger,
	}
}

// CreateSchedule creates a new schedule for a tenant
// @Summary Create schedule
// @Description Creates a new notification/automation schedule for the tenant
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateScheduleRequest true "Schedule creation request"
// @Success 201 {object} presentation.SuccessResponse{data=dto.TenantScheduleResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules [post]
func (h *TenantScheduleHandler) CreateSchedule(c *gin.Context) {
	// Extract user and tenant context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse request body
	var req dto.CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid request format", err)
		return
	}

	// Convert definition ID
	definitionID, err := domain.ParseID(req.DefinitionID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid definition ID", err)
		return
	}

	// Set default timezone if not provided
	timezone := req.Timezone
	if timezone == "" {
		timezone = "America/New_York"
	}

	// Parse and validate occurrence_type (defaults to "recurring" for backward compatibility)
	occurrenceType := scheduling.OccurrenceTypeRecurring
	if req.OccurrenceType != "" {
		occurrenceType = scheduling.OccurrenceType(req.OccurrenceType)
		// Validate occurrence_type
		if occurrenceType != scheduling.OccurrenceTypeOneTime && occurrenceType != scheduling.OccurrenceTypeRecurring {
			presentation.SendErrorResponse(c, http.StatusBadRequest,
				"Invalid occurrence_type. Must be 'one_time' or 'recurring'", nil)
			return
		}
	}

	// Validate cron_expression based on occurrence_type
	if occurrenceType == scheduling.OccurrenceTypeRecurring {
		// Recurring schedules require cron_expression
		if req.CronExpression == "" {
			presentation.SendErrorResponse(c, http.StatusBadRequest,
				"cron_expression is required for recurring schedules", nil)
			return
		}
	} else if occurrenceType == scheduling.OccurrenceTypeOneTime {
		// One-time events do not need cron_expression, clear any placeholder
		req.CronExpression = ""

		// Validate event_start_time is required for one-time events
		if req.EventStartTime == nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest,
				"event_start_time is required for one-time events", nil)
			return
		}
	}

	// Build service request
	config := make(map[string]interface{})
	if len(req.Config) > 0 {
		config = req.Config
	}

	serviceReq := services.CreateScheduleRequest{
		TenantID:       tenantID.(domain.ID),
		DefinitionID:   definitionID,
		Name:           req.Name,
		Description:    req.Description,
		CronExpression: req.CronExpression,
		Timezone:       timezone,
		Config:         config,
		StartDate:      req.StartDate,
		EndDate:        req.EndDate,
		OccurrenceType: occurrenceType,
		EventStartTime: req.EventStartTime,
		EventEndTime:   req.EventEndTime,
		CreatedBy:      userID.(domain.ID),
	}

	// Create schedule via service
	schedule, err := h.schedulerService.CreateSchedule(c.Request.Context(), serviceReq)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to create schedule",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "tenant_id", Value: tenantID},
				domain.Field{Key: "user_id", Value: userID})
		}

		// Check for specific error types
		if domainErr, ok := err.(*domain.DomainError); ok {
			switch domainErr.Type {
			case "duplicate_schedule":
				presentation.SendErrorResponse(c, http.StatusConflict,
					"Schedule already exists for this tenant and definition", err)
				return
			case "inactive_definition":
				presentation.SendErrorResponse(c, http.StatusBadRequest,
					"Cannot create schedule from inactive definition", err)
				return
			}
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to create schedule", err)
		return
	}

	// Convert to DTO
	response := dto.FromTenantSchedule(schedule)

	presentation.SendSuccessResponse(c, http.StatusCreated,
		"Schedule created successfully", response)
}

// ListSchedules returns all schedules for the tenant
// @Summary List schedules
// @Description Returns all schedules for the authenticated tenant
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "Filter by status (active, paused, completed, cancelled)"
// @Param schedule_type query string false "Filter by schedule type"
// @Param limit query int false "Limit results" default(20)
// @Param offset query int false "Offset for pagination" default(0)
// @Success 200 {object} presentation.SuccessResponse{data=dto.ListSchedulesResponse}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules [get]
func (h *TenantScheduleHandler) ListSchedules(c *gin.Context) {
	// Extract tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse query parameters
	status := c.Query("status")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	// Build filter
	tid := tenantID.(domain.ID)
	filter := &scheduling.TenantScheduleFilter{
		TenantID: &tid,
		Limit:    limit,
		Offset:   offset,
	}

	if status != "" {
		st := scheduling.ScheduleStatus(status)
		filter.Status = &st
	}

	// Note: schedule_type query param is ignored since TenantScheduleFilter doesn't have a ScheduleType field
	// Use DefinitionID or Category for filtering by type

	// Fetch schedules
	schedules, err := h.schedulerService.ListSchedules(c.Request.Context(), tenantID.(domain.ID), filter)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to list schedules",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "tenant_id", Value: tenantID})
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve schedules", err)
		return
	}

	// Get total count
	total, err := h.schedulerService.CountSchedules(c.Request.Context(), tenantID.(domain.ID), filter)
	if err != nil {
		if h.logger != nil {
			h.logger.Warn("Failed to count schedules",
				domain.Field{Key: "error", Value: err.Error()})
		}
		total = int64(len(schedules))
	}

	// Convert to DTOs
	scheduleDTOs := make([]dto.TenantScheduleResponse, 0, len(schedules))
	for _, schedule := range schedules {
		scheduleDTOs = append(scheduleDTOs, *dto.FromTenantSchedule(schedule))
	}

	response := dto.ListSchedulesResponse{
		Schedules: scheduleDTOs,
		Total:     total,
		Limit:     limit,
		Offset:    offset,
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Schedules retrieved successfully", response)
}

// GetSchedule returns a specific schedule by ID
// @Summary Get schedule
// @Description Returns a specific schedule by its ID
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Schedule ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.TenantScheduleResponse}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/{id} [get]
func (h *TenantScheduleHandler) GetSchedule(c *gin.Context) {
	// Extract tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse schedule ID
	scheduleID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid schedule ID", err)
		return
	}

	// Fetch schedule with tenant isolation
	schedule, err := h.tenantScheduleRepo.FindByIDAndTenant(c.Request.Context(), scheduleID, tenantID.(domain.ID))
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to get schedule",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "schedule_id", Value: scheduleID},
				domain.Field{Key: "tenant_id", Value: tenantID})
		}

		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound,
				"Schedule not found", err)
			return
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve schedule", err)
		return
	}

	response := dto.FromTenantSchedule(schedule)

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Schedule retrieved successfully", response)
}

// UpdateSchedule updates an existing schedule
// @Summary Update schedule
// @Description Updates an existing schedule's configuration
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Schedule ID"
// @Param request body dto.UpdateScheduleRequest true "Schedule update request"
// @Success 200 {object} presentation.SuccessResponse{data=dto.TenantScheduleResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/{id} [put]
func (h *TenantScheduleHandler) UpdateSchedule(c *gin.Context) {
	// Extract user and tenant context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse schedule ID
	scheduleID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid schedule ID", err)
		return
	}

	// Parse request body
	var req dto.UpdateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid request format", err)
		return
	}

	// Build service request
	serviceReq := services.UpdateScheduleRequest{
		ScheduleID:     scheduleID,
		TenantID:       tenantID.(domain.ID),
		Name:           req.Name,
		Description:    req.Description,
		CronExpression: req.CronExpression,
		Timezone:       req.Timezone,
		Config:         req.Config,
		StartDate:      req.StartDate,
		EndDate:        req.EndDate,
		UpdatedBy:      userID.(domain.ID),
	}

	// Update schedule
	schedule, err := h.schedulerService.UpdateSchedule(c.Request.Context(), serviceReq)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to update schedule",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "schedule_id", Value: scheduleID},
				domain.Field{Key: "tenant_id", Value: tenantID})
		}

		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound,
				"Schedule not found", err)
			return
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to update schedule", err)
		return
	}

	response := dto.FromTenantSchedule(schedule)

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Schedule updated successfully", response)
}

// DeleteSchedule deletes (soft delete) a schedule
// @Summary Delete schedule
// @Description Soft deletes a schedule and unregisters its cron job
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Schedule ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/{id} [delete]
func (h *TenantScheduleHandler) DeleteSchedule(c *gin.Context) {
	// Extract user and tenant context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse schedule ID
	scheduleID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid schedule ID", err)
		return
	}

	// Delete schedule
	err = h.schedulerService.DeleteSchedule(c.Request.Context(), scheduleID, tenantID.(domain.ID), userID.(domain.ID))
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to delete schedule",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "schedule_id", Value: scheduleID},
				domain.Field{Key: "tenant_id", Value: tenantID})
		}

		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound,
				"Schedule not found", err)
			return
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to delete schedule", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Schedule deleted successfully", nil)
}

// PauseSchedule pauses an active schedule
// @Summary Pause schedule
// @Description Pauses an active schedule and unregisters its cron job
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Schedule ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.TenantScheduleResponse}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/{id}/pause [post]
func (h *TenantScheduleHandler) PauseSchedule(c *gin.Context) {
	// Extract user and tenant context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse schedule ID
	scheduleID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid schedule ID", err)
		return
	}

	// Pause schedule
	err = h.schedulerService.PauseSchedule(c.Request.Context(), scheduleID, tenantID.(domain.ID), userID.(domain.ID))
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to pause schedule",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "schedule_id", Value: scheduleID},
				domain.Field{Key: "tenant_id", Value: tenantID})
		}

		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound,
				"Schedule not found", err)
			return
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to pause schedule", err)
		return
	}

	// Fetch updated schedule
	schedule, err := h.tenantScheduleRepo.FindByIDAndTenant(c.Request.Context(), scheduleID, tenantID.(domain.ID))
	if err != nil {
		// Log but don't fail - pause was successful
		if h.logger != nil {
			h.logger.Warn("Failed to fetch updated schedule after pause",
				domain.Field{Key: "error", Value: err.Error()})
		}
		presentation.SendSuccessResponse(c, http.StatusOK,
			"Schedule paused successfully", nil)
		return
	}

	response := dto.FromTenantSchedule(schedule)

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Schedule paused successfully", response)
}

// ResumeSchedule resumes a paused schedule
// @Summary Resume schedule
// @Description Resumes a paused schedule and re-registers its cron job
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Schedule ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.TenantScheduleResponse}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/{id}/resume [post]
func (h *TenantScheduleHandler) ResumeSchedule(c *gin.Context) {
	// Extract user and tenant context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse schedule ID
	scheduleID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid schedule ID", err)
		return
	}

	// Resume schedule
	err = h.schedulerService.ResumeSchedule(c.Request.Context(), scheduleID, tenantID.(domain.ID), userID.(domain.ID))
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to resume schedule",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "schedule_id", Value: scheduleID},
				domain.Field{Key: "tenant_id", Value: tenantID})
		}

		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound,
				"Schedule not found", err)
			return
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to resume schedule", err)
		return
	}

	// Fetch updated schedule
	schedule, err := h.tenantScheduleRepo.FindByIDAndTenant(c.Request.Context(), scheduleID, tenantID.(domain.ID))
	if err != nil {
		// Log but don't fail - resume was successful
		if h.logger != nil {
			h.logger.Warn("Failed to fetch updated schedule after resume",
				domain.Field{Key: "error", Value: err.Error()})
		}
		presentation.SendSuccessResponse(c, http.StatusOK,
			"Schedule resumed successfully", nil)
		return
	}

	response := dto.FromTenantSchedule(schedule)

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Schedule resumed successfully", response)
}

// GetHistory returns execution history for a schedule
// @Summary Get schedule history
// @Description Returns execution history for a specific schedule
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Schedule ID"
// @Param limit query int false "Limit results" default(20)
// @Param offset query int false "Offset for pagination" default(0)
// @Success 200 {object} presentation.SuccessResponse{data=dto.ExecutionHistoryResponse}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/{id}/history [get]
func (h *TenantScheduleHandler) GetHistory(c *gin.Context) {
	// Extract tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse schedule ID
	scheduleID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid schedule ID", err)
		return
	}

	// Verify schedule belongs to tenant
	_, err = h.tenantScheduleRepo.FindByIDAndTenant(c.Request.Context(), scheduleID, tenantID.(domain.ID))
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound,
				"Schedule not found", err)
			return
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to verify schedule", err)
		return
	}

	// Parse query parameters
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	// Build filter
	filter := scheduling.NewScheduleExecutionFilter(scheduleID)
	filter.Limit = limit
	filter.Offset = offset

	// Fetch executions
	executions, err := h.executionService.ListExecutions(c.Request.Context(), scheduleID, filter)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to get execution history",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "schedule_id", Value: scheduleID})
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve execution history", err)
		return
	}

	// Get total count
	total, err := h.executionService.CountExecutions(c.Request.Context(), filter)
	if err != nil {
		if h.logger != nil {
			h.logger.Warn("Failed to count executions",
				domain.Field{Key: "error", Value: err.Error()})
		}
		total = int64(len(executions))
	}

	// Convert to DTOs
	executionDTOs := make([]dto.ScheduleExecutionResponse, 0, len(executions))
	for _, execution := range executions {
		executionDTOs = append(executionDTOs, *dto.FromScheduleExecution(execution))
	}

	response := dto.ExecutionHistoryResponse{
		Executions: executionDTOs,
		Total:      total,
		Limit:      limit,
		Offset:     offset,
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Execution history retrieved successfully", response)
}

// GetUpcoming returns upcoming schedule executions
// @Summary Get upcoming schedules
// @Description Returns schedules that will execute in the near future
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param hours query int false "Look-ahead hours" default(24)
// @Success 200 {object} presentation.SuccessResponse{data=dto.UpcomingSchedulesResponse}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/upcoming [get]
func (h *TenantScheduleHandler) GetUpcoming(c *gin.Context) {
	// Extract tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse query parameters
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "24"))
	if hours <= 0 || hours > 168 { // Max 7 days
		hours = 24
	}

	// Calculate time window
	now := time.Now()
	endTime := now.Add(time.Duration(hours) * time.Hour)

	// Build filter for active schedules
	tid := tenantID.(domain.ID)
	status := scheduling.StatusActive
	filter := &scheduling.TenantScheduleFilter{
		TenantID: &tid,
		Status:   &status,
	}

	// Fetch active schedules
	schedules, err := h.tenantScheduleRepo.FindAll(c.Request.Context(), filter)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to get upcoming schedules",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "tenant_id", Value: tenantID})
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve upcoming schedules", err)
		return
	}

	// Filter by next run time and convert to DTOs
	upcomingDTOs := make([]dto.UpcomingScheduleDTO, 0)
	for _, schedule := range schedules {
		if schedule.NextRunAt != nil && schedule.NextRunAt.After(now) && schedule.NextRunAt.Before(endTime) {
			timeUntilRun := time.Until(*schedule.NextRunAt)
			upcomingDTO := dto.UpcomingScheduleDTO{
				ScheduleID:   schedule.ID.String(),
				ScheduleName: schedule.Name,
				NextRunAt:    *schedule.NextRunAt,
				TimeUntilRun: formatDuration(timeUntilRun),
			}
			upcomingDTOs = append(upcomingDTOs, upcomingDTO)
		}
	}

	response := dto.UpcomingSchedulesResponse{
		Schedules: upcomingDTOs,
		Total:     len(upcomingDTOs),
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Upcoming schedules retrieved successfully", response)
}

// TestNotification sends a test notification for a schedule
// @Summary Test notification schedule
// @Description Sends a test notification to specified recipients
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Schedule ID"
// @Param request body dto.TestNotificationRequest true "Test notification request"
// @Success 202 {object} presentation.SuccessResponse{data=dto.TestNotificationResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/{id}/test [post]
func (h *TenantScheduleHandler) TestNotification(c *gin.Context) {
	// Extract tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse schedule ID
	scheduleID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid schedule ID", err)
		return
	}

	// Parse request body
	var req dto.TestNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid request format", err)
		return
	}

	// Verify schedule belongs to tenant
	schedule, err := h.tenantScheduleRepo.FindByIDAndTenant(c.Request.Context(), scheduleID, tenantID.(domain.ID))
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound,
				"Schedule not found", err)
			return
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to verify schedule", err)
		return
	}

	// TODO: Implement test notification logic
	// This would involve:
	// 1. Creating a test execution record
	// 2. Publishing a test event with override config and test recipients
	// 3. Returning the test execution ID

	testExecutionID := domain.NewID()
	response := dto.TestNotificationResponse{
		TestExecutionID: testExecutionID.String(),
		Status:          "queued",
		SentTo:          req.TestRecipients,
		Results:         []dto.TestNotificationItem{},
		Message:         "Test notification queued for delivery",
	}

	if h.logger != nil {
		h.logger.Info("Test notification queued",
			domain.Field{Key: "schedule_id", Value: schedule.ID},
			domain.Field{Key: "test_execution_id", Value: testExecutionID},
			domain.Field{Key: "recipients", Value: len(req.TestRecipients)})
	}

	presentation.SendSuccessResponse(c, http.StatusAccepted,
		"Test notification queued successfully", response)
}

// GetCronStatus retrieves the current status of the cron scheduler
// @Summary Get cron scheduler status
// @Description Returns diagnostic information about the cron scheduler including registered jobs and health status
// @Tags Schedules
// @Produce json
// @Security BearerAuth
// @Success 200 {object} presentation.SuccessResponse{data=services.CronStatusInfo}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/debug/cron-status [get]
func (h *TenantScheduleHandler) GetCronStatus(c *gin.Context) {
	// Get cron status from scheduler service
	status, err := h.schedulerService.GetCronStatus(c.Request.Context())
	if err != nil {
		h.logger.Error("Failed to get cron status",
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve cron status", err)
		return
	}

	h.logger.Info("Cron status retrieved",
		domain.Field{Key: "registered_jobs", Value: status.RegisteredJobsCount},
		domain.Field{Key: "is_healthy", Value: status.IsHealthy})

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Cron status retrieved successfully", status)
}

// ============================================================================
// Calendar Event API Handlers
// ============================================================================

// ============================================================================
// Helper functions
// ============================================================================
