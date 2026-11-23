package errors

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"time"
)

// ErrorCode represents a structured error code
type ErrorCode string

const (
	// System errors
	ErrCodeInternal      ErrorCode = "INTERNAL_ERROR"
	ErrCodeValidation    ErrorCode = "VALIDATION_ERROR"
	ErrCodeAuthentication ErrorCode = "AUTHENTICATION_ERROR"
	ErrCodeAuthorization ErrorCode = "AUTHORIZATION_ERROR"
	ErrCodeNotFound      ErrorCode = "NOT_FOUND"
	ErrCodeConflict      ErrorCode = "CONFLICT_ERROR"
	ErrCodeRateLimit     ErrorCode = "RATE_LIMIT_ERROR"

	// Business logic errors
	ErrCodeBusinessRule  ErrorCode = "BUSINESS_RULE_ERROR"
	ErrCodeDuplicateEntity ErrorCode = "DUPLICATE_ENTITY"
	ErrCodeInvalidState  ErrorCode = "INVALID_STATE"

	// Infrastructure errors
	ErrCodeDatabase      ErrorCode = "DATABASE_ERROR"
	ErrCodeNetwork       ErrorCode = "NETWORK_ERROR"
	ErrCodeExternal      ErrorCode = "EXTERNAL_SERVICE_ERROR"
	ErrCodeTimeout       ErrorCode = "TIMEOUT_ERROR"
)

// ErrorSeverity represents the severity of an error
type ErrorSeverity string

const (
	SeverityLow      ErrorSeverity = "LOW"
	SeverityMedium   ErrorSeverity = "MEDIUM"
	SeverityHigh     ErrorSeverity = "HIGH"
	SeverityCritical ErrorSeverity = "CRITICAL"
)

// ErrorCategory represents the category of an error
type ErrorCategory string

const (
	CategoryClient       ErrorCategory = "CLIENT"
	CategoryServer       ErrorCategory = "SERVER"
	CategoryNetwork      ErrorCategory = "NETWORK"
	CategoryBusiness     ErrorCategory = "BUSINESS"
	CategoryInfrastructure ErrorCategory = "INFRASTRUCTURE"
)

// StackFrame represents a stack frame
type StackFrame struct {
	Function string `json:"function"`
	File     string `json:"file"`
	Line     int    `json:"line"`
}

