package modules

import (
	"context"
	"fmt"
	"time"

	"maagi/cmd/api/bootstrap"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	rentalRepos "maagi/internal/modules/rental/infrastructure/repositories"
	rentalHandlers "maagi/internal/modules/rental/presentation/handlers"
	tenantInterfaces "maagi/internal/modules/tenant/application/interfaces"
	tenantResolvers "maagi/internal/modules/tenant/application/resolvers"
	tenantServices "maagi/internal/modules/tenant/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
	tenantInfra "maagi/internal/modules/tenant/infrastructure"
	tenantRepos "maagi/internal/modules/tenant/infrastructure/repositories"
	tenantHandlers "maagi/internal/modules/tenant/presentation/handlers"
	tenantRoutes "maagi/internal/modules/tenant/presentation/routes"
	userServices "maagi/internal/modules/user/application/services"
	userRepos "maagi/internal/modules/user/infrastructure/repositories"
	sharedServices "maagi/internal/shared/application/services"
	"maagi/internal/shared/config"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedInfraRepos "maagi/internal/shared/infrastructure/repositories"
	sharedHandlers "maagi/internal/shared/presentation/handlers"
	workflowRoutes "maagi/internal/shared/presentation/routes"
	sharedRepos "maagi/internal/shared/repositories"

	"github.com/gin-gonic/gin"
)

// TenantModule handles multi-tenancy and onboarding initialization
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Initialize tenant repositories (tenant, onboarding, registration)
// - Create tenant services (tenant, onboarding, registration, system admin)
// - Manage tenant-related event handlers
// - Register HTTP routes for tenant and registration endpoints
type TenantModule struct {
	// Repositories
	tenantRepo       *tenantRepos.SqlcTenantRepository
	onboardingRepo   *tenantRepos.SqlcOnboardingRepository
	registrationRepo tenantInterfaces.RegistrationRepository

	// Core services
	tenantService                 *tenantServices.TenantService
	onboardingService             *tenantServices.OnboardingService
	registrationValidationService *tenantServices.RegistrationValidationService
	selfRegistrationService       *tenantServices.SelfRegistrationService
	systemAdminMigrationService   *tenantServices.SystemAdminMigrationService

	// Tenant status cache for middleware enforcement
	tenantStatusCache *tenantServices.TenantStatusCache

	// Workflow config service — created in Startup so other modules can consume it
	workflowConfigService *sharedServices.WorkflowConfigService

	// Customizations resolvers — created in Startup so downstream modules
	// (Property, Invoice, etc.) can fetch them during their own Startup
	// via ServiceRegistry lookup. Fetched once, reused across every request.
	countryPackReader              *tenantResolvers.PostgresCountryPackReader
	uiSchemaResolver               *tenantResolvers.UISchemaResolver
	currencyResolver               *tenantResolvers.CurrencyResolver
	dialCodeResolver               *tenantResolvers.DialCodeResolver
	feeCatalogResolver             *tenantResolvers.FeeCatalogResolver
	renterDocumentCultureResolver  *tenantResolvers.RenterDocumentCultureResolver
	moveInspectionTemplateResolver *tenantResolvers.MoveInspectionTemplateResolver
	chargeScheduleResolver         *tenantResolvers.ChargeScheduleResolver
}

// NewTenantModule creates a new tenant module
func NewTenantModule() *TenantModule {
	return &TenantModule{}
}

// Name returns the module name for logging
func (m *TenantModule) Name() string {
	return "Tenant"
}

