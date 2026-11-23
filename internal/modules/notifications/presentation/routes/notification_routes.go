package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/auth/application/services"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/notifications/application/interfaces"
	notificationServices "maagi/internal/modules/notifications/application/services"
	"maagi/internal/modules/notifications/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupNotificationRoutes sets up all notification-related routes
// Handlers are passed as parameters (created by NotificationModule)
// Following Pattern B: Handler-Based Route Setup
func SetupNotificationRoutes(
	r *gin.Engine,
	notificationHandler *handlers.NotificationHandler,
	preferencesHandler *handlers.NotificationPreferencesHandler,
	notificationService *notificationServices.NotificationService,
	emailService interfaces.EmailService,
	smsService interfaces.SMSService,
	authService *services.AuthService,
	authzService *services.AuthorizationService,
) {
	// Initialize authentication middleware
	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)

	// Public health endpoint (no auth required)
	r.GET("/api/v1/notifications/health", notificationHandler.Health)

	// Authenticated routes
	api := r.Group("/api/v1/notifications")
	api.Use(authMiddle.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	// Notification endpoints
	{
		// Send notifications
		api.POST("", authMiddle.RequirePermission("notifications", "create"), notificationHandler.SendNotification)
		api.POST("/bulk", authMiddle.RequirePermission("notifications", "create"), notificationHandler.SendBulkNotifications)

		// Get notifications
		api.GET("", notificationHandler.GetNotifications)
		api.GET("/unread-count", notificationHandler.GetUnreadCount)
		api.GET("/:id", notificationHandler.GetNotification)

		// Mark as read
		api.PUT("/:id/read", notificationHandler.MarkAsRead)
		api.PUT("/bulk-read", notificationHandler.BulkMarkAsRead)

		// Statistics (admin/manager only)
		api.GET("/stats", authMiddle.RequirePermission("reports", "view"), notificationHandler.GetStats)
	}

	// Preference endpoints
	preferencesGroup := api.Group("/preferences")
	{
		// Get and update preferences
		preferencesGroup.GET("", preferencesHandler.GetPreferences)
		preferencesGroup.PUT("", preferencesHandler.UpdatePreferences)

		// Specific preference updates
		preferencesGroup.PUT("/channels", preferencesHandler.UpdateChannelPreferences)
		preferencesGroup.PUT("/types", preferencesHandler.UpdateTypePreferences)

		// Reset to defaults
		preferencesGroup.POST("/reset", preferencesHandler.ResetToDefaults)
	}

	// Template endpoints (admin only - to be implemented)
	templateGroup := api.Group("/templates")
	templateGroup.Use(authMiddle.RequirePermission("system", "admin"))
	{
		// Placeholder routes for template management
		templateGroup.GET("", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"success": true,
				"message": "Template management endpoints coming soon",
				"data": gin.H{
					"available_operations": []string{
						"GET /templates - List templates",
						"POST /templates - Create template",
						"GET /templates/:id - Get template",
						"PUT /templates/:id - Update template",
						"DELETE /templates/:id - Delete template",
						"POST /templates/:id/set-default - Set as default",
					},
				},
			})
		})

		templateGroup.POST("", func(c *gin.Context) {
			c.JSON(501, gin.H{
				"success": false,
				"message": "Template creation not yet implemented",
			})
		})

		templateGroup.GET("/:id", func(c *gin.Context) {
			c.JSON(501, gin.H{
				"success": false,
				"message": "Template retrieval not yet implemented",
			})
		})

		templateGroup.PUT("/:id", func(c *gin.Context) {
			c.JSON(501, gin.H{
				"success": false,
				"message": "Template update not yet implemented",
			})
		})

		templateGroup.DELETE("/:id", func(c *gin.Context) {
			c.JSON(501, gin.H{
				"success": false,
				"message": "Template deletion not yet implemented",
			})
		})
	}

	// Webhook endpoints for delivery status updates (no auth required)
	webhookGroup := r.Group("/api/v1/notifications/webhooks")
	{
		// Email delivery status webhooks
		webhookGroup.POST("/email/:provider", func(c *gin.Context) {
			provider := c.Param("provider")
			c.JSON(200, gin.H{
				"success":  true,
				"message":  "Email webhook received",
				"provider": provider,
				"note":     "Webhook processing not yet implemented",
			})
		})

		// SMS delivery status webhooks
		webhookGroup.POST("/sms/:provider", func(c *gin.Context) {
			provider := c.Param("provider")
			c.JSON(200, gin.H{
				"success":  true,
				"message":  "SMS webhook received",
				"provider": provider,
				"note":     "Webhook processing not yet implemented",
			})
		})

		// Push notification status webhooks
		webhookGroup.POST("/push/:provider", func(c *gin.Context) {
			provider := c.Param("provider")
			c.JSON(200, gin.H{
				"success":  true,
				"message":  "Push webhook received",
				"provider": provider,
				"note":     "Webhook processing not yet implemented",
			})
		})
	}
}

// SetupChannelStatusRoute registers GET /api/v1/notifications/channels: the
// platform's message channels (email, SMS, WhatsApp) for the agency's
// Integrations screen. Any signed-in staff member of a tenant may read it.
func SetupChannelStatusRoute(
	r *gin.Engine,
	h *handlers.ChannelStatusHandler,
	authService *services.AuthService,
	authzService *services.AuthorizationService,
) {
	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)
	g := r.Group("/api/v1/notifications")
	g.Use(authMiddle.RequireAuth())
	g.Use(sharedMiddleware.TenantContextMiddleware())
	g.Use(sharedMiddleware.DataAccessMiddleware())
	g.GET("/channels", h.GetChannels)
}
