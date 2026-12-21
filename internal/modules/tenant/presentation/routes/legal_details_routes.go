package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tenant/presentation/handlers"
	"maagi/internal/shared/presentation/middleware"
)

// LegalDetailsRoutes registers PUT /api/v1/tenants/current/legal-details
// (agency admins only), with the same middleware as the other
// /tenants/current routes. Separate from TenantRoutes because it needs the
// country form resolver, built later in the module's route registration.
func LegalDetailsRoutes(r *gin.RouterGroup, h *handlers.LegalDetailsHandler, authMiddleware gin.HandlerFunc) {
	current := r.Group("/tenants/current")
	current.Use(authMiddleware)
	current.Use(middleware.TenantContextMiddleware())
	current.PUT("/legal-details", middleware.AgencyAdminOnlyMiddleware(), h.Save)
}