// Startup initializes the tenant module with all dependencies
//
// Initialization flow:
// 1. Create repositories (tenant, onboarding, registration)
// 2. Register repositories in RepositoryRegistry
// 3. Create core services (tenant, onboarding, registration validation)
// 4. Register services in ServiceRegistry
//
// NOTE: Some services have cross-module dependencies:
// - SelfRegistrationService needs email service adapter (from Notification module)
// - SystemAdminMigrationService needs user repositories (from User module)
//
// These dependencies are currently satisfied via helper methods until
// full module migration is complete.
func (m *TenantModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Tenant module...")

	// === Phase 1: Initialize Repositories ===
	app.Logger.Info("Initializing tenant repositories...")

	// L2 kv store ON (CFG.3a read overlay + CFG.3b dual-write): getSettings overlays
	// config.tenant_settings over the organizations.settings blob (store wins, blob
	// fallback), and ApplyConfigKnobs dual-writes blob + store atomically. Readers not
	// yet repointed read the blob; both stay consistent via the dual-write. Behaviour-
	// neutral; the store becomes the sole source once CFG.3c drops the blob.
	m.tenantRepo = tenantRepos.NewSqlcTenantRepositoryWithL2Store(
		app.PilotPgxPool,
		sharedInfraRepos.NewPostgresTenantConfigStore(app.PilotPgxPool),
	)
	m.onboardingRepo = tenantRepos.NewSqlcOnboardingRepository(app.PilotPgxPool)
	m.registrationRepo = tenantRepos.NewPostgresRegistrationRepository(app.PilotPgxPool)

	// Shared pgx-backed unit-of-work for the tenant services (replaces the GORM
	// RunInTransaction path). Runs on the same dedicated, RLS-fenced pilot pool
	// the sqlc repos use, so a service's WithinTenantTx and the repos it calls
	// share ONE transaction.
	tenantTxManager := database.NewPgxTxManager(app.PilotPgxPool)

	// Register repositories in registry for cross-module access
	// NOTE: Auth module needs tenantRepo for authentication
	app.RepositoryRegistry.MustRegister("tenant.tenant", m.tenantRepo)
	app.RepositoryRegistry.MustRegister("tenant.onboarding", m.onboardingRepo)
	app.RepositoryRegistry.MustRegister("tenant.registration", m.registrationRepo)

	app.Logger.Info("Tenant repositories registered successfully")

	// === Phase 1.5: Initialize Tenant Status Cache ===
	// Runs in middleware before the per-request RLS tx is opened; the sqlc repo's
	// GetStatusByID scopes the read with the tenant GUC so it resolves without
	// platform-admin role — the pgx replacement for the retired SuperDB read.
	m.tenantStatusCache = tenantServices.NewTenantStatusCache(m.tenantRepo, app.Logger, 30*time.Second)
	app.Logger.Info("Tenant status cache initialized (TTL: 30s)")

	// === Phase 2: Initialize Core Services ===
	app.Logger.Info("Initializing tenant services...")

	// Create core tenant service
	m.tenantService = tenantServices.NewTenantService(
		m.tenantRepo,
		m.onboardingRepo,
		nil, // Notification service placeholder (will be added later)
		app.GetEventBus(),
		app.Logger,
		tenantTxManager,
		m.tenantRepo, // TenantResetter (ResetTenantData + DeleteTenantUsers)
		app.OutboxStore,
	)

	// Regulatory profile repo is shared across the onboarding service (for
	// auto-deriving Settings.RegulatoryProfile from country — bug #473
	// follow-up) and the workflow config service below. Created here so
	// both can reference it.
	regulatoryProfileRepo := sharedInfraRepos.NewCountryProfileRepository(app.PilotPgxPool)

	// Create onboarding service
	m.onboardingService = tenantServices.NewOnboardingService(
		m.tenantRepo,
		m.onboardingRepo,
		regulatoryProfileRepo,
		app.GetEventBus(),
		app.Logger,
		tenantTxManager,
		app.OutboxStore,
	)

	// Register core services
	app.ServiceRegistry.MustRegister("tenant.tenantService", m.tenantService)
	app.ServiceRegistry.MustRegister("tenant.onboardingService", m.onboardingService)

	app.Logger.Info("Core tenant services registered successfully")

	// === Phase 2.5: Workflow Config Service ===
	// Created early so other modules (Documents) can consume it during their RegisterRoutes.
	workflowDefRepo := sharedInfraRepos.NewPostgresWorkflowDefinitionRepository(app.PilotPgxPool)
	m.workflowConfigService = sharedServices.NewWorkflowConfigService(
		workflowDefRepo,
		regulatoryProfileRepo,
		tenantInfra.NewTenantWorkflowSettingsProvider(app.PilotPgxPool),
	)
	app.ServiceRegistry.MustRegister("shared.workflowConfigService", m.workflowConfigService)
	app.Logger.Info("Workflow config service registered in service registry")

	// === Phase 2.6: Customizations resolvers ===
	// Created in Startup (not RegisterRoutes) so downstream modules can
	// depend on them during their OWN Startup — e.g. Property module
	// fetches tenant.currencyResolver in its Startup for the property
	// service. Registering later (in RegisterRoutes) would run AFTER every
	// module's Startup, breaking that ordering.
	//
	// One CountryPackReader instance is shared by every resolver (both
	// stateless; no reason to duplicate the DB access wrapper).
	m.countryPackReader = tenantResolvers.NewPostgresCountryPackReader(m.tenantRepo, regulatoryProfileRepo)
	m.currencyResolver = tenantResolvers.NewCurrencyResolver(m.countryPackReader)
	m.dialCodeResolver = tenantResolvers.NewDialCodeResolver(m.countryPackReader)
	// Fee-catalog resolver: constructed here (not in RegisterRoutes) because the
	// financial first-invoice generator and the rental first-payment composer
	// consume it during THEIR Startup — which runs before any module's
	// RegisterRoutes. Tenant is priority 0, so registering it here makes it
	// available to every later module's Startup.
	m.feeCatalogResolver = tenantResolvers.NewFeeCatalogResolver(
		m.tenantRepo,
		m.countryPackReader,
		tenantDomain.DefaultFeeCatalog(),
	)
	// Gap B — renter document-culture (notice_first | invoice_first). Both
	// ports (tenant repo L2, country-pack reader L1) are already available
	// in THIS module's Startup, unlike the payment-method catalog resolver
	// which needs a cross-module financial port — see docs/proposals/agency/
	// renter-statements-and-document-culture.md §2.
	m.renterDocumentCultureResolver = tenantResolvers.NewRenterDocumentCultureResolver(m.tenantRepo, m.countryPackReader)
	// Move-in/move-out inspection template (rental consumes this in its Startup
	// via the tenant.moveInspectionTemplateResolver lookup). L2 reader is the
	// tenant repo; L1 reader is the shared country-pack reader.
	m.moveInspectionTemplateResolver = tenantResolvers.NewMoveInspectionTemplateResolver(m.tenantRepo, m.countryPackReader)
	// Move-out standard-charge schedule (barème) — L1 pack + L2 tenant additions.
	m.chargeScheduleResolver = tenantResolvers.NewChargeScheduleResolver(m.tenantRepo, m.countryPackReader)
	app.ServiceRegistry.MustRegister("tenant.currencyResolver", m.currencyResolver)
	app.ServiceRegistry.MustRegister("tenant.dialCodeResolver", m.dialCodeResolver)
	// Owner and renter vocabulary of the agency's country (categories, legal forms, labels, aliases):
	// read by the owner, rental and import modules when they parse and check a category or a legal form.
	app.ServiceRegistry.MustRegister(PartyVocabularyResolverName, tenantResolvers.NewPartyVocabularyResolver(m.countryPackReader))
	app.ServiceRegistry.MustRegister("tenant.feeCatalogResolver", m.feeCatalogResolver)
	app.ServiceRegistry.MustRegister("tenant.renterDocumentCultureResolver", m.renterDocumentCultureResolver)
	app.ServiceRegistry.MustRegister("tenant.moveInspectionTemplateResolver", m.moveInspectionTemplateResolver)
	app.ServiceRegistry.MustRegister("tenant.chargeScheduleResolver", m.chargeScheduleResolver)
	// The tenant repo backs the move-inspection-template L2 override editor
	// (read raw override + versioned write) consumed by rental's move-event
	// service. Registered as the concrete repo; rental type-asserts a narrow
	// read/write port via bootstrap.GetTyped.
	app.ServiceRegistry.MustRegister("tenant.moveInspectionTemplateStore", m.tenantRepo)
	// Registered as the CountryPackReader interface (not the concrete
	// *PostgresCountryPackReader) so cross-module consumers (e.g. the
	// Financial module's go-forward First Invoice wiring, IF-12) can type-
	// assert against the interface via bootstrap.GetTyped without importing
	// the concrete type.
	app.ServiceRegistry.MustRegister("tenant.countryPackReader", tenantResolvers.CountryPackReader(m.countryPackReader))
	// By-CODE country-pack reader (concrete type — its GetPaymentProfileForCountry /
	// GetFeeCatalogForCountry methods are not on the CountryPackReader interface).
	// Consumed by the Financial module's platform-admin country first-invoice simulator.
	app.ServiceRegistry.MustRegister("tenant.countryPackByCodeReader", m.countryPackReader)
	// Whether documents and messages name people with their title: the agency's
	// choice, else its country's, else on (localization.party_titles).
	sharedDomain.SetPartyTitlesPolicy(partyTitlesAdapter{snap: m.tenantRepo, pack: m.countryPackReader}.Shown)
	app.Logger.Info("Customizations resolvers (currency, dial code, country pack) registered in service registry")

	// === Phase 3: Cross-Module Services (Deferred) ===
	// NOTE: RegistrationValidationService, SelfRegistrationService, and SystemAdminMigrationService
	// creation deferred until dependent modules provide required services
	// These will be created via helper methods called from main.go for now
	app.Logger.Info("Tenant HTTP setup (partial - complex services managed by main.go)")
	app.Logger.Debug("Tenant module services with cross-dependencies will be fully migrated in Phase 2.5")

	// === Phase 4: Event Handlers (Placeholder) ===
	// NOTE: Event handler registration will be added in Phase 2.2
	// Tenant module publishes domain events for:
	// - TenantCreated
	// - TenantUpdated
	// - OnboardingCompleted
	// - RegistrationRequested

	app.Logger.Info("Tenant module started successfully")
	app.Logger.Info(fmt.Sprintf("  - Repositories: 3 (tenant, onboarding, registration)"))
	app.Logger.Info(fmt.Sprintf("  - Services: 2 core services (tenantService, onboardingService)"))

	return nil
}

