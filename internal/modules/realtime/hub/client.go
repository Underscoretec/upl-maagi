package hub

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"maagi/internal/shared/domain"
)

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second
	
	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second
	
	// Send pings to peer with this period (must be less than pongWait)
	pingPeriod = (pongWait * 9) / 10
	
	// Maximum message size allowed from peer
	maxMessageSize = 512 * 1024 // 512KB
	
	// Maximum number of messages in send channel
	sendChannelSize = 256
)

// ClientConfig holds client configuration
type ClientConfig struct {
	TenantID domain.ID
	UserID   domain.ID
	Roles    []string
}

// NewClient creates a new WebSocket client
func NewClient(hub *Hub, conn *websocket.Conn, config ClientConfig) *Client {
	return &Client{
		hub:         hub,
		conn:        conn,
		send:        make(chan []byte, sendChannelSize),
		tenantID:    config.TenantID,
		userID:      config.UserID,
		clientID:    uuid.New().String(),
		roles:       config.Roles,
		topics:      make(map[string]bool),
		rateLimiter: NewRateLimiter(100, time.Minute), // 100 messages per minute
		connectedAt: time.Now(),
		lastPing:    time.Now(),
	}
}

// ClientID returns the client's unique ID
func (c *Client) ClientID() string {
	return c.clientID
}

// Run starts the client's read and write pumps
func (c *Client) Run() {
	go c.writePump()
	go c.readPump()
}

// readPump pumps messages from the WebSocket connection to the hub
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		c.lastPing = time.Now()
		return nil
	})
	
	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.hub.logger.Error("WebSocket read error",
					domain.Field{Key: "error", Value: err.Error()},
					domain.Field{Key: "client_id", Value: c.clientID})
			}
			break
		}
		
		// Check rate limit
		if !c.rateLimiter.Allow(c.clientID) {
			c.sendError("Rate limit exceeded")
			continue
		}
		
		// Process the message
		if err := c.processMessage(message); err != nil {
			c.sendError(fmt.Sprintf("Failed to process message: %v", err))
		}
		
		c.hub.metrics.mu.Lock()
		c.hub.metrics.MessagesReceived++
		c.hub.metrics.mu.Unlock()
	}
}

// writePump pumps messages from the hub to the WebSocket connection
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	
	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// The hub closed the channel
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			
			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)
			
			// Add queued messages to the current WebSocket message
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}
			
			if err := w.Close(); err != nil {
				return
			}
			
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// processMessage processes incoming messages from the client
func (c *Client) processMessage(data []byte) error {
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return fmt.Errorf("invalid message format: %w", err)
	}
	
	// Add client metadata to message
	msg.TenantID = c.tenantID
	msg.UserID = c.userID
	msg.Timestamp = time.Now().Unix()
	
	switch msg.Type {
	case MessageTypeSubscribe:
		return c.handleSubscribe(msg)
		
	case MessageTypeUnsubscribe:
		return c.handleUnsubscribe(msg)
		
	case MessageTypePublish:
		return c.handlePublish(msg)
		
	case MessageTypePing:
		return c.handlePing()
		
	default:
		return fmt.Errorf("unknown message type: %s", msg.Type)
	}
}

// handleSubscribe handles topic subscription requests
func (c *Client) handleSubscribe(msg Message) error {
	topic := msg.Topic
	if topic == "" {
		return fmt.Errorf("topic is required for subscription")
	}
	
	// Check authorization for topic
	if !c.isAuthorizedForTopic(topic) {
		return fmt.Errorf("unauthorized for topic: %s", topic)
	}
	
	// Add topic to client's subscriptions
	c.topics[topic] = true
	
	// Send acknowledgment
	ack := &Message{
		Type:      MessageTypeAck,
		Topic:     topic,
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"action": "subscribed",
			"topic":  topic,
		},
	}
	
	return c.sendMessage(ack)
}

// handleUnsubscribe handles topic unsubscription requests
func (c *Client) handleUnsubscribe(msg Message) error {
	topic := msg.Topic
	if topic == "" {
		return fmt.Errorf("topic is required for unsubscription")
	}
	
	// Remove topic from client's subscriptions
	delete(c.topics, topic)
	
	// Send acknowledgment
	ack := &Message{
		Type:      MessageTypeAck,
		Topic:     topic,
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"action": "unsubscribed",
			"topic":  topic,
		},
	}
	
	return c.sendMessage(ack)
}

