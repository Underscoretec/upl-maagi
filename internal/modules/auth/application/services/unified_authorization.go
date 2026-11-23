package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/auth/application/interfaces"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// SystemTenantID is the well-known ID for the system tenant
const SystemTenantID = "00000000-0000-0000-0000-000000000001"

// AuthorizationRequest represents a request to check authorization
type AuthorizationRequest struct {
	UserID     domain.ID
	TenantID   domain.ID
	Resource   string
	Action     string
	ResourceID *domain.ID // Optional: specific resource instance
	Context    map[string]interface{}
	RequestPath   string
	RequestMethod string
}

// CacheKey returns a unique key for caching this request
func (r AuthorizationRequest) CacheKey() string {
	if r.ResourceID != nil {
		return fmt.Sprintf("%s:%s:%s:%s", r.UserID.String(), r.Resource, r.Action, r.ResourceID.String())
	}
	return fmt.Sprintf("%s:%s:%s", r.UserID.String(), r.Resource, r.Action)
}

// AuthorizationResult represents the result of an authorization check
type AuthorizationResult struct {
	Allowed    bool   `json:"allowed"`
	Reason     string `json:"reason"` // platform_admin, role_match, tenant_mismatch, no_permission, etc.
	DurationMs int64  `json:"duration_ms,omitempty"`
}

// CachedPermissions represents cached permission data for a user
type CachedPermissions struct {
	UserID          domain.ID
	TenantID        domain.ID
	Permissions     []FlatPermission `json:"permissions"`
	UIProfile       string           `json:"ui_profile"`
	RoleSlugs       []string         `json:"role_slugs"`
	IsPlatformAdmin bool             `json:"is_platform_admin"`
	ExpiresAt       time.Time        `json:"expires_at"`
}

// FlatPermission represents a flattened permission for caching
type FlatPermission struct {
	Resource string `json:"resource"`
	Action   string `json:"action"`
	Scope    string `json:"scope"`
}

// HasPermission checks if the cached permissions include the requested permission.
// Supports wildcard matching: resource "*" matches any resource, action "*" matches any action.
func (cp *CachedPermissions) HasPermission(resource, action string) bool {
	for _, perm := range cp.Permissions {
		resourceMatch := perm.Resource == resource || perm.Resource == "*"
		actionMatch := perm.Action == action || perm.Action == "*"
		if resourceMatch && actionMatch {
			return true
		}
	}
	return false
}

// PermissionCache defines the interface for permission caching
type PermissionCache interface {
	Get(ctx context.Context, userID string) (*CachedPermissions, error)
	Set(ctx context.Context, userID, tenantID string, perms *CachedPermissions) error
	InvalidateUser(ctx context.Context, userID string) error
	InvalidateAll(ctx context.Context) error
	InvalidateTenant(ctx context.Context, tenantID string) error
}

// TenantPolicyStore defines the interface for tenant policy overrides
type TenantPolicyStore interface {
	GetOverride(ctx context.Context, tenantID domain.ID, resource, action string) (*TenantPolicyOverride, error)
	ListOverrides(ctx context.Context, tenantID domain.ID) ([]*TenantPolicyOverride, error)
}

// TenantPolicyOverride represents a tenant-specific permission override
type TenantPolicyOverride struct {
	TenantID   domain.ID
	Resource   string
	Action     string
	Effect     string // "allow" or "deny"
	Conditions map[string]interface{}
	Priority   int
}

// AuthorizationAuditLog defines the interface for logging authorization decisions
type AuthorizationAuditLog interface {
	Log(ctx context.Context, req AuthorizationRequest, result *AuthorizationResult) error
}

// UnifiedAuthorizationService provides a single entry point for all authorization checks
type UnifiedAuthorizationService struct {
	userRepo       interfaces.UserRepository
	roleRepo       interfaces.RoleRepository
	cache          PermissionCache
	tenantPolicies TenantPolicyStore
	auditLog       AuthorizationAuditLog
	logger         domain.Logger
	cacheTTL       time.Duration
}

// NewUnifiedAuthorizationService creates a new unified authorization service
func NewUnifiedAuthorizationService(
	userRepo interfaces.UserRepository,
	roleRepo interfaces.RoleRepository,
	cache PermissionCache,
	tenantPolicies TenantPolicyStore,
	auditLog AuthorizationAuditLog,
	logger domain.Logger,
) *UnifiedAuthorizationService {
	return &UnifiedAuthorizationService{
		userRepo:       userRepo,
		roleRepo:       roleRepo,
		cache:          cache,
		tenantPolicies: tenantPolicies,
		auditLog:       auditLog,
		logger:         logger,
		cacheTTL:       15 * time.Minute, // Default TTL
	}
}

