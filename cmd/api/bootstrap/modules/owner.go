package modules

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/cmd/api/bootstrap"
	auditservice "maagi/internal/modules/audit/application/services"
	authServices "maagi/internal/modules/auth/application/services"
	engagementRepos "maagi/internal/modules/engagement/infrastructure/repositories"
	fileServices "maagi/internal/modules/files/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	ownerInterfaces "maagi/internal/modules/owner/application/interfaces"
	ownerServices "maagi/internal/modules/owner/application/services"
	ownerAggregator "maagi/internal/modules/owner/application/services/aggregator"
	ownerDomain "maagi/internal/modules/owner/domain"
	ownerAudit "maagi/internal/modules/owner/infrastructure/audit"
	ownerEncryption "maagi/internal/modules/owner/infrastructure/encryption"
	ownerEvents "maagi/internal/modules/owner/infrastructure/events"
	ownerRepos "maagi/internal/modules/owner/infrastructure/repositories"
	ownerHttpHandlers "maagi/internal/modules/owner/interfaces/http/handlers"
	ownerHandlers "maagi/internal/modules/owner/presentation/handlers"
	ownerRoutes "maagi/internal/modules/owner/presentation/routes"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	rentalAdapters "maagi/internal/modules/rental/infrastructure/adapters"
	reportingServices "maagi/internal/modules/reporting/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
	userServices "maagi/internal/modules/user/application/services"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/encryption"
	"maagi/internal/shared/infrastructure/logger"
)

// OwnerModule handles property owner management initialization
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Initialize owner repositories (owner, property owner, bank account, financial, portal)
// - Create owner services (owner, bank account, financial, portal)
// - Register HTTP routes for owner endpoints and owner portal
// - Manage owner-related event handlers
type OwnerModule struct {
	// pilotPool and ownerRepresentatives back the owner representatives (built on first use).
	pilotPool            *pgxpool.Pool
	ownerRepresentatives *ownerServices.OwnerRepresentativesService
	// ownerSuccessions: succession cases and the payout hold of succession owners (built on first use).
	ownerSuccessions *ownerServices.OwnerSuccessionService

	// Repositories
	ownerRepo         ownerDomain.OwnerRepository
	propertyOwnerRepo ownerInterfaces.PropertyOwnerRepository
	bankAccountRepo   ownerInterfaces.BankAccountRepository
	financialRepo     ownerDomain.FinancialRepository
	portalRepo        ownerDomain.OwnerPortalRepository
	// Owner bank accounts, stored in the financial module's party accounts.
	ownerPartyAccounts *OwnerPartyAccounts
	ownerGroupRepo     *ownerRepos.OwnerGroupRepository

	// Application Services
	ownerService         *ownerServices.OwnerService
	ownerServiceFacade   *ownerServices.OwnerServiceFacade
	bankAccountService   *ownerServices.BankAccountService
	statementService     *ownerServices.OwnerStatementService
	payoutService        *ownerServices.OwnerPayoutService
	integrationService   *ownerServices.FinancialIntegrationService
	portalService        *ownerServices.OwnerPortalService
	sensitiveDataService *ownerServices.SensitiveDataService
	ownerGroupService    *ownerServices.OwnerGroupService

	// Infrastructure Services
	fieldEncryptor    *encryption.FieldEncryptor
	encryptionService *ownerEncryption.OwnerEncryptionService
	sensitiveAuditor  *ownerAudit.SensitiveDataAuditor

	// Handlers (created during RegisterRoutes)
	ownerHandler          interface{}
	ownerFinancialHandler interface{}
	ownerPortalHandler    interface{}

	// Event Subscribers
	eventSubscriberRegistry *ownerEvents.EventSubscriberRegistry

	// Logger for cross-module initialization
	domainLogger sharedDomain.Logger
}

// NewOwnerModule creates a new owner module
func NewOwnerModule() *OwnerModule {
	return &OwnerModule{}
}

// Name returns the module name for logging
func (m *OwnerModule) Name() string {
	return "Owner"
}

