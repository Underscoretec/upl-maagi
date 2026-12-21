package middleware

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"maagi/internal/shared/authz/persona"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// DataAccessMiddleware enforces data access control based on user roles and tenant isolation
func DataAccessMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user context from auth middleware
		userID, exists := c.Get("user_id")
		if !exists {
			presentation.ErrorResponse(c, http.StatusUnauthorized, "User context not found", nil)
			c.Abort()
			return
		}

		tenantID, _ := c.Get("tenant_id")
		roles, _ := c.Get("roles")
		role, _ := c.Get("role")

		// Convert roles to string slice if needed
		var userRoles []string
		if rolesSlice, ok := roles.([]string); ok {
			userRoles = rolesSlice
		} else if roleInterface, ok := roles.([]interface{}); ok {
			userRoles = make([]string, len(roleInterface))
			for i, r := range roleInterface {
				if str, ok := r.(string); ok {
					userRoles[i] = str
				}
			}
		}

		// Add single role if exists
		if roleStr, ok := role.(string); ok && roleStr != "" {
			userRoles = append(userRoles, roleStr)
		}

		// Store processed roles back in context
		c.Set("user_roles", userRoles)

		// Apply role-based access control
		if !enforceRoleAccess(c, userRoles) {
			c.Abort()
			return
		}

		// Apply tenant isolation
		if !enforceTenantIsolation(c, tenantID, userRoles) {
			c.Abort()
			return
		}

		// Apply owner-specific access control
		if !enforceOwnerAccess(c, userID, userRoles) {
			c.Abort()
			return
		}

		c.Next()
	}
}

// enforceRoleAccess checks if the user has permission to access the endpoint based on their role
func enforceRoleAccess(c *gin.Context, userRoles []string) bool {
	path := c.Request.URL.Path
	method := c.Request.Method

	// System Administrator permissions - Enhanced access per proposal
	if isSystemAdmin(userRoles) {
		// System admins can access tenant LIST and METRICS endpoints
		allowedPaths := []string{
			"/api/v1/tenants",              // ✅ LIST tenants (names visible)
			"/api/v1/tenants/stats",        // ✅ Aggregate statistics
			"/api/v1/tenants/search",       // ✅ Search across tenants
			"/api/v1/tenants/onboarding",   // ✅ Cross-tenant onboarding oversight
			"/api/v1/system",               // ✅ System endpoints
			"/api/v1/users",                // ✅ User management
			"/api/v1/roles",                // ✅ Role management
			"/api/v1/permissions",          // ✅ Permission management
			"/api/v1/platform",             // ✅ Platform operations
			"/api/v1/security",             // ✅ Security management
			"/api/v1/tenant-analytics",     // ✅ Aggregated analytics
			"/api/v1/admin/tenant-metrics", // ✅ Cross-tenant metrics
		}

		// Block access to individual tenant business data using regex patterns
		restrictedPatterns := []string{
			`/api/v1/tenants/[^/]+/properties`,  // ❌ Individual tenant properties
			`/api/v1/tenants/[^/]+/leases`,      // ❌ Individual tenant leases
			`/api/v1/tenants/[^/]+/payments`,    // ❌ Individual tenant payments
			`/api/v1/tenants/[^/]+/clients`,     // ❌ Individual tenant clients
			`/api/v1/tenants/[^/]+/financial`,   // ❌ Individual tenant financial data
			`/api/v1/tenants/[^/]+/maintenance`, // ❌ Individual tenant maintenance
			`/api/v1/tenants/[^/]+/reports`,     // ❌ Individual tenant reports
		}

		// Check restricted patterns first (higher priority)
		for _, restricted := range restrictedPatterns {
			if matched, _ := regexp.MatchString(restricted, path); matched {
				presentation.ErrorResponse(c, http.StatusForbidden,
					"System admins cannot access individual tenant business operations", nil)
				return false
			}
		}

		// Check if path is in allowed list
		allowed := false
		for _, allowedPath := range allowedPaths {
			if strings.HasPrefix(path, allowedPath) {
				allowed = true
				break
			}
		}

		if !allowed {
			presentation.ErrorResponse(c, http.StatusForbidden,
				"Access denied for system administrator", nil)
			return false
		}
		return true
	}

	// Agency Financial Manager restrictions
	if isFinancialManager(userRoles) {
		// Financial managers can only access financial endpoints
		allowedPaths := []string{
			"/api/v1/financial",
			"/api/v1/payments",
			"/api/v1/statements",
			"/api/v1/commissions",
			"/api/v1/transfers",
			"/api/v1/tax",
			"/api/v1/owners", // Read-only for financial context
		}

		// Check if path is allowed
		allowed := false
		for _, prefix := range allowedPaths {
			if strings.HasPrefix(path, prefix) {
				allowed = true
				break
			}
		}

		// Financial managers have read-only access to owners
		if strings.HasPrefix(path, "/api/v1/owners") && method != "GET" {
			presentation.ErrorResponse(c, http.StatusForbidden,
				"Financial managers have read-only access to owner data", nil)
			return false
		}

		if !allowed {
			presentation.ErrorResponse(c, http.StatusForbidden,
				"Access denied for financial manager role", nil)
			return false
		}
	}

	// Property Manager restrictions
	if isPropertyManager(userRoles) {
		// Property managers cannot directly manage financial data
		restrictedPaths := []string{
			"/api/v1/payments",
			"/api/v1/commissions",
			"/api/v1/transfers",
		}

		for _, prefix := range restrictedPaths {
			if strings.HasPrefix(path, prefix) && method != "GET" {
				presentation.ErrorResponse(c, http.StatusForbidden,
					"Property managers have read-only access to financial data", nil)
				return false
			}
		}
	}

	// External personas (renter, property owner, vendor) are default-deny: they may call only the
	// routes granted to their persona in the Casbin persona route policy
	// (internal/shared/authz/persona/routes.yaml). Vendors have no grants until their portal opens.
	if personas := persona.Of(userRoles); len(personas) > 0 && !persona.AllowRoute(userRoles, path, method) {
		code, message := "PERSONA_ROUTE_FORBIDDEN", "This area is not available to your account"
		switch {
		case isVendor(userRoles) && len(personas) == 1:
			code, message = "VENDOR_ACCESS_NOT_AVAILABLE", "Vendor access is not available yet"
		case isTenant(userRoles):
			message = "Renters can only access their rental information"
		case isPropertyOwner(userRoles):
			message = "Property owners can only access their own data"
		}
		presentation.SendErrorResponseWithCode(c, http.StatusForbidden, code, message, nil)
		return false
	}

	return true
}

