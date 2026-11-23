package hub

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
)

// WebSocketHubTestSuite tests the WebSocket hub functionality
type WebSocketHubTestSuite struct {
	suite.Suite
	hub      *Hub
	natsConn *nats.Conn
	logger   domain.Logger
	ctx      context.Context
	cancel   context.CancelFunc
}

// SetupSuite runs once before all tests
func (suite *WebSocketHubTestSuite) SetupSuite() {
	// Create logger
	var err error
	suite.logger, err = logger.NewDomainLogger("debug", "test")
	suite.Require().NoError(err)
	
	// Try to connect to NATS (use embedded server for testing)
	suite.natsConn = suite.setupTestNATS()
}

// SetupTest runs before each test
func (suite *WebSocketHubTestSuite) SetupTest() {
	var err error
	
	// Create context
	suite.ctx, suite.cancel = context.WithCancel(context.Background())
	
	// Create hub
	suite.hub, err = NewHub(suite.natsConn, suite.logger)
	suite.Require().NoError(err)
	
	// Start hub
	go suite.hub.Run(suite.ctx)
	
	// Give hub time to start
	time.Sleep(100 * time.Millisecond)
}

// TearDownTest runs after each test
func (suite *WebSocketHubTestSuite) TearDownTest() {
	if suite.cancel != nil {
		suite.cancel()
	}
	// Give hub time to shutdown
	time.Sleep(100 * time.Millisecond)
}

// TearDownSuite runs once after all tests
func (suite *WebSocketHubTestSuite) TearDownSuite() {
	if suite.natsConn != nil {
		suite.natsConn.Close()
	}
}

// setupTestNATS sets up an embedded NATS server for testing
func (suite *WebSocketHubTestSuite) setupTestNATS() *nats.Conn {
	// For unit tests, we'll mock NATS connection
	// In integration tests, we'd use a real NATS server
	conn, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		// If NATS is not available, skip tests
		suite.T().Skip("NATS server not available")
	}
	return conn
}

// TestClientRegistration tests client registration and unregistration
func (suite *WebSocketHubTestSuite) TestClientRegistration() {
	// Create mock client
	client := suite.createMockClient()
	
	// Register client
	suite.hub.Register(client)
	
	// Give hub time to process
	time.Sleep(50 * time.Millisecond)
	
	// Check client is registered
	suite.hub.mu.RLock()
	clients, exists := suite.hub.clients[client.tenantID]
	suite.hub.mu.RUnlock()
	
	assert.True(suite.T(), exists)
	assert.True(suite.T(), clients[client])
	
	// Check metrics
	metrics := suite.hub.GetMetrics()
	assert.Equal(suite.T(), int64(1), metrics.ConnectionsTotal)
	assert.Equal(suite.T(), int64(1), metrics.ActiveConnections)
	
	// Unregister client
	suite.hub.unregister <- client
	time.Sleep(50 * time.Millisecond)
	
	// Check client is unregistered
	suite.hub.mu.RLock()
	clients, exists = suite.hub.clients[client.tenantID]
	suite.hub.mu.RUnlock()
	
	assert.False(suite.T(), exists || (clients != nil && clients[client]))
	
	// Check metrics
	metrics = suite.hub.GetMetrics()
	assert.Equal(suite.T(), int64(1), metrics.ConnectionsTotal)
	assert.Equal(suite.T(), int64(0), metrics.ActiveConnections)
}

// TestBroadcastToTenant tests broadcasting messages to tenant clients
func (suite *WebSocketHubTestSuite) TestBroadcastToTenant() {
	tenantID := domain.NewID()
	
	// Create multiple clients for the same tenant
	client1 := suite.createMockClientWithTenant(tenantID)
	client2 := suite.createMockClientWithTenant(tenantID)
	client3 := suite.createMockClientWithTenant(domain.NewID()) // Different tenant
	
	// Subscribe clients to topic
	client1.topics["test.topic"] = true
	client2.topics["test.topic"] = true
	client3.topics["test.topic"] = true
	
	// Register clients
	suite.hub.Register(client1)
	suite.hub.Register(client2)
	suite.hub.Register(client3)
	time.Sleep(50 * time.Millisecond)
	
	// Drain welcome messages
	<-client1.send
	<-client2.send
	<-client3.send
	
	// Broadcast message to specific tenant
	msg := &Message{
		Type:      MessageTypeEvent,
		Topic:     "test.topic",
		Data:      map[string]string{"test": "data"},
		TenantID:  tenantID,
		Timestamp: time.Now().Unix(),
	}
	
	suite.hub.BroadcastToTenant(tenantID, msg)
	time.Sleep(50 * time.Millisecond)
	
	// Check that only tenant clients received the message
	select {
	case data := <-client1.send:
		var receivedMsg Message
		err := json.Unmarshal(data, &receivedMsg)
		assert.NoError(suite.T(), err)
		assert.Equal(suite.T(), "test.topic", receivedMsg.Topic)
	case <-time.After(100 * time.Millisecond):
		suite.T().Fatal("Client1 didn't receive message")
	}
	
	select {
	case data := <-client2.send:
		var receivedMsg Message
		err := json.Unmarshal(data, &receivedMsg)
		assert.NoError(suite.T(), err)
		assert.Equal(suite.T(), "test.topic", receivedMsg.Topic)
	case <-time.After(100 * time.Millisecond):
		suite.T().Fatal("Client2 didn't receive message")
	}
	
	// Client3 should not receive the message
	select {
	case <-client3.send:
		suite.T().Fatal("Client3 shouldn't have received message")
	case <-time.After(100 * time.Millisecond):
		// Expected - client3 shouldn't receive
	}
}