// Startup initializes the owner module with all dependencies
//
// Initialization flow:
// 1. Create repositories (owner, property owner, bank account)
// 2. Register repositories in RepositoryRegistry
// 3. Register HTTP routes (placeholder - needs UserActivityService from User module)
//
// NOTE: This is a phased implementation. Full route registration deferred until
// User module is migrated (needed for UserActivityService dependency).
func (m *OwnerModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Owner module...")

	// === Phase 1: Initialize Repositories ===
	app.Logger.Info("Initializing owner repositories...")

	m.pilotPool = app.PilotPgxPool
	m.ownerRepo = ownerRepos.NewOwnerRepository(app.PilotPgxPool)
	m.propertyOwnerRepo = ownerRepos.NewPropertyOwnerRepository(app.PilotPgxPool)
	m.ownerPartyAccounts = NewOwnerPartyAccounts()
	m.bankAccountRepo = m.ownerPartyAccounts
	financialRepoConcrete := ownerRepos.NewOwnerFinancialRepository(app.PilotPgxPool)
	m.financialRepo = financialRepoConcrete
	m.portalRepo = ownerRepos.NewOwnerPortalRepository(app.PilotPgxPool)
	m.ownerGroupRepo = ownerRepos.NewOwnerGroupRepository(app.PilotPgxPool)

	// Register repositories in registry for cross-module access
	// (e.g., bulk import, financial module, property module)
	app.RepositoryRegistry.MustRegister("owner.owner", m.ownerRepo)
	app.RepositoryRegistry.MustRegister("owner.propertyOwner", m.propertyOwnerRepo)
	app.RepositoryRegistry.MustRegister("owner.bankAccount", m.bankAccountRepo)
	app.RepositoryRegistry.MustRegister("owner.financial", m.financialRepo)
	app.RepositoryRegistry.MustRegister("owner.portal", m.portalRepo)

	app.Logger.Info("Owner repositories registered successfully (5 repositories)")

	// === Phase 1b: Initialize Encryption Infrastructure ===
	app.Logger.Info("Initializing encryption infrastructure...")

	// Encryption is on unless SENSITIVE_DATA_ENCRYPTION_ENABLED=false. Without a
	// key the module refuses to start: carrying on would store sensitive data in clear.
	fieldEncryptor, encErr := encryption.NewSensitiveDataEncryptor()
	if encErr != nil {
		return fmt.Errorf("owner module: %w", encErr)
	}
	if fieldEncryptor != nil {
		m.fieldEncryptor = fieldEncryptor
		app.Logger.Info("Field encryptor initialized successfully")
	} else {
		app.Logger.Info("Sensitive data encryption disabled by configuration")
	}

	// === Phase 2: Initialize Services ===
	app.Logger.Info("Initializing owner services...")

	// Get event bus and logger from infrastructure
	domainLogger, err := logger.NewDomainLogger("info", "development")
	if err != nil {
		return fmt.Errorf("failed to create domain logger: %w", err)
	}
	eventBus := app.GetEventBus() // Use application's event bus

	// Get KPI tracker service from reporting module
	reportingModule := app.ModuleRegistry.GetModule("Reporting").(*ReportingModule)
	kpiTracker := reportingModule.GetKPITrackerService()

	// Get Documents Module service for PDF generation
	documentsModule := app.ModuleRegistry.GetModule("Documents").(*DocumentsModule)
	documentGenerationService := documentsModule.GetDocumentGenerationService()

	// Create owner CRUD services with KPI tracking
	m.ownerService = ownerServices.NewOwnerService(m.ownerRepo, kpiTracker.(*reportingServices.KPITrackerService))
	// DeleteOwner must not count soft-deleted properties — the owner-local
	// ownership flag is not cleared on property deletion. Wire a lazy
	// property-module-backed reader that counts only still-active properties.
	m.ownerService.SetPropertyActivityReader(newOwnerPropertyActivityAdapter(app.RepositoryRegistry))

	// Subscription-plan owner quota (S3b.3). EntitlementModule (Priority 1) is up
	// before this module, so the service resolves here. Nil-safe if unavailable.
	if entMod, ok := app.ModuleRegistry.GetModule("Entitlement").(*EntitlementModule); ok && entMod.GetEntitlementService() != nil {
		m.ownerService.SetQuotaChecker(NewEntitlementQuotaAdapter(entMod.GetEntitlementService()))
		app.Logger.Info("Owner quota enforcement wired to EntitlementService")
	}

	m.bankAccountService = ownerServices.NewBankAccountService(m.bankAccountRepo, m.ownerService)

	// Store logger for use in InitializeCrossModuleServices
	m.domainLogger = domainLogger

	// Create owner service facade without invitation support initially
	// Invitation support will be added in InitializeCrossModuleServices after User module's
	// TeamInvitationService is created
	m.ownerServiceFacade = ownerServices.NewOwnerServiceFacade(m.ownerService).WithPartyVocabulary(mustPartyVocabularyResolver(app)).WithTaxIdentity(ownerTaxIdentityAdapter{app: app}).WithRepresentatives(m.representativesService(app)).WithSuccessions(m.successionService(app)).WithDirectoryLookups(newOwnerDirectoryLookups(app.PilotPgxPool))
	app.Logger.Info("Owner service facade created (invitation support will be added in cross-module init)")

	// Create financial services (with outbox support and Documents Module integration)
	m.statementService = ownerServices.NewOwnerStatementService(
		m.financialRepo,
		m.ownerRepo,
		eventBus,
		domainLogger,
		ownerRepos.NewOwnerStatementTxWriter(app.PilotPgxPool, financialRepoConcrete, app.OutboxStore),
		ownerRepos.NewOwnerStatementReader(app.PilotPgxPool),
		app.OutboxStore,
		documentGenerationService, // NEW: Documents Module integration
	)
	// Statement PDFs render in background render jobs (bounded concurrency).
	m.statementService.SetRenderQueue(documentRenderQueue(app))
	documentRenderTasks(app).Register(documentrender.KindOwnerStatement, m.statementService.RenderStatementPDF)

	m.payoutService = ownerServices.NewOwnerPayoutService(
		m.financialRepo,
		m.ownerRepo,
		eventBus,
		domainLogger,
	)

	m.integrationService = ownerServices.NewFinancialIntegrationService(
		m.financialRepo,
		m.ownerRepo,
		eventBus,
		domainLogger,
		database.NewPgxTxManager(app.PilotPgxPool),
		app.OutboxStore,
	)

	// GAP A: gap-free, tenant-configurable owner-statement numbering
	// (numbering.DocumentTypeOwnerStatement), replacing the module-local
	// timestamp+random generator (ownerDomain.FallbackStatementNumber). One
	// numberer instance, shared by both statement-creation call sites:
	// OwnerStatementService (GenerateStatement/Supersede) and
	// FinancialIntegrationService's auto-generation path.
	ownerStatementNumberer := ownerServices.NewOwnerStatementNumberer().
		WithOwnerCodeResolver(ownerServices.NewOwnerRepoCodeResolver(m.ownerRepo))
	m.statementService.SetNumberer(ownerStatementNumberer, database.NewPgxTxManager(app.PilotPgxPool))
	// Sending a statement emails its PDF to the owner.
	m.statementService.SetStatementMailer(ownerStatementMailer{app: app, tenants: m.buildTenantLanguageLookup(app)})
	// Review by exception: generated statements are finalized unless a rule trips.
	m.statementService.SetReviewRules(reviewRulesAdapter{app: app}, ownerRepos.NewStatementAttentionReader(app.PilotPgxPool))
	m.integrationService.SetNumberer(ownerStatementNumberer)

	// Create portal service (with outbox support)
	m.portalService = ownerServices.NewOwnerPortalService(
		m.portalRepo,
		eventBus,
		domainLogger,
		database.NewPgxTxManager(app.PilotPgxPool),
		ownerRepos.NewOwnerPortalReader(app.PilotPgxPool),
		app.OutboxStore,
	)

	// Create owner group service
	m.ownerGroupService = ownerServices.NewOwnerGroupService(m.ownerGroupRepo, domainLogger)

	// Create sensitive data services if encryption infrastructure is available
	if m.fieldEncryptor != nil {
		// Create encryption service for financial accounts (auditor will be nil initially, can be set later)
		m.encryptionService = ownerEncryption.NewOwnerEncryptionService(m.fieldEncryptor, nil, domainLogger)

		// Note: SensitiveDataAuditor requires AuditService which is created later
		// The sensitive data service will be created in InitializeSensitiveDataServices
		app.Logger.Info("Owner encryption service initialized")
	}

	app.Logger.Info("Owner services created successfully (7+ services)")

	// === Phase 3: Event Handlers ===
	app.Logger.Info("Registering owner event subscribers...")

	// Get Realtime module for hub (if available)
	var realtimeHubInstance interface{}
	if realtimeModule := app.ModuleRegistry.GetModule("Realtime"); realtimeModule != nil {
		// Type assertion would happen here if we had the realtime hub getter
		realtimeHubInstance = nil // Placeholder - realtime module integration optional
	}
	_ = realtimeHubInstance // Silence unused variable warning

	// Event subscriber registry is created in InitializeCrossModuleServices
	// after the rental query adapter is available, to avoid registering
	// handlers with nil dependencies.
	app.Logger.Info("Owner module initialized — event subscribers deferred to cross-module init")

	app.Logger.Info("Owner module started successfully")
	app.Logger.Info(fmt.Sprintf("  - Repositories: 5 (owner, propertyOwner, bankAccount, financial, portal)"))

	return nil
}