// InitializeCrossModuleServices creates services that depend on other modules
// This is called from main.go after all required modules are initialized
func (m *TenantModule) InitializeCrossModuleServices(
	app *bootstrap.Application,
	authUserRepo sharedRepos.UserRepository,
	emailServiceAdapter *tenantServices.EmailServiceAdapter,
	userRepo sharedRepos.UserRepository,
	roleRepo sharedRepos.RoleRepository,
	crossTenantAccessRepo *userRepos.CrossTenantAccessRepository,
	baseURL string,
) error {
	app.Logger.Info("Initializing tenant cross-module services...")

	// Create registration validation service (needs auth user repo)
	m.registrationValidationService = tenantServices.NewRegistrationValidationService(
		m.tenantRepo,
		authUserRepo,
		m.tenantRepo, // TenantSlugReader (ExistsBySlug)
		app.Logger,
	)

	// Create self-registration service (needs multiple dependencies)
	m.selfRegistrationService = tenantServices.NewSelfRegistrationService(
		m.registrationRepo,
		m.tenantService,
		m.registrationValidationService,
		emailServiceAdapter,
		app.GetEventBus(),
		app.Logger,
		baseURL,
	)

	// Create system admin migration service (needs user repos and cross-tenant access)
	m.systemAdminMigrationService = tenantServices.NewSystemAdminMigrationService(
		userRepo,
		roleRepo,
		crossTenantAccessRepo,
		m.tenantRepo,
		app.Logger,
	)

	// Register these services
	app.ServiceRegistry.MustRegister("tenant.registrationValidationService", m.registrationValidationService)
	app.ServiceRegistry.MustRegister("tenant.selfRegistrationService", m.selfRegistrationService)
	app.ServiceRegistry.MustRegister("tenant.systemAdminMigrationService", m.systemAdminMigrationService)

	app.Logger.Info("Tenant cross-module services registered successfully")
	return nil
}