// enforceTenantIsolation ensures users can only access data within their tenant boundary
func enforceTenantIsolation(c *gin.Context, tenantID interface{}, userRoles []string) bool {
	// System admins don't have tenant isolation (they see aggregated data only)
	if isSystemAdmin(userRoles) {
		return true
	}

	// All other users must have a tenant ID
	if tenantID == nil || tenantID == "" {
		presentation.ErrorResponse(c, http.StatusForbidden,
			"Tenant context required for this operation", nil)
		return false
	}

	// Store tenant ID for use in handlers
	c.Set("required_tenant_id", tenantID)

	// For requests with tenant ID in path, verify it matches user's tenant
	pathTenantID := c.Param("tenantId")
	if pathTenantID != "" {
		userTenantStr := ""
		switch v := tenantID.(type) {
		case string:
			userTenantStr = v
		case uuid.UUID:
			userTenantStr = v.String()
		default:
			userTenantStr = ""
		}

		if pathTenantID != userTenantStr {
			presentation.ErrorResponse(c, http.StatusForbidden,
				"Access denied: cannot access data from another tenant", nil)
			return false
		}
	}

	return true
}

// enforceOwnerAccess ensures property owners can only access their own properties
func enforceOwnerAccess(c *gin.Context, userID interface{}, userRoles []string) bool {
	// Only apply to property owners
	if !isPropertyOwner(userRoles) {
		return true
	}

	path := c.Request.URL.Path

	// Check if accessing owner-specific endpoints
	if strings.Contains(path, "/owners/") || strings.Contains(path, "/properties") {
		// Extract owner ID from path if present
		pathOwnerID := c.Param("ownerId")
		if pathOwnerID == "" {
			// Try to get property owner through property ID
			propertyID := c.Param("propertyId")
			if propertyID != "" {
				// Store property ID for handler to verify ownership
				c.Set("verify_property_ownership", true)
				c.Set("property_id", propertyID)
			}
		} else {
			// Verify the owner ID matches the user ID
			userIDStr := ""
			switch v := userID.(type) {
			case string:
				userIDStr = v
			case uuid.UUID:
				userIDStr = v.String()
			default:
				userIDStr = ""
			}

			if pathOwnerID != userIDStr {
				presentation.ErrorResponse(c, http.StatusForbidden,
					"Property owners can only access their own data", nil)
				return false
			}
		}
	}

	// Store owner context for filtering in handlers
	c.Set("owner_id_filter", userID)

	return true
}

