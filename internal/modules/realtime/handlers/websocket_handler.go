package handlers

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	authServices "maagi/internal/modules/auth/application/services"
	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/realtime/hub"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// TokenValidator defines the interface for JWT token validation
type TokenValidator interface {
	ValidateToken(tokenString string) (*authServices.JWTClaims, error)
}

// WebSocketHandler handles WebSocket connections
type WebSocketHandler struct {
	hub         *hub.Hub
	authService TokenValidator
	upgrader    websocket.Upgrader
	logger      domain.Logger
}

// NewWebSocketHandler creates a new WebSocket handler.
// allowedOrigins should include all frontend URLs (e.g. from config.GetFrontendURL()).
// The ALLOWED_ORIGINS env var is also checked for backward compatibility.
func NewWebSocketHandler(hub *hub.Hub, authService TokenValidator, logger domain.Logger, allowedOrigins ...string) *WebSocketHandler {
	// Build a set of configured origins for O(1) lookup
	originSet := make(map[string]bool)
	for _, o := range allowedOrigins {
		if o != "" {
			originSet[o] = true
		}
	}
	// Also load from ALLOWED_ORIGINS env var for backward compatibility
	if envOrigins := os.Getenv("ALLOWED_ORIGINS"); envOrigins != "" {
		for _, o := range strings.Split(envOrigins, ",") {
			if o = strings.TrimSpace(o); o != "" {
				originSet[o] = true
			}
		}
	}

	return &WebSocketHandler{
		hub:         hub,
		authService: authService,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")

				// Allow connections without Origin header (testing tools)
				if origin == "" {
					return true
				}

				// Always allow localhost / dev origins
				if strings.Contains(origin, "localhost") ||
					strings.Contains(origin, "127.0.0.1") ||
					strings.HasPrefix(origin, "file://") ||
					strings.Contains(origin, "10.89.0") {
					return true
				}

				// Allow Tailscale domains
				if strings.HasSuffix(origin, ".ts.net") ||
					strings.HasSuffix(origin, ".tailscale.com") {
					return true
				}

				// Check configured origins (from constructor args + ALLOWED_ORIGINS env)
				if originSet[origin] {
					return true
				}

				// Development mode: allow all
				if os.Getenv("SERVER_ENV") == "development" || os.Getenv("APP_ENV") == "development" {
					return true
				}

				if logger != nil {
					logger.Warn("WebSocket origin rejected",
						domain.Field{Key: "origin", Value: origin})
				}
				return false
			},
		},
		logger: logger,
	}
}

// HandleWebSocket handles WebSocket upgrade requests
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	// Extract token from query parameter for WebSocket authentication
	token := c.Query("token")

	h.logger.Info("WebSocket connection attempt",
		domain.Field{Key: "has_token", Value: token != ""},
		domain.Field{Key: "user_agent", Value: c.GetHeader("User-Agent")})

	// Validate token is present
	if token == "" {
		h.logger.Warn("WebSocket connection rejected - no token provided")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required - token missing"})
		return
	}

	// Validate JWT token using auth service
	claims, err := h.authService.ValidateToken(token)
	if err != nil {
		h.logger.Warn("WebSocket connection rejected - invalid token",
			domain.Field{Key: "error", Value: err.Error()})
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
		return
	}

	// Parse domain IDs from claims
	userID, err := domain.ParseID(claims.UserID)
	if err != nil {
		h.logger.Error("Invalid user ID in token claims",
			domain.Field{Key: "user_id", Value: claims.UserID},
			domain.Field{Key: "error", Value: err.Error()})
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user ID in token"})
		return
	}

	tenantID, err := domain.ParseID(claims.TenantID)
	if err != nil {
		h.logger.Error("Invalid tenant ID in token claims",
			domain.Field{Key: "tenant_id", Value: claims.TenantID},
			domain.Field{Key: "error", Value: err.Error()})
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid tenant ID in token"})
		return
	}

	// Create user claims for WebSocket client
	userClaims := &middleware.UserClaims{
		UserID:   userID,
		TenantID: tenantID,
		Email:    claims.Email,
		Role:     claims.Role,
	}

	h.logger.Info("WebSocket token validated successfully",
		domain.Field{Key: "user_id", Value: userID.String()},
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "email", Value: claims.Email})
	
	// Upgrade HTTP connection to WebSocket
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Error("Failed to upgrade connection",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "user_id", Value: userID})
		return
	}
	
	h.logger.Info("WebSocket connection upgraded successfully",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "user_id", Value: userID})
	
	// Create client configuration
	clientConfig := hub.ClientConfig{
		TenantID: tenantID,
		UserID:   userID,
		Roles:    []string{userClaims.Role},
	}
	
	// Create new client
	client := hub.NewClient(h.hub, conn, clientConfig)
	
	h.logger.Info("WebSocket client created",
		domain.Field{Key: "client_id", Value: client.ClientID()})
	
	// Register client with hub
	h.hub.Register(client)
	
	h.logger.Info("WebSocket client registered with hub",
		domain.Field{Key: "client_id", Value: client.ClientID()})
	
	// Log successful connection
	h.logger.Info("WebSocket connection established",
		domain.Field{Key: "tenant_id", Value: tenantID},
		domain.Field{Key: "user_id", Value: userID},
		domain.Field{Key: "client_id", Value: client.ClientID()})
	
	// Start client message pumps
	client.Run()
}

// HandleWebSocketInfo returns information about WebSocket endpoint
func (h *WebSocketHandler) HandleWebSocketInfo(c *gin.Context) {
	metrics := h.hub.GetMetrics()
	
	presentation.SendSuccessResponse(c, http.StatusOK, "WebSocket information retrieved", gin.H{
		"status": "healthy",
		"metrics": gin.H{
			"active_connections":  metrics.ActiveConnections,
			"total_connections":   metrics.ConnectionsTotal,
			"messages_sent":       metrics.MessagesSent,
			"messages_received":   metrics.MessagesReceived,
			"errors":              metrics.ErrorsTotal,
		},
		"websocket_url": "/ws",
		"supported_protocols": []string{
			"wss", // WebSocket Secure
			"ws",  // WebSocket (development only)
		},
		"message_types": []string{
			"subscribe",
			"unsubscribe",
			"publish",
			"ping",
		},
		"event_topics": []string{
			"property.*",
			"listing.*",
			"user.*",
			"rental.*",
			"maintenance.*",
			"financial.*",
			"notification.*",
			"chat.*",
			// Admin dashboard specific topics
			"admin.health.*",      // Health metrics streaming
			"admin.tenant.*",      // Tenant management updates
			"admin.system.*",      // System-wide alerts and status
			"admin.performance.*", // Live performance metrics
		},
	})
}