// SetCacheTTL sets the cache TTL
func (s *UnifiedAuthorizationService) SetCacheTTL(ttl time.Duration) {
	if ttl > 0 {
		s.cacheTTL = ttl
	}
}

// Authorize performs an authorization check with caching and audit logging
func (s *UnifiedAuthorizationService) Authorize(ctx context.Context, req AuthorizationRequest) (*AuthorizationResult, error) {
	startTime := time.Now()

	// 1. Check cache first
	if s.cache != nil {
		cached, err := s.cache.Get(ctx, req.UserID.String())
		if err == nil && cached != nil && cached.ExpiresAt.After(time.Now()) {
			result := s.evaluateCachedPermissions(cached, req)
			result.DurationMs = time.Since(startTime).Milliseconds()
			s.logDecision(ctx, req, result)
			return result, nil
		}
	}

	// 2. Load user and permissions from database
	user, err := s.userRepo.FindByID(ctx, req.UserID)
	if err != nil {
		result := &AuthorizationResult{Allowed: false, Reason: "user_not_found"}
		result.DurationMs = time.Since(startTime).Milliseconds()
		s.logDecision(ctx, req, result)
		return result, nil
	}

	if !user.IsActive() {
		result := &AuthorizationResult{Allowed: false, Reason: "user_inactive"}
		result.DurationMs = time.Since(startTime).Milliseconds()
		s.logDecision(ctx, req, result)
		return result, nil
	}

	// 3. Build and cache permissions
	cached := s.buildCachedPermissions(user)
	if s.cache != nil {
		// Use user's actual tenant ID for caching, not the request tenant ID
		if err := s.cache.Set(ctx, req.UserID.String(), user.TenantID.String(), cached); err != nil && s.logger != nil {
			s.logger.Warn("failed to cache permissions",
				domain.Field{Key: "user_id", Value: req.UserID},
				domain.Field{Key: "error", Value: err})
		}
	}

	// 4. Evaluate permissions
	result := s.evaluateCachedPermissions(cached, req)
	result.DurationMs = time.Since(startTime).Milliseconds()

	// 5. Log decision
	s.logDecision(ctx, req, result)

	return result, nil
}

// IsPlatformAdmin checks if a user is a platform administrator (system tenant)
func (s *UnifiedAuthorizationService) IsPlatformAdmin(ctx context.Context, userID domain.ID) (bool, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return false, err
	}

	return s.isPlatformAdminUser(user), nil
}

// GetUserPermissions returns all permissions for a user (from cache if available)
func (s *UnifiedAuthorizationService) GetUserPermissions(ctx context.Context, userID domain.ID) (*CachedPermissions, error) {
	// Check cache first
	if s.cache != nil {
		cached, err := s.cache.Get(ctx, userID.String())
		if err == nil && cached != nil && cached.ExpiresAt.After(time.Now()) {
			return cached, nil
		}
	}

	// Load from database
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	cached := s.buildCachedPermissions(user)

	// Cache for future use
	if s.cache != nil {
		if err := s.cache.Set(ctx, userID.String(), user.TenantID.String(), cached); err != nil && s.logger != nil {
			s.logger.Warn("failed to cache permissions",
				domain.Field{Key: "user_id", Value: userID},
				domain.Field{Key: "error", Value: err})
		}
	}

	return cached, nil
}

// BatchCheckPermissions checks multiple permissions at once
func (s *UnifiedAuthorizationService) BatchCheckPermissions(ctx context.Context, userID domain.ID, checks []struct{ Resource, Action string }) (map[string]bool, error) {
	// Get cached permissions
	cached, err := s.GetUserPermissions(ctx, userID)
	if err != nil {
		return nil, err
	}

	results := make(map[string]bool)
	for _, check := range checks {
		key := fmt.Sprintf("%s:%s", check.Resource, check.Action)

		// Platform admin gets all permissions
		if cached.IsPlatformAdmin {
			results[key] = true
			continue
		}

		results[key] = cached.HasPermission(check.Resource, check.Action)
	}

	return results, nil
}

