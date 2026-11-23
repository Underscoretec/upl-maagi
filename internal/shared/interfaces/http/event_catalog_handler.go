package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/infrastructure/events"
	"maagi/internal/shared/presentation"
)

// EventCatalogHandler provides HTTP endpoints for event catalog discovery
type EventCatalogHandler struct {
	eventBus *events.NATSEventBus
}

// NewEventCatalogHandler creates a new event catalog handler
func NewEventCatalogHandler(eventBus *events.NATSEventBus) *EventCatalogHandler {
	return &EventCatalogHandler{
		eventBus: eventBus,
	}
}

// RegisterRoutes registers event catalog routes
func (h *EventCatalogHandler) RegisterRoutes(router *gin.RouterGroup) {
	catalogGroup := router.Group("/events")
	{
		// Event type discovery endpoints
		catalogGroup.GET("/types", h.ListEventTypes)
		catalogGroup.GET("/types/:eventType", h.GetEventType)
		catalogGroup.GET("/categories", h.ListCategories)
		catalogGroup.GET("/categories/:category/types", h.ListEventTypesByCategory)

		// Stream information endpoints
		catalogGroup.GET("/streams", h.ListStreams)
		catalogGroup.GET("/streams/:streamName", h.GetStreamInfo)

		// Statistics and health endpoints
		catalogGroup.GET("/stats", h.GetStatistics)
		catalogGroup.GET("/health", h.GetHealth)

		// Search and filtering endpoints
		catalogGroup.GET("/search", h.SearchEventTypes)
	}
}

// EventTypeResponse represents an event type in the API response
type EventTypeResponse struct {
	EventType     string                 `json:"event_type"`
	Category      string                 `json:"category"`
	Version       int                    `json:"version"`
	Description   string                 `json:"description"`
	StreamName    string                 `json:"stream_name"`
	PayloadSchema map[string]interface{} `json:"payload_schema,omitempty"`
	CreatedAt     string                 `json:"created_at"`
	UpdatedAt     string                 `json:"updated_at"`
}

// CategoryResponse represents a category in the API response
type CategoryResponse struct {
	Category   string   `json:"category"`
	StreamName string   `json:"stream_name"`
	EventCount int      `json:"event_count"`
	EventTypes []string `json:"event_types,omitempty"`
}

// StreamInfoResponse represents stream information in the API response
type StreamInfoResponse struct {
	StreamName  string   `json:"stream_name"`
	Category    string   `json:"category"`
	EventCount  int      `json:"event_count"`
	EventTypes  []string `json:"event_types"`
}

// StatsResponse represents registry statistics
type StatsResponse struct {
	TotalEventTypes int                    `json:"total_event_types"`
	TotalCategories int                    `json:"total_categories"`
	Categories      []string               `json:"categories"`
	EventsByCategory map[string]int        `json:"events_by_category"`
	EventsByVersion  map[string]int        `json:"events_by_version"`
}

// HealthResponse represents the health status of the event catalog
type HealthResponse struct {
	Status          string `json:"status"`
	EventsRegistered int    `json:"events_registered"`
	CategoriesActive int    `json:"categories_active"`
	Message         string `json:"message,omitempty"`
}

// ListEventTypes returns all registered event types
// @Summary List all event types
// @Description Get a list of all registered event types in the system
// @Tags Events
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "List of event types"
// @Router /events/types [get]
func (h *EventCatalogHandler) ListEventTypes(c *gin.Context) {
	if h.eventBus == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Event bus not available", nil)
		return
	}

	registry := h.eventBus.GetEventRegistry()
	if registry == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Event registry not available", nil)
		return
	}

	eventTypes := registry.ListEventTypes()

	// Convert to response format
	response := make([]EventTypeResponse, 0, len(eventTypes))
	for _, et := range eventTypes {
		response = append(response, EventTypeResponse{
			EventType:     et.EventType,
			Category:      et.Category,
			Version:       et.Version,
			Description:   et.Description,
			StreamName:    et.StreamName,
			PayloadSchema: et.PayloadSchema,
			CreatedAt:     et.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt:     et.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	data := map[string]interface{}{
		"event_types": response,
		"count":       len(response),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Event types retrieved successfully", data)
}

// GetEventType returns details for a specific event type
// @Summary Get event type details
// @Description Get detailed information about a specific event type
// @Tags Events
// @Accept json
// @Produce json
// @Param eventType path string true "Event Type"
// @Success 200 {object} EventTypeResponse "Event type details"
// @Failure 404 {object} map[string]string "Event type not found"
// @Router /events/types/{eventType} [get]
func (h *EventCatalogHandler) GetEventType(c *gin.Context) {
	eventType := c.Param("eventType")

	if h.eventBus == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Event bus not available", nil)
		return
	}

	registry := h.eventBus.GetEventRegistry()
	if registry == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Event registry not available", nil)
		return
	}

	et, err := registry.GetEventType(eventType)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Event type not found", err)
		return
	}

	response := EventTypeResponse{
		EventType:     et.EventType,
		Category:      et.Category,
		Version:       et.Version,
		Description:   et.Description,
		StreamName:    et.StreamName,
		PayloadSchema: et.PayloadSchema,
		CreatedAt:     et.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:     et.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Event type retrieved successfully", response)
}

// ListCategories returns all event categories
// @Summary List all event categories
// @Description Get a list of all event categories with their stream mappings
// @Tags Events
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "List of categories"
// @Router /events/categories [get]
func (h *EventCatalogHandler) ListCategories(c *gin.Context) {
	if h.eventBus == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Event bus not available", nil)
		return
	}

	registry := h.eventBus.GetEventRegistry()
	if registry == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Event registry not available", nil)
		return
	}

	categories := registry.GetCategories()

	// Build category responses with event counts
	response := make([]CategoryResponse, 0, len(categories))
	for _, category := range categories {
		streamName, _ := registry.GetStreamNameForCategory(category)
		eventTypes := registry.ListEventTypesByCategory(category)

		// Get just the event type names
		eventTypeNames := make([]string, 0, len(eventTypes))
		for _, et := range eventTypes {
			eventTypeNames = append(eventTypeNames, et.EventType)
		}

		response = append(response, CategoryResponse{
			Category:   category,
			StreamName: streamName,
			EventCount: len(eventTypes),
			EventTypes: eventTypeNames,
		})
	}

	data := map[string]interface{}{
		"categories": response,
		"count":      len(response),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Categories retrieved successfully", data)
}

