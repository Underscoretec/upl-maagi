package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"maagi/internal/modules/auth/application/services"
	"maagi/internal/shared/authz"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// rolesFromContext extracts the caller's role slugs set by RequireAuth. Returns
// nil when absent or of an unexpected type — the shadow simply observes an empty
// role set in that case.
func rolesFromContext(c *gin.Context) []string {
	if v, ok := c.Get("roles"); ok {
		if roles, ok := v.([]string); ok {
			return roles
		}
	}
	return nil
}

// tenantIDFromContext extracts the request tenant set by RequireAuth. Returns ""
// when absent, which the shadow maps to the global domain.
func tenantIDFromContext(c *gin.Context) string {
	if v, ok := c.Get("tenant_id"); ok {
		switch t := v.(type) {
		case domain.ID:
			return t.String()
		case string:
			return t
		}
	}
	return ""
}

// resourceAuthorizer is the permission-decision port the middleware needs.
// *services.AuthorizationService satisfies it; declaring it as an interface lets the
// middleware's enforcement be unit-tested with a fake authorizer.
type resourceAuthorizer interface {
	CanAccessResource(ctx context.Context, userID domain.ID, resource string, action string) (bool, error)
	CanAccessTenant(ctx context.Context, userID domain.ID, tenantID domain.ID) (bool, error)
	IsAgencyAdmin(ctx context.Context, userID domain.ID) (bool, error)
}

type AuthMiddleware struct {
	authService  *services.AuthService
	authzService resourceAuthorizer
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func NewAuthMiddleware(authService *services.AuthService, authzService *services.AuthorizationService) *AuthMiddleware {
	return &AuthMiddleware{
		authService:  authService,
		authzService: authzService,
	}
}

func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "unauthorized",
				Message: "Authorization header required",
			})
			c.Abort()
			return
		}

		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "invalid_token_format",
				Message: "Authorization header must be 'Bearer <token>'",
			})
			c.Abort()
			return
		}

		token := tokenParts[1]
		claims, err := m.authService.ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "invalid_token",
				Message: "Invalid or expired token",
			})
			c.Abort()
			return
		}

		// Debug logging for JWT claims
		fmt.Printf("DEBUG AUTH: JWT Claims - UserID: %s, Roles: %v, Role: %s\n", claims.UserID, claims.Roles, claims.Role)

		// Parse string IDs to domain.ID for type-safe handler access
		userID, err := domain.ParseID(claims.UserID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "invalid_user_id",
				Message: "Invalid user ID in token",
			})
			c.Abort()
			return
		}

		tenantID, err := domain.ParseID(claims.TenantID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "invalid_tenant_id",
				Message: "Invalid tenant ID in token",
			})
			c.Abort()
			return
		}

		c.Set("user_id", userID)
		c.Set("tenant_id", tenantID)
		c.Set("email", claims.Email)
		c.Set("roles", claims.Roles)
		// For backward compatibility, set primary role
		var primaryRole string
		if len(claims.Roles) > 0 {
			primaryRole = claims.Roles[0]
			c.Set("role", primaryRole)
		} else {
			primaryRole = claims.Role
			c.Set("role", primaryRole)
		}

		// Inject tenant context into context.Context for RLS enforcement.
		// GORM callbacks read these values to set PostgreSQL session variables.
		ctx := c.Request.Context()
		ctx = database.ContextWithTenant(ctx, tenantID.String())
		ctx = database.ContextWithUserRole(ctx, primaryRole)
		// The acting user, for services that record who did something (created_by, event user_id).
		ctx = database.ContextWithUserID(ctx, userID.String())
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

