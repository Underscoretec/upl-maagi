package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
	infraScheduler "maagi/internal/shared/infrastructure/scheduler"
	"maagi/internal/shared/interfaces/http/scheduling/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// ScheduleRoutes registers all schedule-related routes
type ScheduleRoutes struct {
	definitionHandler *handlers.ScheduleDefinitionHandler
	scheduleHandler   *handlers.TenantScheduleHandler
}

// NewScheduleRoutes creates a new schedule routes instance
func NewScheduleRoutes(
	schedulerService *services.UniversalSchedulerService,
	executionService *services.ScheduleExecutionService,
	scheduleDefRepo scheduling.ScheduleDefinitionRepository,
	tenantScheduleRepo scheduling.TenantScheduleRepository,
	executionRepo scheduling.ScheduleExecutionRepository,
	executor *infraScheduler.ScheduleExecutorImpl,
	logger domain.Logger,
) *ScheduleRoutes {
	return &ScheduleRoutes{
		definitionHandler: handlers.NewScheduleDefinitionHandler(scheduleDefRepo, logger),
		scheduleHandler: handlers.NewTenantScheduleHandler(
			schedulerService,
			executionService,
			scheduleDefRepo,
			tenantScheduleRepo,
			executionRepo,
			executor,
			logger,
		),
	}
}

// RegisterRoutes registers all schedule routes with authentication middleware
func (r *ScheduleRoutes) RegisterRoutes(router *gin.RouterGroup) {
	// Schedule Definition Routes (read-only, no tenant isolation needed)
	definitions := router.Group("/schedules/definitions")
	{
		definitions.GET("", r.definitionHandler.ListDefinitions)
		definitions.GET("/:type", r.definitionHandler.GetDefinition)
	}

	// Tenant Schedule Routes (tenant-isolated, requires authentication)
	schedules := router.Group("/schedules")
	{
		// Schedule CRUD
		schedules.POST("", r.scheduleHandler.CreateSchedule)
		schedules.GET("", r.scheduleHandler.ListSchedules)
		schedules.GET("/upcoming", r.scheduleHandler.GetUpcoming)
		schedules.GET("/:id", r.scheduleHandler.GetSchedule)
		schedules.PUT("/:id", r.scheduleHandler.UpdateSchedule)
		schedules.DELETE("/:id", r.scheduleHandler.DeleteSchedule)

		// Calendar Event Routes
		schedules.GET("/calendar", r.scheduleHandler.GetCalendarEvents)
		schedules.POST("/events", r.scheduleHandler.CreateCalendarEvent)

		// Schedule Operations
		schedules.POST("/:id/pause", r.scheduleHandler.PauseSchedule)
		schedules.POST("/:id/resume", r.scheduleHandler.ResumeSchedule)
		schedules.POST("/:id/test", r.scheduleHandler.TestNotification)
		schedules.POST("/:id/run-now", r.scheduleHandler.RunNow)
		schedules.POST("/run-due", r.scheduleHandler.RunAllDue)

		// Schedule History
		schedules.GET("/:id/history", r.scheduleHandler.GetHistory)
	}

	// Cron scheduler status — platform-admin operational introspection. Moved off
	// the public /schedules/debug/* surface onto /admin with a SystemAdminOnly gate
	// (router already applies RequireAuth + tenant context).
	adminScheduling := router.Group("/admin/scheduling")
	adminScheduling.Use(sharedMiddleware.SystemAdminOnlyMiddleware())
	adminScheduling.GET("/cron-status", r.scheduleHandler.GetCronStatus)
}

// RegisterPublicRoutes registers public schedule routes (if any)
func (r *ScheduleRoutes) RegisterPublicRoutes(router *gin.RouterGroup) {
	// Currently no public schedule routes
	// This method is here for future extensibility
}

// RegisterWithPermissions registers routes with permission middleware
func (r *ScheduleRoutes) RegisterWithPermissions(
	router *gin.RouterGroup,
	authMiddleware gin.HandlerFunc,
	tenantMiddleware gin.HandlerFunc,
	permissionMiddleware func(permission string) gin.HandlerFunc,
) {
	// Apply authentication and tenant middleware to all schedule routes
	scheduleGroup := router.Group("/schedules")
	scheduleGroup.Use(authMiddleware, tenantMiddleware)

	// Schedule Definition Routes (read permission)
	definitions := scheduleGroup.Group("/definitions")
	definitions.Use(permissionMiddleware("schedules:read"))
	{
		definitions.GET("", r.definitionHandler.ListDefinitions)
		definitions.GET("/:type", r.definitionHandler.GetDefinition)
	}

	// Schedule Management Routes
	scheduleManagement := scheduleGroup.Group("")
	{
		// Read operations
		scheduleManagement.GET("", permissionMiddleware("schedules:read"), r.scheduleHandler.ListSchedules)
		scheduleManagement.GET("/upcoming", permissionMiddleware("schedules:read"), r.scheduleHandler.GetUpcoming)
		scheduleManagement.GET("/calendar", permissionMiddleware("schedules:read"), r.scheduleHandler.GetCalendarEvents)
		scheduleManagement.GET("/:id", permissionMiddleware("schedules:read"), r.scheduleHandler.GetSchedule)
		scheduleManagement.GET("/:id/history", permissionMiddleware("schedules:read"), r.scheduleHandler.GetHistory)

		// Write operations
		scheduleManagement.POST("", permissionMiddleware("schedules:write"), r.scheduleHandler.CreateSchedule)
		scheduleManagement.POST("/events", permissionMiddleware("schedules:write"), r.scheduleHandler.CreateCalendarEvent)
		scheduleManagement.PUT("/:id", permissionMiddleware("schedules:write"), r.scheduleHandler.UpdateSchedule)
		scheduleManagement.DELETE("/:id", permissionMiddleware("schedules:write"), r.scheduleHandler.DeleteSchedule)

		// Control operations
		scheduleManagement.POST("/:id/pause", permissionMiddleware("schedules:write"), r.scheduleHandler.PauseSchedule)
		scheduleManagement.POST("/:id/resume", permissionMiddleware("schedules:write"), r.scheduleHandler.ResumeSchedule)
		scheduleManagement.POST("/:id/test", permissionMiddleware("schedules:test"), r.scheduleHandler.TestNotification)
		scheduleManagement.POST("/:id/run-now", permissionMiddleware("schedules:write"), r.scheduleHandler.RunNow)
		scheduleManagement.POST("/run-due", permissionMiddleware("schedules:write"), r.scheduleHandler.RunAllDue)
	}
}