// handlePublish handles message publishing from client
func (c *Client) handlePublish(msg Message) error {
	// Check authorization for publishing
	if !c.isAuthorizedToPublish(msg.Topic) {
		return fmt.Errorf("unauthorized to publish to topic: %s", msg.Topic)
	}
	
	// Validate message data
	if msg.Data == nil {
		return fmt.Errorf("message data is required")
	}
	
	// Publish to NATS for distribution
	eventData, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}
	
	subject := fmt.Sprintf("client.%s", msg.Topic)
	if err := c.hub.natsConn.Publish(subject, eventData); err != nil {
		return fmt.Errorf("failed to publish to NATS: %w", err)
	}
	
	// Also broadcast to other WebSocket clients
	c.hub.broadcast <- &msg
	
	// Send acknowledgment
	ack := &Message{
		Type:      MessageTypeAck,
		Topic:     msg.Topic,
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"action": "published",
			"topic":  msg.Topic,
		},
	}
	
	return c.sendMessage(ack)
}

// handlePing handles ping messages
func (c *Client) handlePing() error {
	pong := &Message{
		Type:      MessageTypePong,
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"server_time": time.Now().UTC(),
		},
	}
	
	return c.sendMessage(pong)
}

// isAuthorizedForTopic checks if client is authorized to subscribe to a topic
func (c *Client) isAuthorizedForTopic(topic string) bool {
	// Admin dashboard topics require admin privileges
	if strings.HasPrefix(topic, "admin.") {
		return c.isAdminUser()
	}

	// Health metrics topics - require admin or health monitoring roles
	if strings.HasPrefix(topic, "health.") ||
	   strings.Contains(topic, "health") {
		return c.hasRole("admin") ||
		       c.hasRole("health_monitor") ||
		       c.hasRole("system_admin") ||
		       c.hasRole("ops_manager")
	}

	// Tenant management topics - require admin or tenant management roles
	if strings.HasPrefix(topic, "tenant.") {
		return c.hasRole("admin") ||
		       c.hasRole("tenant_admin") ||
		       c.hasRole("system_admin")
	}

	// System-wide topics
	systemTopics := []string{"system.status", "system.maintenance"}
	for _, st := range systemTopics {
		if topic == st {
			return c.hasRole("admin") ||
			       c.hasRole("system_admin") ||
			       c.hasRole("ops_manager")
		}
	}

	// Check role-based access for general topics
	if c.hasRole("admin") || c.hasRole("system_admin") {
		return true // System admins can subscribe to anything
	}

	// Tenant-specific topics - users can subscribe to their own tenant's topics
	// that don't require elevated permissions
	if !strings.HasPrefix(topic, "admin.") &&
	   !strings.HasPrefix(topic, "system.") {
		return true
	}

	return false
}

// isAuthorizedToPublish checks if client is authorized to publish to a topic
func (c *Client) isAuthorizedToPublish(topic string) bool {
	// Admin topics - only system admins can publish
	if strings.HasPrefix(topic, "admin.") {
		return c.hasRole("admin") || c.hasRole("system_admin")
	}

	// Health metrics topics - only health services and admins can publish
	if strings.HasPrefix(topic, "health.") ||
	   strings.Contains(topic, "health") {
		return c.hasRole("admin") ||
		       c.hasRole("system_admin") ||
		       c.hasRole("health_service") ||
		       c.hasRole("monitoring_service")
	}

	// Tenant topics - only tenant admins and system admins can publish
	if strings.HasPrefix(topic, "tenant.") {
		return c.hasRole("admin") ||
		       c.hasRole("system_admin") ||
		       c.hasRole("tenant_admin")
	}

	// System topics - only system services and admins can publish
	if strings.HasPrefix(topic, "system.") {
		return c.hasRole("admin") ||
		       c.hasRole("system_admin") ||
		       c.hasRole("system_service")
	}

	// General admin and service permissions
	if c.hasRole("admin") || c.hasRole("system_admin") || c.hasRole("agent") {
		return true
	}

	// Regular users can only publish to specific topics
	userTopics := []string{"chat.message", "support.request"}
	for _, ut := range userTopics {
		if topic == ut {
			return true
		}
	}

	return false
}

// hasRole checks if client has a specific role
func (c *Client) hasRole(role string) bool {
	for _, r := range c.roles {
		if r == role {
			return true
		}
	}
	return false
}

// isAdminUser checks if client has administrative privileges
func (c *Client) isAdminUser() bool {
	adminRoles := []string{
		"admin",
		"system_admin",
		"super_admin",
		"platform_admin",
	}

	for _, adminRole := range adminRoles {
		if c.hasRole(adminRole) {
			return true
		}
	}
	return false
}

// sendMessage sends a message to the client
func (c *Client) sendMessage(msg *Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	
	select {
	case c.send <- data:
		return nil
	default:
		// Channel is full
		return fmt.Errorf("send channel full")
	}
}

// sendError sends an error message to the client
func (c *Client) sendError(errMsg string) {
	errorMessage := &Message{
		Type:      MessageTypeError,
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"error": errMsg,
		},
	}
	
	c.sendMessage(errorMessage)
}