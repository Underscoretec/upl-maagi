package modules

import (
	"context"
	"fmt"
	"log"

	"maagi/cmd/api/bootstrap"
	"maagi/internal/shared/infrastructure/events"
	sharedHttp "maagi/internal/shared/interfaces/http"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// EventsModule handles event system routes and management
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Register Event Catalog API routes for event discovery
// - Expose event system introspection endpoints
// - Provide runtime event type validation and search
type EventsModule struct {
	// Handlers
	catalogHandler *sharedHttp.EventCatalogHandler
}

// NewEventsModule creates a new events module
func NewEventsModule() *EventsModule {
	return &EventsModule{}
}

// Name returns the module name for logging
func (m *EventsModule) Name() string {
	return "Events"
}

// Startup initializes the events module
//
// The Events module is lightweight and doesn't require infrastructure initialization
// as it reuses the shared EventSystem already initialized by the application.
//
// Initialization flow:
// 1. Verify EventSystem is available
// 2. Handler creation is deferred to RegisterRoutes phase
func (m *EventsModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Events module...")

	// Verify EventSystem is initialized
	if app.EventSystem == nil {
		return fmt.Errorf("event system not initialized - cannot start Events module")
	}

	eventBus := app.EventSystem.GetEventBus()
	if eventBus == nil {
		return fmt.Errorf("event bus not available - cannot start Events module")
	}

	app.Logger.Info("Events module started successfully")
	return nil
}

// RegisterRoutes registers Event Catalog API routes
//
// Endpoints registered:
// - GET /api/v1/events/catalog/types - List all event types
// - GET /api/v1/events/catalog/types/:eventType - Get specific event type
// - GET /api/v1/events/catalog/categories - List all categories
// - GET /api/v1/events/catalog/categories/:category/types - Events by category
// - GET /api/v1/events/catalog/streams - List all streams
// - GET /api/v1/events/catalog/streams/:streamName - Stream details
// - GET /api/v1/events/catalog/stats - Event system statistics
// - GET /api/v1/events/catalog/health - Health check
// - GET /api/v1/events/catalog/search - Search events
func (m *EventsModule) RegisterRoutes(app *bootstrap.Application) error {
	log.Println("📦 Registering Event Catalog API routes...")

	// Get the NATS event bus from the event system
	if app.EventSystem == nil {
		return fmt.Errorf("event system not initialized")
	}

	eventBus := app.EventSystem.GetEventBus()
	if eventBus == nil {
		return fmt.Errorf("event bus not available")
	}

	// Cast to NATSEventBus to access event registry
	natsEventBus, ok := eventBus.(*events.NATSEventBus)
	if !ok {
		return fmt.Errorf("event bus is not a NATS event bus")
	}

	// Create event catalog handler
	m.catalogHandler = sharedHttp.NewEventCatalogHandler(natsEventBus)

	// Register routes under /api/v1/events/catalog.
	// This is platform/operator introspection (NATS stream names, stats, health) — it
	// must not be anonymous. Gate behind auth + tenant context + platform-admin only.
	// See docs/proposals/agency/home-and-leasing/permission-matrix.md §5 (P0 #3).
	authModule := app.ModuleRegistry.GetModule("Auth").(*AuthModule)
	authMiddleware := authModule.GetAuthMiddleware()
	// API-namespace migration: relocated /api/v1/events/catalog →
	// /api/v1/admin/events/catalog (platform-admin introspection).
	catalogGroup := app.Router.Group("/api/v1/admin/events/catalog")
	catalogGroup.Use(authMiddleware.RequireAuth())
	catalogGroup.Use(sharedMiddleware.TenantContextMiddleware())
	catalogGroup.Use(sharedMiddleware.SystemAdminOnlyMiddleware())
	{
		// Event type discovery endpoints
		catalogGroup.GET("/types", m.catalogHandler.ListEventTypes)
		catalogGroup.GET("/types/:eventType", m.catalogHandler.GetEventType)
		catalogGroup.GET("/categories", m.catalogHandler.ListCategories)
		catalogGroup.GET("/categories/:category/types", m.catalogHandler.ListEventTypesByCategory)

		// Stream information endpoints
		catalogGroup.GET("/streams", m.catalogHandler.ListStreams)
		catalogGroup.GET("/streams/:streamName", m.catalogHandler.GetStreamInfo)

		// Statistics and health endpoints
		catalogGroup.GET("/stats", m.catalogHandler.GetStatistics)
		catalogGroup.GET("/health", m.catalogHandler.GetHealth)

		// Search and filtering endpoints
		catalogGroup.GET("/search", m.catalogHandler.SearchEventTypes)
	}

	log.Println("✅ Event Catalog API routes registered (9 endpoints)")
	log.Println("   - GET /api/v1/admin/events/catalog/types")
	log.Println("   - GET /api/v1/admin/events/catalog/types/:eventType")
	log.Println("   - GET /api/v1/admin/events/catalog/categories")
	log.Println("   - GET /api/v1/admin/events/catalog/categories/:category/types")
	log.Println("   - GET /api/v1/admin/events/catalog/streams")
	log.Println("   - GET /api/v1/admin/events/catalog/streams/:streamName")
	log.Println("   - GET /api/v1/admin/events/catalog/stats")
	log.Println("   - GET /api/v1/admin/events/catalog/health")
	log.Println("   - GET /api/v1/admin/events/catalog/search")

	return nil
}

// Shutdown performs cleanup when the module is being shut down
func (m *EventsModule) Shutdown(ctx context.Context) error {
	// No cleanup required - handler will be garbage collected
	return nil
}

// GetCatalogHandler returns the event catalog handler (for testing)
func (m *EventsModule) GetCatalogHandler() *sharedHttp.EventCatalogHandler {
	return m.catalogHandler
}
