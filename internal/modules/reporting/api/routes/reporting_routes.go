package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/nats-io/nats.go"

	"maagi/internal/modules/auth/interfaces/http/middleware"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/modules/reporting/api/handlers"
	"maagi/internal/modules/reporting/application/services"
	"maagi/internal/modules/reporting/application/services/aggregators"
	reportingDomain "maagi/internal/modules/reporting/domain"
	reportingInfra "maagi/internal/modules/reporting/infrastructure"
	"maagi/internal/modules/reporting/infrastructure/repositories"
	"maagi/internal/shared/domain"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// registerRollupRoutes registers the agency roll-up job CRUD on the given group.
// Shared by the canonical /reporting/jobs surface and the deprecated
// /analytics/agency/reports alias so both stay identical.
func registerRollupRoutes(g *gin.RouterGroup, h *handlers.AgencyRollupHandler) {
	g.POST("", h.SubmitJob)
	g.GET("", h.ListJobs)
	// /catalogue must be registered BEFORE /:job_id so the Gin router does not
	// match "catalogue" as a job_id value.
	g.GET("/catalogue", h.GetCatalogue)
	g.GET("/:job_id", h.GetJob)
	g.GET("/:job_id/result", h.GetResult)
	g.DELETE("/:job_id", h.DeleteJob)
}

// rollupDeprecationHeaders annotates the legacy /analytics/agency/reports alias
// so callers migrate to /reporting/jobs. Mirrors the tenant deprecation.go
// precedent.
func rollupDeprecationHeaders(c *gin.Context) {
	c.Header("Deprecation", "true")
	c.Header("Sunset", "Thu, 01 Oct 2026 00:00:00 GMT")
	c.Header("Link", `</api/v1/reporting/jobs>; rel="successor-version"`)
	c.Header("X-Deprecation-Message",
		"Use /api/v1/reporting/jobs instead of /api/v1/analytics/agency/reports.")
	c.Next()
}

