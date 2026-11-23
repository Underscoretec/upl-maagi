package presentation

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"maagi/internal/shared/domain"
)

// Context keys for storing values in context
type contextKey string

const (
	TenantIDKey  contextKey = "tenant_id"
	UserIDKey    contextKey = "user_id"
	OwnerIDKey   contextKey = "owner_id"
	UserRolesKey contextKey = "user_roles"
)

// GetTenantID retrieves tenant ID from context
func GetTenantID(ctx context.Context) (uuid.UUID, error) {
	value := ctx.Value(TenantIDKey)
	if value == nil {
		return uuid.Nil, errors.New("tenant ID not found in context")
	}

	switch v := value.(type) {
	case uuid.UUID:
		return v, nil
	case string:
		return uuid.Parse(v)
	default:
		return uuid.Nil, errors.New("invalid tenant ID format in context")
	}
}

// GetUserID retrieves user ID from context
func GetUserID(ctx context.Context) (uuid.UUID, error) {
	value := ctx.Value(UserIDKey)
	if value == nil {
		return uuid.Nil, errors.New("user ID not found in context")
	}

	switch v := value.(type) {
	case uuid.UUID:
		return v, nil
	case string:
		return uuid.Parse(v)
	default:
		return uuid.Nil, errors.New("invalid user ID format in context")
	}
}

// GetOwnerID retrieves owner ID from context (may be nil)
func GetOwnerID(ctx context.Context) *uuid.UUID {
	value := ctx.Value(OwnerIDKey)
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case uuid.UUID:
		return &v
	case string:
		if parsed, err := uuid.Parse(v); err == nil {
			return &parsed
		}
	}
	
	return nil
}

// GetUserRoles retrieves user roles from context
func GetUserRoles(ctx context.Context) []string {
	value := ctx.Value(UserRolesKey)
	if value == nil {
		return []string{}
	}

	if roles, ok := value.([]string); ok {
		return roles
	}

	return []string{}
}

// HasRole checks if the user has a specific role
func HasRole(ctx context.Context, role string) bool {
	roles := GetUserRoles(ctx)
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}

// ParseIDFromContext extracts a domain.ID from a Gin context value that may be
// either a domain.ID (set by auth module middleware) or a string (set by shared
// middleware). Use this instead of direct type assertions to avoid panics.
func ParseIDFromContext(val interface{}) (domain.ID, error) {
	if val == nil {
		return domain.ID{}, fmt.Errorf("nil id value")
	}
	switch v := val.(type) {
	case domain.ID:
		return v, nil
	case *domain.ID:
		if v == nil {
			return domain.ID{}, fmt.Errorf("nil id pointer")
		}
		return *v, nil
	case string:
		return domain.ParseID(v)
	default:
		return domain.ID{}, fmt.Errorf("unsupported id type: %T", val)
	}
}

// HasAnyRole checks if the user has any of the specified roles
func HasAnyRole(ctx context.Context, roles ...string) bool {
	userRoles := GetUserRoles(ctx)
	for _, userRole := range userRoles {
		for _, role := range roles {
			if userRole == role {
				return true
			}
		}
	}
	return false
}