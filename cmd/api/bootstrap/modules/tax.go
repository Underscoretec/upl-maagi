package modules

import (
	"context"
	"fmt"
	"os"

	"github.com/gin-gonic/gin"

	"maagi/cmd/api/bootstrap"
	docServices "maagi/internal/modules/documents/application/services"
	notifInterfaces "maagi/internal/modules/notifications/application/interfaces"
	ownerDomain "maagi/internal/modules/owner/domain"
	realtimeHub "maagi/internal/modules/realtime/hub"
	taxServices "maagi/internal/modules/tax/application/services"
	taxDomain "maagi/internal/modules/tax/domain"
	taxEvents "maagi/internal/modules/tax/infrastructure/events"
	taxJobs "maagi/internal/modules/tax/infrastructure/jobs"
	taxRepositories "maagi/internal/modules/tax/infrastructure/repositories"
	taxIntegration "maagi/internal/modules/tax/integration"
	"maagi/internal/modules/tax/presentation/routes"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/encryption"
	schedInfra "maagi/internal/shared/infrastructure/scheduler"
	sharedRepos "maagi/internal/shared/repositories"
)

// TaxModule handles tax management, assessments, and property manager access
// Following the Hybrid Modular Bootstrapping pattern
//
// Responsibilities:
// - Register HTTP routes for tax management
// - Initialize tax services (handled by route setup)
// - Manage encryption for sensitive tax account numbers
// - Register tax reminder handlers with the Universal Scheduler
// - Provide PDF generation for tax statements (requires Documents module)
type TaxModule struct {
	// Infrastructure Services
	fieldEncryptor *encryption.FieldEncryptor

	// Application Services (exposed for other modules)
	propertyTaxAccountService *taxServices.PropertyTaxAccountService
	consolidatedTaxService    *taxServices.ConsolidatedTaxService

	// Report and Statement Services
	reportsService   *taxServices.TaxReportsService
	statementService *taxServices.TaxStatementService

	// Reminder System (integrated with Universal Scheduler)
	reminderService     *taxServices.TaxReminderService
	notificationHandler *taxEvents.TaxNotificationHandler

	// Renter withholding proofs, credits and official requests (API and daily River check)
	withholdingProofs *taxServices.WithholdingProofService

	// Reference to app for late initialization
	app *bootstrap.Application
}

// NewTaxModule creates a new tax module
func NewTaxModule() *TaxModule {
	return &TaxModule{}
}

// Name returns the module name for logging
func (m *TaxModule) Name() string {
	return "Tax"
}

