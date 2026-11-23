package realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/realtime/service"
	"maagi/internal/shared/test"
)

// AdminIntegrationTest demonstrates full end-to-end admin dashboard real-time functionality
func TestAdminDashboard_RealTimeIntegration(t *testing.T) {
	// Setup test environment
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Connect to NATS (requires NATS server running)
	natsConn, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		t.Skip("NATS server not available for integration testing")
		return
	}
	defer natsConn.Close()

	// Create logger
	testLogger := test.NewMockLogger()

	// Create realtime service with admin features enabled
	rtService, err := service.NewRealtimeService(service.Config{
		NATSConn:       natsConn,
		Logger:         testLogger,
		TokenValidator: newMockTokenValidator(),
		EnableSSE:      false,
		EnableAdmin:    true, // Enable admin dashboard features
	})
	require.NoError(t, err)

	// Start the realtime service
	err = rtService.Start(ctx)
	require.NoError(t, err)
	defer rtService.Stop()

	// Setup HTTP server with WebSocket endpoint
	gin.SetMode(gin.TestMode)
	router := gin.New()
	rtGroup := router.Group("/api/v1/realtime")

	// Register realtime routes with mock auth middleware
	rtService.RegisterRoutes(rtGroup, nil) // nil auth for testing

	server := httptest.NewServer(router)
	defer server.Close()

	// Test scenarios
	t.Run("AdminClient_HealthMetricsStreaming", func(t *testing.T) {
		testAdminHealthMetricsStreaming(t, server, natsConn)
	})

	t.Run("AdminClient_TenantEventsStreaming", func(t *testing.T) {
		testAdminTenantEventsStreaming(t, server, natsConn)
	})

	t.Run("AdminClient_SystemAlertsStreaming", func(t *testing.T) {
		testAdminSystemAlertsStreaming(t, server, natsConn)
	})

	t.Run("AdminClient_RoleBasedAccess", func(t *testing.T) {
		testAdminRoleBasedAccess(t, server, natsConn)
	})

	t.Run("AdminClient_PerformanceMetrics", func(t *testing.T) {
		testAdminPerformanceMetrics(t, server, natsConn)
	})
}

func testAdminHealthMetricsStreaming(t *testing.T, server *httptest.Server, natsConn *nats.Conn) {
	// Connect as admin client
	client := connectAdminWebSocketClient(t, server, []string{"admin", "system_admin"})
	defer client.Close()

	// Subscribe to health metrics topics
	subscribeMessage := map[string]interface{}{
		"type":  "subscribe",
		"topic": "admin.health.metrics.*",
	}
	err := client.WriteJSON(subscribeMessage)
	require.NoError(t, err)

	// Wait for subscription confirmation
	var ackMessage map[string]interface{}
	err = client.ReadJSON(&ackMessage)
	require.NoError(t, err)
	assert.Equal(t, "ack", ackMessage["type"])

	// Publish health metric events
	healthEvents := []map[string]interface{}{
		{
			"service_name":     "api-gateway",
			"metric_name":      "response_time_95p",
			"value":           850.0,
			"threshold_value": 500.0,
			"previous_status": "healthy",
			"new_status":      "warning",
			"event_type":      "health_metric.threshold_breached",
			"occurred_at":     time.Now().Unix(),
		},
		{
			"service_name":    "database",
			"metric_name":     "cpu_usage",
			"value":          45.2,
			"status":         "healthy",
			"event_type":     "health_metric.recorded",
			"occurred_at":    time.Now().Unix(),
		},
		{
			"service_name":    "cache",
			"metric_name":     "memory_usage",
			"value":          68.5,
			"previous_status": "warning",
			"event_type":      "health_metric.recovered",
			"occurred_at":     time.Now().Unix(),
		},
	}

	receivedEvents := make([]map[string]interface{}, 0)
	eventChannel := make(chan map[string]interface{}, len(healthEvents))

	// Start reading messages in background
	go func() {
		for i := 0; i < len(healthEvents); i++ {
			var message map[string]interface{}
			if err := client.ReadJSON(&message); err != nil {
				t.Logf("Error reading health metric message %d: %v", i+1, err)
				return
			}
			eventChannel <- message
		}
	}()

	// Small delay to ensure reader is ready
	time.Sleep(100 * time.Millisecond)

	// Publish each health event
	for _, event := range healthEvents {
		eventData, err := json.Marshal(event)
		require.NoError(t, err)

		natsSubject := fmt.Sprintf("health_metric.%s", event["event_type"].(string)[len("health_metric."):])
		err = natsConn.Publish(natsSubject, eventData)
		require.NoError(t, err)

		// Small delay between publishes to allow processing
		time.Sleep(50 * time.Millisecond)
	}

	// Collect received events with timeout
	timeout := time.After(5 * time.Second)
	for i := 0; i < len(healthEvents); i++ {
		select {
		case event := <-eventChannel:
			receivedEvents = append(receivedEvents, event)
		case <-timeout:
			t.Fatalf("Timeout waiting for event %d", i+1)
		}
	}

	// Verify received events
	assert.Equal(t, len(healthEvents), len(receivedEvents))

	for i, receivedEvent := range receivedEvents {
		assert.Equal(t, "event", receivedEvent["type"])
		assert.True(t, strings.HasPrefix(receivedEvent["topic"].(string), "admin.health.metrics."))

		// Verify event data structure
		data := receivedEvent["data"].(map[string]interface{})
		assert.Contains(t, data, "original_event")
		assert.Contains(t, data, "dashboard_display")

		// Verify metadata
		metadata := receivedEvent["metadata"].(map[string]interface{})
		assert.Equal(t, true, metadata["is_admin_event"])
		assert.Equal(t, "health_metrics", metadata["source"])

		t.Logf("Received health metric event %d: %s", i+1, receivedEvent["topic"])
	}
}

