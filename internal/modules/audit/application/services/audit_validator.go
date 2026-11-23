package services

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/anypb"

	auditpb "maagi/internal/grpc/generated/proto/audit/v1"
	auditDomain "maagi/internal/modules/audit/domain"
	"maagi/internal/shared/domain"
)

// AuditEventValidator implements audit event validation
type AuditEventValidator struct {
	logger domain.Logger
}

// NewAuditEventValidator creates a new audit event validator
func NewAuditEventValidator(logger domain.Logger) auditDomain.AuditEventValidator {
	return &AuditEventValidator{
		logger: logger,
	}
}

// ValidateEvent validates an audit event
func (v *AuditEventValidator) ValidateEvent(event *auditpb.AuditEvent) error {
	if event == nil {
		return fmt.Errorf("audit event cannot be nil")
	}

	// Validate event ID
	if event.EventId == "" {
		return fmt.Errorf("event ID is required")
	}

	if !isValidUUID(event.EventId) {
		return fmt.Errorf("event ID must be a valid UUID")
	}

	// Validate timestamp
	if event.Timestamp == nil {
		return fmt.Errorf("timestamp is required")
	}

	eventTime := event.Timestamp.AsTime()
	now := time.Now()
	
	// Event cannot be more than 1 hour in the future
	if eventTime.After(now.Add(time.Hour)) {
		return fmt.Errorf("event timestamp cannot be more than 1 hour in the future")
	}

	// Event cannot be more than 30 days in the past
	if eventTime.Before(now.Add(-30*24*time.Hour)) {
		return fmt.Errorf("event timestamp cannot be more than 30 days in the past")
	}

	// Validate event type
	if event.EventType == auditpb.AuditEventType_AUDIT_EVENT_TYPE_UNSPECIFIED {
		return fmt.Errorf("event type must be specified")
	}

	// Validate service context
	if err := v.validateServiceContext(event.ServiceContext); err != nil {
		return fmt.Errorf("invalid service context: %w", err)
	}

	// Validate user context if present
	if event.UserContext != nil {
		if err := v.validateUserContext(event.UserContext); err != nil {
			return fmt.Errorf("invalid user context: %w", err)
		}
	}

	// Validate request context if present
	if event.RequestContext != nil {
		if err := v.validateRequestContext(event.RequestContext); err != nil {
			return fmt.Errorf("invalid request context: %w", err)
		}
	}

	// Validate response context if present
	if event.ResponseContext != nil {
		if err := v.validateResponseContext(event.ResponseContext); err != nil {
			return fmt.Errorf("invalid response context: %w", err)
		}
	}

	// Validate performance metrics if present
	if event.Performance != nil {
		if err := v.validatePerformanceMetrics(event.Performance); err != nil {
			return fmt.Errorf("invalid performance metrics: %w", err)
		}
	}

	// Validate resource context if present
	if event.ResourceContext != nil {
		if err := v.validateResourceContext(event.ResourceContext); err != nil {
			return fmt.Errorf("invalid resource context: %w", err)
		}
	}

	return nil
}

// validateServiceContext validates the service context
func (v *AuditEventValidator) validateServiceContext(ctx *auditpb.ServiceContext) error {
	if ctx == nil {
		return fmt.Errorf("service context is required")
	}

	if ctx.ServiceName == "" {
		return fmt.Errorf("service name is required")
	}

	if len(ctx.ServiceName) > 100 {
		return fmt.Errorf("service name cannot exceed 100 characters")
	}

	if ctx.MethodName == "" {
		return fmt.Errorf("method name is required")
	}

	if len(ctx.MethodName) > 100 {
		return fmt.Errorf("method name cannot exceed 100 characters")
	}

	if ctx.Protocol != "" {
		validProtocols := []string{"grpc", "rest", "graphql", "websocket", "tcp", "udp"}
		if !contains(validProtocols, strings.ToLower(ctx.Protocol)) {
			return fmt.Errorf("protocol must be one of: %s", strings.Join(validProtocols, ", "))
		}
	}

	return nil
}

