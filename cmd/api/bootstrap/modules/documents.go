package modules

import (
	"context"
	"fmt"
	ownerServices "maagi/internal/modules/owner/application/services"
	reportingServices "maagi/internal/modules/reporting/application/services"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/cmd/api/bootstrap"
	authServices "maagi/internal/modules/auth/application/services"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/documents/application/commands"
	"maagi/internal/modules/documents/application/queries"
	documentsServices "maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/application/services/assemblers"
	"maagi/internal/modules/documents/domain"
	documentsAdapters "maagi/internal/modules/documents/infrastructure/adapters"
	documentsAutogen "maagi/internal/modules/documents/infrastructure/adapters/autogen"
	documentsEvents "maagi/internal/modules/documents/infrastructure/events"
	"maagi/internal/modules/documents/infrastructure/rendering"
	"maagi/internal/modules/documents/infrastructure/repositories"
	documentsHttp "maagi/internal/modules/documents/interfaces/http"
	engagementRepos "maagi/internal/modules/engagement/infrastructure/repositories"
	fileInterfaces "maagi/internal/modules/files/application/interfaces"
	fileServices "maagi/internal/modules/files/application/services"
	"maagi/internal/modules/files/infrastructure/storage"
	financialServices "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	ownerAggregator "maagi/internal/modules/owner/application/services/aggregator"
	ownerDomain "maagi/internal/modules/owner/domain"
	ownerDocumentGen "maagi/internal/modules/owner/infrastructure/adapters/documentgen"
	propertyDomain "maagi/internal/modules/property/domain"
	realtimeHub "maagi/internal/modules/realtime/hub"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	rentalAdapters "maagi/internal/modules/rental/infrastructure/adapters"
	rentalDocumentGen "maagi/internal/modules/rental/infrastructure/adapters/documentgen"
	rentalRepos "maagi/internal/modules/rental/infrastructure/repositories"
	tenantInfra "maagi/internal/modules/tenant/infrastructure"
	tenantRepos "maagi/internal/modules/tenant/infrastructure/repositories"
	userServices "maagi/internal/modules/user/application/services"
	sharedServices "maagi/internal/shared/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedInfraRepos "maagi/internal/shared/infrastructure/repositories"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// DocumentsModule handles document generation and management initialization
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Initialize document repositories (documents, templates, brand settings)
// - Create document services (generation, template management, branding)
// - Initialize rendering engine (Handlebars + PDF converters)
// - Provide DocumentGenerationService for other modules (Financial, Rental, Owner)
//
// Integration Pattern:
// Other modules can call GetDocumentGenerationService() to get the document generation service
// Example: Financial Module → DocumentGenerationService.GenerateDocument()
type DocumentsModule struct {
	// agencyDetails is the `agency` template object's provider (legal details,
	// collection accounts); wired in init_modules.go.
	agencyDetails *AgencyDocumentDetails

	// Repositories
	documentRepo      domain.DocumentRepository
	templateRepo      domain.TemplateRepository
	versionRepo       domain.TemplateVersionRepository
	brandSettingsRepo domain.BrandSettingsRepository
	variableRepo      domain.TemplateVariableRepository

	// Infrastructure
	renderingService *rendering.RenderingService

	// Services
	documentGenerationService *documentsServices.DocumentGenerationService
	templateService           *documentsServices.TemplateService
	brandManagementService    *documentsServices.BrandManagementService

	// HTTP Handlers
	documentHandler                *documentsHttp.DocumentHandler
	templateHandler                *documentsHttp.TemplateHandler
	brandSettingsHandler           *documentsHttp.BrandSettingsHandler
	setupHandler                   *documentsHttp.SetupHandler
	automationSettingsHandler      *documentsHttp.AutomationSettingsHandler
	workflowDocumentOutputsHandler *documentsHttp.WorkflowDocumentOutputsHandler

	// Storage
	storageService fileInterfaces.StorageService
	storageBucket  string
}

// NewDocumentsModule creates a new documents module
func NewDocumentsModule() *DocumentsModule {
	return &DocumentsModule{}
}

// Name returns the module name for logging
func (m *DocumentsModule) Name() string {
	return "Documents"
}

// Startup initializes the documents module with all dependencies
//
// Initialization flow:
// 1. Initialize repositories
// 2. Initialize rendering engine
// 3. Create document services (generation, template, branding)
// 4. Register services in registries for cross-module access
func (m *DocumentsModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Documents module...")

	// === Phase 1: Initialize Repositories ===
	app.Logger.Info("Initializing documents repositories...")

	m.documentRepo = repositories.NewDocumentRepository(app.PilotPgxPool, app.Logger)
	m.templateRepo = repositories.NewTemplateRepository(app.PilotPgxPool, app.Logger)
	m.versionRepo = repositories.NewTemplateVersionRepository(app.PilotPgxPool, app.Logger)
	m.brandSettingsRepo = repositories.NewBrandSettingsRepository(app.PilotPgxPool, app.Logger)
	m.variableRepo = repositories.NewTemplateVariableRepository(app.PilotPgxPool, app.Logger)

	// Register repositories in registry for cross-module access
	app.RepositoryRegistry.MustRegister("documents.document", m.documentRepo)
	app.RepositoryRegistry.MustRegister("documents.template", m.templateRepo)
	app.RepositoryRegistry.MustRegister("documents.version", m.versionRepo)
	app.RepositoryRegistry.MustRegister("documents.brandSettings", m.brandSettingsRepo)
	app.RepositoryRegistry.MustRegister("documents.variable", m.variableRepo)

	app.Logger.Info("Documents repositories registered successfully (5 repositories)")

	// === Phase 1.5: Initialize Storage Service ===
	app.Logger.Info("Initializing documents storage service...")

	if err := m.initializeStorage(app.Logger); err != nil {
		return fmt.Errorf("failed to initialize storage service: %w", err)
	}

	app.Logger.Info("Documents storage service initialized",
		sharedDomain.Field{Key: "bucket", Value: m.storageBucket})

	// === Phase 2: Initialize Rendering Engine ===
	app.Logger.Info("Initializing documents rendering engine...")

	// The PDF engine is PDF_RENDERER: chromedp (default) or weasyprint (the
	// maagi-pdf-renderer container). A misconfigured engine stops startup.
	pdfCfg := rendering.PDFRendererConfigFromEnv()
	var err error
	m.renderingService, err = rendering.NewRenderingService(app.Logger)
	if err != nil {
		return fmt.Errorf("failed to initialize the PDF engine: %w", err)
	}

	app.Logger.Info("Documents rendering engine initialized",
		sharedDomain.Field{Key: "pdf_renderer", Value: pdfCfg.Engine})

	// === Phase 3: Initialize Services ===
	app.Logger.Info("Initializing documents services...")

	// Create document generation service
	m.documentGenerationService = documentsServices.NewDocumentGenerationService(
		m.documentRepo,
		m.templateRepo,
		m.versionRepo,
		m.brandSettingsRepo,
		m.renderingService,
		m.storageService,
		m.storageBucket,
		app.Logger,
	)

	m.agencyDetails = NewAgencyDocumentDetails(m.brandSettingsRepo)
	m.documentGenerationService.SetAgencyDetails(m.agencyDetails)
	// Every render records a revision (what produced the PDF) with the document.
	m.documentGenerationService.SetRevisionRepository(repositories.NewDocumentRevisionRepository(app.PilotPgxPool))

	// Wire the tenant primary-language resolver so receipts/invoices default
	// options["language"] to the tenant's configured locale when the request
	// doesn't specify one. Bug #473 follow-up.
	if tenantModule := app.ModuleRegistry.GetModule("Tenant"); tenantModule != nil {
		if tm, ok := tenantModule.(*TenantModule); ok {
			m.documentGenerationService.SetTenantLanguageResolver(&tenantLanguageResolver{
				tenantRepo: tm.GetTenantRepository(),
				logger:     app.Logger,
			})
		}
	}

	// Create template service
	m.templateService = documentsServices.NewTemplateService(
		m.templateRepo,
		m.versionRepo,
		app.Logger,
	)

	// Create brand management service
	m.brandManagementService = documentsServices.NewBrandManagementService(
		m.brandSettingsRepo,
		m.storageService,
		m.storageBucket,
		app.Logger,
	)

	// Register services in registry for cross-module access
	app.ServiceRegistry.MustRegister("documents.generationService", m.documentGenerationService)
	app.ServiceRegistry.MustRegister("documents.templateService", m.templateService)
	app.ServiceRegistry.MustRegister("documents.brandManagementService", m.brandManagementService)

	// PDFs of events and bulk runs render as background jobs (render_document);
	// the renders users wait for as render_revision jobs.
	if err := registerDocumentRenderJobs(app, m.documentGenerationService); err != nil {
		return err
	}

	app.Logger.Info("Documents services registered successfully (3 services)")

	// NOTE: documents.paymentIntegrator will be registered later during RegisterRoutes
	// when cross-module services (like financial.paymentService) are available in the
	// ServiceRegistry. This avoids startup ordering issues where Documents starts
	// before Financial and cannot find required services yet.

	// === Phase 3.5: Initialize HTTP Handlers ===
	app.Logger.Info("Initializing documents HTTP handlers...")

	// Create command/query handlers for documents (generation lifecycle)
	generateDocumentHandler := commands.NewGenerateDocumentHandler(m.documentGenerationService, app.Logger)
	regenerateDocumentHandler := commands.NewRegenerateDocumentHandler(m.documentGenerationService, app.Logger)
	sendDocumentHandler := commands.NewSendDocumentHandler(m.documentGenerationService, app.Logger)
	archiveDocumentHandler := commands.NewArchiveDocumentHandler(m.documentGenerationService, app.Logger)
	voidDocumentHandler := commands.NewVoidDocumentHandler(m.documentGenerationService, app.Logger)

	getDocumentHandler := queries.NewGetDocumentQueryHandler(m.documentRepo, app.Logger)
	listDocumentsHandler := queries.NewListDocumentsQueryHandler(m.documentRepo, app.Logger)
	getDocumentByNumberHandler := queries.NewGetDocumentByNumberQueryHandler(m.documentRepo, app.Logger)

	// Create command and query handlers for templates
	createTemplateHandler := commands.NewCreateTemplateHandler(m.templateService, app.Logger)
	updateTemplateHandler := commands.NewUpdateTemplateHandler(m.templateService, app.Logger)
	publishTemplateHandler := commands.NewPublishTemplateHandler(m.templateService, app.Logger)
	createTemplateVersionHandler := commands.NewCreateTemplateVersionHandler(m.templateService, app.Logger)
	setDefaultTemplateHandler := commands.NewSetDefaultTemplateHandler(m.templateService, app.Logger)
	cloneTemplateHandler := commands.NewCloneTemplateHandler(m.templateService, app.Logger)
	deleteTemplateHandler := commands.NewDeleteTemplateHandler(m.templateService, app.Logger)

	getTemplateHandler := queries.NewGetTemplateQueryHandler(m.templateRepo, app.Logger)
	listTemplatesHandler := queries.NewListTemplatesQueryHandler(m.templateRepo, app.Logger)
	getTemplateVersionHandler := queries.NewGetTemplateVersionQueryHandler(m.versionRepo, app.Logger)
	listTemplateVersionsHandler := queries.NewListTemplateVersionsQueryHandler(m.versionRepo, app.Logger)
	previewTemplateHandler := queries.NewPreviewTemplateQueryHandler(m.templateRepo, m.versionRepo, m.brandSettingsRepo, m.renderingService, app.Logger)
	getDefaultTemplateHandler := queries.NewGetDefaultTemplateQueryHandler(m.templateRepo, app.Logger)

	// Create HTTP handlers
	// Presigned URL handler for document PDFs
	getDocumentPresignedURLHandler := queries.NewGetDocumentPresignedURLHandler(m.documentGenerationService, app.Logger)

	m.documentHandler = documentsHttp.NewDocumentHandler(
		generateDocumentHandler,
		regenerateDocumentHandler,
		sendDocumentHandler,
		archiveDocumentHandler,
		voidDocumentHandler,
		getDocumentHandler,
		listDocumentsHandler,
		getDocumentByNumberHandler,
		getDocumentPresignedURLHandler,
		app.Logger,
	)
	// Wire the raw-bytes PDF reader for the generic inline-content endpoint
	// (GET /api/v1/documents/:id/content).
	m.documentHandler.SetDocumentPDFReader(m.documentGenerationService)
	m.documentHandler.SetDocumentRevisionLister(m.documentGenerationService)

	m.templateHandler = documentsHttp.NewTemplateHandler(
		createTemplateHandler,
		updateTemplateHandler,
		publishTemplateHandler,
		createTemplateVersionHandler,
		setDefaultTemplateHandler,
		cloneTemplateHandler,
		deleteTemplateHandler,
		getTemplateHandler,
		listTemplatesHandler,
		getTemplateVersionHandler,
		listTemplateVersionsHandler,
		previewTemplateHandler,
		getDefaultTemplateHandler,
		app.Logger,
	)

	// Brand settings command/query handlers
	updateBrandSettingsHandler := commands.NewUpdateBrandSettingsHandler(m.brandManagementService, app.Logger)
	resetBrandSettingsHandler := commands.NewResetBrandSettingsHandler(m.brandManagementService, app.Logger)
	getBrandSettingsHandler := queries.NewGetBrandSettingsQueryHandler(m.brandManagementService, app.Logger)

	// Brand settings HTTP handler
	m.brandSettingsHandler = documentsHttp.NewBrandSettingsHandler(
		updateBrandSettingsHandler,
		resetBrandSettingsHandler,
		getBrandSettingsHandler,
		app.Logger,
	)

	// === Phase 3.6: Initialize Proposal C Handlers ===
	// Setup handler (multipart template upload, auto-publish, set-default)
	setupTemplateHandler := commands.NewSetupTemplateHandler(m.templateService, m.brandManagementService, app.Logger)
	m.setupHandler = documentsHttp.NewSetupHandler(setupTemplateHandler, app.Logger)

	// Rollback handler
	rollbackTemplateHandler := commands.NewRollbackTemplateHandler(m.templateService, app.Logger)
	m.templateHandler.SetRollbackHandler(rollbackTemplateHandler)

	// Set active version handler
	setActiveVersionHandler := commands.NewSetActiveVersionHandler(m.templateService, app.Logger)
	m.templateHandler.SetSetActiveVersionHandler(setActiveVersionHandler)

	app.Logger.Info("Documents HTTP handlers initialized (documents + templates + brand settings + setup + rollback + set-active-version)")

	// Default templates are seeded via SQL migration (20260319000004_seed_default_document_templates.sql).
	// No filesystem loading needed — templates live in the database.

	app.Logger.Info("Documents module started successfully")
	app.Logger.Info("  - Repositories: 5 (document, template, version, brand settings, variable)")
	app.Logger.Info("  - Services: 3 (generation, template, brand management)")
	app.Logger.Info("  - Rendering: Handlebars engine + PDF converter")
	app.Logger.Info("  - Templates: Default templates seeded via database migration")

	return nil
}

// RegisterRoutes sets up documents routes with authentication
func (m *DocumentsModule) RegisterRoutes(
	app *bootstrap.Application,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
	userActivityService *userServices.UserActivityService,
) error {
	// Get auth middleware from service registry
	authMiddleware := app.ServiceRegistry.Get("auth.middleware").(*authMiddleware.AuthMiddleware)

	// Wire file service so generated PDFs appear in the Documents Hub.
	if fileSvc, ok := bootstrap.GetTyped[*fileServices.FileService](app.ServiceRegistry, "files.fileService"); ok {
		m.documentGenerationService.SetFileService(fileSvc)
		app.Logger.Info("File service wired (generated PDFs will appear in Documents Hub)")
	} else {
		app.Logger.Info("files.fileService not found in registry; generated PDFs will not appear in Documents Hub")
	}

	// Wire outbox store + pgx TxManager for transactional event publishing
	// (preferred over direct event bus). The document write + outbox event commit
	// atomically inside the pgx unit-of-work.
	if app.OutboxStore != nil {
		m.documentGenerationService.SetOutboxStore(app.OutboxStore, database.NewPgxTxManager(app.PilotPgxPool))
		app.Logger.Info("Outbox store wired to document generation service")
	}

	// Wire event bus as fallback for domain event publishing
	if eventBus := app.GetEventBus(); eventBus != nil {
		m.documentGenerationService.SetEventBus(eventBus)
		app.Logger.Info("Event bus wired to document generation service (fallback)")

		// Resolve the realtime hub so the document.generated handler can forward
		// to WebSocket subscribers (the FE waits on this — see
		// docs/implementation/agency/prospects/prospect-approval-document-flow.md §6).
		// Nil hub = log-only behaviour preserved (e.g. when the realtime module is
		// disabled in a constrained deployment).
		var docHub *realtimeHub.Hub
		if rtMod, ok := app.ModuleRegistry.GetModule("Realtime").(*RealtimeModule); ok && rtMod != nil {
			docHub = rtMod.GetHub()
		}

		// Register document event handlers
		if err := documentsEvents.RegisterDocumentEventHandlers(eventBus, app.Logger, app.InboxStore, docHub); err != nil {
			app.Logger.Warn("Failed to register document event handlers (non-fatal)",
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
	}

	// === Automation Settings ===
	automationRepo := repositories.NewAutomationSettingsRepository(app.PilotPgxPool, app.Logger)
	automationService := documentsServices.NewAutomationSettingsService(automationRepo, app.Logger)
	m.automationSettingsHandler = documentsHttp.NewAutomationSettingsHandler(automationService, app.Logger)
	app.RepositoryRegistry.MustRegister("documents.automationSettings", automationRepo)
	app.ServiceRegistry.MustRegister("documents.automationSettingsService", automationService)
	app.Logger.Info("Automation settings service initialized")

	// === Workflow Document Outputs Handler ===
	// Retrieve the workflow config service registered by the Tenant module.
	if wfSvc, ok := bootstrap.GetTyped[*sharedServices.WorkflowConfigService](app.ServiceRegistry, "shared.workflowConfigService"); ok {
		m.workflowDocumentOutputsHandler = documentsHttp.NewWorkflowDocumentOutputsHandler(wfSvc, app.Logger)
		app.Logger.Info("Workflow document outputs handler initialized")
	} else {
		app.Logger.Info("shared.workflowConfigService not found in registry; workflow document outputs handler not registered (ensure Tenant module registers routes before Documents)")
	}

	// Wire assembler registry for entity-driven document generation
	assemblerRegistry := documentsServices.NewAssemblerRegistry()
	if invSvc, ok := bootstrap.GetTyped[*financialServices.InvoiceService](app.ServiceRegistry, "financial.baseInvoiceService"); ok {
		assemblerRegistry.Register(assemblers.NewInvoiceAssembler(invSvc, app.Logger))
		app.Logger.Info("Invoice assembler registered for entity-driven generation")
	}

	// Register contextual assemblers for lease receipts, rental invoices, and owner statements
	if rentalRepo, ok := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](app.RepositoryRegistry, "rental.rental"); ok {
		if propertyRepo, ok := bootstrap.GetTypedRepo[propertyDomain.PropertyRepository](app.RepositoryRegistry, "property.property"); ok {
			leaseRepo := rentalRepo.Leases()
			renterRepo := rentalRepo.RenterProfiles()

			// LeaseReceiptAssembler: lease → receipt/invoice documents.
			// Inject the PaymentMethodCatalog so the assembler can resolve
			// payment method codes to localised labels (Phase 1D).
			var receiptCatalog *financialServices.PaymentMethodCatalog
			if financialModule := app.ModuleRegistry.GetModule("Financial"); financialModule != nil {
				if fm, ok := financialModule.(*FinancialModule); ok {
					receiptCatalog = fm.GetPaymentMethodCatalog()
				}
			}
			receiptAssembler := rentalDocumentGen.NewLeaseReceiptAssembler(
				leaseRepo, renterRepo, propertyRepo, app.Logger, receiptCatalog,
			)
			// Wire user name lookup so the agent name appears on receipts
			receiptAssembler.WithUserNameLookup(&pgxUserNameLookup{pool: app.PilotPgxPool})
			// IF-11 G9 — for invoice-mode leases the receipt is sourced from the
			// invoice + its allocations (real billed/paid figures) instead of the
			// lease-template fallback.
			if rawInv := app.RepositoryRegistry.Get("financial.invoice"); rawInv != nil {
				if concreteInv, ok := rawInv.(*financialRepos.InvoiceRepository); ok {
					receiptAssembler.WithInvoiceReceiptReader(invoiceReceiptReaderAdapter{
						invoiceRepo: concreteInv,
						allocRepo:   financialRepos.NewPaymentAllocationRepository(app.PilotPgxPool),
						paymentRepo: financialRepos.NewPaymentRepository(app.PilotPgxPool),
					})
					app.Logger.Info("Lease receipt assembler: invoice-native receipt reader wired (IF-11 G9)")
				}
			}
			// LeaseContractAssembler: lease → the lease agreement contract
			// (document_type "lease"), generated from the real lease entity at
			// create_lease. Composed into the "lease" entity-type assembler
			// (not registered separately — the registry is keyed one-assembler
			// -per-entity-type and "lease" already belongs to receiptAssembler).
			if ownerRepo, ok := bootstrap.GetTypedRepo[ownerDomain.OwnerRepository](app.RepositoryRegistry, "owner.owner"); ok {
				contractAssembler := rentalDocumentGen.NewLeaseContractAssembler(
					leaseRepo, renterRepo, propertyRepo, ownerRepo, m.agencyDetails, app.Logger,
				)
				receiptAssembler.WithContractAssembler(contractAssembler)
				app.Logger.Info("Lease contract assembler wired for entity-driven generation (document_type=lease)")
			} else {
				app.Logger.Info("owner.owner not found in registry; lease contract assembler not wired")
			}

			assemblerRegistry.Register(receiptAssembler)
			app.Logger.Info("Lease receipt assembler registered for entity-driven generation")

			// RentalInvoiceAssembler: rental_invoice → Avis d'Echeance documents
			if ownerRepo, ok := bootstrap.GetTypedRepo[ownerDomain.OwnerRepository](app.RepositoryRegistry, "owner.owner"); ok {
				rentalInvoiceAssembler := rentalDocumentGen.NewRentalInvoiceAssembler(
					leaseRepo, renterRepo, propertyRepo, ownerRepo, app.Logger,
				)
				// "Mode de règlement" lists the ways to pay the agency's documents show.
				rentalInvoiceAssembler.SetAgencyDetails(m.agencyDetails)
				// Render invoice/due/lease dates in the tenant's country civil
				// format (DD/MM/YYYY for CI, MM/DD/YYYY for US, ISO fallback). The
				// GormTenantRepository satisfies rentalDocumentGen.TenantCountryReader
				// (GetCountry); nil → ISO fallback.
				if tenantModule := app.ModuleRegistry.GetModule("Tenant"); tenantModule != nil {
					if tm, ok := tenantModule.(*TenantModule); ok {
						rentalInvoiceAssembler.SetTenantCountryReader(tm.GetTenantRepository())
						app.Logger.Info("Rental invoice assembler: tenant country reader wired for civil date formatting")
					}
				}
				// IF-7 — source the arrears line from the invoice ledger for
				// invoice-mode leases (schedule-mode keeps rent_payments).
				if rawInv := app.RepositoryRegistry.Get("financial.invoice"); rawInv != nil {
					if concreteInv, ok := rawInv.(*financialRepos.InvoiceRepository); ok {
						rentalInvoiceAssembler.SetInvoiceArrearsReader(invoiceArrearsReaderAdapter{repo: concreteInv})
						app.Logger.Info("Rental invoice assembler: invoice-ledger arrears reader wired (IF-7)")
					}
				}
				// The avis IS the statement (proposal 22 §6): render the official
				// statement number (AV-…) as the document N° when one has been issued.
				if rawStmt := app.RepositoryRegistry.Get("financial.renter_statement"); rawStmt != nil {
					if adapter, ok := newStatementNumberReaderAdapter(rawStmt); ok {
						rentalInvoiceAssembler.SetStatementNumberReader(adapter)
						app.Logger.Info("Rental invoice assembler: renter-statement number reader wired (avis N°)")
					}
				}
				// #494 — render the renter's standing credit ("Credit carried
				// forward (overpayment)") on the avis.
				if app.PilotPgxPool != nil {
					rentalInvoiceAssembler.SetRenterCreditBalanceReader(
						renterCreditBalanceReaderAdapter{repo: financialRepos.NewRenterCreditRepository(app.PilotPgxPool)})
					app.Logger.Info("Rental invoice assembler: renter-credit balance reader wired (avis credit line)")
				}
				assemblerRegistry.Register(rentalInvoiceAssembler)
				app.Logger.Info("Rental invoice assembler registered for entity-driven generation")
			}

			// OwnerStatementAssembler: owner → account statement documents
			if ownerRepo, ok := bootstrap.GetTypedRepo[ownerDomain.OwnerRepository](app.RepositoryRegistry, "owner.owner"); ok {
				if financialRepo, ok := bootstrap.GetTypedRepo[ownerDomain.FinancialRepository](app.RepositoryRegistry, "owner.financial"); ok {
					stmtAssembler := ownerDocumentGen.NewOwnerStatementAssembler(
						ownerRepo, financialRepo, propertyRepo, leaseRepo, renterRepo, app.Logger,
					)
					stmtAssembler.SetAgencyDetails(m.agencyDetails)
					// Phase 1: wire the new expense repo so statements read from
					// financial.expenses (not the legacy owner.owner_expenses table).
					if financialModule := app.ModuleRegistry.GetModule("Financial"); financialModule != nil {
						if fm, ok := financialModule.(*FinancialModule); ok {
							stmtAssembler.SetExpenseRepo(fm.GetExpenseRepo())
							// Statements note the owner's lines still under review.
							stmtAssembler.SetReviewReader(financialRepos.NewReviewItemRepository(app.PilotPgxPool))
						}
					}
					// Phase A / F3: wire the aggregator with the expense reader so the
					// assembler reads financial.expenses directly (replaces OnExpenseApproved
					// bridge). The assembler falls back to its inline loop if stmtAggregator
					// is nil, but expenseReader ensures expenses are always populated.
					stmtAggregator := ownerAggregator.NewOwnerStatementAggregator(
						ownerRepo, propertyRepo, leaseRepo, renterRepo,
						financialRepos.NewOwnerExpenseReader(app.PilotPgxPool),
						app.Logger,
					)
					stmtAssembler.SetAggregator(stmtAggregator)
					// Property tax section of the statement PDF (the tax reserve and the tax payments of the period).
					wirePropertyTaxSection(app, stmtAggregator)
					// The PDF reads the ledger with the agency's attribution mode, like
					// the saved statement and the on-screen preview.
					if tenantRepoIface := app.RepositoryRegistry.Get("tenant.tenant"); tenantRepoIface != nil {
						if attr, ok := tenantRepoIface.(ownerServices.AttributionModeProvider); ok {
							stmtAssembler.SetAttributionModeProvider(attr)
						}
					}
					// IF-7 — invoice-ledger figures for invoice-mode leases.
					if concreteInv, ok := financialRepos.NewInvoiceRepository(app.PilotPgxPool).(*financialRepos.InvoiceRepository); ok {
						if setter, ok := stmtAggregator.(ownerAggregator.OwnerStatementInvoiceReaderSetter); ok {
							setter.WithInvoiceReader(ownerStatementInvoiceReaderAdapter{repo: concreteInv})
						}
					}
					// Per-engagement commission (type + value), owner-default fallback.
					if setter, ok := stmtAggregator.(ownerAggregator.LeaseCommissionResolverSetter); ok {
						if r := newLeaseCommissionResolverAdapter(app.PilotPgxPool); r != nil {
							setter.WithLeaseCommissionResolver(r)
						}
					}
					if setter, ok := stmtAggregator.(ownerAggregator.EngagementCommissionReaderSetter); ok {
						setter.WithEngagementCommissionReader(engagementCommissionReaderAdapter{repo: engagementRepos.NewEngagementRepository(app.PilotPgxPool)})
					}
					assemblerRegistry.Register(stmtAssembler)
					app.Logger.Info("Owner statement assembler registered for entity-driven generation (with Phase A aggregator)")
				}
			}

			// RenterAccountStatementAssembler: renter → the computed,
			// non-persisted cumulative account statement PDF (build-order
			// step 2). Mirrors the owner statement assembler's wiring, using
			// the same invoice/allocation/renter-credit reads as the HTTP
			// endpoints (financial RenterAccountStatementReader + the rental
			// RenterAccountStatementService header composition). See
			// docs/proposals/agency/renter-statements-and-document-culture.md §4/§5/§6.
			if rawInv := app.RepositoryRegistry.Get("financial.invoice"); rawInv != nil {
				if concreteInv, ok := rawInv.(*financialRepos.InvoiceRepository); ok {
					ledgerReader := financialServices.NewRenterAccountStatementReader(
						renterLedgerInvoiceReaderAdapter{repo: concreteInv},
						financialRepos.NewPaymentAllocationRepository(app.PilotPgxPool),
						financialRepos.NewRenterCreditRepository(app.PilotPgxPool),
						app.Logger,
					)
					renterStatementService := rentalServices.NewRenterAccountStatementService(
						renterRepo, leaseRepo, rentalAdapters.NewPropertyHeaderReaderAdapter(propertyRepo),
						renterAccountLedgerReaderAdapter{reader: ledgerReader},
					)
					renterStatementAssembler := rentalDocumentGen.NewRenterAccountStatementAssembler(renterStatementService, app.Logger)
					renterStatementAssembler.SetAgencyDetails(m.agencyDetails)
					assemblerRegistry.Register(renterStatementAssembler)
					app.Logger.Info("Renter account statement assembler registered for entity-driven generation")
				}
			}
		}
	}

	// ProformaAssembler: prospect → proforma invoice documents
	if prospectRepo, ok := bootstrap.GetTypedRepo[rentalDomain.ProspectRepository](app.RepositoryRegistry, "rental.prospect"); ok {
		if propertyRepo, ok := bootstrap.GetTypedRepo[propertyDomain.PropertyRepository](app.RepositoryRegistry, "property.property"); ok {
			composer := &proformaComposerAdapter{registry: app.ServiceRegistry}
			if rentalRepo, ok := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](app.RepositoryRegistry, "rental.rental"); ok {
				composer.leases = rentalRepo.Leases()
			}
			assemblerRegistry.Register(rentalDocumentGen.NewProformaAssembler(prospectRepo, propertyRepo, composer, app.Logger))
			app.Logger.Info("Proforma assembler registered for entity-driven generation")
		}
	}

	// MoveInspectionReportAssembler: move_inspection:{leaseID} → the signed
	// move-out condition report (état des lieux de sortie, move_condition_report)
	// with the move-in comparison folded in. Needs no lease/renter/property repos
	// — the move-event join supplies the header names. Resolves localized labels
	// (incl. configured meter providers) via the inspection-template resolver.
	{
		moveSvc := rentalServices.NewMoveEventService(rentalRepos.NewMoveEventRepository(app.PilotPgxPool))
		if tplRslv, ok := bootstrap.GetTyped[moveInspectionTemplateResolverPort](app.ServiceRegistry, "tenant.moveInspectionTemplateResolver"); ok {
			moveSvc = moveSvc.WithInspectionTemplateResolver(tplRslv)
		}
		assemblerRegistry.Register(rentalDocumentGen.NewMoveInspectionReportAssembler(moveSvc, app.Logger))
		app.Logger.Info("Move inspection report assembler registered for entity-driven generation")
	}

	// MoveSettlementAssembler: move_settlement:{moveEventID} → the solde de tout
	// compte statement. Reads the persisted settlement (no calc/charges needed for
	// the doc path) + the move-event header.
	if rentalRepo, ok := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](app.RepositoryRegistry, "rental.rental"); ok {
		settlementSvc := rentalServices.NewLeaseSettlementService(
			rentalRepos.NewLeaseSettlementRepository(app.PilotPgxPool),
			rentalRepos.NewMoveEventRepository(app.PilotPgxPool),
			rentalRepo.Leases(),
		)
		moveSvc := rentalServices.NewMoveEventService(rentalRepos.NewMoveEventRepository(app.PilotPgxPool))
		assemblerRegistry.Register(rentalDocumentGen.NewMoveSettlementAssembler(settlementSvc, moveSvc, app.Logger))
		app.Logger.Info("Move settlement assembler registered for entity-driven generation")
	}

	m.documentGenerationService.SetAssemblerRegistry(assemblerRegistry)
	app.Logger.Info("Assembler registry wired to document generation service")

	// === Register Rental Document Event Handlers ===
	// These handlers auto-generate documents (receipts, invoices, notices)
	// when rental events occur, gated by per-tenant automation settings.
	if eventBus := app.GetEventBus(); eventBus != nil {
		if rentalRepo, ok := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](app.RepositoryRegistry, "rental.rental"); ok {
			leaseRepo := rentalRepo.Leases()
			if err := documentsAutogen.RegisterRentalDocumentHandlers(
				eventBus,
				m.documentGenerationService,
				automationRepo,
				leaseRepo,
				app.Logger,
				app.InboxStore,
			); err != nil {
				app.Logger.Warn("Failed to register rental document event handlers (non-fatal)",
					sharedDomain.Field{Key: "error", Value: err.Error()})
			} else {
				app.Logger.Info("Rental document event handlers registered (payment received, lease activated, payment overdue)")
			}
		} else {
			app.Logger.Info("rental.rental not found in registry; rental document event handlers not registered")
		}

		// Register prospect document handlers for workflow-triggered generation.
		// These handlers generate documents when a prospect is approved, based on
		// the document outputs configured on the "approved" stage of the
		// "prospect_to_renter" workflow.
		if prospectRepo, ok := bootstrap.GetTypedRepo[rentalDomain.ProspectRepository](app.RepositoryRegistry, "rental.prospect"); ok {
			workflowDefRepo := sharedInfraRepos.NewPostgresWorkflowDefinitionRepository(app.PilotPgxPool)
			regulatoryProfileRepo := sharedInfraRepos.NewCountryProfileRepository(app.PilotPgxPool)
			tenantWorkflowProvider := tenantInfra.NewTenantWorkflowSettingsProvider(app.PilotPgxPool)
			wfConfigSvc := sharedServices.NewWorkflowConfigService(
				workflowDefRepo,
				regulatoryProfileRepo,
				tenantWorkflowProvider,
			)
			outputService := documentsServices.NewWorkflowDocumentOutputService(wfConfigSvc, m.documentGenerationService, app.Logger)

			if err := documentsAutogen.RegisterProspectDocumentHandlers(
				eventBus, outputService, prospectRepo, app.Logger, app.InboxStore,
			); err != nil {
				app.Logger.Warn("Failed to register prospect document event handlers (non-fatal)",
					sharedDomain.Field{Key: "error", Value: err.Error()})
			} else {
				app.Logger.Info("Prospect document event handlers registered (prospect approved)")
			}
		} else {
			app.Logger.Info("rental.prospect not found in registry; prospect document event handlers not registered")
		}
	}

	// Wire synchronous stage document generator to prospect service.
	// This generates documents (proforma, first invoice) synchronously during
	// prospect stage transitions (approval, lease creation) so the frontend can
	// show the generated document immediately.
	if prospectSvc, ok := bootstrap.GetTyped[*rentalServices.ProspectService](app.ServiceRegistry, "rental.prospectService"); ok {
		if wfConfigSvc, ok := bootstrap.GetTyped[*sharedServices.WorkflowConfigService](app.ServiceRegistry, "shared.workflowConfigService"); ok {
			outputSvc := documentsServices.NewWorkflowDocumentOutputService(wfConfigSvc, m.documentGenerationService, app.Logger)
			stageDocAdapter := documentsAdapters.NewStageDocumentGeneratorAdapter(outputSvc, app.Logger)
			prospectSvc.SetStageDocumentGenerator(stageDocAdapter)
			app.Logger.Info("Wired stage document generator to prospect service (synchronous generation)")

			// Proforma lifecycle: versions on the pilot pool, snapshot composed by the first-invoice engine,
			// the proforma PDF produced when a version is agreed, and the agency-owner approval check
			// (default vs proposed terms composed by the same engine).
			evaluator := &proformaApprovalEvaluator{
				registry:   app.ServiceRegistry,
				commission: pgxCommissionOverrideReader{pool: app.PilotPgxPool},
			}
			if rentalRepo, ok := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](app.RepositoryRegistry, "rental.rental"); ok {
				evaluator.leases = rentalRepo.Leases()
			}
			if units, ok := bootstrap.GetTypedRepo[propertyDomain.UnitRepository](app.RepositoryRegistry, "property.unit"); ok {
				evaluator.units = units
			}
			if snap, ok := bootstrap.GetTypedRepo[configSnapshotReader](app.RepositoryRegistry, "tenant.tenant"); ok {
				evaluator.configSnap = snap
			}
			if evaluator.leases == nil {
				return fmt.Errorf("proforma approval: rental.rental repository unavailable")
			}
			prospectSvc.SetProformaDependencies(
				rentalRepos.NewProspectProformaRepository(app.PilotPgxPool),
				&proformaSnapshotAdapter{registry: app.ServiceRegistry},
				&proformaAgreedDocsAdapter{outputs: outputSvc},
				evaluator,
			)
			prospectSvc.SetProformaValidityResolver(proformaValidityAdapter{snap: evaluator.configSnap})
			// My Work: pending proforma approvals in the agency queue.
			if rm, ok := app.ModuleRegistry.GetModule("Reporting").(*ReportingModule); ok && rm != nil {
				if kt, ok := rm.GetKPITrackerService().(*reportingServices.KPITrackerService); ok {
					kt.SetWorkItemApprovalReader(proformaApprovalWorkItems{pool: app.PilotPgxPool})
				}
			}
			app.Logger.Info("Wired proforma lifecycle to prospect service")
		}

		// Wire synchronous lease agreement (contract) generator so the
		// unsigned lease contract is produced for signature as soon as the
		// draft lease + renter exist at create_lease.
		if rentalRepo, ok := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](app.RepositoryRegistry, "rental.rental"); ok {
			leaseAgreementAdapter := documentsAdapters.NewLeaseAgreementGeneratorAdapter(
				m.documentGenerationService, rentalRepo.Leases(), app.Logger,
			)
			prospectSvc.SetLeaseDocumentGenerator(leaseAgreementAdapter)
			app.Logger.Info("Wired lease agreement generator to prospect service (create_lease synchronous generation)")
		}
	}

	// Attempt to wire documents payment integrator if Financial payment service is available.
	// Registering here (in RegisterRoutes) ensures cross-module services have already been
	// started and registered in the ServiceRegistry, avoiding startup ordering races.
	if paymentSvc, ok := bootstrap.GetTyped[*financialServices.PaymentService](app.ServiceRegistry, "financial.paymentService"); ok {
		// Try to resolve optional base invoice service if available
		var baseInvoiceSvc *financialServices.InvoiceService
		if invSvc, ok := bootstrap.GetTyped[*financialServices.InvoiceService](app.ServiceRegistry, "financial.baseInvoiceService"); ok {
			baseInvoiceSvc = invSvc
		}

		adapter := documentsAdapters.NewPaymentIntegratorAdapter(paymentSvc, m.documentRepo, baseInvoiceSvc)
		app.ServiceRegistry.MustRegister("documents.paymentIntegrator", adapter)
		app.Logger.Info("Registered documents.paymentIntegrator adapter (linked to financial.paymentService)")
		// If handler already exists, wire the adapter
		if m.documentHandler != nil {
			m.documentHandler.SetPaymentIntegrator(adapter)
		}
	} else {
		app.Logger.Info("financial.paymentService not found in registry during RegisterRoutes; documents.paymentIntegrator not registered")
	}

	// Register routes under /api/v1/documents (per proposal) with authentication
	apiV1 := app.Router.Group("/api/v1/documents")
	apiV1.Use(authMiddleware.RequireAuth())
	apiV1.Use(sharedMiddleware.TenantContextMiddleware())
	apiV1.Use(sharedMiddleware.DataAccessMiddleware())

	// Proposal C: Simplified API
	if m.setupHandler != nil {
		apiV1.POST("/setup", m.setupHandler.SetupTemplate)
	}

	// Document routes (generation + management)
	apiV1.POST("/generate", m.documentHandler.GenerateDocument)
	apiV1.GET("", m.documentHandler.ListDocuments)
	apiV1.GET("/:id", m.documentHandler.GetDocument)
	apiV1.GET("/by-number/:number", m.documentHandler.GetDocumentByNumber)
	apiV1.GET("/:id/presigned", m.documentHandler.GetDocumentPresignedURL)
	apiV1.GET("/:id/content", m.documentHandler.GetDocumentContent) // Streams the PDF inline (not a redirect, unlike /download)
	apiV1.GET("/:id/revisions", m.documentHandler.ListDocumentRevisions) // The document's renders, newest first
	apiV1.POST("/:id/regenerate", m.documentHandler.RegenerateDocument)
	apiV1.POST("/:id/send", m.documentHandler.SendDocument)
	apiV1.POST("/:id/archive", m.documentHandler.ArchiveDocument)
	apiV1.POST("/:id/pay", m.documentHandler.PayForDocument)

	// Documents whose render job failed: agency admins see them and retry them.
	renderFailures := documentsHttp.NewRenderFailureHandler(documentsServices.NewRenderFailureService(
		repositories.NewRenderFailureRepository(app.PilotPgxPool), documentRenderQueue(app)))
	apiV1.GET("/render_failures", sharedMiddleware.AgencyAdminOnlyMiddleware(), renderFailures.ListRenderFailures)
	apiV1.PATCH("/render_failures/:id", sharedMiddleware.AgencyAdminOnlyMiddleware(), renderFailures.PatchRenderFailure)

	// Template routes (all require authentication)
	apiV1.GET("/templates", m.templateHandler.ListTemplates)
	apiV1.GET("/templates/:id", m.templateHandler.GetTemplate)
	apiV1.POST("/templates", m.templateHandler.CreateTemplate)
	apiV1.PUT("/templates/:id", m.templateHandler.UpdateTemplate)
	apiV1.DELETE("/templates/:id", m.templateHandler.DeleteTemplate)
	apiV1.POST("/templates/:id/clone", m.templateHandler.CloneTemplate)
	apiV1.POST("/templates/:id/versions", m.templateHandler.CreateTemplateVersion)
	apiV1.GET("/templates/:id/versions", m.templateHandler.ListTemplateVersions)
	apiV1.GET("/templates/:id/versions/:versionId", m.templateHandler.GetTemplateVersion)
	apiV1.POST("/templates/:id/versions/:versionId/publish", m.templateHandler.PublishTemplate)
	apiV1.POST("/templates/:id/set-default", m.templateHandler.SetDefaultTemplate)
	apiV1.POST("/templates/:id/preview", m.templateHandler.PreviewTemplate)
	apiV1.GET("/templates/default/:documentType", m.templateHandler.GetDefaultTemplate)
	apiV1.POST("/templates/:id/rollback", m.templateHandler.RollbackTemplate)
	apiV1.PUT("/templates/:id/active-version", m.templateHandler.SetActiveVersion)

	// Brand settings — tenant self-service config. API-namespace migration:
	// relocated from /api/v1/documents/brand-settings → /api/v1/settings/brand
	// (same tenant-scoped middleware chain). See admin-prefix-and-settings-namespace.md.
	brandGroup := app.Router.Group("/api/v1/settings/brand")
	brandGroup.Use(authMiddleware.RequireAuth())
	brandGroup.Use(sharedMiddleware.TenantContextMiddleware())
	brandGroup.Use(sharedMiddleware.DataAccessMiddleware())
	brandGroup.GET("", m.brandSettingsHandler.GetBrandSettings)
	brandGroup.PUT("", m.brandSettingsHandler.UpdateBrandSettings)
	brandGroup.POST("/reset", m.brandSettingsHandler.ResetBrandSettings)

	// Automation settings routes
	if m.automationSettingsHandler != nil {
		apiV1.GET("/automation-settings", m.automationSettingsHandler.GetAutomationSettings)
		apiV1.PUT("/automation-settings", m.automationSettingsHandler.UpdateAutomationSettings)
	}

	// Workflow document outputs routes
	if m.workflowDocumentOutputsHandler != nil {
		apiV1.GET("/workflow-outputs/:workflowType", m.workflowDocumentOutputsHandler.GetWorkflowOutputs)
		apiV1.PUT("/workflow-outputs/:workflowType/stages/:stageId", m.workflowDocumentOutputsHandler.UpdateStageOutputs)
	}

	app.Logger.Info("Documents module HTTP routes registered successfully under /api/v1/documents (with auth)")
	return nil
}

