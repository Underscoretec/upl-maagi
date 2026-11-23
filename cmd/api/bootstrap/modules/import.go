package modules

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"maagi/cmd/api/bootstrap"
	filesServices "maagi/internal/modules/files/application/services"
	filesDomain "maagi/internal/modules/files/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	importApplication "maagi/internal/modules/import/application"
	importServices "maagi/internal/modules/import/application/services"
	importResolvers "maagi/internal/modules/import/application/services/resolvers"
	importProcessors "maagi/internal/modules/import/infrastructure/processors"
	importRepos "maagi/internal/modules/import/infrastructure/repositories"
	legacyResolvers "maagi/internal/modules/import/infrastructure/resolvers"
	importHandlers "maagi/internal/modules/import/interfaces/http/handlers"
	ownerServices "maagi/internal/modules/owner/application/services"
	propertyServices "maagi/internal/modules/property/application/services"
	realtimeHub "maagi/internal/modules/realtime/hub"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	rentalRepos "maagi/internal/modules/rental/infrastructure/repositories"
	taxServices "maagi/internal/modules/tax/application/services"
	tenantRepos "maagi/internal/modules/tenant/infrastructure/repositories"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/encryption"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"

	"github.com/nats-io/nats.go"
)

// pendingDrainTickInterval controls how often the scheduled pending-payment
// drain runs (#1-full). 15 minutes bounds the agency-visible inconsistency
// window between rental.rent_payments and the financial ledger without
// hammering the DB. The value is deliberately not exposed via env var to
// keep the operational surface small; revisit if real-world traffic ever
// demands a different cadence.
const pendingDrainTickInterval = 15 * time.Minute

// pendingDrainLister is a small functional adapter satisfying
// importServices.PendingDrainTenantLister, so we don't have to wrap the
// tenant repository in a separate type just to call its FindAll.
type pendingDrainLister func(ctx context.Context) ([]domain.ID, error)

func (f pendingDrainLister) ListTenantIDsForDrain(ctx context.Context) ([]domain.ID, error) {
	return f(ctx)
}

// ImportModule handles bulk data import functionality with registry-based processor architecture
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Initialize import repositories (import job)
// - Create processor registry and register all entity processors
// - Create import orchestrator for managing bulk imports
// - Setup event handlers for async processing
// - Register HTTP routes for import API
type ImportModule struct {
	// Repositories
	importJobRepo *importRepos.PostgresImportJobRepository

	// Core Services
	registry     *importServices.ImportProcessorRegistry
	orchestrator *importServices.ImportOrchestrator
	eventHandler *importApplication.ImportJobEventHandler

	// Handlers
	importHandler             *importHandlers.ImportHandlerV2
	ownersPropertiesHandlerV2 *importHandlers.OwnersPropertiesImportHandlerV2
}

// NewImportModule creates a new import module
func NewImportModule() *ImportModule {
	return &ImportModule{}
}

// Name returns the module name for logging
func (m *ImportModule) Name() string {
	return "Import"
}

