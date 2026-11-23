package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/rental/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// SetupMoveSettlementRoutes wires the move-out final settlement (solde de tout
// compte), keyed by the move-out handover id. Gated on move:manage (the move-out
// write permission); the agency-wide barème editor stays move:configure. Keyed by
// move event (not lease) to avoid colliding with the legacy /leases/:id/settlement
// ephemeral calc.
func SetupMoveSettlementRoutes(r *gin.Engine, h *handlers.LeaseSettlementHandler, authMiddleware *middleware.AuthMiddleware) {
	if h == nil {
		return
	}
	api := r.Group("/api/v1")
	api.Use(authMiddleware.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	api.GET("/move-events/charge-schedule", authMiddleware.RequirePermission("move", "manage"), h.ChargeSchedule)
	// Barème editor (tenant config) — gated move:configure, like the template editor.
	api.GET("/move-events/charge-schedule/override", authMiddleware.RequirePermission("move", "configure"), h.GetChargeScheduleOverride)
	api.PUT("/move-events/charge-schedule/override", authMiddleware.RequirePermission("move", "configure"), h.SaveChargeScheduleOverride)
	api.DELETE("/move-events/charge-schedule/override", authMiddleware.RequirePermission("move", "configure"), h.ResetChargeScheduleOverride)
	api.GET("/move-events/:id/settlement", authMiddleware.RequirePermission("move", "manage"), h.Get)
	api.PUT("/move-events/:id/settlement", authMiddleware.RequirePermission("move", "manage"), h.Save)
	api.POST("/move-events/:id/settlement/finalize", authMiddleware.RequirePermission("move", "manage"), h.Finalize)
	api.POST("/move-events/:id/settlement/lines/:lineId/repair", authMiddleware.RequirePermission("move", "manage"), h.CreateRepair)
}
