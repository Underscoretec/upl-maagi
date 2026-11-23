package modules

import (
	"context"
	"encoding/json"
	"time"

	"maagi/cmd/api/bootstrap"
	docServices "maagi/internal/modules/documents/application/services"
	docDomain "maagi/internal/modules/documents/domain"
	docAutogen "maagi/internal/modules/documents/infrastructure/adapters/autogen"
	docIntegration "maagi/internal/modules/documents/integration"
	ownerDomain "maagi/internal/modules/owner/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	reportingServices "maagi/internal/modules/reporting/application/services"
	"maagi/internal/shared/application/services"
	schedServices "maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
	schedRepos "maagi/internal/shared/infrastructure/repositories"
	schedInfra "maagi/internal/shared/infrastructure/scheduler"
	schedRiverJobs "maagi/internal/shared/infrastructure/scheduler/riverjobs"
	schedRoutes "maagi/internal/shared/interfaces/http/scheduling/routes"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// eventBusAdapter adapts domain.EventBus to services.EventPublisher interface
type eventBusAdapter struct {
	eventBus domain.EventBus
}

func (a *eventBusAdapter) Publish(ctx context.Context, event interface{}) error {
	// Allow publishing of both DomainEvent and scheduler.ScheduleTriggeredEvent
	switch ev := event.(type) {
	case domain.DomainEvent:
		return a.eventBus.Publish(ctx, ev)
	case schedInfra.ScheduleTriggeredEvent:
		// Wrap ScheduleTriggeredEvent into a BaseDomainEvent for the EventBus
		// Use a system user for scheduler-originated events
		systemUserID := domain.MustParseID("00000000-0000-0000-0000-000000000001")

		base := domain.NewBaseDomainEvent(
			ev.EventType,
			ev.ScheduleID,
			"schedule",
			systemUserID,
			ev.TenantID,
		)

		// Build payload with original fields
		payload := map[string]interface{}{
			"execution_id":  ev.ExecutionID.String(),
			"schedule_id":   ev.ScheduleID.String(),
			"definition_id": ev.DefinitionID.String(),
			"schedule_type": ev.ScheduleType,
			"event_stream":  ev.EventStream,
			"triggered_by":  ev.TriggeredBy,
			"triggered_at":  ev.TriggeredAt,
		}

		// Attempt to decode config JSON into a map
		if len(ev.Config) > 0 {
			var cfg map[string]interface{}
			if err := json.Unmarshal(ev.Config, &cfg); err == nil {
				payload["config"] = cfg
			} else {
				// Fallback to raw string if JSON is invalid
				payload["config_raw"] = string(ev.Config)
			}
		}

		base.Payload = payload
		return a.eventBus.Publish(ctx, base)
	default:
		return domain.NewDomainError("invalid_event", "Unsupported event type for publishing")
	}
}

// SchedulingModule handles scheduling and calendar event management
//
// Responsibilities:
// - Initialize schedule definition, tenant schedule, and execution repositories
// - Create scheduler and execution services
// - Register HTTP routes for schedule management endpoints
type SchedulingModule struct {
	// Repositories
	scheduleDefRepo    scheduling.ScheduleDefinitionRepository
	tenantScheduleRepo scheduling.TenantScheduleRepository
	executionRepo      scheduling.ScheduleExecutionRepository

	// Application services
	schedulerService *services.UniversalSchedulerService
	executionService *services.ScheduleExecutionService

	// Infrastructure
	executor *schedInfra.ScheduleExecutorImpl

	// Routes
	scheduleRoutes *schedRoutes.ScheduleRoutes
}

// noopCronScheduler satisfies services.CronScheduler for the River engine mode: the
// per-schedule in-memory cron registry is gone (next_run_at in the DB is the source of
// truth and the River dispatcher reads due rows), so registration is a no-op while the
// service still computes + persists next_run_at on create/update/resume.
type noopCronScheduler struct{}

func (noopCronScheduler) RegisterJob(domain.ID, string, string) error { return nil }
func (noopCronScheduler) UnregisterJob(domain.ID) error               { return nil }
func (noopCronScheduler) UpdateJob(domain.ID, string, string) error   { return nil }
func (noopCronScheduler) IsRegistered(domain.ID) bool                 { return false }
func (noopCronScheduler) GetJobCount() int                            { return 0 }
func (noopCronScheduler) ListJobs() []domain.ID                       { return nil }
func (noopCronScheduler) GetNextRun(domain.ID) (*time.Time, error)    { return nil, nil }
func (noopCronScheduler) HealthCheck() error                          { return nil }

// NewSchedulingModule creates a new scheduling module
func NewSchedulingModule() *SchedulingModule {
	return &SchedulingModule{}
}

// Name returns the module name for logging
func (m *SchedulingModule) Name() string {
	return "Scheduling"
}

// Startup initializes the configuration module with all dependencies
//
// Initialization flow:
// 1. Create repositories (schedule definitions, tenant schedules, executions)
// 2. Initialize scheduler infrastructure (cron scheduler, executor)
// 3. Create application services (scheduler service, execution service)
// 4. Register services in ServiceRegistry
func (m *SchedulingModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Scheduling module...")

	// === Phase 1: Initialize Repositories ===
	app.Logger.Info("Initializing scheduling repositories...")

	m.scheduleDefRepo = schedRepos.NewPostgresScheduleDefinitionRepository(app.PilotPgxPool)
	m.tenantScheduleRepo = schedRepos.NewPostgresTenantScheduleRepository(app.PilotPgxPool)
	m.executionRepo = schedRepos.NewPostgresScheduleExecutionRepository(app.PilotPgxPool)

	// Register repositories
	app.RepositoryRegistry.MustRegister("scheduling.definition", m.scheduleDefRepo)
	app.RepositoryRegistry.MustRegister("scheduling.tenantSchedule", m.tenantScheduleRepo)
	app.RepositoryRegistry.MustRegister("scheduling.execution", m.executionRepo)

	app.Logger.Info("Scheduling repositories registered successfully")

	// === Phase 2: Initialize Infrastructure Services ===
	app.Logger.Info("Initializing scheduling infrastructure...")

	// Create event publisher adapter
	eventPublisher := &eventBusAdapter{eventBus: app.EventSystem.GetEventBus()}

	// Create executor first (it doesn't depend on cron scheduler)
	m.executor = schedInfra.NewScheduleExecutor(
		m.tenantScheduleRepo,
		m.executionRepo,
		m.scheduleDefRepo,
		eventPublisher,
	)

	// Bridge recurring schedules to Documents module where applicable
	if svc, ok := bootstrap.GetTyped[*docServices.DocumentGenerationService](app.ServiceRegistry, "documents.generationService"); ok {
		// Register handler for financial invoice generation schedules to generate DocumentType invoice
		defaultType := docDomain.TypeInvoice
		handler := docIntegration.NewDocumentScheduleActionHandler(svc, app.Logger, &defaultType)
		m.executor.RegisterActionHandler("invoice_generation", handler)
		app.Logger.Info("Registered Documents schedule action handler",
			domain.Field{Key: "schedule_type", Value: "invoice_generation"},
			domain.Field{Key: "document_type", Value: string(defaultType)})
		// Register batch document generation handler for monthly owner statements and rental invoices
		ownerRepo, ownerOk := bootstrap.GetTypedRepo[ownerDomain.OwnerRepository](app.RepositoryRegistry, "owner.owner")
		rentalRepo, rentalOk := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](app.RepositoryRegistry, "rental.rental")
		if ownerOk && rentalOk {
			leaseRepo := rentalRepo.Leases()
			batchHandler := docAutogen.NewBatchDocumentGenerationHandler(svc, ownerRepo, leaseRepo, app.Logger)
			m.executor.RegisterActionHandler(docAutogen.ScheduleTypeMonthlyOwnerStatements, batchHandler)
			m.executor.RegisterActionHandler(docAutogen.ScheduleTypeMonthlyRentalInvoices, batchHandler)
			app.Logger.Info("Registered Documents batch schedule action handler",
				domain.Field{Key: "schedule_types", Value: "monthly_owner_statements, monthly_rental_invoices"})
		} else {
			app.Logger.Warn("owner.owner or rental.rental not found; batch document schedule handlers not registered")
		}
	} else {
		app.Logger.Warn("documents.generationService not found; schedule action handlers not registered")
	}

	// Engine selection: default in-process robfig/cron; SCHEDULING_ENGINE=river uses
	// the DB-driven River dispatcher-sweep (see
	// docs/proposals/architecture/universal-scheduler-river-consolidation.md).
	// The Universal Scheduler runs exclusively on River (the in-process robfig/cron
	// engine was retired — see
	// docs/proposals/architecture/universal-scheduler-river-consolidation.md). The
	// service keeps a CronScheduler seam for its CRUD, satisfied by a no-op:
	// next_run_at in the DB is the source of truth and the River dispatcher reads due
	// rows, so there is no in-memory registry to maintain.
	app.Logger.Info("Scheduling engine: River (dispatcher sweep)")

	app.Logger.Info("Scheduling infrastructure initialized")

	// === Phase 3: Initialize Application Services ===
	app.Logger.Info("Initializing scheduling services...")

	m.schedulerService = schedServices.NewUniversalSchedulerService(
		m.scheduleDefRepo,
		m.tenantScheduleRepo,
		noopCronScheduler{},
		eventPublisher,
	)

	m.executionService = schedServices.NewScheduleExecutionService(
		m.executionRepo,
		m.tenantScheduleRepo,
		eventPublisher,
	)

	// Register services
	app.ServiceRegistry.MustRegister("scheduling.schedulerService", m.schedulerService)
	app.ServiceRegistry.MustRegister("scheduling.executionService", m.executionService)

	app.Logger.Info("Scheduling services registered successfully")

	// === Phase 4: Build the River dispatcher-sweep runtime ===
	// No in-memory registry — the dispatcher reads due rows from the DB each tick.
	// Runs on the shared River client (StartRiverJobs).
	riverLog := riverJobsLogger()
	dispatchInterval := parseDurationEnv("SCHEDULING_DISPATCH_INTERVAL")
	host := riverJobHost(app)
	if err := host.Add("scheduling", schedRiverJobs.ScheduleDispatcherConfig(host.Workers(), m.tenantScheduleRepo, m.executor, dispatchInterval, riverLog)); err != nil {
		return err
	}

	// First-boot repair: active recurring schedules with a NULL next_run_at would
	// never be picked up by the dispatcher's due query — seed them. Idempotent +
	// safe across instances (atomic claim on observed=NULL).
	if n, nerr := schedRiverJobs.NormalizeNextRun(ctx, m.tenantScheduleRepo, riverLog); nerr != nil {
		app.Logger.Warn("Scheduling: next_run_at normalization failed (non-fatal)",
			domain.Field{Key: "error", Value: nerr.Error()})
	} else if n > 0 {
		app.Logger.Info("Scheduling: normalized next_run_at for recurring schedules",
			domain.Field{Key: "count", Value: n})
	}

	app.Logger.Info("Scheduling River dispatcher wired (started in Start)")

	// === Phase 5: HTTP Routes (Create route handler) ===
	m.scheduleRoutes = schedRoutes.NewScheduleRoutes(
		m.schedulerService,
		m.executionService,
		m.scheduleDefRepo,
		m.tenantScheduleRepo,
		m.executionRepo,
		m.executor,
		app.Logger,
	)

	// === Phase 6: Wire Home/My Work's per-user agenda read-port ===
	// Reporting (priority 3) starts well before Scheduling (priority 19), so
	// its KPI tracker is already registered here — mirroring the
	// CollectionRateReader wiring pattern in financial_startup.go.
	if reportingModuleAny := app.ModuleRegistry.GetModule("Reporting"); reportingModuleAny != nil {
		if reportingModule, ok := reportingModuleAny.(*ReportingModule); ok {
			if kpiTrackerTyped, ok := reportingModule.GetKPITrackerService().(*reportingServices.KPITrackerService); ok {
				kpiTrackerTyped.SetUserAgendaReader(newUserAgendaAdapter(m.tenantScheduleRepo))
				app.Logger.Info("  - My Work wired with user-agenda reader")
				// Financial Control Center, Increment 1 — upcoming deadlines
				// (same repo, agency-wide rather than per-user).
				kpiTrackerTyped.SetDeadlinesReader(newDeadlinesAdapter(m.tenantScheduleRepo))
				app.Logger.Info("  - Control Center wired with upcoming-deadlines reader")
			}
		}
	}

	app.Logger.Info("Scheduling module started successfully")
	return nil
}