// Startup initializes the import module with all dependencies
//
// Initialization flow:
// 1. Create repositories (import job)
// 2. Register repositories in RepositoryRegistry
// 3. Create processor registry
// 4. Register all entity processors (Prospect, Owner, Property)
// 5. Create import orchestrator
// 6. Create event handler and subscribe to events
// 7. Create HTTP handler
// 8. Register routes
//
// NOTE: This uses the new registry-based architecture from Phase 1 refactoring
func (m *ImportModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Import module with registry-based architecture...")

	// === Phase 1: Initialize Repositories ===
	app.Logger.Info("Initializing import repositories...")

	m.importJobRepo = importRepos.NewPostgresImportJobRepository(app.PilotPgxPool, app.OutboxStore)

	// Register repository in registry
	app.RepositoryRegistry.MustRegister("import.importJob", m.importJobRepo)

	app.Logger.Info("Import repositories registered successfully")

	// === Phase 2: Create Processor Registry ===
	app.Logger.Info("Creating processor registry...")

	m.registry = importServices.NewImportProcessorRegistry()

	app.Logger.Info("Processor registry created successfully")

	// === Phase 3: Register Entity Processors ===
	app.Logger.Info("Registering entity processors...")

	// Get entity services from other modules for processor creation
	ownerModule := app.ModuleRegistry.GetModule("Owner").(*OwnerModule)
	propertyModule := app.ModuleRegistry.GetModule("Property").(*PropertyModule)
	rentalModule := app.ModuleRegistry.GetModule("Rental").(*RentalModule)

	// Engagement module is optional — nil-safe usage throughout this function.
	var engagementModule *EngagementModule
	if engMod := app.ModuleRegistry.GetModule("Engagement"); engMod != nil {
		engagementModule, _ = engMod.(*EngagementModule)
	}

	// Register Prospect Processor
	prospectService := rentalModule.GetProspectService()
	prospectProcessor := importProcessors.NewProspectImportProcessor(prospectService)
	if err := m.registry.Register(prospectProcessor); err != nil {
		return fmt.Errorf("failed to register prospect processor: %w", err)
	}
	app.Logger.Info("✅ Registered Prospect import processor")

	// Register Owner Processor with provider function
	// Using a provider ensures we always get the current facade (with encryption support)
	// even if it's updated after module initialization
	ownerProcessor := importProcessors.NewOwnerImportProcessorWithProvider(ownerModule.GetOwnerServiceFacade)
	if err := m.registry.Register(ownerProcessor); err != nil {
		return fmt.Errorf("failed to register owner processor: %w", err)
	}
	app.Logger.Info("✅ Registered Owner import processor (with dynamic facade provider)")

	// Register Property Processor with owner lookup support
	// Using a provider ensures we always get the current owner service for lookups
	propertyService := propertyModule.GetBasePropertyService()
	ownerService := ownerModule.GetOwnerService()
	propertyProcessor := importProcessors.NewPropertyImportProcessorWithOwnerLookup(
		propertyService,
		func() *ownerServices.OwnerService { return ownerService },
	)
	if err := m.registry.Register(propertyProcessor); err != nil {
		return fmt.Errorf("failed to register property processor: %w", err)
	}
	app.Logger.Info("✅ Registered Property import processor (with owner code lookup)")

	// Register Renter Processor
	renterService := rentalModule.GetRenterProfileService()
	renterProcessor := importProcessors.NewRenterImportProcessor(renterService)
	if err := m.registry.Register(renterProcessor); err != nil {
		return fmt.Errorf("failed to register renter processor: %w", err)
	}
	app.Logger.Info("✅ Registered Renter import processor")

	// Register Lease Processor (with full lookup support for renter, property, and units)
	leaseService := rentalModule.GetLeaseService()
	unitService := propertyModule.GetUnitService()
	leaseProcessor := importProcessors.NewLeaseImportProcessorWithUnits(leaseService, renterService, propertyService, unitService)
	if err := m.registry.Register(leaseProcessor); err != nil {
		return fmt.Errorf("failed to register lease processor: %w", err)
	}
	app.Logger.Info("✅ Registered Lease import processor (with renter, property, and unit lookup)")

	// Register PropertyWithUnits Processor (for multi-unit property imports)
	propertyWithUnitsProcessor := importProcessors.NewPropertyWithUnitsImportProcessor(propertyService, unitService)
	if err := m.registry.Register(propertyWithUnitsProcessor); err != nil {
		return fmt.Errorf("failed to register property_with_units processor: %w", err)
	}
	app.Logger.Info("✅ Registered PropertyWithUnits import processor")

	// Register LeaseOnboarding Processor (for lease + renter combined imports)
	leaseOnboardingProcessor := importProcessors.NewLeaseOnboardingImportProcessor(leaseService, renterService, propertyService, unitService)
	if err := m.registry.Register(leaseOnboardingProcessor); err != nil {
		return fmt.Errorf("failed to register lease_onboarding processor: %w", err)
	}
	app.Logger.Info("✅ Registered LeaseOnboarding import processor (lease + renter combined)")

	// Register TaxRecord Processor (for property tax imports with owner lookup AND full tax entity creation)
	// Get Tax module for PropertyTaxAccountService and ConsolidatedTaxService
	taxModule := app.ModuleRegistry.GetModule("Tax").(*TaxModule)
	propertyTaxAccountService := taxModule.GetPropertyTaxAccountService()
	consolidatedTaxService := taxModule.GetConsolidatedTaxService()

	taxRecordProcessor := importProcessors.NewTaxRecordImportProcessorWithFullTaxSupport(
		func() *ownerServices.OwnerService { return ownerService },
		func() *taxServices.PropertyTaxAccountService { return propertyTaxAccountService },
		func() *taxServices.ConsolidatedTaxService { return consolidatedTaxService },
	).WithPropertyService(func() *propertyServices.PropertyService { return propertyService })
	if err := m.registry.Register(taxRecordProcessor); err != nil {
		return fmt.Errorf("failed to register tax_records processor: %w", err)
	}
	app.Logger.Info("✅ Registered TaxRecord import processor (with owner lookup, property_code lookup, + full tax entity creation: PropertyTaxAccount, TaxDeclaration, TaxInstallment, TaxPayment)")

	// Register LegacyCombo Processor (for full legacy system imports)
	// This handles importing owners, properties with units, renters, and leases
	// from a single denormalized CSV file with free-form legacy identifiers
	financialModule := app.ModuleRegistry.GetModule("Financial").(*FinancialModule)
	renterAccountService := financialModule.GetRenterAccountService()
	ownerAccountService := financialModule.GetOwnerAccountService()
	agencyAccountService := financialModule.GetAgencyAccountService()
	legacyComboProcessor := importProcessors.NewLegacyComboImportProcessor(
		ownerModule.GetOwnerServiceFacade(),
		propertyService,
		unitService,
		renterService,
		leaseService,
		propertyTaxAccountService, // For creating PropertyTaxAccount when owner_tax_id is provided
		renterAccountService,      // For creating renter financial accounts
		ownerAccountService,       // For creating owner financial accounts
	)
	// Wire engagement service and repo into legacy combo processor (nil-safe).
	if engagementModule != nil {
		legacyComboProcessor.WithEngagementService(engagementModule.GetEngagementService())
		app.Logger.Info("  - Engagement service wired into LegacyCombo processor")
		// P2: wire engagement repo so owner-account creation can derive initial status.
		legacyComboProcessor.WithEngagementRepo(engagementModule.GetEngagementRepository())
		app.Logger.Info("  - Engagement repo wired into LegacyCombo processor (owner-account status derivation)")
	}
	// Bug C: wire agency account service so PreProcess can self-heal missing account kinds.
	legacyComboProcessor.WithAgencyAccountService(agencyAccountService)
	app.Logger.Info("  - Agency account service wired into LegacyCombo processor (self-heal cash account)")

	// Wire DB so that legacy IDs (renter, unit, lease) can be persisted into entity
	// metadata columns that are not exposed by service-layer DTOs.
	legacyComboProcessor.WithPool(app.PilotPgxPool)
	legacyComboProcessor.WithCommissionWriter(engagementCommissionWriterAdapter{pool: app.PilotPgxPool})
	app.Logger.Info("  - DB handle + commission writer wired into LegacyCombo processor")

	if err := m.registry.Register(legacyComboProcessor); err != nil {
		return fmt.Errorf("failed to register legacy_combo processor: %w", err)
	}
	app.Logger.Info("✅ Registered LegacyCombo import processor (owners + properties + units + renters + leases + tax accounts + engagements from single CSV)")

	// Log registered types
	supportedTypes := m.registry.ListEntityTypes()
	app.Logger.Info(fmt.Sprintf("Registered %d entity processors: %v", len(supportedTypes), supportedTypes))

	// === Phase 4: Create File Storage Adapter ===
	app.Logger.Info("Creating file storage adapter...")

	// Get file service from Files module
	filesModule := app.ModuleRegistry.GetModule("Files").(*FilesModule)
	fileService := filesModule.GetFileService()

	// #504 — encrypt import files at rest (sensitive renter/owner financial data).
	// Key source via the factory: Vault when USE_VAULT_ENCRYPTION=true (prod),
	// else the local ENCRYPTION_MASTER_KEY (dev). Fail LOUD if an encryptor can't
	// be built — we must not silently store sensitive imports in plaintext.
	keyProvider, kpErr := encryption.NewKeyProviderWithFallback()
	if kpErr != nil {
		return fmt.Errorf("import file encryption: key provider init failed (set ENCRYPTION_MASTER_KEY or Vault): %w", kpErr)
	}
	importEncryptor, encErr := encryption.NewDocumentEncryptor(keyProvider, &encryption.NoOpLogger{}, encryption.DefaultDocumentEncryptorConfig())
	if encErr != nil {
		return fmt.Errorf("import file encryption: encryptor init failed: %w", encErr)
	}
	app.Logger.Info("Import files: at-rest encryption enabled (DocumentEncryptor)")

	// Create adapter to match import module's FileService interface
	fileServiceAdapter := newFileServiceAdapter(fileService, importEncryptor)

	app.Logger.Info("File storage adapter created successfully")

	// === Phase 4b: Register Document Import Processor ===
	// This processor requires the file service adapter, so it's registered after Phase 4
	zipExtractor := importServices.NewZipExtractor()

	// Create entity resolver registry with UUID fallback
	entityResolverRegistry := importServices.NewEntityResolverRegistry(importResolvers.NewUUIDResolver())

	// Register owner resolver (lookup by email or owner code)
	entityResolverRegistry.Register(importResolvers.NewOwnerResolver(
		func(ctx context.Context, tenantID domain.ID, email string) (*domain.ID, error) {
			owner, err := ownerService.GetOwnerByEmail(ctx, tenantID, email)
			if err != nil || owner == nil {
				return nil, fmt.Errorf("owner not found by email: %s", email)
			}
			return &owner.ID, nil
		},
		func(ctx context.Context, tenantID domain.ID, code string) (*domain.ID, error) {
			owner, err := ownerService.GetOwnerByCode(ctx, tenantID, code)
			if err != nil || owner == nil {
				return nil, fmt.Errorf("owner not found by code: %s", code)
			}
			return &owner.ID, nil
		},
	))

	// Register renter resolver (lookup by email or renter code)
	entityResolverRegistry.Register(importResolvers.NewRenterResolver(
		func(ctx context.Context, tenantID domain.ID, email string) (*domain.ID, error) {
			criteria := rentalDomain.RenterSearchCriteria{
				TenantID: tenantID,
				Email:    &email,
			}
			response, err := renterService.SearchRenterProfiles(ctx, criteria)
			if err != nil || response == nil || len(response.RenterProfiles) == 0 {
				return nil, fmt.Errorf("renter not found by email: %s", email)
			}
			return &response.RenterProfiles[0].ID, nil
		},
		func(ctx context.Context, tenantID domain.ID, code string) (*domain.ID, error) {
			renter, err := renterService.GetRenterByCode(ctx, tenantID, code)
			if err != nil || renter == nil {
				return nil, fmt.Errorf("renter not found by code: %s", code)
			}
			return &renter.ID, nil
		},
	))

	// Register property resolver (lookup by property code)
	entityResolverRegistry.Register(importResolvers.NewPropertyResolver(
		func(ctx context.Context, tenantID domain.ID, code string) (*domain.ID, error) {
			resp, err := propertyService.FindPropertyByCode(ctx, code)
			if err != nil || resp == nil {
				return nil, fmt.Errorf("property not found by code: %s", code)
			}
			return &resp.Property.ID, nil
		},
	))

	// Register lease resolver (lookup by lease number)
	entityResolverRegistry.Register(importResolvers.NewLeaseResolver(
		func(ctx context.Context, tenantID domain.ID, number string) (*domain.ID, error) {
			lease, err := leaseService.GetLeaseByNumber(ctx, number, tenantID)
			if err != nil || lease == nil {
				return nil, fmt.Errorf("lease not found by number: %s", number)
			}
			return &lease.ID, nil
		},
	))

	// Register tax account resolver (lookup by tax identifier/NCC)
	entityResolverRegistry.Register(importResolvers.NewTaxAccountResolver(
		func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error) {
			account, err := consolidatedTaxService.FindTaxAccountByIdentifier(ctx, identifier)
			if err != nil || account == nil {
				return nil, fmt.Errorf("tax account not found by identifier: %s", identifier)
			}
			return &account.ID, nil
		},
	))

	// Register tax declaration resolver (lookup by declaration number or filing reference)
	entityResolverRegistry.Register(importResolvers.NewTaxDeclarationResolver(
		func(ctx context.Context, tenantID domain.ID, number string) (*domain.ID, error) {
			decl, err := consolidatedTaxService.FindTaxDeclarationByNumber(ctx, number)
			if err != nil || decl == nil {
				return nil, fmt.Errorf("tax declaration not found by number: %s", number)
			}
			return &decl.ID, nil
		},
	))

	// Register tax notice resolver (lookup by notice number)
	entityResolverRegistry.Register(importResolvers.NewTaxNoticeResolver(
		func(ctx context.Context, tenantID domain.ID, number string) (*domain.ID, error) {
			notice, err := consolidatedTaxService.FindTaxNoticeByNumber(ctx, number)
			if err != nil || notice == nil {
				return nil, fmt.Errorf("tax notice not found by number: %s", number)
			}
			return &notice.ID, nil
		},
	))

	documentProcessor := importProcessors.NewDocumentImportProcessor(
		fileServiceAdapter,
		zipExtractor,
		entityResolverRegistry,
		app.Logger,
	)
	if err := m.registry.Register(documentProcessor); err != nil {
		return fmt.Errorf("failed to register documents processor: %w", err)
	}
	app.Logger.Info("✅ Registered Document import processor (ZIP archive with manifest.csv)")

	// === Phase 4c: Register Renter Payment Import Processor ===
	ledgerService := financialModule.GetLedgerService()
	paymentRepo := rentalModule.GetRentalRepository().RentPayments()
	leaseRepo := rentalModule.GetRentalRepository().Leases()
	renterProfileRepo := rentalModule.GetRentalRepository().RenterProfiles()

	// Build a profile-fetcher closure using the tenant repository so the
	// processor can validate payment methods against the catalog without a
	// per-row DB call (the profile is resolved once in PreProcess).
	tenantModule := app.ModuleRegistry.GetModule("Tenant").(*TenantModule)
	tenantRepo := tenantModule.GetTenantRepository()
	paymentCatalog := financialModule.GetPaymentMethodCatalog()
	profileFetcher := func(ctx context.Context, tenantID domain.ID) string {
		if tenantRepo == nil {
			return ""
		}
		t, err := tenantRepo.FindByID(ctx, tenantID)
		if err != nil || t == nil {
			return ""
		}
		return t.Settings.RegulatoryProfile
	}

	// Phase 4 — build the matcher hook so the processor routes new-format
	// CSV rows (those carrying payment_kind / coverage_periods / bundle_id /
	// line_items) through the period-based matcher instead of the legacy
	// "create one rent_payment row per CSV row" path. Without this wiring,
	// hasMatcherColumns() returns true but the routing check
	// `p.matcherHook != nil` fails and the import silently falls through to
	// the legacy code path — producing duplicate rows when the imported
	// receipt's due_date doesn't exactly match the scheduled row's due_date
	// (e.g. import has 2025-07-01, schedule has 2025-07-05).
	leaseSettingsResolver := rentalServices.NewLeaseSettingsResolver()
	scheduleBootstrapper := rentalServices.NewScheduleGeneratorBootstrapper(
		paymentRepo,
		leaseSettingsResolver,
	)
	matcherHook := importServices.NewMatcherImportHook(
		importServices.NewPaymentKindClassifier(paymentRepo),
		importServices.NewFirstPaymentCompositionValidator(),
		paymentRepo,
		leaseRepo,
		leaseSettingsResolver,
		scheduleBootstrapper,
	)
	// CFG.1c: L0 payment-profile default from config.platform_configs else the Go
	// constructor. Nil-safe — unset keeps import behaviour unchanged.
	if p, err := bootstrap.GetService[*customizations.PlatformConfigProvider](app, PlatformConfigProviderName); err == nil && p != nil {
		matcherHook.SetL0Provider(p)
	}
	// C3.5-safe full-ladder resolver (registered by Rental): the import's cadence derivation + the
	// bootstrapper resolve through the whole L0→L1→L2→L3 ladder, so a default-matching lease still gets its
	// tenant's L1/L2 default once leases.settings is dropped. Nil-safe (falls back to the legacy resolve).
	if eff, ok := bootstrap.GetTyped[*rentalServices.LeaseEffectiveProfileResolver](app.ServiceRegistry, LeaseEffectiveProfileResolverName); ok && eff != nil {
		matcherHook.SetEffectiveProfileResolver(eff)
		scheduleBootstrapper = rentalServices.WireBootstrapperEffResolver(scheduleBootstrapper, eff)
	}

	// Phase D — inline invoice bridge: build from the legacy-invoice writer +
	// correlation service so a payment row's invoice_* block upserts + settles.
	var inlineInvoiceBridge *importProcessors.InvoicePaymentBridge
	if w := financialModule.GetLegacyInvoiceImportService(); w != nil {
		if c := financialModule.GetPaymentCorrelationService(); c != nil {
			inlineInvoiceBridge = importProcessors.NewInvoicePaymentBridge(w, c)
		}
	}

	renterPaymentProcessor := importProcessors.NewRenterPaymentImportProcessor(
		paymentRepo,
		leaseRepo,
		ledgerService,
		renterAccountService,
		ownerAccountService,
		fileServiceAdapter,
		zipExtractor,
	).
		WithRenterRepo(renterProfileRepo).
		WithPropertyRepo(propertyModule.GetPropertyRepository()).
		WithUnitRepo(propertyModule.GetUnitRepository()).
		WithCatalog(paymentCatalog, profileFetcher).
		WithMatcherHook(matcherHook).
		WithEventLog(rentalRepos.NewRentPaymentEventRepository(app.PilotPgxPool)).
		// Bug C: self-heal missing cash agency account kind at job start.
		WithAgencyAccountService(agencyAccountService).
		// Phase D: inline invoice creation + correlation (nil-safe → payment-only).
		WithInvoiceBridge(inlineInvoiceBridge).
		// Server-side legacy-id resolution (no export/bundle round-trip).
		WithLegacyResolver(legacyResolvers.NewPgxLegacyEntityResolver(app.PilotPgxPool))
	if err := m.registry.Register(renterPaymentProcessor); err != nil {
		return fmt.Errorf("failed to register renter_payments processor: %w", err)
	}
	app.Logger.Info("✅ Registered RenterPayment import processor (historical renter payments with selective ledger posting)")

	// === Register Invoice Import Processor (standalone legacy invoices) ===
	if writer := financialModule.GetLegacyInvoiceImportService(); writer != nil {
		invoiceResolver := invoiceClientResolver{leases: leaseRepo, renters: renterProfileRepo}
		invoiceProcessor := importProcessors.NewInvoiceImportProcessor(writer, invoiceResolver).
			WithLegacyResolver(legacyResolvers.NewPgxLegacyEntityResolver(app.PilotPgxPool))
		// Post the renter-AR charge synchronously (in-process) per imported invoice,
		// instead of depending on the async invoice.created consumer (which can
		// silently stall — observed on KCRA, leaving renter ledgers chargeless).
		if poster := financialModule.GetInvoiceLedgerPoster(); poster != nil {
			invoiceProcessor = invoiceProcessor.WithChargePoster(poster)
		}
		if err := m.registry.Register(invoiceProcessor); err != nil {
			return fmt.Errorf("failed to register invoices processor: %w", err)
		}
		app.Logger.Info("✅ Registered Invoice import processor (standalone legacy invoices)")

		// === Register Renter Opening Balance Import Processor (#496) ===
		// Seeds each renter-unit's pre-window (Dec-2025) net balance: positive →
		// opening-balance arrears invoice; negative → on-ledger renter credit. Run
		// AFTER leases/invoices and BEFORE renter payments.
		openingSeeder := openingCreditSeeder{
			ledger:     financialModule.GetLedgerService(),
			credit:     financialRepos.NewRenterCreditRepository(app.PilotPgxPool),
			ledgerRepo: financialModule.GetLedgerRepo(),
		}
		openingBalanceProcessor := importProcessors.NewRenterOpeningBalanceImportProcessor(writer, invoiceResolver, openingSeeder).
			WithLegacyResolver(legacyResolvers.NewPgxLegacyEntityResolver(app.PilotPgxPool))
		if err := m.registry.Register(openingBalanceProcessor); err != nil {
			return fmt.Errorf("failed to register renter_opening_balances processor: %w", err)
		}
		app.Logger.Info("✅ Registered Renter Opening Balance import processor (pre-window arrears invoices + on-ledger credits)")
	} else {
		app.Logger.Warn("Invoice import processor not registered: legacy invoice writer unavailable")
	}

	// === Register Renter Payment (invoice-native) Import Processor (IF-11) ===
	// The invoice-first payment importer: each payment becomes a financial.payments
	// row that settles its invoice via allocation — no rent_payments shadow.
	// Registered alongside the legacy renter_payments processor; rollback = use the
	// legacy one. Requires the legacy-invoice writer + the invoice-payment recorder.
	if writer := financialModule.GetLegacyInvoiceImportService(); writer != nil {
		if recorder := financialModule.GetInvoicePaymentService(); recorder != nil {
			invoiceResolver := invoiceClientResolver{leases: leaseRepo, renters: renterProfileRepo}
			rpInvoiceProcessor := importProcessors.NewRenterPaymentInvoiceImportProcessor(writer, invoiceResolver, recorder).
				WithLegacyResolver(legacyResolvers.NewPgxLegacyEntityResolver(app.PilotPgxPool))
			// Post the renter-AR charge for invoices created inline here (ones absent
			// from the dedicated invoice file) so they aren't settled chargeless.
			if poster := financialModule.GetInvoiceLedgerPoster(); poster != nil {
				rpInvoiceProcessor = rpInvoiceProcessor.WithChargePoster(poster)
			}
			if err := m.registry.Register(rpInvoiceProcessor); err != nil {
				return fmt.Errorf("failed to register renter_payments_invoice processor: %w", err)
			}
			app.Logger.Info("✅ Registered RenterPayment (invoice-native) import processor — financial.payments join, no rent_payments shadow (IF-11)")
		} else {
			app.Logger.Warn("Invoice-native renter payment processor not registered: invoice payment service unavailable")
		}
	} else {
		app.Logger.Warn("Invoice-native renter payment processor not registered: legacy invoice writer unavailable")
	}

	// === Phase 4d: Register Owner Disbursement Import Processor ===
	transactionRepo := financialModule.GetTransactionRepo()

	// Create resolver functions for property and owner lookups
	resolvePropertyForDisbursement := func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error) {
		// Try as UUID first
		if id, err := domain.ParseID(identifier); err == nil {
			return &id, nil
		}
		// Try as property code
		resp, err := propertyService.FindPropertyByCode(ctx, identifier)
		if err != nil || resp == nil {
			return nil, fmt.Errorf("property not found: %s", identifier)
		}
		return &resp.Property.ID, nil
	}

	resolveOwnerForDisbursement := newOwnerResolver(ownerService)

	ownerDisbursementProcessor := importProcessors.NewOwnerDisbursementImportProcessor(
		transactionRepo,
		ledgerService,
		ownerAccountService,
		resolvePropertyForDisbursement,
		resolveOwnerForDisbursement,
		fileServiceAdapter,
		zipExtractor,
	).WithOwnershipVerifier(func(ctx context.Context, propertyID domain.ID) (*domain.ID, error) {
		prop, err := propertyModule.GetPropertyRepository().FindByID(ctx, propertyID)
		if err != nil || prop == nil {
			return nil, err
		}
		ownerID := prop.OwnerID
		return &ownerID, nil
	}).
		// C7 (Payment Method Catalog Phase 2, Stage C): validate payment_method
		// against the tenant's resolved catalog instead of the static enum, so
		// a tenant-custom method code (Stage C decision #2) is accepted. Reuses
		// the same paymentCatalog + profileFetcher built above for the renter
		// payment processor.
		WithCatalog(paymentCatalog, profileFetcher).
		// Bug C: self-heal missing cash agency account kind at job start.
		WithAgencyAccountService(agencyAccountService).
		// P4.1 — route every disbursement row through TransactionService (the only
		// ledger path); the LedgerProjector materialises the entries asynchronously.
		WithTransactionService(
			financialModule.GetTransactionService(),
		).
		// Post the disbursement ledger legs SYNCHRONOUSLY (owner-payout + agency
		// trust-cash-out) instead of via the async bus. financial-events uses
		// interest retention, which drops events published while the projector
		// consumer is momentarily down — the norm during a bulk historical import —
		// so the async path produced zero disbursement legs and left trust cash
		// overstated. CreateAndProjectInline is idempotent + double-post-safe.
		WithInlineLedgerProjector(ledgerService).
		// Mirror each imported transaction into financial.disbursement so the
		// Payment Center surfaces historical payouts (status=validated).
		WithDisbursementRepository(financialModule.GetDisbursementRepo())
	if financialModule.GetDisbursementRepo() == nil {
		app.Logger.Warn("⚠️ DisbursementRepository is NIL when wiring OwnerDisbursementImportProcessor — Payment Center mirroring will be SKIPPED")
	} else {
		app.Logger.Info("✅ DisbursementRepository wired into OwnerDisbursementImportProcessor (Payment Center mirroring active)")
	}
	// Localise Alt-B per-leg descriptions using the tenant's primary language.
	// Mirrors the ledgerPostingService wiring below; nil-safe at processor side.
	if tenantRepo != nil {
		ownerDisbursementProcessor.WithTenantLanguageResolver(newTenantLangResolverAdapter(tenantRepo))
	}
	// Owner display lookup so the disbursement mirror's payee_snapshot carries
	// the owner's full name + owner_code instead of a bare UUID.
	{
		ownerSvc := ownerModule.GetOwnerService()
		ownerDisbursementProcessor.WithOwnerLookup(func(ctx context.Context, ownerID, tenantID domain.ID) (string, string, error) {
			o, err := ownerSvc.GetOwner(ctx, tenantID, ownerID)
			if err != nil || o == nil {
				return "", "", err
			}
			code := ""
			if o.OwnerCode != nil {
				code = *o.OwnerCode
			}
			return o.GetFullName(), code, nil
		})
	}
	// Structured logger so disbursement-mirror failures surface in app logs
	// (per-row result metadata is not persisted by the orchestrator). Grep
	// `tag=disbursement_mirror_failed` to find them after an import.
	ownerDisbursementProcessor.WithLogger(app.Logger)
	// Server-side legacy-id resolution (no export/bundle): resolves the owner and a deterministic
	// representative property from the row's legacy_owner_id (disbursements are owner-level, no property
	// in the source).
	ownerDisbursementProcessor.WithLegacyResolver(legacyResolvers.NewPgxLegacyEntityResolver(app.PilotPgxPool))
	// Orphan finder used by PostProcess to sweep for any owner_period_payout
	// transactions in this job that didn't get a disbursement mirror, and
	// retry the mirror once. Closes the gap between transactions and
	// disbursements without depending on a backfill migration (which would
	// no-op in prod where Goose runs BEFORE the import). Reads on the pilot
	// pgx pool under RLS (TransactionRepository.FindOrphanedImportPayouts).
	{
		txRepo := financialRepos.NewTransactionRepository(app.PilotPgxPool).(*financialRepos.TransactionRepository)
		ownerDisbursementProcessor.WithOrphanFinder(func(ctx context.Context, tenantID, jobID domain.ID) ([]*financialDomain.Transaction, error) {
			return txRepo.FindOrphanedImportPayouts(ctx, tenantID, jobID)
		})
	}
	if err := m.registry.Register(ownerDisbursementProcessor); err != nil {
		return fmt.Errorf("failed to register owner_disbursements processor: %w", err)
	}
	app.Logger.Info("✅ Registered OwnerDisbursement import processor (historical owner disbursements with commission tracking)")

	// === Register Owner Opening Balance Import Processor (A2 solde propriétaires) ===
	// Seeds each owner's pre-window net balance via OwnerAccountService, reusing the
	// disbursement owner resolver. Built + registered in owner_opening_balance_wiring.go.
	if err := registerOwnerOpeningBalanceProcessor(m.registry, app.Logger, app.PilotPgxPool, ownerAccountService, resolveOwnerForDisbursement); err != nil {
		return err
	}

	// === Phase 4e: Register Expense Import Processor ===
	// Wires ExpenseService + VendorService from the Financial module, plus owner and
	// property lookup closures. No direct dependency on FinancialModule internals —
	// only the two service interfaces are used.
	expenseService := financialModule.GetExpenseService()
	vendorService := financialModule.GetVendorService()
	expenseProcessor := importProcessors.NewExpenseImportProcessorWithServices(
		expenseService,
		vendorService,
		ownerModule.GetOwnerService(),
		propertyService,
	).WithLegacyResolver(legacyResolvers.NewPgxLegacyEntityResolver(app.PilotPgxPool))
	if err := m.registry.Register(expenseProcessor); err != nil {
		return fmt.Errorf("failed to register expenses processor: %w", err)
	}
	app.Logger.Info("✅ Registered Expense import processor (bulk historical expense import with vendor lookup/creation + lifecycle advancement)")

	// === Phase 5: Create Import Orchestrator ===
	app.Logger.Info("Creating import orchestrator...")

	// Create orchestrator with correct parameter order:
	// jobRepository, processorRegistry, eventPublisher, fileService, logger
	m.orchestrator = importServices.NewImportOrchestrator(
		m.importJobRepo,
		m.registry,
		app.EventSystem.GetEventBus(),
		fileServiceAdapter,
		app.Logger,
	)

	// Wire the pgx store that persists per-row skip detail (view/download of
	// skipped rows in the job report). New persistence is pgx on the RLS-fenced
	// pilot pool — no GORM — independent of the still-GORM import job repository.
	m.orchestrator.SetSkippedRowStore(importRepos.NewImportSkippedRowStore(app.PilotPgxPool))

	// Register orchestrator in service registry
	app.ServiceRegistry.MustRegister("import.orchestrator", m.orchestrator)

	app.Logger.Info("Import orchestrator created successfully")

	// === Phase 6: Create Event Handler ===
	app.Logger.Info("Creating import event handler...")

	// Get realtime hub for WebSocket notifications
	realtimeModule := app.ModuleRegistry.GetModule("Realtime").(*RealtimeModule)
	realtimeHub := realtimeModule.GetHub()

	// Create adapter to match RealtimeNotifier interface
	notifierAdapter := &realtimeHubAdapter{hub: realtimeHub}

	m.eventHandler = importApplication.NewImportJobEventHandler(
		m.orchestrator,
		notifierAdapter,
		app.InboxStore,
		app.Logger,
	)

	// Set RLS-scoped runner for background import job processing
	// This enables proper tenant isolation for async operations
	m.eventHandler.SetRLSRunner(importRepos.NewBackgroundRLSRunner(app.PilotPgxPool))

	// Get NATS connection for direct event subscriptions
	natsConn, err := app.EventSystem.GetNATSConnection()
	if err != nil {
		return fmt.Errorf("failed to get NATS connection: %w", err)
	}

	// Subscribe to import events using direct NATS subscriptions
	// These subscriptions receive raw byte arrays from NATS messages
	if _, err := natsConn.Subscribe("import.job.created", func(msg *nats.Msg) {
		if err := m.eventHandler.HandleJobCreatedEvent(ctx, msg.Data); err != nil {
			app.Logger.Error("Failed to handle job created event",
				domain.Field{Key: "error", Value: err.Error()})
		}
	}); err != nil {
		return fmt.Errorf("failed to subscribe to import.job.created: %w", err)
	}

	if _, err := natsConn.Subscribe("import.job.status_changed", func(msg *nats.Msg) {
		if err := m.eventHandler.HandleJobStatusChangedEvent(ctx, msg.Data); err != nil {
			app.Logger.Error("Failed to handle job status changed event",
				domain.Field{Key: "error", Value: err.Error()})
		}
	}); err != nil {
		return fmt.Errorf("failed to subscribe to import.job.status_changed: %w", err)
	}

	if _, err := natsConn.Subscribe("import.job.completed", func(msg *nats.Msg) {
		if err := m.eventHandler.HandleJobCompletedEvent(ctx, msg.Data); err != nil {
			app.Logger.Error("Failed to handle job completed event",
				domain.Field{Key: "error", Value: err.Error()})
		}
	}); err != nil {
		return fmt.Errorf("failed to subscribe to import.job.completed: %w", err)
	}

	app.Logger.Info("Import event handlers subscribed successfully")

	// === Phase 7: Create HTTP Handler ===
	m.importHandler = importHandlers.NewImportHandlerV2(
		m.orchestrator,
		m.registry,
		fileServiceAdapter,
		app.Logger,
	)

	// Create combined Owners + Properties V2 import handler (synchronous CSV processing)
	// Get prospect service from Rental module for renter import support
	rentalModule, ok := app.ModuleRegistry.GetModule("Rental").(*RentalModule)
	if !ok {
		app.Logger.Warn("Rental module not found; renter import disabled")
	}
	var prospectSvc *rentalServices.ProspectService
	var renterProfileSvc *rentalServices.RenterProfileService
	var leaseSvc *rentalServices.LeaseService
	if rentalModule != nil {
		prospectSvc = rentalModule.GetProspectService()
		renterProfileSvc = rentalModule.GetRenterProfileService()
		leaseSvc = rentalModule.GetLeaseService()
	}

	m.ownersPropertiesHandlerV2 = importHandlers.NewOwnersPropertiesImportHandlerV2WithProvider(
		m.orchestrator,
		ownerModule.GetOwnerServiceFacade, // Pass the getter function, not the result
		propertyService,
		unitService,
		renterProfileSvc,
		leaseSvc,
		prospectSvc,
		app.Logger,
	)

	// Wire LedgerPostingService for Phase B selective posting
	ledgerPostingService := importServices.NewLedgerPostingService(
		paymentRepo,
		ledgerService,
		renterAccountService,
		ownerAccountService,
		app.Logger,
	)

	// P1 follow-up (P2 PR): wire the optional repos that enable commission-chain
	// steps 3 and 4. Without these setter calls the chain steps silently no-op.
	if engagementModule != nil {
		ledgerPostingService.SetEngagementRepo(engagementModule.GetEngagementRepository())
		app.Logger.Info("  - Engagement repo wired into LedgerPostingService (commission-chain step 3)")
	}
	ledgerPostingService.SetOwnerRepo(ownerModule.GetOwnerRepository())
	app.Logger.Info("  - Owner repo wired into LedgerPostingService (commission-chain step 4)")

	// §14 — authored commission_rules take precedence (chain step 0) over the
	// owner/engagement defaults for imported payments. nil-safe.
	if cr := financialModule.GetCommissionResolver(); cr != nil {
		ledgerPostingService.SetCommissionResolver(cr)
		app.Logger.Info("  - Commission resolver wired into LedgerPostingService (commission-chain step 0)")
	}

	// P6c: wire real CommissionLookupService (chain step 1) backed by the historical
	// commission rate table populated by OwnerDisbursementImportProcessor (P6b).
	// Phase B: historical_commission_rates is GORM-free — pgx pool only (no db param).
	historicalCommissionRateRepo := financialRepos.NewHistoricalCommissionRateRepository(app.PilotPgxPool)
	commissionLookup := financialServices.NewCommissionLookupService(historicalCommissionRateRepo, app.Logger)
	ledgerPostingService.SetCommissionLookup(commissionLookup)
	app.Logger.Info("  - CommissionLookupService wired into LedgerPostingService (commission-chain step 1, P6c)")

	// P3 — i18n: wire tenant language resolver so ledger descriptions are localised.
	if tenantRepo != nil {
		ledgerPostingService.SetTenantLanguageResolver(newTenantLangResolverAdapter(tenantRepo))
		app.Logger.Info("  - Tenant language resolver wired into LedgerPostingService (P3 i18n)")
	}

	// P4.18 Wave 4 — wire the import pipeline into LedgerPostingService.
	// PostToLedger creates Transaction rows (with per-row idempotency keys); the
	// LedgerProjector materialises ledger entries asynchronously via the
	// outbox/NATS path. This is the only path.
	ledgerPostingService.WithAltBPipeline(
		financialModule.GetTransactionService(),
	)
	app.Logger.Info("  - LedgerPostingService import pipeline wired")

	m.importHandler.SetLedgerPostingService(ledgerPostingService)
	// Also wire into the orchestrator so it can auto-post at job completion
	// when skip_ledger=false rows are detected.
	m.orchestrator.SetLedgerPostingService(ledgerPostingService)

	// Bug B Phase 2 — wire the per-installment poster into the renter-payment
	// processor so each CSV row emits its own financial.transactions row with
	// the installment's actual amount/date/method (audit trail preserved
	// across installments of the same (lease, due_date)).
	renterPaymentProcessor.WithInstallmentPoster(ledgerPostingService)
	app.Logger.Info("  - Per-installment poster wired into RenterPaymentImportProcessor (Bug B Phase 2)")

	app.Logger.Info("Import HTTP handler created successfully (with ledger posting service)")

	// === Phase 8: Register HTTP Routes ===
	app.Logger.Info("Registering import routes...")

	// Get auth middleware
	authModule := app.ModuleRegistry.GetModule("Auth").(*AuthModule)
	authMiddleware := authModule.GetAuthMiddleware()

	// Register import routes
	v1 := app.Router.Group("/api/v1")
	imports := v1.Group("/imports")
	imports.Use(authMiddleware.RequireAuth())
	imports.Use(sharedMiddleware.TenantContextMiddleware())
	// Bulk import is an agency-staff operation. Enforce the (previously declared but
	// un-enforced) tenant:bulk_import permission so external personas — property
	// owners, renters, vendors — and non-import staff cannot create/run imports or
	// post to the ledger. Only agency_owner/agency_admin hold this by default;
	// platform_admin bypasses via *:*. See docs/proposals/agency/home-and-leasing/permission-matrix.md §5.
	imports.Use(authMiddleware.RequirePermission("tenant", "bulk_import"))
	{
		// Job management
		imports.POST("/jobs", m.importHandler.CreateImportJob)        // HTTP 202 - Create import job
		imports.GET("/jobs/:id", m.importHandler.GetImportJob)        // Get job status
		imports.GET("/jobs/:id/report", m.importHandler.GetJobReport) // Get job error report
		imports.GET("/jobs", m.importHandler.ListImportJobs)          // List jobs with filters
		imports.DELETE("/jobs/:id", m.importHandler.CancelImportJob)  // Cancel job

		// Templates
		imports.GET("/templates/:entity_type", m.importHandler.GetTemplate)               // Get specific template (JSON metadata)
		imports.GET("/templates/:entity_type/download", m.importHandler.DownloadTemplate) // Download CSV template file
		imports.GET("/templates", m.importHandler.ListTemplates)                          // List all templates

		// === Synchronous CSV Import (formerly only v2) ===
		// Provide v1 aliases for owners/property/renter import endpoints
		imports.POST("/owners-properties", m.ownersPropertiesHandlerV2.ImportOwnersAndProperties)
		imports.POST("/owners-renters", m.ownersPropertiesHandlerV2.ImportOwnersAndRenters)
		imports.POST("/owners", m.ownersPropertiesHandlerV2.ImportOwnersOnly)
		imports.POST("/migration", m.ownersPropertiesHandlerV2.ImportMigration)

		// Ledger posting (Phase B - selective posting of imported records).
		// Canonical: PATCH /jobs/:id { action: post-ledger | skip-ledger }.
		imports.PATCH("/jobs/:id", m.importHandler.PatchLedger)
		imports.GET("/jobs/:id/ledger-status", m.importHandler.GetLedgerStatus)
		// Legacy ledger action-verbs (post-ledger/skip-ledger) removed — long past
		// sunset (2026-10-01), zero live callers. Use PATCH /imports/jobs/:id { action }.
	}

	// === Platform-admin-only import administration ===
	// Tenant-wide pending-payment drain — Follow-Up #1 in
	// docs/proposals/architecture/ledger/event-driven-ledger-followups.md. Required
	// because the per-job auto-post hook silently skips orphaned pending rows
	// (failed posts, idempotent re-imports).
	//
	// Lives under /api/v1/imports (the domain namespace) rather than a
	// generic /admin path — admin gating is via SystemAdminOnlyMiddleware,
	// not URL. Mirrors the P5 pattern at /api/v1/outbox/replay-transactions-to-ledger.
	importAdminHandler := importHandlers.NewAdminHandler(ledgerPostingService)
	importsAdminGroup := v1.Group("/imports")
	importsAdminGroup.Use(authMiddleware.RequireAuth())
	importsAdminGroup.Use(sharedMiddleware.TenantContextMiddleware())
	importsAdminGroup.Use(sharedMiddleware.SystemAdminOnlyMiddleware())
	{
		importsAdminGroup.POST("/post-pending-payments", importAdminHandler.PostPendingPayments)
	}

	// === Scheduled pending-payment drain (#1-full) ===
	// Runs PostPendingForTenant for every tenant on a fixed cadence so the
	// agency-visible inconsistency window between rental.rent_payments and
	// the financial ledger is bounded to ≤ tickInterval. See proposal:
	//   docs/proposals/architecture/ledger/event-driven-ledger-followups.md (§4).
	go m.runPendingDrainLoop(app, ledgerPostingService, tenantRepo)

	// Removed v2 legacy aliases; all synchronous CSV imports now under /api/v1/imports

	app.Logger.Info("Import routes registered successfully")
	app.Logger.Info("  - POST /api/v1/imports/jobs (create import job - HTTP 202)")
	app.Logger.Info("  - GET /api/v1/imports/jobs/:id (get job status)")
	app.Logger.Info("  - GET /api/v1/imports/jobs (list jobs)")
	app.Logger.Info("  - DELETE /api/v1/imports/jobs/:id (cancel job)")
	app.Logger.Info("  - GET /api/v1/imports/templates/:entity_type (get template metadata)")
	app.Logger.Info("  - GET /api/v1/imports/templates/:entity_type/download (download CSV template)")
	app.Logger.Info("  - GET /api/v1/imports/templates (list templates)")
	app.Logger.Info("  - POST /api/v1/imports/owners-properties (owners + properties import)")
	app.Logger.Info("  - POST /api/v1/imports/owners-renters (owners + renter prospects import)")
	app.Logger.Info("  - POST /api/v1/imports/owners (owners-only import)")
	app.Logger.Info("  - POST /api/v1/imports/migration (controlled migration import)")
	app.Logger.Info("  - POST /api/v1/imports/jobs/:id/post-ledger (post imported records to ledger)")
	app.Logger.Info("  - PATCH /api/v1/imports/jobs/:id/skip-ledger (skip ledger posting for records)")
	app.Logger.Info("  - GET /api/v1/imports/jobs/:id/ledger-status (get ledger status summary)")

	// === Summary ===
	app.Logger.Info("Import module started successfully")
	app.Logger.Info("  - Repositories: 1 (importJob)")
	app.Logger.Info(fmt.Sprintf("  - Processors: %d (%v)", len(supportedTypes), supportedTypes))
	app.Logger.Info("  - Services: 3 (orchestrator, eventHandler, ledgerPostingService)")
	app.Logger.Info("  - Event Subscriptions: 3 (job_created, status_changed, completed)")
	app.Logger.Info("  - HTTP Routes: 14")

	return nil
}