// ErrorContext represents contextual information for an error
type ErrorContext struct {
	UserID      string                 `json:"user_id,omitempty"`
	TenantID    string                 `json:"tenant_id,omitempty"`
	RequestID   string                 `json:"request_id,omitempty"`
	TraceID     string                 `json:"trace_id,omitempty"`
	Operation   string                 `json:"operation,omitempty"`
	Component   string                 `json:"component,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Timestamp   time.Time              `json:"timestamp"`
}

// EnhancedError represents an enhanced error with structured information
type EnhancedError struct {
	Code         ErrorCode      `json:"code"`
	Message      string         `json:"message"`
	Details      string         `json:"details,omitempty"`
	Severity     ErrorSeverity  `json:"severity"`
	Category     ErrorCategory  `json:"category"`
	Context      *ErrorContext  `json:"context,omitempty"`
	Stack        []StackFrame   `json:"stack,omitempty"`
	Cause        error          `json:"cause,omitempty"`
	Retryable    bool           `json:"retryable"`
	HTTPStatus   int            `json:"http_status"`
	Timestamp    time.Time      `json:"timestamp"`
	CorrelationID string        `json:"correlation_id,omitempty"`
}

// Error implements the error interface
func (e *EnhancedError) Error() string {
	if e.Context != nil && e.Context.Operation != "" {
		return fmt.Sprintf("[%s] %s: %s (operation: %s)", e.Code, e.Message, e.Details, e.Context.Operation)
	}
	return fmt.Sprintf("[%s] %s: %s", e.Code, e.Message, e.Details)
}

// Unwrap implements the errors.Unwrap interface
func (e *EnhancedError) Unwrap() error {
	return e.Cause
}

// Is implements the errors.Is interface
func (e *EnhancedError) Is(target error) bool {
	if target == nil {
		return false
	}

	if enhanced, ok := target.(*EnhancedError); ok {
		return e.Code == enhanced.Code
	}

	return false
}

// As implements the errors.As interface
func (e *EnhancedError) As(target interface{}) bool {
	if enhanced, ok := target.(**EnhancedError); ok {
		*enhanced = e
		return true
	}
	return false
}

// MarshalJSON implements json.Marshaler
func (e *EnhancedError) MarshalJSON() ([]byte, error) {
	type errorAlias EnhancedError
	alias := (*errorAlias)(e)

	// Convert cause to string to avoid JSON marshaling issues
	result := struct {
		*errorAlias
		CauseMessage string `json:"cause_message,omitempty"`
	}{
		errorAlias: alias,
	}

	if e.Cause != nil {
		result.CauseMessage = e.Cause.Error()
	}

	return json.Marshal(result)
}

// EnhancedErrorBuilder helps build enhanced errors
type EnhancedErrorBuilder struct {
	error *EnhancedError
}

// NewEnhancedError creates a new enhanced error builder
func NewEnhancedError(code ErrorCode, message string) *EnhancedErrorBuilder {
	return &EnhancedErrorBuilder{
		error: &EnhancedError{
			Code:       code,
			Message:    message,
			Timestamp:  time.Now().UTC(),
			Retryable:  false,
			HTTPStatus: 500, // Default to internal server error
		},
	}
}

// WithDetails adds details to the error
func (b *EnhancedErrorBuilder) WithDetails(details string) *EnhancedErrorBuilder {
	b.error.Details = details
	return b
}

// WithSeverity sets the severity of the error
func (b *EnhancedErrorBuilder) WithSeverity(severity ErrorSeverity) *EnhancedErrorBuilder {
	b.error.Severity = severity
	return b
}

// WithCategory sets the category of the error
func (b *EnhancedErrorBuilder) WithCategory(category ErrorCategory) *EnhancedErrorBuilder {
	b.error.Category = category
	return b
}

// WithContext adds context to the error
func (b *EnhancedErrorBuilder) WithContext(ctx *ErrorContext) *EnhancedErrorBuilder {
	b.error.Context = ctx
	return b
}

// WithCause sets the underlying cause
func (b *EnhancedErrorBuilder) WithCause(cause error) *EnhancedErrorBuilder {
	b.error.Cause = cause
	return b
}

// WithStack captures the current stack trace
func (b *EnhancedErrorBuilder) WithStack() *EnhancedErrorBuilder {
	b.error.Stack = captureStack()
	return b
}

// WithRetryable marks the error as retryable
func (b *EnhancedErrorBuilder) WithRetryable(retryable bool) *EnhancedErrorBuilder {
	b.error.Retryable = retryable
	return b
}

// WithHTTPStatus sets the HTTP status code
func (b *EnhancedErrorBuilder) WithHTTPStatus(status int) *EnhancedErrorBuilder {
	b.error.HTTPStatus = status
	return b
}

// WithCorrelationID sets the correlation ID
func (b *EnhancedErrorBuilder) WithCorrelationID(id string) *EnhancedErrorBuilder {
	b.error.CorrelationID = id
	return b
}

// Build returns the enhanced error
func (b *EnhancedErrorBuilder) Build() *EnhancedError {
	// Set default values based on code if not already set
	if b.error.Severity == "" {
		b.error.Severity = getDefaultSeverity(b.error.Code)
	}

	if b.error.Category == "" {
		b.error.Category = getDefaultCategory(b.error.Code)
	}

	return b.error
}

// captureStack captures the current stack trace
func captureStack() []StackFrame {
	const depth = 32
	var pcs [depth]uintptr
	n := runtime.Callers(3, pcs[:]) // Skip captureStack, WithStack, and the immediate caller

	frames := make([]StackFrame, 0, n)
	for i := 0; i < n; i++ {
		pc := pcs[i]
		fn := runtime.FuncForPC(pc)
		if fn == nil {
			continue
		}

		file, line := fn.FileLine(pc)
		frames = append(frames, StackFrame{
			Function: fn.Name(),
			File:     file,
			Line:     line,
		})
	}

	return frames
}

// getDefaultSeverity returns the default severity for an error code
func getDefaultSeverity(code ErrorCode) ErrorSeverity {
	switch code {
	case ErrCodeInternal:
		return SeverityCritical
	case ErrCodeDatabase, ErrCodeNetwork, ErrCodeExternal:
		return SeverityHigh
	case ErrCodeAuthentication, ErrCodeAuthorization:
		return SeverityMedium
	case ErrCodeValidation, ErrCodeNotFound, ErrCodeConflict:
		return SeverityLow
	default:
		return SeverityMedium
	}
}

// getDefaultCategory returns the default category for an error code
func getDefaultCategory(code ErrorCode) ErrorCategory {
	switch code {
	case ErrCodeValidation, ErrCodeAuthentication, ErrCodeAuthorization, ErrCodeNotFound, ErrCodeConflict:
		return CategoryClient
	case ErrCodeBusinessRule, ErrCodeDuplicateEntity, ErrCodeInvalidState:
		return CategoryBusiness
	case ErrCodeDatabase, ErrCodeNetwork, ErrCodeExternal:
		return CategoryInfrastructure
	default:
		return CategoryServer
	}
}

// Predefined error constructors

// NewValidationError creates a validation error
func NewValidationError(message, details string) *EnhancedError {
	return NewEnhancedError(ErrCodeValidation, message).
		WithDetails(details).
		WithHTTPStatus(400).
		WithStack().
		Build()
}

// NewAuthenticationError creates an authentication error
func NewAuthenticationError(message string) *EnhancedError {
	return NewEnhancedError(ErrCodeAuthentication, message).
		WithHTTPStatus(401).
		WithStack().
		Build()
}

// NewAuthorizationError creates an authorization error
func NewAuthorizationError(message string) *EnhancedError {
	return NewEnhancedError(ErrCodeAuthorization, message).
		WithHTTPStatus(403).
		WithStack().
		Build()
}

// NewNotFoundError creates a not found error
func NewNotFoundError(resource, identifier string) *EnhancedError {
	return NewEnhancedError(ErrCodeNotFound, fmt.Sprintf("%s not found", resource)).
		WithDetails(fmt.Sprintf("No %s found with identifier: %s", resource, identifier)).
		WithHTTPStatus(404).
		WithStack().
		Build()
}

// NewConflictError creates a conflict error
func NewConflictError(message, details string) *EnhancedError {
	return NewEnhancedError(ErrCodeConflict, message).
		WithDetails(details).
		WithHTTPStatus(409).
		WithStack().
		Build()
}

// NewInternalError creates an internal server error
func NewInternalError(message string, cause error) *EnhancedError {
	return NewEnhancedError(ErrCodeInternal, message).
		WithCause(cause).
		WithHTTPStatus(500).
		WithStack().
		Build()
}

// NewDatabaseError creates a database error
func NewDatabaseError(message string, cause error) *EnhancedError {
	return NewEnhancedError(ErrCodeDatabase, message).
		WithCause(cause).
		WithHTTPStatus(500).
		WithRetryable(true).
		WithStack().
		Build()
}

// NewNetworkError creates a network error
func NewNetworkError(message string, cause error) *EnhancedError {
	return NewEnhancedError(ErrCodeNetwork, message).
		WithCause(cause).
		WithHTTPStatus(503).
		WithRetryable(true).
		WithStack().
		Build()
}

// NewTimeoutError creates a timeout error
func NewTimeoutError(operation string, timeout time.Duration) *EnhancedError {
	return NewEnhancedError(ErrCodeTimeout, "Operation timed out").
		WithDetails(fmt.Sprintf("Operation '%s' exceeded timeout of %v", operation, timeout)).
		WithHTTPStatus(504).
		WithRetryable(true).
		WithStack().
		Build()
}

// NewRateLimitError creates a rate limit error
func NewRateLimitError(message string) *EnhancedError {
	return NewEnhancedError(ErrCodeRateLimit, message).
		WithHTTPStatus(429).
		WithRetryable(true).
		WithStack().
		Build()
}

// NewBusinessRuleError creates a business rule error
func NewBusinessRuleError(rule, details string) *EnhancedError {
	return NewEnhancedError(ErrCodeBusinessRule, fmt.Sprintf("Business rule violation: %s", rule)).
		WithDetails(details).
		WithHTTPStatus(422).
		WithStack().
		Build()
}

// Context helper functions

// NewErrorContext creates a new error context
func NewErrorContext() *ErrorContext {
	return &ErrorContext{
		Timestamp: time.Now().UTC(),
		Metadata:  make(map[string]interface{}),
	}
}

// ExtractContextFromGin extracts error context from a Gin context
func ExtractContextFromGinContext(c interface{}) *ErrorContext {
	ctx := NewErrorContext()

	// This would be implemented with actual Gin context extraction
	// For now, returning basic context
	return ctx
}

// ExtractContextFromContext extracts error context from a Go context
func ExtractContextFromContext(ctx context.Context) *ErrorContext {
	errorCtx := NewErrorContext()

	// Extract common values from context
	if userID := ctx.Value("user_id"); userID != nil {
		if uid, ok := userID.(string); ok {
			errorCtx.UserID = uid
		}
	}

	if tenantID := ctx.Value("tenant_id"); tenantID != nil {
		if tid, ok := tenantID.(string); ok {
			errorCtx.TenantID = tid
		}
	}

	if requestID := ctx.Value("request_id"); requestID != nil {
		if rid, ok := requestID.(string); ok {
			errorCtx.RequestID = rid
		}
	}

	if traceID := ctx.Value("trace_id"); traceID != nil {
		if tid, ok := traceID.(string); ok {
			errorCtx.TraceID = tid
		}
	}

	return errorCtx
}

// Error wrapping and chain utilities

// WrapWithEnhanced wraps an existing error with enhanced error information
func WrapWithEnhanced(err error, code ErrorCode, message string) *EnhancedError {
	if err == nil {
		return nil
	}

	// If it's already an enhanced error, update it
	if enhanced, ok := err.(*EnhancedError); ok {
		return &EnhancedError{
			Code:          code,
			Message:       message,
			Details:       enhanced.Message, // Original message becomes details
			Severity:      enhanced.Severity,
			Category:      enhanced.Category,
			Context:       enhanced.Context,
			Stack:         enhanced.Stack,
			Cause:         enhanced,
			Retryable:     enhanced.Retryable,
			HTTPStatus:    enhanced.HTTPStatus,
			Timestamp:     time.Now().UTC(),
			CorrelationID: enhanced.CorrelationID,
		}
	}

	return NewEnhancedError(code, message).
		WithCause(err).
		WithStack().
		Build()
}

// IsRetryable checks if an error is retryable
func IsRetryable(err error) bool {
	if enhanced, ok := err.(*EnhancedError); ok {
		return enhanced.Retryable
	}
	return false
}

// GetHTTPStatus extracts HTTP status from an error
func GetHTTPStatus(err error) int {
	if enhanced, ok := err.(*EnhancedError); ok {
		return enhanced.HTTPStatus
	}
	return 500 // Default to internal server error
}

// GetErrorCode extracts error code from an error
func GetErrorCode(err error) ErrorCode {
	if enhanced, ok := err.(*EnhancedError); ok {
		return enhanced.Code
	}
	return ErrCodeInternal
}

// GetSeverity extracts severity from an error
func GetSeverity(err error) ErrorSeverity {
	if enhanced, ok := err.(*EnhancedError); ok {
		return enhanced.Severity
	}
	return SeverityMedium
}

// ErrorChain represents a chain of errors
type ErrorChain struct {
	errors []*EnhancedError
}

// NewErrorChain creates a new error chain
func NewErrorChain() *ErrorChain {
	return &ErrorChain{
		errors: make([]*EnhancedError, 0),
	}
}

// Add adds an error to the chain
func (ec *ErrorChain) Add(err *EnhancedError) *ErrorChain {
	ec.errors = append(ec.errors, err)
	return ec
}

// HasErrors returns true if the chain has errors
func (ec *ErrorChain) HasErrors() bool {
	return len(ec.errors) > 0
}

// Errors returns all errors in the chain
func (ec *ErrorChain) Errors() []*EnhancedError {
	return ec.errors
}

// First returns the first error in the chain
func (ec *ErrorChain) First() *EnhancedError {
	if len(ec.errors) > 0 {
		return ec.errors[0]
	}
	return nil
}

// Last returns the last error in the chain
func (ec *ErrorChain) Last() *EnhancedError {
	if len(ec.errors) > 0 {
		return ec.errors[len(ec.errors)-1]
	}
	return nil
}

// Error implements the error interface for ErrorChain
func (ec *ErrorChain) Error() string {
	if len(ec.errors) == 0 {
		return "no errors"
	}

	if len(ec.errors) == 1 {
		return ec.errors[0].Error()
	}

	return fmt.Sprintf("multiple errors: %s (and %d more)", ec.errors[0].Error(), len(ec.errors)-1)
}

// ToSingleError converts the error chain to a single enhanced error
func (ec *ErrorChain) ToSingleError() *EnhancedError {
	if len(ec.errors) == 0 {
		return nil
	}

	if len(ec.errors) == 1 {
		return ec.errors[0]
	}

	// Combine multiple errors into one
	first := ec.errors[0]
	return NewEnhancedError(first.Code, "Multiple errors occurred").
		WithDetails(fmt.Sprintf("First error: %s (total: %d errors)", first.Message, len(ec.errors))).
		WithSeverity(getHighestSeverity(ec.errors)).
		WithCategory(first.Category).
		WithContext(first.Context).
		WithStack().
		Build()
}

// getHighestSeverity returns the highest severity from a list of errors
func getHighestSeverity(errors []*EnhancedError) ErrorSeverity {
	highest := SeverityLow

	for _, err := range errors {
		switch err.Severity {
		case SeverityCritical:
			return SeverityCritical
		case SeverityHigh:
			if highest != SeverityCritical {
				highest = SeverityHigh
			}
		case SeverityMedium:
			if highest != SeverityCritical && highest != SeverityHigh {
				highest = SeverityMedium
			}
		}
	}

	return highest
}