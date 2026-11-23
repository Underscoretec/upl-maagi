package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/presentation/handlers"
	"maagi/internal/shared/presentation/middleware"
)

// SetupRenterPortalRoutes registers all renter portal /me routes under the
// canonical /renters/me namespace, plus the deprecated /rental/renters/me alias
// (RFC 8594 Sunset/Link headers) for any client not yet migrated. Auth, tenant
// context, and data-access middleware are applied to every route, mirroring the
// owner portal pattern.
func SetupRenterPortalRoutes(r *gin.Engine, portalHandler *handlers.RenterPortalHandler) {
	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	api.Use(middleware.TenantContextMiddleware())
	api.Use(middleware.DataAccessMiddleware())

	// Canonical successor namespace — this is what the frontend renterService calls
	// (getMyHome/getMyLeases/getMyPayments/...). Previously these routes existed only
	// under /rental/renters/me, so every successor call 404'd and the portal rendered
	// empty ("No Active Leases").
	registerRenterPortalRoutes(api.Group("/renters/me"), portalHandler)
	// The /rental/renters/me alias was removed — long past sunset (2026-04-27),
	// zero callers (the frontend renterService uses /renters/me). Use /renters/me.
}

// registerRenterPortalRoutes wires the renter-portal endpoints onto the given
// group so the canonical and deprecated-alias groups stay identical.
func registerRenterPortalRoutes(g *gin.RouterGroup, portalHandler *handlers.RenterPortalHandler) {
	// Profile
	g.GET("", portalHandler.GetMyProfile)

	// Home dashboard (aggregated)
	g.GET("/home", portalHandler.GetMyHome)

	// Lease history
	g.GET("/leases", portalHandler.GetMyLeases)

	// Payment history
	g.GET("/payments", portalHandler.GetMyPayments)

	// Renter Account Statement (self-service) — the computed, non-persisted
	// cumulative ledger. Optional ?lease_id=/?from=/?to= query params. See
	// docs/proposals/agency/renter-statements-and-document-culture.md §4/§6
	// (build order step 2).
	g.GET("/account-statement", portalHandler.GetMyAccountStatement)

	// HTML preview (no persist) of the Renter Account Statement, for the
	// portal's self-service review drawer.
	g.GET("/account-statement/preview", portalHandler.PreviewMyAccountStatement)

	// Maintenance requests are served (own-scoped) by the maintenance module at
	// /renters/me/maintenance — see maintenance SetupRenterMaintenanceRoutes.

	// Messages with agency
	g.GET("/messages", portalHandler.GetMyMessages)
	g.POST("/messages", portalHandler.SendMyMessage)

	// Documents (invoices, receipts, lease agreements)
	g.GET("/documents", portalHandler.GetMyDocuments)
	g.GET("/documents/:id/download", portalHandler.DownloadDocument)
}
