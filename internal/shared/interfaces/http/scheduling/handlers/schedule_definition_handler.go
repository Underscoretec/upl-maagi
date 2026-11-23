package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
	"maagi/internal/shared/interfaces/http/scheduling/dto"
	"maagi/internal/shared/presentation"
)

// ScheduleDefinitionHandler handles HTTP requests for schedule definitions
type ScheduleDefinitionHandler struct {
	scheduleDefRepo scheduling.ScheduleDefinitionRepository
	logger          domain.Logger
}

// NewScheduleDefinitionHandler creates a new schedule definition handler
func NewScheduleDefinitionHandler(
	scheduleDefRepo scheduling.ScheduleDefinitionRepository,
	logger domain.Logger,
) *ScheduleDefinitionHandler {
	return &ScheduleDefinitionHandler{
		scheduleDefRepo: scheduleDefRepo,
		logger:          logger,
	}
}

// ListDefinitions returns all available schedule definitions
// @Summary List schedule definitions
// @Description Returns all available schedule definition templates
// @Tags Schedule Definitions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param category query string false "Filter by category (notification, financial, reporting)"
// @Param active_only query bool false "Filter active definitions only"
// @Success 200 {object} presentation.SuccessResponse{data=dto.ListScheduleDefinitionsResponse}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/definitions [get]
func (h *ScheduleDefinitionHandler) ListDefinitions(c *gin.Context) {
	// Verify user authentication
	_, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User not authenticated", nil)
		return
	}

	// Get query parameters
	category := c.Query("category")
	activeOnly := c.DefaultQuery("active_only", "false") == "true"

	// Build filter
	filter := &scheduling.ScheduleDefinitionFilter{}

	if category != "" {
		cat := scheduling.ScheduleCategory(category)
		filter.Category = &cat
	}

	if activeOnly {
		filter.IsActive = &activeOnly
	}

	// Fetch definitions
	definitions, err := h.scheduleDefRepo.FindAll(c.Request.Context(), filter)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to list schedule definitions",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "category", Value: category})
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve schedule definitions", err)
		return
	}

	// Convert to DTOs
	definitionDTOs := make([]dto.ScheduleDefinitionResponse, 0, len(definitions))
	for _, def := range definitions {
		definitionDTOs = append(definitionDTOs, *dto.FromScheduleDefinition(def))
	}

	response := dto.ListScheduleDefinitionsResponse{
		Definitions: definitionDTOs,
		Total:       len(definitionDTOs),
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Schedule definitions retrieved successfully", response)
}

// GetDefinition returns a specific schedule definition by schedule type
// @Summary Get schedule definition
// @Description Returns a specific schedule definition template by its schedule type
// @Tags Schedule Definitions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param type path string true "Schedule type (e.g., 'rent_reminder')"
// @Success 200 {object} presentation.SuccessResponse{data=dto.ScheduleDefinitionResponse}
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/definitions/{type} [get]
func (h *ScheduleDefinitionHandler) GetDefinition(c *gin.Context) {
	// Verify user authentication
	_, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User not authenticated", nil)
		return
	}

	// Get schedule type from path parameter
	scheduleType := c.Param("type")
	if scheduleType == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Schedule type is required", nil)
		return
	}

	// Fetch definition
	definition, err := h.scheduleDefRepo.FindByScheduleType(c.Request.Context(), scheduleType)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to get schedule definition",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "schedule_type", Value: scheduleType})
		}

		// Check if it's a not found error
		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound,
				"Schedule definition not found", err)
			return
		}

		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to retrieve schedule definition", err)
		return
	}

	response := dto.FromScheduleDefinition(definition)

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Schedule definition retrieved successfully", response)
}
