package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/rental/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupMoveEventRoutes wires the Move-ins/Move-outs operations workspace.
// Read gated on move:view, writes on move:manage. The handover roles
// (property_manager, leasing_agent, maintenance_coordinator, agency_manager,
// office_manager, admins) hold these per the access matrix; renter-portal
// checklists keep their own /renters/me endpoints.
func SetupMoveEventRoutes(r *gin.Engine, moveHandler *handlers.MoveEventHandler, authMiddleware *middleware.AuthMiddleware) {
	if moveHandler == nil {
		return
	}

	api := r.Group("/api/v1")
	api.Use(authMiddleware.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	api.GET("/move-events/summary", authMiddleware.RequirePermission("move", "view"), moveHandler.Summary)
	// Agency-wide template configuration (the editor) is gated on move:configure —
	// an admin-tier action, distinct from running a handover (move:manage).
	api.GET("/move-events/inspection-template/override", authMiddleware.RequirePermission("move", "configure"), moveHandler.GetInspectionTemplateOverride)
	// The template override is versioned tenant config: a justification is required.
	api.PUT("/move-events/inspection-template/override", authMiddleware.RequirePermission("move", "configure"), sharedMiddleware.RequireChangeReason(), moveHandler.SaveInspectionTemplateOverride)
	api.DELETE("/move-events/inspection-template/override", authMiddleware.RequirePermission("move", "configure"), sharedMiddleware.RequireChangeReason(), moveHandler.ResetInspectionTemplateOverride)
	api.GET("/move-events/inspection-template", authMiddleware.RequirePermission("move", "view"), moveHandler.InspectionTemplate)
	api.GET("/move-events", authMiddleware.RequirePermission("move", "view"), moveHandler.List)
	api.GET("/move-events/:id", authMiddleware.RequirePermission("move", "view"), moveHandler.Get)
	api.POST("/move-events", authMiddleware.RequirePermission("move", "manage"), moveHandler.Create)
	api.PATCH("/move-events/:id", authMiddleware.RequirePermission("move", "manage"), moveHandler.Update)
	api.PUT("/move-events/:id/condition-report", authMiddleware.RequirePermission("move", "manage"), moveHandler.SaveConditionReport)
	api.POST("/move-events/:id/condition-report/sign", authMiddleware.RequirePermission("move", "manage"), moveHandler.SignConditionReport)
	api.POST("/move-events/:id/meter-readings", authMiddleware.RequirePermission("move", "manage"), moveHandler.AddMeterReading)
	api.POST("/move-events/:id/keys", authMiddleware.RequirePermission("move", "manage"), moveHandler.AddKeyCustody)
}