func testAdminTenantEventsStreaming(t *testing.T, server *httptest.Server, natsConn *nats.Conn) {
	// Connect as admin client
	client := connectAdminWebSocketClient(t, server, []string{"admin"})
	defer client.Close()

	// Subscribe to tenant management topics (use .> for recursive matching)
	subscribeMessage := map[string]interface{}{
		"type":  "subscribe",
		"topic": "admin.tenant.>",
	}
	err := client.WriteJSON(subscribeMessage)
	require.NoError(t, err)

	// Wait for subscription confirmation
	var ackMessage map[string]interface{}
	err = client.ReadJSON(&ackMessage)
	require.NoError(t, err)

	// Publish tenant events
	tenantEvents := []map[string]interface{}{
		{
			"tenant_name":   "Express Tenant Demo",
			"tenant_domain": "express-demo",
			"admin_email":   "admin@express-demo.com",
			"event_type":    "tenant.created",
			"occurred_at":   time.Now().Unix(),
		},
		{
			"step":          "company_info",
			"current_stage": "setup",
			"event_type":    "tenant.onboarding.step_completed",
			"occurred_at":   time.Now().Unix(),
		},
		{
			"step":          "billing_setup",
			"current_stage": "payment",
			"event_type":    "tenant.onboarding.step_completed",
			"occurred_at":   time.Now().Unix(),
		},
		{
			"completion_time": time.Now().Format(time.RFC3339),
			"event_type":      "tenant.onboarding.completed",
			"occurred_at":     time.Now().Unix(),
		},
	}

	receivedEvents := make([]map[string]interface{}, 0)
	eventChannel := make(chan map[string]interface{}, len(tenantEvents))

	// Start reading messages
	go func() {
		for i := 0; i < len(tenantEvents); i++ {
			var message map[string]interface{}
			if err := client.ReadJSON(&message); err != nil {
				return
			}
			eventChannel <- message
		}
	}()

	// Small delay to ensure reader is ready
	time.Sleep(100 * time.Millisecond)

	// Publish tenant events
	for _, event := range tenantEvents {
		eventData, err := json.Marshal(event)
		require.NoError(t, err)

		err = natsConn.Publish(event["event_type"].(string), eventData)
		require.NoError(t, err)

		// Small delay between publishes to allow processing
		time.Sleep(50 * time.Millisecond)
	}

	// Collect events
	timeout := time.After(5 * time.Second)
	for i := 0; i < len(tenantEvents); i++ {
		select {
		case event := <-eventChannel:
			receivedEvents = append(receivedEvents, event)
		case <-timeout:
			t.Fatalf("Timeout waiting for tenant event %d", i+1)
		}
	}

	// Verify tenant events
	assert.Equal(t, len(tenantEvents), len(receivedEvents))

	expectedTopics := []string{
		"admin.tenant.created",
		"admin.tenant.onboarding.step_completed",
		"admin.tenant.onboarding.step_completed",
		"admin.tenant.onboarding.completed",
	}

	for i, receivedEvent := range receivedEvents {
		assert.Equal(t, "event", receivedEvent["type"])
		assert.Equal(t, expectedTopics[i], receivedEvent["topic"])

		metadata := receivedEvent["metadata"].(map[string]interface{})
		assert.Equal(t, true, metadata["is_admin_event"])
		assert.Equal(t, "tenant_management", metadata["source"])

		t.Logf("Received tenant event %d: %s", i+1, receivedEvent["topic"])
	}
}