// validateUserContext validates the user context
func (v *AuditEventValidator) validateUserContext(ctx *auditpb.UserContext) error {
	if ctx.UserId != "" && !isValidUUID(ctx.UserId) {
		return fmt.Errorf("user ID must be a valid UUID")
	}

	if ctx.TenantId != "" && !isValidUUID(ctx.TenantId) {
		return fmt.Errorf("tenant ID must be a valid UUID")
	}

	if ctx.SessionId != "" && len(ctx.SessionId) > 255 {
		return fmt.Errorf("session ID cannot exceed 255 characters")
	}

	if ctx.RoleId != "" && !isValidUUID(ctx.RoleId) {
		return fmt.Errorf("role ID must be a valid UUID")
	}

	return nil
}

// validateRequestContext validates the request context
func (v *AuditEventValidator) validateRequestContext(ctx *auditpb.RequestContext) error {
	if ctx.RequestId != "" && len(ctx.RequestId) > 255 {
		return fmt.Errorf("request ID cannot exceed 255 characters")
	}

	if ctx.Method != "" && len(ctx.Method) > 50 {
		return fmt.Errorf("method cannot exceed 50 characters")
	}

	if ctx.Path != "" && len(ctx.Path) > 2000 {
		return fmt.Errorf("path cannot exceed 2000 characters")
	}

	if ctx.UserAgent != "" && len(ctx.UserAgent) > 1000 {
		return fmt.Errorf("user agent cannot exceed 1000 characters")
	}

	if ctx.ClientIp != "" && !isValidIP(ctx.ClientIp) {
		return fmt.Errorf("client IP must be a valid IP address")
	}

	if ctx.ContentLength < 0 {
		return fmt.Errorf("content length cannot be negative")
	}

	// Validate headers don't contain sensitive information
	if ctx.Headers != nil {
		for key := range ctx.Headers {
			if isSensitiveHeader(key) {
				return fmt.Errorf("sensitive header '%s' should be masked", key)
			}
		}
	}

	return nil
}

// validateResponseContext validates the response context
func (v *AuditEventValidator) validateResponseContext(ctx *auditpb.ResponseContext) error {
	if ctx.StatusCode < 0 || ctx.StatusCode > 999 {
		return fmt.Errorf("status code must be between 0 and 999")
	}

	if ctx.ContentLength < 0 {
		return fmt.Errorf("content length cannot be negative")
	}

	if ctx.RecordCount < 0 {
		return fmt.Errorf("record count cannot be negative")
	}

	return nil
}

// validatePerformanceMetrics validates performance metrics
func (v *AuditEventValidator) validatePerformanceMetrics(metrics *auditpb.PerformanceMetrics) error {
	if metrics.DurationMs < 0 {
		return fmt.Errorf("duration cannot be negative")
	}

	if metrics.RequestSizeBytes < 0 {
		return fmt.Errorf("request size cannot be negative")
	}

	if metrics.ResponseSizeBytes < 0 {
		return fmt.Errorf("response size cannot be negative")
	}

	if metrics.DatabaseQueriesCount < 0 {
		return fmt.Errorf("database queries count cannot be negative")
	}

	if metrics.DatabaseQueryDurationMs < 0 {
		return fmt.Errorf("database query duration cannot be negative")
	}

	if metrics.CacheHits < 0 {
		return fmt.Errorf("cache hits cannot be negative")
	}

	if metrics.CacheMisses < 0 {
		return fmt.Errorf("cache misses cannot be negative")
	}

	if metrics.CpuUsagePercent < 0 || metrics.CpuUsagePercent > 100 {
		return fmt.Errorf("CPU usage percent must be between 0 and 100")
	}

	if metrics.MemoryUsageBytes < 0 {
		return fmt.Errorf("memory usage cannot be negative")
	}

	return nil
}

