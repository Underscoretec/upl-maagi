package routes

import (
	"github.com/gin-gonic/gin"
	
	"maagi/internal/modules/user/presentation/handlers"
	"maagi/internal/modules/user/presentation/middleware"
)

// UserRoutes handles user module route registration
type UserRoutes struct {
	preferencesHandler       *handlers.UserPreferencesHandler
	communicationHandler     *handlers.UserCommunicationHandler
	activityHandler          *handlers.UserActivityHandler
	onboardingProgressHandler *handlers.OnboardingProgressHandler
}

// NewUserRoutes creates a new user routes instance
func NewUserRoutes(
	preferencesHandler *handlers.UserPreferencesHandler,
	communicationHandler *handlers.UserCommunicationHandler,
	activityHandler *handlers.UserActivityHandler,
	onboardingProgressHandler *handlers.OnboardingProgressHandler,
) *UserRoutes {
	return &UserRoutes{
		preferencesHandler:       preferencesHandler,
		communicationHandler:     communicationHandler,
		activityHandler:          activityHandler,
		onboardingProgressHandler: onboardingProgressHandler,
	}
}

// RegisterRoutes registers all user module routes
func (r *UserRoutes) RegisterRoutes(router *gin.RouterGroup) {
	// Apply middleware
	userGroup := router.Group("/users")
	userGroup.Use(middleware.TenantMiddleware("test-jwt-secret"))
	userGroup.Use(middleware.UserValidation())

	// User Preferences Routes
	r.registerPreferencesRoutes(userGroup)

	// User Communication Routes
	r.registerCommunicationRoutes(userGroup, router)

	// User Activity Routes
	r.registerActivityRoutes(userGroup, router)

	// Onboarding Progress Routes
	r.registerOnboardingProgressRoutes(userGroup, router)
}

// registerPreferencesRoutes registers user preferences routes
func (r *UserRoutes) registerPreferencesRoutes(userGroup *gin.RouterGroup) {
	// Individual user preferences
	userGroup.GET("/:id/preferences", r.preferencesHandler.GetPreferences)
	userGroup.PUT("/:id/preferences/ui", r.preferencesHandler.UpdateUIPreferences)
	userGroup.PUT("/:id/preferences/notifications", r.preferencesHandler.UpdateNotificationPreferences)
	userGroup.PUT("/:id/preferences/working-hours", r.preferencesHandler.UpdateWorkingHours)
	
	// Saved searches
	userGroup.POST("/:id/preferences/saved-searches", r.preferencesHandler.AddSavedSearch)
	userGroup.DELETE("/:id/preferences/saved-searches/:searchId", r.preferencesHandler.RemoveSavedSearch)
	userGroup.POST("/:id/preferences/saved-searches/:searchId/use", r.preferencesHandler.UseSavedSearch)
	
	// Recent searches
	userGroup.POST("/:id/preferences/recent-searches", r.preferencesHandler.AddRecentSearch)
	
	// Dashboard management
	userGroup.PUT("/:id/preferences/dashboard-layout", r.preferencesHandler.UpdateDashboardLayout)
	
	// Favorite reports
	userGroup.POST("/:id/preferences/favorite-reports", r.preferencesHandler.AddFavoriteReport)
	userGroup.DELETE("/:id/preferences/favorite-reports/:reportId", r.preferencesHandler.RemoveFavoriteReport)
	
	// Utility endpoints
	userGroup.GET("/:id/working-status", r.preferencesHandler.IsUserWorkingNow)
	userGroup.POST("/:id/preferences/reset", r.preferencesHandler.ResetToDefaults)
	
	// Bulk operations
	userGroup.GET("/preferences/theme/:theme", r.preferencesHandler.GetUsersByTheme)
	userGroup.GET("/preferences/language/:language", r.preferencesHandler.GetUsersByLanguage)
	userGroup.PUT("/preferences/notifications/bulk", r.preferencesHandler.BulkUpdateNotifications)
}