func testAdminSystemAlertsStreaming(t *testing.T, server *httptest.Server, natsConn *nats.Conn) {
	// Connect as admin client
	client := connectAdminWebSocketClient(t, server, []string{"admin", "system_admin"})
	defer client.Close()

	// Subscribe to system alerts (use .> for recursive matching)
	subscribeMessage := map[string]interface{}{
		"type":  "subscribe",
		"topic": "admin.system.>",
	}
	err := client.WriteJSON(subscribeMessage)
	require.NoError(t, err)

	// Wait for subscription confirmation
	var ackMessage map[string]interface{}
	err = client.ReadJSON(&ackMessage)
	require.NoError(t, err)

	// Publish system alert
	systemAlert := map[string]interface{}{
		"alert_level":       "critical",
		"affected_services": []string{"api-gateway", "user-service", "database"},
		"alert_message":     "Multiple services experiencing high error rates and response times",
		"metrics_count":     8,
		"event_type":        "system_health.alert",
		"occurred_at":       time.Now().Unix(),
	}

	// Start reading message
	eventChannel := make(chan map[string]interface{}, 1)
	go func() {
		var message map[string]interface{}
		if err := client.ReadJSON(&message); err == nil {
			eventChannel <- message
		}
	}()

	// Publish system alert
	eventData, err := json.Marshal(systemAlert)
	require.NoError(t, err)
	err = natsConn.Publish("system_health.alert", eventData)
	require.NoError(t, err)

	// Wait for alert
	timeout := time.After(3 * time.Second)
	select {
	case receivedEvent := <-eventChannel:
		assert.Equal(t, "event", receivedEvent["type"])
		assert.Equal(t, "admin.system.health.alert", receivedEvent["topic"])

		// Verify alert data
		data := receivedEvent["data"].(map[string]interface{})
		dashboardDisplay := data["dashboard_display"].(map[string]interface{})
		assert.Equal(t, "critical", dashboardDisplay["alert_level"])
		assert.Equal(t, true, dashboardDisplay["requires_action"])

		// Verify high priority metadata
		metadata := receivedEvent["metadata"].(map[string]interface{})
		assert.Equal(t, "critical", metadata["priority"])
		assert.Equal(t, true, metadata["urgent"])

		t.Logf("Received critical system alert: %s", receivedEvent["topic"])

	case <-timeout:
		t.Fatal("Timeout waiting for system alert")
	}
}

func testAdminRoleBasedAccess(t *testing.T, server *httptest.Server, natsConn *nats.Conn) {
	// Test non-admin user cannot subscribe to admin topics
	t.Run("NonAdminUser_CannotSubscribeToAdminTopics", func(t *testing.T) {
		// Connect as regular user (no admin roles)
		client := connectWebSocketClient(t, server, []string{"user", "agent"})
		defer client.Close()

		// Try to subscribe to admin topic
		subscribeMessage := map[string]interface{}{
			"type":  "subscribe",
			"topic": "admin.health.metrics.*",
		}
		err := client.WriteJSON(subscribeMessage)
		require.NoError(t, err)

		// Should receive error response
		var response map[string]interface{}
		err = client.ReadJSON(&response)
		require.NoError(t, err)

		// Verify error response
		assert.Equal(t, "error", response["type"])
		errorData := response["data"].(map[string]interface{})
		assert.Contains(t, errorData["error"].(string), "unauthorized")

		t.Logf("Non-admin user correctly denied access to admin topics")
	})

	// Test admin user can subscribe to all topics
	t.Run("AdminUser_CanSubscribeToAllTopics", func(t *testing.T) {
		// Connect as admin user
		client := connectAdminWebSocketClient(t, server, []string{"admin"})
		defer client.Close()

		adminTopics := []string{
			"admin.health.*",
			"admin.tenant.*",
			"admin.system.*",
			"admin.performance.*",
		}

		for _, topic := range adminTopics {
			subscribeMessage := map[string]interface{}{
				"type":  "subscribe",
				"topic": topic,
			}
			err := client.WriteJSON(subscribeMessage)
			require.NoError(t, err)

			// Should receive acknowledgment
			var ackMessage map[string]interface{}
			err = client.ReadJSON(&ackMessage)
			require.NoError(t, err)
			assert.Equal(t, "ack", ackMessage["type"])

			t.Logf("Admin user successfully subscribed to: %s", topic)
		}
	})
}

