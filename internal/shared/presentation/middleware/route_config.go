package middleware

import (
	"github.com/gin-gonic/gin"
)

// ConfigureRouteMiddleware sets up middleware for different route groups
func ConfigureRouteMiddleware(router *gin.Engine) {
	// Global middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Public routes (no auth required)
		// public := v1.Group("/public")
		// {
		// 	// Health check, version info, etc.
		// }

		// Authenticated routes
		auth := v1.Group("/")
		auth.Use(AuthMiddleware())
		auth.Use(TenantContextMiddleware())
		auth.Use(DataAccessMiddleware())
		{
			// System Admin routes
			systemAdmin := auth.Group("/system")
			systemAdmin.Use(SystemAdminOnlyMiddleware())
			{
				// Platform management endpoints
				systemAdmin.GET("/overview", nil) // handlers would be added
				systemAdmin.GET("/tenants", nil)
				systemAdmin.GET("/analytics", nil)
			}

			// User management (System Admin)
			users := auth.Group("/users")
			users.Use(SystemAdminOnlyMiddleware())
			{
				users.GET("", nil)        // List all users (by tenant)
				users.GET("/:id", nil)    // Get user details
				users.POST("", nil)       // Create user
				users.PUT("/:id", nil)    // Update user
				users.DELETE("/:id", nil) // Delete user
			}

			// Role management (System Admin)
			roles := auth.Group("/roles")
			roles.Use(SystemAdminOnlyMiddleware())
			{
				roles.GET("", nil)        // List roles
				roles.GET("/:id", nil)    // Get role details
				roles.POST("", nil)       // Create role
				roles.PUT("/:id", nil)    // Update role
				roles.DELETE("/:id", nil) // Delete role
			}

			// Agency routes (Agency Admin, Managers, Property Owners)
			agency := auth.Group("/agency")
			{
				// Agency overview (Agency Admin only)
				agency.GET("/overview", AgencyAdminOnlyMiddleware(), nil)
				agency.GET("/dashboard", nil) // Available to all agency users

				// Owner management
				owners := agency.Group("/owners")
				owners.Use(OwnerAccessMiddleware())
				{
					owners.GET("", nil)        // List owners (filtered by role)
					owners.GET("/:ownerId", nil)    // Get owner details
					owners.POST("", AgencyAdminOnlyMiddleware(), nil)       // Create owner (Admin only)
					owners.PUT("/:ownerId", AgencyAdminOnlyMiddleware(), nil)    // Update owner (Admin only)
					owners.DELETE("/:ownerId", AgencyAdminOnlyMiddleware(), nil) // Delete owner (Admin only)

					// Owner-specific data
					owners.GET("/:ownerId/properties", nil)
					owners.GET("/:ownerId/financials", nil)
					owners.GET("/:ownerId/statements", nil)
					owners.GET("/:ownerId/tax", nil)
				}

				// Property management
				properties := agency.Group("/properties")
				{
					properties.GET("", nil)        // List properties (filtered by role)
					properties.GET("/:propertyId", nil)    // Get property details
					properties.POST("", nil)       // Create property
					properties.PUT("/:propertyId", nil)    // Update property
					properties.DELETE("/:propertyId", AgencyAdminOnlyMiddleware(), nil) // Delete property
				}

				// Financial operations
				financial := agency.Group("/financial")
				financial.Use(FinancialAccessMiddleware())
				{
					financial.GET("/overview", nil)
					financial.GET("/payments", nil)
					financial.POST("/payments", nil)
					financial.GET("/statements", nil)
					financial.POST("/statements/generate", nil)
					financial.GET("/commissions", nil)
					financial.POST("/commissions/calculate", nil)
					financial.GET("/transfers", nil)
					financial.POST("/transfers", nil)
				}

				// Tax management
				tax := agency.Group("/tax")
				{
					tax.GET("/notices", nil)        // All agency users can view
					tax.GET("/notices/:id", nil)
					tax.POST("/notices", FinancialAccessMiddleware(), nil)       // Financial access required
					tax.PUT("/notices/:id", FinancialAccessMiddleware(), nil)
					tax.GET("/payments", nil)
					tax.POST("/payments", FinancialAccessMiddleware(), nil)
				}
			}

			// Property Owner specific routes
			myProperties := auth.Group("/my")
			myProperties.Use(OwnerAccessMiddleware())
			{
				myProperties.GET("/overview", nil)
				myProperties.GET("/properties", nil)
				myProperties.GET("/properties/:propertyId", nil)
				myProperties.GET("/financials", nil)
				myProperties.GET("/statements", nil)
				myProperties.GET("/tax/notices", nil)
				myProperties.GET("/tax/payments", nil)
				myProperties.GET("/documents", nil)
			}

			// Tenant/Renter routes
			tenant := auth.Group("/tenant")
			tenant.Use(TenantAccessMiddleware())
			{
				tenant.GET("/dashboard", nil)
				tenant.GET("/property", nil)
				tenant.GET("/lease", nil)
				
				// Rent payments
				tenant.GET("/payments", nil)
				tenant.POST("/payments", nil)
				tenant.GET("/payments/history", nil)
				tenant.GET("/payments/methods", nil)
				tenant.POST("/payments/methods", nil)
				
				// Maintenance
				tenant.GET("/maintenance", nil)
				tenant.POST("/maintenance", nil)
				tenant.GET("/maintenance/:id", nil)
				tenant.PUT("/maintenance/:id", nil)
				
				// Documents
				tenant.GET("/documents", nil)
				tenant.POST("/documents", nil)
				tenant.DELETE("/documents/:id", nil)
				
				// Notifications
				tenant.GET("/notifications", nil)
				tenant.PUT("/notifications/:id/read", nil)
				
				// Profile
				tenant.GET("/profile", nil)
				tenant.PUT("/profile", nil)
			}

			// Reports (various access levels)
			reports := auth.Group("/reports")
			{
				// System reports (System Admin only)
				reports.GET("/system", SystemAdminOnlyMiddleware(), nil)
				reports.GET("/tenant-analytics", SystemAdminOnlyMiddleware(), nil)
				
				// Agency reports (Agency Admin and Managers)
				reports.GET("/agency", AgencyAdminOnlyMiddleware(), nil)
				reports.GET("/financial", FinancialAccessMiddleware(), nil)
				
				// Owner reports (accessible by owners for their own data)
				reports.GET("/owner/:ownerId", OwnerAccessMiddleware(), nil)
			}
		}
	}
}