// RegisterRoutes registers HTTP routes for schedule management
func (m *SchedulingModule) RegisterRoutes(app *bootstrap.Application) error {
	app.Logger.Info("Registering schedule routes...")

	// Get auth module for middleware
	authModule := app.ModuleRegistry.GetModule("Auth").(*AuthModule)
	authMiddleware := authModule.GetAuthMiddleware()

	// Create API v1 routes group
	apiV1 := app.Router.Group("/api/v1")
	apiV1.Use(authMiddleware.RequireAuth())
	apiV1.Use(sharedMiddleware.TenantContextMiddleware())

	// Register schedule routes
	m.scheduleRoutes.RegisterRoutes(apiV1)

	app.Logger.Info("Schedule routes registered successfully")
	app.Logger.Info("   - GET /api/v1/schedules/definitions (list schedule definitions)")
	app.Logger.Info("   - GET /api/v1/schedules/definitions/:type (get schedule definition)")
	app.Logger.Info("   - POST /api/v1/schedules (create schedule)")
	app.Logger.Info("   - GET /api/v1/schedules (list schedules)")
	app.Logger.Info("   - GET /api/v1/schedules/:id (get schedule)")
	app.Logger.Info("   - PUT /api/v1/schedules/:id (update schedule)")
	app.Logger.Info("   - DELETE /api/v1/schedules/:id (delete schedule)")
	app.Logger.Info("   - POST /api/v1/schedules/:id/pause (pause schedule)")
	app.Logger.Info("   - POST /api/v1/schedules/:id/resume (resume schedule)")
	app.Logger.Info("   - POST /api/v1/schedules/:id/test (test notification)")
	app.Logger.Info("   - POST /api/v1/schedules/:id/run-now (execute schedule immediately)")
	app.Logger.Info("   - POST /api/v1/schedules/run-due (execute all due schedules for tenant)")
	app.Logger.Info("   - GET /api/v1/schedules/:id/history (get execution history)")
	app.Logger.Info("   - GET /api/v1/schedules/debug/cron-status (debug cron scheduler status)")

	return nil
}

// GetSchedulerService returns the scheduler service
func (m *SchedulingModule) GetSchedulerService() *services.UniversalSchedulerService {
	return m.schedulerService
}

// GetExecutionService returns the execution service
func (m *SchedulingModule) GetExecutionService() *services.ScheduleExecutionService {
	return m.executionService
}

// GetScheduleDefinitionRepository returns the schedule definition repository
func (m *SchedulingModule) GetScheduleDefinitionRepository() scheduling.ScheduleDefinitionRepository {
	return m.scheduleDefRepo
}

// GetTenantScheduleRepository returns the tenant schedule repository
func (m *SchedulingModule) GetTenantScheduleRepository() scheduling.TenantScheduleRepository {
	return m.tenantScheduleRepo
}

// GetExecutionRepository returns the execution repository
func (m *SchedulingModule) GetExecutionRepository() scheduling.ScheduleExecutionRepository {
	return m.executionRepo
}

// GetExecutor returns the schedule executor for cross-module handler registration
func (m *SchedulingModule) GetExecutor() *schedInfra.ScheduleExecutorImpl {
	return m.executor
}