// ListEventTypesByCategory returns event types for a specific category
// @Summary List event types by category
// @Description Get all event types belonging to a specific category
// @Tags Events
// @Accept json
// @Produce json
// @Param category path string true "Category"
// @Success 200 {object} map[string]interface{} "Event types in category"
// @Failure 404 {object} map[string]string "Category not found"
// @Router /events/categories/{category}/types [get]
func (h *EventCatalogHandler) ListEventTypesByCategory(c *gin.Context) {
	category := c.Param("category")

	if h.eventBus == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Event bus not available", nil)
		return
	}

	registry := h.eventBus.GetEventRegistry()
	if registry == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Event registry not available", nil)
		return
	}

	eventTypes := registry.ListEventTypesByCategory(category)
	if len(eventTypes) == 0 {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Category not found or has no event types", nil)
		return
	}

	// Convert to response format
	response := make([]EventTypeResponse, 0, len(eventTypes))
	for _, et := range eventTypes {
		response = append(response, EventTypeResponse{
			EventType:     et.EventType,
			Category:      et.Category,
			Version:       et.Version,
			Description:   et.Description,
			StreamName:    et.StreamName,
			PayloadSchema: et.PayloadSchema,
			CreatedAt:     et.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt:     et.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	streamName, _ := registry.GetStreamNameForCategory(category)

	data := map[string]interface{}{
		"category":    category,
		"stream_name": streamName,
		"event_types": response,
		"count":       len(response),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Event types for category retrieved successfully", data)
}

// ListStreams returns information about all streams
// @Summary List all streams
// @Description Get information about all JetStream streams and their event types
// @Tags Events
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "List of streams"
// @Router /events/streams [get]
func (h *EventCatalogHandler) ListStreams(c *gin.Context) {
	if h.eventBus == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Event bus not available",
		})
		return
	}

	registry := h.eventBus.GetEventRegistry()
	if registry == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Event registry not available",
		})
		return
	}

	categories := registry.GetCategories()

	// Build stream information from categories
	streamMap := make(map[string]*StreamInfoResponse)
	for _, category := range categories {
		streamName, exists := registry.GetStreamNameForCategory(category)
		if !exists {
			continue
		}

		if _, ok := streamMap[streamName]; !ok {
			streamMap[streamName] = &StreamInfoResponse{
				StreamName: streamName,
				Category:   category,
				EventTypes: []string{},
			}
		}

		eventTypes := registry.ListEventTypesByCategory(category)
		for _, et := range eventTypes {
			streamMap[streamName].EventTypes = append(streamMap[streamName].EventTypes, et.EventType)
			streamMap[streamName].EventCount++
		}
	}

	// Convert map to slice
	response := make([]StreamInfoResponse, 0, len(streamMap))
	for _, stream := range streamMap {
		response = append(response, *stream)
	}

	data := map[string]interface{}{
		"streams": response,
		"count":   len(response),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Streams retrieved successfully", data)
}