// RegisterRoutes sets up owner routes following Pattern B
// Creates handlers from module's services and passes them to route setup functions
func (m *OwnerModule) RegisterRoutes(app *bootstrap.Application, propertyHandler ownerRoutes.PropertyHandler, userActivityService *userServices.UserActivityService, authService *authServices.AuthService, authzService *authServices.AuthorizationService) error {
	app.Logger.Info("Registering owner HTTP routes...")

	// Settle statements left in the legacy status 'issued' (one-time,
	// background, no-op once none is left). See owner_statements_legacy_issued.go.
	go settleLegacyIssuedStatements(context.Background(), app.SuperPgxPool, m.statementService, app.Logger)

	// Create handlers from module's services (Pattern B: handlers created by module)

	// Owner CRUD handler - use sensitive data service if available for masked responses
	if m.sensitiveDataService != nil {
		m.ownerHandler = ownerHandlers.NewOwnerHandlerWithSensitiveData(
			m.ownerServiceFacade,
			m.bankAccountService,
			m.sensitiveDataService,
		)
		app.Logger.Info("Owner handler created with sensitive data protection")
	} else {
		m.ownerHandler = ownerHandlers.NewOwnerHandlerWithBankAccount(
			m.ownerServiceFacade,
			m.bankAccountService,
		)
		app.Logger.Info("Owner handler created without sensitive data protection")
	}

	// Owner financial handler
	m.ownerFinancialHandler = ownerHttpHandlers.NewOwnerFinancialHandler(
		m.statementService,
		m.payoutService,
		m.integrationService,
	)

	// Owner portal handler with repository for proper user_id to owner_id lookup
	m.ownerPortalHandler = ownerHttpHandlers.NewOwnerPortalHandlerWithRepo(m.portalService, m.ownerRepo)
	if ph, ok := m.ownerPortalHandler.(*ownerHttpHandlers.OwnerPortalHandler); ok {
		ph.SetStatementService(m.statementService)
	}

	// Wire analytics provider and file service to owner handler
	if oh, ok := m.ownerHandler.(*ownerHandlers.OwnerHandler); ok {
		oh.SetAnalyticsProvider(m.portalService)
		oh.SetStatsProvider(m.ownerService)
		oh.SetDocumentService(m.ownerService)
		oh.SetPilotPool(app.PilotPgxPool)
		// Wire file service for document uploads (non-fatal if not available)
		if fileSvc := app.ServiceRegistry.Get("files.fileService"); fileSvc != nil {
			if fs, ok := fileSvc.(*fileServices.FileService); ok {
				oh.SetFileService(fs)
			}
		}
	}

	// Owner group handler
	ownerGroupHandler := ownerHttpHandlers.NewOwnerGroupHandler(m.ownerGroupService)

	// Phase 9: statement review/finalize lifecycle handler
	statementReviewHandler := ownerHttpHandlers.NewOwnerStatementReviewHandler(m.statementService)

	// Setup owner routes with handlers (eliminates service duplication)
	// Pass property handler for RESTful property routes under /owners/:id/properties
	ownerRoutes.SetupOwnerRoutes(
		app.Router,
		m.ownerHandler.(*ownerHandlers.OwnerHandler),
		m.ownerFinancialHandler.(*ownerHttpHandlers.OwnerFinancialHandler),
		ownerGroupHandler,
		propertyHandler,
		userActivityService,
		authService,
		authzService,
		statementReviewHandler,
	)

	// Setup management-agreement routes. Previously defined but never wired — the
	// /agreements API (Create/Get/List/Update/Delete + lifecycle) was dead and the
	// frontend agreement store 404'd. SetupAgreementRoutes is self-contained
	// (builds its own repo/service/handler from the DB and applies auth +
	// tenant-context middleware).
	ownerRoutes.SetupAgreementRoutes(app.Router, app.PilotPgxPool)

	// Owner representatives (legal representative, authorized signatory, contact, payee).
	ownerRoutes.SetupOwnerRepresentativeRoutes(app.Router, ownerHandlers.NewOwnerRepresentativesHandler(m.representativesService(app)))
	ownerRoutes.SetupOwnerSuccessionRoutes(app.Router, ownerHandlers.NewOwnerSuccessionHandler(m.successionService(app)))

	// Setup owner portal routes with handler
	ownerRoutes.SetupOwnerPortalRoutes(
		app.Router,
		m.ownerPortalHandler.(*ownerHttpHandlers.OwnerPortalHandler),
	)

	app.Logger.Info("Owner routes (standard + portal) registered successfully")
	return nil
}