// Helper functions to check user roles
func isSystemAdmin(roles []string) bool {
	for _, role := range roles {
		if role == "Platform Administrator" || role == "platform_administrator" || role == "platform_admin" ||
			role == "System Admin" || role == "system_admin" ||
			role == "System Administrator" || role == "system_administrator" {
			return true
		}
	}
	return false
}

// isAgencyAdmin: agency administrator or agency owner (the single definition in
// shared/domain.IsAgencyAdminRole).
func isAgencyAdmin(roles []string) bool {
	for _, role := range roles {
		if domain.IsAgencyAdminRole(role) {
			return true
		}
	}
	return false
}

func isFinancialManager(roles []string) bool {
	for _, role := range roles {
		if role == "Agency Financial Manager" || role == "Financial Manager" || role == "financial_manager" {
			return true
		}
	}
	return false
}

func isPropertyManager(roles []string) bool {
	for _, role := range roles {
		if role == "Agency Property Manager" || role == "Property Manager" || role == "property_manager" {
			return true
		}
	}
	return false
}

func isPropertyOwner(roles []string) bool {
	for _, role := range roles {
		if role == "Property Owner" || role == "owner" {
			return true
		}
	}
	return false
}

func isTenant(roles []string) bool {
	for _, role := range roles {
		if role == "Tenant" || role == "Renter" || role == "tenant" || role == "renter" {
			return true
		}
	}
	return false
}

func isVendor(roles []string) bool {
	for _, role := range roles {
		if role == "Vendor" || role == "vendor" ||
			role == "Service Provider" || role == "service_provider" {
			return true
		}
	}
	return false
}

// OwnerAccessMiddleware specifically for owner-related endpoints
func OwnerAccessMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userRoles, _ := c.Get("user_roles")
		roles, ok := userRoles.([]string)
		if !ok {
			presentation.ErrorResponse(c, http.StatusInternalServerError,
				"Failed to process user roles", nil)
			c.Abort()
			return
		}

		// Property owners need additional filtering
		if isPropertyOwner(roles) {
			userID, _ := c.Get("user_id")
			ownerID := c.Param("ownerId")

			// If accessing specific owner, verify it's the user
			if ownerID != "" {
				userIDStr := ""
				switch v := userID.(type) {
				case string:
					userIDStr = v
				case uuid.UUID:
					userIDStr = v.String()
				}

				if ownerID != userIDStr {
					presentation.ErrorResponse(c, http.StatusForbidden,
						"Cannot access other owner's data", nil)
					c.Abort()
					return
				}
			}

			// Set filter for list operations
			c.Set("filter_by_owner", userID)
		}

		c.Next()
	}
}

// TenantAccessMiddleware specifically for tenant-related endpoints
func TenantAccessMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userRoles, _ := c.Get("user_roles")
		roles, ok := userRoles.([]string)
		if !ok {
			presentation.ErrorResponse(c, http.StatusInternalServerError,
				"Failed to process user roles", nil)
			c.Abort()
			return
		}

		// Tenants can only access their own data
		if isTenant(roles) {
			userID, _ := c.Get("user_id")
			tenantUserID := c.Param("tenantId")

			// If accessing specific tenant data, verify it's the user
			if tenantUserID != "" {
				userIDStr := ""
				switch v := userID.(type) {
				case string:
					userIDStr = v
				case uuid.UUID:
					userIDStr = v.String()
				}

				if tenantUserID != userIDStr {
					presentation.ErrorResponse(c, http.StatusForbidden,
						"Cannot access other tenant's data", nil)
					c.Abort()
					return
				}
			}

			// Set filter for tenant operations
			c.Set("filter_by_tenant_user", userID)
		}

		c.Next()
	}
}