// GetStreamInfo returns information about a specific stream
// @Summary Get stream information
// @Description Get detailed information about a specific JetStream stream
// @Tags Events
// @Accept json
// @Produce json
// @Param streamName path string true "Stream Name"
// @Success 200 {object} StreamInfoResponse "Stream information"
// @Failure 404 {object} map[string]string "Stream not found"
// @Router /events/streams/{streamName} [get]
func (h *EventCatalogHandler) GetStreamInfo(c *gin.Context) {
	streamName := c.Param("streamName")

	if h.eventBus == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Event bus not available", nil)
		return
	}

	registry := h.eventBus.GetEventRegistry()
	if registry == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Event registry not available", nil)
		return
	}

	// Find the category for this stream
	categories := registry.GetCategories()
	var category string
	for _, cat := range categories {
		sn, exists := registry.GetStreamNameForCategory(cat)
		if exists && sn == streamName {
			category = cat
			break
		}
	}

	if category == "" {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Stream not found", nil)
		return
	}

	eventTypes := registry.ListEventTypesByCategory(category)
	eventTypeNames := make([]string, 0, len(eventTypes))
	for _, et := range eventTypes {
		eventTypeNames = append(eventTypeNames, et.EventType)
	}

	response := StreamInfoResponse{
		StreamName: streamName,
		Category:   category,
		EventCount: len(eventTypes),
		EventTypes: eventTypeNames,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Stream information retrieved successfully", response)
}

// GetStatistics returns event registry statistics
// @Summary Get event catalog statistics
// @Description Get comprehensive statistics about registered events and categories
// @Tags Events
// @Accept json
// @Produce json
// @Success 200 {object} StatsResponse "Statistics"
// @Router /events/stats [get]
func (h *EventCatalogHandler) GetStatistics(c *gin.Context) {
	if h.eventBus == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Event bus not available", nil)
		return
	}

	registry := h.eventBus.GetEventRegistry()
	if registry == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Event registry not available", nil)
		return
	}

	stats := registry.GetStats()

	// Convert version map from map[int]int to map[string]int for JSON
	eventsByVersion := make(map[string]int)
	if versionMap, ok := stats["events_by_version"].(map[int]int); ok {
		for version, count := range versionMap {
			eventsByVersion[string(rune('0'+version))] = count
		}
	}

	response := StatsResponse{
		TotalEventTypes:  stats["total_event_types"].(int),
		TotalCategories:  stats["total_categories"].(int),
		Categories:       stats["categories"].([]string),
		EventsByCategory: stats["events_by_category"].(map[string]int),
		EventsByVersion:  eventsByVersion,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statistics retrieved successfully", response)
}

// GetHealth returns the health status of the event catalog
// @Summary Get event catalog health
// @Description Check the health and availability of the event catalog service
// @Tags Events
// @Accept json
// @Produce json
// @Success 200 {object} HealthResponse "Health status"
// @Router /events/health [get]
func (h *EventCatalogHandler) GetHealth(c *gin.Context) {
	if h.eventBus == nil {
		c.JSON(http.StatusServiceUnavailable, HealthResponse{
			Status:  "unavailable",
			Message: "Event bus not initialized",
		})
		return
	}

	registry := h.eventBus.GetEventRegistry()
	if registry == nil {
		c.JSON(http.StatusServiceUnavailable, HealthResponse{
			Status:  "unavailable",
			Message: "Event registry not initialized",
		})
		return
	}

	count := registry.Count()
	categories := registry.GetCategories()

	status := "healthy"
	message := "Event catalog is operational"

	if count == 0 {
		status = "degraded"
		message = "No event types registered"
	}

	response := HealthResponse{
		Status:           status,
		EventsRegistered: count,
		CategoriesActive: len(categories),
		Message:          message,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Health check completed", response)
}

// SearchEventTypes searches for event types by keyword
// @Summary Search event types
// @Description Search for event types by keyword in name or description
// @Tags Events
// @Accept json
// @Produce json
// @Param q query string true "Search query"
// @Param category query string false "Filter by category"
// @Success 200 {object} map[string]interface{} "Search results"
// @Router /events/search [get]
func (h *EventCatalogHandler) SearchEventTypes(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Search query parameter 'q' is required", nil)
		return
	}

	categoryFilter := c.Query("category")

	if h.eventBus == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Event bus not available", nil)
		return
	}

	registry := h.eventBus.GetEventRegistry()
	if registry == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Event registry not available", nil)
		return
	}

	// Get all event types or filtered by category
	var eventTypes []*events.EventTypeDefinition
	if categoryFilter != "" {
		eventTypes = registry.ListEventTypesByCategory(categoryFilter)
	} else {
		eventTypes = registry.ListEventTypes()
	}

	// Search by keyword (case-insensitive)
	queryLower := strings.ToLower(query)
	results := make([]EventTypeResponse, 0)

	for _, et := range eventTypes {
		if strings.Contains(strings.ToLower(et.EventType), queryLower) ||
		   strings.Contains(strings.ToLower(et.Description), queryLower) ||
		   strings.Contains(strings.ToLower(et.Category), queryLower) {
			results = append(results, EventTypeResponse{
				EventType:     et.EventType,
				Category:      et.Category,
				Version:       et.Version,
				Description:   et.Description,
				StreamName:    et.StreamName,
				PayloadSchema: et.PayloadSchema,
				CreatedAt:     et.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
				UpdatedAt:     et.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
			})
		}
	}

	data := map[string]interface{}{
		"query":    query,
		"category": categoryFilter,
		"results":  results,
		"count":    len(results),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Search completed successfully", data)
}
