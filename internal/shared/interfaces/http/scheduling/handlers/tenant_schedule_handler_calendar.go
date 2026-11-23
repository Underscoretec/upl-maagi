package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/interfaces/http/scheduling/dto"
	"maagi/internal/shared/presentation"
)

// GetCalendarEvents retrieves calendar events for a date range
// @Summary Get calendar events
// @Description Retrieves all calendar events (one-time and recurring) within a specified date range
// @Tags Schedules
// @Produce json
// @Security BearerAuth
// @Param start_date query string true "Start date (RFC3339 format)"
// @Param end_date query string true "End date (RFC3339 format)"
// @Success 200 {object} presentation.SuccessResponse{data=[]services.CalendarEventView}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/calendar [get]
func (h *TenantScheduleHandler) GetCalendarEvents(c *gin.Context) {
	// Extract tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse date parameters
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"start_date and end_date query parameters are required", nil)
		return
	}

	startDate, err := time.Parse(time.RFC3339, startDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid start_date format (use RFC3339)", err)
		return
	}

	endDate, err := time.Parse(time.RFC3339, endDateStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid end_date format (use RFC3339)", err)
		return
	}

	// Validate date range
	if endDate.Before(startDate) {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"end_date cannot be before start_date", nil)
		return
	}

	// Get calendar events
	events, err := h.schedulerService.GetCalendarEvents(c.Request.Context(), tenantID.(domain.ID), startDate, endDate)
	if err != nil {
		h.logger.Error("Failed to get calendar events",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "start_date", Value: startDate},
			domain.Field{Key: "end_date", Value: endDate})

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve calendar events", err)
		return
	}

	h.logger.Info("Calendar events retrieved",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "count", Value: len(events)},
		domain.Field{Key: "start_date", Value: startDate},
		domain.Field{Key: "end_date", Value: endDate})

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Calendar events retrieved successfully", events)
}

// GetUpcomingEvents retrieves upcoming one-time calendar events
// @Summary Get upcoming events
// @Description Retrieves the next N upcoming one-time calendar events
// @Tags Schedules
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Maximum number of events to return" default(10)
// @Success 200 {object} presentation.SuccessResponse{data=[]services.CalendarEventView}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/upcoming [get]
func (h *TenantScheduleHandler) GetUpcomingEvents(c *gin.Context) {
	// Extract tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse limit parameter
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid limit parameter", err)
		return
	}

	// Get upcoming events
	events, err := h.schedulerService.GetUpcomingEvents(c.Request.Context(), tenantID.(domain.ID), limit)
	if err != nil {
		h.logger.Error("Failed to get upcoming events",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "limit", Value: limit})

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve upcoming events", err)
		return
	}

	h.logger.Info("Upcoming events retrieved",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "count", Value: len(events)},
		domain.Field{Key: "limit", Value: limit})

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Upcoming events retrieved successfully", events)
}

// CreateCalendarEvent creates a one-time calendar event
// @Summary Create calendar event
// @Description Creates a new one-time calendar event
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateCalendarEventRequest true "Calendar event creation request"
// @Success 201 {object} presentation.SuccessResponse{data=dto.TenantScheduleResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/events [post]
func (h *TenantScheduleHandler) CreateCalendarEvent(c *gin.Context) {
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
	var req dto.CreateCalendarEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid request format", err)
		return
	}

	// Validate required fields
	if req.EventTitle == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"event_title is required", nil)
		return
	}

	if req.EventStartTime == nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"event_start_time is required", nil)
		return
	}

	// Convert definition ID
	definitionID, err := domain.ParseID(req.DefinitionID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid definition ID", err)
		return
	}

	// Build service request
	serviceReq := services.CreateScheduleRequest{
		TenantID:          tenantID.(domain.ID),
		DefinitionID:      definitionID,
		Name:              req.EventTitle, // Use event title as name
		Description:       req.EventDescription,
		Timezone:          req.Timezone,
		Config:            req.Config,
		CreatedBy:         userID.(domain.ID),
		CalendarEventType: req.CalendarEventType,
		EventTitle:        req.EventTitle,
		EventDescription:  req.EventDescription,
		EventLocation:     req.EventLocation,
		EventStartTime:    req.EventStartTime,
		EventEndTime:      req.EventEndTime,
		EventAttendees:    req.EventAttendees,
		IsAllDay:          req.IsAllDay,
		IsCalendarEvent:   true,
	}

	if req.EventReminderMinutes != nil {
		serviceReq.EventReminderMinutes = req.EventReminderMinutes
	}

	if req.CalendarEventMetadata != nil {
		serviceReq.CalendarEventMetadata = req.CalendarEventMetadata
	}

	// Set default timezone if not provided
	if serviceReq.Timezone == "" {
		serviceReq.Timezone = "America/New_York"
	}

	// Create the one-time calendar event
	schedule, err := h.schedulerService.CreateOneTimeCalendarEvent(c.Request.Context(), serviceReq)
	if err != nil {
		h.logger.Error("Failed to create calendar event",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "event_title", Value: req.EventTitle})

		// Check for domain errors
		if domainErr, ok := err.(*domain.DomainError); ok {
			if domainErr.Type == "duplicate_schedule" {
				presentation.SendErrorResponse(c, http.StatusConflict,
					"Calendar event already exists", err)
				return
			}
			if domainErr.Type == "invalid_request" {
				presentation.SendErrorResponse(c, http.StatusBadRequest,
					domainErr.Message, err)
				return
			}
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to create calendar event", err)
		return
	}

	h.logger.Info("Calendar event created successfully",
		domain.Field{Key: "schedule_id", Value: schedule.ID},
		domain.Field{Key: "event_title", Value: schedule.EventTitle},
		domain.Field{Key: "tenant_id", Value: schedule.TenantID})

	// Convert to response DTO
	response := dto.FromTenantSchedule(schedule)

	presentation.SendSuccessResponse(c, http.StatusCreated,
		"Calendar event created successfully", response)
}

// formatDuration formats a duration into a human-readable string
func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return "less than a minute"
	} else if d < time.Hour {
		minutes := int(d.Minutes())
		if minutes == 1 {
			return "1 minute"
		}
		return strconv.Itoa(minutes) + " minutes"
	} else if d < 24*time.Hour {
		hours := int(d.Hours())
		if hours == 1 {
			return "1 hour"
		}
		return strconv.Itoa(hours) + " hours"
	} else {
		days := int(d.Hours() / 24)
		if days == 1 {
			return "1 day"
		}
		return strconv.Itoa(days) + " days"
	}
}
