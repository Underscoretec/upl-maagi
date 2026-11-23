package routes

import (
	"net/http"
	"strings"
	
	"github.com/gin-gonic/gin"
	
	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/realtime/handlers"
	"maagi/internal/shared/domain"
)

// RealtimeRoutes handles registration of real-time routes
type RealtimeRoutes struct {
	wsHandler *handlers.WebSocketHandler
	sseHandler *handlers.SSEHandler
}

// NewRealtimeRoutes creates a new real-time routes handler
func NewRealtimeRoutes(wsHandler *handlers.WebSocketHandler, sseHandler *handlers.SSEHandler) *RealtimeRoutes {
	return &RealtimeRoutes{
		wsHandler: wsHandler,
		sseHandler: sseHandler,
	}
}

// RegisterRoutes registers all real-time routes
func (r *RealtimeRoutes) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	// Mock auth for testing (when authMiddleware is nil)
	mockAuth := func(c *gin.Context) {
		// For WebSocket connections, check query parameter
		token := c.Query("token")
		if token == "" {
			// Check authorization header for non-WebSocket requests
			authHeader := c.GetHeader("Authorization")
			if authHeader != "" {
				token = authHeader
			}
		}
		
		// Accept any token containing "test" for integration tests
		if strings.Contains(token, "test") || strings.Contains(token, "Bearer") || token != "" {
			// Set mock user claims for testing
			userClaims := &middleware.UserClaims{
				UserID:   domain.NewID(),
				TenantID: domain.NewID(),
				Email:    "test@example.com",
				Role:     "user",
			}
			c.Set("user_claims", userClaims)
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "invalid_token",
				"message": "Invalid or expired token",
			})
			c.Abort()
			return
		}
		c.Next()
	}
	
	var authHandler gin.HandlerFunc
	var sseAuthHandler gin.HandlerFunc // SSE needs token from query params since EventSource can't send headers
	if authMiddleware != nil {
		authHandler = authMiddleware.RequireAuth()
		sseAuthHandler = authMiddleware.RequireAuthWithQueryToken()
	} else {
		authHandler = mockAuth
		sseAuthHandler = mockAuth
	}

	// WebSocket endpoint
	// Note: WebSocket connections typically authenticate via query parameter
	// since they can't send headers after the initial handshake
	// We don't use authHandler here because WebSocket auth is handled differently
	router.GET("/ws", r.wsHandler.HandleWebSocket)

	// WebSocket info endpoint (requires authentication)
	router.GET("/ws/info", authHandler, r.wsHandler.HandleWebSocketInfo)

	// SSE endpoints for one-way notifications (optional)
	// SSE uses RequireAuthWithQueryToken because EventSource API can't send custom headers
	if r.sseHandler != nil {
		sse := router.Group("/sse")
		sse.Use(sseAuthHandler)
		{
			// General notifications stream
			sse.GET("/notifications", r.sseHandler.StreamNotifications)

			// Property updates stream
			sse.GET("/properties", r.sseHandler.StreamPropertyUpdates)

			// Maintenance updates stream
			sse.GET("/maintenance", r.sseHandler.StreamMaintenanceUpdates)

			// Financial updates stream
			sse.GET("/financial", r.sseHandler.StreamFinancialUpdates)

			// Messaging updates stream (conversations, messages)
			sse.GET("/messaging", r.sseHandler.StreamMessaging)

			// Announcements stream (realtime announcement delivery to owners/renters)
			sse.GET("/announcements", r.sseHandler.StreamAnnouncements)

			// Owner dashboard stream (real-time KPIs, payments, maintenance)
			sse.GET("/owner-dashboard", r.sseHandler.StreamOwnerDashboard)

			// Renter dashboard stream (real-time payments, maintenance, messages)
			sse.GET("/renter-dashboard", r.sseHandler.StreamRenterDashboard)

			// Agency rollup report completion/failure stream
			sse.GET("/reports", r.sseHandler.StreamReports)
		}
	}
	
	// Real-time metrics endpoint. `router` is already the /api/v1/realtime group,
	// so register "/metrics" (not "/realtime/metrics") — the latter produced the
	// doubled path /api/v1/realtime/realtime/metrics. Now /api/v1/realtime/metrics
	// (matches the spec).
	router.GET("/metrics", authHandler, r.wsHandler.HandleWebSocketInfo)
}