// Startup initializes the tax module with all dependencies
//
// Initialization flow:
// 1. Initialize encryption infrastructure
// 2. Register HTTP routes (which internally creates services and handlers)
// 3. Store app reference for late document service initialization
func (m *TaxModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Tax module...")

	// Store app reference for InitializeDocumentServices
	m.app = app

	// CFG.2b: make L1 (config.country_profiles) the source of record for country tax config. Load it into
	// the tax domain's map (GetCountryTaxConfig + consumers unchanged); the hardcoded map is the fallback
	// if the read fails/empty (retired in CFG.2c). _needs_review placeholders are skipped by the reader.
	if cfgs, err := taxRepositories.NewCountryTaxConfigL1Reader(app.PilotPgxPool).LoadAll(ctx); err != nil {
		app.Logger.Warn("tax: L1 country tax-config load failed; using built-in fallback",
			sharedDomain.Field{Key: "error", Value: err.Error()})
	} else {
		taxDomain.SetCountryTaxConfigs(cfgs)
		app.Logger.Info("tax: loaded country tax config from L1 (config.country_profiles)",
			sharedDomain.Field{Key: "countries", Value: len(cfgs)})
	}

	// Property tax redesign P0.1: versioned rule sets from the same L1 pack. Loaded regardless of the
	// country's _needs_review flag; each rule set carries its own verification status.
	if sets, skipped, err := taxRepositories.NewCountryTaxConfigL1Reader(app.PilotPgxPool).LoadRuleSets(ctx); err != nil {
		app.Logger.Warn("tax: L1 rule-set load failed; rule-set endpoints will be empty",
			sharedDomain.Field{Key: "error", Value: err.Error()})
	} else {
		taxDomain.SetCountryRuleSets(sets)
		for _, s := range skipped {
			app.Logger.Warn("tax: skipped invalid rule set", sharedDomain.Field{Key: "detail", Value: s})
		}
		app.Logger.Info("tax: loaded rule sets from L1", sharedDomain.Field{Key: "countries", Value: len(sets)})
	}

	// The currency of each country: tax files, notices and imported tax records are in it.
	if curs, err := taxRepositories.NewCountryTaxConfigL1Reader(app.PilotPgxPool).LoadCountryCurrencies(ctx); err != nil {
		app.Logger.Warn("tax: L1 currency load failed; tax files cannot be opened until it loads",
			sharedDomain.Field{Key: "error", Value: err.Error()})
	} else {
		taxDomain.SetCountryCurrencies(curs)
	}

	// The tax authority of each country (name, identifier label, tax centres), from the same pack.
	if auths, skipped, err := taxRepositories.NewCountryTaxConfigL1Reader(app.PilotPgxPool).LoadTaxAuthorities(ctx); err != nil {
		app.Logger.Warn("tax: L1 authority load failed; the authority endpoint will be empty",
			sharedDomain.Field{Key: "error", Value: err.Error()})
	} else {
		taxDomain.SetCountryTaxAuthorities(auths)
		for _, s := range skipped {
			app.Logger.Warn("tax: skipped invalid tax authority", sharedDomain.Field{Key: "detail", Value: s})
		}
		app.Logger.Info("tax: loaded tax authorities from L1", sharedDomain.Field{Key: "countries", Value: len(auths)})
	}

	// The fiscal rules catalog the rule sets were resolved from (read only, platform-managed).
	if catalogs, contexts, skipped, err := taxRepositories.NewCountryTaxConfigL1Reader(app.PilotPgxPool).LoadRulesCatalogs(ctx); err != nil {
		app.Logger.Warn("tax: L1 rules-catalog load failed; the catalog endpoint will be empty",
			sharedDomain.Field{Key: "error", Value: err.Error()})
	} else {
		taxDomain.SetCountryRulesCatalogs(catalogs, contexts)
		for _, s := range skipped {
			app.Logger.Warn("tax: skipped invalid rules catalog", sharedDomain.Field{Key: "detail", Value: s})
		}
		app.Logger.Info("tax: loaded rules catalogs from L1", sharedDomain.Field{Key: "countries", Value: len(catalogs)})
	}

	// === Phase 1: Initialize Encryption Infrastructure ===
	app.Logger.Info("Initializing tax encryption infrastructure...")

	// Encryption is on unless SENSITIVE_DATA_ENCRYPTION_ENABLED=false. Without a
	// key the module refuses to start: carrying on would store sensitive data in clear.
	fieldEncryptor, encErr := encryption.NewSensitiveDataEncryptor()
	if encErr != nil {
		return fmt.Errorf("tax module: %w", encErr)
	}
	if fieldEncryptor != nil {
		m.fieldEncryptor = fieldEncryptor
		app.Logger.Info("Tax field encryptor initialized successfully")
	} else {
		app.Logger.Info("Tax sensitive data encryption disabled by configuration")
	}

	// === Phase 2: Create PropertyTaxAccountService ===
	app.Logger.Info("Creating PropertyTaxAccountService...")

	// Create the service here so we can expose it to other modules (like Import).
	// Property tax accounts are fully migrated to sqlc/pgx: the repository runs on
	// the dedicated RLS-fenced pilot pool and the unit-of-work uses a pgx TxManager,
	// so the application service holds no persistence driver.
	ptaRepo := taxRepositories.NewSqlcPropertyTaxAccountRepository(app.PilotPgxPool, m.fieldEncryptor)
	m.propertyTaxAccountService = taxServices.NewPropertyTaxAccountService(
		ptaRepo,
		database.NewPgxTxManager(app.PilotPgxPool),
		nil, // eventBus - not used currently
		app.OutboxStore,
	)

	// The taxpayer type of a new profile comes from the owner's type.
	m.propertyTaxAccountService.SetOwnerTypeReader(taxRepositories.NewSqlcDeclarationFeeReader(app.PilotPgxPool))
	// An account created without a jurisdiction (forms, imports) is in the agency's country.
	m.propertyTaxAccountService.SetTenantCountry(tenantCountryResolver(app))

	app.Logger.Info("PropertyTaxAccountService created successfully")

	// === Phase 2.5: Create ConsolidatedTaxService ===
	app.Logger.Info("Creating ConsolidatedTaxService...")

	// Create ConsolidatedTaxService for TaxDeclaration, TaxInstallment, TaxPayment management
	// This service is needed by the Import module for creating full tax entities
	taxRepo := taxRepositories.NewConsolidatedTaxRepository(app.PilotPgxPool, m.fieldEncryptor)
	m.consolidatedTaxService = taxServices.NewConsolidatedTaxService(taxRepositories.NewConsolidatedTaxStore(app.PilotPgxPool, taxRepo, app.OutboxStore))

	app.Logger.Info("ConsolidatedTaxService created successfully")

	// === Phase 2.6: Start Phase 6 — installment-due transition (River) ===
	// Daily pending→due installment transition, moved from robfig/cron to a River
	// periodic job (keeps the daily-07:00-UTC cadence via a cron schedule). The
	// cross-tenant read + per-tenant transitions live in the (pgx) service.

	host := riverJobHost(app)
	if cfg, cfgErr := taxJobs.TaxInstallmentJobConfig(host.Workers(), m.consolidatedTaxService, os.Getenv("TAX_INSTALLMENT_DUE_CRON"), 30, riverJobsLogger()); cfgErr != nil {
		app.Logger.Warn("Failed to build tax installment-due job config, Phase 6 scheduler disabled",
			sharedDomain.Field{Key: "error", Value: cfgErr.Error()})
	} else if addErr := host.Add("tax", cfg); addErr != nil {
		return addErr
	} else {
		app.Logger.Info("Tax installment-due job registered (River, daily 07:00 UTC, 30-day window)")
	}

	// Renter withholding: the daily check sends the official request for proof missing after the owner's
	// instalment date (property tax redesign §6.2 part 6).
	m.withholdingProofs = buildWithholdingProofService(app)
	if cfg, cfgErr := taxJobs.WithholdingRequestJobConfig(host.Workers(), m.withholdingProofs, &tasksTenantListerAdapter{pool: app.PilotPgxPool}, os.Getenv("TAX_WITHHOLDING_REQUEST_CRON"), riverJobsLogger()); cfgErr != nil {
		app.Logger.Warn("Failed to build the renter withholding request job, daily check disabled",
			sharedDomain.Field{Key: "error", Value: cfgErr.Error()})
	} else if addErr := host.Add("tax-withholding", cfg); addErr != nil {
		return addErr
	} else {
		app.Logger.Info("Renter withholding request job registered (River, daily 08:00 UTC)")
	}

	// === Phase 3: Create TaxReminderService ===
	app.Logger.Info("Creating TaxReminderService...")

	m.reminderService = taxServices.NewTaxReminderService(
		taxRepositories.NewTaxReminderReader(app.PilotPgxPool),
		app.OutboxStore,
		app.Logger,
	)

	app.Logger.Info("TaxReminderService created successfully")

	// === Phase 3.5: Create TaxReportsService ===
	app.Logger.Info("Creating TaxReportsService...")

	m.reportsService = taxServices.NewTaxReportsService(taxRepositories.NewTaxReportsReader(app.PilotPgxPool))
	m.reportsService.SetTenantCountry(tenantCountryResolver(app))

	app.Logger.Info("TaxReportsService created successfully")

	// === Phase 4: Register HTTP Routes ===
	app.Logger.Info("Registering tax management routes...")

	// The SetupTaxRoutes function handles:
	// - Repository initialization
	// - Handler creation
	// - Route registration
	// Note: TaxStatementService is initialized later via InitializeDocumentServices
	// Auth middleware for the tax:view route gate (financial access matrix).
	// Auth (priority 1) starts before Tax (priority 14), so this is available.
	authModule, ok := app.ModuleRegistry.GetModule("Auth").(*AuthModule)
	if !ok || authModule == nil || authModule.GetAuthMiddleware() == nil {
		return fmt.Errorf("tax module: auth middleware unavailable — Auth must start before Tax")
	}

	routes.SetupTaxRoutesWithServices(
		app.Router,
		app.PilotPgxPool,
		m.fieldEncryptor,
		app.OutboxStore,
		m.propertyTaxAccountService,
		m.reportsService,
		nil, // statementService - initialized later via InitializeDocumentServices
		authModule.GetAuthMiddleware(),
		routes.WithAgencyDeclarationSettings(declarationSettingsAdapter{snap: func() configSnapshotReader { return tenantConfigSnapshots(app) }}),
		routes.WithAgencyFeePolicy(declarationFeePolicyAdapter{snap: func() configSnapshotReader { return tenantConfigSnapshots(app) }}),
		routes.WithOwnerResolver(func(ctx context.Context, tenantID, userID sharedDomain.ID) (sharedDomain.ID, error) {
			// The owner portal "me" lookup, resolved per request: the Owner module registers its repository.
			repo, ok := app.RepositoryRegistry.Get("owner.owner").(ownerDomain.OwnerRepository)
			if !ok || repo == nil {
				return sharedDomain.ID{}, fmt.Errorf("owner repository unavailable")
			}
			owner, err := repo.GetByUserID(ctx, tenantID, userID)
			if err != nil {
				return sharedDomain.ID{}, err
			}
			if owner == nil {
				return sharedDomain.ID{}, fmt.Errorf("no owner profile for this user")
			}
			return owner.ID, nil
		}),
		routes.WithWithholdingProofs(m.withholdingProofsService(app)),
		routes.WithTenantCountry(func(c *gin.Context, tenantID sharedDomain.ID) string {
			// Looked up per request: the tenant repository is registered by the Tenant module.
			repo, ok := app.RepositoryRegistry.Get("tenant.tenant").(tenantDomain.TenantRepository)
			if !ok || repo == nil {
				return ""
			}
			country, _ := repo.GetCountry(c.Request.Context(), tenantID)
			return country
		}),
	)

	app.Logger.Info("Tax routes registered successfully")

	// === Summary ===
	app.Logger.Info("Tax module started successfully")
	app.Logger.Info("  - Property Tax Account Routes: 9 endpoints (create, get, list, update, delete, set-number, suspend, activate, lookup)")
	app.Logger.Info("  - Property Tax Assessments: 3 endpoints (create, get, list by owner)")
	app.Logger.Info("  - Property Manager Dashboard: 2 endpoints (dashboard, owner summary)")
	app.Logger.Info("  - Total HTTP Routes: 15 endpoints (including health endpoint)")
	app.Logger.Info(fmt.Sprintf("  - Tax routes available at /api/v1/tax/*"))
	if m.fieldEncryptor != nil {
		app.Logger.Info("  - Tax account number encryption: ENABLED")
	} else {
		app.Logger.Info("  - Tax account number encryption: DISABLED")
	}

	return nil
}

