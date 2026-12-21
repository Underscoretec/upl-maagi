package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	authServices "maagi/internal/modules/auth/application/services"
	fileServices "maagi/internal/modules/files/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	propertyEventHandlers "maagi/internal/modules/property/application/handlers"
	propertyServices "maagi/internal/modules/property/application/services"
	propertyRepos "maagi/internal/modules/property/infrastructure/repositories"
	propertyHandlers "maagi/internal/modules/property/presentation/handlers"
	propertyRoutes "maagi/internal/modules/property/presentation/routes"
	reportingServices "maagi/internal/modules/reporting/application/services"
	userServices "maagi/internal/modules/user/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// PropertyModule handles property management initialization
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Initialize property repositories (property, sales listing, rental listing, viewing, unit)
// - Create property services (property code, property, listing, unit)
// - Register HTTP routes for property endpoints
// - Manage property-related event handlers
type PropertyModule struct {
	// Repositories
	propertyRepo      *propertyRepos.PropertyRepository
	salesListingRepo  *propertyRepos.SalesListingRepository
	rentalListingRepo *propertyRepos.RentalListingRepository
	viewingRepo       *propertyRepos.PropertyViewingRepository
	unitRepo          *propertyRepos.UnitRepository

	// Services
	propertyCodeService *propertyServices.PropertyCodeService
	basePropertyService *propertyServices.PropertyService
	propertyService     *propertyServices.AuditedPropertyService // Audited wrapper
	listingService      *propertyServices.ListingService
	unitService         *propertyServices.UnitService

	// Handlers (created during RegisterRoutes)
	propertyHandler interface{}
	listingHandler  interface{}
	unitHandler     interface{}
}

// NewPropertyModule creates a new property module
func NewPropertyModule() *PropertyModule {
	return &PropertyModule{}
}

// Name returns the module name for logging
func (m *PropertyModule) Name() string {
	return "Property"
}

