// Package routes — customizations_routes.go
//
// Route registration for the agency customizations framework. Mirrors the
// workflow-routes pattern (separate file per concern) rather than
// extending TenantRoutes' signature with yet another optional parameter.
//
// All routes here require authentication + tenant context; reads are
// scoped to the calling tenant via the JWT.
package routes

import (
	"maagi/internal/modules/tenant/presentation/handlers"
	"maagi/internal/shared/presentation/middleware"

	"github.com/gin-gonic/gin"
)

// CustomizationsRoutes registers GET endpoints under /api/v1/customizations/.
// Pass nil for any handler to skip its subroutes.
func CustomizationsRoutes(
	r *gin.RouterGroup,
	h *handlers.CustomizationsHandler,
	uh *handlers.UISchemaHandler,
	dh *handlers.DialCodeHandler,
	authMiddleware gin.HandlerFunc,
) {
	if h == nil && uh == nil && dh == nil {
		return
	}

	// API-namespace migration: the `customizations` segment is dropped — these
	// provenance-tagged effective reads flatten into /settings/* (tenant config).
	// See admin-prefix-and-settings-namespace.md Part B.
	group := r.Group("/settings")
	group.Use(authMiddleware)
	group.Use(middleware.TenantContextMiddleware())

	if h != nil {
		// Whole Financial-group page payload in one call:
		// effective fee catalog + payment profile + first-payment
		// composition, each with per-section provenance ("inherited"
		// vs "custom"). Drives the parallel Settings UI.
		//
		// NOTE: the registry-driven config reads (schema + effective) now
		// live under the canonical /config namespace — see config_routes.go
		// (consolidation Phase 2). This section keeps only the richer,
		// section-specific Financial payload, which /config/effective's flat
		// knob list does not replace.
		group.GET("/financial/effective", h.GetFinancialEffective)
	}

	if uh != nil {
		// UI-schema read path (Phase M1 of country-adaptive forms).
		//   - GET /ui-schemas          → all schemas the pack declares
		//   - GET /ui-schemas/:name    → one schema; returns {fields: [],
		//                                empty: true} if the pack does
		//                                not declare it (consumer falls
		//                                back to its own defaults)
		group.GET("/ui-schemas", uh.GetUISchemas)
		group.GET("/ui-schemas/:name", uh.GetUISchema)
	}

	if dh != nil {
		// Default dial code (item 4a — country picker).
		//   - GET /dial-code → { dial_code: "+225" } or { dial_code: "" }
		// Empty is a valid response (no pack contribution); consumers
		// interpret it as "no default; picker starts at International".
		group.GET("/dial-code", dh.GetDialCode)
		// Before sign-in (no agency): the platform's phone defaults, so the
		// sign-in screen can pre-select the country of a typed number.
		r.GET("/phone-defaults", dh.GetPublicPhoneDefaults)
	}
}