// GetImportJobRepository returns the import job repository for use by other modules
func (m *ImportModule) GetImportJobRepository() *importRepos.PostgresImportJobRepository {
	return m.importJobRepo
}

// GetProcessorRegistry returns the processor registry
func (m *ImportModule) GetProcessorRegistry() *importServices.ImportProcessorRegistry {
	return m.registry
}

// GetOrchestrator returns the import orchestrator
func (m *ImportModule) GetOrchestrator() *importServices.ImportOrchestrator {
	return m.orchestrator
}

// GetEventHandler returns the event handler
func (m *ImportModule) GetEventHandler() *importApplication.ImportJobEventHandler {
	return m.eventHandler
}

// GetImportHandler returns the import HTTP handler
func (m *ImportModule) GetImportHandler() *importHandlers.ImportHandlerV2 {
	return m.importHandler
}

// realtimeHubAdapter adapts the realtime Hub to match the RealtimeNotifier interface
// This is needed because Hub methods expect *hub.Message while RealtimeNotifier expects interface{}
type realtimeHubAdapter struct {
	hub *realtimeHub.Hub
}

func (a *realtimeHubAdapter) BroadcastToTenant(tenantID domain.ID, message interface{}) {
	// Convert interface{} to *hub.Message if needed
	if msg, ok := message.(*realtimeHub.Message); ok {
		a.hub.BroadcastToTenant(tenantID, msg)
	}
}