func (m *AuthMiddleware) RequirePermission(resource, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userVal, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "unauthorized",
				Message: "User not authenticated",
			})
			c.Abort()
			return
		}

		// Use shared ParseIDFromContext to handle both domain.ID and string (JWT claims)
		id, err := presentation.ParseIDFromContext(userVal)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "invalid_user_id",
				Message: "Invalid user ID format",
			})
			c.Abort()
			return
		}

		decision, decisionErr := m.decidePermission(c, id, resource, action)
		if decisionErr != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Error:   "permission_check_failed",
				Message: "Failed to check permissions",
			})
			c.Abort()
			return
		}

		if !decision {
			c.JSON(http.StatusForbidden, ErrorResponse{
				Error:   "insufficient_permissions",
				Message: "You don't have permission to perform this action",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// HasPermission reports whether the authenticated user holds resource:action,
// using the same decision as RequirePermission. For checks that depend on the
// request body (e.g. an amount above an approval threshold).
func (m *AuthMiddleware) HasPermission(c *gin.Context, resource, action string) (bool, error) {
	userVal, exists := c.Get("user_id")
	if !exists {
		return false, nil
	}
	id, err := presentation.ParseIDFromContext(userVal)
	if err != nil {
		return false, nil
	}
	return m.decidePermission(c, id, resource, action)
}

// decidePermission is the single permission decision used by RequirePermission and RequireAnyPermission.
func (m *AuthMiddleware) decidePermission(c *gin.Context, id domain.ID, resource, action string) (bool, error) {
	hasPermission, err := m.authzService.CanAccessResource(c.Request.Context(), id, resource, action)

	roles := rolesFromContext(c)
	tenant := tenantIDFromContext(c)

	// Casbin live shadow (Phase 1): compare the Casbin decision against the
	// enforced one and log/metric divergences. Non-enforcing. Only observe a
	// clean current decision (no error), matching prior behaviour.
	if err == nil {
		authz.ObserveGlobal(hasPermission, roles, resource, action, "", tenant)
	}

	// Casbin enforcement (Phase 2): when AUTHZ_CASBIN_ENFORCE_ENABLED is on
	// AND the enforcer is loaded, Casbin becomes authoritative — it also
	// enforces the request tenant domain, which CanAccessResource does not.
	// DecideGlobal returns ok=false for any non-decision (flag off, enforcer
	// not built, enforce error), in which case the current CanAccessResource
	// result governs unchanged. The shim itself never fails closed.
	if allow, ok := authz.DecideGlobal(roles, resource, action, "", tenant); ok {
		return allow, nil
	}
	return hasPermission, err
}

// PermissionPair is one resource:action grant accepted by RequireAnyPermission.
type PermissionPair struct{ Resource, Action string }

// RequireAnyPermission allows the request when the user holds at least one of the given grants.
func (m *AuthMiddleware) RequireAnyPermission(pairs ...PermissionPair) gin.HandlerFunc {
	return func(c *gin.Context) {
		userVal, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized", Message: "User not authenticated"})
			c.Abort()
			return
		}
		id, err := presentation.ParseIDFromContext(userVal)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "invalid_user_id", Message: "Invalid user ID format"})
			c.Abort()
			return
		}
		var lastErr error
		for _, p := range pairs {
			allow, dErr := m.decidePermission(c, id, p.Resource, p.Action)
			if dErr != nil {
				lastErr = dErr
				continue
			}
			if allow {
				c.Next()
				return
			}
		}
		if lastErr != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "permission_check_failed", Message: "Failed to check permissions"})
			c.Abort()
			return
		}
		c.JSON(http.StatusForbidden, ErrorResponse{Error: "insufficient_permissions", Message: "You don't have permission to perform this action"})
		c.Abort()
	}
}

func (m *AuthMiddleware) RequireRole(roleName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "unauthorized",
				Message: "User not authenticated",
			})
			c.Abort()
			return
		}

		if role.(string) != roleName {
			c.JSON(http.StatusForbidden, ErrorResponse{
				Error:   "insufficient_role",
				Message: "This action requires a different role",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func (m *AuthMiddleware) RequireAgencyAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "unauthorized",
				Message: "User not authenticated",
			})
			c.Abort()
			return
		}

		// Context now contains domain.ID directly
		id, ok := userID.(domain.ID)
		if !ok {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "invalid_user_id",
				Message: "Invalid user ID type",
			})
			c.Abort()
			return
		}

		isAdmin, err := m.authzService.IsAgencyAdmin(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Error:   "admin_check_failed",
				Message: "Failed to check admin status",
			})
			c.Abort()
			return
		}

		if !isAdmin {
			c.JSON(http.StatusForbidden, ErrorResponse{
				Error:   "admin_required",
				Message: "This action requires agency admin privileges",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func (m *AuthMiddleware) RequireTenantAccess() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "unauthorized",
				Message: "User not authenticated",
			})
			c.Abort()
			return
		}

		tenantIDParam := c.Param("tenant_id")
		if tenantIDParam == "" {
			tenantIDParam = c.Query("tenant_id")
		}

		if tenantIDParam == "" {
			c.Next()
			return
		}

		// Context now contains domain.ID directly
		id, ok := userID.(domain.ID)
		if !ok {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "invalid_user_id",
				Message: "Invalid user ID type",
			})
			c.Abort()
			return
		}

		tenantID, err := domain.ParseID(tenantIDParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_tenant_id",
				Message: "Invalid tenant ID format",
			})
			c.Abort()
			return
		}

		hasAccess, err := m.authzService.CanAccessTenant(c.Request.Context(), id, tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Error:   "tenant_access_check_failed",
				Message: "Failed to check tenant access",
			})
			c.Abort()
			return
		}

		if !hasAccess {
			c.JSON(http.StatusForbidden, ErrorResponse{
				Error:   "tenant_access_denied",
				Message: "You don't have access to this tenant's resources",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAuthWithQueryToken supports both Authorization header and query parameter tokens
// This is needed for SSE/EventSource connections where browsers can't send custom headers
func (m *AuthMiddleware) RequireAuthWithQueryToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		var token string

		// First try Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			tokenParts := strings.Split(authHeader, " ")
			if len(tokenParts) == 2 && tokenParts[0] == "Bearer" {
				token = tokenParts[1]
			}
		}

		// Fallback to query parameter (for SSE/EventSource)
		if token == "" {
			token = c.Query("token")
		}

		if token == "" {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "unauthorized",
				Message: "Authentication required - provide Authorization header or token query parameter",
			})
			c.Abort()
			return
		}

		claims, err := m.authService.ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "invalid_token",
				Message: "Invalid or expired token",
			})
			c.Abort()
			return
		}

		// Parse string IDs to domain.ID for type-safe handler access
		userID, err := domain.ParseID(claims.UserID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "invalid_user_id",
				Message: "Invalid user ID in token",
			})
			c.Abort()
			return
		}

		tenantID, err := domain.ParseID(claims.TenantID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "invalid_tenant_id",
				Message: "Invalid tenant ID in token",
			})
			c.Abort()
			return
		}

		c.Set("user_id", userID)
		c.Set("tenant_id", tenantID)
		c.Set("email", claims.Email)
		c.Set("roles", claims.Roles)
		// For backward compatibility, set primary role
		var primaryRole string
		if len(claims.Roles) > 0 {
			primaryRole = claims.Roles[0]
			c.Set("role", primaryRole)
		} else {
			primaryRole = claims.Role
			c.Set("role", primaryRole)
		}

		// Inject tenant context into context.Context for RLS enforcement.
		ctx := c.Request.Context()
		ctx = database.ContextWithTenant(ctx, tenantID.String())
		ctx = database.ContextWithUserRole(ctx, primaryRole)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

