package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/engagement/presentation/handlers"
	"maagi/internal/shared/presentation"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// engagementActionSunset is the Sunset advertised on the deprecated engagement
// action-verb POSTs, superseded by PATCH /engagements/:id { action } (API item 6).
const engagementActionSunset = "Mon, 15 Mar 2027 00:00:00 GMT"

// engagementActionDeprecation is a thin adapter over the shared
// presentation.Deprecated middleware for the engagement action-verb POSTs.
func engagementActionDeprecation(action string) gin.HandlerFunc {
	return presentation.Deprecated(presentation.DeprecationInfo{
		Successor: "/api/v1/engagements/:id",
		Sunset:    engagementActionSunset,
		Message:   `Use PATCH /api/v1/engagements/:id with {"action":"` + action + `"} instead.`,
	})
}

// SetupEngagementRoutes sets up all engagement-related routes.
func SetupEngagementRoutes(
	r *gin.Engine,
	handler *handlers.EngagementHandler,
	authMiddleware *middleware.AuthMiddleware,
) {
	authAPI := r.Group("/api/v1")
	authAPI.Use(authMiddleware.RequireAuth())
	authAPI.Use(sharedMiddleware.TenantContextMiddleware())
	authAPI.Use(sharedMiddleware.DataAccessMiddleware())

	// Engagement CRUD and lifecycle
	engagements := authAPI.Group("/engagements")
	{
		engagements.POST("", handler.CreateEngagement)
		engagements.GET("", handler.ListEngagements)
		engagements.GET("/statistics", handler.GetStatistics)
		engagements.GET("/properties", handler.ListPropertiesWithEngagements)
		engagements.GET("/:id", handler.GetEngagement)
		// PATCH dispatches partial update + actions (activate/pause/close) via {action}.
		engagements.PATCH("/:id", handler.PatchEngagement)
		// Deprecated action-verb POSTs (API item 6) — use PATCH /engagements/:id { action }.
		engagements.POST("/:id/activate", engagementActionDeprecation("activate"), handler.ActivateEngagement)
		engagements.POST("/:id/pause", engagementActionDeprecation("pause"), handler.PauseEngagement)
		engagements.POST("/:id/close", engagementActionDeprecation("close"), handler.CloseEngagement)
	}

	// Property-scoped engagement listing
	authAPI.GET("/properties/:id/engagements", handler.ListByProperty)
}
