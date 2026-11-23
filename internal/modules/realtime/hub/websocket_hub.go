package hub

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/nats-io/nats.go"
	
	"maagi/internal/shared/domain"
)

// Hub maintains the set of active clients and broadcasts messages to clients
type Hub struct {
	// Registered clients mapped by tenant ID
	clients map[domain.ID]map[*Client]bool
	
	// Channel for client registration
	register chan *Client
	
	// Channel for client unregistration
	unregister chan *Client
	
	// Inbound messages from clients
	broadcast chan *Message
	
	// NATS connection for event system integration
	natsConn *nats.Conn
	jsContext nats.JetStreamContext
	
	// Subscriptions to NATS subjects
	subscriptions map[string]*nats.Subscription
	
	// Logger
	logger domain.Logger
	
	// Mutex for thread-safe operations
	mu sync.RWMutex
	
	// Metrics
	metrics *Metrics
}

// Client represents a WebSocket client connection
type Client struct {
	hub *Hub
	
	// WebSocket connection
	conn *websocket.Conn
	
	// Buffered channel of outbound messages
	send chan []byte
	
	// Client identification
	tenantID domain.ID
	userID   domain.ID
	clientID string
	
	// User roles for authorization
	roles []string
	
	// Subscribed topics
	topics map[string]bool
	
	// Rate limiter
	rateLimiter *RateLimiter
	
	// Connection metadata
	connectedAt time.Time
	lastPing    time.Time
}