func (m *AuthMiddleware) CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		c.Header("Access-Control-Expose-Headers", "Content-Length")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
		} else {
			c.Next()
		}
	}
}

// UserClaims represents authenticated user context
type UserClaims struct {
	UserID   domain.ID `json:"user_id"`
	TenantID domain.ID `json:"tenant_id"`
	Email    string    `json:"email"`
	Roles    []string  `json:"roles"`
	Role     string    `json:"role"` // Primary role for backward compatibility
}

// HasRole checks if user has a specific role
func (u *UserClaims) HasRole(role string) bool {
	// Check if user has the specific role in their roles list
	for _, userRole := range u.Roles {
		if userRole == role || userRole == "admin" {
			return true
		}
	}
	// Fallback to primary role for backward compatibility
	return u.Role == role || u.Role == "admin"
}

// GetUserClaimsFromContext extracts user claims from gin context
func GetUserClaimsFromContext(c *gin.Context) *UserClaims {
	userID, userIDExists := c.Get("user_id")
	tenantID, tenantIDExists := c.Get("tenant_id")
	email, emailExists := c.Get("email")
	role, roleExists := c.Get("role")

	// All fields must be present for valid claims
	if !userIDExists || !tenantIDExists || !emailExists || !roleExists {
		return nil
	}

	// Context may contain domain.ID (auth module middleware) or string (shared middleware)
	parsedUserID, ok := userID.(domain.ID)
	if !ok {
		// Fallback: parse from string (shared AuthMiddleware sets raw JWT claim strings)
		if userIDStr, ok := userID.(string); ok {
			var err error
			parsedUserID, err = domain.ParseID(userIDStr)
			if err != nil {
				return nil
			}
		} else {
			return nil
		}
	}

	parsedTenantID, ok := tenantID.(domain.ID)
	if !ok {
		if tenantIDStr, ok := tenantID.(string); ok {
			var err error
			parsedTenantID, err = domain.ParseID(tenantIDStr)
			if err != nil {
				return nil
			}
		} else {
			return nil
		}
	}

	emailStr, ok := email.(string)
	if !ok {
		return nil
	}

	roleStr, ok := role.(string)
	if !ok {
		return nil
	}

	// Get roles array if available
	rolesInterface, rolesExists := c.Get("roles")
	var roles []string
	if rolesExists {
		switch v := rolesInterface.(type) {
		case []string:
			roles = v
		case []interface{}:
			// JWT claims decode arrays as []interface{} — convert to []string
			for _, r := range v {
				if s, ok := r.(string); ok {
					roles = append(roles, s)
				}
			}
		}
	}

	return &UserClaims{
		UserID:   parsedUserID,
		TenantID: parsedTenantID,
		Email:    emailStr,
		Roles:    roles,
		Role:     roleStr,
	}
}