// GetOwnerService returns the owner service for use by other modules (e.g., import)
func (m *OwnerModule) GetOwnerService() *ownerServices.OwnerService {
	return m.ownerService
}

// GetOwnerServiceFacade returns the owner service facade for use by other modules (e.g., import)
func (m *OwnerModule) GetOwnerServiceFacade() *ownerServices.OwnerServiceFacade {
	return m.ownerServiceFacade
}

// GetOwnerRepository returns the owner repository for use by other modules
func (m *OwnerModule) GetOwnerRepository() ownerDomain.OwnerRepository {
	return m.ownerRepo
}

// GetStatementService returns the owner-statement service for use by other
// modules (e.g. the scheduling module's monthly_owner_statements action handler).
func (m *OwnerModule) GetStatementService() *ownerServices.OwnerStatementService {
	return m.statementService
}

// GetFinancialRepository returns the owner financial repository for use by
// other modules — e.g. the shared statements read seam
// (internal/shared/statements), which wraps it in an owner Source adapter.
func (m *OwnerModule) GetFinancialRepository() ownerDomain.FinancialRepository {
	return m.financialRepo
}

// GetPropertyOwnerRepository returns the property owner repository
func (m *OwnerModule) GetPropertyOwnerRepository() ownerInterfaces.PropertyOwnerRepository {
	return m.propertyOwnerRepo
}

