package hub

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	
	"maagi/internal/shared/domain"
)

// TestClientMessageProcessing tests client message processing
func TestClientMessageProcessing(t *testing.T) {
	// Create mock hub
	hub := &Hub{
		broadcast: make(chan *Message, 256),
		clients:   make(map[domain.ID]map[*Client]bool),
	}
	
	// Create test client
	client := &Client{
		hub:         hub,
		send:        make(chan []byte, 256),
		tenantID:    domain.NewID(),
		userID:      domain.NewID(),
		clientID:    "test-client",
		roles:       []string{"user"},
		topics:      make(map[string]bool),
		rateLimiter: NewRateLimiter(100, time.Minute),
	}
	
	t.Run("Subscribe Message", func(t *testing.T) {
		msg := Message{
			Type:  MessageTypeSubscribe,
			Topic: "property.updates",
		}
		
		data, _ := json.Marshal(msg)
		err := client.processMessage(data)
		
		assert.NoError(t, err)
		assert.True(t, client.topics["property.updates"])
		
		// Check acknowledgment was sent
		select {
		case ackData := <-client.send:
			var ack Message
			err := json.Unmarshal(ackData, &ack)
			assert.NoError(t, err)
			assert.Equal(t, MessageTypeAck, ack.Type)
			assert.Equal(t, "property.updates", ack.Topic)
		case <-time.After(100 * time.Millisecond):
			t.Fatal("No acknowledgment received")
		}
	})
	
	t.Run("Unsubscribe Message", func(t *testing.T) {
		// First subscribe
		client.topics["test.topic"] = true
		
		msg := Message{
			Type:  MessageTypeUnsubscribe,
			Topic: "test.topic",
		}
		
		data, _ := json.Marshal(msg)
		err := client.processMessage(data)
		
		assert.NoError(t, err)
		assert.False(t, client.topics["test.topic"])
		
		// Check acknowledgment
		select {
		case ackData := <-client.send:
			var ack Message
			err := json.Unmarshal(ackData, &ack)
			assert.NoError(t, err)
			assert.Equal(t, MessageTypeAck, ack.Type)
		case <-time.After(100 * time.Millisecond):
			t.Fatal("No acknowledgment received")
		}
	})
	
	t.Run("Ping Message", func(t *testing.T) {
		msg := Message{
			Type: MessageTypePing,
		}
		
		data, _ := json.Marshal(msg)
		err := client.processMessage(data)
		
		assert.NoError(t, err)
		
		// Check pong response
		select {
		case pongData := <-client.send:
			var pong Message
			err := json.Unmarshal(pongData, &pong)
			assert.NoError(t, err)
			assert.Equal(t, MessageTypePong, pong.Type)
		case <-time.After(100 * time.Millisecond):
			t.Fatal("No pong received")
		}
	})
	
	t.Run("Invalid Message", func(t *testing.T) {
		err := client.processMessage([]byte("invalid json"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid message format")
	})
	
	t.Run("Unknown Message Type", func(t *testing.T) {
		msg := Message{
			Type: "unknown",
		}
		
		data, _ := json.Marshal(msg)
		err := client.processMessage(data)
		
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unknown message type")
	})
}

// TestClientAuthorization tests client authorization
func TestClientAuthorization(t *testing.T) {
	t.Run("Topic Authorization", func(t *testing.T) {
		// Admin client
		adminClient := &Client{
			roles: []string{"admin"},
		}
		assert.True(t, adminClient.isAuthorizedForTopic("any.topic"))
		
		// Regular user client can access tenant-specific topics but not system topics
		userClient := &Client{
			roles: []string{"user"},
		}
		assert.False(t, userClient.isAuthorizedForTopic("system.status")) // System topics require elevated roles
		assert.True(t, userClient.isAuthorizedForTopic("property.updates")) // Tenant-specific topics are allowed
	})
	
	t.Run("Publish Authorization", func(t *testing.T) {
		// Admin can publish anywhere
		adminClient := &Client{
			roles: []string{"admin"},
		}
		assert.True(t, adminClient.isAuthorizedToPublish("any.topic"))
		
		// Agent can publish to most topics
		agentClient := &Client{
			roles: []string{"agent"},
		}
		assert.True(t, agentClient.isAuthorizedToPublish("property.update"))
		
		// Regular user limited publishing
		userClient := &Client{
			roles: []string{"user"},
		}
		assert.True(t, userClient.isAuthorizedToPublish("chat.message"))
		assert.True(t, userClient.isAuthorizedToPublish("support.request"))
		assert.False(t, userClient.isAuthorizedToPublish("property.update"))
	})
}

// TestClientRateLimiting tests rate limiting functionality at the RateLimiter level
func TestClientRateLimiting(t *testing.T) {
	// Test the rate limiter directly since processMessage doesn't check rate limits
	// (rate limiting happens in readPump)
	rateLimiter := NewRateLimiter(3, time.Second)
	clientID := "test-client"

	// Should allow first 3 requests
	for i := 0; i < 3; i++ {
		allowed := rateLimiter.Allow(clientID)
		assert.True(t, allowed, "Request %d should be allowed", i+1)
	}

	// 4th request should be denied
	allowed := rateLimiter.Allow(clientID)
	assert.False(t, allowed, "4th request should be rate limited")

	// Wait for rate limit window to reset
	time.Sleep(1100 * time.Millisecond)

	// Should allow requests again after window reset
	allowed = rateLimiter.Allow(clientID)
	assert.True(t, allowed, "Request should be allowed after rate limit reset")
}

// TestWebSocketConnection tests actual WebSocket connection
func TestWebSocketConnection(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		}
		
		conn, err := upgrader.Upgrade(w, r, nil)
		require.NoError(t, err)
		defer conn.Close()
		
		// Echo server for testing
		for {
			messageType, data, err := conn.ReadMessage()
			if err != nil {
				break
			}
			
			// Echo the message back
			err = conn.WriteMessage(messageType, data)
			if err != nil {
				break
			}
		}
	}))
	defer server.Close()
	
	// Connect to test server
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	require.NoError(t, err)
	defer conn.Close()
	
	// Test sending and receiving messages
	testMsg := Message{
		Type:  MessageTypePing,
		Topic: "test",
		Data:  "test data",
	}
	
	// Send message
	data, _ := json.Marshal(testMsg)
	err = conn.WriteMessage(websocket.TextMessage, data)
	assert.NoError(t, err)
	
	// Receive echo
	_, receivedData, err := conn.ReadMessage()
	assert.NoError(t, err)
	
	var receivedMsg Message
	err = json.Unmarshal(receivedData, &receivedMsg)
	assert.NoError(t, err)
	assert.Equal(t, testMsg.Type, receivedMsg.Type)
	assert.Equal(t, testMsg.Topic, receivedMsg.Topic)
}