package middleware

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"maagi/internal/shared/domain"
)

// MetricsInterceptor tracks gRPC metrics
type MetricsInterceptor struct {
	logger domain.Logger
	metrics *GRPCMetrics
}

// GRPCMetrics holds gRPC performance metrics
type GRPCMetrics struct {
	TotalRequests   int64
	SuccessCount    int64
	ErrorCount      int64
	TotalLatency    time.Duration
	MethodMetrics   map[string]*MethodMetrics
}

// MethodMetrics holds metrics for specific gRPC methods
type MethodMetrics struct {
	CallCount      int64
	ErrorCount     int64
	TotalLatency   time.Duration
	AverageLatency time.Duration
	MaxLatency     time.Duration
	MinLatency     time.Duration
}

// NewMetricsInterceptor creates a new metrics interceptor
func NewMetricsInterceptor(logger domain.Logger) *MetricsInterceptor {
	return &MetricsInterceptor{
		logger: logger,
		metrics: &GRPCMetrics{
			MethodMetrics: make(map[string]*MethodMetrics),
		},
	}
}

// UnaryServerInterceptor provides metrics for unary RPCs
func (m *MetricsInterceptor) UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()
		
		// Extract metadata for tracing
		md, _ := metadata.FromIncomingContext(ctx)
		requestID := md.Get("request-id")
		if len(requestID) == 0 {
			requestID = []string{domain.NewID().String()}
		}
		
		// Add request ID to context
		ctx = context.WithValue(ctx, "request-id", requestID[0])
		
		// Call the handler
		resp, err := handler(ctx, req)
		
		// Record metrics
		latency := time.Since(start)
		m.recordMetrics(info.FullMethod, latency, err)
		
		// Log the request
		m.logger.Info("gRPC request processed",
			domain.Field{Key: "method", Value: info.FullMethod},
			domain.Field{Key: "request_id", Value: requestID[0]},
			domain.Field{Key: "latency", Value: latency.String()},
			domain.Field{Key: "success", Value: err == nil},
		)
		
		return resp, err
	}
}

// StreamServerInterceptor provides metrics for streaming RPCs
func (m *MetricsInterceptor) StreamServerInterceptor() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		start := time.Now()
		
		// Extract metadata
		md, _ := metadata.FromIncomingContext(ss.Context())
		requestID := md.Get("request-id")
		if len(requestID) == 0 {
			requestID = []string{domain.NewID().String()}
		}
		
		// Call the handler
		err := handler(srv, ss)
		
		// Record metrics
		latency := time.Since(start)
		m.recordMetrics(info.FullMethod, latency, err)
		
		// Log the stream
		m.logger.Info("gRPC stream processed",
			domain.Field{Key: "method", Value: info.FullMethod},
			domain.Field{Key: "request_id", Value: requestID[0]},
			domain.Field{Key: "latency", Value: latency.String()},
			domain.Field{Key: "success", Value: err == nil},
		)
		
		return err
	}
}

// recordMetrics updates metrics for a method call
func (m *MetricsInterceptor) recordMetrics(method string, latency time.Duration, err error) {
	m.metrics.TotalRequests++
	m.metrics.TotalLatency += latency
	
	if err == nil {
		m.metrics.SuccessCount++
	} else {
		m.metrics.ErrorCount++
	}
	
	// Update method-specific metrics
	if _, exists := m.metrics.MethodMetrics[method]; !exists {
		m.metrics.MethodMetrics[method] = &MethodMetrics{
			MinLatency: latency,
			MaxLatency: latency,
		}
	}
	
	methodMetrics := m.metrics.MethodMetrics[method]
	methodMetrics.CallCount++
	methodMetrics.TotalLatency += latency
	methodMetrics.AverageLatency = methodMetrics.TotalLatency / time.Duration(methodMetrics.CallCount)
	
	if err != nil {
		methodMetrics.ErrorCount++
	}
	
	if latency < methodMetrics.MinLatency {
		methodMetrics.MinLatency = latency
	}
	if latency > methodMetrics.MaxLatency {
		methodMetrics.MaxLatency = latency
	}
}

// GetMetrics returns current metrics
func (m *MetricsInterceptor) GetMetrics() *GRPCMetrics {
	return m.metrics
}

// CircuitBreakerInterceptor implements circuit breaker pattern
type CircuitBreakerInterceptor struct {
	logger         domain.Logger
	maxFailures    int
	resetTimeout   time.Duration
	failureCount   int
	lastFailTime   time.Time
	state          CircuitState
}

// CircuitState represents the circuit breaker state
type CircuitState int

const (
	StateClosed CircuitState = iota
	StateOpen
	StateHalfOpen
)

// NewCircuitBreakerInterceptor creates a new circuit breaker interceptor
func NewCircuitBreakerInterceptor(logger domain.Logger, maxFailures int, resetTimeout time.Duration) *CircuitBreakerInterceptor {
	return &CircuitBreakerInterceptor{
		logger:       logger,
		maxFailures:  maxFailures,
		resetTimeout: resetTimeout,
		state:        StateClosed,
	}
}

