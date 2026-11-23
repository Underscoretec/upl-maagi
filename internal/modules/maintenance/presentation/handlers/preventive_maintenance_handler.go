package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/maintenance/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

type PreventiveMaintenanceHandler struct {
	preventiveService *services.PreventiveMaintenanceService
}

func NewPreventiveMaintenanceHandler(preventiveService *services.PreventiveMaintenanceService) *PreventiveMaintenanceHandler {
	return &PreventiveMaintenanceHandler{
		preventiveService: preventiveService,
	}
}

// CreatePreventiveSchedule creates a new preventive maintenance schedule
// @Summary Create preventive maintenance schedule
// @Description Create a new preventive maintenance schedule
// @Tags Preventive Maintenance
// @Accept json
// @Produce json
// @Param schedule body services.PreventiveMaintenanceSchedule true "Schedule data"
// @Success 201 {object} services.PreventiveMaintenanceSchedule
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/preventive/schedules [post]
func (h *PreventiveMaintenanceHandler) CreatePreventiveSchedule(c *gin.Context) {
	var schedule services.PreventiveMaintenanceSchedule
	if err := c.ShouldBindJSON(&schedule); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Set created by from authenticated user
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
	schedule.CreatedBy = userIDParsed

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

	result, err := h.preventiveService.CreatePreventiveMaintenanceSchedule(c.Request.Context(), &schedule, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Service error", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Preventive maintenance schedule created successfully", result)
}

// GeneratePreventiveWorkOrders generates work orders for due preventive maintenance
// @Summary Generate preventive work orders
// @Description Generate work orders for preventive maintenance that is due
// @Tags Preventive Maintenance
// @Produce json
// @Param look_ahead_days query int false "Number of days to look ahead" default(7)
// @Success 200 {object} object
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/preventive/generate-work-orders [post]
func (h *PreventiveMaintenanceHandler) GeneratePreventiveWorkOrders(c *gin.Context) {
	lookAheadDays, _ := strconv.Atoi(c.DefaultQuery("look_ahead_days", "7"))

	if lookAheadDays < 1 || lookAheadDays > 365 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Look ahead days must be between 1 and 365", nil)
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

	workOrderIDs, err := h.preventiveService.GeneratePreventiveWorkOrders(c.Request.Context(), tenantIDParsed, lookAheadDays)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Service error", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Work orders generated successfully", gin.H{
		"generated_work_orders": workOrderIDs,
		"count":                len(workOrderIDs),
		"look_ahead_days":      lookAheadDays,
	})
}

// GetMaintenanceCalendar retrieves maintenance calendar for a date range
// @Summary Get maintenance calendar
// @Description Get maintenance calendar view for a specified date range
// @Tags Preventive Maintenance
// @Produce json
// @Param start_date query string true "Start date (YYYY-MM-DD format)"
// @Param end_date query string true "End date (YYYY-MM-DD format)"
// @Success 200 {object} services.MaintenanceCalendar
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/preventive/calendar [get]
func (h *PreventiveMaintenanceHandler) GetMaintenanceCalendar(c *gin.Context) {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Both start_date and end_date are required", nil)
		return
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid start_date format. Use YYYY-MM-DD", err)
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid end_date format. Use YYYY-MM-DD", err)
		return
	}

	if endDate.Before(startDate) {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "End date must be after start date", nil)
		return
	}

	// Limit date range to prevent excessive queries
	maxDays := 90
	if endDate.Sub(startDate).Hours()/24 > float64(maxDays) {
		presentation.SendErrorResponse(c, http.StatusBadRequest, 
			"Date range cannot exceed "+strconv.Itoa(maxDays)+" days", nil)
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

	calendar, err := h.preventiveService.GetMaintenanceCalendar(c.Request.Context(), startDate, endDate, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Service error", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Maintenance calendar retrieved successfully", calendar)
}

