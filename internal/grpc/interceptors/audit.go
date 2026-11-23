package interceptors

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"runtime"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	auditpb "maagi/internal/grpc/generated/proto/audit/v1"
)

// AuditInterceptorConfig holds configuration for audit interceptors
type AuditInterceptorConfig struct {
	// Service identification
	ServiceName string
	Version     string
	Environment string
	InstanceID  string

	// Feature flags
	EnableRequestLogging  bool
	EnableResponseLogging bool
	EnablePerformanceMetrics bool
	EnableSecurityContext bool
	
	// Filtering
	ExcludedMethods []string
	SensitiveFields []string
	
	// Performance settings
	MaxRequestSize  int64
	MaxResponseSize int64
	
	// Async processing
	AsyncProcessing bool
}

// DefaultAuditConfig returns a default configuration for audit interceptors
func DefaultAuditConfig() *AuditInterceptorConfig {
	return &AuditInterceptorConfig{
		ServiceName:              "maagi-api",
		Version:                 "1.0.0",
		Environment:             "development",
		InstanceID:              uuid.New().String(),
		EnableRequestLogging:    true,
		EnableResponseLogging:   true,
		EnablePerformanceMetrics: true,
		EnableSecurityContext:   true,
		ExcludedMethods: []string{
			"/grpc.health.v1.Health/Check",
			"/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo",
		},
		SensitiveFields: []string{
			"password",
			"token",
			"secret",
			"key",
			"credential",
		},
		MaxRequestSize:  1024 * 1024, // 1MB
		MaxResponseSize: 1024 * 1024, // 1MB
		AsyncProcessing: true,
	}
}

// AuditService defines the interface for audit event processing
type AuditService interface {
	RecordEvent(ctx context.Context, event *auditpb.AuditEvent) error
	RecordEventAsync(ctx context.Context, event *auditpb.AuditEvent) error
}

// AuditUnaryInterceptor creates a unary interceptor for audit logging
func AuditUnaryInterceptor(auditService AuditService, config *AuditInterceptorConfig) grpc.UnaryServerInterceptor {
	if config == nil {
		config = DefaultAuditConfig()
	}

	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Skip excluded methods
		if isExcludedMethod(info.FullMethod, config.ExcludedMethods) {
			return handler(ctx, req)
		}

		// Generate correlation ID
		correlationID := uuid.New().String()
		ctx = context.WithValue(ctx, "correlation_id", correlationID)

		// Start audit event
		auditEvent := &auditpb.AuditEvent{
			EventId:       uuid.New().String(),
			CorrelationId: correlationID,
			Timestamp:     timestamppb.Now(),
			EventType:     auditpb.AuditEventType_AUDIT_EVENT_TYPE_API_CALL,
			Category:      "grpc_api",
			Subcategory:   extractServiceFromMethod(info.FullMethod),
			Severity:      auditpb.AuditSeverity_AUDIT_SEVERITY_INFO,
		}

		// Populate service context
		auditEvent.ServiceContext = buildServiceContext(info, config)

		// Extract user context from metadata
		auditEvent.UserContext = extractUserContext(ctx)

		// Build request context
		auditEvent.RequestContext = buildRequestContext(ctx, req, info, config)

		// Execute the RPC with performance tracking
		startTime := time.Now()
		var memStatsBefore runtime.MemStats
		if config.EnablePerformanceMetrics {
			runtime.ReadMemStats(&memStatsBefore)
		}

		resp, err := handler(ctx, req)
		
		duration := time.Since(startTime)
		
		// Build response context
		auditEvent.ResponseContext = buildResponseContext(resp, err, config)

		// Build performance metrics
		if config.EnablePerformanceMetrics {
			auditEvent.Performance = buildPerformanceMetrics(duration, req, resp, &memStatsBefore, config)
		}

		// Build security context
		if config.EnableSecurityContext {
			auditEvent.SecurityContext = buildSecurityContext(ctx, err)
		}

		// Build error context if there was an error
		if err != nil {
			auditEvent.ErrorContext = buildErrorContext(err)
			auditEvent.Severity = determineSeverityFromError(err)
		}

		// Add resource context if available
		auditEvent.ResourceContext = buildResourceContext(ctx, info.FullMethod, req, resp)

		// Record the audit event
		recordAuditEvent(ctx, auditService, auditEvent, config)

		return resp, err
	}
}