// UnaryClientInterceptor provides circuit breaker for unary RPCs
func (cb *CircuitBreakerInterceptor) UnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		// Check circuit breaker state
		if !cb.canProceed() {
			cb.logger.Warn("Circuit breaker OPEN - request blocked",
				domain.Field{Key: "method", Value: method},
			)
			return status.Error(codes.Unavailable, "circuit breaker is open")
		}
		
		// Make the call
		err := invoker(ctx, method, req, reply, cc, opts...)
		
		// Update circuit breaker state
		cb.recordResult(err)
		
		return err
	}
}

// canProceed checks if a request can proceed
func (cb *CircuitBreakerInterceptor) canProceed() bool {
	switch cb.state {
	case StateClosed:
		return true
	case StateOpen:
		// Check if we should transition to half-open
		if time.Since(cb.lastFailTime) > cb.resetTimeout {
			cb.state = StateHalfOpen
			cb.logger.Info("Circuit breaker transitioning to HALF-OPEN")
			return true
		}
		return false
	case StateHalfOpen:
		return true
	}
	return false
}

// recordResult updates circuit breaker based on call result
func (cb *CircuitBreakerInterceptor) recordResult(err error) {
	if err == nil {
		// Success - reset on half-open, maintain on closed
		if cb.state == StateHalfOpen {
			cb.state = StateClosed
			cb.failureCount = 0
			cb.logger.Info("Circuit breaker CLOSED - service recovered")
		}
		return
	}
	
	// Failure - increment counter
	cb.failureCount++
	cb.lastFailTime = time.Now()
	
	// Check if we should open the circuit
	if cb.failureCount >= cb.maxFailures {
		if cb.state != StateOpen {
			cb.state = StateOpen
			cb.logger.Error("Circuit breaker OPEN - too many failures",
				domain.Field{Key: "failure_count", Value: cb.failureCount},
			)
		}
	}
}

// RateLimitInterceptor implements rate limiting
type RateLimitInterceptor struct {
	logger      domain.Logger
	maxRequests int
	window      time.Duration
	requests    []time.Time
}

// NewRateLimitInterceptor creates a new rate limit interceptor
func NewRateLimitInterceptor(logger domain.Logger, maxRequests int, window time.Duration) *RateLimitInterceptor {
	return &RateLimitInterceptor{
		logger:      logger,
		maxRequests: maxRequests,
		window:      window,
		requests:    make([]time.Time, 0),
	}
}

// UnaryServerInterceptor provides rate limiting for unary RPCs
func (rl *RateLimitInterceptor) UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Clean old requests
		now := time.Now()
		cutoff := now.Add(-rl.window)
		
		validRequests := make([]time.Time, 0)
		for _, t := range rl.requests {
			if t.After(cutoff) {
				validRequests = append(validRequests, t)
			}
		}
		rl.requests = validRequests
		
		// Check rate limit
		if len(rl.requests) >= rl.maxRequests {
			rl.logger.Warn("Rate limit exceeded",
				domain.Field{Key: "method", Value: info.FullMethod},
				domain.Field{Key: "limit", Value: rl.maxRequests},
			)
			return nil, status.Error(codes.ResourceExhausted, "rate limit exceeded")
		}
		
		// Record this request
		rl.requests = append(rl.requests, now)
		
		// Process the request
		return handler(ctx, req)
	}
}

// RetryInterceptor implements automatic retry logic
type RetryInterceptor struct {
	logger      domain.Logger
	maxRetries  int
	backoffBase time.Duration
}

// NewRetryInterceptor creates a new retry interceptor
func NewRetryInterceptor(logger domain.Logger, maxRetries int, backoffBase time.Duration) *RetryInterceptor {
	return &RetryInterceptor{
		logger:      logger,
		maxRetries:  maxRetries,
		backoffBase: backoffBase,
	}
}

// UnaryClientInterceptor provides retry logic for unary RPCs
func (r *RetryInterceptor) UnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		var lastErr error
		
		for attempt := 0; attempt <= r.maxRetries; attempt++ {
			if attempt > 0 {
				// Calculate backoff
				backoff := r.backoffBase * time.Duration(1<<uint(attempt-1))
				r.logger.Info("Retrying gRPC call",
					domain.Field{Key: "method", Value: method},
					domain.Field{Key: "attempt", Value: attempt},
					domain.Field{Key: "backoff", Value: backoff.String()},
				)
				time.Sleep(backoff)
			}
			
			// Make the call
			err := invoker(ctx, method, req, reply, cc, opts...)
			if err == nil {
				return nil
			}
			
			lastErr = err
			
			// Check if error is retryable
			if !r.isRetryable(err) {
				return err
			}
		}
		
		r.logger.Error("Max retries exceeded",
			domain.Field{Key: "method", Value: method},
			domain.Field{Key: "retries", Value: r.maxRetries},
			domain.Field{Key: "error", Value: lastErr.Error()},
		)
		
		return lastErr
	}
}

// isRetryable determines if an error should trigger a retry
func (r *RetryInterceptor) isRetryable(err error) bool {
	st, ok := status.FromError(err)
	if !ok {
		return false
	}
	
	switch st.Code() {
	case codes.Unavailable, codes.DeadlineExceeded, codes.ResourceExhausted:
		return true
	default:
		return false
	}
}