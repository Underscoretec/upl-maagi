// Package routes — config_routes.go
//
// The canonical, unified configuration namespace (config-endpoints consolidation
// Phase 2). One surface, two auth tiers, driven by the knob registry:
//
//	Self (agency admin, tenant from JWT)     Platform admin (SystemAdminOnly)
//	GET   /api/v1/config/schema              GET /api/v1/admin/config/schema
//	GET   /api/v1/config/effective           GET /api/v1/admin/config/effective?tenant_id=
//	PATCH /api/v1/config                     (country-layer writes stay on
//	GET   /api/v1/config/history              /tenants/regulatory-profiles/* for now)
//	POST  /api/v1/config/rollback
//
// These replace the registry-driven endpoints' earlier scattered homes
// (/customizations/config/*, /tenants/current/config, /tenants/current/settings/*),
// which were introduced in the same unreleased change and are relocated here
// rather than aliased. Typed/composite config (financial/effective, ui-schemas,
// fee-catalog, numbering, gateways) keeps its own endpoints — see
// docs/proposals/api-simplification/config-endpoints-consolidation.md §4.
package routes

import (
	"net/http"

	"maagi/internal/modules/tenant/presentation/handlers"
	"maagi/internal/shared/presentation"
	"maagi/internal/shared/presentation/middleware"

	"github.com/gin-gonic/gin"
)

// ConfigRoutes registers the unified /config (self) and /admin/config (platform)
// namespaces. Pass nil for a handler to skip its subroutes.
func ConfigRoutes(
	r *gin.RouterGroup,
	ch *handlers.CustomizationsHandler,
	sh *handlers.TenantSettingsHandler,
	authMiddleware gin.HandlerFunc,
) {
	if ch == nil && sh == nil {
		return
	}

	// Self tier — tenant from JWT, never a param.
	// API-namespace migration: /config → /settings/config (the unified tenant
	// self-service config surface). The platform-admin tier below stays on
	// /admin/config. See admin-prefix-and-settings-namespace.md.
	self := r.Group("/settings/config")
	self.Use(authMiddleware)
	self.Use(middleware.TenantContextMiddleware())
	self.Use(middleware.RequireChangeReason()) // writes (PATCH, rollback) need a justification; reads pass
	{
		if ch != nil {
			self.GET("/schema", ch.GetConfigSchema)       // registry → schema-driven forms
			self.GET("/effective", ch.GetConfigEffective) // all knobs resolved + winning layer
		}
		if sh != nil {
			// PATCH /config writes L2 (tenant) by default; ?entity_type=&entity_id= routes to the L3
			// (entity) write on the customizations handler (same path, query-differentiated — C2.7).
			// Agency-level settings are the agency administrator's; a single entity's
			// settings (e.g. one lease's payment profile) stay open to the staff who
			// manage it. Same admin definition as every AgencyAdminOnly route.
			self.PATCH("", func(c *gin.Context) {
				if ch != nil && (c.Query("entity_type") != "" || c.Query("entity_id") != "") {
					ch.PatchEntityConfig(c)
					return
				}
				if !middleware.CallerIsAgencyAdmin(c) {
					presentation.ErrorResponse(c, http.StatusForbidden, "This operation requires agency administrator privileges", nil)
					return
				}
				sh.PatchConfig(c)
			})
			self.GET("/history", middleware.AgencyAdminOnlyMiddleware(), sh.GetSettingsHistory) // settings version history
			self.POST("/rollback", middleware.AgencyAdminOnlyMiddleware(), sh.RollbackSettings) // restore a prior version
		}
	}

	// Platform-admin tier — SystemAdminOnly, addresses other tenants explicitly.
	if ch != nil {
		admin := r.Group("/admin/config")
		admin.Use(authMiddleware)
		admin.Use(middleware.TenantContextMiddleware())
		admin.Use(middleware.SystemAdminOnlyMiddleware())
		admin.Use(middleware.RequireChangeReason()) // platform (L0) / country (L1) writes need a justification
		{
			admin.GET("/schema", ch.GetConfigSchema)            // same registry, operator view
			admin.GET("/effective", ch.GetConfigEffectiveAdmin) // cross-tenant (?tenant_id=)
			// Per-layer reads — inspect one layer of the L0→L2 ladder in isolation.
			admin.GET("/platform", ch.GetConfigPlatform)                    // L0 — defaults + live overrides + baseline version
			admin.PATCH("/platform", ch.PatchConfigPlatform)                // L0 — set/clear a platform override (CFG.6)
			admin.GET("/platform/baselines", ch.GetConfigPlatformBaselines) // L0 — Go-baseline version history
			admin.GET("/countries", ch.GetConfigCountries)                  // L1 — country packs, summarized
			admin.GET("/countries/:code", ch.GetConfigCountry)              // L1 — one pack, config-shaped (merged layer view)
			admin.GET("/countries/:code/raw", ch.GetConfigCountryRaw)       // L1 — the country's OWN raw config (editor bind)
			admin.PATCH("/countries/:code", ch.PatchConfigCountry)          // L1 — set/clear a config section (CFG.6-country)
			admin.GET("/countries/:code/history", ch.GetConfigCountryHistory) // L1 — country config version history
			admin.POST("/countries/:code/rollback", ch.PostConfigCountryRollback) // L1 — restore a prior version
		}
	}
}