// AuditStreamInterceptor creates a stream interceptor for audit logging
func AuditStreamInterceptor(auditService AuditService, config *AuditInterceptorConfig) grpc.StreamServerInterceptor {
	if config == nil {
		config = DefaultAuditConfig()
	}

	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		// Skip excluded methods
		if isExcludedMethod(info.FullMethod, config.ExcludedMethods) {
			return handler(srv, ss)
		}

		// Generate correlation ID
		correlationID := uuid.New().String()
		ctx := context.WithValue(ss.Context(), "correlation_id", correlationID)

		// Wrap the stream to track messages
		wrappedStream := &auditedStream{
			ServerStream:  ss,
			auditService:  auditService,
			config:        config,
			correlationID: correlationID,
			startTime:     time.Now(),
			method:        info.FullMethod,
		}

		// Create initial audit event for stream start
		auditEvent := &auditpb.AuditEvent{
			EventId:       uuid.New().String(),
			CorrelationId: correlationID,
			Timestamp:     timestamppb.Now(),
			EventType:     auditpb.AuditEventType_AUDIT_EVENT_TYPE_API_CALL,
			Category:      "grpc_stream",
			Subcategory:   extractServiceFromMethod(info.FullMethod),
			Severity:      auditpb.AuditSeverity_AUDIT_SEVERITY_INFO,
		}

		auditEvent.ServiceContext = &auditpb.ServiceContext{
			ServiceName: config.ServiceName,
			MethodName:  info.FullMethod,
			Version:     config.Version,
			Protocol:    "grpc-stream",
			InstanceId:  config.InstanceID,
			DeploymentEnvironment: config.Environment,
		}

		auditEvent.UserContext = extractUserContext(ctx)
		auditEvent.RequestContext = &auditpb.RequestContext{
			RequestId: correlationID,
			Method:    info.FullMethod,
		}

		// Record stream start event
		recordAuditEvent(ctx, auditService, auditEvent, config)

		// Execute the stream handler
		err := handler(srv, wrappedStream)

		// Create stream completion event
		completionEvent := &auditpb.AuditEvent{
			EventId:       uuid.New().String(),
			CorrelationId: correlationID,
			Timestamp:     timestamppb.Now(),
			EventType:     auditpb.AuditEventType_AUDIT_EVENT_TYPE_API_CALL,
			Category:      "grpc_stream_complete",
			Subcategory:   extractServiceFromMethod(info.FullMethod),
			Severity:      auditpb.AuditSeverity_AUDIT_SEVERITY_INFO,
		}

		completionEvent.ServiceContext = auditEvent.ServiceContext
		completionEvent.UserContext = auditEvent.UserContext
		completionEvent.Performance = &auditpb.PerformanceMetrics{
			DurationMs: time.Since(wrappedStream.startTime).Milliseconds(),
		}

		if err != nil {
			completionEvent.ErrorContext = buildErrorContext(err)
			completionEvent.Severity = determineSeverityFromError(err)
		}

		// Record stream completion event
		recordAuditEvent(ctx, auditService, completionEvent, config)

		return err
	}
}

// auditedStream wraps grpc.ServerStream to track streaming messages
type auditedStream struct {
	grpc.ServerStream
	auditService  AuditService
	config        *AuditInterceptorConfig
	correlationID string
	startTime     time.Time
	method        string
	messageCount  int64
}

func (s *auditedStream) SendMsg(m interface{}) error {
	err := s.ServerStream.SendMsg(m)
	
	// Track sent message
	s.messageCount++
	
	// Optionally create audit event for sent message
	if s.config.EnableResponseLogging {
		auditEvent := &auditpb.AuditEvent{
			EventId:       uuid.New().String(),
			CorrelationId: s.correlationID,
			Timestamp:     timestamppb.Now(),
			EventType:     auditpb.AuditEventType_AUDIT_EVENT_TYPE_API_CALL,
			Category:      "grpc_stream_send",
			Subcategory:   extractServiceFromMethod(s.method),
			Severity:      auditpb.AuditSeverity_AUDIT_SEVERITY_INFO,
		}

		auditEvent.ServiceContext = &auditpb.ServiceContext{
			ServiceName: s.config.ServiceName,
			MethodName:  s.method,
			Protocol:    "grpc-stream-send",
		}

		recordAuditEvent(s.Context(), s.auditService, auditEvent, s.config)
	}

	return err
}

