package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/owner/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupOwnerSuccessionRoutes registers an owner's succession routes (owner and renter onboarding redesign
// §3.5) with the owner routes' authentication, tenant and data access middleware.
func SetupOwnerSuccessionRoutes(r *gin.Engine, h *handlers.OwnerSuccessionHandler) {
	api := r.Group("/api/v1")
	api.Use(sharedMiddleware.AuthMiddleware())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())
	succession := api.Group("/owners/:id/succession")
	succession.GET("", h.Get)
	succession.PUT("", h.Put)
	succession.PATCH("", h.Patch)
}
