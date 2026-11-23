package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	fileInterfaces "maagi/internal/modules/files/application/interfaces"
	reportingHandlers "maagi/internal/modules/reporting/api/handlers"
	"maagi/internal/modules/reporting/api/routes"
	reportingServices "maagi/internal/modules/reporting/application/services"
	reportingRepositories "maagi/internal/modules/reporting/infrastructure/repositories"
	reportingSubscribers "maagi/internal/modules/reporting/infrastructure/subscribers"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/nats-io/nats.go"
)

// ReportingModule handles reporting, analytics, and dashboards
// Following the Hybrid Modular Bootstrapping pattern
//
// Responsibilities:
// - Register HTTP routes for reporting, analytics, and dashboards
// - Initialize reporting services (handled by route setup)
// - Provide KPI tracker service for other modules
// - Subscribe to maintenance events for real-time KPI updates
// - Run the result TTL cleanup cron (daily 03:00 UTC, Phase 5)
type ReportingModule struct {
	// Services are initialized within the route setup function
	// This module follows a lightweight pattern since the routes
	// function handles initialization
	kpiTrackerService *reportingServices.KPITrackerService
	// kpiHandler owns the /api/v1/reporting routes; the financial module wires its
	// FinancialReportsProvider onto it after startup (Phase 7). See GetKPIHandler.
	kpiHandler *reportingHandlers.KPIHandler

	// Phase 5: TTL cleanup for expired report result blobs
	resultCleanupService *reportingServices.ResultCleanupService

	// Event Subscribers
	kpiMaintenanceSubscriber *reportingSubscribers.KPIMaintenanceSubscriber

	// Infrastructure
	natsConn *nats.Conn
}

// NewReportingModule creates a new reporting module
func NewReportingModule() *ReportingModule {
	return &ReportingModule{}
}

// Name returns the module name for logging
func (m *ReportingModule) Name() string {
	return "Reporting"
}