// RegisterRoutes is a helper to set up tenant routes (to be called from main.go for now)
// This will be integrated into Startup() once all dependencies are resolved
func (m *TenantModule) RegisterRoutes(
	app *bootstrap.Application,
	onboardingProgressService *userServices.OnboardingProgressService,
	authMiddleware gin.HandlerFunc,
) error {
	app.Logger.Info("Registering tenant HTTP routes...")

	// Create handlers
	tenantHandler := tenantHandlers.NewTenantHandler(m.tenantService, m.onboardingService, config.GetGlobalFlags())
	onboardingHandler := tenantHandlers.NewOnboardingHandler(
		m.onboardingService,
		onboardingProgressService,
		app.Logger,
	)

	// L1 country-pack reader (config.country_profiles) for the admin /admin/config/countries reads.
	// Regulatory L1 cutover: the legacy /regulatory-profiles/* handler is retired — writes/history/rollback
	// go through the config-country write path (WithCountryWrite below).
	var regulatoryProfileRepo sharedDomain.RegulatoryProfileRepository = sharedInfraRepos.NewCountryProfileRepository(app.PilotPgxPool)

	// Create lease numbering handler (uses rental infrastructure, wired here because
	// the routes live under /tenants/current/ in the tenant route group).
	leaseNumberingRepo := rentalRepos.NewLeaseNumberingRepository(app.PilotPgxPool)
	leaseNumberingGenerator := rentalDomain.NewTemplateLeaseNumberGenerator(leaseNumberingRepo)
	leaseNumberingSvc := rentalServices.NewLeaseNumberingService(leaseNumberingRepo, leaseNumberingGenerator, rentalRepos.NewLeaseNumberingConfirmationStore(app.PilotPgxPool))
	leaseNumberingHandler := rentalHandlers.NewLeaseNumberingHandler(leaseNumberingSvc)

	// Create settings handler (F9: PATCH /tenants/current/accounting-settings)
	tenantSettingsHandler := tenantHandlers.NewTenantSettingsHandler(m.tenantRepo, app.Logger)

	// Payment Method Catalog Phase 2, Stage C — wire the financial module's
	// catalog into the settings handler for the provenance read (C1b) and
	// write-path cache invalidation (C2). Looked up via ServiceRegistry (not
	// a direct import) so the tenant module never depends on
	// internal/modules/financial/...; the financial module registers the
	// concrete *services.PaymentMethodCatalog under this key in its own
	// Startup, and it's fetched here through tenantHandlers.PaymentMethodCatalogPort
	// — the narrow interface TenantSettingsHandler actually needs. Safe by
	// construction: StartupAll() runs every module's Startup (financial's
	// included) before main.go calls ANY module's RegisterRoutes.
	if pmCatalog, ok := bootstrap.GetTyped[tenantHandlers.PaymentMethodCatalogPort](app.ServiceRegistry, "financial.paymentMethodCatalog"); ok {
		tenantSettingsHandler.SetPaymentMethodCatalog(pmCatalog)
	} else {
		app.Logger.Warn("Payment method catalog: financial.paymentMethodCatalog unavailable — payment-method-catalog endpoints will be degraded (GET returns 503, PUT skips cache invalidation)")
	}

	// Gap B — renter document-culture. Constructed in THIS module's Startup
	// (no cross-module dependency), so just wire it directly.
	tenantSettingsHandler.SetRenterDocumentCultureResolver(m.renterDocumentCultureResolver)

	// Setup tenant routes
	tenantRoutes.SetupTenantRoutes(
		app.Router,
		tenantHandler,
		onboardingHandler,
		authMiddleware,
		leaseNumberingHandler,
		tenantSettingsHandler,
	)

	// Customizations framework handlers.
	//
	// CountryPackReader, CurrencyResolver, DialCodeResolver, and the
	// FeeCatalogResolver are all constructed + registered in Startup so
	// downstream modules can consume them during their own Startup. Here we
	// reuse the already-constructed feeCatalogResolver for the handler and
	// wire routes.
	// L3 (entity) deps for GET /config/effective?entity_type=&entity_id= (C2.6). Both registered by the
	// entitlement module Startup (before RegisterRoutes); nil-safe → the entity scope returns 501.
	entityConfigReader, _ := bootstrap.GetTyped[customizations.EntityConfigReader](app.ServiceRegistry, EntityConfigStoreName)
	entityConfigWriter, _ := bootstrap.GetTyped[customizations.EntityConfigWriter](app.ServiceRegistry, EntityConfigStoreName)
	entityOwnership, _ := bootstrap.GetTyped[*customizations.EntityOwnership](app.ServiceRegistry, EntityOwnershipName)
	customizationsHandler := tenantHandlers.NewCustomizationsHandler(
		m.feeCatalogResolver,
		m.tenantRepo,
		m.countryPackReader,
		tenantDomain.DefaultFeeCatalog(),
		regulatoryProfileRepo, // L1 per-layer reads (/admin/config/countries*)
		entityConfigReader,    // L3 entity overrides (read, ?entity_id=)
		entityConfigWriter,    // L3 entity overrides (write, PATCH ?entity_id=)
		entityOwnership,       // L3 entity authorization
	)
	// CFG.2b: surface the L1 tax sub-tree on the admin country read (GET /admin/config/countries/{code}).
	customizationsHandler.WithCountryTaxReader(sharedInfraRepos.NewCountryProfileRepository(app.PilotPgxPool))
	// CFG.6-country: wire the platform-admin L1 country write path (PATCH/history/rollback on
	// /admin/config/countries/{code}). GLOBAL reference data over the pilot pool; nil-safe (501 if absent).
	customizationsHandler.WithCountryWrite(sharedInfraRepos.NewPostgresCountryConfigStore(app.PilotPgxPool))
	// CFG.6: wire the platform-admin L0 write path (PATCH /admin/config/platform). The store + validator
	// registry are registered by the Entitlement module; domains (rental) register their struct-prefix
	// validators. Nil-safe — absent store → the endpoint returns 501.
	if platformStore, ok := bootstrap.GetTyped[*sharedInfraRepos.PostgresPlatformConfigStore](app.ServiceRegistry, PlatformConfigStoreName); ok && platformStore != nil {
		platformValidators, _ := bootstrap.GetTyped[*customizations.PlatformOverrideValidators](app.ServiceRegistry, PlatformOverrideValidatorsName)
		customizationsHandler.WithPlatformWrite(platformStore, platformValidators)
	}
	uiSchemaResolver := tenantResolvers.NewUISchemaResolver(m.countryPackReader)
	m.uiSchemaResolver = uiSchemaResolver
	uiSchemaHandler := tenantHandlers.NewUISchemaHandler(uiSchemaResolver)
	legalDetailsHandler := tenantHandlers.NewLegalDetailsHandler(
		tenantServices.NewLegalDetailsService(uiSchemaResolver, m.tenantService))
	tenantRoutes.LegalDetailsRoutes(app.Router.Group("/api/v1"), legalDetailsHandler, authMiddleware)

	// Item 4a — country picker: HTTP handler over the dial code resolver
	// (constructed in Startup so downstream modules could depend on it).
	dialCodeHandler := tenantHandlers.NewDialCodeHandler(m.dialCodeResolver)

	tenantRoutes.CustomizationsRoutes(app.Router.Group("/api/v1"), customizationsHandler, uiSchemaHandler, dialCodeHandler, authMiddleware)

	// Canonical unified /config namespace (consolidation Phase 2): registry-driven
	// schema/effective reads + generic versioned write + history/rollback, split
	// self (/config) vs platform-admin (/admin/config). See config_routes.go.
	tenantRoutes.ConfigRoutes(app.Router.Group("/api/v1"), customizationsHandler, tenantSettingsHandler, authMiddleware)

	// Setup workflow configuration routes (service created in Startup phase)
	workflowDefRepo := sharedInfraRepos.NewPostgresWorkflowDefinitionRepository(app.PilotPgxPool)

	workflowHandler := sharedHandlers.NewWorkflowConfigHandler(workflowDefRepo, m.workflowConfigService)
	workflowRoutes.WorkflowRoutes(app.Router.Group("/api/v1"), workflowHandler, authMiddleware)

	adminWorkflowHandler := sharedHandlers.NewAdminWorkflowHandler(workflowDefRepo)
	workflowRoutes.AdminWorkflowRoutes(app.Router.Group("/api/v1"), adminWorkflowHandler, authMiddleware)

	// Register outbox DLQ admin routes (Bug #467 — platform admin only).
	workflowRoutes.OutboxDLQRoutes(app.Router.Group("/api/v1"), app.OutboxStore, authMiddleware)

	app.Logger.Info("Tenant routes registered successfully")
	return nil
}