// GetFieldEncryptor returns the field encryptor for use by other services
func (m *TaxModule) GetFieldEncryptor() *encryption.FieldEncryptor {
	return m.fieldEncryptor
}

// GetPropertyTaxAccountService returns the property tax account service for use by other modules
// This is needed by the Import module to create PropertyTaxAccount records during tax imports
func (m *TaxModule) GetPropertyTaxAccountService() *taxServices.PropertyTaxAccountService {
	return m.propertyTaxAccountService
}

// GetConsolidatedTaxService returns the consolidated tax service for use by other modules
// This is needed by the Import module to create TaxDeclaration, TaxInstallment, and TaxPayment records
func (m *TaxModule) GetConsolidatedTaxService() *taxServices.ConsolidatedTaxService {
	return m.consolidatedTaxService
}

// GetReminderService returns the reminder service for use by other modules
func (m *TaxModule) GetReminderService() *taxServices.TaxReminderService {
	return m.reminderService
}

// GetStatementService returns the statement service for use by other modules
func (m *TaxModule) GetStatementService() *taxServices.TaxStatementService {
	return m.statementService
}

// InitializeDocumentServices creates the TaxStatementService with DocumentGenerationService
// This must be called after the Documents module has started up
// Call this in the cross-module initialization phase
func (m *TaxModule) InitializeDocumentServices(
	documentGenerationService *docServices.DocumentGenerationService,
) error {
	if m.app == nil {
		return fmt.Errorf("TaxModule not started - app reference is nil")
	}

	m.app.Logger.Info("Initializing Tax document services...")

	// Create statement service with document generation capability
	m.statementService = taxServices.NewTaxStatementService(
		taxRepositories.NewTaxStatementReader(m.app.PilotPgxPool),
		documentGenerationService,
		m.app.Logger,
	)
	m.statementService.SetTenantCountry(tenantCountryResolver(m.app))

	// Register statement routes with the now-available statement service
	stmtAuthModule, ok := m.app.ModuleRegistry.GetModule("Auth").(*AuthModule)
	if !ok || stmtAuthModule == nil || stmtAuthModule.GetAuthMiddleware() == nil {
		return fmt.Errorf("tax module: auth middleware unavailable for statement routes")
	}
	routes.SetupTaxStatementRoutes(
		m.app.Router,
		m.reportsService,
		m.statementService,
		stmtAuthModule.GetAuthMiddleware(),
	)

	m.app.Logger.Info("Tax statement service initialized successfully")
	m.app.Logger.Info("  - Statement Routes: 2 endpoints (owner statement, yearly summary)")
	m.app.Logger.Info("  - PDF generation: ENABLED")

	return nil
}

