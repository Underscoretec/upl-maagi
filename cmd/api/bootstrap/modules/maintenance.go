package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	fileServices "maagi/internal/modules/files/application/services"
	financialRepositories "maagi/internal/modules/financial/infrastructure/repositories"
	"maagi/internal/modules/maintenance/application/services"
	"maagi/internal/modules/maintenance/domain"
	maintenanceEvents "maagi/internal/modules/maintenance/infrastructure/events"
	"maagi/internal/modules/maintenance/infrastructure/repositories"
	"maagi/internal/modules/maintenance/presentation/handlers"
	"maagi/internal/modules/maintenance/presentation/routes"
	rentalAdapters "maagi/internal/modules/rental/infrastructure/adapters"
	rentalRepos "maagi/internal/modules/rental/infrastructure/repositories"
	reportingServices "maagi/internal/modules/reporting/application/services"
	tenantInfra "maagi/internal/modules/tenant/infrastructure"
	sharedServices "maagi/internal/shared/application/services"
	sharedInfraRepos "maagi/internal/shared/infrastructure/repositories"
)

// MaintenanceModule handles maintenance requests, work orders, contractors, and preventive maintenance
// Following the Hybrid Modular Bootstrapping pattern
//
// Responsibilities:
// - Initialize maintenance repositories (requests, work orders, contractors)
// - Create maintenance services with event publishing
// - Register HTTP routes for maintenance APIs
type MaintenanceModule struct {
	// Repositories (using domain interfaces)
	maintenanceRequestRepo domain.MaintenanceRequestRepository
	workOrderRepo          domain.WorkOrderRepository
	contractorRepo         domain.ContractorRepository

	// Core Services
	maintenanceRequestService    *services.MaintenanceRequestService
	workOrderService             *services.WorkOrderService
	contractorService            *services.ContractorService
	contractorSelectionService   *services.ContractorSelectionService
	contractorPerformanceService *services.ContractorPerformanceService
	contractorOnboardingService  *services.ContractorOnboardingService
	preventiveMaintenanceService *services.PreventiveMaintenanceService
	reportingService             *services.ReportingService
}

// NewMaintenanceModule creates a new maintenance module
func NewMaintenanceModule() *MaintenanceModule {
	return &MaintenanceModule{}
}

// Name returns the module name for logging
func (m *MaintenanceModule) Name() string {
	return "Maintenance"
}

