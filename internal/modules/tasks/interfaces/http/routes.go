package http

import (
	"github.com/gin-gonic/gin"

	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	sharedDomain "maagi/internal/shared/domain"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// Router registers all HTTP routes for the tasks module.
type Router struct {
	taskHandler *TaskHandler
	logger      sharedDomain.Logger
}

// NewRouter creates a new tasks module router.
func NewRouter(taskHandler *TaskHandler, logger sharedDomain.Logger) *Router {
	return &Router{taskHandler: taskHandler, logger: logger}
}

// RegisterRoutes registers /api/v1/tasks under router, gated by RequireAuth +
// tenant context + the tasks:read (GET) / tasks:write (POST/PATCH)
// permissions — granted to agency staff roles that manage day-to-day work
// (agency_owner/admin/manager, property_agent, leasing_agent,
// maintenance_coordinator); not portal/external roles.
func (rt *Router) RegisterRoutes(router *gin.Engine, authMw *authMiddleware.AuthMiddleware) {
	v1 := router.Group("/api/v1")
	v1.Use(authMw.RequireAuth())
	v1.Use(sharedMiddleware.TenantContextMiddleware())
	v1.Use(sharedMiddleware.DataAccessMiddleware())

	tasks := v1.Group("/tasks")
	tasks.GET("", authMw.RequirePermission("tasks", "read"), rt.taskHandler.ListTasks)
	tasks.GET("/:id", authMw.RequirePermission("tasks", "read"), rt.taskHandler.GetTask)
	tasks.POST("", authMw.RequirePermission("tasks", "write"), rt.taskHandler.CreateTask)
	tasks.PATCH("/:id", authMw.RequirePermission("tasks", "write"), rt.taskHandler.PatchTask)

	rt.logger.Info("Tasks module HTTP routes registered")
}