// GetDocumentGenerationService returns the document generation service for use by other modules
// This is the PRIMARY integration point for Financial, Rental, and Owner modules
//
// Usage Example (Financial Module):
//
//	documentsModule := app.GetModule("Documents").(*DocumentsModule)
//	documentService := documentsModule.GetDocumentGenerationService()
//	doc, err := documentService.GenerateDocument(ctx, GenerateDocumentRequest{...})
// GetAgencyDocumentDetails returns the agency details provider to wire.
func (m *DocumentsModule) GetAgencyDocumentDetails() *AgencyDocumentDetails {
	return m.agencyDetails
}

func (m *DocumentsModule) GetDocumentGenerationService() *documentsServices.DocumentGenerationService {
	return m.documentGenerationService
}

// GetTemplateService returns the template service for advanced template operations
func (m *DocumentsModule) GetTemplateService() *documentsServices.TemplateService {
	return m.templateService
}

// GetBrandManagementService returns the brand management service
func (m *DocumentsModule) GetBrandManagementService() *documentsServices.BrandManagementService {
	return m.brandManagementService
}

// initializeStorage initializes the storage service based on environment configuration
// Falls back to local storage if S3 is not configured
func (m *DocumentsModule) initializeStorage(logger sharedDomain.Logger) error {
	// Check if S3 is configured via environment variables
	s3AccessKey := os.Getenv("S3_ACCESS_KEY_ID")
	s3SecretKey := os.Getenv("S3_SECRET_ACCESS_KEY")
	s3Endpoint := os.Getenv("S3_ENDPOINT")
	s3Region := os.Getenv("S3_REGION")

	if s3AccessKey != "" && s3SecretKey != "" {
		// S3 is configured, use S3 storage
		logger.Info("Initializing S3 storage for documents",
			sharedDomain.Field{Key: "endpoint", Value: s3Endpoint},
			sharedDomain.Field{Key: "region", Value: s3Region})

		s3Config := storage.S3Config{
			Region:          getEnvOrDefault(s3Region, "garage"),
			Endpoint:        getEnvOrDefault(s3Endpoint, "http://localhost:3902"),
			AccessKeyID:     s3AccessKey,
			SecretAccessKey: s3SecretKey,
			UseSSL:          os.Getenv("S3_USE_SSL") == "true",
			ForcePathStyle:  os.Getenv("S3_FORCE_PATH_STYLE") != "false", // default true for Garage
			DisableACL:      os.Getenv("S3_DISABLE_ACL") == "true",       // required for Hetzner Object Storage
			PublicEndpoint:  os.Getenv("S3_PUBLIC_ENDPOINT"),
		}

		var err error
		m.storageService, err = storage.NewS3Storage(s3Config, logger)
		if err != nil {
			return fmt.Errorf("failed to create S3 storage: %w", err)
		}

		m.storageBucket = getEnvOrDefault(os.Getenv("S3_BUCKET_DOCUMENTS"), "maagi-documents")
		logger.Info("S3 storage initialized for documents",
			sharedDomain.Field{Key: "bucket", Value: m.storageBucket})
	} else {
		// S3 not configured, fall back to local storage
		logger.Info("S3 not configured, using local storage for documents")

		basePath := getEnvOrDefault(os.Getenv("LOCAL_STORAGE_PATH"), "./uploads/documents")
		baseURL := getEnvOrDefault(os.Getenv("LOCAL_STORAGE_URL"), "http://localhost:8080/uploads/documents")

		localConfig := storage.LocalStorageConfig{
			BasePath: basePath,
			BaseURL:  baseURL,
		}

		var err error
		m.storageService, err = storage.NewLocalStorage(localConfig, logger)
		if err != nil {
			return fmt.Errorf("failed to create local storage: %w", err)
		}

		m.storageBucket = "documents" // Bucket name for local storage (used as subdirectory)
		logger.Info("Local storage initialized for documents",
			sharedDomain.Field{Key: "path", Value: basePath})
	}

	return nil
}