// SystemAdminOnlyMiddleware restricts access to system administrators only
func SystemAdminOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Try to get processed user_roles first (set by DataAccessMiddleware)
		userRoles, exists := c.Get("user_roles")
		var roles []string

		if exists {
			if rolesSlice, ok := userRoles.([]string); ok {
				roles = rolesSlice
			}
		} else {
			// Fallback to reading roles directly from auth middleware
			directRoles, _ := c.Get("roles")
			if rolesSlice, ok := directRoles.([]string); ok {
				roles = rolesSlice
			} else if roleInterface, ok := directRoles.([]interface{}); ok {
				roles = make([]string, len(roleInterface))
				for i, r := range roleInterface {
					if str, ok := r.(string); ok {
						roles[i] = str
					}
				}
			}

			// Also check single role field for backward compatibility
			if len(roles) == 0 {
				if role, exists := c.Get("role"); exists {
					if roleStr, ok := role.(string); ok {
						roles = []string{roleStr}
					}
				}
			}
		}

		if len(roles) == 0 || !isSystemAdmin(roles) {
			presentation.ErrorResponse(c, http.StatusForbidden,
				"This operation requires system administrator privileges", nil)
			c.Abort()
			return
		}

		c.Next()
	}
}

// AgencyAdminOnlyMiddleware restricts access to agency administrators only
func AgencyAdminOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Use the shared resolver so this works both after DataAccessMiddleware (which sets user_roles)
		// and on the auth-only chains that only set the raw roles/role claims (e.g. /tenants/current/*).
		roles := rolesFromContext(c)
		if len(roles) == 0 || !isAgencyAdmin(roles) {
			presentation.ErrorResponse(c, http.StatusForbidden,
				"This operation requires agency administrator privileges", nil)
			c.Abort()
			return
		}

		c.Next()
	}
}

// CallerIsAgencyAdmin reports whether the caller is an agency administrator, for
// handlers that gate only part of a route (e.g. the agency-default commission).
func CallerIsAgencyAdmin(c *gin.Context) bool {
	return isAgencyAdmin(rolesFromContext(c))
}

// rolesFromContext resolves the caller's roles from gin context, tolerant of the two middleware chains:
// the processed user_roles (set by DataAccessMiddleware) first, else the raw roles/role claims set by the
// auth middleware. Mirrors the fallback SystemAdminOnlyMiddleware uses.
func rolesFromContext(c *gin.Context) []string {
	if v, exists := c.Get("user_roles"); exists {
		if roles, ok := v.([]string); ok && len(roles) > 0 {
			return roles
		}
	}
	if v, exists := c.Get("roles"); exists {
		switch rv := v.(type) {
		case []string:
			return rv
		case []interface{}:
			out := make([]string, 0, len(rv))
			for _, r := range rv {
				if s, ok := r.(string); ok {
					out = append(out, s)
				}
			}
			return out
		}
	}
	if v, exists := c.Get("role"); exists {
		if s, ok := v.(string); ok && s != "" {
			return []string{s}
		}
	}
	return nil
}

// FinancialAccessMiddleware restricts financial operations
func FinancialAccessMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userRoles, _ := c.Get("user_roles")
		roles, ok := userRoles.([]string)
		if !ok {
			presentation.ErrorResponse(c, http.StatusInternalServerError,
				"Failed to process user roles", nil)
			c.Abort()
			return
		}

		// Check if user has financial access
		hasAccess := isAgencyAdmin(roles) || isFinancialManager(roles)

		if !hasAccess {
			presentation.ErrorResponse(c, http.StatusForbidden,
				"This operation requires financial management privileges", nil)
			c.Abort()
			return
		}

		c.Next()
	}
}