// registerCommunicationRoutes registers user communication routes
func (r *UserRoutes) registerCommunicationRoutes(userGroup *gin.RouterGroup, router *gin.RouterGroup) {
	// User-specific communication routes
	userGroup.POST("/:id/communications", r.communicationHandler.TrackCommunication)
	userGroup.GET("/:id/communications", r.communicationHandler.GetUserCommunications)
	userGroup.GET("/:id/communications/stats", r.communicationHandler.GetCommunicationStatistics)
	
	// Communication management routes (global)
	commGroup := router.Group("/communications")
	commGroup.Use(middleware.TenantMiddleware("test-jwt-secret"))
	
	// Status updates
	commGroup.PUT("/:id/sent", r.communicationHandler.MarkAsSent)
	commGroup.PUT("/:id/delivered", r.communicationHandler.MarkAsDelivered)
	commGroup.PUT("/:id/read", r.communicationHandler.MarkAsRead)
	commGroup.PUT("/:id/clicked", r.communicationHandler.MarkAsClicked)
	commGroup.PUT("/:id/failed", r.communicationHandler.MarkAsFailed)
	commGroup.PUT("/:id/bounced", r.communicationHandler.MarkAsBounced)
	
	// Communication management
	commGroup.POST("/:id/retry", r.communicationHandler.ScheduleRetry)
	commGroup.POST("/:id/attachments", r.communicationHandler.AddAttachment)
	commGroup.DELETE("/:id/attachments/:attachmentId", r.communicationHandler.RemoveAttachment)
	commGroup.POST("/:id/tags", r.communicationHandler.AddTag)
	commGroup.DELETE("/:id/tags/:tag", r.communicationHandler.RemoveTag)
	
	// Analytics
	commGroup.GET("/:id/metrics", r.communicationHandler.GetDeliveryMetrics)
}

// registerActivityRoutes registers user activity routes
func (r *UserRoutes) registerActivityRoutes(userGroup *gin.RouterGroup, router *gin.RouterGroup) {
	// User-specific activity routes
	userGroup.POST("/:id/activities", r.activityHandler.TrackActivity)
	userGroup.GET("/:id/activities", r.activityHandler.GetUserActivities)
	userGroup.GET("/:id/activities/analytics", r.activityHandler.GetUserAnalytics)
	userGroup.POST("/:id/activities/detect-suspicious", r.activityHandler.DetectSuspiciousActivity)
	
	// Global activity routes
	activityGroup := router.Group("/activities")
	activityGroup.Use(middleware.TenantMiddleware("test-jwt-secret"))
	
	// Activity filtering and search
	activityGroup.GET("", r.activityHandler.GetActivitiesByFilters)
	activityGroup.GET("/high-risk", r.activityHandler.GetHighRiskActivities)
	activityGroup.GET("/suspicious", r.activityHandler.GetSuspiciousActivities)
	activityGroup.GET("/search", r.activityHandler.SearchActivities)
	
	// Activity management
	activityGroup.PUT("/:id/complete", r.activityHandler.CompleteActivity)
	activityGroup.PUT("/:id/fail", r.activityHandler.FailActivity)
	activityGroup.POST("/:id/security-flags", r.activityHandler.AddSecurityFlag)
	
	// Audit and compliance
	activityGroup.GET("/audit/:resourceType/:resourceId", r.activityHandler.GetAuditTrail)
	activityGroup.GET("/compliance-report", r.activityHandler.GenerateComplianceReport)
	
	// Analytics
	activityGroup.GET("/analytics/security", r.activityHandler.GetSecurityAnalytics)
	activityGroup.GET("/analytics/performance", r.activityHandler.GetPerformanceMetrics)
}

// registerOnboardingProgressRoutes registers onboarding progress routes
func (r *UserRoutes) registerOnboardingProgressRoutes(userGroup *gin.RouterGroup, router *gin.RouterGroup) {
	// User-specific onboarding routes (authenticated)
	userGroup.GET("/me/onboarding-progress", r.onboardingProgressHandler.GetOnboardingProgress)
	userGroup.POST("/me/onboarding-progress", r.onboardingProgressHandler.InitializeOnboarding)
	userGroup.PATCH("/me/onboarding-progress/step", r.onboardingProgressHandler.UpdateCurrentStep)
	userGroup.POST("/me/onboarding-progress/milestones/:milestone", r.onboardingProgressHandler.MarkMilestoneComplete)
	userGroup.PATCH("/me/onboarding-progress/milestones", r.onboardingProgressHandler.UpdateMilestones)
	userGroup.POST("/me/onboarding-progress/dismiss", r.onboardingProgressHandler.DismissOnboarding)
	userGroup.POST("/me/onboarding-progress/complete", r.onboardingProgressHandler.CompleteOnboarding)

	// Tenant-wide onboarding statistics (admin only)
	tenantGroup := router.Group("/tenants/current")
	tenantGroup.Use(middleware.TenantMiddleware("test-jwt-secret"))
	tenantGroup.GET("/onboarding-stats", r.onboardingProgressHandler.GetCompletionStats)
}