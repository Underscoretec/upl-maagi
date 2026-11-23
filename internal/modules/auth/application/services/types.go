package services

import (
	"context"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"

	"github.com/golang-jwt/jwt/v5"
)

// Shared types used across all auth services

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
	TenantID string `json:"tenant_id" validate:"omitempty,uuid"` // Optional — for multi-tenant user disambiguation
}

// TenantOption represents a tenant a user belongs to (returned in multi-tenant responses)
type TenantOption struct {
	TenantID     string `json:"tenant_id"`
	TenantName   string `json:"tenant_name"`
	UserRole     string `json:"user_role"`
	UserRoleSlug string `json:"user_role_slug"`
}

// MultiTenantError is returned when a user belongs to multiple tenants and must select one
type MultiTenantError struct {
	Tenants           []TenantOption `json:"tenants"`
	PreferredLanguage string         `json:"preferred_language,omitempty"`
}

func (e *MultiTenantError) Error() string {
	return "multiple_tenants_found"
}

// RegisterAgencyRequest moved to tenant module for agency onboarding

type RegisterUserRequest struct {
	Email           string    `json:"email" validate:"required,email"`
	Password        string    `json:"password" validate:"required,min=8"`
	FirstName       string    `json:"first_name" validate:"required"`
	LastName        string    `json:"last_name" validate:"required"`
	Phone           string    `json:"phone"`
	InitialRoleSlug string    `json:"initial_role_slug" validate:"required"`
	TenantID        domain.ID `json:"tenant_id" validate:"required"`
	RoleNames       []string  `json:"role_names,omitempty"`
}

type AuthResponse struct {
	User         *userDomain.User `json:"user"`
	AccessToken  string           `json:"access_token"`
	RefreshToken string           `json:"refresh_token"`
	ExpiresIn    int64            `json:"expires_in"`
}

// JWTClaims represents JWT token claims and implements jwt.Claims interface
type JWTClaims struct {
	UserID   string   `json:"user_id"`
	TenantID string   `json:"tenant_id"`
	Email    string   `json:"email"`
	Roles    []string `json:"roles"`
	Role     string   `json:"role"` // Primary role for backward compatibility
	jwt.RegisteredClaims
}

// EnhancedJWTClaims represents enhanced JWT claims with cross-tenant support
type EnhancedJWTClaims struct {
	UserID            string   `json:"user_id"`
	TenantID          string   `json:"tenant_id"`           // Backward-compatible active tenant (same as CurrentTenantID)
	PrimaryTenantID   string   `json:"primary_tenant_id"`   // User's home tenant (system tenant for system admins)
	CurrentTenantID   string   `json:"current_tenant_id"`   // Active tenant context
	TenantType        string   `json:"tenant_type"`         // "system" or "agency"
	IsSystemUser      bool     `json:"is_system_user"`      // True if user belongs to system tenant
	CrossTenantAccess []string `json:"cross_tenant_access,omitempty"` // List of tenant IDs with access
	Email             string   `json:"email"`
	Roles             []string `json:"roles"`
	Role              string   `json:"role"`    // Primary role
	UIProfile         string   `json:"ui_profile,omitempty"` // UI profile for frontend
	Permissions       []string `json:"permissions,omitempty"` // Flattened permissions
	jwt.RegisteredClaims
}

// TenantServiceInterface defines the interface for tenant operations
type TenantServiceInterface interface {
	CreateTenant(ctx context.Context, req interface{}) (interface{}, error)
	CompleteOnboardingStep(ctx context.Context, tenantID domain.ID, step string) error
}