// InitializeCrossModuleServices sets up services that depend on other modules
// This is called after all modules have started up
func (m *TaxModule) InitializeCrossModuleServices(
	app *bootstrap.Application,
	emailService notifInterfaces.EmailService,
	smsService notifInterfaces.SMSService,
	userRepository sharedRepos.UserRepository,
	realtimeHub *realtimeHub.Hub,
	frontendURL string,
	scheduleExecutor *schedInfra.ScheduleExecutorImpl,
) error {
	app.Logger.Info("Initializing Tax module cross-module services...")

	// Create notification handler for tax reminder events
	m.notificationHandler = taxEvents.NewTaxNotificationHandler(
		emailService,
		userRepository,
		realtimeHub,
		app.Logger,
		app.InboxStore,
		frontendURL,
	)

	// Add SMS service if available
	if smsService != nil {
		m.notificationHandler.WithSMSService(smsService)
	}

	app.Logger.Info("Tax notification handler created successfully")

	// Register tax reminder handlers with Universal Scheduler
	// This allows per-agency customization of reminder schedules via TenantSchedule
	if scheduleExecutor != nil {
		// Create the tax schedule action handler
		taxScheduleHandler := taxIntegration.NewTaxScheduleActionHandler(
			m.reminderService,
			app.Logger,
		)

		// Register handler for all tax schedule types
		scheduleExecutor.RegisterActionHandler(
			taxIntegration.ScheduleTypeTaxDueReminder,
			taxScheduleHandler,
		)
		scheduleExecutor.RegisterActionHandler(
			taxIntegration.ScheduleTypeTaxOverdueReminder,
			taxScheduleHandler,
		)
		scheduleExecutor.RegisterActionHandler(
			taxIntegration.ScheduleTypeTaxEscalation,
			taxScheduleHandler,
		)

		app.Logger.Info("Tax reminder handlers registered with Universal Scheduler",
			sharedDomain.Field{Key: "schedule_types", Value: []string{
				taxIntegration.ScheduleTypeTaxDueReminder,
				taxIntegration.ScheduleTypeTaxOverdueReminder,
				taxIntegration.ScheduleTypeTaxEscalation,
			}})
	} else {
		app.Logger.Warn("Schedule executor not provided, tax reminder scheduling disabled")
	}

	app.Logger.Info("Tax module cross-module services initialized successfully")
	return nil
}