func (s *auditedStream) RecvMsg(m interface{}) error {
	err := s.ServerStream.RecvMsg(m)
	
	// Track received message
	s.messageCount++
	
	// Optionally create audit event for received message
	if s.config.EnableRequestLogging {
		auditEvent := &auditpb.AuditEvent{
			EventId:       uuid.New().String(),
			CorrelationId: s.correlationID,
			Timestamp:     timestamppb.Now(),
			EventType:     auditpb.AuditEventType_AUDIT_EVENT_TYPE_API_CALL,
			Category:      "grpc_stream_recv",
			Subcategory:   extractServiceFromMethod(s.method),
			Severity:      auditpb.AuditSeverity_AUDIT_SEVERITY_INFO,
		}

		auditEvent.ServiceContext = &auditpb.ServiceContext{
			ServiceName: s.config.ServiceName,
			MethodName:  s.method,
			Protocol:    "grpc-stream-recv",
		}

		recordAuditEvent(s.Context(), s.auditService, auditEvent, s.config)
	}

	return err
}

// Helper functions

func isExcludedMethod(method string, excluded []string) bool {
	for _, excludedMethod := range excluded {
		if strings.Contains(method, excludedMethod) {
			return true
		}
	}
	return false
}

func extractServiceFromMethod(fullMethod string) string {
	parts := strings.Split(fullMethod, "/")
	if len(parts) >= 2 {
		return parts[1]
	}
	return "unknown"
}

func buildServiceContext(info *grpc.UnaryServerInfo, config *AuditInterceptorConfig) *auditpb.ServiceContext {
	return &auditpb.ServiceContext{
		ServiceName: config.ServiceName,
		MethodName:  info.FullMethod,
		Version:     config.Version,
		Protocol:    "grpc",
		InstanceId:  config.InstanceID,
		DeploymentEnvironment: config.Environment,
	}
}

func extractUserContext(ctx context.Context) *auditpb.UserContext {
	userContext := &auditpb.UserContext{}

	// Extract from context values (set by auth interceptor)
	if userID, ok := ctx.Value("user_id").(string); ok {
		userContext.UserId = userID
	}
	if tenantID, ok := ctx.Value("tenant_id").(string); ok {
		userContext.TenantId = tenantID
	}
	if sessionID, ok := ctx.Value("session_id").(string); ok {
		userContext.SessionId = sessionID
	}
	if roleID, ok := ctx.Value("role_id").(string); ok {
		userContext.RoleId = roleID
	}

	// Extract from gRPC metadata
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if values := md.Get("x-user-id"); len(values) > 0 {
			userContext.UserId = values[0]
		}
		if values := md.Get("x-tenant-id"); len(values) > 0 {
			userContext.TenantId = values[0]
		}
		if values := md.Get("x-session-id"); len(values) > 0 {
			userContext.SessionId = values[0]
		}
	}

	return userContext
}

func buildRequestContext(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, config *AuditInterceptorConfig) *auditpb.RequestContext {
	requestContext := &auditpb.RequestContext{
		RequestId: uuid.New().String(),
		Method:    info.FullMethod,
		Path:      info.FullMethod,
	}

	// Extract client information
	if peer, ok := peer.FromContext(ctx); ok {
		if tcpAddr, ok := peer.Addr.(*net.TCPAddr); ok {
			requestContext.ClientIp = tcpAddr.IP.String()
		}
	}

	// Extract headers from metadata
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		requestContext.Headers = make(map[string]string)
		for key, values := range md {
			if len(values) > 0 {
				requestContext.Headers[key] = values[0]
			}
		}

		// Extract user agent
		if values := md.Get("user-agent"); len(values) > 0 {
			requestContext.UserAgent = values[0]
		}
	}

	// Add request payload if enabled and within size limits
	if config.EnableRequestLogging && req != nil {
		if protoMsg, ok := req.(proto.Message); ok {
			if data, err := proto.Marshal(protoMsg); err == nil {
				if int64(len(data)) <= config.MaxRequestSize {
					if anyData, err := anypb.New(protoMsg); err == nil {
						requestContext.RequestPayload = anyData
					}
				}
				requestContext.ContentLength = int64(len(data))
			}
		}
	}

	return requestContext
}

