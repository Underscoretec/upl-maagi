package domain

import (
	"errors"
	"fmt"
)

// Domain errors
var (
	ErrNotFound          = errors.New("resource not found")
	ErrAlreadyExists     = errors.New("resource already exists")
	ErrInvalidInput      = errors.New("invalid input")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
	ErrInternalError     = errors.New("internal error")
	ErrValidationFailed  = errors.New("validation failed")
	ErrBusinessRule      = errors.New("business rule violation")
	ErrConcurrencyConflict = errors.New("concurrency conflict")
)

// DomainError represents a domain-specific error
type DomainError struct {
	Type    string                 `json:"type"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
	Err     error                  `json:"-"`
}

func (e *DomainError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Type, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

func (e *DomainError) Unwrap() error {
	return e.Err
}

// NewDomainError creates a new domain error
func NewDomainError(errorType, message string) *DomainError {
	return &DomainError{
		Type:    errorType,
		Message: message,
		Details: make(map[string]interface{}),
	}
}

// WithDetails adds details to the domain error
func (e *DomainError) WithDetails(key string, value interface{}) *DomainError {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	e.Details[key] = value
	return e
}

// WithError wraps an underlying error
func (e *DomainError) WithError(err error) *DomainError {
	e.Err = err
	return e
}

// Validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Value   string `json:"value,omitempty"`
}

func (v *ValidationError) Error() string {
	return v.Message
}

// ValidationErrors represents multiple validation errors
type ValidationErrors struct {
	Errors []ValidationError `json:"errors"`
}

func (v *ValidationErrors) Error() string {
	if len(v.Errors) == 1 {
		return v.Errors[0].Message
	}
	return fmt.Sprintf("validation failed with %d errors", len(v.Errors))
}

func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
	}
}

// Authorization error types
const (
	AuthErrorTypeRBAC       = "rbac"
	AuthErrorTypePBAC       = "pbac"
	AuthErrorTypeOwnership  = "ownership"
	AuthErrorTypeTenantScope = "tenant_scope"
)

// Authorization error
type AuthorizationError struct {
	Type               string                 `json:"authorization_type"`
	RequiredPermission string                 `json:"required_permission"`
	UserRoles          []string               `json:"user_roles"`
	Reason             string                 `json:"reason"`
	AppliedPolicies    []string               `json:"applied_policies,omitempty"`
	Details            map[string]interface{} `json:"details,omitempty"`
}

func (e *AuthorizationError) Error() string {
	return fmt.Sprintf("authorization failed: %s", e.Reason)
}

func NewAuthorizationError(authType, requiredPermission string, userRoles []string, reason string) *AuthorizationError {
	return &AuthorizationError{
		Type:               authType,
		RequiredPermission: requiredPermission,
		UserRoles:          userRoles,
		Reason:             reason,
		Details:            make(map[string]interface{}),
	}
}

// NotFoundError represents a resource not found error
type NotFoundError struct {
	Resource string
	ID       string
}

func (e *NotFoundError) Error() string {
	if e.ID != "" {
		return fmt.Sprintf("%s not found: %s", e.Resource, e.ID)
	}
	return fmt.Sprintf("%s not found", e.Resource)
}

func NewNotFoundError(resource, id string) *NotFoundError {
	return &NotFoundError{
		Resource: resource,
		ID:       id,
	}
}

// IsNotFoundError checks if an error is a NotFoundError
func IsNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	var notFoundErr *NotFoundError
	return errors.As(err, &notFoundErr)
}

// BusinessLogicError represents a business rule violation
type BusinessLogicError struct {
	Code    string
	Message string
}

func (e *BusinessLogicError) Error() string {
	return e.Message
}

func NewBusinessLogicError(code, message string) *BusinessLogicError {
	return &BusinessLogicError{
		Code:    code,
		Message: message,
	}
}