func testAdminPerformanceMetrics(t *testing.T, server *httptest.Server, natsConn *nats.Conn) {
	// This test verifies that multiple events can be received successfully
	// Note: High-volume tests (100+ events) can overwhelm the WebSocket send buffer
	// The client send buffer is 256 messages. If events arrive faster than they can
	// be written to the WebSocket, the connection will close.

	// Test with a reasonable number of events that won't overflow buffers
	const numEvents = 10

	// Connect as admin client
	client := connectAdminWebSocketClient(t, server, []string{"admin"})
	defer client.Close()

	// Subscribe to health metrics
	subscribeMessage := map[string]interface{}{
		"type":  "subscribe",
		"topic": "admin.health.metrics.>",
	}
	err := client.WriteJSON(subscribeMessage)
	require.NoError(t, err)

	// Wait for subscription confirmation
	var ackMessage map[string]interface{}
	err = client.ReadJSON(&ackMessage)
	require.NoError(t, err)

	// Small delay to ensure subscription is ready
	time.Sleep(100 * time.Millisecond)

	// Start measuring performance
	startTime := time.Now()

	// Read events in background
	eventChannel := make(chan map[string]interface{}, numEvents)
	go func() {
		for i := 0; i < numEvents; i++ {
			var message map[string]interface{}
			if err := client.ReadJSON(&message); err != nil {
				t.Logf("Error reading event %d: %v", i+1, err)
				return
			}
			if message["type"] == "event" {
				eventChannel <- message
			}
		}
	}()

	// Publish events with controlled timing
	for i := 0; i < numEvents; i++ {
		event := map[string]interface{}{
			"service_name": fmt.Sprintf("service-%d", i%3),
			"metric_name":  "response_time",
			"value":       float64(100 + i*10),
			"status":      "healthy",
			"event_type":  "health_metric.recorded",
			"occurred_at": time.Now().Unix(),
		}

		eventData, _ := json.Marshal(event)
		natsConn.Publish("health_metric.recorded", eventData)

		// Add delay to prevent buffer overflow
		time.Sleep(10 * time.Millisecond)
	}

	// Wait for all events
	receivedCount := 0
	timeout := time.After(5 * time.Second)

	for receivedCount < numEvents {
		select {
		case <-eventChannel:
			receivedCount++
		case <-timeout:
			t.Fatalf("Timeout: only received %d out of %d events", receivedCount, numEvents)
		}
	}

	duration := time.Since(startTime)
	eventsPerSecond := float64(numEvents) / duration.Seconds()

	t.Logf("Performance test completed:")
	t.Logf("  Events: %d", numEvents)
	t.Logf("  Duration: %v", duration)
	t.Logf("  Events/sec: %.2f", eventsPerSecond)

	// Basic sanity checks (not strict performance requirements)
	assert.Equal(t, numEvents, receivedCount, "Should receive all events")
	assert.True(t, duration < 5*time.Second, "Should complete within 5 seconds")
}

// Helper function to connect an admin WebSocket client
func connectAdminWebSocketClient(t *testing.T, server *httptest.Server, roles []string) *websocket.Conn {
	return connectWebSocketClient(t, server, roles)
}

// Helper function to connect a WebSocket client with specified roles
func connectWebSocketClient(t *testing.T, server *httptest.Server, roles []string) *websocket.Conn {
	// Convert http://... to ws://...
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/api/v1/realtime/ws"

	// Add mock authentication token as query parameter
	wsURL += "?token=test-token-with-roles-" + strings.Join(roles, "-")

	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	require.NoError(t, err)

	// Wait for welcome message
	var welcomeMessage map[string]interface{}
	err = conn.ReadJSON(&welcomeMessage)
	require.NoError(t, err)
	assert.Equal(t, "connected", welcomeMessage["type"])

	return conn
}

// TestAdminDashboard_HealthMetricsAPI tests the WebSocket info endpoint with admin topics
func TestAdminDashboard_HealthMetricsAPI(t *testing.T) {
	// Setup minimal test environment
	natsConn, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		t.Skip("NATS server not available")
		return
	}
	defer natsConn.Close()

	testLogger := test.NewMockLogger()

	rtService, err := service.NewRealtimeService(service.Config{
		NATSConn:       natsConn,
		Logger:         testLogger,
		TokenValidator: newMockTokenValidator(),
		EnableAdmin:    true,
	})
	require.NoError(t, err)

	// Setup HTTP server
	gin.SetMode(gin.TestMode)
	router := gin.New()
	rtGroup := router.Group("/api/v1/realtime")
	rtService.RegisterRoutes(rtGroup, nil)

	// Test WebSocket info endpoint
	req, _ := http.NewRequest("GET", "/api/v1/realtime/ws/info", nil)
	req.Header.Set("Authorization", "Bearer test-admin-token")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// Verify admin topics are included
	data := response["data"].(map[string]interface{})
	eventTopics := data["event_topics"].([]interface{})

	adminTopicsFound := 0
	expectedAdminTopics := []string{
		"admin.health.*",
		"admin.tenant.*",
		"admin.system.*",
		"admin.performance.*",
	}

	for _, topic := range eventTopics {
		topicStr := topic.(string)
		for _, expectedTopic := range expectedAdminTopics {
			if topicStr == expectedTopic {
				adminTopicsFound++
				break
			}
		}
	}

	assert.Equal(t, len(expectedAdminTopics), adminTopicsFound,
		"All admin topics should be included in the WebSocket info response")

	t.Logf("WebSocket info endpoint correctly includes admin dashboard topics")
}