// RegisterEventHandlers registers tenant event handlers with the event system
func (m *TenantModule) RegisterEventHandlers(app *bootstrap.Application) error {
	app.Logger.Info("Registering tenant event handlers...")

	eventBus := app.GetEventBus()

	// Tenant event handlers
	// TODO: Move event handler registration logic here from main.go
	// This includes:
	// - TenantCreated event -> initialize tenant-specific resources
	// - OnboardingCompleted event -> activate tenant
	// - etc.

	_ = eventBus // Will be used for event handler registration

	app.Logger.Info("Tenant event handlers registered successfully")
	return nil
}

// GetTenantRepository returns the tenant repository for use by other modules
func (m *TenantModule) GetTenantRepository() *tenantRepos.SqlcTenantRepository {
	return m.tenantRepo
}

// GetOnboardingRepository returns the onboarding repository
func (m *TenantModule) GetOnboardingRepository() *tenantRepos.SqlcOnboardingRepository {
	return m.onboardingRepo
}

// GetRegistrationRepository returns the registration repository
func (m *TenantModule) GetRegistrationRepository() tenantInterfaces.RegistrationRepository {
	return m.registrationRepo
}

// GetTenantService returns the tenant service
// GetUISchemaResolver returns the country form resolver (set in RegisterRoutes).
func (m *TenantModule) GetUISchemaResolver() *tenantResolvers.UISchemaResolver {
	return m.uiSchemaResolver
}

