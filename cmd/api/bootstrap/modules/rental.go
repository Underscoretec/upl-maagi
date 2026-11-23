package modules

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"maagi/cmd/api/bootstrap"
	auditservice "maagi/internal/modules/audit/application/services"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	financialServices "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	propertyServices "maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalEventHandlers "maagi/internal/modules/rental/application/handlers"
	rentalInterfaces "maagi/internal/modules/rental/application/interfaces"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	rentalAdapters "maagi/internal/modules/rental/infrastructure/adapters"
	rentalAudit "maagi/internal/modules/rental/infrastructure/audit"
	rentalEncryption "maagi/internal/modules/rental/infrastructure/encryption"
	rentalEvents "maagi/internal/modules/rental/infrastructure/events"
	rentalRepos "maagi/internal/modules/rental/infrastructure/repositories"
	rentalHandlers "maagi/internal/modules/rental/presentation/handlers"
	rentalRoutes "maagi/internal/modules/rental/presentation/routes"
	reportingServices "maagi/internal/modules/reporting/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
	tenantInfra "maagi/internal/modules/tenant/infrastructure"
	sharedServices "maagi/internal/shared/application/services"
	sharedConfig "maagi/internal/shared/config"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/encryption"
	sharedEvents "maagi/internal/shared/infrastructure/events"
	"maagi/internal/shared/infrastructure/logger"
	sharedInfraRepos "maagi/internal/shared/infrastructure/repositories"
	"maagi/internal/shared/presentation"
	sharedRepos "maagi/internal/shared/repositories"
)

// RentalModule handles rental/lease management initialization
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Initialize rental repositories (renter profile, prospect, vetting, activation)
// - Create rental services (renter profile, prospect, vetting, activation services)
// - Manage rental-related event handlers
// LeaseEffectiveProfileResolverName is the ServiceRegistry key for the shared C3.5-safe full-ladder
// payment-profile resolver (L0→L1→L2→L3). The Import + Owner modules fetch it to resolve lease cadence
// through the whole ladder instead of short-circuiting to L0+L3.
const LeaseEffectiveProfileResolverName = "rental.leaseEffectiveProfileResolver"

type RentalModule struct {
	// Repositories
	rentalRepo           rentalDomain.RentalRepository
	renterProfileRepo    rentalDomain.RenterProfileRepository
	prospectRepo         rentalDomain.ProspectRepository
	vettingWorkflowRepo  rentalDomain.VettingWorkflowRepository
	renterActivationRepo rentalDomain.RenterActivationRepository

	// Services
	renterProfileService *rentalServices.RenterProfileService
	leaseService         *rentalServices.LeaseService
	paymentService       *rentalServices.PaymentService
	prospectService      *rentalServices.ProspectService

	vettingWorkflowService     *rentalServices.VettingWorkflowService
	renterActivationService    *rentalServices.RenterActivationService
	documentService            *rentalServices.DocumentService // For lease document generation
	renterSensitiveDataService *rentalServices.RenterSensitiveDataService
	reminderService            *rentalServices.ReminderService
	// Design A: leaseFirstPaymentService + leaseFirstPaymentRepo removed.
	// First-payment rows are created inline in CreateLease via the existing
	// RentPaymentRepository; the activation gate queries the same repo
	// (see LeaseService.activateLeaseWithGate).

	// Infrastructure Services (encryption)
	fieldEncryptor          *encryption.FieldEncryptor
	renterEncryptionService *rentalEncryption.RenterEncryptionService
	renterSensitiveAuditor  *rentalAudit.RenterSensitiveDataAuditor

	// Logger for cross-module initialization
	domainLogger       sharedDomain.Logger
	fileStorageService sharedDomain.FileStorageService

	// Handlers (created during RegisterRoutes)
	leaseHandler          interface{}
	paymentHandler        interface{}
	renterProfileHandler  interface{}
	renterIdentityHandler interface{}
	prospectHandler       interface{}

	renterInvitationService rentalServices.RenterInvitationService // exposed for the unified invitation facade
}

// NewRentalModule creates a new rental module
func NewRentalModule() *RentalModule {
	return &RentalModule{}
}

// Name returns the module name for logging
func (m *RentalModule) Name() string {
	return "Rental"
}

