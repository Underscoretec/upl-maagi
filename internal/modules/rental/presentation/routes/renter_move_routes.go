package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/presentation/handlers"
	"maagi/internal/shared/presentation/middleware"
)

// SetupRenterMoveRoutes registers the renter-portal view of the move-in/move-out
// exit inspection under /api/v1/renters/me/move-events. Own-scoped (persona-gated,
// NOT permission-gated): the same Auth + TenantContext + DataAccess middlewares as
// the rest of the renter portal; ownership (the move event is on one of the
// renter's leases) is enforced in the service. The /renters/me prefix is already
// on the DataAccessMiddleware renter allow-list.
func SetupRenterMoveRoutes(r *gin.Engine, h *handlers.RenterMoveHandler) {
	if h == nil {
		return
	}
	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	api.Use(middleware.TenantContextMiddleware())
	api.Use(middleware.DataAccessMiddleware())

	g := api.Group("/renters/me/move-events")
	g.GET("/inspection-template", h.InspectionTemplate)
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PUT("/:id/condition-report", h.SaveConditionReport)
	g.POST("/:id/condition-report/sign", h.SignConditionReport)
}