func buildResponseContext(resp interface{}, err error, config *AuditInterceptorConfig) *auditpb.ResponseContext {
	responseContext := &auditpb.ResponseContext{}

	// Set status code
	if err != nil {
		if grpcErr, ok := status.FromError(err); ok {
			responseContext.StatusCode = int32(grpcErr.Code())
			responseContext.StatusMessage = grpcErr.Message()
		} else {
			responseContext.StatusCode = int32(codes.Unknown)
			responseContext.StatusMessage = err.Error()
		}
	} else {
		responseContext.StatusCode = int32(codes.OK)
		responseContext.StatusMessage = "OK"
	}

	// Add response payload if enabled and within size limits
	if config.EnableResponseLogging && resp != nil && err == nil {
		if protoMsg, ok := resp.(proto.Message); ok {
			if data, err := proto.Marshal(protoMsg); err == nil {
				if int64(len(data)) <= config.MaxResponseSize {
					if anyData, err := anypb.New(protoMsg); err == nil {
						responseContext.ResponsePayload = anyData
					}
				}
				responseContext.ContentLength = int64(len(data))
			}
		}
	}

	return responseContext
}

func buildPerformanceMetrics(duration time.Duration, req, resp interface{}, memBefore *runtime.MemStats, config *AuditInterceptorConfig) *auditpb.PerformanceMetrics {
	metrics := &auditpb.PerformanceMetrics{
		DurationMs: duration.Milliseconds(),
	}

	// Calculate request size
	if req != nil {
		if protoMsg, ok := req.(proto.Message); ok {
			if data, err := proto.Marshal(protoMsg); err == nil {
				metrics.RequestSizeBytes = int64(len(data))
			}
		}
	}

	// Calculate response size
	if resp != nil {
		if protoMsg, ok := resp.(proto.Message); ok {
			if data, err := proto.Marshal(protoMsg); err == nil {
				metrics.ResponseSizeBytes = int64(len(data))
			}
		}
	}

	// Memory usage
	var memStatsAfter runtime.MemStats
	runtime.ReadMemStats(&memStatsAfter)
	metrics.MemoryUsageBytes = int64(memStatsAfter.Alloc)

	return metrics
}

func buildSecurityContext(ctx context.Context, err error) *auditpb.SecurityContext {
	securityContext := &auditpb.SecurityContext{
		AuthenticationMethod: "jwt", // Default assumption
	}

	// Determine authorization result
	if err != nil {
		if grpcErr, ok := status.FromError(err); ok {
			switch grpcErr.Code() {
			case codes.Unauthenticated:
				securityContext.AuthorizationResult = "denied"
				securityContext.FailedPermissions = []string{"authentication"}
			case codes.PermissionDenied:
				securityContext.AuthorizationResult = "denied"
				securityContext.FailedPermissions = []string{"authorization"}
			default:
				securityContext.AuthorizationResult = "granted"
			}
		}
	} else {
		securityContext.AuthorizationResult = "granted"
	}

	// Assess risk level based on context
	securityContext.RiskLevel = assessRiskLevel(ctx, err)

	return securityContext
}

func buildErrorContext(err error) *auditpb.ErrorContext {
	if err == nil {
		return nil
	}

	errorContext := &auditpb.ErrorContext{
		ErrorMessage: err.Error(),
		ErrorType:    fmt.Sprintf("%T", err),
	}

	if grpcErr, ok := status.FromError(err); ok {
		errorContext.ErrorCode = grpcErr.Code().String()
		errorContext.IsRetryable = isRetryableError(grpcErr.Code())
	}

	return errorContext
}

func buildResourceContext(ctx context.Context, method string, req, resp interface{}) *auditpb.ResourceContext {
	resourceContext := &auditpb.ResourceContext{}

	// Extract resource information from method name
	parts := strings.Split(method, "/")
	if len(parts) >= 3 {
		resourceContext.ResourceType = extractResourceTypeFromMethod(parts[2])
		resourceContext.OperationType = extractOperationTypeFromMethod(parts[2])
	}

	// Try to extract resource ID from request
	if req != nil {
		if resourceID := extractResourceIDFromRequest(req); resourceID != "" {
			resourceContext.ResourceId = resourceID
		}
	}

	return resourceContext
}