func (a *realtimeHubAdapter) BroadcastToUser(tenantID, userID domain.ID, message interface{}) {
	// Convert interface{} to *hub.Message if needed
	if msg, ok := message.(*realtimeHub.Message); ok {
		a.hub.BroadcastToUser(tenantID, userID, msg)
	}
}

// fileServiceAdapter adapts the Files module's FileService to match the import module's FileService interface
type fileServiceAdapter struct {
	fileService *filesServices.FileService
	// encryptor encrypts import files at rest (#504). When nil, files are stored
	// as-is (legacy). Stored blobs are self-describing: a magic prefix + a
	// length-prefixed JSON metadata header (IV/key version) + ciphertext, so
	// GetFileReader can decrypt without a separate metadata store, and legacy
	// plaintext files (no magic) are returned untouched.
	encryptor *encryption.DocumentEncryptor
}

// The at-rest encryption helpers (importEncHeaderMagic, encryptContent,
// decryptReader) live in import_file_encryption.go (same package) — split out to
// keep this file under the WS-C size ratchet.

// newFileServiceAdapter creates a new file service adapter. encryptor is optional
// (nil → files stored unencrypted, legacy behaviour).
func newFileServiceAdapter(fileService *filesServices.FileService, encryptor *encryption.DocumentEncryptor) *fileServiceAdapter {
	return &fileServiceAdapter{
		fileService: fileService,
		encryptor:   encryptor,
	}
}