// GetBankAccountRepository returns the bank account repository
func (m *OwnerModule) GetBankAccountRepository() ownerInterfaces.BankAccountRepository {
	return m.bankAccountRepo
}

// GetBankAccountService returns the owner bank account service.
func (m *OwnerModule) GetBankAccountService() *ownerServices.BankAccountService {
	return m.bankAccountService
}

// GetOwnerPartyAccounts returns the adapter that stores owner bank accounts in
// party accounts; init_modules.go wires the financial service into it.
func (m *OwnerModule) GetOwnerPartyAccounts() *OwnerPartyAccounts {
	return m.ownerPartyAccounts
}

// InitializeCrossModuleServices creates services that depend on other modules
// This is called from main.go after User module's TeamInvitationService is created
func (m *OwnerModule) InitializeCrossModuleServices(
	app *bootstrap.Application,
	teamInvitationService *userServices.TeamInvitationService,
	rentalQuery ownerInterfaces.RentalQueryServiceInterface,
) error {
	app.Logger.Info("Initializing owner cross-module services...")

	if teamInvitationService != nil && m.domainLogger != nil {
		// Create invitation adapter that wraps TeamInvitationService
		invitationAdapter := NewOwnerInvitationAdapter(teamInvitationService, m.domainLogger)

		// Wire tenant language lookup so owner invitations use the tenant's locale
		if tenantLangAdapter := m.buildTenantLanguageLookup(app); tenantLangAdapter != nil {
			invitationAdapter.SetTenantLookup(tenantLangAdapter)
			app.Logger.Info("Owner invitation adapter wired with tenant language lookup")
		}

		// Create owner lookup adapter for pre-populating invitation forms
		ownerLookupAdapter := ownerServices.NewOwnerLookupAdapter(m.ownerRepo)
		teamInvitationService.SetOwnerLookupService(ownerLookupAdapter)
		app.Logger.Info("Owner lookup service set on TeamInvitationService for invitation pre-population")

		// Replace the facade with one that has encryption and invitation support
		if m.encryptionService != nil {
			m.ownerServiceFacade = ownerServices.NewOwnerServiceFacadeWithEncryption(
				m.ownerService,
				invitationAdapter,
				m.encryptionService,
				m.domainLogger,
			)
			app.Logger.Info("Owner service facade upgraded with invitation and encryption support")
		} else {
			m.ownerServiceFacade = ownerServices.NewOwnerServiceFacadeWithInvitations(
				m.ownerService,
				invitationAdapter,
				m.domainLogger,
			)
			app.Logger.Info("Owner service facade upgraded with invitation support (no encryption)")
		}
		m.ownerServiceFacade.WithPartyVocabulary(mustPartyVocabularyResolver(app)).WithTaxIdentity(ownerTaxIdentityAdapter{app: app}).WithRepresentatives(m.representativesService(app)).WithSuccessions(m.successionService(app)).WithDirectoryLookups(newOwnerDirectoryLookups(app.PilotPgxPool))
	} else {
		app.Logger.Warn("Owner service facade remains without invitation support",
			sharedDomain.Field{Key: "has_team_invitation_service", Value: teamInvitationService != nil},
			sharedDomain.Field{Key: "has_domain_logger", Value: m.domainLogger != nil},
		)
	}

	// Phase 2: wire ledger integration into statement service so expense totals
	// are sourced from financial.ledger_entries rather than owner.owner_expenses.
	// The financial module must already be started (it is — financial starts before owner).
	if financialModule, ok := app.ModuleRegistry.GetModule("Financial").(*FinancialModule); ok {
		m.statementService.SetLedgerIntegration(
			financialModule.GetLedgerRepo(),
			financialModule.GetOwnerAccountRepo(),
		)
		app.Logger.Info("OwnerStatementService wired with ledger integration for Phase 2 expense totals")

		// W4-3 / P9: wire ownerRepo into OwnerAccountService so HasNoManagedProperties
		// can count property ownerships without falling back to the conservative default.
		ownerAccountSvc := financialModule.GetOwnerAccountService()
		ownerAccountSvc.SetOwnerRepo(m.ownerRepo)
		app.Logger.Info("OwnerAccountService.ownerRepo wired (W4-3: HasNoManagedProperties now functional)")

		// P7: wire OwnerStatementService into the *financial* PaymentBatchService so
		// the post-completion hook can fan out to auto-generate owner statements.
		financialPaymentBatchSvc := financialModule.GetPaymentBatchService()
		if financialPaymentBatchSvc != nil && m.statementService != nil {
			financialPaymentBatchSvc.SetOwnerStatementService(m.statementService)
			app.Logger.Info("financial.PaymentBatchService wired with OwnerStatementService (P7 auto-statement hook)")
		}
	} else {
		app.Logger.Warn("Financial module not found; OwnerStatementService will use legacy expense query path")
	}

	// Phase B + C (owner-statements-unification): wire the canonical aggregator
	// into BOTH OwnerStatementService and OwnerPortalService.
	//   - Phase B (statement service): populateStatementData reads from
	//     rental.rent_payments directly instead of querying stale
	//     owner_rental_incomes rows. Fixes GrossRentalIncome == 0 for
	//     freshly-generated statements.
	//   - Phase C (portal service): GetAnnualStatement loops the aggregator 12x
	//     for the recovery side (Properties/Collections/BalanceToRemit) while
	//     keeping CumulativeRemitted / OutstandingBalance on the legacy
	//     disbursement query path (decisions.md Q4).
	//
	// AttributionMode is left at its zero value (clearance) — Phase A.5 will add
	// the tenant-settings lookup that makes this per-tenant configurable.
	propertyRepo, propertyOK := bootstrap.GetTypedRepo[propertyDomain.PropertyRepository](app.RepositoryRegistry, "property.property")
	rentalRepoIface, rentalOK := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](app.RepositoryRegistry, "rental.rental")
	if propertyOK && rentalOK {
		// F3: build the expense reader that points the aggregator at financial.expenses
		// directly, replacing the dead OnExpenseApproved event bridge.
		expenseReader := financialRepos.NewOwnerExpenseReader(app.PilotPgxPool)
		app.Logger.Info("F3: OwnerExpenseReader wired (aggregator reads financial.expenses directly)")

		stmtAgg := ownerAggregator.NewOwnerStatementAggregator(
			m.ownerRepo,
			propertyRepo,
			rentalRepoIface.Leases(),
			rentalRepoIface.RenterProfiles(),
			expenseReader,
			m.domainLogger,
		)
		m.statementService.SetAggregator(stmtAgg)
		app.Logger.Info("OwnerStatementService wired with canonical aggregator (Phase B: aggregator-driven rental income)")

		// Property tax section of the statement preview (the tax reserve and the tax payments of the period).
		wirePropertyTaxSection(app, stmtAgg)

		// IF-7 — wire the invoice-ledger figures reader so an invoice-mode
		// lease's owner-statement figures come from invoices (schedule-mode keeps
		// rent_payments; billing_mode is the gate → no-op while the flag is OFF).
		if rawInv := app.RepositoryRegistry.Get("financial.invoice"); rawInv != nil {
			if concreteInv, ok := rawInv.(*financialRepos.InvoiceRepository); ok {
				if setter, ok := stmtAgg.(ownerAggregator.OwnerStatementInvoiceReaderSetter); ok {
					setter.WithInvoiceReader(ownerStatementInvoiceReaderAdapter{repo: concreteInv})
					app.Logger.Info("OwnerStatementService aggregator wired with invoice-ledger reader (IF-7)")
				}
			}
		}

		// Per-engagement commission: the payout applies the approved engagement
		// commission (type + value), falling back to the owner default (where a
		// legacy import records it).
		if setter, ok := stmtAgg.(ownerAggregator.LeaseCommissionResolverSetter); ok {
			if r := newLeaseCommissionResolverAdapter(app.PilotPgxPool); r != nil {
				setter.WithLeaseCommissionResolver(r)
			}
		}
		if setter, ok := stmtAgg.(ownerAggregator.EngagementCommissionReaderSetter); ok {
			setter.WithEngagementCommissionReader(engagementCommissionReaderAdapter{repo: engagementRepos.NewEngagementRepository(app.PilotPgxPool)})
			app.Logger.Info("OwnerStatementService aggregator wired with per-engagement commission reader")
		}

		// Wave 1E.1.10.3 (Design A) — wire the lease schedule-attributes
		// provider so the aggregator emits synthetic recovered-rent rows for
		// prepaid months. Under Design A, prepaid months are counted from
		// the first-payment rent_payments row's line_items (Kind="prepaid_rent")
		// instead of from the deleted lease_first_payments table.
		scheduleAttrAdapter := rentalAdapters.NewLeaseScheduleAttributesAdapter(
			rentalRepoIface.Leases(),
		)
		// C3.5-safe cadence: resolve Basis/Frequency through the full L0→L1→L2→L3 ladder (registered by
		// Rental) rather than reading lease.Settings raw — so a default-matching lease still resolves its
		// tenant's default once leases.settings is dropped. Nil-safe (falls back to the raw read).
		if eff, ok := bootstrap.GetTyped[*rentalServices.LeaseEffectiveProfileResolver](app.ServiceRegistry, LeaseEffectiveProfileResolverName); ok && eff != nil {
			scheduleAttrAdapter = scheduleAttrAdapter.WithProfileResolver(eff)
		}
		if setter, ok := stmtAgg.(ownerAggregator.LeaseScheduleAttributesProviderSetter); ok {
			setter.WithLeaseScheduleAttributesProvider(scheduleAttrAdapter)
			app.Logger.Info("OwnerStatementService aggregator wired with LeaseScheduleAttributesProvider (Design A)")
		} else {
			app.Logger.Warn("Design A: aggregator impl does not implement setter; synthetic prepaid rows disabled")
		}

		if m.portalService != nil {
			m.portalService.SetAggregator(stmtAgg)
			app.Logger.Info("OwnerPortalService wired with canonical aggregator (Phase C: aggregator-driven annual statement recovery side)")
		}

		// F2: wire per-tenant attribution-mode provider into both services.
		// The tenant repo is already registered in the repo registry by TenantModule.Startup.
		if tenantRepoIface := app.RepositoryRegistry.Get("tenant.tenant"); tenantRepoIface != nil {
			if attrProvider, ok := tenantRepoIface.(ownerServices.AttributionModeProvider); ok {
				m.statementService.SetAttributionModeProvider(attrProvider)
				if tenantRepo, ok := tenantRepoIface.(tenantDomain.TenantRepository); ok {
					// Finalized statements render in the agency's document language.
					m.statementService.SetTenantLanguageResolver(newTenantLangResolverAdapter(tenantRepo))
				}
				app.Logger.Info("OwnerStatementService wired with attribution mode provider (F2)")
				if m.portalService != nil {
					m.portalService.SetAttributionModeProvider(attrProvider)
					app.Logger.Info("OwnerPortalService wired with attribution mode provider (F2)")
				}
			}
		} else {
			app.Logger.Warn("F2: attribution mode provider NOT wired: tenant repo missing from registry; falling back to clearance")
		}
	} else {
		app.Logger.Warn("Phase B/C aggregator NOT wired: property or rental repos missing from registry",
			sharedDomain.Field{Key: "property_ok", Value: propertyOK},
			sharedDomain.Field{Key: "rental_ok", Value: rentalOK},
		)
	}

	// Wire rental query adapter into integration service and event subscriber registry
	if rentalQuery != nil {
		m.integrationService.SetRentalQueryServiceInterface(rentalQuery)
		m.eventSubscriberRegistry = ownerEvents.NewEventSubscriberRegistry(
			app.GetEventBus(),
			m.ownerService,
			m.ownerRepo,
			m.statementService,
			m.payoutService,
			m.integrationService,
			rentalQuery,
			nil, // realtimeHub - optional
			m.domainLogger,
			app.PilotPgxPool,
			app.OutboxStore,
			app.InboxStore,
		)
		if err := m.eventSubscriberRegistry.RegisterAllSubscribers(); err != nil {
			app.Logger.Warn("Failed to re-register owner event subscribers with rental query",
				sharedDomain.Field{Key: "error", Value: err.Error()})
		} else {
			app.Logger.Info("Owner event subscribers re-registered with rental query adapter")
		}
	}

	app.Logger.Info("Owner cross-module services initialized successfully")
	return nil
}