// validateResourceContext validates resource context
func (v *AuditEventValidator) validateResourceContext(ctx *auditpb.ResourceContext) error {
	if ctx.ResourceType != "" && len(ctx.ResourceType) > 100 {
		return fmt.Errorf("resource type cannot exceed 100 characters")
	}

	if ctx.ResourceId != "" && len(ctx.ResourceId) > 255 {
		return fmt.Errorf("resource ID cannot exceed 255 characters")
	}

	if ctx.OperationType != "" {
		validOperations := []string{"create", "read", "update", "delete", "list", "search"}
		if !contains(validOperations, strings.ToLower(ctx.OperationType)) {
			return fmt.Errorf("operation type must be one of: %s", strings.Join(validOperations, ", "))
		}
	}

	if ctx.BulkOperationCount < 0 {
		return fmt.Errorf("bulk operation count cannot be negative")
	}

	return nil
}

// ValidateFilter validates an audit event filter
func (v *AuditEventValidator) ValidateFilter(filter *auditpb.AuditEventFilter) error {
	if filter == nil {
		return nil // Filter is optional
	}

	// Validate time range
	if filter.StartTime != nil && filter.EndTime != nil {
		startTime := filter.StartTime.AsTime()
		endTime := filter.EndTime.AsTime()
		
		if endTime.Before(startTime) {
			return fmt.Errorf("end time cannot be before start time")
		}

		// Limit time range to prevent excessive queries
		if endTime.Sub(startTime) > 365*24*time.Hour {
			return fmt.Errorf("time range cannot exceed 365 days")
		}
	}

	// Validate array sizes to prevent DoS
	if len(filter.UserIds) > 100 {
		return fmt.Errorf("cannot filter by more than 100 user IDs")
	}

	if len(filter.TenantIds) > 100 {
		return fmt.Errorf("cannot filter by more than 100 tenant IDs")
	}

	if len(filter.ServiceNames) > 50 {
		return fmt.Errorf("cannot filter by more than 50 service names")
	}

	if len(filter.MethodNames) > 100 {
		return fmt.Errorf("cannot filter by more than 100 method names")
	}

	// Validate search query
	if filter.SearchQuery != "" {
		if len(filter.SearchQuery) > 1000 {
			return fmt.Errorf("search query cannot exceed 1000 characters")
		}

		// Basic SQL injection protection
		if containsSQLKeywords(filter.SearchQuery) {
			return fmt.Errorf("search query contains potentially dangerous SQL keywords")
		}
	}

	// Validate duration ranges
	if filter.MinDurationMs < 0 {
		return fmt.Errorf("minimum duration cannot be negative")
	}

	if filter.MaxDurationMs > 0 && filter.MinDurationMs > filter.MaxDurationMs {
		return fmt.Errorf("minimum duration cannot be greater than maximum duration")
	}

	return nil
}

// SanitizePayload sanitizes payload data by removing sensitive information
func (v *AuditEventValidator) SanitizePayload(payload interface{}) interface{} {
	// In a real implementation, this would perform deep sanitization
	// For now, return as-is since we'll handle masking in MaskSensitiveData
	return payload
}