// Startup initializes the rental module with all dependencies
//
// Initialization flow:
// 1. Create repositories (rental, renter profile)
// 2. Register repositories in RepositoryRegistry
// 3. Create services (renter profile service)
// 4. Register services in ServiceRegistry
func (m *RentalModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Rental module...")

	// === Phase 1: Initialize Repositories ===
	app.Logger.Info("Initializing rental repositories...")

	// C3.3 reader cutover: lease reads surface L3 PaymentProfile overrides from
	// the centralized store (config.entity_configs); the leases.settings column
	// remains the fallback until C3.5 drops it.
	m.rentalRepo = rentalRepos.NewRentalRepositoryWithStoreHydration(app.PilotPgxPool)
	m.renterProfileRepo = rentalRepos.NewRenterProfileRepository(app.PilotPgxPool)
	m.prospectRepo = rentalRepos.NewProspectRepository(app.PilotPgxPool, app.OutboxStore)
	m.vettingWorkflowRepo = rentalRepos.NewVettingWorkflowRepository(app.PilotPgxPool, app.OutboxStore)
	m.renterActivationRepo = rentalRepos.NewRenterActivationRepository(app.PilotPgxPool, app.OutboxStore)

	// Register repositories in registry for cross-module access
	app.RepositoryRegistry.MustRegister("rental.rental", m.rentalRepo)
	app.RepositoryRegistry.MustRegister("rental.renterProfile", m.renterProfileRepo)
	app.RepositoryRegistry.MustRegister("rental.prospect", m.prospectRepo)
	app.RepositoryRegistry.MustRegister("rental.vettingWorkflow", m.vettingWorkflowRepo)
	app.RepositoryRegistry.MustRegister("rental.renterActivation", m.renterActivationRepo)

	app.Logger.Info("Rental repositories registered successfully (5 repositories)")

	// === Phase 1b: Initialize Encryption Infrastructure ===
	app.Logger.Info("Initializing renter encryption infrastructure...")

	// Create domain logger
	domainLogger, err := logger.NewDomainLogger("info", "development")
	if err != nil {
		return fmt.Errorf("failed to create domain logger: %w", err)
	}
	m.domainLogger = domainLogger

	// Check if encryption is enabled (can be disabled for development)
	encryptionEnabled := os.Getenv("SENSITIVE_DATA_ENCRYPTION_ENABLED") != "false"

	if encryptionEnabled {
		// Initialize key provider with Vault fallback support
		// Uses Vault if USE_VAULT_ENCRYPTION=true and Vault is configured, otherwise falls back to local
		keyProvider, keyErr := encryption.NewKeyProviderWithFallback()
		if keyErr != nil {
			app.Logger.Warn("Failed to initialize encryption key provider, renter sensitive data encryption disabled",
				sharedDomain.Field{Key: "error", Value: keyErr.Error()})
		} else {
			// Create field encryptor
			m.fieldEncryptor = encryption.NewFieldEncryptor(keyProvider)
			app.Logger.Info("Renter field encryptor initialized successfully",
				sharedDomain.Field{Key: "provider_type", Value: fmt.Sprintf("%T", keyProvider)})

			// Create renter encryption service
			m.renterEncryptionService = rentalEncryption.NewRenterEncryptionService(m.fieldEncryptor, domainLogger)
			app.Logger.Info("Renter encryption service initialized")
		}
	} else {
		app.Logger.Info("Renter sensitive data encryption disabled by configuration")
	}

	// === Phase 2: Initialize Services ===
	app.Logger.Info("Initializing rental services...")

	// Get KPI tracker service from reporting module
	reportingModule := app.ModuleRegistry.GetModule("Reporting").(*ReportingModule)
	kpiTracker := reportingModule.GetKPITrackerService()

	// Get Documents Module service for PDF generation
	documentsModule := app.ModuleRegistry.GetModule("Documents").(*DocumentsModule)
	documentGenerationService := documentsModule.GetDocumentGenerationService()

	// Get file storage service from Files module
	filesModule := app.ModuleRegistry.GetModule("Files")
	if filesModule != nil {
		type FilesModuleInterface interface {
			GetStorageService() sharedDomain.FileStorageService
		}
		if filesModuleTyped, ok := filesModule.(FilesModuleInterface); ok {
			m.fileStorageService = filesModuleTyped.GetStorageService()
		}
	}

	// Get tenant repository from the TenantModule for renter profile service
	tenantModule := app.ModuleRegistry.GetModule("Tenant").(*TenantModule)
	tenantRepo := tenantModule.GetTenantRepository()

	// Create renter profile service (used by bulk import and gRPC)
	m.renterProfileService = rentalServices.NewRenterProfileService(m.renterProfileRepo, tenantRepo)

	// Create renter code service and wire it into the profile service
	renterCodeService := rentalServices.NewRenterCodeService(m.renterProfileRepo)
	m.renterProfileService.SetRenterCodeService(renterCodeService)

	// Wire the renter-list enrichment repository (active_lease/outstanding_balance/
	// summary on GET /api/v1/renters). Optional/nil-safe by design.
	m.renterProfileService.SetListEnrichmentRepository(rentalRepos.NewRenterListEnrichmentRepository(app.PilotPgxPool))

	// Subscription-plan renter quota (S3b.3). EntitlementModule (Priority 1) is up
	// before this module, so the service resolves here. Nil-safe if unavailable.
	if entMod, ok := app.ModuleRegistry.GetModule("Entitlement").(*EntitlementModule); ok && entMod.GetEntitlementService() != nil {
		m.renterProfileService.SetQuotaChecker(NewEntitlementQuotaAdapter(entMod.GetEntitlementService()))
		app.Logger.Info("Renter quota enforcement wired to EntitlementService")
	}

	// Get unit repository from Property module for lease-unit status sync
	propertyModule := app.ModuleRegistry.GetModule("Property").(*PropertyModule)
	unitRepo := propertyModule.GetUnitRepository()

	// Create lease service with KPI tracking and unit repository
	// Using NewLeaseServiceFull to enable unit status updates when leases are created/terminated
	m.leaseService = rentalServices.NewLeaseServiceFull(
		m.rentalRepo.Leases(),
		m.rentalRepo.RentPayments(),
		m.rentalRepo.RenterProfiles(),
		unitRepo, // Unit repository for status updates
		nil,      // documentService - TODO: Initialize Documents Module service
		nil,      // eventPublisher - can be added later
		kpiTracker.(*reportingServices.KPITrackerService),
	)

	// Optional: include tenant-billable maintenance charges in invoice previews.
	maintenanceModuleAny := app.ModuleRegistry.GetModule("Maintenance")
	if maintenanceModuleAny != nil {
		if maintenanceModule, ok := maintenanceModuleAny.(*MaintenanceModule); ok {
			m.leaseService.WithMaintenanceRequestRepository(maintenanceModule.GetMaintenanceRequestRepository())
		}
	}

	// Wire property repository for property status recalculation on lease creation
	propertyRepo := propertyModule.GetPropertyRepository()
	m.leaseService.WithPropertyRepository(propertyRepo)

	// Wire engagement status checker so CreateLease validates that an active rental engagement exists
	engagementModuleAny := app.ModuleRegistry.GetModule("Engagement")
	if engagementModuleAny != nil {
		if engagementModule, ok := engagementModuleAny.(*EngagementModule); ok {
			engagementAdapter := rentalAdapters.NewEngagementStatusAdapter(engagementModule.GetEngagementRepository())
			m.leaseService.WithEngagementChecker(engagementAdapter)
		}
	}

	// Wire the per-tenant lease numbering scheme. Without this, every CreateLease
	// call (UI and import) silently falls back to DefaultLeaseNumberingScheme()
	// (LSE- prefix) and ignores any active scheme saved by the tenant.
	leaseNumberingRepo := rentalRepos.NewLeaseNumberingRepository(app.PilotPgxPool)
	leaseNumberGenerator := rentalDomain.NewTemplateLeaseNumberGenerator(leaseNumberingRepo)
	m.leaseService.WithLeaseNumbering(leaseNumberingRepo, leaseNumberGenerator)

	// Design A: wire the payment-cadence resolver. The first-payment row is
	// created inline in LeaseService.CreateLease via the existing rent
	// payment repo; the activation gate also uses the rent payment repo
	// (see LeaseService.activateLeaseWithGate). No standalone first-payment
	// service / repo / adapter / handler needed.
	leaseSettingsResolver := rentalServices.NewLeaseSettingsResolver()
	m.leaseService.WithLeaseSettingsResolver(leaseSettingsResolver)

	// CFG.1c: L0 payment-profile default from config.platform_configs (admin-editable)
	// else the Go constructor. Nil-safe — unset keeps DefaultPaymentProfile().
	if p, err := bootstrap.GetService[*customizations.PlatformConfigProvider](app, PlatformConfigProviderName); err == nil && p != nil {
		m.leaseService.SetL0Provider(p)
	}

	// C3.2: sync a lease's payment-profile override to the centralized L3 entity store on create/edit
	// (dual-write; only overridden leases). Registered by the entitlement module (before rental).
	if w, ok := bootstrap.GetTyped[customizations.EntityConfigWriter](app.ServiceRegistry, EntityConfigStoreName); ok {
		m.leaseService.WithEntityConfigWriter(w)
		// C3.2b in-tx hardening: run the lease persist + this override sync atomically (one tenant tx),
		// so a failed sync during bulk import rolls the lease back instead of losing a cadence override
		// once leases.settings is dropped (C3.5). Same pilot pool as the lease repo → they enlist together.
		m.leaseService.WithTxManager(database.NewPgxTxManager(app.PilotPgxPool))
	}

	// Create-lease commission override (Deliverable A): persist the wizard's
	// per-lease commission as a lease-scope commission_rules row. nil-safe.
	if app.PilotPgxPool != nil {
		commissionRuleSvc := financialServices.NewCommissionRuleService(
			financialRepos.NewCommissionRuleRepository(app.PilotPgxPool), nil)
		m.leaseService.WithLeaseCommissionWriter(leaseCommissionOverrideAdapter{svc: commissionRuleSvc})
	}

	// CFG.6: register the billing.payment_schedule struct-prefix validator for the platform-admin L0
	// write path. payment_schedule is overridden as a whole PaymentProfile at its prefix key (how
	// ResolveL0 reads it), and its default-of-record lives here in rental — so rental validates it.
	if v, ok := bootstrap.GetTyped[*customizations.PlatformOverrideValidators](app.ServiceRegistry, PlatformOverrideValidatorsName); ok && v != nil {
		v.Register("billing.payment_schedule", func(raw json.RawMessage) error {
			var pp rentalDomain.PaymentProfile
			if err := json.Unmarshal(raw, &pp); err != nil {
				return fmt.Errorf("invalid payment_schedule: %w", err)
			}
			return pp.Validate()
		})
	}

	// Phase 7 (lease-activation-flow design §9) — wire the tenant fee-catalog
	// resolver so first-payment fee codes resolve to real amounts + locale-aware
	// labels instead of the zero-amount stub. Registered by the Tenant module
	// (priority 0, starts before Rental); absence is non-fatal (fee codes fall
	// back to the stub, matching pre-Phase-7 behaviour) — mirrors the same
	// "tenant.feeCatalogResolver" lookup financial's First Invoice wiring does.
	if fcr, ok := bootstrap.GetTyped[feeCatalogResolverPort](app.ServiceRegistry, "tenant.feeCatalogResolver"); ok {
		m.leaseService.WithFeeCatalogReader(feeCatalogReaderAdapter{resolver: fcr})
	} else {
		app.Logger.Warn("tenant.feeCatalogResolver unavailable — first-payment fee codes will not resolve to real amounts")
	}
	// IF-11 G8/G6 — invoice-mode monthly-invoice preview reads arrears from
	// invoices; per-lease payment summary reads its figures from invoices.
	if rawInv := app.RepositoryRegistry.Get("financial.invoice"); rawInv != nil {
		if concreteInv, ok := rawInv.(*financialRepos.InvoiceRepository); ok {
			m.leaseService.WithInvoiceArrearsReader(invoiceArrearsReaderAdapter{repo: concreteInv})
			m.leaseService.WithInvoiceFiguresReader(leaseInvoiceFiguresAdapter{repo: concreteInv})
			m.leaseService.WithInvoiceSummaryReader(leaseInvoiceSummaryAdapter{repo: concreteInv})
			// Phase 9 (lease-activation-flow design §9) — invoice-mode activation
			// gate + sub-state now check the first invoice's settlement here
			// instead of silently opening (see activateLeaseWithGate).
			m.leaseService.WithFirstInvoiceStatusReader(firstInvoiceStatusReaderAdapter{repo: concreteInv})
			// Phase 10 prep — GetLease's `initial_obligation` breakdown for
			// invoice-mode leases, sourced from the first invoice's line items.
			m.leaseService.WithInitialObligationInvoiceReader(initialObligationInvoiceReaderAdapter{repo: concreteInv})
		}
	}
	// Wire tenantRepo into leaseService so resolvePaymentProfile can read tenant
	// lease defaults (GetLeaseDefaults). The same tenantRepo is used above for
	// renterProfileService and the reminder service.
	m.leaseService.SetTenantRepo(tenantRepo)

	// G5 — wire the L1 country-pack payment-profile reader so the recurring
	// schedule resolves the platform-admin country default before the tenant
	// override (full L0→L1→L2→L3, matching the first-invoice path). Registered
	// by the Tenant module (priority 0, before Rental); absence is non-fatal —
	// resolution falls through to L0→L2→L3 (prior behaviour).
	if cpr, ok := bootstrap.GetTyped[paymentProfileReader](app.ServiceRegistry, "tenant.countryPackReader"); ok {
		m.leaseService.WithCountryPackProfiles(cpr)
	} else {
		app.Logger.Warn("tenant.countryPackReader unavailable — recurring-schedule payment profile will not consult the country pack (L1)")
	}

	// C3.5-safe full-ladder resolver, shared by the schedule/payment/import/owner consumers that used to
	// short-circuit the ladder (nil L1/L2, relying on lease.Settings being tenant-baked). Wired with the
	// same L0/L1/L2 readers as leaseService. Registered so the Import + Owner modules reuse identical
	// wiring. (Behaviour-neutral today — lease.Settings wins at L3; it only changes the default-matching
	// lease case once leases.settings is dropped at C3.5.)
	effProfileResolver := rentalServices.NewLeaseEffectiveProfileResolver(leaseSettingsResolver).
		WithTenantDefaults(tenantRepo)
	if p, err := bootstrap.GetService[*customizations.PlatformConfigProvider](app, PlatformConfigProviderName); err == nil && p != nil {
		effProfileResolver.WithL0Provider(p)
	}
	if cpr, ok := bootstrap.GetTyped[paymentProfileReader](app.ServiceRegistry, "tenant.countryPackReader"); ok {
		effProfileResolver.WithCountryPackProfiles(cpr)
	}
	app.ServiceRegistry.MustRegister(LeaseEffectiveProfileResolverName, effProfileResolver)

	// IF-11 — wire the financial renter-account ensurer so
	// action=convert_to_invoice_billing can create the account without a first
	// invoice. Financial (priority 10) starts before Rental (11), so the service
	// is registered by now; absence is non-fatal (convert flips the lease only).
	if raSvc, ok := bootstrap.GetTyped[*financialServices.RenterAccountService](app.ServiceRegistry, "financial.renterAccountService"); ok {
		m.leaseService.SetInvoiceAccountEnsurer(renterAccountEnsurerAdapter{svc: raSvc})
	} else {
		app.Logger.Warn("financial.renterAccountService unavailable — convert_to_invoice_billing will flip the lease but not ensure a renter account")
	}

	// P4 — wire the opening-balance seeder so a convert carrying real arrears
	// seeds one carried-forward invoice. Absence is non-fatal (convert just
	// won't seed an opening balance).
	if obGen, ok := bootstrap.GetTyped[*financialServices.OpeningBalanceGenerator](app.ServiceRegistry, "financial.openingBalanceGenerator"); ok {
		m.leaseService.SetOpeningBalanceSeeder(openingBalanceSeederAdapter{gen: obGen})
	}

	// Create payment service. Phase 3 — wire period-label rendering,
	// lease settings resolver, and the schedule-generator bootstrapper so
	// GET /rental/leases/:id/payments enriches each row with locale-aware
	// period labels, late_after, and so overpayment apply-to-next can
	// materialise missing recurring rows. Without these, the response
	// stops at period_index without the FE-visible period block.
	periodLabel := rentalServices.NewPeriodLabelService()
	scheduleBootstrapper := rentalServices.WireBootstrapperEffResolver(
		rentalServices.NewScheduleGeneratorBootstrapper(
			m.rentalRepo.RentPayments(),
			leaseSettingsResolver,
		),
		effProfileResolver,
	)
	m.paymentService = rentalServices.NewPaymentService(
		m.rentalRepo.RentPayments(),
		m.rentalRepo.Leases(),
	).
		WithPeriodLabel(periodLabel).
		WithLeaseSettingsResolver(leaseSettingsResolver).
		WithEffectiveProfileResolver(effProfileResolver).
		WithBootstrapper(scheduleBootstrapper)

	// IF-11 G3 — the agency financial summary adds invoice-mode leases' rent
	// totals (rent_payments covers only schedule-mode leases). Wired to the
	// financial invoice repo's tenant-wide invoice-mode-only totals.
	if rawInv := app.RepositoryRegistry.Get("financial.invoice"); rawInv != nil {
		if concreteInv, ok := rawInv.(*financialRepos.InvoiceRepository); ok {
			m.paymentService.WithInvoiceModeFinancials(invoiceModeFinancialsAdapter{repo: concreteInv})
			// IF-11 G5 — the agency per-lease payment list sources invoice-mode
			// leases' rows from invoices (they have no rent_payments).
			leasePaymentsAdapter := invoiceLeasePaymentsAdapter{
				repo:      concreteInv,
				allocRepo: financialRepos.NewPaymentAllocationRepository(app.PilotPgxPool),
			}
			// Universal clearance: surface staged (pending-clearance) cheque/bank
			// payments on invoice-mode rows via the financial payment repo.
			if rawPay := app.RepositoryRegistry.Get("financial.payment"); rawPay != nil {
				if payRepo, ok := rawPay.(*financialRepos.PaymentRepository); ok {
					leasePaymentsAdapter.pendingPayments = payRepo
				}
			}
			m.paymentService.WithInvoiceLeasePayments(leasePaymentsAdapter)
			// IF-11 G5b — the agency tenant-wide payment lists source from
			// invoices when the tenant has no schedule-mode leases (re-import).
			m.paymentService.WithInvoiceTenantPayments(invoiceTenantPaymentsAdapter{repo: concreteInv})
		}
	}

	// Wire outbox store for transactional event publishing (preferred)
	if app.OutboxStore != nil {
		m.paymentService.SetPaymentTxWriter(rentalRepos.NewPaymentTxWriter(app.PilotPgxPool, m.rentalRepo.RentPayments(), app.OutboxStore))
		// Same wiring for leaseService so ActivateLease can publish
		// LeaseActivatedEvent atomically with the lease/unit state update.
		// Required for the Temporal pilot's Workflow Starter Consumer to
		// observe activation, and for the existing PortalInviteEventHandler
		// + RenterStatusEventHandler to fire (they were wired but never
		// received the event before this).
		m.leaseService.SetOutboxStore(app.OutboxStore, rentalRepos.NewLeaseActivationTxWriter(app.PilotPgxPool, m.rentalRepo.Leases(), app.OutboxStore))
	}

	// Wire event bus as fallback for payment event publishing
	if app.EventSystem != nil {
		m.paymentService.SetEventBus(app.EventSystem.GetEventBus())
	}

	// Wire user lookup for payment audit trail (resolves user IDs to display names)
	if userRepo, ok := bootstrap.GetTypedRepo[sharedRepos.UserRepository](app.RepositoryRegistry, "user.user"); ok {
		m.paymentService.SetUserLookup(rentalAdapters.NewUserLookupAdapter(userRepo))
	}

	// Wave 2 — wire the payment-method catalog + feature flags so ProcessPayment
	// can route async methods (cheque, bank transfer, bank deposit) to the
	// pending-clearance path when the async_payment_clearance_enabled flag is on.
	// Without these wires, asyncClearanceActive() returns false and every payment
	// goes straight to cleared — the pre-Wave-2 behaviour.
	if catalog, err := financialServices.NewPaymentMethodCatalog(); err == nil {
		m.paymentService.SetMethodCatalog(catalog)
	} else {
		fmt.Printf("WARN: payment method catalog load failed (%v) — async clearance will be disabled\n", err)
	}
	m.paymentService.SetFeatureFlags(sharedConfig.GetGlobalFlags())

	// Per-transition event log (drives the timeline drawer). Missing wiring
	// degrades to row-derived events; not fatal.
	m.paymentService.SetEventLog(rentalRepos.NewRentPaymentEventRepository(app.PilotPgxPool))

	// Create vetting workflow service (used by prospect workflow)
	m.vettingWorkflowService = rentalServices.NewVettingWorkflowService(
		m.vettingWorkflowRepo,
		m.prospectRepo,
	)

	// Create renter activation service (used by prospect-to-renter conversion)
	// TODO: Wire up notification sender for renter activation emails
	m.renterActivationService = rentalServices.NewRenterActivationService(
		m.renterActivationRepo,
		m.renterProfileRepo,
		nil, // NotificationSender - to be wired up later
	)

	// Create workflow config service for configurable workflows
	workflowDefRepo := sharedInfraRepos.NewPostgresWorkflowDefinitionRepository(app.PilotPgxPool)
	regulatoryProfileRepo := sharedInfraRepos.NewCountryProfileRepository(app.PilotPgxPool)
	tenantWorkflowProvider := tenantInfra.NewTenantWorkflowSettingsProvider(app.PilotPgxPool)
	workflowConfigService := sharedServices.NewWorkflowConfigService(
		workflowDefRepo,
		regulatoryProfileRepo,
		tenantWorkflowProvider,
	)

	// Wire workflow config service for config-driven lease transitions
	m.leaseService.WithWorkflowConfigService(workflowConfigService)

	// Create prospect service (coordinating service for prospect lifecycle)
	m.prospectService = rentalServices.NewProspectService(
		m.prospectRepo,
		m.vettingWorkflowRepo,
		m.renterProfileRepo,
		workflowConfigService,
	)

	// Create document service for lease document generation (with Documents Module integration)
	m.documentService = rentalServices.NewDocumentService(
		m.rentalRepo.Leases(),     // LeaseRepository
		m.renterProfileRepo,       // RenterProfileRepository
		m.fileStorageService,      // FileStorageService (from Files module)
		documentGenerationService, // DocumentGenerationService (Documents Module)
		app.Logger,                // Logger
	)

	// Register services
	app.ServiceRegistry.MustRegister("rental.renterProfileService", m.renterProfileService)
	app.ServiceRegistry.MustRegister("rental.leaseService", m.leaseService)
	app.ServiceRegistry.MustRegister("rental.paymentService", m.paymentService)
	app.ServiceRegistry.MustRegister("rental.prospectService", m.prospectService)
	m.prospectService.SetLeaseService(m.leaseService)
	m.prospectService.SetUnitRepo(unitRepo)
	app.ServiceRegistry.MustRegister("rental.vettingWorkflowService", m.vettingWorkflowService)
	app.ServiceRegistry.MustRegister("rental.renterActivationService", m.renterActivationService)
	app.ServiceRegistry.MustRegister("rental.documentService", m.documentService)

	// Create reminder service for manual and scheduled reminder processing
	m.reminderService = rentalServices.NewReminderService(
		m.rentalRepo.Leases(),
		m.rentalRepo.RentPayments(),
		m.renterProfileRepo,
		tenantRepo,
		nil, // NotificationService — wired later if available
		nil, // EmailService — wired later if available
		nil, // EventBus — wired later if available
		domainLogger,
		rentalServices.ReminderConfig{},
	)
	// IF-11 G7 — invoice-mode leases get rent-due + overdue reminders driven by
	// invoices (they have no rent_payments).
	if rawInv := app.RepositoryRegistry.Get("financial.invoice"); rawInv != nil {
		if concreteInv, ok := rawInv.(*financialRepos.InvoiceRepository); ok {
			m.reminderService.WithDueInvoicesReader(dueInvoicesReaderAdapter{repo: concreteInv})
		}
	}
	app.ServiceRegistry.MustRegister("rental.reminderService", m.reminderService)

	// The Temporal module's lease activation worker + Workflow Starter Consumer
	// resolve the rent-payment repository via this key. Without this
	// registration the Temporal bootstrap takes the defensive "registry
	// missing" path and only the heartbeat worker starts — silently
	// skipping the lease activation worker, payment cycle worker,
	// statement worker, and statement Schedule reconciler.
	app.ServiceRegistry.MustRegister("rental.paymentRepository", m.rentalRepo.RentPayments())

	app.Logger.Info("Rental services registered successfully (9 services)")

	// === Phase 3: HTTP Routes ===
	// NOTE: HTTP routes will be registered via RegisterRoutes() method

	// === Phase 4: Event Handlers (Placeholder) ===
	// NOTE: Event handler registration will be added in Phase 2.2
	// Rental module may publish domain events for:
	// - LeaseCreated
	// - LeaseTerminated
	// - RenterProfileCreated

	// Proforma expiry sweep (River; started by main.go's startSchedulers after every module's Startup).
	if err := m.wireProformaExpiry(app); err != nil {
		return fmt.Errorf("proforma expiry sweep: %w", err)
	}

	app.Logger.Info("Rental module started successfully")
	app.Logger.Info(fmt.Sprintf("  - Repositories: 5 (rental, renterProfile, prospect, vettingWorkflow, renterActivation)"))
	app.Logger.Info(fmt.Sprintf("  - Services: 6 (renterProfile, lease, payment, prospect, vettingWorkflow, renterActivation)"))

	return nil
}

