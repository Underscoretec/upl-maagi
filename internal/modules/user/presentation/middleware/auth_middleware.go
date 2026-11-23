package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"maagi/internal/shared/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/modules/user/application/interfaces"
	"maagi/internal/modules/user/application/services"
	authServices "maagi/internal/modules/auth/application/services"
)

// CrossTenantAccessServiceInterface defines the interface for cross-tenant access operations
type CrossTenantAccessServiceInterface interface {
	CheckAccess(ctx context.Context, userID domain.ID, targetTenantID domain.ID) (bool, *userDomain.CrossTenantAccess)
}

// TenantMiddleware extracts tenant information from JWT token
func TenantMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			// For APIs without JWT tokens, allow empty tenant_id as requested
			c.Next()
			return
		}

		// Check Bearer token format
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		// Parse and validate JWT token
		claims, err := parseJWTToken(token, jwtSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// Extract tenant_id and user_id from JWT claims
		tenantID, err := domain.ParseID(claims.TenantID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid tenant ID in token"})
			c.Abort()
			return
		}

		userID, err := domain.ParseID(claims.UserID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID in token"})
			c.Abort()
			return
		}

		// Store in context for handlers to use
		c.Set("tenant_id", tenantID)
		c.Set("user_id", userID)
		c.Set("source_tenant_id", tenantID) // Store source tenant (user's home tenant)
		c.Set("jwt_token", token)
		c.Set("jwt_claims", claims)

		c.Next()
	}
}

// CrossTenantMiddleware checks for cross-tenant access and enriches context
func CrossTenantMiddleware(crossTenantService CrossTenantAccessServiceInterface, logger domain.Logger) gin.HandlerFunc {
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")

	return func(c *gin.Context) {
		// Skip if no user context (unauthenticated requests)
		userIDVal, userExists := c.Get("user_id")
		tenantIDVal, tenantExists := c.Get("tenant_id")

		if !userExists || !tenantExists {
			c.Next()
			return
		}

		userID := userIDVal.(domain.ID)
		sourceTenantID := tenantIDVal.(domain.ID)

		// Skip if user is not from system tenant
		if sourceTenantID != systemTenantID {
			c.Next()
			return
		}

		// Check for X-Target-Tenant-ID header to enable cross-tenant access
		targetTenantIDHeader := c.GetHeader("X-Target-Tenant-ID")
		if targetTenantIDHeader == "" {
			// No cross-tenant access requested
			c.Next()
			return
		}

		// Parse target tenant ID
		targetTenantID, err := domain.ParseID(targetTenantIDHeader)
		if err != nil {
			logger.Warn("Invalid target tenant ID in header",
				domain.Field{Key: "user_id", Value: userID.String()},
				domain.Field{Key: "target_tenant_header", Value: targetTenantIDHeader},
				domain.Field{Key: "error", Value: err.Error()})
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target tenant ID"})
			c.Abort()
			return
		}

		// Prevent accessing system tenant itself
		if targetTenantID == systemTenantID {
			logger.Warn("Attempted to access system tenant via cross-tenant header",
				domain.Field{Key: "user_id", Value: userID.String()})
			c.JSON(http.StatusForbidden, gin.H{"error": "Cannot access system tenant via cross-tenant access"})
			c.Abort()
			return
		}

		// Check if user has valid cross-tenant access
		hasAccess, access := crossTenantService.CheckAccess(context.Background(), userID, targetTenantID)
		if !hasAccess || access == nil {
			logger.Warn("Cross-tenant access denied - no valid access grant",
				domain.Field{Key: "user_id", Value: userID.String()},
				domain.Field{Key: "target_tenant_id", Value: targetTenantID.String()})
			c.JSON(http.StatusForbidden, gin.H{"error": "Cross-tenant access denied"})
			c.Abort()
			return
		}

		// Enrich context with cross-tenant access information
		c.Set("target_tenant_id", targetTenantID)
		c.Set("cross_tenant_access", access)
		c.Set("cross_tenant_access_type", access.AccessType)
		c.Set("is_cross_tenant_request", true)

		// Override tenant_id to target tenant for downstream handlers
		c.Set("tenant_id", targetTenantID)

		logger.Info("Cross-tenant access granted",
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "source_tenant_id", Value: sourceTenantID.String()},
			domain.Field{Key: "target_tenant_id", Value: targetTenantID.String()},
			domain.Field{Key: "access_type", Value: string(access.AccessType)})

		c.Next()
	}
}