// RegisterEventHandlers registers event handlers for tax domain events
func (m *TaxModule) RegisterEventHandlers(app *bootstrap.Application) error {
	if m.notificationHandler == nil {
		app.Logger.Warn("Tax notification handler not initialized, skipping event handler registration")
		return nil
	}

	app.Logger.Info("Registering tax event handlers...")

	// Register handlers for tax reminder events
	eventBus := app.EventSystem.GetEventBus()

	// Subscribe to tax payment reminder events
	if err := eventBus.Subscribe("tax.payment.reminder.*", m.notificationHandler); err != nil {
		return fmt.Errorf("failed to subscribe to tax payment reminder events: %w", err)
	}

	// Subscribe to tax payment escalation events
	if err := eventBus.Subscribe("tax.payment.escalation.*", m.notificationHandler); err != nil {
		return fmt.Errorf("failed to subscribe to tax payment escalation events: %w", err)
	}

	// Register engagement closed handler (handles engagement.closed → close tax accounts + handover report)
	engagementClosedHandler := taxEvents.NewTaxEngagementClosedHandler(
		m.propertyTaxAccountService,
		m.statementService,
		app.Logger,
		app.InboxStore,
	)
	if err := eventBus.Subscribe(engagementClosedHandler.GetEventType(), engagementClosedHandler); err != nil {
		return fmt.Errorf("failed to register tax engagement closed handler: %w", err)
	}
	app.Logger.Info("Tax engagement closed handler registered",
		sharedDomain.Field{Key: "event_type", Value: engagementClosedHandler.GetEventType()},
	)

	// Phase 6 — Expense paid → mark tax installment paid (reverse link §6.3).
	// When an expense with source_type=tax is marked paid, the corresponding
	// tax installment is updated to reflect the payment.
	if m.consolidatedTaxService != nil {
		if err := taxEvents.RegisterExpensePaidTaxHandler(
			eventBus,
			m.consolidatedTaxService,
			app.Logger,
		); err != nil {
			return fmt.Errorf("failed to register expense_paid tax handler: %w", err)
		}
		app.Logger.Info("ExpensePaidTaxHandler registered for reverse tax link (Phase 6)")
	}

	app.Logger.Info("Tax event handlers registered successfully")
	return nil
}

