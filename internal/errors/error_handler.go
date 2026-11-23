package errors

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// ErrorReporter defines the interface for error reporting
type ErrorReporter interface {
	Report(ctx context.Context, err *EnhancedError) error
}

// ErrorHandler provides centralized error handling
type ErrorHandler struct {
	reporter       ErrorReporter
	includeStack   bool
	includeDetails bool
	logger         Logger
}

// Logger defines the logging interface
type Logger interface {
	Error(msg string, fields ...interface{})
	Warn(msg string, fields ...interface{})
	Info(msg string, fields ...interface{})
	Debug(msg string, fields ...interface{})
}

// ErrorHandlerConfig represents configuration for error handling
type ErrorHandlerConfig struct {
	IncludeStackInResponse   bool
	IncludeDetailsInResponse bool
	EnableErrorReporting     bool
	Reporter                 ErrorReporter
	Logger                   Logger
}

// DefaultErrorHandlerConfig returns a default error handler configuration
func DefaultErrorHandlerConfig() *ErrorHandlerConfig {
	return &ErrorHandlerConfig{
		IncludeStackInResponse:   false,
		IncludeDetailsInResponse: true,
		EnableErrorReporting:     true,
		Reporter:                 nil,
		Logger:                   &defaultLogger{},
	}
}

// NewErrorHandler creates a new error handler
func NewErrorHandler(config *ErrorHandlerConfig) *ErrorHandler {
	if config == nil {
		config = DefaultErrorHandlerConfig()
	}

	return &ErrorHandler{
		reporter:       config.Reporter,
		includeStack:   config.IncludeStackInResponse,
		includeDetails: config.IncludeDetailsInResponse,
		logger:         config.Logger,
	}
}

// ErrorResponse represents the structure of error responses
type ErrorResponse struct {
	Error struct {
		Code          ErrorCode     `json:"code"`
		Message       string        `json:"message"`
		Details       string        `json:"details,omitempty"`
		Severity      ErrorSeverity `json:"severity,omitempty"`
		Category      ErrorCategory `json:"category,omitempty"`
		Retryable     bool          `json:"retryable"`
		CorrelationID string        `json:"correlation_id,omitempty"`
		Timestamp     time.Time     `json:"timestamp"`
		Stack         []StackFrame  `json:"stack,omitempty"`
	} `json:"error"`
	RequestID string `json:"request_id,omitempty"`
	TraceID   string `json:"trace_id,omitempty"`
}

// HandleError handles an enhanced error and sends appropriate response
func (h *ErrorHandler) HandleError(c *gin.Context, err error) {
	enhanced := h.ensureEnhancedError(err)

	// Add context information if not present
	if enhanced.Context == nil {
		enhanced.Context = h.extractContextFromGin(c)
	}

	// Report error if reporter is configured
	if h.reporter != nil {
		if reportErr := h.reporter.Report(c.Request.Context(), enhanced); reportErr != nil {
			h.logger.Error("Failed to report error", "report_error", reportErr, "original_error", enhanced)
		}
	}

	// Log error
	h.logError(enhanced)

	// Build response
	response := h.buildErrorResponse(enhanced, c)

	// Send response
	c.JSON(enhanced.HTTPStatus, response)
	c.Abort()
}

// ensureEnhancedError converts any error to an enhanced error
func (h *ErrorHandler) ensureEnhancedError(err error) *EnhancedError {
	if enhanced, ok := err.(*EnhancedError); ok {
		return enhanced
	}

	// Convert regular error to enhanced error
	return NewInternalError("An unexpected error occurred", err)
}

// extractContextFromGin extracts error context from Gin context
func (h *ErrorHandler) extractContextFromGin(c *gin.Context) *ErrorContext {
	ctx := NewErrorContext()

	// Extract user ID
	if userID, exists := c.Get("user_id"); exists {
		if uid, ok := userID.(string); ok {
			ctx.UserID = uid
		}
	}

	// Extract tenant ID
	if tenantID, exists := c.Get("tenant_id"); exists {
		if tid, ok := tenantID.(string); ok {
			ctx.TenantID = tid
		}
	}

	// Extract request ID
	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		ctx.RequestID = requestID
	}

	// Extract trace ID
	if traceID := c.GetHeader("X-Trace-ID"); traceID != "" {
		ctx.TraceID = traceID
	}

	// Extract operation from route
	if route := c.FullPath(); route != "" {
		ctx.Operation = c.Request.Method + " " + route
	}

	// Add request metadata
	ctx.Metadata = map[string]interface{}{
		"method":     c.Request.Method,
		"path":       c.Request.URL.Path,
		"user_agent": c.GetHeader("User-Agent"),
		"remote_ip":  c.ClientIP(),
	}

	return ctx
}