// SaveUploadedFile adapts UploadFile to SaveUploadedFile
func (a *fileServiceAdapter) SaveUploadedFile(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID) (string, error) {
	// Calculate file size by reading into memory
	content, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("failed to read file content: %w", err)
	}

	// Encrypt at rest (#504) — sensitive import data. No-op when no encryptor.
	content, err = a.encryptContent(ctx, content)
	if err != nil {
		return "", err
	}

	fileSize := int64(len(content))

	// Upload using the real FileService
	uploadReq := filesServices.UploadFileRequest{
		FileName:     fileName,
		Content:      bytes.NewReader(content),
		ContentType:  contentType,
		FileSize:     fileSize,
		Category:     filesDomain.FileCategoryOther, // Use other category for CSV imports
		UploadedBy:   tenantID,                      // Use tenantID as uploader for now
		TenantID:     tenantID,
		IsPublic:     false,
		ProcessImage: false,
	}

	response, err := a.fileService.UploadFile(ctx, uploadReq)
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	// Return the file ID (we'll use it to retrieve the file later)
	return response.File.ID.String(), nil
}

// SaveUploadedFileWithEntity adapts UploadFile with entity metadata (entity type, entity ID, category)
func (a *fileServiceAdapter) SaveUploadedFileWithEntity(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID, entityType string, entityID domain.ID, category filesDomain.FileCategory) (string, error) {
	// Calculate file size by reading into memory
	content, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("failed to read file content: %w", err)
	}

	// Encrypt at rest (#504) — sensitive import data. No-op when no encryptor.
	content, err = a.encryptContent(ctx, content)
	if err != nil {
		return "", err
	}

	fileSize := int64(len(content))

	// Upload using the real FileService with entity metadata
	uploadReq := filesServices.UploadFileRequest{
		FileName:     fileName,
		Content:      bytes.NewReader(content),
		ContentType:  contentType,
		FileSize:     fileSize,
		Category:     category,
		EntityType:   entityType,
		EntityID:     &entityID,
		UploadedBy:   tenantID,
		TenantID:     tenantID,
		IsPublic:     false,
		ProcessImage: false,
	}

	response, err := a.fileService.UploadFile(ctx, uploadReq)
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	return response.File.ID.String(), nil
}