// Shutdown gracefully shuts down the tax module.
// Tax reminder scheduling is managed by the Universal Scheduler; the installment-due job runs on the
// shared River client, which the application stops.
func (m *TaxModule) Shutdown(ctx context.Context) error {
	return nil
}

// tenantConfigSnapshots returns the tenant repository as the reader of an agency's settings (nil when the
// Tenant module has not registered it).
func tenantConfigSnapshots(app *bootstrap.Application) configSnapshotReader {
	if r, ok := app.RepositoryRegistry.Get("tenant.tenant").(configSnapshotReader); ok {
		return r
	}
	return nil
}

// tenantCountryResolver looks the tenant's ISO country up per call: the tenant repository is registered by
// the Tenant module, which may start after this one.
func tenantCountryResolver(app *bootstrap.Application) taxServices.TenantCountryResolver {
	return func(ctx context.Context, tenantID sharedDomain.ID) string {
		repo, ok := app.RepositoryRegistry.Get("tenant.tenant").(tenantDomain.TenantRepository)
		if !ok || repo == nil {
			return ""
		}
		country, _ := repo.GetCountry(ctx, tenantID)
		return country
	}
}

// withholdingProofsService returns the module's renter withholding proof service, building it when Startup
// has not (tests, partial bootstraps).
func (m *TaxModule) withholdingProofsService(app *bootstrap.Application) *taxServices.WithholdingProofService {
	if m.withholdingProofs == nil {
		m.withholdingProofs = buildWithholdingProofService(app)
	}
	return m.withholdingProofs
}