// InitializeSensitiveDataServices creates the sensitive data service with audit integration
// This must be called after AuditService is created in main.go
func (m *OwnerModule) InitializeSensitiveDataServices(
	app *bootstrap.Application,
	auditService *auditservice.AuditService,
) error {
	app.Logger.Info("Initializing sensitive data services...")

	// Create sensitive data auditor if audit service is available
	if auditService != nil && m.domainLogger != nil {
		m.sensitiveAuditor = ownerAudit.NewSensitiveDataAuditor(auditService, m.domainLogger)
		app.Logger.Info("Sensitive data auditor initialized")
	}

	// Create sensitive data service if we have the encryption infrastructure
	if m.encryptionService != nil {
		m.sensitiveDataService = ownerServices.NewSensitiveDataService(
			m.bankAccountRepo,
			m.encryptionService,
			m.sensitiveAuditor, // Can be nil if audit service not available
			m.domainLogger,
		)
		app.Logger.Info("Sensitive data service initialized")
	} else {
		app.Logger.Info("Sensitive data service not initialized (encryption infrastructure not available)")
	}

	return nil
}

// GetSensitiveDataService returns the sensitive data service for use by handlers
func (m *OwnerModule) GetSensitiveDataService() *ownerServices.SensitiveDataService {
	return m.sensitiveDataService
}

