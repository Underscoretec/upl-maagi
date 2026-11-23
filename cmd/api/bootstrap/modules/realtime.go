package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	authServices "maagi/internal/modules/auth/application/services"
	realtimeHandlers "maagi/internal/modules/realtime/handlers"
	realtimeHub "maagi/internal/modules/realtime/hub"
	realtimeRoutes "maagi/internal/modules/realtime/routes"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
)

// RealtimeModule handles WebSocket and Server-Sent Events (SSE) initialization
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Initialize WebSocket hub for real-time connections
// - Create WebSocket and SSE handlers
// - Register WebSocket and SSE routes
// - Manage real-time event distribution via NATS
type RealtimeModule struct {
	// Core components
	hub        *realtimeHub.Hub
	natsConn   *nats.Conn

	// Handlers
	wsHandler  *realtimeHandlers.WebSocketHandler
	sseHandler *realtimeHandlers.SSEHandler

	// Routes
	realtimeRoutes *realtimeRoutes.RealtimeRoutes
}

// NewRealtimeModule creates a new realtime module
func NewRealtimeModule() *RealtimeModule {
	return &RealtimeModule{}
}

// Name returns the module name for logging
func (m *RealtimeModule) Name() string {
	return "Realtime"
}

// Startup initializes the realtime module with all dependencies
//
// Initialization flow:
// 1. Get NATS connection from event system
// 2. Create WebSocket hub
// 3. Start hub goroutine
// 4. Create WebSocket and SSE handlers
// 5. Initialize routes
//
// NOTE: Routes are registered via helper method (needs auth middleware and router)
func (m *RealtimeModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Realtime module...")

	// === Phase 1: Get NATS Connection ===
	app.Logger.Info("Getting NATS connection for realtime module...")

	natsConn, err := app.EventSystem.GetNATSConnection()
	if err != nil {
		return fmt.Errorf("failed to get NATS connection for realtime module: %w", err)
	}
	m.natsConn = natsConn

	app.Logger.Info("Got NATS connection for realtime module")

	// === Phase 2: Create WebSocket Hub ===
	app.Logger.Info("Creating WebSocket hub...")

	hub, err := realtimeHub.NewHub(natsConn, app.Logger)
	if err != nil {
		return fmt.Errorf("failed to create WebSocket hub: %w", err)
	}
	m.hub = hub

	// Register hub in service registry
	app.ServiceRegistry.MustRegister("realtime.hub", hub)

	app.Logger.Info("WebSocket hub created successfully")

	// === Phase 3: Start Hub ===
	app.Logger.Info("Starting WebSocket hub...")

	// Start hub in background goroutine
	go hub.Run(ctx)

	app.Logger.Info("WebSocket hub started")

	// === Phase 4: Create Handlers ===
	app.Logger.Info("Creating realtime handlers...")

	// Get auth service for WebSocket token validation
	authService, err := bootstrap.GetService[*authServices.AuthService](app, "auth.authService")
	if err != nil {
		return fmt.Errorf("failed to get auth service for realtime module: %w", err)
	}

	m.wsHandler = realtimeHandlers.NewWebSocketHandler(hub, authService, app.Logger, app.Config.GetAllowedOrigins()...)
	m.sseHandler = realtimeHandlers.NewSSEHandler(natsConn, app.Logger)

	app.Logger.Info("Realtime handlers created successfully")

	// === Phase 5: Initialize Routes ===
	m.realtimeRoutes = realtimeRoutes.NewRealtimeRoutes(m.wsHandler, m.sseHandler)

	// === Phase 6: HTTP Routes (Deferred) ===
	// NOTE: Route registration deferred to helper method
	// WebSocket endpoint needs special handling (no auth middleware)

	// === Phase 7: Event Handlers (Placeholder) ===
	// NOTE: Realtime module subscribes to NATS events and broadcasts to connected clients
	// This is handled internally by the Hub

	app.Logger.Info("Realtime module started successfully")
	app.Logger.Info(fmt.Sprintf("  - Hub: WebSocket hub running"))
	app.Logger.Info(fmt.Sprintf("  - Handlers: WebSocket, SSE"))

	return nil
}

// RegisterRoutes sets up realtime routes
// WebSocket connections have special authentication via query parameters
func (m *RealtimeModule) RegisterRoutes(app *bootstrap.Application, router *gin.Engine, authMiddle *authMiddleware.AuthMiddleware) error {
	app.Logger.Info("Registering realtime HTTP routes...")

	// Setup Realtime routes under /api/v1/realtime
	v1 := router.Group("/api/v1")
	realtimeGroup := v1.Group("/realtime")
	m.realtimeRoutes.RegisterRoutes(realtimeGroup, authMiddle)

	// The WebSocket endpoint is served at /api/v1/realtime/ws (registered by
	// realtimeRoutes above). The former root-level /ws alias was removed — it hit
	// the same handler, and like /api/v1/realtime/ws it carries no gin auth
	// middleware (WS authenticates via the ?token= query param inside the handler).
	app.Logger.Info("Realtime routes registered successfully")

	return nil
}

// Shutdown gracefully shuts down the realtime module
func (m *RealtimeModule) Shutdown(ctx context.Context) error {
	if m.hub != nil {
		// Hub has internal shutdown mechanism
		// Add shutdown logic if needed
	}
	return nil
}

// GetHub returns the WebSocket hub for use by other modules
func (m *RealtimeModule) GetHub() *realtimeHub.Hub {
	return m.hub
}

// GetWebSocketHandler returns the WebSocket handler
func (m *RealtimeModule) GetWebSocketHandler() *realtimeHandlers.WebSocketHandler {
	return m.wsHandler
}

// GetSSEHandler returns the SSE handler
func (m *RealtimeModule) GetSSEHandler() *realtimeHandlers.SSEHandler {
	return m.sseHandler
}