// GetRentalRepository returns the rental repository for use by other modules
func (m *RentalModule) GetRentalRepository() rentalDomain.RentalRepository {
	return m.rentalRepo
}

// GetRenterProfileRepository returns the renter profile repository
func (m *RentalModule) GetRenterProfileRepository() rentalDomain.RenterProfileRepository {
	return m.renterProfileRepo
}

// GetRenterProfileService returns the renter profile service
func (m *RentalModule) GetRenterProfileService() *rentalServices.RenterProfileService {
	return m.renterProfileService
}

// GetProspectService returns the prospect service for use by other modules (e.g., import)
func (m *RentalModule) GetProspectService() *rentalServices.ProspectService {
	return m.prospectService
}

// GetLeaseService returns the lease service for use by other modules (e.g., import)
func (m *RentalModule) GetLeaseService() *rentalServices.LeaseService {
	return m.leaseService
}

// GetPaymentService returns the payment service for use by other modules (e.g., import)
func (m *RentalModule) GetPaymentService() *rentalServices.PaymentService {
	return m.paymentService
}

// GetRenterSensitiveDataService returns the renter sensitive data service
func (m *RentalModule) GetRenterSensitiveDataService() *rentalServices.RenterSensitiveDataService {
	return m.renterSensitiveDataService
}

