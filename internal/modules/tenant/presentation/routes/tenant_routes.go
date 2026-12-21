package routes

import (
	rentalHandlers "maagi/internal/modules/rental/presentation/handlers"
	"maagi/internal/modules/tenant/presentation/handlers"
	"maagi/internal/shared/presentation"
	"maagi/internal/shared/presentation/middleware"

	"github.com/gin-gonic/gin"
)

// TenantRoutes sets up all tenant-related routes with proper authorization.
// leaseNumberingHandler is optional; pass nil to skip registering those routes.
// tenantSettingsHandler is optional; pass nil to skip registering those routes.
func TenantRoutes(r *gin.RouterGroup, tenantHandler *handlers.TenantHandler, onboardingHandler *handlers.OnboardingHandler, authMiddleware gin.HandlerFunc, leaseNumberingHandler *rentalHandlers.LeaseNumberingHandler, tenantSettingsHandler *handlers.TenantSettingsHandler) {
	// Public routes (no authentication required for some tenant operations)
	public := r.Group("/tenants")
	{
		// Tenant registration (public for agency registration, gated by self_signup_enabled flag)
		public.POST("/register", tenantHandler.RegisterTenant)
	}

	// System Admin only routes (critical tenant management operations).
	// API-namespace migration: relocated from /tenants → /admin/tenants so the
	// platform-admin surface is self-describing by prefix (all SystemAdminOnly,
	// cross-tenant). See docs/proposals/api-simplification/admin-prefix-and-settings-namespace.md
	systemAdminRoutes := r.Group("/admin/tenants")
	systemAdminRoutes.Use(authMiddleware)
	systemAdminRoutes.Use(middleware.TenantContextMiddleware())
	systemAdminRoutes.Use(middleware.SystemAdminOnlyMiddleware())
	{
		// SECURITY FIX: These endpoints expose cross-tenant data and must be restricted to system admins
		systemAdminRoutes.GET("", tenantHandler.ListTenants)          // List all tenants
		systemAdminRoutes.GET("/search", tenantHandler.SearchTenants) // Search across all tenants
		systemAdminRoutes.GET("/stats", tenantHandler.GetTenantStats) // System-wide tenant statistics

		systemAdminRoutes.GET("/:id", tenantHandler.GetTenant)       // Get any tenant details
		systemAdminRoutes.PUT("/:id", tenantHandler.UpdateTenant)    // Update any tenant
		systemAdminRoutes.DELETE("/:id", tenantHandler.DeleteTenant) // Delete any tenant

		// Pilot / feature-flag toggles — platform admin only.
		// Cross-tenant operation: target tenant from :id, not from JWT.
		// Phase 0 wires only the Temporal.io kill switch (temporal_enabled).
		if tenantSettingsHandler != nil {
			systemAdminRoutes.PATCH("/:id/feature-flags", tenantSettingsHandler.UpdateFeatureFlags)
		}

		// Tenant status transitions (system admin operations) — PATCH-on-action.
		// Sits next to the existing PUT /:id (full-resource edit):
		//   PUT   /:id  → edit name/settings/etc.
		//   PATCH /:id  → state transitions (suspend / activate / reset)
		// See docs/proposals/api-simplification/patch-on-action-migration-tenant-admin-actions.md
		systemAdminRoutes.PATCH("/:id", tenantHandler.PatchTenant)

		// The legacy action-verb POSTs (/:id/suspend|activate|reset) were
		// removed in Phase 4 (410 Gone) and their registrations dropped in
		// Phase 5 — use PATCH /:id {action:"suspend"|"activate"|"reset"}. They
		// now 404.

		// Cross-tenant onboarding oversight
		systemAdminRoutes.GET("/onboarding/active", tenantHandler.ListTenantsInOnboarding)
		systemAdminRoutes.GET("/onboarding/metrics", tenantHandler.GetOnboardingMetrics)

		// Per-tenant onboarding oversight (relocated from the tenant-scoped
		// `protected` group). These name an explicit tenant via :id, so they are
		// platform-admin and now carry SystemAdminOnly (previously they lacked it —
		// an authz tightening done as part of the namespace migration).
		systemAdminRoutes.GET("/:id/onboarding", tenantHandler.GetOnboardingStatus)
		systemAdminRoutes.POST("/:id/onboarding/steps", tenantHandler.CompleteOnboardingStep)

		// Regulatory L1 cutover: the legacy /regulatory-profiles/* surface is retired.
		// Country-pack (L1) read + write + history/rollback now live under
		// /api/v1/admin/config/countries/* (config.country_profiles). See config_routes.go.
	}

	// Regular authenticated routes (tenant-scoped operations)
	protected := r.Group("/tenants")
	protected.Use(authMiddleware)
	protected.Use(middleware.TenantContextMiddleware())
	{
		// Tenant creation (authenticated users can create new tenants)
		protected.POST("", tenantHandler.CreateTenant)                // Standard POST route
		protected.POST("/express", tenantHandler.CreateTenantExpress) // Express creation route

		// Templates are safe to expose to authenticated users
		protected.GET("/templates", tenantHandler.GetTenantTemplates) // Available templates

		// NOTE: per-tenant onboarding oversight (GET /:id/onboarding,
		// POST /:id/onboarding/steps) moved to the systemAdminRoutes group as
		// /admin/tenants/:id/onboarding* (platform-admin; see above).

		// Current tenant information (tenant-isolated via JWT)
		// SECURITY: This endpoint extracts tenant_id from JWT context, allowing users to access ONLY their own tenant data
		protected.GET("/current", tenantHandler.GetCurrentTenant) // Get authenticated user's tenant info

		// Current tenant onboarding endpoints (tenant-isolated via JWT)
		// CRITICAL: These use "current" to indicate they operate on the authenticated user's tenant
		// The tenant_id is extracted from JWT context, NOT from request body
		protected.PUT("/current/setup-preferences", onboardingHandler.SaveSetupPreferences)
		protected.PUT("/current/basics", onboardingHandler.UpdateAgencyBasics)
		// Agency short code ({TENANT_CODE} numbering token) — agency admin only.
		protected.PUT("/current/agency-code", middleware.AgencyAdminOnlyMiddleware(), tenantHandler.SetAgencyCode)
		// Plan selection / upgrade is agency-admin only — it changes the tenant's plan_code, which drives
		// the EntitlementService quotas (users/properties/...). The onboarding admin holds this role, so
		// this gates both the onboarding selection and post-onboarding upgrades. (A paid-upgrade billing
		// step is a separate product concern — see the subscription proposal.)
		protected.PUT("/current/subscription", middleware.AgencyAdminOnlyMiddleware(), onboardingHandler.SelectSubscriptionPlan)
		protected.GET("/current/onboarding-state", onboardingHandler.GetOnboardingState)
		protected.POST("/current/complete-onboarding", onboardingHandler.CompleteOnboarding)

		// Lease numbering configuration (tenant-isolated via JWT).
		//
		// DEPRECATED (consolidation Phase 0): lease numbering was absorbed into the
		// generic numbering framework — these handlers now operate on the shared
		// tenant.numbering_schemes store (document_type='lease'), the SAME store as
		// the canonical GET/PUT /api/v1/numbering/lease. Still live (no behaviour
		// change) with RFC-8594 headers so clients migrate to /numbering/lease; no
		// sunset date committed yet.
		if leaseNumberingHandler != nil {
			leaseNumDeprecated := presentation.Deprecated(presentation.DeprecationInfo{
				Successor: "/api/v1/numbering/lease",
				Message:   "Use /api/v1/numbering/lease (generic numbering framework)",
			})
			protected.GET("/current/lease-numbering", leaseNumDeprecated, leaseNumberingHandler.GetActiveScheme)
			protected.PUT("/current/lease-numbering", leaseNumDeprecated, leaseNumberingHandler.UpdateScheme)
			protected.GET("/current/lease-numbering/history", leaseNumDeprecated, leaseNumberingHandler.GetSchemeHistory)
			protected.POST("/current/lease-numbering/preview", leaseNumDeprecated, leaseNumberingHandler.PreviewScheme)
			protected.POST("/current/lease-numbering/confirm", leaseNumDeprecated, leaseNumberingHandler.ConfirmScheme)
		}

		// Accounting-policy settings umbrella (tenant-isolated via JWT)
		if tenantSettingsHandler != nil {
			// The generic registry-driven config write + settings history/rollback
			// now live under the canonical /config namespace — see config_routes.go
			// (consolidation Phase 2): PATCH /config, GET /config/history,
			// POST /config/rollback.

			// Deprecated (superseded by the generic PATCH /config). Still live — no
			// sunset date committed yet; clients should migrate to the generic
			// write. Composite/collection writes (lease-defaults, fee-catalog,
			// renter-payment-policy, payment-method-catalog) are NOT deprecated
			// here — only the pure scalar/cohesive knobs.
			cfgSuccessor := presentation.DeprecationInfo{
				Successor: "/api/v1/settings/config",
				Message:   `Use PATCH /api/v1/settings/config {"key","value","reason"}`,
			}

			// API-namespace migration (Part B): tenant self-service config relocated
			// from /tenants/current/* → /settings/* (typed endpoints, behaviour
			// preserved). Folding the scalar setters into the generic
			// PATCH /settings/config (the "absorb") is a tracked follow-up — see
			// docs/BACKLOG.md. The group is declared off the api root (r), not the
			// /tenants protected group.
			settings := r.Group("/settings")
			settings.Use(authMiddleware)
			settings.Use(middleware.TenantContextMiddleware())
			// Every write here changes versioned configuration: a justification is required and recorded
			// with the acting user on the version (reads pass through).
			settings.Use(middleware.RequireChangeReason())

			settings.PATCH("/accounting-settings", presentation.Deprecated(cfgSuccessor), tenantSettingsHandler.UpdateAccountingSettings)

			// Wave 1E.1.9 — lease cadence defaults
			settings.PATCH("/lease-defaults", tenantSettingsHandler.UpdateLeaseDefaults)
			settings.PATCH("/renter-payment-policy", tenantSettingsHandler.UpdateRenterPaymentPolicy)
			// Financial Control Center, Fix 3 — per-agency month-end-close checklist
			// override (enable/disable, or restrict to a task-key subset).
			settings.PATCH("/control-center-close", tenantSettingsHandler.UpdateControlCenterClose)
			settings.PUT("/fee-catalog", tenantSettingsHandler.ReplaceFeeCatalog)

			// Config reorg axis F / D — generation-schedule knobs (renter + owner)
			settings.GET("/generation-schedules", tenantSettingsHandler.GetGenerationSchedules)
			settings.PATCH("/generation-schedules", presentation.Deprecated(cfgSuccessor), tenantSettingsHandler.UpdateGenerationSchedules)

			// Payment Method Catalog — L2 tenant override (composite); same guard as
			// fee-catalog (authenticated + tenant-context only, no dedicated permission).
			settings.GET("/payment-method-catalog", tenantSettingsHandler.GetPaymentMethodCatalog)
			settings.PUT("/payment-method-catalog", tenantSettingsHandler.ReplacePaymentMethodCatalog)

			// Gap B — renter document-culture (notice_first | invoice_first), read-only.
			settings.GET("/renter-document-culture", tenantSettingsHandler.GetRenterDocumentCulture)

			// Settings version history + rollback now live under the canonical
			// /config namespace — see config_routes.go (GET /config/history,
			// POST /config/rollback). Versioning itself happens at the repo
			// choke point on every settings write above.
		}
	}
}

// SetupTenantRoutes is a convenience function to setup tenant routes on a gin.Engine.
// leaseNumberingHandler and tenantSettingsHandler may be nil to skip those routes.
func SetupTenantRoutes(r *gin.Engine, tenantHandler *handlers.TenantHandler, onboardingHandler *handlers.OnboardingHandler, authMiddleware gin.HandlerFunc, leaseNumberingHandler *rentalHandlers.LeaseNumberingHandler, tenantSettingsHandler *handlers.TenantSettingsHandler) {
	api := r.Group("/api/v1")
	TenantRoutes(api, tenantHandler, onboardingHandler, authMiddleware, leaseNumberingHandler, tenantSettingsHandler)
}