// MaskSensitiveData masks sensitive information in audit events
func (v *AuditEventValidator) MaskSensitiveData(event *auditpb.AuditEvent) error {
	// Mask sensitive headers
	if event.RequestContext != nil && event.RequestContext.Headers != nil {
		for key, value := range event.RequestContext.Headers {
			if isSensitiveHeader(key) {
				event.RequestContext.Headers[key] = maskValue(value)
			}
		}
	}

	if event.ResponseContext != nil && event.ResponseContext.Headers != nil {
		for key, value := range event.ResponseContext.Headers {
			if isSensitiveHeader(key) {
				event.ResponseContext.Headers[key] = maskValue(value)
			}
		}
	}

	// Mask sensitive query parameters
	if event.RequestContext != nil && event.RequestContext.QueryParameters != nil {
		for key, value := range event.RequestContext.QueryParameters {
			if isSensitiveParameter(key) {
				event.RequestContext.QueryParameters[key] = maskValue(value)
			}
		}
	}

	// Mask sensitive metadata
	if event.Metadata != nil {
		for key, value := range event.Metadata {
			if isSensitiveMetadata(key) {
				event.Metadata[key] = maskValue(value)
			}
		}
	}

	// Mask sensitive payload data
	if event.RequestContext != nil && event.RequestContext.RequestPayload != nil {
		event.RequestContext.RequestPayload = v.maskSensitivePayload(event.RequestContext.RequestPayload)
	}

	if event.ResponseContext != nil && event.ResponseContext.ResponsePayload != nil {
		event.ResponseContext.ResponsePayload = v.maskSensitivePayload(event.ResponseContext.ResponsePayload)
	}

	return nil
}

// maskSensitivePayload masks sensitive data in protobuf Any payload
func (v *AuditEventValidator) maskSensitivePayload(payload *anypb.Any) *anypb.Any {
	// In production, this would parse the payload and mask sensitive fields
	// For now, we'll implement basic masking by replacing the entire payload
	// with a masked version if it contains sensitive information
	
	// This is a simplified implementation - in production you'd want to:
	// 1. Parse the Any message to its actual type
	// 2. Recursively traverse and mask sensitive fields
	// 3. Re-pack into Any message
	
	return payload // Return as-is for now
}

// Helper functions

func isValidUUID(s string) bool {
	uuidRegex := regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-5][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)
	return uuidRegex.MatchString(s)
}

func isValidIP(ip string) bool {
	// Simple IP validation - in production use net.ParseIP
	ipRegex := regexp.MustCompile(`^((25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$`)
	return ipRegex.MatchString(ip) || isValidIPv6(ip)
}

func isValidIPv6(ip string) bool {
	// Basic IPv6 validation
	return strings.Contains(ip, ":") && len(ip) <= 39
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func isSensitiveHeader(key string) bool {
	sensitiveHeaders := []string{
		"authorization", "auth", "token", "api-key", "x-api-key",
		"cookie", "set-cookie", "session", "x-session", "password",
		"secret", "private", "confidential",
	}
	
	keyLower := strings.ToLower(key)
	for _, sensitive := range sensitiveHeaders {
		if strings.Contains(keyLower, sensitive) {
			return true
		}
	}
	return false
}

func isSensitiveParameter(key string) bool {
	sensitiveParams := []string{
		"password", "token", "secret", "key", "auth", "session",
		"credit_card", "ssn", "social_security", "api_key",
	}
	
	keyLower := strings.ToLower(key)
	for _, sensitive := range sensitiveParams {
		if strings.Contains(keyLower, sensitive) {
			return true
		}
	}
	return false
}

func isSensitiveMetadata(key string) bool {
	sensitiveMetadata := []string{
		"password", "token", "secret", "key", "auth", "private",
		"confidential", "sensitive", "pii", "personal",
	}
	
	keyLower := strings.ToLower(key)
	for _, sensitive := range sensitiveMetadata {
		if strings.Contains(keyLower, sensitive) {
			return true
		}
	}
	return false
}

func maskValue(value string) string {
	if len(value) <= 4 {
		return "***"
	}
	return value[:2] + strings.Repeat("*", len(value)-4) + value[len(value)-2:]
}

func containsSQLKeywords(query string) bool {
	sqlKeywords := []string{
		"drop", "delete", "truncate", "alter", "exec", "execute",
		"script", "javascript", "vbscript", "onload", "onerror",
		"union", "select", "insert", "update", "--", "/*", "*/",
	}
	
	queryLower := strings.ToLower(query)
	for _, keyword := range sqlKeywords {
		if strings.Contains(queryLower, keyword) {
			return true
		}
	}
	return false
}