// ExecutePreventiveMaintenance records the execution of preventive maintenance
// @Summary Execute preventive maintenance
// @Description Record the execution of preventive maintenance
// @Tags Preventive Maintenance
// @Accept json
// @Produce json
// @Param schedule_id path string true "Schedule ID"
// @Param execution body services.PreventiveExecutionRecord true "Execution record data"
// @Success 200 {object} services.PreventiveExecutionRecord
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/preventive/schedules/{schedule_id}/execute [post]
func (h *PreventiveMaintenanceHandler) ExecutePreventiveMaintenance(c *gin.Context) {
	scheduleID, err := domain.ParseID(c.Param("schedule_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid schedule ID", err)
		return
	}

	var executionRecord services.PreventiveExecutionRecord
	if err := c.ShouldBindJSON(&executionRecord); err != nil {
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

	result, err := h.preventiveService.ExecutePreventiveMaintenance(c.Request.Context(), scheduleID, &executionRecord, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Service error", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Preventive maintenance executed successfully", result)
}

// AnalyzeMaintenanceEffectiveness analyzes maintenance effectiveness
// @Summary Analyze maintenance effectiveness
// @Description Analyze the effectiveness of preventive maintenance schedule
// @Tags Preventive Maintenance
// @Produce json
// @Param schedule_id path string true "Schedule ID"
// @Success 200 {object} services.MaintenanceEffectivenessReport
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/preventive/schedules/{schedule_id}/effectiveness [get]
func (h *PreventiveMaintenanceHandler) AnalyzeMaintenanceEffectiveness(c *gin.Context) {
	scheduleID, err := domain.ParseID(c.Param("schedule_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid schedule ID", err)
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

	report, err := h.preventiveService.AnalyzeMaintenanceEffectiveness(c.Request.Context(), scheduleID, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Service error", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Effectiveness report retrieved successfully", report)
}

// GetPreventiveSchedules retrieves preventive maintenance schedules
// @Summary Get preventive maintenance schedules
// @Description Get a list of preventive maintenance schedules
// @Tags Preventive Maintenance
// @Produce json
// @Param active query bool false "Filter by active status"
// @Param category query string false "Filter by maintenance category"
// @Success 200 {array} services.PreventiveMaintenanceSchedule
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/preventive/schedules [get]
func (h *PreventiveMaintenanceHandler) GetPreventiveSchedules(c *gin.Context) {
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

	// For now, return empty array
	// In real implementation, this would query the database with filters
	schedules := make([]services.PreventiveMaintenanceSchedule, 0)

	// Apply filters based on query parameters
	activeFilter := c.Query("active")
	categoryFilter := c.Query("category")

	_ = activeFilter   // Would be used to filter by active status
	_ = categoryFilter // Would be used to filter by category
	_ = tenantIDParsed // Would be used in database query

	presentation.SendSuccessResponse(c, http.StatusOK, "Schedules retrieved successfully", schedules)
}

// GetPreventiveSchedule retrieves a specific preventive maintenance schedule
// @Summary Get preventive maintenance schedule
// @Description Get a specific preventive maintenance schedule by ID
// @Tags Preventive Maintenance
// @Produce json
// @Param id path string true "Schedule ID"
// @Success 200 {object} services.PreventiveMaintenanceSchedule
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/preventive/schedules/{id} [get]
func (h *PreventiveMaintenanceHandler) GetPreventiveSchedule(c *gin.Context) {
	scheduleID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid schedule ID", err)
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

	// For now, return a sample schedule
	// In real implementation, this would fetch from database
	_ = scheduleID
	_ = tenantIDParsed

	// Return 404 for now since we don't have database implementation
	presentation.SendErrorResponse(c, http.StatusNotFound, "Schedule not found", nil)
}

// UpdatePreventiveSchedule updates a preventive maintenance schedule
// @Summary Update preventive maintenance schedule
// @Description Update an existing preventive maintenance schedule
// @Tags Preventive Maintenance
// @Accept json
// @Produce json
// @Param id path string true "Schedule ID"
// @Param schedule body services.PreventiveMaintenanceSchedule true "Schedule data"
// @Success 200 {object} services.PreventiveMaintenanceSchedule
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/preventive/schedules/{id} [put]
func (h *PreventiveMaintenanceHandler) UpdatePreventiveSchedule(c *gin.Context) {
	scheduleID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid schedule ID", err)
		return
	}

	var schedule services.PreventiveMaintenanceSchedule
	if err := c.ShouldBindJSON(&schedule); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Set schedule ID from path parameter
	schedule.ID = scheduleID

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

	// For now, return updated timestamp
	// In real implementation, this would update in database
	schedule.TenantID = tenantIDParsed
	schedule.UpdatedAt = time.Now()

	presentation.SendSuccessResponse(c, http.StatusOK, "Schedule updated successfully", schedule)
}

// DeletePreventiveSchedule deactivates a preventive maintenance schedule
// @Summary Delete preventive maintenance schedule
// @Description Deactivate a preventive maintenance schedule
// @Tags Preventive Maintenance
// @Produce json
// @Param id path string true "Schedule ID"
// @Success 204
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/preventive/schedules/{id} [delete]
func (h *PreventiveMaintenanceHandler) DeletePreventiveSchedule(c *gin.Context) {
	scheduleID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid schedule ID", err)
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

	// For now, just return success
	// In real implementation, this would set IsActive = false in database
	_ = scheduleID
	_ = tenantIDParsed

	c.Status(http.StatusNoContent)
}

// GetScheduleExecutionHistory gets execution history for a schedule
// @Summary Get schedule execution history
// @Description Get the execution history for a preventive maintenance schedule
// @Tags Preventive Maintenance
// @Produce json
// @Param schedule_id path string true "Schedule ID"
// @Param limit query int false "Limit results" default(20)
// @Param offset query int false "Offset for pagination" default(0)
// @Success 200 {array} services.PreventiveExecutionRecord
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /maintenance/preventive/schedules/{schedule_id}/history [get]
func (h *PreventiveMaintenanceHandler) GetScheduleExecutionHistory(c *gin.Context) {
	scheduleID, err := domain.ParseID(c.Param("schedule_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid schedule ID", err)
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	if limit > 100 {
		limit = 100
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

	// For now, return empty history
	// In real implementation, this would query execution history from database
	history := make([]services.PreventiveExecutionRecord, 0)

	_ = scheduleID
	_ = tenantIDParsed
	_ = limit
	_ = offset

	presentation.SendSuccessResponse(c, http.StatusOK, "Execution history retrieved successfully", history)
}