// Startup initializes the reporting module with all dependencies
//
// Initialization flow:
// 1. Get NATS connection
// 2. Register HTTP routes (which internally creates services and handlers)
// 3. Initialize and start KPI event subscribers
func (m *ReportingModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Reporting module...")

	// === Phase 1: Get NATS Connection ===
	app.Logger.Info("Getting NATS connection for reporting module...")

	natsConn, err := app.EventSystem.GetNATSConnection()
	if err != nil {
		return fmt.Errorf("failed to get NATS connection for reporting module: %w", err)
	}
	m.natsConn = natsConn

	app.Logger.Info("Got NATS connection for reporting module")

	// === Phase 2: Register HTTP Routes ===
	app.Logger.Info("Registering reporting, analytics, and dashboard routes...")

	// Get auth middleware
	authModule := app.ModuleRegistry.GetModule("Auth").(*AuthModule)
	authMiddleware := authModule.GetAuthMiddleware()

	// NOTE: Unit repository is set later via SetUnitRepository to avoid circular dependency
	// Reporting module starts before Property module, so we can't get the unit repo here
	// The KPITrackerService handles nil unitRepo gracefully (returns zero counts)

	// Storage provider for the AgencyRollupService's result writer. Resolved
	// LAZILY at every CSV / oversized-JSON write because the FilesModule
	// (priority 5) starts AFTER the ReportingModule (priority 3) — capturing
	// the storage instance now would always read nil. Returns BOTH the storage
	// service AND the default bucket; the raw service does not hold a default
	// bucket and Garage / S3 PutObject rejects an empty BucketName.
	rollupStorageProvider := func() (fileInterfaces.StorageService, string) {
		filesModule := app.ModuleRegistry.GetModule("Files")
		if filesModule == nil {
			return nil, ""
		}
		fm, ok := filesModule.(*FilesModule)
		if !ok {
			return nil, ""
		}
		return fm.GetRawStorageService(), fm.GetDefaultBucket()
	}

	// The SetupReportingRoutes function handles:
	// - Repository initialization
	// - Service initialization (including KPI tracker)
	// - Handler creation
	// - Route registration
	// It returns the KPI tracker service for injection into other modules
	// Pass nil for unitRepo - it will be set later by Property module to avoid circular dependency
	kpiTracker, kpiHandler := routes.SetupReportingRoutes(app.Router, app.PilotPgxPool, authMiddleware, app.EventSystem.GetEventBus(), nil, rollupStorageProvider, natsConn)
	m.kpiTrackerService = kpiTracker
	// Retained so the financial module (priority 10, starts after reporting) can
	// wire its FinancialReportsProvider — reporting is the single owner of
	// /api/v1/reporting (Phase 7), delegating the financial reads (see GetKPIHandler).
	m.kpiHandler = kpiHandler

	app.Logger.Info("Reporting routes registered successfully")
	app.Logger.Info("  - KPI Tracker service initialized for real-time metrics")

	// === Phase 2b: Wire Home/Overview cross-module read-ports ===
	// Auth (priority 1) and User (priority 2) both start before Reporting
	// (priority 3), so their services are already registered here. The
	// CollectionRateReader (financial, priority 10) is wired later, from
	// financial_startup.go, alongside the existing engagement/agency-stats
	// KPI wiring — see that file for why (module start order).
	m.kpiTrackerService.SetFinancialViewChecker(newFinancialViewCheckerAdapter(authModule.GetAuthorizationService()))
	if userModule, ok := app.ModuleRegistry.GetModule("User").(*UserModule); ok {
		m.kpiTrackerService.SetActivityFeedReader(newActivityFeedAdapter(userModule.GetUserActivityService()))
	} else {
		app.Logger.Warn("User module not available; agency-overview recent_activity will be empty")
	}
	app.Logger.Info("  - Agency Overview wired with financial:view checker + activity feed reader")

	// === Phase 3: Initialize KPI Event Subscribers ===
	app.Logger.Info("Initializing KPI event subscribers...")

	// KPI Maintenance Subscriber - listens to maintenance.workorder.status_changed events.
	// The KPI tracker's pgx reader self-scopes tenant on the pool, so no GORM handle is needed.
	m.kpiMaintenanceSubscriber = reportingSubscribers.NewKPIMaintenanceSubscriber(
		natsConn,
		m.kpiTrackerService,
		app.Logger,
	)

	app.Logger.Info("KPI event subscribers initialized")

	// === Phase 4: Start Event Subscriptions ===
	app.Logger.Info("Starting KPI event subscriptions...")

	if err := m.kpiMaintenanceSubscriber.Start(ctx); err != nil {
		return fmt.Errorf("failed to start KPI maintenance subscriber: %w", err)
	}

	app.Logger.Info("KPI maintenance subscriber started successfully",
		sharedDomain.Field{Key: "subject", Value: "maintenance.workorder.status_changed"})

	// === Phase 4b: Start result TTL cleanup cron (Phase 5) ===
	// Runs daily at 03:00 UTC across all tenants. Gets file storage from the
	// Files module (registered before Reporting in module startup order).
	app.Logger.Info("Starting result TTL cleanup service (daily 03:00 UTC)...")

	var cleanupStorage sharedDomain.FileStorageService
	if filesModule := app.ModuleRegistry.GetModule("Files"); filesModule != nil {
		if fm, ok := filesModule.(*FilesModule); ok {
			cleanupStorage = fm.GetStorageService()
		}
	}
	if cleanupStorage == nil {
		app.Logger.Warn("Files module not available; result cleanup service will log errors when blobs cannot be deleted")
	}

	m.resultCleanupService = reportingServices.NewResultCleanupService(
		reportingRepositories.NewPgxResultCleanupStore(app.PilotPgxPool),
		cleanupStorage,
		app.Logger,
	)
	m.resultCleanupService.Start(ctx)

	app.Logger.Info("Result TTL cleanup service started")

	// === Phase 5: Register Services ===
	app.Logger.Info("Registering reporting services...")

	app.ServiceRegistry.Register("reporting.kpiTracker", m.kpiTrackerService)
	app.ServiceRegistry.Register("reporting.kpiMaintenanceSubscriber", m.kpiMaintenanceSubscriber)
	app.ServiceRegistry.Register("reporting.resultCleanup", m.resultCleanupService)

	app.Logger.Info("Reporting services registered")

	// === Summary ===
	app.Logger.Info("Reporting module started successfully")
	app.Logger.Info("  - Report Management: 9 endpoints (CRUD, execute, list executions)")
	app.Logger.Info("  - Dashboard Management: 9 endpoints (CRUD, refresh, widget management)")
	app.Logger.Info("  - Analytics: 9 endpoints (financial, property, listing, rental, maintenance, user, comprehensive, aggregate, data-sources)")
	app.Logger.Info("  - Total HTTP Routes: 27 endpoints")
	app.Logger.Info("  - KPI Subscribers: 1 (maintenance work orders)")
	app.Logger.Info("  - Result TTL cleanup: daily 03:00 UTC (Phase 5)")
	app.Logger.Info(fmt.Sprintf("  - Analytics routes available at /api/v1/analytics/*"))
	app.Logger.Info(fmt.Sprintf("  - Reports routes available at /api/v1/reports/*"))
	app.Logger.Info(fmt.Sprintf("  - Dashboards routes available at /api/v1/dashboards/*"))

	return nil
}

// GetKPITrackerService returns the KPI tracker service for use by other modules
func (m *ReportingModule) GetKPITrackerService() interface{} {
	return m.kpiTrackerService
}

// GetKPIHandler returns the KPI handler that owns the /api/v1/reporting routes, so
// the financial module can wire its FinancialReportsProvider (Phase 7).
func (m *ReportingModule) GetKPIHandler() *reportingHandlers.KPIHandler {
	return m.kpiHandler
}