// buildCachedPermissions builds a CachedPermissions struct from a user
func (s *UnifiedAuthorizationService) buildCachedPermissions(user *userDomain.User) *CachedPermissions {
	isPlatformAdmin := s.isPlatformAdminUser(user)

	// Collect all permissions from user's roles
	var permissions []FlatPermission
	var roleSlugs []string

	for _, role := range user.Roles {
		roleSlugs = append(roleSlugs, role.Slug)
		for _, perm := range role.Permissions {
			permissions = append(permissions, FlatPermission{
				Resource: perm.Resource,
				Action:   perm.Action,
				Scope:    perm.Scope,
			})
		}
	}

	return &CachedPermissions{
		UserID:          user.GetID(),
		TenantID:        user.TenantID,
		Permissions:     permissions,
		UIProfile:       user.GetUIProfile(),
		RoleSlugs:       roleSlugs,
		IsPlatformAdmin: isPlatformAdmin,
		ExpiresAt:       time.Now().Add(s.cacheTTL),
	}
}

// evaluateCachedPermissions evaluates permissions from cache
func (s *UnifiedAuthorizationService) evaluateCachedPermissions(cached *CachedPermissions, req AuthorizationRequest) *AuthorizationResult {
	// 1. Platform admin check (cross-tenant access)
	if cached.IsPlatformAdmin {
		return &AuthorizationResult{Allowed: true, Reason: "platform_admin"}
	}

	// 2. Check tenant policy override (if available)
	if s.tenantPolicies != nil {
		override, err := s.tenantPolicies.GetOverride(context.Background(), req.TenantID, req.Resource, req.Action)
		if err == nil && override != nil {
			if override.Effect == "deny" {
				return &AuthorizationResult{Allowed: false, Reason: "tenant_policy_deny"}
			}
			if override.Effect == "allow" {
				return &AuthorizationResult{Allowed: true, Reason: "tenant_policy_allow"}
			}
		}
	}

	// 3. Tenant isolation check (non-platform admins must match tenant)
	if !req.TenantID.IsEmpty() && !cached.TenantID.IsEmpty() {
		if cached.TenantID != req.TenantID {
			return &AuthorizationResult{Allowed: false, Reason: "tenant_mismatch"}
		}
	}

	// 4. Standard RBAC evaluation
	if cached.HasPermission(req.Resource, req.Action) {
		return &AuthorizationResult{Allowed: true, Reason: "role_permission"}
	}

	return &AuthorizationResult{Allowed: false, Reason: "no_permission"}
}

// isPlatformAdminUser checks if a user is a platform admin
// Platform admins belong to the system tenant and have cross-tenant access
func (s *UnifiedAuthorizationService) isPlatformAdminUser(user *userDomain.User) bool {
	// Check if user belongs to system tenant
	if user.TenantID.String() != SystemTenantID {
		return false
	}

	// Check if user has platform admin role
	// Recognized admin role slugs (all synonymous):
	// - platform_admin, platform_administrator
	// - system_admin, system_administrator
	for _, role := range user.Roles {
		switch role.Slug {
		case "platform_admin", "platform_administrator", "system_admin", "system_administrator":
			return true
		}
		// Also check UI profile for ADMIN_DASHBOARD
		if role.UIProfile == "ADMIN_DASHBOARD" {
			return true
		}
	}

	return false
}

// logDecision logs an authorization decision
func (s *UnifiedAuthorizationService) logDecision(ctx context.Context, req AuthorizationRequest, result *AuthorizationResult) {
	if s.auditLog != nil {
		if err := s.auditLog.Log(ctx, req, result); err != nil && s.logger != nil {
			s.logger.Warn("failed to log authorization decision",
				domain.Field{Key: "error", Value: err})
		}
	}

	if s.logger != nil {
		s.logger.Debug("authorization decision",
			domain.Field{Key: "user_id", Value: req.UserID},
			domain.Field{Key: "tenant_id", Value: req.TenantID},
			domain.Field{Key: "resource", Value: req.Resource},
			domain.Field{Key: "action", Value: req.Action},
			domain.Field{Key: "allowed", Value: result.Allowed},
			domain.Field{Key: "reason", Value: result.Reason},
			domain.Field{Key: "duration_ms", Value: result.DurationMs},
		)
	}
}

// InvalidateUserCache invalidates the cache for a specific user
func (s *UnifiedAuthorizationService) InvalidateUserCache(ctx context.Context, userID string) error {
	if s.cache == nil {
		return nil
	}
	return s.cache.InvalidateUser(ctx, userID)
}

// InvalidateTenantCache invalidates the cache for all users in a tenant
func (s *UnifiedAuthorizationService) InvalidateTenantCache(ctx context.Context, tenantID string) error {
	if s.cache == nil {
		return nil
	}
	return s.cache.InvalidateTenant(ctx, tenantID)
}
