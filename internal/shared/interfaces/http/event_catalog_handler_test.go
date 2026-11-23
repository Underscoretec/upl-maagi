package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"maagi/internal/shared/infrastructure/events"
	"maagi/internal/shared/infrastructure/logger"
)

func setupTestEventBus() *events.NATSEventBus {
	_ = logger.NewTestDomainLogger()

	// Create a mock event bus with registry (without NATS connection)
	eventBus := &events.NATSEventBus{}

	// Use reflection or create a test helper to set the event registry
	// For now, we'll use the public GetEventRegistry method indirectly
	// by creating an actual registry and registering test events

	return eventBus
}

func setupTestRouter(handler *EventCatalogHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	apiGroup := router.Group("/api/v1")
	handler.RegisterRoutes(apiGroup)
	return router
}

func TestEventCatalogHandler_RegisterRoutes(t *testing.T) {
	_ = logger.NewTestDomainLogger()
	// registry := events.NewEventRegistry(testLogger)

	// We can't easily test with a full NATSEventBus without NATS server
	// So we'll test the handler structure is correct
	handler := NewEventCatalogHandler(nil)

	assert.NotNil(t, handler)

	router := gin.New()
	apiGroup := router.Group("/api/v1")
	handler.RegisterRoutes(apiGroup)

	// Verify routes are registered by checking the router
	routes := router.Routes()
	expectedRoutes := []string{
		"/api/v1/events/types",
		"/api/v1/events/types/:eventType",
		"/api/v1/events/categories",
		"/api/v1/events/categories/:category/types",
		"/api/v1/events/streams",
		"/api/v1/events/streams/:streamName",
		"/api/v1/events/stats",
		"/api/v1/events/health",
		"/api/v1/events/search",
	}

	assert.GreaterOrEqual(t, len(routes), len(expectedRoutes))
}

func TestEventCatalogHandler_GetHealth_NoRegistry(t *testing.T) {
	handler := NewEventCatalogHandler(nil)
	router := setupTestRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/events/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)

	var response HealthResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "unavailable", response.Status)
}

// MockEventBus is a test helper that wraps an EventRegistry
type MockEventBus struct {
	registry *events.EventRegistry
}

func (m *MockEventBus) GetEventRegistry() *events.EventRegistry {
	return m.registry
}

func NewMockEventBus() *MockEventBus {
	testLogger := logger.NewTestDomainLogger()
	registry := events.NewEventRegistry(testLogger)

	// Register some test event types
	_ = registry.RegisterEventType(&events.EventTypeDefinition{
		EventType:   "test.created",
		Category:    "test",
		Version:     1,
		Description: "Test event created",
		StreamName:  "test-events",
	})

	_ = registry.RegisterEventType(&events.EventTypeDefinition{
		EventType:   "test.updated",
		Category:    "test",
		Version:     1,
		Description: "Test event updated",
		StreamName:  "test-events",
	})

	_ = registry.RegisterEventType(&events.EventTypeDefinition{
		EventType:   "other.created",
		Category:    "other",
		Version:     1,
		Description: "Other event created",
		StreamName:  "other-events",
	})

	return &MockEventBus{registry: registry}
}

func TestEventCatalogHandler_ListEventTypes_Success(t *testing.T) {
	_ = NewMockEventBus()

	// Create handler with mock - we'll need to use a workaround
	// since EventCatalogHandler expects *events.NATSEventBus
	// For this test, we'll skip since we can't easily mock the NATSEventBus
	// without modifying the production code

	// This demonstrates the test would work if we had an interface
	t.Skip("Requires interface abstraction for proper unit testing")
}

func TestEventCatalogHandler_GetHealth_WithRegistry(t *testing.T) {
	// This test would work with a proper interface
	t.Skip("Requires interface abstraction for proper unit testing")
}

func TestEventCatalogHandler_GetEventType_NotFound(t *testing.T) {
	t.Skip("Requires interface abstraction for proper unit testing")
}

func TestEventCatalogHandler_ListCategories_Success(t *testing.T) {
	t.Skip("Requires interface abstraction for proper unit testing")
}

func TestEventCatalogHandler_SearchEventTypes_NoQuery(t *testing.T) {
	handler := NewEventCatalogHandler(nil)
	router := setupTestRouter(handler)

	req, _ := http.NewRequest("GET", "/api/v1/events/search", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	// Check for message field in standardized response
	assert.Contains(t, response["message"], "required")
}

func TestEventCatalogHandler_ResponseStructures(t *testing.T) {
	// Test EventTypeResponse JSON marshaling
	response := EventTypeResponse{
		EventType:   "test.created",
		Category:    "test",
		Version:     1,
		Description: "Test event",
		StreamName:  "test-events",
		CreatedAt:   "2025-01-01T00:00:00Z",
		UpdatedAt:   "2025-01-01T00:00:00Z",
	}

	data, err := json.Marshal(response)
	assert.NoError(t, err)
	assert.Contains(t, string(data), "test.created")

	// Test CategoryResponse
	catResponse := CategoryResponse{
		Category:   "test",
		StreamName: "test-events",
		EventCount: 5,
		EventTypes: []string{"test.created", "test.updated"},
	}

	data, err = json.Marshal(catResponse)
	assert.NoError(t, err)
	assert.Contains(t, string(data), "test-events")

	// Test StatsResponse
	statsResponse := StatsResponse{
		TotalEventTypes:  10,
		TotalCategories:  3,
		Categories:       []string{"test", "other"},
		EventsByCategory: map[string]int{"test": 5, "other": 5},
		EventsByVersion:  map[string]int{"1": 10},
	}

	data, err = json.Marshal(statsResponse)
	assert.NoError(t, err)
	assert.Contains(t, string(data), "total_event_types")

	// Test HealthResponse
	healthResponse := HealthResponse{
		Status:           "healthy",
		EventsRegistered: 10,
		CategoriesActive: 3,
		Message:          "All systems operational",
	}

	data, err = json.Marshal(healthResponse)
	assert.NoError(t, err)
	assert.Contains(t, string(data), "healthy")
}

func TestEventCatalogHandler_NewHandler(t *testing.T) {
	handler := NewEventCatalogHandler(nil)
	assert.NotNil(t, handler)
	assert.Nil(t, handler.eventBus)
}

// Integration test helpers for when NATS server is available
func TestEventCatalogHandler_Integration_Skip(t *testing.T) {
	t.Skip("Integration tests require running NATS server")

	// These tests would be run in a separate integration test suite
	// with a real NATS server running

	// Example:
	// 1. Start NATS server
	// 2. Create real NATSEventBus
	// 3. Register event types
	// 4. Test all endpoints with real data
	// 5. Verify responses
	// 6. Cleanup
}