// SetupReportingRoutes sets up all reporting-related routes and returns the KPI tracker service.
// natsConn may be nil; in that case the AgencyRollupService operates in no-publish mode
// (useful for tests and environments without NATS).
// storageProvider is invoked lazily at every CSV / oversized-JSON write — pass a closure
// that resolves the storage at use time, NOT at startup. The reporting module starts
// before the files module (priorities 3 vs 5), so capturing storage at construction
// time would always read nil. Pass nil to disable non-inline writes entirely.
func SetupReportingRoutes(r *gin.Engine, pool *pgxpool.Pool, authMiddleware *middleware.AuthMiddleware, eventBus domain.EventBus, unitRepo propertyDomain.UnitRepository, storageProvider services.StorageProvider, natsConn ...*nats.Conn) (*services.KPITrackerService, *handlers.KPIHandler) {
	// Public health endpoint first (no auth required)
	r.GET("/api/v1/reporting/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success": true,
			"message": "Reporting module is healthy",
			"data": gin.H{
				"status":  "healthy",
				"module":  "reporting",
				"version": "1.0.0",
			},
		})
	})
	// Initialize cache and data aggregator (using mock implementations for now)
	cacheRepo := repositories.NewInMemoryCache()
	dataAggregator := repositories.NewMockDataAggregator()

	// Initialize KPI tracker service for real-time metrics
	// This will be injected into owner, property, rental, maintenance, and financial services
	// Includes unit repository for unit-level KPI statistics
	kpiReader := repositories.NewPgxKPIReader(pool)
	kpiTrackerService := services.NewKPITrackerService(kpiReader, eventBus, cacheRepo, unitRepo)
	// New maintenance requests (renter submissions included) in the Overview's recent activity.
	kpiTrackerService.SetRecentMaintenanceReader(kpiReader)
	// Daily KPI snapshot store powering the Overview trend markers (RLS-fenced pool).
	kpiTrackerService.SetKPISnapshotStore(repositories.NewPgxKPISnapshotStore(pool))
	// Month-end close checklist store (Financial Control Center, Increment 3).
	// Reporting-owned (no cross-module dependency), so wired here directly
	// rather than from cmd/api/bootstrap/modules like the financial-backed
	// Control Center ports (see control_center_ports.go's header comment).
	kpiTrackerService.SetPeriodCloseStore(repositories.NewPgxPeriodCloseStore(pool))
	// Per-agency month-end-close override (Financial Control Center, Fix 3)
	// — reads tenant.organizations.settings->'control_center_close' directly
	// (reporting-owned, same reasoning as PeriodCloseStore above).
	kpiTrackerService.SetCloseConfigReader(repositories.NewPgxCloseConfigReader(pool))

	analyticsService := services.NewAnalyticsService(
		dataAggregator,
		cacheRepo,
	)

	// Initialize handlers
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsService)
	kpiHandler := handlers.NewKPIHandler(kpiTrackerService)

	// Agency rollup handler — Phase 2
	var natsConnection *nats.Conn
	if len(natsConn) > 0 {
		natsConnection = natsConn[0]
	}
	natsPublisher := reportingInfra.NewNATSRawPublisher(natsConnection)
	rollupLogger := &routesNoOpLogger{}
	// Aggregators run raw database/sql queries (resolving the per-request RLS
	// *sql.Tx from ctx, else this pool), so they take the underlying *sql.DB
	// rather than the GORM handle.
	aggrSQLDB := stdlib.OpenDBFromPool(pool)
	aggrMap := map[reportingDomain.AgencyRollupReportType]services.RollupAggregator{
		reportingDomain.RollupTypeRenterBalances:     aggregators.NewRenterBalancesAggregator(aggrSQLDB),
		reportingDomain.RollupTypeOwnerDisbursements: aggregators.NewOwnerDisbursementsAggregator(aggrSQLDB),
		reportingDomain.RollupTypeExpensesByBearer:   aggregators.NewExpensesByBearerAggregator(aggrSQLDB),
	}
	// `storageProvider` is called at every non-inline write, so the FilesModule's
	// storage can be initialised AFTER reporting starts (it currently is — see
	// the priority ordering note on this function's doc).
	// localeResolver reads tenant.organizations.localization->>'primary_language'
	// (RLS-wrapped). Resolved at every CSV write so a tenant locale change
	// applied between submission and download is honoured immediately.
	localeResolver := repositories.NewPgxTenantLocaleResolver(pool)
	resultWriter := services.NewResultWriter(storageProvider, localeResolver, rollupLogger)
	execStore := repositories.NewPgxReportExecutionStore(pool)
	rlsRunner := repositories.NewSQLRLSAggregationRunner(aggrSQLDB)
	agencyRollupService := services.NewAgencyRollupService(execStore, rlsRunner, natsPublisher, aggrMap, resultWriter, rollupLogger)
	agencyRollupHandler := handlers.NewAgencyRollupHandler(agencyRollupService)

	// Apply authentication middleware to all reporting routes
	api := r.Group("/api/v1")
	api.Use(authMiddleware.RequireAuth())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	// NOTE: the report-builder + dashboard CRUD surface (repos/services/handlers +
	// /reports and /dashboards routes) was removed — it was dormant scaffolding
	// backed by tables that never existed (no Goose migration for
	// reporting.reports/dashboards/report_templates/dashboard_widgets/data_sources),
	// so every call 500'd. The live reporting features are analytics + the agency
	// roll-up jobs below, plus KPI metrics.

	// Analytics routes (basic operations only)
	analytics := api.Group("/analytics")
	{
		// Core metrics
		analytics.GET("/financial", analyticsHandler.GetFinancialMetrics)
		analytics.GET("/property", analyticsHandler.GetPropertyMetrics)
		analytics.GET("/listing", analyticsHandler.GetListingMetrics)
		analytics.GET("/rental", analyticsHandler.GetRentalMetrics)
		analytics.GET("/maintenance", analyticsHandler.GetMaintenanceMetrics)
		analytics.GET("/user", analyticsHandler.GetUserMetrics)
		analytics.GET("/comprehensive", analyticsHandler.GetComprehensiveAnalytics)

		// Data aggregation
		analytics.POST("/aggregate", analyticsHandler.ExecuteAggregation)
		analytics.GET("/data-sources", analyticsHandler.GetDataSources)

		// Agency roll-up reports — Phase 2.
		// The /analytics/agency/reports* alias was removed — long past sunset
		// (2026-10-01), superseded by /reporting/jobs. Use that instead.
	}

	// Canonical agency roll-up job surface — /api/v1/reporting/jobs — aligning
	// with the import (/imports/jobs) and OCR (/ocr/jobs) job namespaces.
	reportingJobs := api.Group("/reporting/jobs")
	reportingJobs.Use(authMiddleware.RequirePermission("reports", "view"))
	registerRollupRoutes(reportingJobs, agencyRollupHandler)

	// KPI routes - Real-time KPI dashboard metrics
	api.GET("/reporting/kpi-dashboard", kpiHandler.GetKPIDashboard)

	// Home/Overview — agency-wide aggregation (Phase 2, generic + accessible to
	// any authenticated tenant user; the financial_cycle block is permission-gated
	// inside the handler on financial:view, not at the route layer, per
	// docs/proposals/agency/home-and-leasing/permission-matrix.md §4).
	api.GET("/reporting/agency-overview", kpiHandler.GetAgencyOverview)

	// My Work — personal, per-user aggregation (Phase 3; generic + accessible
	// to any authenticated tenant user — every block is scoped to the caller,
	// so there is no financial-style permission gate here).
	api.GET("/reporting/my-work", kpiHandler.GetMyWork)

	// My Work unified queue — open tasks + non-terminal maintenance cases as one
	// normalized list with per-scope counts (P1 of the unified-work-queue
	// design). Same per-user, no-financial-gate access model as /my-work.
	api.GET("/reporting/my-work/items", kpiHandler.GetMyWorkItems)

	// Financial Control Center — agency-wide financial cockpit (Build 2,
	// docs/proposals/agency/finance-control-center-and-clearance.md §4). No
	// route-level permission: the WHOLE response is gated inside
	// KPITrackerService.GetControlCenter on financial:view (via the same
	// financialViewChecker wired for agency-overview's financial_cycle
	// block), returning 403 rather than a degraded 200 — there is no generic,
	// permission-free subset of this endpoint (unlike agency-overview).
	api.GET("/reporting/control-center", kpiHandler.GetControlCenter)

	// Month-end close checklist toggle (Increment 3) — PATCH-with-action body
	// ({task_key, done}), no action verb in the URL (per repo convention). The
	// READ side is folded into GetControlCenter's month_end_close block above
	// rather than a separate GET /control-center/close endpoint. Same
	// in-handler financial:view gate as GetControlCenter (no route-level
	// RequirePermission).
	api.PATCH("/reporting/control-center/close", kpiHandler.ToggleMonthEndCloseTask)

	// Financial reporting reads (Phase 7 API-namespace cleanup): reporting is now
	// the SINGLE owner/registrant of /api/v1/reporting. These delegate to the
	// financial-provided handler (FinancialReportsProvider, wired after startup via
	// KPIHandler.SetFinancialReports); the financial module no longer registers
	// under /reporting. Permission gates are preserved from financial's original
	// registration.
	api.GET("/reporting/financial-summary", authMiddleware.RequirePermission("financial", "read"), kpiHandler.FinancialSummary)
	api.GET("/reporting/financial-report", authMiddleware.RequirePermission("reports", "view"), kpiHandler.FinancialReport)
	api.GET("/reporting/agent-performance", authMiddleware.RequirePermission("reports", "view"), kpiHandler.AgentPerformance)
	api.GET("/reporting/anomalies", authMiddleware.RequirePermission("system", "admin"), kpiHandler.Anomalies)
	api.GET("/reporting/transaction-stats", authMiddleware.RequirePermission("financial", "read"), kpiHandler.TransactionStats)
	api.GET("/reporting/commission-stats", authMiddleware.RequirePermission("financial", "read"), kpiHandler.CommissionStats)

	// Additional authenticated health endpoint (if needed for admin)
	// api.GET("/reporting/health", func(c *gin.Context) {
	// 	c.JSON(200, gin.H{
	// 		"success": true,
	// 		"message": "Reporting module is healthy",
	// 		"data": gin.H{
	// 			"status": "healthy",
	// 			"module": "reporting",
	// 			"version": "1.0.0",
	// 		},
	// 	})
	// })

	return kpiTrackerService, kpiHandler
}

// routesNoOpLogger is a minimal domain.Logger that discards all log output.
// It is used when no real logger is injected into the route setup function.
type routesNoOpLogger struct{}

func (l *routesNoOpLogger) Info(msg string, fields ...domain.Field)   {}
func (l *routesNoOpLogger) Warn(msg string, fields ...domain.Field)   {}
func (l *routesNoOpLogger) Error(msg string, fields ...domain.Field)  {}
func (l *routesNoOpLogger) Debug(msg string, fields ...domain.Field)  {}
func (l *routesNoOpLogger) Fatal(msg string, fields ...domain.Field)  {}
func (l *routesNoOpLogger) With(fields ...domain.Field) domain.Logger { return l }
