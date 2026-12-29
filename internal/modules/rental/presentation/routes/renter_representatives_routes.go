package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/rental/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupRenterRepresentativeRoutes registers a renter's representatives routes (owner and renter onboarding
// redesign §3.4) with the renter routes' authentication, tenant and data access middleware; changes need
// the renters write permission, like the renter itself.
func SetupRenterRepresentativeRoutes(r *gin.Engine, h *handlers.RenterRepresentativesHandler, authMiddleware *middleware.AuthMiddleware) {
	api := r.Group("/api/v1")
	api.Use(authMiddleware.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())
	reps := api.Group("/renters/:id/representatives")
	write := authMiddleware.RequirePermission("renters", "write")
	reps.GET("", h.List)
	reps.POST("", write, h.Create)
	reps.PATCH("/:representative_id", write, h.Patch)
	reps.DELETE("/:representative_id", write, h.Delete)
}
