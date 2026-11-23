package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"maagi/internal/shared/domain"
)

// AuthClaims represents the authentication claims
type AuthClaims struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	Role     string `json:"role"`
	Email    string `json:"email"`
}

// ContextKey type for context keys
type ContextKey string

const (
	AuthClaimsKey ContextKey = "auth_claims"
	UserIDKey     ContextKey = "user_id"
	TenantIDKey   ContextKey = "tenant_id"
	UserRoleKey   ContextKey = "user_role"
)

// AuthMiddleware handles authentication for the reporting API
func AuthMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Extract token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "unauthorized",
					"message": "Authorization header is required",
				},
			})
			c.Abort()
			return
		}

		// Check if the header has the Bearer prefix
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "invalid_token_format",
					"message": "Authorization header must start with 'Bearer '",
				},
			})
			c.Abort()
			return
		}

		// Extract the token
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "missing_token",
					"message": "Token is required",
				},
			})
			c.Abort()
			return
		}

		// Validate and parse the token
		claims, err := validateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "invalid_token",
					"message": "Invalid or expired token",
					"details": err.Error(),
				},
			})
			c.Abort()
			return
		}

		// Parse IDs
		userID, err := domain.ParseID(claims.UserID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "invalid_user_id",
					"message": "Invalid user ID in token",
				},
			})
			c.Abort()
			return
		}

		tenantID, err := domain.ParseID(claims.TenantID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "invalid_tenant_id",
					"message": "Invalid tenant ID in token",
				},
			})
			c.Abort()
			return
		}

		// Store authentication information in context
		c.Set(string(AuthClaimsKey), claims)
		c.Set(string(UserIDKey), userID)
		c.Set(string(TenantIDKey), tenantID)
		c.Set(string(UserRoleKey), claims.Role)

		// Continue to the next handler
		c.Next()
	})
}

// RequireRole middleware ensures the user has at least the specified role
func RequireRole(requiredRole string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		userRole, exists := c.Get(string(UserRoleKey))
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "missing_role",
					"message": "User role not found in context",
				},
			})
			c.Abort()
			return
		}

		role, ok := userRole.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "invalid_role_type",
					"message": "Invalid role type in context",
				},
			})
			c.Abort()
			return
		}

		// Check if user has the required role
		if !hasRequiredRole(role, requiredRole) {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "insufficient_permissions",
					"message": "Insufficient permissions for this operation",
					"details": gin.H{
						"required_role": requiredRole,
						"user_role":     role,
					},
				},
			})
			c.Abort()
			return
		}

		c.Next()
	})
}

// RequireAdmin middleware ensures the user is an admin
func RequireAdmin() gin.HandlerFunc {
	return RequireRole("admin")
}

// GetUserIDFromContext extracts the user ID from the Gin context
func GetUserIDFromContext(c *gin.Context) (domain.ID, error) {
	userID, exists := c.Get(string(UserIDKey))
	if !exists {
		return domain.ID{}, domain.NewDomainError("unauthorized", "User ID not found in context")
	}

	id, ok := userID.(domain.ID)
	if !ok {
		return domain.ID{}, domain.NewDomainError("internal_error", "Invalid user ID type in context")
	}

	return id, nil
}

// GetTenantIDFromContext extracts the tenant ID from the Gin context
func GetTenantIDFromContext(c *gin.Context) (domain.ID, error) {
	tenantID, exists := c.Get(string(TenantIDKey))
	if !exists {
		return domain.ID{}, domain.NewDomainError("unauthorized", "Tenant ID not found in context")
	}

	id, ok := tenantID.(domain.ID)
	if !ok {
		return domain.ID{}, domain.NewDomainError("internal_error", "Invalid tenant ID type in context")
	}

	return id, nil
}

// GetUserRoleFromContext extracts the user role from the Gin context
func GetUserRoleFromContext(c *gin.Context) (string, error) {
	userRole, exists := c.Get(string(UserRoleKey))
	if !exists {
		return "", domain.NewDomainError("unauthorized", "User role not found in context")
	}

	role, ok := userRole.(string)
	if !ok {
		return "", domain.NewDomainError("internal_error", "Invalid user role type in context")
	}

	return role, nil
}

// GetAuthClaimsFromContext extracts the authentication claims from context
func GetAuthClaimsFromContext(c *gin.Context) (*AuthClaims, error) {
	claims, exists := c.Get(string(AuthClaimsKey))
	if !exists {
		return nil, domain.NewDomainError("unauthorized", "Authentication claims not found in context")
	}

	authClaims, ok := claims.(*AuthClaims)
	if !ok {
		return nil, domain.NewDomainError("internal_error", "Invalid authentication claims type in context")
	}

	return authClaims, nil
}

// validateToken validates and parses a JWT token (placeholder implementation)
func validateToken(token string) (*AuthClaims, error) {
	// This is a placeholder implementation
	// In a real application, you would:
	// 1. Validate the JWT signature
	// 2. Check expiration
	// 3. Parse claims
	// 4. Validate issuer, audience, etc.
	
	// For development/testing purposes, we'll parse a simple token format
	// In production, use a proper JWT library like golang-jwt/jwt
	
	// Placeholder: return mock claims for testing
	// TODO: Replace with actual JWT validation
	return &AuthClaims{
		UserID:   "01234567-89ab-cdef-0123-456789abcdef",
		TenantID: "01234567-89ab-cdef-0123-456789abcdef",
		Role:     "admin",
		Email:    "user@example.com",
	}, nil
}

// hasRequiredRole checks if the user role meets the required role
func hasRequiredRole(userRole, requiredRole string) bool {
	// Define role hierarchy
	roleHierarchy := map[string]int{
		"user":        1,
		"manager":     2,
		"admin":       3,
		"super_admin": 4,
	}

	userLevel, userExists := roleHierarchy[userRole]
	requiredLevel, requiredExists := roleHierarchy[requiredRole]

	// If either role doesn't exist in hierarchy, deny access
	if !userExists || !requiredExists {
		return false
	}

	// User must have equal or higher level than required
	return userLevel >= requiredLevel
}

// TenantIsolationMiddleware ensures requests are isolated to the user's tenant
func TenantIsolationMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		tenantID, err := GetTenantIDFromContext(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "tenant_isolation_error",
					"message": "Cannot determine tenant context",
					"details": err.Error(),
				},
			})
			c.Abort()
			return
		}

		// Add tenant ID to request context for use in handlers
		ctx := context.WithValue(c.Request.Context(), TenantIDKey, tenantID)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	})
}