// Message represents a real-time message
type Message struct {
	ID        string                 `json:"id"`
	Type      MessageType            `json:"type"`
	Topic     string                 `json:"topic"`
	Data      interface{}            `json:"data"`
	TenantID  domain.ID              `json:"tenant_id,omitempty"`
	UserID    domain.ID              `json:"user_id,omitempty"`
	Timestamp int64                  `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// MessageType represents the type of real-time message
type MessageType string

const (
	// Client to Server message types
	MessageTypeSubscribe   MessageType = "subscribe"
	MessageTypeUnsubscribe MessageType = "unsubscribe"
	MessageTypePublish     MessageType = "publish"
	MessageTypePing        MessageType = "ping"
	
	// Server to Client message types
	MessageTypeEvent        MessageType = "event"
	MessageTypeNotification MessageType = "notification"
	MessageTypeAck          MessageType = "ack"
	MessageTypeError        MessageType = "error"
	MessageTypePong         MessageType = "pong"
	
	// System message types
	MessageTypeConnected    MessageType = "connected"
	MessageTypeDisconnected MessageType = "disconnected"
	MessageTypeReconnect    MessageType = "reconnect"
)

// Metrics tracks WebSocket hub metrics
type Metrics struct {
	ConnectionsTotal   int64
	MessagesReceived   int64
	MessagesSent       int64
	ErrorsTotal        int64
	ActiveConnections  int64
	mu                 sync.Mutex
}

// NewHub creates a new WebSocket hub
func NewHub(natsConn *nats.Conn, logger domain.Logger) (*Hub, error) {
	js, err := natsConn.JetStream()
	if err != nil {
		return nil, fmt.Errorf("failed to create JetStream context: %w", err)
	}
	
	hub := &Hub{
		clients:       make(map[domain.ID]map[*Client]bool),
		register:      make(chan *Client),
		unregister:    make(chan *Client),
		broadcast:     make(chan *Message, 256),
		natsConn:      natsConn,
		jsContext:     js,
		subscriptions: make(map[string]*nats.Subscription),
		logger:        logger,
		metrics:       &Metrics{},
	}
	
	return hub, nil
}

// Run starts the hub's main event loop
func (h *Hub) Run(ctx context.Context) {
	// Subscribe to NATS events
	if err := h.subscribeToNATSEvents(); err != nil {
		h.logger.Error("Failed to subscribe to NATS events",
			domain.Field{Key: "error", Value: err.Error()})
	}
	
	// Start metrics reporting
	go h.reportMetrics(ctx)
	
	for {
		select {
		case <-ctx.Done():
			h.shutdown()
			return
			
		case client := <-h.register:
			h.registerClient(client)
			
		case client := <-h.unregister:
			h.unregisterClient(client)
			
		case message := <-h.broadcast:
			h.handleBroadcast(message)
		}
	}
}

// registerClient registers a new client connection
func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	if h.clients[client.tenantID] == nil {
		h.clients[client.tenantID] = make(map[*Client]bool)
	}
	
	h.clients[client.tenantID][client] = true
	
	h.metrics.mu.Lock()
	h.metrics.ConnectionsTotal++
	h.metrics.ActiveConnections++
	h.metrics.mu.Unlock()
	
	// Send welcome message
	welcomeMsg := &Message{
		Type:      MessageTypeConnected,
		TenantID:  client.tenantID,
		UserID:    client.userID,
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"client_id": client.clientID,
			"server_time": time.Now().UTC(),
		},
	}
	
	if data, err := json.Marshal(welcomeMsg); err == nil {
		select {
		case client.send <- data:
			h.metrics.mu.Lock()
			h.metrics.MessagesSent++
			h.metrics.mu.Unlock()
		default:
			// Client's send channel is full
		}
	}
	
	h.logger.Info("Client connected",
		domain.Field{Key: "tenant_id", Value: client.tenantID},
		domain.Field{Key: "user_id", Value: client.userID},
		domain.Field{Key: "client_id", Value: client.clientID})
}

// unregisterClient removes a client connection
func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	if clients, ok := h.clients[client.tenantID]; ok {
		if _, ok := clients[client]; ok {
			delete(clients, client)
			close(client.send)
			
			// Clean up tenant map if empty
			if len(clients) == 0 {
				delete(h.clients, client.tenantID)
			}
			
			h.metrics.mu.Lock()
			h.metrics.ActiveConnections--
			h.metrics.mu.Unlock()
			
			h.logger.Info("Client disconnected",
				domain.Field{Key: "tenant_id", Value: client.tenantID},
				domain.Field{Key: "user_id", Value: client.userID},
				domain.Field{Key: "client_id", Value: client.clientID})
		}
	}
}

// handleBroadcast processes broadcast messages
func (h *Hub) handleBroadcast(message *Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	
	data, err := json.Marshal(message)
	if err != nil {
		h.logger.Error("Failed to marshal message",
			domain.Field{Key: "error", Value: err.Error()})
		return
	}
	
	// If message has a specific tenant, only send to that tenant's clients
	var emptyID domain.ID
	if message.TenantID != emptyID {
		if clients, ok := h.clients[message.TenantID]; ok {
			for client := range clients {
				// Check if client is subscribed to the topic
				if client.isSubscribedToTopic(message.Topic) {
					select {
					case client.send <- data:
						h.metrics.mu.Lock()
						h.metrics.MessagesSent++
						h.metrics.mu.Unlock()
					default:
						// Client's send channel is full, close it
						h.unregister <- client
					}
				}
			}
		}
	} else {
		// Broadcast to all clients subscribed to the topic
		for _, clients := range h.clients {
			for client := range clients {
				if client.isSubscribedToTopic(message.Topic) {
					select {
					case client.send <- data:
						h.metrics.mu.Lock()
						h.metrics.MessagesSent++
						h.metrics.mu.Unlock()
					default:
						h.unregister <- client
					}
				}
			}
		}
	}
}

// subscribeToNATSEvents subscribes to relevant NATS subjects
func (h *Hub) subscribeToNATSEvents() error {
	subjects := []string{
		"property.>",
		"listing.>",
		"user.>",
		"rental.>",
		"maintenance.>",
		"financial.>",
		"notification.>",
		"document.>",             // Document events (generated, sent, archived)
		"shared.>",               // Shared module events (bulk import, etc.)
		"import.>",               // Import job events (bulk import status changes)
		"kpi.>",                  // KPI metric events (real-time dashboard updates)
		// Admin dashboard specific subjects
		"health_metric.>",        // Health metrics events
		"service_health.>",       // Service health events
		"system_health.>",        // System health alerts
		"health_check.>",         // Health check completed events
		"health_dashboard.>",     // Health dashboard access events
		"tenant.>",               // Tenant management events
		"admin.>",                // Admin-specific events
	}
	
	for _, subject := range subjects {
		sub, err := h.natsConn.Subscribe(subject, func(msg *nats.Msg) {
			h.handleNATSMessage(msg)
		})
		if err != nil {
			return fmt.Errorf("failed to subscribe to %s: %w", subject, err)
		}
		h.subscriptions[subject] = sub
	}

	return nil
}

// handleNATSMessage processes messages from NATS
func (h *Hub) handleNATSMessage(msg *nats.Msg) {
	// Log receipt of NATS message for debugging
	h.logger.Info("📨 WebSocket hub received NATS message",
		domain.Field{Key: "subject", Value: msg.Subject},
		domain.Field{Key: "data_size", Value: len(msg.Data)})

	// Parse NATS message - for now, assume it's a generic event structure
	var eventData map[string]interface{}
	if err := json.Unmarshal(msg.Data, &eventData); err != nil {
		h.logger.Error("Failed to unmarshal NATS message",
			domain.Field{Key: "error", Value: err.Error()})
		return
	}

	// Transform admin-specific events to appropriate WebSocket topics
	wsSubject := h.transformNATSSubjectToWebSocketTopic(msg.Subject, eventData)

	h.logger.Info("📤 Broadcasting NATS event to WebSocket clients",
		domain.Field{Key: "nats_subject", Value: msg.Subject},
		domain.Field{Key: "ws_topic", Value: wsSubject})

	// Transform event data for admin dashboard events
	transformedData := h.transformEventData(msg.Subject, eventData)

	// Create WebSocket message from NATS event
	wsMessage := &Message{
		ID:        domain.NewID().String(),
		Type:      MessageTypeEvent,
		Topic:     wsSubject,
		Data:      transformedData,
		Timestamp: time.Now().Unix(),
		Metadata:  h.createEventMetadata(msg.Subject, eventData),
	}

	// Broadcast to relevant clients
	h.broadcast <- wsMessage
}

// transformEventData transforms NATS event data for admin dashboard
func (h *Hub) transformEventData(natsSubject string, eventData map[string]interface{}) interface{} {
	if !h.isAdminEvent(natsSubject) {
		return eventData
	}

	// For admin events, wrap in dashboard-friendly format
	return map[string]interface{}{
		"original_event":    eventData,
		"dashboard_display": h.createDashboardDisplay(natsSubject, eventData),
	}
}

// createDashboardDisplay creates display-friendly data for admin dashboard
func (h *Hub) createDashboardDisplay(natsSubject string, eventData map[string]interface{}) map[string]interface{} {
	display := make(map[string]interface{})

	// Health metric events
	if strings.HasPrefix(natsSubject, "health_metric.") {
		display["type"] = "health_metric"
		if serviceName, ok := eventData["service_name"].(string); ok {
			display["service"] = serviceName
		}
		if metricName, ok := eventData["metric_name"].(string); ok {
			display["metric"] = metricName
		}
		if value, ok := eventData["value"]; ok {
			display["value"] = value
		}
		if status, ok := eventData["status"].(string); ok {
			display["status"] = status
		}
		if newStatus, ok := eventData["new_status"].(string); ok {
			display["status"] = newStatus
		}
	}

	// System health alerts
	if strings.HasPrefix(natsSubject, "system_health.") {
		display["type"] = "system_alert"
		if alertLevel, ok := eventData["alert_level"].(string); ok {
			display["alert_level"] = alertLevel
			display["requires_action"] = alertLevel == "critical" || alertLevel == "warning"
		}
		if alertMsg, ok := eventData["alert_message"].(string); ok {
			display["message"] = alertMsg
		}
		if services, ok := eventData["affected_services"]; ok {
			display["affected_services"] = services
		}
	}

	// Tenant events
	if strings.HasPrefix(natsSubject, "tenant.") {
		display["type"] = "tenant_event"
		if tenantName, ok := eventData["tenant_name"].(string); ok {
			display["tenant"] = tenantName
		}
		if tenantDomain, ok := eventData["tenant_domain"].(string); ok {
			display["domain"] = tenantDomain
		}
		if step, ok := eventData["step"].(string); ok {
			display["step"] = step
		}
	}

	return display
}

// createEventMetadata creates metadata for WebSocket event
func (h *Hub) createEventMetadata(natsSubject string, eventData map[string]interface{}) map[string]interface{} {
	metadata := map[string]interface{}{
		"source":  h.getEventSource(natsSubject),
		"subject": natsSubject,
	}

	// Add admin-specific metadata
	if h.isAdminEvent(natsSubject) {
		metadata["is_admin_event"] = true
		metadata["priority"] = h.getEventPriority(natsSubject, eventData)

		// Add urgent flag for critical events
		if metadata["priority"] == "critical" {
			metadata["urgent"] = true
		}
	}

	return metadata
}

// getEventSource determines the source category of an event
func (h *Hub) getEventSource(natsSubject string) string {
	if strings.HasPrefix(natsSubject, "health_metric.") ||
	   strings.HasPrefix(natsSubject, "service_health.") ||
	   strings.HasPrefix(natsSubject, "health_check.") {
		return "health_metrics"
	}
	if strings.HasPrefix(natsSubject, "system_health.") {
		return "system_alerts"
	}
	if strings.HasPrefix(natsSubject, "tenant.") {
		return "tenant_management"
	}
	if strings.HasPrefix(natsSubject, "property.") {
		return "property"
	}
	if strings.HasPrefix(natsSubject, "listing.") {
		return "listing"
	}
	if strings.HasPrefix(natsSubject, "user.") {
		return "user"
	}
	if strings.HasPrefix(natsSubject, "rental.") {
		return "rental"
	}
	if strings.HasPrefix(natsSubject, "maintenance.") {
		return "maintenance"
	}
	if strings.HasPrefix(natsSubject, "financial.") {
		return "financial"
	}
	if strings.HasPrefix(natsSubject, "notification.") {
		return "notification"
	}
	return "nats"
}

// BroadcastToTenant sends a message to all clients of a specific tenant
func (h *Hub) BroadcastToTenant(tenantID domain.ID, message *Message) {
	message.TenantID = tenantID
	h.broadcast <- message
}

// BroadcastToUser sends a message to all connections of a specific user
func (h *Hub) BroadcastToUser(tenantID, userID domain.ID, message *Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	
	data, err := json.Marshal(message)
	if err != nil {
		return
	}
	
	if clients, ok := h.clients[tenantID]; ok {
		for client := range clients {
			if client.userID == userID {
				select {
				case client.send <- data:
				default:
					h.unregister <- client
				}
			}
		}
	}
}

// Register registers a client with the hub
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// GetMetrics returns current hub metrics
func (h *Hub) GetMetrics() Metrics {
	h.metrics.mu.Lock()
	defer h.metrics.mu.Unlock()
	return *h.metrics
}

// reportMetrics periodically logs metrics
func (h *Hub) reportMetrics(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			metrics := h.GetMetrics()
			h.logger.Info("WebSocket hub metrics",
				domain.Field{Key: "active_connections", Value: metrics.ActiveConnections},
				domain.Field{Key: "total_connections", Value: metrics.ConnectionsTotal},
				domain.Field{Key: "messages_sent", Value: metrics.MessagesSent},
				domain.Field{Key: "messages_received", Value: metrics.MessagesReceived},
				domain.Field{Key: "errors", Value: metrics.ErrorsTotal})
		}
	}
}

// shutdown gracefully shuts down the hub
func (h *Hub) shutdown() {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	// Unsubscribe from NATS
	for _, sub := range h.subscriptions {
		sub.Unsubscribe()
	}
	
	// Close all client connections
	for _, clients := range h.clients {
		for client := range clients {
			close(client.send)
		}
	}
	
	h.logger.Info("WebSocket hub shutdown complete")
}

// Client methods

// isSubscribedToTopic checks if client is subscribed to a topic
func (c *Client) isSubscribedToTopic(topic string) bool {
	if c.topics == nil {
		return false
	}
	
	// Check exact match
	if c.topics[topic] {
		return true
	}
	
	// Check wildcard subscriptions
	for subscribedTopic := range c.topics {
		if matchTopic(subscribedTopic, topic) {
			return true
		}
	}
	
	return false
}

// matchTopic checks if a topic matches a pattern (supports wildcards)
func matchTopic(pattern, topic string) bool {
	// Simple wildcard matching
	// "property.*" matches "property.created", "property.updated", etc.
	// "property.>" matches all property events and sub-events

	if pattern == topic {
		return true
	}

	if pattern == "*" || pattern == ">" {
		return true
	}

	// Handle ".*" wildcard pattern
	if strings.HasSuffix(pattern, ".*") {
		prefix := strings.TrimSuffix(pattern, ".*")
		if strings.HasPrefix(topic, prefix+".") {
			// Check that there's exactly one more segment after the prefix
			remainder := strings.TrimPrefix(topic, prefix+".")
			if !strings.Contains(remainder, ".") {
				return true
			}
		}
	}

	// Handle ".>" wildcard pattern (matches all sub-topics)
	if strings.HasSuffix(pattern, ".>") {
		prefix := strings.TrimSuffix(pattern, ".>")
		if strings.HasPrefix(topic, prefix+".") {
			return true
		}
	}

	return false
}

// transformNATSSubjectToWebSocketTopic transforms NATS subjects to WebSocket topics for admin dashboard
func (h *Hub) transformNATSSubjectToWebSocketTopic(natsSubject string, eventData map[string]interface{}) string {
	// Health-related events -> admin.health.*
	if strings.HasPrefix(natsSubject, "health_metric.") {
		switch {
		case strings.Contains(natsSubject, "recorded"):
			return "admin.health.metrics.recorded"
		case strings.Contains(natsSubject, "threshold_breached"):
			return "admin.health.metrics.threshold_breached"
		case strings.Contains(natsSubject, "recovered"):
			return "admin.health.metrics.recovered"
		default:
			return "admin.health.metrics.updated"
		}
	}

	if strings.HasPrefix(natsSubject, "service_health.") {
		return "admin.health.services.updated"
	}

	if strings.HasPrefix(natsSubject, "system_health.") {
		return "admin.system.health.alert"
	}

	if strings.HasPrefix(natsSubject, "health_check.") {
		return "admin.health.check.completed"
	}

	if strings.HasPrefix(natsSubject, "health_dashboard.") {
		return "admin.health.dashboard.accessed"
	}

	// Tenant-related events -> admin.tenant.*
	if strings.HasPrefix(natsSubject, "tenant.") {
		switch {
		case strings.Contains(natsSubject, "created"):
			return "admin.tenant.created"
		case strings.Contains(natsSubject, "step_completed"):
			// Check step_completed BEFORE general "completed" check
			return "admin.tenant.onboarding.step_completed"
		case strings.Contains(natsSubject, "onboarding.completed"):
			// Exact match for onboarding.completed
			return "admin.tenant.onboarding.completed"
		case strings.Contains(natsSubject, "onboarding"):
			// Other onboarding events
			return "admin.tenant.onboarding.updated"
		case strings.Contains(natsSubject, "activated"):
			return "admin.tenant.status.activated"
		case strings.Contains(natsSubject, "suspended"):
			return "admin.tenant.status.suspended"
		case strings.Contains(natsSubject, "deleted"):
			return "admin.tenant.deleted"
		case strings.Contains(natsSubject, "settings"):
			return "admin.tenant.settings.updated"
		case strings.Contains(natsSubject, "subscription"):
			return "admin.tenant.subscription.updated"
		default:
			return "admin.tenant.updated"
		}
	}

	// Admin-specific events
	if strings.HasPrefix(natsSubject, "admin.") {
		return natsSubject // Keep admin events as-is
	}

	// Default: keep original subject for non-admin events
	return natsSubject
}

// isAdminEvent checks if a NATS subject represents an admin event
func (h *Hub) isAdminEvent(natsSubject string) bool {
	adminPrefixes := []string{
		"health_metric.",
		"service_health.",
		"system_health.",
		"health_check.",
		"health_dashboard.",
		"tenant.",
		"admin.",
	}

	for _, prefix := range adminPrefixes {
		if strings.HasPrefix(natsSubject, prefix) {
			return true
		}
	}
	return false
}

// getEventPriority determines the priority level for admin events
func (h *Hub) getEventPriority(natsSubject string, eventData map[string]interface{}) string {
	// Critical priority for system alerts and threshold breaches
	if strings.Contains(natsSubject, "threshold_breached") ||
		strings.Contains(natsSubject, "system_health.alert") {

		// Check alert level in event data
		if alertLevel, ok := eventData["alert_level"].(string); ok {
			if alertLevel == "critical" {
				return "critical"
			} else if alertLevel == "warning" {
				return "high"
			}
		}

		// Check new status for health metrics
		if newStatus, ok := eventData["new_status"].(string); ok {
			if newStatus == "critical" || newStatus == "unhealthy" {
				return "critical"
			} else if newStatus == "warning" || newStatus == "degraded" {
				return "high"
			}
		}

		return "high"
	}

	// High priority for tenant creation, service health changes
	if strings.Contains(natsSubject, "tenant.created") ||
		strings.Contains(natsSubject, "service_health.updated") ||
		strings.Contains(natsSubject, "tenant.suspended") ||
		strings.Contains(natsSubject, "tenant.deleted") {
		return "high"
	}

	// Medium priority for tenant onboarding, metric recoveries
	if strings.Contains(natsSubject, "tenant.onboarding") ||
		strings.Contains(natsSubject, "health_metric.recovered") ||
		strings.Contains(natsSubject, "tenant.activated") {
		return "medium"
	}

	// Low priority for dashboard access, metric recordings
	if strings.Contains(natsSubject, "health_dashboard.accessed") ||
		strings.Contains(natsSubject, "health_metric.recorded") ||
		strings.Contains(natsSubject, "health_check.completed") {
		return "low"
	}

	return "medium"
}