// UserValidation validates user access permissions
func UserValidation() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user ID from context (set by TenantMiddleware)
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
			c.Abort()
			return
		}

		// Get tenant ID from context
		tenantID, exists := c.Get("tenant_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Tenant ID not found in context"})
			c.Abort()
			return
		}

		// For user-specific routes, validate that the user can access the requested resource
		if requestedUserID := c.Param("id"); requestedUserID != "" {
			// Parse the requested user ID
			parsedRequestedID, err := domain.ParseID(requestedUserID)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID in path"})
				c.Abort()
				return
			}

			// In a real implementation, you would:
			// 1. Check if the authenticated user has permission to access this user's data
			// 2. For example: users can access their own data, or admins can access any user's data
			// 3. Implement role-based access control (RBAC)

			// For now, allow access if:
			// - User is accessing their own data, OR
			// - User has admin role (mock check), OR
			// - User has cross-tenant access
			currentUserID := userID.(domain.ID)
			isOwnData := currentUserID == parsedRequestedID
			isAdmin := checkAdminRole(c) // Mock admin check
			isCrossTenant := isCrossTenantRequest(c)

			if !isOwnData && !isAdmin && !isCrossTenant {
				c.JSON(http.StatusForbidden, gin.H{"error": "Access denied to this user's data"})
				c.Abort()
				return
			}
		}

		c.Set("validated_user_id", userID)
		c.Set("validated_tenant_id", tenantID)

		c.Next()
	}
}

// CrossTenantAccessValidationMiddleware validates access type for specific operations
func CrossTenantAccessValidationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip if not a cross-tenant request
		if !isCrossTenantRequest(c) {
			c.Next()
			return
		}

		// Get cross-tenant access information
		accessVal, exists := c.Get("cross_tenant_access")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Cross-tenant access information not found"})
			c.Abort()
			return
		}

		access := accessVal.(*userDomain.CrossTenantAccess)
		method := c.Request.Method
		path := c.Request.URL.Path

		// Validate access type based on operation
		if !validateCrossTenantOperation(access, method, path) {
			c.JSON(http.StatusForbidden, gin.H{
				"error":       "Insufficient cross-tenant access permissions",
				"access_type": string(access.AccessType),
				"operation":   method + " " + path,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// isCrossTenantRequest checks if the current request is a cross-tenant request
func isCrossTenantRequest(c *gin.Context) bool {
	isCrossTenant, exists := c.Get("is_cross_tenant_request")
	if !exists {
		return false
	}
	return isCrossTenant.(bool)
}

// validateCrossTenantOperation validates if the access type allows the requested operation
func validateCrossTenantOperation(access *userDomain.CrossTenantAccess, method, path string) bool {
	switch access.AccessType {
	case userDomain.CrossTenantAccessFullAdmin:
		// Full admin has all permissions
		return true

	case userDomain.CrossTenantAccessReadOnly:
		// Read-only access only allows GET requests
		return method == "GET" || method == "HEAD" || method == "OPTIONS"

	case userDomain.CrossTenantAccessSupport:
		// Support access allows read and limited write operations
		// Allow: GET, POST (for creating support tickets/notes)
		// Deny: PUT, PATCH, DELETE (modifying/deleting core data)
		if method == "GET" || method == "HEAD" || method == "OPTIONS" {
			return true
		}
		if method == "POST" {
			// Allow POST for support-related endpoints
			supportPaths := []string{"/notes", "/comments", "/tickets", "/messages", "/support"}
			for _, supportPath := range supportPaths {
				if strings.Contains(path, supportPath) {
					return true
				}
			}
			return false
		}
		return false

	case userDomain.CrossTenantAccessAudit:
		// Audit access only allows reading audit logs and reports
		if method != "GET" && method != "HEAD" && method != "OPTIONS" {
			return false
		}
		// Only allow audit and reporting endpoints
		auditPaths := []string{"/audit", "/reports", "/analytics", "/logs", "/activities"}
		for _, auditPath := range auditPaths {
			if strings.Contains(path, auditPath) {
				return true
			}
		}
		return false

	default:
		// Unknown access type - deny
		return false
	}
}

// checkAdminRole is a mock function to check if user has admin role
// In a real implementation, this would check the user's roles from the JWT claims or database
func checkAdminRole(c *gin.Context) bool {
	// Mock implementation - in reality, extract role from JWT claims
	token, exists := c.Get("jwt_token")
	if !exists {
		return false
	}
	
	// Mock: assume admin role if token contains "admin" 
	tokenStr := token.(string)
	return strings.Contains(strings.ToLower(tokenStr), "admin")
}

// RateLimitMiddleware implements rate limiting for API endpoints
func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// In a real implementation, you would:
		// 1. Use Redis or in-memory cache to track request counts
		// 2. Implement sliding window or token bucket algorithm
		// 3. Set different limits for different endpoints
		
		// For now, this is a placeholder
		// Example rate limits mentioned in API documentation:
		// - User Preferences: 100 requests per minute
		// - Communications: 1000 requests per minute
		// - Activity Tracking: 5000 requests per minute
		// - Analytics: 50 requests per minute
		
		c.Next()
	}
}

// RequestIDMiddleware adds a unique request ID to each request
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			// Generate a new request ID if not provided
			requestID = generateRequestID()
		}
		
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		
		c.Next()
	}
}