// Startup initializes the maintenance module with all dependencies
//
// Initialization flow:
// 1. Create repositories
// 2. Register repositories in RepositoryRegistry
// 3. Create services with event bus
// 4. Register HTTP routes
func (m *MaintenanceModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Maintenance module...")

	// === Phase 1: Initialize Repositories ===
	app.Logger.Info("Initializing maintenance repositories...")

	m.maintenanceRequestRepo = repositories.NewMaintenanceRequestRepository(app.PilotPgxPool)
	m.workOrderRepo = repositories.NewWorkOrderRepository(app.PilotPgxPool)
	m.contractorRepo = repositories.NewContractorRepository(app.PilotPgxPool)

	// Register repositories in registry
	app.RepositoryRegistry.MustRegister("maintenance.maintenanceRequest", m.maintenanceRequestRepo)
	app.RepositoryRegistry.MustRegister("maintenance.workOrder", m.workOrderRepo)
	app.RepositoryRegistry.MustRegister("maintenance.contractor", m.contractorRepo)

	app.Logger.Info("Maintenance repositories registered successfully")

	// === Phase 2: Initialize Core Services ===
	app.Logger.Info("Initializing maintenance services...")

	// Create maintenance event publisher with outbox pattern support
	// This ensures reliable event delivery using the Transactional Outbox Pattern
	maintenanceEventPublisher := maintenanceEvents.NewMaintenanceEventPublisher(
		app.EventSystem.GetEventBus(),
		app.Logger,
		app.OutboxStore,
	)

	app.Logger.Info("✅ Created maintenance event publisher with outbox pattern support")

	// Get KPI tracker service from reporting module
	reportingModule := app.ModuleRegistry.GetModule("Reporting").(*ReportingModule)
	kpiTracker := reportingModule.GetKPITrackerService()

	// Create workflow config service for config-driven maintenance transitions.
	// Uses the same pattern as the rental module bootstrap.
	workflowDefRepo := sharedInfraRepos.NewPostgresWorkflowDefinitionRepository(app.PilotPgxPool)
	regulatoryProfileRepo := sharedInfraRepos.NewCountryProfileRepository(app.PilotPgxPool)
	tenantWorkflowProvider := tenantInfra.NewTenantWorkflowSettingsProvider(app.PilotPgxPool)
	workflowConfigService := sharedServices.NewWorkflowConfigService(
		workflowDefRepo,
		regulatoryProfileRepo,
		tenantWorkflowProvider,
	)

	app.Logger.Info("Created workflow config service for maintenance module")

	// Core services
	m.maintenanceRequestService = services.NewMaintenanceRequestService(
		m.maintenanceRequestRepo,
		m.workOrderRepo,
		m.contractorRepo,
		maintenanceEventPublisher,
	).WithWorkflowConfigService(workflowConfigService)

	// Wire engagement status checker so CreateMaintenanceRequest rejects requests for closed engagements
	engagementModuleAny := app.ModuleRegistry.GetModule("Engagement")
	if engagementModuleAny != nil {
		if engagementModule, ok := engagementModuleAny.(*EngagementModule); ok {
			engagementAdapter := rentalAdapters.NewEngagementStatusAdapter(engagementModule.GetEngagementRepository())
			m.maintenanceRequestService.WithEngagementChecker(engagementAdapter)
		}
	}

	m.workOrderService = services.NewWorkOrderService(
		m.workOrderRepo,
		m.maintenanceRequestRepo,
		m.contractorRepo,
		maintenanceEventPublisher,
		kpiTracker.(*reportingServices.KPITrackerService),
	)

	// Home/My Work (Phase 3): the "my files" maintenance block + overdue KPI
	// read-port is wired here (not in reporting.go's own Startup) because it
	// needs m.maintenanceRequestRepo (Maintenance, priority 17), which starts
	// after Reporting (priority 3) — mirroring the CollectionRateReader wiring
	// pattern in financial_startup.go.
	kpiTracker.(*reportingServices.KPITrackerService).SetAssignedCaseReader(newAssignedCaseAdapter(m.maintenanceRequestRepo))
	kpiTracker.(*reportingServices.KPITrackerService).SetWorkItemCaseReader(newWorkItemCaseReader(m.maintenanceRequestRepo))
	app.Logger.Info("  - My Work wired with assigned-case reader")

	// Vendor sync: every contractor created/updated here writes a matching row to
	// financial.vendors so the identity layer is unified (proposal §4.4). The backfill
	// migration 20260411000009 pre-populated vendor rows for every pre-existing contractor.
	// Phase B: vendor is GORM-free — pgx pool only (no db param).
	partyAccountRepo, err := newPartyAccountRepository(app)
	if err != nil {
		return err
	}
	vendorRepo := financialRepositories.NewVendorRepository(app.PilotPgxPool, partyAccountRepo)
	m.contractorService = services.NewContractorService(
		m.contractorRepo,
		m.workOrderRepo,
		maintenanceEventPublisher,
		newContractorVendorSyncAdapter(vendorRepo),
	)

	app.Logger.Info("✅ Initialized core maintenance services")

	// === Phase 3: Initialize Advanced Services ===
	app.Logger.Info("Initializing advanced maintenance services...")

	m.contractorSelectionService = services.NewContractorSelectionService(
		m.contractorRepo,
		m.workOrderRepo,
	)

	m.contractorPerformanceService = services.NewContractorPerformanceService(
		m.contractorRepo,
		m.workOrderRepo,
	)

	m.contractorOnboardingService = services.NewContractorOnboardingService(
		m.contractorRepo,
		m.contractorService,
		maintenanceEventPublisher,
	)

	m.preventiveMaintenanceService = services.NewPreventiveMaintenanceService(
		m.workOrderRepo,
		m.contractorRepo,
		maintenanceEventPublisher,
	)

	m.reportingService = services.NewReportingService(
		m.maintenanceRequestRepo,
		m.workOrderRepo,
		m.contractorRepo,
		maintenanceEventPublisher,
	)

	app.Logger.Info("✅ Initialized advanced maintenance services")

	// === Phase 4: Register HTTP Routes ===
	app.Logger.Info("Registering maintenance routes...")

	// Get auth middleware
	authModule := app.ModuleRegistry.GetModule("Auth").(*AuthModule)
	authMiddleware := authModule.GetAuthMiddleware()

	// Resolve optional FileService for attachment uploads (provided by FilesModule).
	var fileSvc *fileServices.FileService
	if fs, ok := bootstrap.GetTyped[*fileServices.FileService](app.ServiceRegistry, "files.fileService"); ok {
		fileSvc = fs
		app.Logger.Info("FileService wired to maintenance routes (attachment uploads enabled)")
	} else {
		app.Logger.Info("files.fileService not found in registry; maintenance attachment uploads disabled")
	}

	// Register all maintenance routes using the services with event publisher
	routes.SetupMaintenanceRoutes(
		app.Router,
		app.PilotPgxPool,
		authMiddleware,
		m.maintenanceRequestService,
		m.workOrderService,
		m.contractorService,
		fileSvc,
	)

	// Renter portal: own-scoped /renters/me/maintenance (replaces the unscoped
	// agency-route access renters used to have). Needs the Rental module (priority 11,
	// started before this one) for renter-profile + lease reads.
	rentalModule, ok := app.ModuleRegistry.GetModule("Rental").(*RentalModule)
	if !ok || rentalModule == nil {
		return fmt.Errorf("maintenance renter portal requires the Rental module")
	}
	renterScope := newRenterScopeAdapter(
		rentalModule.GetRenterProfileRepository(),
		rentalRepos.NewRenterLeaseUnitReader(app.PilotPgxPool),
	)
	renterMaintenanceService := services.NewRenterMaintenanceService(m.maintenanceRequestService, renterScope)
	routes.SetupRenterMaintenanceRoutes(
		app.Router,
		authMiddleware,
		handlers.NewRenterMaintenanceHandler(renterMaintenanceService, fileSvc),
	)

	app.Logger.Info("Maintenance routes registered successfully")

	// === Summary ===
	app.Logger.Info("Maintenance module started successfully")
	app.Logger.Info(fmt.Sprintf("  - Repositories: 3 (maintenanceRequest, workOrder, contractor)"))
	app.Logger.Info(fmt.Sprintf("  - Core Services: 3 (maintenanceRequest, workOrder, contractor)"))
	app.Logger.Info(fmt.Sprintf("  - Advanced Services: 5 (selection, performance, onboarding, preventive, reporting)"))
	app.Logger.Info(fmt.Sprintf("  - HTTP Routes: 67 endpoints"))
	app.Logger.Info("  - Maintenance Requests: 14 endpoints")
	app.Logger.Info("  - Work Orders: 19 endpoints")
	app.Logger.Info("  - Contractors: 18 endpoints")
	app.Logger.Info("  - Preventive Maintenance: 9 endpoints")
	app.Logger.Info("  - Reporting & Analytics: 7 endpoints")

	return nil
}

// GetMaintenanceRequestRepository returns the maintenance request repository
func (m *MaintenanceModule) GetMaintenanceRequestRepository() domain.MaintenanceRequestRepository {
	return m.maintenanceRequestRepo
}

// GetWorkOrderRepository returns the work order repository
func (m *MaintenanceModule) GetWorkOrderRepository() domain.WorkOrderRepository {
	return m.workOrderRepo
}

// GetContractorRepository returns the contractor repository
func (m *MaintenanceModule) GetContractorRepository() domain.ContractorRepository {
	return m.contractorRepo
}

// GetMaintenanceRequestService returns the maintenance request service
func (m *MaintenanceModule) GetMaintenanceRequestService() *services.MaintenanceRequestService {
	return m.maintenanceRequestService
}

// GetWorkOrderService returns the work order service
func (m *MaintenanceModule) GetWorkOrderService() *services.WorkOrderService {
	return m.workOrderService
}

// GetContractorService returns the contractor service
func (m *MaintenanceModule) GetContractorService() *services.ContractorService {
	return m.contractorService
}
