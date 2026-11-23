package service

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	
	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/realtime/handlers"
	"maagi/internal/modules/realtime/hub"
	"maagi/internal/modules/realtime/routes"
	"maagi/internal/shared/domain"
)

// RealtimeService manages the real-time communication system
type RealtimeService struct {
	hub          *hub.Hub
	wsHandler    *handlers.WebSocketHandler
	sseHandler   *handlers.SSEHandler
	adminHandler *handlers.AdminHandler
	routes       *routes.RealtimeRoutes
	logger       domain.Logger
}

// Config holds configuration for the realtime service
type Config struct {
	NATSConn       *nats.Conn
	Logger         domain.Logger
	TokenValidator handlers.TokenValidator // Auth service for WebSocket token validation
	AllowedOrigins []string               // Allowed WebSocket origins (e.g. frontend URLs)
	EnableSSE      bool
	EnableAdmin    bool // Enable admin dashboard features
}

// NewRealtimeService creates a new real-time service
func NewRealtimeService(cfg Config) (*RealtimeService, error) {
	if cfg.NATSConn == nil {
		return nil, fmt.Errorf("NATS connection is required")
	}
	
	if cfg.Logger == nil {
		return nil, fmt.Errorf("logger is required")
	}

	if cfg.TokenValidator == nil {
		return nil, fmt.Errorf("token validator is required")
	}
	
	// Create WebSocket hub
	wsHub, err := hub.NewHub(cfg.NATSConn, cfg.Logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create WebSocket hub: %w", err)
	}
	
	// Create handlers
	wsHandler := handlers.NewWebSocketHandler(wsHub, cfg.TokenValidator, cfg.Logger, cfg.AllowedOrigins...)

	var sseHandler *handlers.SSEHandler
	if cfg.EnableSSE {
		sseHandler = handlers.NewSSEHandler(cfg.NATSConn, cfg.Logger)
	}

	var adminHandler *handlers.AdminHandler
	if cfg.EnableAdmin {
		adminCfg := handlers.AdminHandlerConfig{
			Hub:      wsHub,
			NATSConn: cfg.NATSConn,
			Logger:   cfg.Logger,
		}
		var err error
		adminHandler, err = handlers.NewAdminHandler(adminCfg)
		if err != nil {
			return nil, fmt.Errorf("failed to create admin handler: %w", err)
		}
	}

	// Create routes
	rtRoutes := routes.NewRealtimeRoutes(wsHandler, sseHandler)

	return &RealtimeService{
		hub:          wsHub,
		wsHandler:    wsHandler,
		sseHandler:   sseHandler,
		adminHandler: adminHandler,
		routes:       rtRoutes,
		logger:       cfg.Logger,
	}, nil
}

// Start starts the real-time service
func (s *RealtimeService) Start(ctx context.Context) error {
	// Start the WebSocket hub
	go s.hub.Run(ctx)

	// Start admin handler if enabled
	if s.adminHandler != nil {
		if err := s.adminHandler.Start(ctx); err != nil {
			return fmt.Errorf("failed to start admin handler: %w", err)
		}
	}

	s.logger.Info("Real-time service started",
		domain.Field{Key: "websocket", Value: "enabled"},
		domain.Field{Key: "sse", Value: s.sseHandler != nil},
		domain.Field{Key: "admin", Value: s.adminHandler != nil})

	return nil
}

// RegisterRoutes registers the real-time routes with the router
func (s *RealtimeService) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	s.routes.RegisterRoutes(router, authMiddleware)
}

// GetHub returns the WebSocket hub (for testing)
func (s *RealtimeService) GetHub() *hub.Hub {
	return s.hub
}

// GetMetrics returns real-time service metrics
func (s *RealtimeService) GetMetrics() hub.Metrics {
	return s.hub.GetMetrics()
}

// BroadcastToTenant sends a message to all clients of a specific tenant
func (s *RealtimeService) BroadcastToTenant(tenantID domain.ID, messageType, topic string, data interface{}) {
	msg := &hub.Message{
		Type:      hub.MessageType(messageType),
		Topic:     topic,
		Data:      data,
		TenantID:  tenantID,
	}
	s.hub.BroadcastToTenant(tenantID, msg)
}

// BroadcastToUser sends a message to all connections of a specific user
func (s *RealtimeService) BroadcastToUser(tenantID, userID domain.ID, messageType, topic string, data interface{}) {
	msg := &hub.Message{
		Type:     hub.MessageType(messageType),
		Topic:    topic,
		Data:     data,
		TenantID: tenantID,
		UserID:   userID,
	}
	s.hub.BroadcastToUser(tenantID, userID, msg)
}

// GetAdminHandler returns the admin handler (for testing or external integration)
func (s *RealtimeService) GetAdminHandler() *handlers.AdminHandler {
	return s.adminHandler
}

// Stop gracefully stops the real-time service
func (s *RealtimeService) Stop() error {
	if s.adminHandler != nil {
		if err := s.adminHandler.Stop(); err != nil {
			s.logger.Error("Failed to stop admin handler",
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	s.logger.Info("Real-time service stopped")
	return nil
}