// generateRequestID generates a unique request ID
func generateRequestID() string {
	// In a real implementation, use a proper UUID library
	id := domain.NewID().String()
	return id
}

// ErrorHandlingMiddleware provides centralized error handling
func ErrorHandlingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		
		// Handle any errors that occurred during request processing
		if len(c.Errors) > 0 {
			// Log errors (in real implementation, use proper logging)
			for _, err := range c.Errors {
				// Log the error with context
				_ = err
			}
			
			// Return appropriate error response
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Internal server error",
				"details": c.Errors.String(),
			})
		}
	}
}

// CORSMiddleware handles Cross-Origin Resource Sharing
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-Request-ID")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		
		c.Next()
	}
}

// LoggingMiddleware logs HTTP requests
func LoggingMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// In a real implementation, use structured logging (e.g., logrus, zap)
		return ""
	})
}

// AuditMiddleware tracks all API calls for audit logging
func AuditMiddleware(activityService interfaces.UserActivityServiceInterface) gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		
		// Extract context information
		tenantID, _ := c.Get("tenant_id")
		userID, _ := c.Get("user_id")
		requestID, _ := c.Get("request_id")
		
		// Skip audit for certain endpoints to avoid noise
		if shouldSkipAudit(c.Request.URL.Path, c.Request.Method) {
			c.Next()
			return
		}
		
		var activity *userDomain.UserActivity
		var err error
		
		// Only track if we have valid user and tenant context
		if tenantID != nil && userID != nil {
			tID := tenantID.(domain.ID)
			uID := userID.(domain.ID)
			
			// Create activity context
			activityContext := services.ActivityContext{
				IPAddress: getClientIP(c),
				UserAgent: c.GetHeader("User-Agent"),
				SessionID: getSessionID(c),
				RequestID: getStringFromContext(requestID),
				Tags:      []string{"api_call"},
				Metadata: map[string]interface{}{
					"method":     c.Request.Method,
					"path":       c.Request.URL.Path,
					"query":      c.Request.URL.RawQuery,
					"started_at": startTime,
				},
			}
			
			// Track the API call
			activity, err = activityService.TrackActivityWithDetails(
				context.Background(),
				uID,
				tID,
				c.Request.Method + " " + c.Request.URL.Path,
				"api",
				getActivityCategory(c.Request.URL.Path),
				userDomain.ActivitySeverityInfo,
				"API call to " + c.Request.URL.Path,
				nil,
				nil,
				activityContext,
			)
			
			if err != nil {
				// Log error but don't fail the request
				c.Set("audit_error", err.Error())
			} else {
				c.Set("activity_id", activity.ID)
			}
		}
		
		// Process request
		c.Next()
		
		// Complete the activity tracking
		if activity != nil {
			duration := time.Since(startTime)
			
			// Determine if request was successful
			statusCode := c.Writer.Status()
			if statusCode < 400 {
				// Success - mark as completed
				_ = activityService.CompleteActivity(context.Background(), activity.ID, activity.TenantID)
			} else {
				// Error - mark as failed
				errorMsg := "HTTP " + http.StatusText(statusCode)
				if len(c.Errors) > 0 {
					errorMsg = c.Errors.String()
				}
				_ = activityService.FailActivity(context.Background(), activity.ID, activity.TenantID, errorMsg, string(rune(statusCode)))
			}
			
			// Add security flags for suspicious activities
			if shouldFlagActivity(c, statusCode, duration) {
				flagType, severity, description := getSecurityFlag(c, statusCode, duration)
				_ = activityService.AddSecurityFlag(context.Background(), activity.ID, activity.TenantID, flagType, severity, description)
			}
		}
	}
}