// TestBroadcastToUser tests broadcasting messages to specific user
func (suite *WebSocketHubTestSuite) TestBroadcastToUser() {
	tenantID := domain.NewID()
	userID := domain.NewID()
	
	// Create multiple clients
	client1 := suite.createMockClientWithIDs(tenantID, userID)
	client2 := suite.createMockClientWithIDs(tenantID, userID)        // Same user, different connection
	client3 := suite.createMockClientWithIDs(tenantID, domain.NewID()) // Different user
	
	// Register clients
	suite.hub.Register(client1)
	suite.hub.Register(client2)
	suite.hub.Register(client3)
	time.Sleep(50 * time.Millisecond)
	
	// Drain welcome messages
	<-client1.send
	<-client2.send
	<-client3.send
	
	// Broadcast message to specific user
	msg := &Message{
		Type:      MessageTypeNotification,
		Topic:     "user.notification",
		Data:      map[string]string{"message": "Hello User"},
		Timestamp: time.Now().Unix(),
	}
	
	suite.hub.BroadcastToUser(tenantID, userID, msg)
	time.Sleep(50 * time.Millisecond)
	
	// Check that only the specific user's clients received the message
	for i, client := range []*Client{client1, client2} {
		select {
		case data := <-client.send:
			var receivedMsg Message
			err := json.Unmarshal(data, &receivedMsg)
			assert.NoError(suite.T(), err)
			assert.Equal(suite.T(), MessageTypeNotification, receivedMsg.Type)
			assert.Equal(suite.T(), "user.notification", receivedMsg.Topic)
		case <-time.After(100 * time.Millisecond):
			suite.T().Fatalf("Client%d didn't receive message", i+1)
		}
	}
	
	// Client3 should not receive the message
	select {
	case <-client3.send:
		suite.T().Fatal("Client3 shouldn't have received message")
	case <-time.After(100 * time.Millisecond):
		// Expected
	}
}

// TestTopicSubscription tests topic-based message filtering
func (suite *WebSocketHubTestSuite) TestTopicSubscription() {
	tenantID := domain.NewID()
	
	// Create clients with different subscriptions
	client1 := suite.createMockClientWithTenant(tenantID)
	client2 := suite.createMockClientWithTenant(tenantID)
	
	// Set different topics
	client1.topics["property.created"] = true
	client1.topics["property.updated"] = true
	client2.topics["listing.created"] = true
	
	// Register clients
	suite.hub.Register(client1)
	suite.hub.Register(client2)
	time.Sleep(50 * time.Millisecond)
	
	// Drain welcome messages
	<-client1.send
	<-client2.send
	
	// Broadcast property message
	propertyMsg := &Message{
		Type:      MessageTypeEvent,
		Topic:     "property.created",
		Data:      map[string]string{"property": "new"},
		TenantID:  tenantID,
		Timestamp: time.Now().Unix(),
	}
	
	suite.hub.BroadcastToTenant(tenantID, propertyMsg)
	time.Sleep(50 * time.Millisecond)
	
	// Only client1 should receive property message
	select {
	case data := <-client1.send:
		var receivedMsg Message
		err := json.Unmarshal(data, &receivedMsg)
		assert.NoError(suite.T(), err)
		assert.Equal(suite.T(), "property.created", receivedMsg.Topic)
	case <-time.After(100 * time.Millisecond):
		suite.T().Fatal("Client1 didn't receive property message")
	}
	
	select {
	case <-client2.send:
		suite.T().Fatal("Client2 shouldn't have received property message")
	case <-time.After(100 * time.Millisecond):
		// Expected
	}
	
	// Broadcast listing message
	listingMsg := &Message{
		Type:      MessageTypeEvent,
		Topic:     "listing.created",
		Data:      map[string]string{"listing": "new"},
		TenantID:  tenantID,
		Timestamp: time.Now().Unix(),
	}
	
	suite.hub.BroadcastToTenant(tenantID, listingMsg)
	time.Sleep(50 * time.Millisecond)
	
	// Only client2 should receive listing message
	select {
	case data := <-client2.send:
		var receivedMsg Message
		err := json.Unmarshal(data, &receivedMsg)
		assert.NoError(suite.T(), err)
		assert.Equal(suite.T(), "listing.created", receivedMsg.Topic)
	case <-time.After(100 * time.Millisecond):
		suite.T().Fatal("Client2 didn't receive listing message")
	}
	
	select {
	case <-client1.send:
		suite.T().Fatal("Client1 shouldn't have received listing message")
	case <-time.After(100 * time.Millisecond):
		// Expected
	}
}