// GetFileReader adapts DownloadFile to GetFileReader (using file ID)
func (a *fileServiceAdapter) GetFileReader(ctx context.Context, fileURL string) (io.ReadCloser, error) {
	// Extract file ID from the URL/path
	fileID, err := a.extractFileIDFromURL(fileURL)
	if err != nil {
		return nil, fmt.Errorf("failed to extract file ID from URL: %w", err)
	}

	// Download the file using the FileService
	reader, err := a.fileService.DownloadFile(ctx, fileID)
	if err != nil {
		return nil, fmt.Errorf("failed to download file: %w", err)
	}

	// Decrypt if the blob is an encrypted import (magic prefix); legacy plaintext
	// passes through unchanged (#504).
	return a.decryptReader(ctx, reader)
}

// extractFileIDFromURL extracts file ID from storage path/URL
func (a *fileServiceAdapter) extractFileIDFromURL(fileURL string) (domain.ID, error) {
	// Since we're storing the file ID directly as the "URL", try to parse it directly
	if id, err := domain.ParseID(fileURL); err == nil {
		return id, nil
	}

	// If it's a path-like string, extract the last part
	parts := strings.Split(fileURL, "/")
	if len(parts) > 0 {
		lastPart := parts[len(parts)-1]
		// Try to parse as UUID
		if id, err := domain.ParseID(lastPart); err == nil {
			return id, nil
		}
	}

	return domain.ID{}, fmt.Errorf("unable to extract file ID from URL: %s", fileURL)
}

