package middleware

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/presentation"
)

// AuthMiddleware returns a middleware that validates JWT tokens
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			presentation.ErrorResponse(c, http.StatusUnauthorized, "Authorization header required", nil)
			c.Abort()
			return
		}

		// Check Bearer prefix
		if !strings.HasPrefix(authHeader, "Bearer ") {
			presentation.ErrorResponse(c, http.StatusUnauthorized, "Invalid authorization format", nil)
			c.Abort()
			return
		}

		// Extract token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			presentation.ErrorResponse(c, http.StatusUnauthorized, "Token required", nil)
			c.Abort()
			return
		}

		// Get JWT secret from environment variables
		jwtSecret := getJWTSecret()
		if jwtSecret == "" {
			presentation.ErrorResponse(c, http.StatusInternalServerError, "JWT configuration error", nil)
			c.Abort()
			return
		}

		// Parse and validate token with proper signature verification
		token, err := jwt.ParseWithClaims(tokenString, jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
			// Validate the signing method
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(jwtSecret), nil
		})

		if err != nil {
			presentation.ErrorResponse(c, http.StatusUnauthorized, "Invalid or expired token", err)
			c.Abort()
			return
		}

		// Verify token is valid and not expired
		if !token.Valid {
			presentation.ErrorResponse(c, http.StatusUnauthorized, "Token is not valid", nil)
			c.Abort()
			return
		}

		// Extract claims
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			log.Printf("Authenticated user: %v", claims)
			// Set user context
			if userID, exists := claims["user_id"]; exists {
				c.Set("user_id", userID)
			}
			var tenantIDStr string
			if tenantID, exists := claims["tenant_id"]; exists {
				c.Set("tenant_id", tenantID)
				if tid, ok := tenantID.(string); ok {
					tenantIDStr = tid
				}
			}
			if sessionID, exists := claims["session_id"]; exists {
				c.Set("session_id", sessionID)
			}
			if email, exists := claims["email"]; exists {
				c.Set("email", email)
			}
			if roles, exists := claims["roles"]; exists {
				c.Set("roles", roles)
			}
			var roleStr string
			if role, exists := claims["role"]; exists {
				c.Set("role", role)
				if r, ok := role.(string); ok {
					roleStr = r
				}
			}

			// Inject tenant context into context.Context for RLS enforcement.
			// GORM callbacks read these values to set PostgreSQL session variables.
			ctx := c.Request.Context()
			if tenantIDStr != "" {
				ctx = database.ContextWithTenant(ctx, tenantIDStr)
			}
			if roleStr != "" {
				ctx = database.ContextWithUserRole(ctx, roleStr)
			}
			c.Request = c.Request.WithContext(ctx)
		} else {
			presentation.ErrorResponse(c, http.StatusUnauthorized, "Invalid token claims", nil)
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireRole and RequirePermission in THIS shared package are NOT wired to the
// authorization engine. They were historically silent no-ops (always allowed),
// which is a security footgun: a route "gated" with them is effectively open.
// They now FAIL CLOSED so they can never silently authorize. Real authorization
// uses the Casbin-backed auth/interfaces/http/middleware.AuthMiddleware
// (RequirePermission(resource, action) / RequireRole) or a module's own enforcing
// middleware (e.g. reporting). See docs/BACKLOG.md.

// RequireRole is an UNWIRED placeholder that fails closed. Use
// AuthMiddleware.RequireRole for real role enforcement.
func RequireRole(requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": gin.H{
				"code":    "authorization_not_configured",
				"message": "This route's role gate is not wired to the authorization engine",
			},
		})
	}
}

// RequirePermission is an UNWIRED placeholder that fails closed. Use
// AuthMiddleware.RequirePermission(resource, action) for real enforcement.
func RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": gin.H{
				"code":    "authorization_not_configured",
				"message": "This route's permission gate is not wired to the authorization engine",
			},
		})
	}
}

// getJWTSecret retrieves the JWT secret from environment variables
// This implements proper secret management instead of hardcoded values
func getJWTSecret() string {
	// Try different environment variable names for compatibility
	if secret := os.Getenv("JWT_SECRET"); secret != "" {
		return secret
	}

	// Fallback to default for development (should be changed in production)
	env := os.Getenv("SERVER_ENV")
	if env == "" {
		env = os.Getenv("APP_ENV")
	}
	if env == "development" || env == "" {
		return "your-secret-key-change-this-in-production"
	}

	// In production, JWT_SECRET must be set
	return ""
}