func assessRiskLevel(ctx context.Context, err error) auditpb.RiskLevel {
	// Simple risk assessment logic
	if err != nil {
		if grpcErr, ok := status.FromError(err); ok {
			switch grpcErr.Code() {
			case codes.Unauthenticated, codes.PermissionDenied:
				return auditpb.RiskLevel_RISK_LEVEL_HIGH
			case codes.InvalidArgument, codes.NotFound:
				return auditpb.RiskLevel_RISK_LEVEL_LOW
			default:
				return auditpb.RiskLevel_RISK_LEVEL_MEDIUM
			}
		}
	}
	return auditpb.RiskLevel_RISK_LEVEL_LOW
}

func isRetryableError(code codes.Code) bool {
	switch code {
	case codes.Unavailable, codes.DeadlineExceeded, codes.ResourceExhausted:
		return true
	default:
		return false
	}
}

func determineSeverityFromError(err error) auditpb.AuditSeverity {
	if grpcErr, ok := status.FromError(err); ok {
		switch grpcErr.Code() {
		case codes.Unauthenticated, codes.PermissionDenied:
			return auditpb.AuditSeverity_AUDIT_SEVERITY_HIGH
		case codes.Internal, codes.DataLoss:
			return auditpb.AuditSeverity_AUDIT_SEVERITY_CRITICAL
		case codes.InvalidArgument, codes.NotFound:
			return auditpb.AuditSeverity_AUDIT_SEVERITY_LOW
		default:
			return auditpb.AuditSeverity_AUDIT_SEVERITY_MEDIUM
		}
	}
	return auditpb.AuditSeverity_AUDIT_SEVERITY_MEDIUM
}

func extractResourceTypeFromMethod(methodName string) string {
	// Extract resource type from method name
	// e.g., "GetUser" -> "user", "ListProperties" -> "property"
	methodName = strings.ToLower(methodName)
	
	if strings.Contains(methodName, "user") {
		return "user"
	} else if strings.Contains(methodName, "property") || strings.Contains(methodName, "properties") {
		return "property"
	} else if strings.Contains(methodName, "tenant") {
		return "tenant"
	} else if strings.Contains(methodName, "lease") {
		return "lease"
	} else if strings.Contains(methodName, "payment") {
		return "payment"
	}
	
	return "unknown"
}

func extractOperationTypeFromMethod(methodName string) string {
	methodName = strings.ToLower(methodName)
	
	if strings.HasPrefix(methodName, "create") {
		return "create"
	} else if strings.HasPrefix(methodName, "get") || strings.HasPrefix(methodName, "list") {
		return "read"
	} else if strings.HasPrefix(methodName, "update") {
		return "update"
	} else if strings.HasPrefix(methodName, "delete") {
		return "delete"
	}
	
	return "unknown"
}

func extractResourceIDFromRequest(req interface{}) string {
	// Use reflection or type assertions to extract ID from common request patterns
	// This is a simplified implementation
	if reqBytes, err := json.Marshal(req); err == nil {
		var reqMap map[string]interface{}
		if json.Unmarshal(reqBytes, &reqMap) == nil {
			if id, ok := reqMap["id"].(string); ok {
				return id
			}
			if id, ok := reqMap["user_id"].(string); ok {
				return id
			}
			if id, ok := reqMap["property_id"].(string); ok {
				return id
			}
		}
	}
	return ""
}

func recordAuditEvent(ctx context.Context, auditService AuditService, event *auditpb.AuditEvent, config *AuditInterceptorConfig) {
	if auditService == nil {
		return
	}

	if config.AsyncProcessing {
		go func() {
			if err := auditService.RecordEventAsync(ctx, event); err != nil {
				// Log error but don't fail the request
				// Could use structured logging here
				fmt.Printf("Failed to record audit event: %v\n", err)
			}
		}()
	} else {
		if err := auditService.RecordEvent(ctx, event); err != nil {
			// Log error but don't fail the request
			fmt.Printf("Failed to record audit event: %v\n", err)
		}
	}
}