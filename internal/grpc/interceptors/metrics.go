package interceptors

import (
	"context"
	"time"

	"maagi/internal/grpc/metrics"
	"maagi/internal/shared/domain"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// MetricsUnaryInterceptor records metrics for unary gRPC requests
func MetricsUnaryInterceptor(m *metrics.GRPCMetrics) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		
		// Extract service and method from full method name
		service, method := parseMethodName(info.FullMethod)
		
		// Record message size if possible
		if sizer, ok := req.(interface{ Size() int }); ok {
			m.RecordMessageSize(service, method, "received", sizer.Size())
		}
		
		// Execute the handler
		resp, err := handler(ctx, req)
		
		// Calculate duration and determine status
		duration := time.Since(start)
		statusCode := codes.OK
		if err != nil {
			if st, ok := status.FromError(err); ok {
				statusCode = st.Code()
				m.RecordError(service, method, statusCode.String())
			}
		}
		
		// Record request metrics
		m.RecordRequest(service, method, statusCode.String(), duration)
		
		// Record response message size if possible
		if resp != nil {
			if sizer, ok := resp.(interface{ Size() int }); ok {
				m.RecordMessageSize(service, method, "sent", sizer.Size())
			}
		}
		
		return resp, err
	}
}

// MetricsStreamInterceptor records metrics for streaming gRPC requests
func MetricsStreamInterceptor(m *metrics.GRPCMetrics) grpc.StreamServerInterceptor {
	return func(srv interface{}, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()
		
		// Extract service and method from full method name
		service, method := parseMethodName(info.FullMethod)
		
		// Execute the handler
		err := handler(srv, stream)
		
		// Calculate duration and determine status
		duration := time.Since(start)
		statusCode := codes.OK
		if err != nil {
			if st, ok := status.FromError(err); ok {
				statusCode = st.Code()
				m.RecordError(service, method, statusCode.String())
			}
		}
		
		// Record request metrics
		m.RecordRequest(service, method, statusCode.String(), duration)
		
		return err
	}
}

// ConnectionTrackingUnaryInterceptor tracks connection statistics
func ConnectionTrackingUnaryInterceptor(m *metrics.GRPCMetrics, logger domain.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// This interceptor would ideally track connections, but gRPC doesn't expose
		// connection events directly in interceptors. This would typically be done
		// at the server level or with custom connection handling.
		
		// For now, we'll log the request context information
		if peer, ok := ctx.Value("peer").(string); ok {
			logger.Debug("gRPC request from peer",
				domain.Field{Key: "peer", Value: peer},
				domain.Field{Key: "method", Value: info.FullMethod},
			)
		}
		
		return handler(ctx, req)
	}
}

// parseMethodName extracts service and method from full method name
// e.g., "/financial.v1.PaymentService/InitiateRentPayment" -> "PaymentService", "InitiateRentPayment"
func parseMethodName(fullMethod string) (service, method string) {
	// Remove leading slash
	if len(fullMethod) > 0 && fullMethod[0] == '/' {
		fullMethod = fullMethod[1:]
	}
	
	// Find last slash to separate service from method
	lastSlash := -1
	for i := len(fullMethod) - 1; i >= 0; i-- {
		if fullMethod[i] == '/' {
			lastSlash = i
			break
		}
	}
	
	if lastSlash == -1 {
		return "unknown", fullMethod
	}
	
	servicePath := fullMethod[:lastSlash]
	method = fullMethod[lastSlash+1:]
	
	// Extract service name from service path (e.g., "financial.v1.PaymentService" -> "PaymentService")
	lastDot := -1
	for i := len(servicePath) - 1; i >= 0; i-- {
		if servicePath[i] == '.' {
			lastDot = i
			break
		}
	}
	
	if lastDot == -1 {
		service = servicePath
	} else {
		service = servicePath[lastDot+1:]
	}
	
	return service, method
}