// GetOwnerStatementService returns the owner statement service for cross-module wiring.
// Used by the bootstrap coordinator to wire PaymentService.SetOwnerStatementSuperseder.
func (m *OwnerModule) GetOwnerStatementService() *ownerServices.OwnerStatementService {
	return m.statementService
}

// buildTenantLanguageLookup creates a TenantLanguageAdapter from the app registry.
func (m *OwnerModule) buildTenantLanguageLookup(app *bootstrap.Application) *TenantLanguageAdapter {
	repo := app.RepositoryRegistry.Get("tenant.tenant")
	if repo == nil {
		return nil
	}
	tenantRepo, ok := repo.(tenantDomain.TenantRepository)
	if !ok {
		return nil
	}
	return NewTenantLanguageAdapter(tenantRepo)
}

// successionService returns the owner succession service, built once over the pilot pool and the outbox.
func (m *OwnerModule) successionService(app *bootstrap.Application) *ownerServices.OwnerSuccessionService {
	if m.ownerSuccessions == nil {
		m.ownerSuccessions = ownerServices.NewOwnerSuccessionService(
			ownerRepos.NewSqlcSuccessionCaseRepository(app.PilotPgxPool, app.OutboxStore),
			ownerRepos.NewSqlcPartyRoleRepository(app.PilotPgxPool), m.ownerService)
	}
	return m.ownerSuccessions
}

// representativesService returns the owner representatives service, built once over the pilot pool.
func (m *OwnerModule) representativesService(app *bootstrap.Application) *ownerServices.OwnerRepresentativesService {
	if m.ownerRepresentatives == nil {
		m.ownerRepresentatives = ownerServices.NewOwnerRepresentativesService(
			ownerRepos.NewSqlcPartyRoleRepository(m.pilotPool), m.ownerService).WithPartyVocabulary(mustPartyVocabularyResolver(app))
	}
	return m.ownerRepresentatives
}