// Startup initializes the property module with all dependencies
//
// Initialization flow:
// 1. Create repositories (property, sales listing, rental listing, viewing)
// 2. Register repositories in RepositoryRegistry
// 3. Register HTTP routes (placeholder - needs UserActivityService from User module)
//
// NOTE: This is a phased implementation. Full route registration deferred until
// User module is migrated (needed for UserActivityService dependency).
func (m *PropertyModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Property module...")

	// === Phase 1: Initialize Repositories ===
	app.Logger.Info("Initializing property repositories...")

	m.propertyRepo = propertyRepos.NewPropertyRepository(app.PilotPgxPool)
	m.salesListingRepo = propertyRepos.NewSalesListingRepository(app.PilotPgxPool)
	m.rentalListingRepo = propertyRepos.NewRentalListingRepository(app.PilotPgxPool)
	m.viewingRepo = propertyRepos.NewPropertyViewingRepository(app.PilotPgxPool)
	m.unitRepo = propertyRepos.NewUnitRepository(app.PilotPgxPool)

	// Register repositories in registry for cross-module access
	// (e.g., bulk import, owner module, financial module)
	app.RepositoryRegistry.MustRegister("property.property", m.propertyRepo)
	app.RepositoryRegistry.MustRegister("property.salesListing", m.salesListingRepo)
	app.RepositoryRegistry.MustRegister("property.rentalListing", m.rentalListingRepo)
	app.RepositoryRegistry.MustRegister("property.viewing", m.viewingRepo)
	app.RepositoryRegistry.MustRegister("property.unit", m.unitRepo)

	app.Logger.Info("Property repositories registered successfully")

	// === Phase 2: Initialize Services ===
	app.Logger.Info("Initializing property services...")

	// Get KPI tracker service from reporting module
	reportingModule := app.ModuleRegistry.GetModule("Reporting").(*ReportingModule)
	kpiTracker := reportingModule.GetKPITrackerService().(*reportingServices.KPITrackerService)

	// Set unit repository on KPI tracker service (breaks circular dependency)
	// Reporting module initializes first without unit repo, Property module sets it here
	kpiTracker.SetUnitRepository(m.unitRepo)

	// Home/My Work (Phase 3): the "portfolio activity" read-port needs both
	// UserActivityService (User, priority 2) and m.propertyRepo (Property,
	// priority 7) — both are available here, after both modules have started.
	if userModule, ok := app.ModuleRegistry.GetModule("User").(*UserModule); ok {
		kpiTracker.SetPortfolioActivityReader(newPortfolioActivityAdapter(userModule.GetUserActivityService(), m.propertyRepo))
		app.Logger.Info("  - My Work wired with portfolio-activity reader")
	} else {
		app.Logger.Warn("User module not available; my-work portfolio_activity will be empty")
	}

	// Create property code service for automatic code generation
	m.propertyCodeService = propertyServices.NewPropertyCodeService(m.propertyRepo, app.Logger)

	// Fetch the CurrencyResolver published by the tenant module's bootstrap
	// (see cmd/api/bootstrap/modules/tenant.go). The resolver is required
	// for property services that emit Money values / currency codes
	// (GetPropertyOwnerStats today; analytics tomorrow). Fail loud if the
	// tenant module hasn't run yet — that's an ordering bug.
	currencyResolverRaw := app.ServiceRegistry.Get("tenant.currencyResolver")
	if currencyResolverRaw == nil {
		return fmt.Errorf("property module: tenant.currencyResolver not registered — tenant module must start first")
	}
	currencyResolver, ok := currencyResolverRaw.(propertyServices.CurrencyResolver)
	if !ok {
		return fmt.Errorf("property module: tenant.currencyResolver is not a CurrencyResolver (%T)", currencyResolverRaw)
	}

	// Initialize base property service with property code service, unit repository, and KPI tracking
	// Using NewPropertyServiceFull to enable auto-unit creation for non-multi-unit properties
	m.basePropertyService = propertyServices.NewPropertyServiceFull(m.propertyRepo, m.unitRepo, m.propertyCodeService, kpiTracker, currencyResolver)

	// Owner "Monthly Revenue" stat (#254) needs cross-module lease data. Wire a
	// lazy rental-backed reader that sums the owner's ongoing-lease monthly rent;
	// it resolves the rental lease repo from the registry at call time (rental
	// starts after property, so a direct dependency here would be nil).
	m.basePropertyService.SetOwnerRevenueReader(newOwnerRevenueAdapter(app.RepositoryRegistry))

	// Subscription-plan property quota (S3b.3). EntitlementModule (Priority 1) is
	// up before this module, so the service resolves here. Nil-safe if unavailable.
	if entMod, ok := app.ModuleRegistry.GetModule("Entitlement").(*EntitlementModule); ok && entMod.GetEntitlementService() != nil {
		m.basePropertyService.SetQuotaChecker(NewEntitlementQuotaAdapter(entMod.GetEntitlementService()))
		app.Logger.Info("Property quota enforcement wired to EntitlementService")
	}

	// Create listing service
	m.listingService = propertyServices.NewListingService(m.propertyRepo, m.salesListingRepo, m.rentalListingRepo, m.viewingRepo)

	// Create unit service for multi-unit property management
	m.unitService = propertyServices.NewUnitService(m.unitRepo, m.propertyRepo).
		WithLeaseSummaries(newUnitLeaseSummaryAdapter(app.RepositoryRegistry))

	// Register services in registry
	app.ServiceRegistry.MustRegister("property.propertyCodeService", m.propertyCodeService)
	app.ServiceRegistry.MustRegister("property.basePropertyService", m.basePropertyService)
	app.ServiceRegistry.MustRegister("property.listingService", m.listingService)
	app.ServiceRegistry.MustRegister("property.unitService", m.unitService)

	app.Logger.Info("Property services registered successfully (4 services)")

	// === Phase 3: Event Handlers (Placeholder) ===
	// NOTE: Event handler registration will be added in Phase 2.2
	// Property module may publish domain events for:
	// - PropertyCreated
	// - PropertyUpdated
	// - PropertyDeleted
	// - ListingPublished
	// - ViewingScheduled

	app.Logger.Info("Property module started successfully")
	app.Logger.Info(fmt.Sprintf("  - Repositories: 5 (property, salesListing, rentalListing, viewing, unit)"))
	app.Logger.Info(fmt.Sprintf("  - Services: 4 (propertyCodeService, basePropertyService, listingService, unitService)"))

	return nil
}