// buildErrorResponse builds the error response structure
func (h *ErrorHandler) buildErrorResponse(enhanced *EnhancedError, c *gin.Context) *ErrorResponse {
	response := &ErrorResponse{}

	// Basic error information
	response.Error.Code = enhanced.Code
	response.Error.Message = enhanced.Message
	response.Error.Retryable = enhanced.Retryable
	response.Error.Timestamp = enhanced.Timestamp

	// Include correlation ID if present
	if enhanced.CorrelationID != "" {
		response.Error.CorrelationID = enhanced.CorrelationID
	}

	// Include details if configured
	if h.includeDetails && enhanced.Details != "" {
		response.Error.Details = enhanced.Details
	}

	// Include severity and category in development/debugging
	if h.shouldIncludeDebugInfo(c) {
		response.Error.Severity = enhanced.Severity
		response.Error.Category = enhanced.Category
	}

	// Include stack trace if configured
	if h.includeStack && enhanced.Stack != nil {
		response.Error.Stack = enhanced.Stack
	}

	// Include request/trace IDs from context
	if enhanced.Context != nil {
		if enhanced.Context.RequestID != "" {
			response.RequestID = enhanced.Context.RequestID
		}
		if enhanced.Context.TraceID != "" {
			response.TraceID = enhanced.Context.TraceID
		}
	}

	return response
}

// shouldIncludeDebugInfo determines if debug information should be included
func (h *ErrorHandler) shouldIncludeDebugInfo(c *gin.Context) bool {
	// Include debug info in development or if explicitly requested
	if gin.Mode() == gin.DebugMode {
		return true
	}

	// Check for debug header
	return c.GetHeader("X-Debug") == "true"
}

// logError logs the error with appropriate level
func (h *ErrorHandler) logError(enhanced *EnhancedError) {
	fields := []interface{}{
		"code", enhanced.Code,
		"message", enhanced.Message,
		"severity", enhanced.Severity,
		"category", enhanced.Category,
		"retryable", enhanced.Retryable,
		"http_status", enhanced.HTTPStatus,
	}

	if enhanced.Context != nil {
		if enhanced.Context.UserID != "" {
			fields = append(fields, "user_id", enhanced.Context.UserID)
		}
		if enhanced.Context.TenantID != "" {
			fields = append(fields, "tenant_id", enhanced.Context.TenantID)
		}
		if enhanced.Context.Operation != "" {
			fields = append(fields, "operation", enhanced.Context.Operation)
		}
		if enhanced.Context.RequestID != "" {
			fields = append(fields, "request_id", enhanced.Context.RequestID)
		}
	}

	if enhanced.Cause != nil {
		fields = append(fields, "cause", enhanced.Cause.Error())
	}

	// Log based on severity
	switch enhanced.Severity {
	case SeverityCritical:
		h.logger.Error("Critical error occurred", fields...)
	case SeverityHigh:
		h.logger.Error("High severity error occurred", fields...)
	case SeverityMedium:
		h.logger.Warn("Medium severity error occurred", fields...)
	case SeverityLow:
		h.logger.Info("Low severity error occurred", fields...)
	default:
		h.logger.Error("Error occurred", fields...)
	}
}

// GlobalErrorMiddleware creates a global error handling middleware
func (h *ErrorHandler) GlobalErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				var err error
				switch v := recovered.(type) {
				case error:
					err = v
				case string:
					err = NewEnhancedError(ErrCodeInternal, "Panic occurred").
						WithDetails(v).
						WithCause(nil).
						WithHTTPStatus(500).
						WithStack().
						Build()
				default:
					err = NewInternalError("Unknown panic occurred", nil)
				}

				h.HandleError(c, err)
			}
		}()

		c.Next()

		// Handle any errors that were set but not handled
		if len(c.Errors) > 0 {
			// Get the last error (most recent)
			ginErr := c.Errors.Last()
			h.HandleError(c, ginErr.Err)
		}
	}
}

// ValidationErrorMiddleware creates middleware for handling validation errors
func (h *ErrorHandler) ValidationErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Check for validation errors in context
		if validationErrs, exists := c.Get("validation_errors"); exists {
			if errs, ok := validationErrs.([]error); ok && len(errs) > 0 {
				// Convert validation errors to enhanced error
				chain := NewErrorChain()
				for _, err := range errs {
					if enhanced, ok := err.(*EnhancedError); ok {
						chain.Add(enhanced)
					} else {
						chain.Add(NewValidationError("Validation failed", err.Error()))
					}
				}

				h.HandleError(c, chain.ToSingleError())
			}
		}
	}
}

// defaultLogger provides a default logger implementation
type defaultLogger struct{}

func (l *defaultLogger) Error(msg string, fields ...interface{}) {
	log.Printf("[ERROR] %s %v", msg, fields)
}

func (l *defaultLogger) Warn(msg string, fields ...interface{}) {
	log.Printf("[WARN] %s %v", msg, fields)
}

func (l *defaultLogger) Info(msg string, fields ...interface{}) {
	log.Printf("[INFO] %s %v", msg, fields)
}

func (l *defaultLogger) Debug(msg string, fields ...interface{}) {
	log.Printf("[DEBUG] %s %v", msg, fields)
}

// ErrorAggregator aggregates errors for batch operations
type ErrorAggregator struct {
	errors    []*EnhancedError
	threshold int
}

// NewErrorAggregator creates a new error aggregator
func NewErrorAggregator(threshold int) *ErrorAggregator {
	return &ErrorAggregator{
		errors:    make([]*EnhancedError, 0),
		threshold: threshold,
	}
}