// InitializeSensitiveDataServices creates the sensitive data service with audit integration
// This must be called after AuditService is created in main.go
func (m *RentalModule) InitializeSensitiveDataServices(
	app *bootstrap.Application,
	auditService *auditservice.AuditService,
) error {
	app.Logger.Info("Initializing renter sensitive data services...")

	// Create sensitive data auditor if audit service is available
	if auditService != nil && m.domainLogger != nil {
		m.renterSensitiveAuditor = rentalAudit.NewRenterSensitiveDataAuditor(auditService, m.domainLogger)
		app.Logger.Info("Renter sensitive data auditor initialized")
	}

	// Create sensitive data service if we have the encryption infrastructure
	if m.renterEncryptionService != nil {
		m.renterSensitiveDataService = rentalServices.NewRenterSensitiveDataService(
			m.renterEncryptionService,
			m.renterSensitiveAuditor, // Can be nil if audit service not available
			m.domainLogger,
		)
		app.Logger.Info("Renter sensitive data service initialized")
	} else {
		app.Logger.Info("Renter sensitive data service not initialized (encryption infrastructure not available)")
	}

	return nil
}

// RegisterRoutes sets up rental routes following Pattern B
// Creates handlers from module's services and passes them to route setup function
func (m *RentalModule) RegisterRoutes(app *bootstrap.Application, authMiddleware *authMiddleware.AuthMiddleware) error {
	app.Logger.Info("Registering rental HTTP routes...")

	// Create handlers from module's services (Pattern B: handlers created by module)
	leaseHandler := rentalHandlers.NewLeaseHandler(m.leaseService)
	// Wire DB so ExportLeasesCSV can run its multi-table JOIN query directly
	leaseHandler.SetPool(app.PilotPgxPool)
	// Wire renter + prospect services for the unified New Lease orchestration
	// (new-party-inline creates the renter; approved-prospect converts it).
	leaseHandler.SetRenterService(m.renterProfileService)
	leaseHandler.SetProspectService(m.prospectService)
	// Wire AuthorizationService so userHasBulkImportPermission performs a real
	// RBAC check against the tenant:bulk_import permission (Bug #461 Step C)
	// instead of falling back to the legacy role-slug allowlist.
	authModuleAny := app.ModuleRegistry.GetModule("Auth")
	if authModuleAny != nil {
		if authModule, ok := authModuleAny.(*AuthModule); ok {
			if authzSvc := authModule.GetAuthorizationService(); authzSvc != nil {
				leaseHandler.SetAuthzService(authzSvc)
			}
		}
	}
	m.leaseHandler = leaseHandler
	m.paymentHandler = rentalHandlers.NewPaymentHandler(m.paymentService)

	// Try to get financial invoice service from the global ServiceRegistry
	var invoiceSvc *financialServices.InvoiceService
	if svc, ok := bootstrap.GetTyped[*financialServices.InvoiceService](app.ServiceRegistry, "financial.baseInvoiceService"); ok {
		invoiceSvc = svc
	}

	// Try to get property base service and create a rental adapter implementing the integration interface
	var propIntegrationService rentalInterfaces.PropertyServiceInterface
	if svc, ok := bootstrap.GetTyped[*propertyServices.PropertyService](app.ServiceRegistry, "property.basePropertyService"); ok {
		propIntegrationService = rentalAdapters.NewPropertyServiceAdapter(svc, app.Logger)
	}

	m.renterProfileHandler = rentalHandlers.NewRenterProfileHandler(m.renterProfileService, invoiceSvc, propIntegrationService)

	// Resolve tenant lookup for locale/agency name in invitation emails
	var tenantLookupOpt func(*rentalServices.DefaultRenterInvitationService)
	if tenantRepoRaw := app.RepositoryRegistry.Get("tenant.tenant"); tenantRepoRaw != nil {
		if tRepo, ok := tenantRepoRaw.(tenantDomain.TenantRepository); ok {
			adapter := NewTenantLanguageAdapter(tRepo)
			tenantLookupOpt = rentalServices.WithRenterTenantLookup(adapter)
		}
	}

	// Wire renter invitation service if email service is available
	var invitationOpts []func(*rentalServices.DefaultRenterInvitationService)
	if tenantLookupOpt != nil {
		invitationOpts = append(invitationOpts, tenantLookupOpt)
	}

	// Wire event publisher for invitation lifecycle events (sent, accepted, cancelled)
	if app.OutboxStore != nil && app.GetEventBus() != nil {
		rentalEventPub := rentalEvents.NewRentalEventPublisher(app.GetEventBus(), app.Logger, app.OutboxStore)
		eventAdapter := rentalAdapters.NewRenterInvitationEventAdapter(rentalEventPub, app.Logger)
		invitationOpts = append(invitationOpts, rentalServices.WithRenterEventPublisher(eventAdapter))
	}

	var renterInvitationSvc rentalServices.RenterInvitationService
	if emailSvc, ok := bootstrap.GetTyped[notificationInterfaces.EmailService](app.ServiceRegistry, "notification.emailService"); ok {
		emailAdapter := rentalAdapters.NewRenterInvitationEmailAdapter(emailSvc)
		renterInvitationSvc = rentalServices.NewDefaultRenterInvitationService(
			m.renterProfileRepo,
			emailAdapter,
			app.Logger,
			app.Config.GetFrontendURL(),
			invitationOpts...,
		)
		app.Logger.Info("Renter invitation service configured with email support")
	} else {
		// Still create the service without email — invitations are stored but no email sent
		renterInvitationSvc = rentalServices.NewDefaultRenterInvitationService(
			m.renterProfileRepo,
			nil,
			app.Logger,
			app.Config.GetFrontendURL(),
			invitationOpts...,
		)
		app.Logger.Info("Renter invitation service configured without email (email service not available)")
	}
	m.renterInvitationService = renterInvitationSvc
	m.renterProfileHandler.(*rentalHandlers.RenterProfileHandler).SetInvitationService(renterInvitationSvc)
	// Expose for the unified invitation facade (party_type=renter delegate).
	app.ServiceRegistry.MustRegister("rental.renterInvitationService", renterInvitationSvc)

	m.prospectHandler = rentalHandlers.NewProspectHandler(
		m.prospectService,
		m.vettingWorkflowService,
		app.Logger,
	)

	// Create renter identity handler if sensitive data service is available
	var identityHandler *rentalHandlers.RenterIdentityHandler
	if m.renterSensitiveDataService != nil {
		identityHandler = rentalHandlers.NewRenterIdentityHandler(
			m.renterProfileService,
			m.renterSensitiveDataService,
		)
		m.renterIdentityHandler = identityHandler
		app.Logger.Info("Renter identity handler created with sensitive data protection")
	} else {
		app.Logger.Info("Renter identity handler not created (encryption infrastructure not available)")
	}

	// Create settlement handler for terminated lease settlement calculations
	settlementService := rentalServices.NewSettlementService(
		m.rentalRepo.Leases(),
		m.rentalRepo.RentPayments(),
		nil, // eventPublisher - can be added later
	)
	// IF-11 (G1) — invoice-mode leases' move-out deductions come from invoices,
	// not rent_payments. Wire the same invoice-outstanding adapter used by the
	// arrears resolver (flag/billing_mode-gated; no-op otherwise).
	if rawInv := app.RepositoryRegistry.Get("financial.invoice"); rawInv != nil {
		if concreteInv, ok := rawInv.(*financialRepos.InvoiceRepository); ok {
			settlementService.WithInvoiceOutstandingReader(invoiceOutstandingReaderAdapter{repo: concreteInv})
		}
	}
	settlementHandler := rentalHandlers.NewSettlementHandler(settlementService)

	// Create amendment handler for mid-lease modifications
	amendmentRepo := rentalRepos.NewLeaseAmendmentRepository(app.PilotPgxPool)
	amendmentService := rentalServices.NewLeaseAmendmentService(
		amendmentRepo,
		m.rentalRepo.Leases(),
		nil, // eventPublisher - can be added later
	)
	amendmentHandler := rentalHandlers.NewLeaseAmendmentHandler(amendmentService)

	// Create auto-renewal service and handler
	autoRenewalService := rentalServices.NewLeaseAutoRenewalService(
		m.rentalRepo.Leases(),
		amendmentRepo,
		m.leaseService,
		amendmentService,
		nil, // eventPublisher - can be added later
		rentalServices.AutoRenewalConfig{},
	)
	autoRenewalHandler := rentalHandlers.NewLeaseAutoRenewalHandler(autoRenewalService)

	// Wire party event repository for party change audit trail
	partyEventRepo := rentalRepos.NewLeasePartyEventRepository(app.PilotPgxPool)
	m.leaseService.WithPartyEventRepository(partyEventRepo)

	// Create transfer handler for lease transfers between renters
	transferRepo := rentalRepos.NewLeaseTransferRepository(app.PilotPgxPool)
	transferService := rentalServices.NewLeaseTransferService(
		transferRepo,
		m.rentalRepo.Leases(),
		nil, // eventPublisher - can be added later
	)
	transferHandler := rentalHandlers.NewLeaseTransferHandler(transferService)

	// Create reminder handler for manual trigger endpoint
	var reminderHandler *rentalHandlers.ReminderHandler
	if m.reminderService != nil {
		reminderHandler = rentalHandlers.NewReminderHandler(m.reminderService)
	}

	// Design A: removed LeaseFirstPaymentHandler — first-payment is a tagged
	// rent_payments row served by the existing payment endpoints.

	// Setup rental routes with handlers (eliminates service duplication)
	rentalRoutes.SetupRentalRoutes(
		app.Router,
		m.leaseHandler.(*rentalHandlers.LeaseHandler),
		m.paymentHandler.(*rentalHandlers.PaymentHandler),
		m.renterProfileHandler.(*rentalHandlers.RenterProfileHandler),
		m.prospectHandler.(*rentalHandlers.ProspectHandler),
		identityHandler,
		settlementHandler,
		amendmentHandler,
		autoRenewalHandler,
		transferHandler,
		reminderHandler,
		authMiddleware,
	)

	// Wire public invitation dependencies: user/role repos + auth service for JWT issuance.
	// These are retrieved from the User and Auth modules which are always started before Rental.
	renterHandler := m.renterProfileHandler.(*rentalHandlers.RenterProfileHandler)

	if userModule, ok := app.ModuleRegistry.GetModule("User").(*UserModule); ok {
		if authModuleAny := app.ModuleRegistry.GetModule("Auth"); authModuleAny != nil {
			if authModule, ok := authModuleAny.(*AuthModule); ok {
				renterHandler.SetPublicInvitationDeps(
					app.PilotPgxPool,
					m.renterProfileRepo,
					userModule.GetUserRepository(),
					userModule.GetRoleRepository(),
					authModule.GetAuthenticationService(),
					app.Logger,
				)
				app.Logger.Info("Public renter invitation deps wired (user repo, role repo, auth service)")
			}
		}
	}

	// Register the renter handler so the user module's renterInvitationPortAdapter
	// can resolve it lazily (by the time a public invitation request actually
	// arrives, this module has registered — same bootstrap-order rationale as
	// "rental.renterInvitationService"). Backs the canonical
	// /api/v1/invitations/{validate,accept} renter-token fallback.
	app.ServiceRegistry.MustRegister("rental.renterProfileHandler", renterHandler)

	// Public routes for renter invitations (no auth required).
	// Using a separate group to avoid conflicts with the authenticated rental routes.
	//
	// Deprecated: superseded by the canonical GET/POST /api/v1/invitations/{validate,accept}
	// (cmd/api/bootstrap/modules/user.go), which resolve both team and renter
	// tokens. Kept working with a far Sunset — already-sent invitation emails
	// embed these URLs (see renter_invitation_service.go, which now points new
	// emails at the canonical path).
	publicRentalInvitations := app.Router.Group("/api/v1/rental/invitations")
	{
		publicRentalInvitations.GET("/:token/validate",
			presentation.Deprecated(presentation.DeprecationInfo{
				Successor: "/api/v1/invitations/validate",
				Message:   "Use GET /api/v1/invitations/validate?token=... (resolves both team and renter invitations).",
			}),
			renterHandler.ValidateRenterInvitation)
		publicRentalInvitations.POST("/accept",
			presentation.Deprecated(presentation.DeprecationInfo{
				Successor: "/api/v1/invitations/accept",
				Message:   "Use POST /api/v1/invitations/accept (resolves both team and renter invitations).",
			}),
			renterHandler.PublicAcceptRenterInvitation)
	}

	// Create and register renter portal handler for /me pattern
	renterPortalHandler := rentalHandlers.NewRenterPortalHandler(m.renterProfileRepo, app.PilotPgxPool)
	if m.fileStorageService != nil {
		renterPortalHandler.SetStorageService(m.fileStorageService)
	}
	// IF-7 — wire the billing-mode-routed arrears resolver so the renter
	// dashboard's current outstanding reads from invoices for invoice-mode
	// leases (flag-gated; legacy rent_payments otherwise). Financial starts
	// before Rental, so its invoice repo is registered by now.
	if rawInv := app.RepositoryRegistry.Get("financial.invoice"); rawInv != nil {
		if concreteInv, ok := rawInv.(*financialRepos.InvoiceRepository); ok {
			resolver := rentalServices.NewLeaseArrearsResolver(
				rentalRepos.NewLeaseRepositoryWithStoreHydration(app.PilotPgxPool),
				rentalRepos.NewRentPaymentRepository(app.PilotPgxPool),
			).WithInvoiceReader(invoiceOutstandingReaderAdapter{repo: concreteInv})
			renterPortalHandler.SetArrearsResolver(resolver)
			renterPortalHandler.SetFeatureFlags(sharedConfig.GetGlobalFlags())
			// IF-11 G2 — re-point the account-summary money fields (due/paid/arrears)
			// onto the invoice ledger for invoice-mode leases.
			renterPortalHandler.SetInvoiceFiguresReader(leaseInvoiceFiguresAdapter{repo: concreteInv})
			// IF-11 G2b — source the renter payment-history list from invoices
			// when the renter has no rent_payments rows (all-invoice case).
			renterPortalHandler.SetInvoicePaymentsReader(renterInvoicePaymentsAdapter{repo: concreteInv})
			// IF-11 G2c — source the dashboard next/recent payment cards from
			// invoices when the schedule path yields none (all-invoice case).
			renterPortalHandler.SetInvoiceDashboardReader(renterInvoicePaymentsAdapter{repo: concreteInv})

			// Renter Account Statement (build-order step 2) — the computed,
			// non-persisted cumulative ledger. The financial reader composes
			// invoices/allocations/renter-credit into the ledger; the rental
			// service adds the renter/lease/property header. Wired onto both
			// the agency (/renters/:id/account-statement) and portal
			// (/renters/me/account-statement) endpoints. See
			// docs/proposals/agency/renter-statements-and-document-culture.md §4/§6.
			ledgerReader := financialServices.NewRenterAccountStatementReader(
				renterLedgerInvoiceReaderAdapter{repo: concreteInv},
				financialRepos.NewPaymentAllocationRepository(app.PilotPgxPool),
				financialRepos.NewRenterCreditRepository(app.PilotPgxPool),
				app.Logger,
			)
			var statementPropertyRepo propertyDomain.PropertyRepository
			if propModuleAny := app.ModuleRegistry.GetModule("Property"); propModuleAny != nil {
				if propModule, ok := propModuleAny.(*PropertyModule); ok {
					statementPropertyRepo = propModule.GetPropertyRepository()
				}
			}
			if statementPropertyRepo != nil {
				statementService := rentalServices.NewRenterAccountStatementService(
					m.renterProfileRepo,
					rentalRepos.NewLeaseRepositoryWithStoreHydration(app.PilotPgxPool),
					rentalAdapters.NewPropertyHeaderReaderAdapter(statementPropertyRepo),
					renterAccountLedgerReaderAdapter{reader: ledgerReader},
				)
				renterHandler.SetAccountStatementService(statementService)
				renterPortalHandler.SetAccountStatementService(statementService)
				app.Logger.Info("Renter account statement service wired (agency + portal)")
			} else {
				app.Logger.Warn("Renter account statement service not wired: Property module repository unavailable")
			}
		}
	}

	// Wire the DocumentGenerationService onto the agency + portal
	// account-statement handlers, backing the no-persist HTML preview
	// (GET /renters/:id|me/account-statement/preview). The
	// RenterAccountStatementAssembler is registered independently during the
	// Documents module's own Startup (see bootstrap/modules/documents.go), so
	// this only needs the generation service itself — available because all
	// modules' Startup runs before any module's RegisterRoutes.
	if documentsModuleAny := app.ModuleRegistry.GetModule("Documents"); documentsModuleAny != nil {
		if docsModule, ok := documentsModuleAny.(*DocumentsModule); ok {
			if docGenSvc := docsModule.GetDocumentGenerationService(); docGenSvc != nil {
				renterHandler.SetDocumentService(docGenSvc)
				renterPortalHandler.SetDocumentService(docGenSvc)
				app.Logger.Info("Renter account statement HTML preview wired (agency + portal)")
			}
		}
	}

	rentalRoutes.SetupRenterPortalRoutes(app.Router, renterPortalHandler)

	// Move-ins / Move-outs operations workspace (handover lifecycle + artifacts).
	// Wire the best-effort lease-activation hook (move-in complete -> ActivateLease)
	// and the handover-event publisher (reuses the stream-bound move_in/move_out subjects).
	moveEventService := rentalServices.NewMoveEventService(rentalRepos.NewMoveEventRepository(app.PilotPgxPool)).
		WithLeaseActivator(m.leaseService, app.Logger)
	if app.GetEventBus() != nil {
		moveEventService = moveEventService.WithEventPublisher(sharedEvents.NewEventPublisherService(app.GetEventBus(), app.Logger))
	}
	// Configurable inspection template (L0 platform → L1 country pack → L2
	// tenant) via the tenant module's resolver. Absent → the service serves the
	// L0 platform default (nil-safe), so the handover UI never breaks.
	if tplRslv, ok := bootstrap.GetTyped[moveInspectionTemplateResolverPort](app.ServiceRegistry, "tenant.moveInspectionTemplateResolver"); ok {
		moveEventService = moveEventService.WithInspectionTemplateResolver(tplRslv)
	} else {
		app.Logger.Warn("tenant.moveInspectionTemplateResolver unavailable — inspection template will serve the platform default only")
	}
	// L2-override editor store (read raw override + versioned write) for the
	// tenant self-service template editor. Absent → the editor endpoints return
	// 503 (resolution still works).
	if tplStore, ok := bootstrap.GetTyped[moveInspectionTemplateStorePort](app.ServiceRegistry, "tenant.moveInspectionTemplateStore"); ok {
		moveEventService = moveEventService.WithInspectionTemplateStore(tplStore)
	}
	moveEventHandler := rentalHandlers.NewMoveEventHandler(moveEventService, app.Logger)
	rentalRoutes.SetupMoveEventRoutes(app.Router, moveEventHandler, authMiddleware)

	// Renter-portal view of the exit inspection (own-scoped, no move:* permission).
	// Reuses the same move-event service (its lease gateway backs the ownership check).
	renterMoveHandler := rentalHandlers.NewRenterMoveHandler(moveEventService, m.renterProfileRepo, app.Logger)
	rentalRoutes.SetupRenterMoveRoutes(app.Router, renterMoveHandler)

	// Move-out final settlement (solde de tout compte), keyed by the move-out.
	// Composes the existing settlementService for deposit + outstanding; publishes
	// the settlement event on finalize.
	leaseSettlementService := rentalServices.NewLeaseSettlementService(
		rentalRepos.NewLeaseSettlementRepository(app.PilotPgxPool),
		rentalRepos.NewMoveEventRepository(app.PilotPgxPool),
		m.rentalRepo.Leases(),
	).WithDepositCalculator(settlementService).WithLogger(app.Logger)
	if app.GetEventBus() != nil {
		leaseSettlementService = leaseSettlementService.WithEventPublisher(sharedEvents.NewEventPublisherService(app.GetEventBus(), app.Logger))
	}
	if csr, ok := bootstrap.GetTyped[chargeScheduleResolverPort](app.ServiceRegistry, "tenant.chargeScheduleResolver"); ok {
		leaseSettlementService = leaseSettlementService.WithChargeScheduleResolver(csr)
	}
	if css, ok := bootstrap.GetTyped[chargeScheduleStorePort](app.ServiceRegistry, "tenant.moveInspectionTemplateStore"); ok {
		leaseSettlementService = leaseSettlementService.WithChargeScheduleStore(css)
	}
	// Create-repairs: a restoration line can spin up a maintenance work order.
	if mm := app.ModuleRegistry.GetModule("Maintenance"); mm != nil {
		if mmod, ok := mm.(*MaintenanceModule); ok && mmod.GetMaintenanceRequestService() != nil {
			leaseSettlementService = leaseSettlementService.WithRepairCreator(moveSettlementRepairAdapter{svc: mmod.GetMaintenanceRequestService()})
		}
	}
	rentalRoutes.SetupMoveSettlementRoutes(app.Router, rentalHandlers.NewLeaseSettlementHandler(leaseSettlementService, app.Logger), authMiddleware)

	app.Logger.Info("Rental routes registered successfully")
	app.Logger.Info("  - GET  /api/v1/rental/invitations/:token/validate (validate invitation token - public)")
	app.Logger.Info("  - POST /api/v1/rental/invitations/accept (accept invitation - public)")
	app.Logger.Info("Renter portal routes registered (/api/v1/rental/renters/me/*)")
	return nil
}

