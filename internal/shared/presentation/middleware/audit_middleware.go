package middleware

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	auditpb "maagi/internal/grpc/generated/proto/audit/v1"
	auditServices "maagi/internal/modules/audit/application/services"
	"maagi/internal/shared/domain"
)

// AuditMiddleware records all API calls to the audit system
func AuditMiddleware(auditService *auditServices.AuditService) gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		
		// Extract context information
		tenantID, _ := c.Get("tenant_id")
		userID, _ := c.Get("user_id")
		requestID, _ := c.Get("request_id")
		
		// Skip audit for certain endpoints to avoid noise
		if shouldSkipAudit(c.Request.URL.Path, c.Request.Method) {
			c.Next()
			return
		}
		
		// Generate event ID
		eventID := uuid.New().String()
		
		// Process the request
		c.Next()
		
		// Calculate duration
		duration := time.Since(startTime)
		
		// Extract response information
		statusCode := c.Writer.Status()
		rawResponseSize := c.Writer.Size()
		responseSize := int64(0)
		if rawResponseSize > 0 {
			responseSize = int64(rawResponseSize)
		}
		
		// Create audit event
		auditEvent := &auditpb.AuditEvent{
			EventId:   eventID,
			EventType: auditpb.AuditEventType_AUDIT_EVENT_TYPE_API_CALL,
			Timestamp: timestamppb.New(startTime),
			ServiceContext: &auditpb.ServiceContext{
				ServiceName: "api-server",
				MethodName:  c.Request.Method + " " + c.Request.URL.Path,
				Protocol:    "rest",
			},
			UserContext: &auditpb.UserContext{
				UserId:    getStringFromInterface(userID),
				TenantId:  getStringFromInterface(tenantID),
				SessionId: getStringFromInterface(requestID),
			},
			Performance: &auditpb.PerformanceMetrics{
				DurationMs:        duration.Milliseconds(),
				RequestSizeBytes:  getRequestSize(c),
				ResponseSizeBytes: responseSize,
			},
			ResponseContext: &auditpb.ResponseContext{
				StatusCode:    int32(statusCode),
				StatusMessage: getErrorMessage(c),
			},
		}
		
		// Add resource context if available
		if resourceType, resourceID := extractResourceInfo(c.Request.URL.Path); resourceType != "" {
			auditEvent.ResourceContext = &auditpb.ResourceContext{
				ResourceType:  resourceType,
				ResourceId:    resourceID,
				OperationType: mapHTTPMethodToOperation(c.Request.Method),
			}
		}
		
		// Add additional metadata
		auditEvent.Metadata = map[string]string{
			"user_agent": c.GetHeader("User-Agent"),
			"ip_address": getClientIP(c),
			"query":      c.Request.URL.RawQuery,
		}
		
		// Record the audit event asynchronously to avoid impacting response time
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			
			// Set tenant context for audit recording
			tenantIDStr := getStringFromInterface(tenantID)
			if tenantIDStr != "" {
				ctx = context.WithValue(ctx, "tenant_id", tenantIDStr)
			}
			
			_, err := auditService.RecordEvent(ctx, auditEvent, true)
			if err != nil {
				// Log error but don't fail the request
				fmt.Printf("Audit error: %v\n", err)
			}
		}()
	}
}

// shouldSkipAudit determines if an endpoint should be skipped for audit logging
func shouldSkipAudit(path, method string) bool {
	skipPaths := []string{
		"/health",
		"/metrics",
		"/ping",
		"/status",
		"/favicon.ico",
		"/test", // Skip test endpoint
	}
	
	for _, skipPath := range skipPaths {
		if path == skipPath || (len(path) > len(skipPath) && path[:len(skipPath)+1] == skipPath+"/") {
			return true
		}
	}
	
	return false
}

// extractResourceInfo extracts resource type and ID from URL path
func extractResourceInfo(path string) (resourceType, resourceID string) {
	// Simple pattern matching for common REST patterns
	// /api/v1/users/123 -> resourceType: "user", resourceID: "123"
	// /api/v1/properties/456 -> resourceType: "property", resourceID: "456"
	
	if len(path) < 10 { // Minimum length for /api/v1/x/y
		return "", ""
	}
	
	// Remove /api/v1/ prefix if present
	if path[:8] == "/api/v1/" {
		path = path[8:]
	}
	
	parts := strings.Split(path, "/")
	if len(parts) >= 2 {
		resourceType = strings.TrimSuffix(parts[0], "s") // Remove plural 's'
		if len(parts[1]) > 0 && parts[1] != "" {
			resourceID = parts[1]
		}
	}
	
	return resourceType, resourceID
}

// mapHTTPMethodToOperation maps HTTP methods to audit operation types
func mapHTTPMethodToOperation(method string) string {
	switch method {
	case "GET":
		return "READ"
	case "POST":
		return "CREATE"
	case "PUT", "PATCH":
		return "UPDATE"
	case "DELETE":
		return "DELETE"
	default:
		return "UNKNOWN"
	}
}

// getStringFromInterface safely extracts string from interface
func getStringFromInterface(value interface{}) string {
	if value == nil {
		return ""
	}
	
	switch v := value.(type) {
	case string:
		return v
	case domain.ID:
		return v.String()
	default:
		return ""
	}
}

// getRequestSize estimates request size
func getRequestSize(c *gin.Context) int64 {
	if c.Request.ContentLength > 0 {
		return c.Request.ContentLength
	}
	
	// Estimate based on URL and headers
	size := int64(len(c.Request.URL.String()))
	for name, values := range c.Request.Header {
		size += int64(len(name))
		for _, value := range values {
			size += int64(len(value))
		}
	}
	
	return size
}

// getErrorMessage extracts error message if request failed
func getErrorMessage(c *gin.Context) string {
	if len(c.Errors) > 0 {
		return c.Errors.String()
	}
	
	statusCode := c.Writer.Status()
	if statusCode >= 400 {
		return fmt.Sprintf("HTTP %d", statusCode)
	}
	
	return ""
}

// getClientIP extracts client IP address
func getClientIP(c *gin.Context) string {
	// Check X-Forwarded-For header first
	if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	
	// Check X-Real-IP header
	if xri := c.GetHeader("X-Real-IP"); xri != "" {
		return xri
	}
	
	// Fall back to RemoteAddr
	return c.ClientIP()
}