// RegisterRoutes sets up property routes following Pattern B
// Creates audited service wrapper and handlers from module's services, then passes them to route setup function
func (m *PropertyModule) RegisterRoutes(app *bootstrap.Application, userActivityService *userServices.UserActivityService, ownerRepo ownerDomain.OwnerRepository, authService *authServices.AuthService, authzService *authServices.AuthorizationService) error {
	app.Logger.Info("Registering property HTTP routes...")

	// Create audited wrapper around the base service (needs userActivityService)
	m.propertyService = propertyServices.NewAuditedPropertyServiceWithBase(m.basePropertyService, userActivityService)

	// Create handlers from module's services (Pattern B: handlers created by module)
	// Property handler gets owner repository for proper user_id to owner_id lookup
	m.propertyHandler = propertyHandlers.NewPropertyHandlerWithOwnerRepo(m.propertyService, ownerRepo)
	m.listingHandler = propertyHandlers.NewListingHandler(m.listingService)
	m.unitHandler = propertyHandlers.NewUnitHandler(m.unitService)

	// Create PropertyFileHandler for multipart file uploads if file service is available
	var propertyFileHandler *propertyHandlers.PropertyFileHandler
	if fileSvc, ok := bootstrap.GetTyped[*fileServices.FileService](app.ServiceRegistry, "files.fileService"); ok {
		propertyFileHandler = propertyHandlers.NewPropertyFileHandler(m.basePropertyService, fileSvc, app.Logger)
		app.Logger.Info("PropertyFileHandler created with file upload support")
	} else {
		app.Logger.Warn("files.fileService not found; property file uploads will use JSON-based fallback")
	}

	// Setup property routes with handlers (eliminates service duplication)
	propertyRoutes.SetupPropertyRoutes(
		app.Router,
		m.propertyHandler.(*propertyHandlers.PropertyHandler),
		m.listingHandler.(*propertyHandlers.ListingHandler),
		m.unitHandler.(*propertyHandlers.UnitHandler),
		app.Config,
		app.Logger,
		authService,
		authzService,
		propertyFileHandler,
	)

	app.Logger.Info("Property routes registered successfully")
	return nil
}

// GetPropertyRepository returns the property repository for use by other modules
func (m *PropertyModule) GetPropertyRepository() *propertyRepos.PropertyRepository {
	return m.propertyRepo
}

// GetPropertyHandler returns the property handler for use by other modules (e.g., owner routes)
func (m *PropertyModule) GetPropertyHandler() *propertyHandlers.PropertyHandler {
	return m.propertyHandler.(*propertyHandlers.PropertyHandler)
}

// GetSalesListingRepository returns the sales listing repository
func (m *PropertyModule) GetSalesListingRepository() *propertyRepos.SalesListingRepository {
	return m.salesListingRepo
}

// GetRentalListingRepository returns the rental listing repository
func (m *PropertyModule) GetRentalListingRepository() *propertyRepos.RentalListingRepository {
	return m.rentalListingRepo
}

// GetPropertyViewingRepository returns the property viewing repository
func (m *PropertyModule) GetPropertyViewingRepository() *propertyRepos.PropertyViewingRepository {
	return m.viewingRepo
}

// GetBasePropertyService returns the base property service for gRPC server
// Note: Returns base service (not audited) for gRPC integration
func (m *PropertyModule) GetBasePropertyService() *propertyServices.PropertyService {
	return m.basePropertyService
}

// GetListingService returns the listing service for gRPC server
func (m *PropertyModule) GetListingService() *propertyServices.ListingService {
	return m.listingService
}

// GetUnitRepository returns the unit repository for use by other modules
func (m *PropertyModule) GetUnitRepository() *propertyRepos.UnitRepository {
	return m.unitRepo
}

// GetUnitService returns the unit service for use by other modules
func (m *PropertyModule) GetUnitService() *propertyServices.UnitService {
	return m.unitService
}

// RegisterEventHandlers registers property module event handlers with the event bus
// This enables cross-aggregate coordination (e.g., lease activation updates unit status)
func (m *PropertyModule) RegisterEventHandlers(app *bootstrap.Application, eventBus sharedDomain.EventBus) error {
	app.Logger.Info("Registering property event handlers...")

	// Register UnitStatusEventHandler to handle lease lifecycle events
	// This updates unit status when leases are activated or terminated
	if err := propertyEventHandlers.RegisterUnitStatusEventHandler(
		eventBus,
		m.unitRepo,
		app.Logger,
		app.InboxStore,
	); err != nil {
		return fmt.Errorf("failed to register UnitStatusEventHandler: %w", err)
	}

	app.Logger.Info("Property event handlers registered successfully")
	return nil
}