// getEnvOrDefault returns environment variable value or default if empty
func getEnvOrDefault(value, defaultValue string) string {
	if value == "" {
		return defaultValue
	}
	return value
}

// tenantLanguageResolver implements documentsServices.TenantLanguageResolver
// by looking up the tenant's Settings.Localization.PrimaryLanguage. Used by
// DocumentGenerationService to default options["language"] when the request
// doesn't specify one — bug #473 follow-up so receipts/invoices render in
// the tenant's chosen locale rather than always defaulting to French.
type tenantLanguageResolver struct {
	tenantRepo *tenantRepos.SqlcTenantRepository
	logger     sharedDomain.Logger
}

func (r *tenantLanguageResolver) GetPrimaryLanguage(ctx context.Context, tenantID sharedDomain.ID) string {
	tenant, err := r.tenantRepo.FindByID(ctx, tenantID)
	if err != nil || tenant == nil {
		// Lookup miss is non-fatal — caller defaults to French. Logged at
		// Debug level only because this can happen routinely (system
		// tenants, deleted tenants); not worth alerting on.
		return ""
	}
	return tenant.Localization.PrimaryLanguage
}

// pgxUserNameLookup implements rentalDocumentGen.UserNameLookup via a pgx query on the
// pilot pool. Looks up first_name + last_name from identity.users by ID,
// enlisting in the request's tenant tx when present (PgxExecutorFromContext) — the same
// tx-or-pool pattern the rest of the documents module uses.
type pgxUserNameLookup struct {
	pool *pgxpool.Pool
}

func (l *pgxUserNameLookup) GetUserDisplayName(ctx context.Context, userID sharedDomain.ID) (string, error) {
	// identity.users is FORCE ROW LEVEL SECURITY, so the read MUST carry the
	// tenant GUC. InTenantTx enlists in the request's ambient pgx tx when present,
	// else opens a fresh tenant-scoped tx (SET LOCAL ROLE + app.current_tenant_id) —
	// matching GORM's always-tenant-scoped GetDB behavior on the pool fallback.
	var firstName, lastName string
	err := database.InTenantTx(ctx, l.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(txCtx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(txCtx,
				`SELECT first_name, last_name FROM identity.users WHERE id = $1::uuid`,
				userID.String()).Scan(&firstName, &lastName)
		})
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(firstName + " " + lastName)
	if name == "" {
		return "", fmt.Errorf("user %s has no name", userID)
	}
	return name, nil
}
