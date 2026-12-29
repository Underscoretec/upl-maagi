package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/owner/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupOwnerRepresentativeRoutes registers an owner's representatives routes (owner and renter onboarding
// redesign §3.4) with the owner routes' authentication, tenant and data access middleware.
func SetupOwnerRepresentativeRoutes(r *gin.Engine, h *handlers.OwnerRepresentativesHandler) {
	api := r.Group("/api/v1")
	api.Use(sharedMiddleware.AuthMiddleware())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())
	reps := api.Group("/owners/:id/representatives")
	reps.GET("", h.List)
	reps.POST("", h.Create)
	reps.PATCH("/:representative_id", h.Patch)
	reps.DELETE("/:representative_id", h.Delete)
}