// Add adds an error to the aggregator
func (ea *ErrorAggregator) Add(err *EnhancedError) {
	ea.errors = append(ea.errors, err)
}

// HasErrors returns true if there are any errors
func (ea *ErrorAggregator) HasErrors() bool {
	return len(ea.errors) > 0
}

// Count returns the number of errors
func (ea *ErrorAggregator) Count() int {
	return len(ea.errors)
}

// Errors returns all aggregated errors
func (ea *ErrorAggregator) Errors() []*EnhancedError {
	return ea.errors
}

// ShouldReport returns true if the error count exceeds the threshold
func (ea *ErrorAggregator) ShouldReport() bool {
	return len(ea.errors) >= ea.threshold
}

// ToSummaryError creates a summary error from aggregated errors
func (ea *ErrorAggregator) ToSummaryError() *EnhancedError {
	if len(ea.errors) == 0 {
		return nil
	}

	// Count errors by type
	errorCounts := make(map[ErrorCode]int)
	for _, err := range ea.errors {
		errorCounts[err.Code]++
	}

	// Build summary details
	details := "Error summary: "
	for code, count := range errorCounts {
		details += string(code) + "(" + string(rune(count)) + ") "
	}

	return NewEnhancedError(ErrCodeInternal, "Multiple errors occurred during batch operation").
		WithDetails(details).
		WithSeverity(getHighestSeverity(ea.errors)).
		WithStack().
		Build()
}

// CircuitBreaker represents a simple circuit breaker for error handling
type CircuitBreaker struct {
	threshold     int
	resetTimeout  time.Duration
	errorCount    int
	lastErrorTime time.Time
	state         CircuitState
}

// CircuitState represents the state of a circuit breaker
type CircuitState int

const (
	CircuitClosed CircuitState = iota
	CircuitOpen
	CircuitHalfOpen
)

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(threshold int, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		threshold:    threshold,
		resetTimeout: resetTimeout,
		state:        CircuitClosed,
	}
}

// Call executes a function with circuit breaker protection
func (cb *CircuitBreaker) Call(fn func() error) error {
	if cb.state == CircuitOpen {
		if time.Since(cb.lastErrorTime) > cb.resetTimeout {
			cb.state = CircuitHalfOpen
		} else {
			return NewEnhancedError(ErrCodeInternal, "Circuit breaker is open").
				WithDetails("Service is temporarily unavailable due to repeated failures").
				WithHTTPStatus(503).
				WithStack().
				Build()
		}
	}

	err := fn()

	if err != nil {
		cb.errorCount++
		cb.lastErrorTime = time.Now()

		if cb.errorCount >= cb.threshold {
			cb.state = CircuitOpen
		}

		return err
	}

	// Reset on success
	if cb.state == CircuitHalfOpen {
		cb.state = CircuitClosed
		cb.errorCount = 0
	}

	return nil
}

// RetryConfig represents configuration for retry logic
type RetryConfig struct {
	MaxAttempts  int
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Multiplier   float64
	Jitter       bool
}

// DefaultRetryConfig returns a default retry configuration
func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     5 * time.Second,
		Multiplier:   2.0,
		Jitter:       true,
	}
}

// Retry executes a function with retry logic for retryable errors
func Retry(config *RetryConfig, fn func() error) error {
	if config == nil {
		config = DefaultRetryConfig()
	}

	var lastErr error
	delay := config.InitialDelay

	for attempt := 0; attempt < config.MaxAttempts; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// Check if error is retryable
		if !IsRetryable(err) {
			return err
		}

		// Don't sleep after the last attempt
		if attempt < config.MaxAttempts-1 {
			if config.Jitter {
				// Add jitter to prevent thundering herd
				jitterDelay := time.Duration(float64(delay) * (0.5 + 0.5*float64(time.Now().UnixNano()%1000)/1000.0))
				time.Sleep(jitterDelay)
			} else {
				time.Sleep(delay)
			}

			// Calculate next delay
			delay = time.Duration(float64(delay) * config.Multiplier)
			if delay > config.MaxDelay {
				delay = config.MaxDelay
			}
		}
	}

	// Wrap the last error with retry information
	if enhanced, ok := lastErr.(*EnhancedError); ok {
		return NewEnhancedError(enhanced.Code, "Operation failed after retries").
			WithDetails(fmt.Sprintf("Failed after %d attempts. Last error: %s", config.MaxAttempts, enhanced.Message)).
			WithCause(enhanced).
			WithStack().
			Build()
	}

	return NewEnhancedError(ErrCodeInternal, "Operation failed after retries").
		WithDetails(fmt.Sprintf("Failed after %d attempts", config.MaxAttempts)).
		WithCause(lastErr).
		WithHTTPStatus(500).
		WithStack().
		Build()
}

// Timeout executes a function with a timeout
func Timeout(ctx context.Context, timeout time.Duration, fn func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- fn(ctx)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		if ctx.Err() == context.DeadlineExceeded {
			return NewTimeoutError("Operation timed out", timeout)
		}
		return NewInternalError("Operation cancelled", ctx.Err())
	}
}