// runPendingDrainLoop runs LedgerPostingService.RunPendingDrainOnce on a
// fixed cadence (pendingDrainTickInterval), iterating every tenant and
// draining payments stuck at ledger_status='pending'. Implements
// Follow-Up #1-full from
// docs/proposals/architecture/ledger/event-driven-ledger-followups.md.
//
// The loop runs until the process exits — there's no graceful-shutdown
// channel today; the work is idempotent and short-lived per tick, so an
// abrupt kill mid-tick simply means the next tick reprocesses the same
// rows (the LedgerStatus guard skips already-posted ones).
func (m *ImportModule) runPendingDrainLoop(app *bootstrap.Application,
	svc *importServices.LedgerPostingService,
	tenantRepo *tenantRepos.SqlcTenantRepository) {

	// Skip the very first tick at startup so the loop doesn't compete with
	// app initialization (migrations, event-bus warmup, etc.). The first
	// drain runs after one full interval has elapsed.
	ticker := time.NewTicker(pendingDrainTickInterval)
	defer ticker.Stop()

	sysUserID, err := domain.ParseID(domain.SystemUserID)
	if err != nil {
		app.Logger.Error("Pending-drain loop: failed to parse SystemUserID, loop will not start",
			domain.Field{Key: "error", Value: err.Error()})
		return
	}

	lister := pendingDrainLister(func(ctx context.Context) ([]domain.ID, error) {
		// Cap at 1000 tenants per tick — sufficient for the foreseeable
		// future; revisit if the platform ever scales beyond that.
		tenants, _, listErr := tenantRepo.FindAll(ctx, 1000, 0)
		if listErr != nil {
			return nil, listErr
		}
		ids := make([]domain.ID, 0, len(tenants))
		for _, t := range tenants {
			ids = append(ids, t.ID)
		}
		return ids, nil
	})

	app.Logger.Info("Pending-payment drain loop started",
		domain.Field{Key: "interval", Value: pendingDrainTickInterval.String()})

	for range ticker.C {
		// Each tick gets its own short-lived context so a hung tenant
		// can't stall the loop indefinitely. 5 minutes is generous —
		// a healthy tenant drain is sub-second.
		tickCtx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		svc.RunPendingDrainOnce(tickCtx, lister, sysUserID, app.Logger)
		cancel()
	}
}