// shouldSkipAudit determines if an endpoint should be skipped for audit logging
func shouldSkipAudit(path, method string) bool {
	// Skip health checks and metrics endpoints
	skipPaths := []string{
		"/health",
		"/metrics",
		"/ping",
		"/status",
		"/favicon.ico",
	}
	
	for _, skipPath := range skipPaths {
		if strings.HasSuffix(path, skipPath) {
			return true
		}
	}
	
	// Skip some high-frequency, low-value endpoints
	if method == "GET" && strings.Contains(path, "/activities") && strings.Contains(path, "/analytics") {
		return true
	}
	
	return false
}

// getActivityCategory maps URL paths to activity categories
func getActivityCategory(path string) userDomain.ActivityCategory {
	if strings.Contains(path, "/properties") || strings.Contains(path, "/listings") {
		return userDomain.ActivityCategoryProperty
	} else if strings.Contains(path, "/financial") || strings.Contains(path, "/invoices") || strings.Contains(path, "/payments") {
		return userDomain.ActivityCategoryFinancial
	} else if strings.Contains(path, "/maintenance") || strings.Contains(path, "/work-orders") {
		return userDomain.ActivityCategoryMaintenance
	} else if strings.Contains(path, "/users") || strings.Contains(path, "/preferences") {
		return userDomain.ActivityCategoryUser
	} else if strings.Contains(path, "/auth") || strings.Contains(path, "/login") || strings.Contains(path, "/logout") {
		return userDomain.ActivityCategoryAuth
	} else if strings.Contains(path, "/activities") {
		return userDomain.ActivityCategorySecurity
	} else {
		return userDomain.ActivityCategorySystem
	}
}

// shouldFlagActivity determines if an activity should be flagged for security review
func shouldFlagActivity(c *gin.Context, statusCode int, duration time.Duration) bool {
	// Flag failed authentication attempts
	if statusCode == 401 && strings.Contains(c.Request.URL.Path, "/auth") {
		return true
	}
	
	// Flag access denied attempts
	if statusCode == 403 {
		return true
	}
	
	// Flag slow requests (over 10 seconds)
	if duration > 10*time.Second {
		return true
	}
	
	// Flag requests from unusual locations (mock check)
	ip := getClientIP(c)
	if isUnusualLocation(ip) {
		return true
	}
	
	return false
}

// getSecurityFlag returns appropriate security flag information
func getSecurityFlag(c *gin.Context, statusCode int, duration time.Duration) (string, string, string) {
	if statusCode == 401 {
		return "failed_authentication", "medium", "Failed authentication attempt"
	} else if statusCode == 403 {
		return "access_denied", "medium", "Access denied to resource"
	} else if duration > 10*time.Second {
		return "slow_request", "low", "Request took unusually long to complete"
	} else if isUnusualLocation(getClientIP(c)) {
		return "unusual_location", "medium", "Request from unusual location"
	}
	
	return "general", "low", "General security flag"
}

// getClientIP extracts the client IP address
func getClientIP(c *gin.Context) string {
	// Check X-Forwarded-For header first
	if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	
	// Check X-Real-IP header
	if xri := c.GetHeader("X-Real-IP"); xri != "" {
		return xri
	}
	
	// Fall back to RemoteAddr
	return c.ClientIP()
}

// getSessionID extracts session ID from various sources
func getSessionID(c *gin.Context) string {
	// Try to get from header
	if sessionID := c.GetHeader("X-Session-ID"); sessionID != "" {
		return sessionID
	}
	
	// Try to get from cookie
	if cookie, err := c.Cookie("session_id"); err == nil {
		return cookie
	}
	
	// Generate a temporary session ID based on user agent and IP
	return generateSessionID(c)
}

// generateSessionID generates a session ID for tracking
func generateSessionID(c *gin.Context) string {
	// Simple session ID generation - in production, use proper session management
	return domain.NewID().String()
}

// getStringFromContext safely extracts string from context
func getStringFromContext(value interface{}) string {
	if str, ok := value.(string); ok {
		return str
	}
	return ""
}

// isUnusualLocation is a mock function to check for unusual locations
func isUnusualLocation(ip string) bool {
	// Mock implementation - in production, use geolocation service
	// and compare against user's usual locations
	return false
}

// parseJWTToken validates and parses a JWT token to extract claims
func parseJWTToken(tokenString, jwtSecret string) (*authServices.JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &authServices.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(jwtSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*authServices.JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrTokenInvalidClaims
}