func (m *TenantModule) GetTenantService() *tenantServices.TenantService {
	return m.tenantService
}

// GetOnboardingService returns the onboarding service
func (m *TenantModule) GetOnboardingService() *tenantServices.OnboardingService {
	return m.onboardingService
}

// GetRegistrationValidationService returns the registration validation service
func (m *TenantModule) GetRegistrationValidationService() *tenantServices.RegistrationValidationService {
	return m.registrationValidationService
}

// GetSelfRegistrationService returns the self-registration service
func (m *TenantModule) GetSelfRegistrationService() *tenantServices.SelfRegistrationService {
	return m.selfRegistrationService
}

// GetSystemAdminMigrationService returns the system admin migration service
func (m *TenantModule) GetSystemAdminMigrationService() *tenantServices.SystemAdminMigrationService {
	return m.systemAdminMigrationService
}

// GetTenantStatusCache returns the tenant status cache for middleware registration
func (m *TenantModule) GetTenantStatusCache() *tenantServices.TenantStatusCache {
	return m.tenantStatusCache
}

// PartyVocabularyResolverName is the registry name of the country owner and renter vocabulary resolver
// (customizations.PartyVocabularyResolver).
const PartyVocabularyResolverName = "tenant.partyVocabularyResolver"

// mustPartyVocabularyResolver returns the country vocabulary resolver the tenant module registers in its
// Startup (priority 0, before every other module). Missing, country rules would be skipped silently, so
// startup fails instead.
func mustPartyVocabularyResolver(app *bootstrap.Application) customizations.PartyVocabularyResolver {
	r, ok := bootstrap.GetTyped[customizations.PartyVocabularyResolver](app.ServiceRegistry, PartyVocabularyResolverName)
	if !ok || r == nil {
		panic("bootstrap: the party vocabulary resolver is not registered (tenant module Startup)")
	}
	return r
}