// RegisterEventHandlers registers rental module event handlers with the event bus
// This enables cross-aggregate coordination (e.g., lease events update renter status)
func (m *RentalModule) RegisterEventHandlers(
	app *bootstrap.Application,
	eventBus sharedDomain.EventBus,
	emailService notificationInterfaces.EmailService,
	frontendBaseURL string,
) error {
	app.Logger.Info("Registering rental event handlers...")

	// Register RenterStatusEventHandler to handle lease lifecycle events
	// This updates renter status when leases are activated or terminated
	if err := rentalEventHandlers.RegisterRenterStatusEventHandler(
		eventBus,
		m.renterProfileRepo,
		m.rentalRepo.Leases(),
		app.Logger,
		app.InboxStore,
	); err != nil {
		return fmt.Errorf("failed to register RenterStatusEventHandler: %w", err)
	}

	// Register PortalInviteEventHandler to send portal invites on lease activation
	// This sends welcome emails to renters when leases are activated
	if emailService != nil {
		if err := rentalEventHandlers.RegisterPortalInviteEventHandler(
			eventBus,
			m.renterProfileRepo,
			emailService,
			frontendBaseURL,
			app.Logger,
			app.InboxStore,
		); err != nil {
			return fmt.Errorf("failed to register PortalInviteEventHandler: %w", err)
		}
		app.Logger.Info("PortalInviteEventHandler registered")
	} else {
		app.Logger.Info("PortalInviteEventHandler not registered (email service not available)")
	}

	app.Logger.Info("Rental event handlers registered successfully")
	return nil
}