// ApplyMiddlewareToRouteGroup applies appropriate middleware based on the route group
func ApplyMiddlewareToRouteGroup(group *gin.RouterGroup, middlewareType string) {
	switch middlewareType {
	case "auth":
		group.Use(AuthMiddleware())
		group.Use(TenantContextMiddleware())
		group.Use(DataAccessMiddleware())
	case "system_admin":
		group.Use(AuthMiddleware())
		group.Use(TenantContextMiddleware())
		group.Use(DataAccessMiddleware())
		group.Use(SystemAdminOnlyMiddleware())
	case "agency_admin":
		group.Use(AuthMiddleware())
		group.Use(TenantContextMiddleware())
		group.Use(DataAccessMiddleware())
		group.Use(AgencyAdminOnlyMiddleware())
	case "financial":
		group.Use(AuthMiddleware())
		group.Use(TenantContextMiddleware())
		group.Use(DataAccessMiddleware())
		group.Use(FinancialAccessMiddleware())
	case "owner":
		group.Use(AuthMiddleware())
		group.Use(TenantContextMiddleware())
		group.Use(DataAccessMiddleware())
		group.Use(OwnerAccessMiddleware())
	case "tenant":
		group.Use(AuthMiddleware())
		group.Use(TenantContextMiddleware())
		group.Use(DataAccessMiddleware())
		group.Use(TenantAccessMiddleware())
	default:
		// Default to auth only
		group.Use(AuthMiddleware())
		group.Use(TenantContextMiddleware())
	}
}

// Example of how to use in main router setup:
//
// func SetupRouter() *gin.Engine {
//     router := gin.Default()
//     
//     // Configure all middleware
//     middleware.ConfigureRouteMiddleware(router)
//     
//     // Or apply to specific groups
//     v1 := router.Group("/api/v1")
//     
//     systemGroup := v1.Group("/system")
//     middleware.ApplyMiddlewareToRouteGroup(systemGroup, "system_admin")
//     
//     tenantGroup := v1.Group("/tenant")
//     middleware.ApplyMiddlewareToRouteGroup(tenantGroup, "tenant")
//     
//     return router
// }