// TestMetrics tests metrics tracking
func (suite *WebSocketHubTestSuite) TestMetrics() {
	// Initial metrics
	metrics := suite.hub.GetMetrics()
	assert.Equal(suite.T(), int64(0), metrics.ConnectionsTotal)
	assert.Equal(suite.T(), int64(0), metrics.ActiveConnections)
	assert.Equal(suite.T(), int64(0), metrics.MessagesSent)
	
	// Register clients with the same tenant so broadcast reaches both
	sharedTenantID := domain.NewID()
	client1 := suite.createMockClientWithTenant(sharedTenantID)
	client2 := suite.createMockClientWithTenant(sharedTenantID)
	
	suite.hub.Register(client1)
	suite.hub.Register(client2)
	time.Sleep(50 * time.Millisecond)
	
	// Check connection metrics after registration
	metrics = suite.hub.GetMetrics()
	assert.Equal(suite.T(), int64(2), metrics.ConnectionsTotal)
	assert.Equal(suite.T(), int64(2), metrics.ActiveConnections)
	
	// Drain welcome messages from registration
	<-client1.send
	<-client2.send
	
	// Check welcome message metrics (2 welcome messages should be sent)
	metrics = suite.hub.GetMetrics()
	assert.Equal(suite.T(), int64(2), metrics.MessagesSent)
	
	// Send messages
	client1.topics["test"] = true
	client2.topics["test"] = true
	
	msg := &Message{
		Type:      MessageTypeEvent,
		Topic:     "test",
		Data:      "test data",
		TenantID:  client1.tenantID,
		Timestamp: time.Now().Unix(),
	}
	
	suite.hub.broadcast <- msg
	time.Sleep(50 * time.Millisecond)
	
	// Drain broadcast messages
	<-client1.send
	<-client2.send
	
	// Check message metrics (should include 2 welcome messages + 2 broadcast messages)
	metrics = suite.hub.GetMetrics()
	assert.Equal(suite.T(), int64(4), metrics.MessagesSent)
	
	// Unregister one client
	suite.hub.unregister <- client1
	time.Sleep(50 * time.Millisecond)
	
	// Check updated metrics
	metrics = suite.hub.GetMetrics()
	assert.Equal(suite.T(), int64(2), metrics.ConnectionsTotal)
	assert.Equal(suite.T(), int64(1), metrics.ActiveConnections)
}

// Helper methods

func (suite *WebSocketHubTestSuite) createMockClient() *Client {
	return &Client{
		hub:      suite.hub,
		conn:     nil, // Mock connection
		send:     make(chan []byte, 256),
		tenantID: domain.NewID(),
		userID:   domain.NewID(),
		clientID: "test-client-" + time.Now().Format("20060102150405"),
		roles:    []string{"user"},
		topics:   make(map[string]bool),
	}
}

func (suite *WebSocketHubTestSuite) createMockClientWithTenant(tenantID domain.ID) *Client {
	client := suite.createMockClient()
	client.tenantID = tenantID
	return client
}

func (suite *WebSocketHubTestSuite) createMockClientWithIDs(tenantID, userID domain.ID) *Client {
	client := suite.createMockClient()
	client.tenantID = tenantID
	client.userID = userID
	return client
}

// TestWebSocketHubSuite runs the test suite
func TestWebSocketHubSuite(t *testing.T) {
	suite.Run(t, new(WebSocketHubTestSuite))
}

// Additional standalone tests

// TestRateLimiter tests the rate limiter functionality
func TestRateLimiter(t *testing.T) {
	limiter := NewRateLimiter(5, time.Second)
	clientID := "test-client"
	
	// Should allow first 5 requests
	for i := 0; i < 5; i++ {
		assert.True(t, limiter.Allow(clientID), "Request %d should be allowed", i+1)
	}
	
	// 6th request should be denied
	assert.False(t, limiter.Allow(clientID), "6th request should be denied")
	
	// Wait for window to pass
	time.Sleep(time.Second + 100*time.Millisecond)
	
	// Should allow requests again
	assert.True(t, limiter.Allow(clientID), "Request should be allowed after window")
}

// TestClientTopicMatching tests topic pattern matching
func TestClientTopicMatching(t *testing.T) {
	client := &Client{
		topics: map[string]bool{
			"property.created": true,
			"property.updated": true,
			"listing.*":        true,
		},
	}
	
	// Test exact matches
	assert.True(t, client.isSubscribedToTopic("property.created"))
	assert.True(t, client.isSubscribedToTopic("property.updated"))

	// Test wildcard matches - "listing.*" should match "listing.created"
	assert.True(t, client.isSubscribedToTopic("listing.created"))

	// Test wildcard non-matches - multi-level topics don't match .* pattern
	assert.False(t, client.isSubscribedToTopic("listing.property.created"))

	// Test non-matches
	assert.False(t, client.isSubscribedToTopic("user.created"))
	assert.False(t, client.isSubscribedToTopic("property.deleted"))
}