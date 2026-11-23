package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/maintenance/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupRenterMaintenanceRoutes registers the renter-portal maintenance
// endpoints under /api/v1/renters/me/maintenance. They are own-scoped in the
// service (renter identity comes only from the auth context), which is why the
// renter persona is NOT allowed onto the agency /api/v1/maintenance/* routes.
func SetupRenterMaintenanceRoutes(
	r *gin.Engine,
	authMiddleware *middleware.AuthMiddleware,
	handler *handlers.RenterMaintenanceHandler,
) {
	g := r.Group("/api/v1/renters/me/maintenance")
	g.Use(authMiddleware.RequireAuth())
	g.Use(sharedMiddleware.TenantContextMiddleware())
	g.Use(sharedMiddleware.DataAccessMiddleware())

	g.GET("", handler.ListMyMaintenance)
	g.POST("", handler.CreateMyMaintenance)
	g.GET("/:id", handler.GetMyMaintenanceRequest)
	// PATCH-with-action (project convention: no action verbs in URLs).
	g.PATCH("/:id", handler.PatchMyMaintenanceRequest)
	g.PUT("/:id/rating", handler.RateMyMaintenanceRequest)
}
