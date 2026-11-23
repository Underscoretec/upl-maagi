package realtime

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/realtime/handlers"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
)

// TestStreamReports_ReceivesCompletionEvent verifies that:
//  1. GET /sse/reports returns a text/event-stream response with standard headers.
//  2. A NATS message published to analytics.report.<tenant>.<user> reaches the SSE
//     client as a "message" event within 5 seconds.
//  3. The event payload round-trips correctly (type, job_id, report_type, status).
//
// This test is skipped when NATS is not reachable.
func TestStreamReports_ReceivesCompletionEvent(t *testing.T) {
	testLogger, err := logger.NewDomainLogger("debug", "test")
	require.NoError(t, err)

	// Connect to NATS — skip if not available.
	natsConn, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		t.Skip("NATS server not available for SSE integration tests:", err)
	}
	defer natsConn.Close()

	// Wait briefly to ensure the connection is fully established.
	time.Sleep(50 * time.Millisecond)

	if !natsConn.IsConnected() {
		t.Skip("NATS connection not ready")
	}

	// Build the SSE handler.
	sseHandler := handlers.NewSSEHandler(natsConn, testLogger)

	// Fixed IDs so we can predict the NATS subject the handler subscribes to.
	fixedTenantID := domain.NewID()
	fixedUserID := domain.NewID()

	// Build a Gin router that injects fixed claims (bypassing JWT parsing).
	// GetUserClaimsFromContext reads individual keys: "user_id", "tenant_id",
	// "email", "role" — not a single "user_claims" key.
	gin.SetMode(gin.TestMode)
	router := gin.New()
	sseGroup := router.Group("/sse")
	sseGroup.Use(func(c *gin.Context) {
		c.Set("user_id", fixedUserID)
		c.Set("tenant_id", fixedTenantID)
		c.Set("email", "test@example.com")
		c.Set("role", "admin")
		c.Next()
	})
	sseGroup.GET("/reports", sseHandler.StreamReports)

	server := httptest.NewServer(router)
	defer server.Close()

	// Open the SSE connection.
	// Use a separate context so we can cancel the streaming request cleanly.
	sseURL := server.URL + "/sse/reports"
	req, err := http.NewRequest("GET", sseURL, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer test-token")

	// Transport with a very long response-header timeout but no total timeout.
	// We control the deadline via the test's 5-second event assertion below.
	transport := &http.Transport{
		ResponseHeaderTimeout: 3 * time.Second,
	}
	client := &http.Client{Transport: transport}

	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	// Verify SSE response headers.
	assert.Equal(t, "text/event-stream", resp.Header.Get("Content-Type"),
		"SSE endpoint must return text/event-stream")
	assert.Equal(t, "no-cache", resp.Header.Get("Cache-Control"),
		"SSE endpoint must set Cache-Control: no-cache")
	assert.Equal(t, http.StatusOK, resp.StatusCode,
		"SSE endpoint must return 200 OK")

	// Channel to capture the first SSE "data:" line.
	eventDataCh := make(chan string, 1)
	go func() {
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data:") {
				data := strings.TrimPrefix(line, "data:")
				eventDataCh <- strings.TrimSpace(data)
				return
			}
		}
	}()

	// Give the NATS subscription inside StreamReports time to be registered.
	time.Sleep(200 * time.Millisecond)

	// Publish a fake completion event to the per-user subject.
	subject := fmt.Sprintf("analytics.report.%s.%s", fixedTenantID.String(), fixedUserID.String())
	payload := map[string]interface{}{
		"type":              "report_completed",
		"job_id":            "01J9TESTJOB00000000000000A",
		"report_type":       "renter_balances",
		"status":            "completed",
		"completed_at":      time.Now().UTC().Format(time.RFC3339),
		"duration_ms":       int64(4210),
		"row_count":         int64(87),
		"format":            "csv",
		"result_url":        "/api/v1/analytics/agency/reports/01J9TESTJOB00000000000000A/result",
		"result_expires_at": time.Now().Add(7 * 24 * time.Hour).UTC().Format(time.RFC3339),
		"error_message":     nil,
	}
	payloadBytes, err := json.Marshal(payload)
	require.NoError(t, err)
	require.NoError(t, natsConn.Publish(subject, payloadBytes))
	_ = natsConn.Flush()

	// Assert the SSE client receives the event within 5 seconds.
	select {
	case data := <-eventDataCh:
		var received map[string]interface{}
		require.NoError(t, json.Unmarshal([]byte(data), &received),
			"SSE event data must be valid JSON; got: %q", data)
		assert.Equal(t, "report_completed", received["type"],
			"event type must be report_completed")
		assert.Equal(t, "01J9TESTJOB00000000000000A", received["job_id"],
			"job_id must round-trip correctly")
		assert.Equal(t, "renter_balances", received["report_type"],
			"report_type must round-trip correctly")
		assert.Equal(t, "completed", received["status"],
			"status must round-trip correctly")
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for SSE report_completed event (5 s deadline exceeded)")
	}
}

// TestStreamReports_ReturnsUnauthorizedWithoutClaims verifies that a request
// without valid auth claims is rejected with 401.
func TestStreamReports_ReturnsUnauthorizedWithoutClaims(t *testing.T) {
	testLogger, err := logger.NewDomainLogger("debug", "test")
	require.NoError(t, err)

	natsConn, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		t.Skip("NATS server not available:", err)
	}
	defer natsConn.Close()

	time.Sleep(50 * time.Millisecond)
	if !natsConn.IsConnected() {
		t.Skip("NATS connection not ready")
	}

	sseHandler := handlers.NewSSEHandler(natsConn, testLogger)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	// No auth middleware — no user_claims set in context.
	router.GET("/sse/reports", sseHandler.StreamReports)

	server := httptest.NewServer(router)
	defer server.Close()

	resp, err := http.Get(server.URL + "/sse/reports")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode,
		"StreamReports must return 401 when no user claims are present")
}

// TestStreamReports_HeartbeatComment verifies that the initial ": connected"
// comment is sent immediately on connection, before any events.
func TestStreamReports_HeartbeatComment(t *testing.T) {
	testLogger, err := logger.NewDomainLogger("debug", "test")
	require.NoError(t, err)

	natsConn, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		t.Skip("NATS server not available:", err)
	}
	defer natsConn.Close()

	time.Sleep(50 * time.Millisecond)
	if !natsConn.IsConnected() {
		t.Skip("NATS connection not ready")
	}

	sseHandler := handlers.NewSSEHandler(natsConn, testLogger)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/sse/reports", func(c *gin.Context) {
		// Inject individual context keys that GetUserClaimsFromContext reads.
		c.Set("user_id", domain.NewID())
		c.Set("tenant_id", domain.NewID())
		c.Set("email", "test@example.com")
		c.Set("role", "admin")
		sseHandler.StreamReports(c)
	})

	server := httptest.NewServer(router)
	defer server.Close()

	req, err := http.NewRequest("GET", server.URL+"/sse/reports", nil)
	require.NoError(t, err)

	transport := &http.Transport{ResponseHeaderTimeout: 2 * time.Second}
	client := &http.Client{Transport: transport}
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// The very first line of an SSE stream from initSSEStream must be ": connected".
	scanner := bufio.NewScanner(resp.Body)
	firstLineFound := make(chan string, 1)
	go func() {
		for scanner.Scan() {
			line := scanner.Text()
			if line != "" {
				firstLineFound <- line
				return
			}
		}
	}()

	select {
	case line := <-firstLineFound:
		assert.Equal(t, ": connected", line,
			"first non-empty SSE line must be the : connected comment")
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for initial SSE : connected comment")
	}
}
