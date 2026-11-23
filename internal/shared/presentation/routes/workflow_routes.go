package routes

import (
	"maagi/internal/shared/presentation/handlers"
	"maagi/internal/shared/presentation/middleware"

	"github.com/gin-gonic/gin"
)

// WorkflowRoutes registers workflow configuration endpoints.
// All endpoints require authentication and tenant context.
func WorkflowRoutes(r *gin.RouterGroup, handler *handlers.WorkflowConfigHandler, authMiddleware gin.HandlerFunc) {
	// API-namespace migration: tenant workflow overrides → /settings/workflows
	// (the platform workflow-definitions live under /admin/config/workflow-definitions).
	workflows := r.Group("/settings/workflows")
	workflows.Use(authMiddleware)
	workflows.Use(middleware.TenantContextMiddleware())
	workflows.Use(middleware.RequireChangeReason()) // overrides are versioned tenant config
	{
		workflows.GET("", handler.ListWorkflows)
		workflows.GET("/:workflowType/effective", handler.GetEffectiveWorkflow)
		workflows.PUT("/:workflowType/overrides", handler.SaveOverrides)
	}
}

// AdminWorkflowRoutes registers platform-level workflow definition management endpoints.
// All endpoints require authentication, tenant context, and system administrator access.
//
// API-namespace migration: relocated /admin/workflow-definitions →
// /admin/config/workflow-definitions. These manage the GLOBAL workflow state
// machines (config.workflow_definitions, no tenant_id) — platform config, so they
// group under /admin/config/* with the other platform configuration. The tenant
// WorkflowRoutes (/workflows overrides) move separately to /settings/workflows.
func AdminWorkflowRoutes(r *gin.RouterGroup, handler *handlers.AdminWorkflowHandler, authMiddleware gin.HandlerFunc) {
	group := r.Group("/admin/config/workflow-definitions")
	group.Use(authMiddleware)
	group.Use(middleware.TenantContextMiddleware())
	group.Use(middleware.SystemAdminOnlyMiddleware())
	{
		group.GET("", handler.ListAll)
		group.GET("/:id", handler.GetByID)
		group.POST("", handler.Create)
		group.PUT("/:id", handler.Update)
		group.DELETE("/:id", handler.Delete)
	}
}
