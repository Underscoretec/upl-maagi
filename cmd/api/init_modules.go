package main

import (
	"context"
	"fmt"
	"log"

	"maagi/cmd/api/bootstrap"
	"maagi/cmd/api/bootstrap/adapters"
	"maagi/cmd/api/bootstrap/modules"
	financialServices "maagi/internal/modules/financial/application/services"
	ownerServices "maagi/internal/modules/owner/application/services"
	ownerIntegration "maagi/internal/modules/owner/integration"
	reportingHandlers "maagi/internal/modules/reporting/api/handlers"
	reportingServices "maagi/internal/modules/reporting/application/services"
	userEmail "maagi/internal/modules/user/infrastructure/email"
	userRepos "maagi/internal/modules/user/infrastructure/repositories"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	i18nPkg "maagi/internal/shared/i18n"
	"maagi/internal/shared/infrastructure/database"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"

	rentalAdapters "maagi/internal/modules/rental/infrastructure/adapters"
)

// initializeModules registers and initializes all application modules
func initializeModules(app *bootstrap.Application) error {
	log.Println("🔧 Initializing application modules...")

	// Create and register all modules
	authModule := modules.NewAuthModule()
	userModule := modules.NewUserModule()
	tenantModule := modules.NewTenantModule()
	propertyModule := modules.NewPropertyModule()
	ownerModule := modules.NewOwnerModule()
	financialModule := modules.NewFinancialModule()
	rentalModule := modules.NewRentalModule()
	notificationModule := modules.NewNotificationModule()
	filesModule := modules.NewFilesModule()
	searchModule := modules.NewSearchModule()
	importModule := modules.NewImportModule()
	realtimeModule := modules.NewRealtimeModule()
	// invoice module removed — invoice PDF rendering lives in the financial module
	// (invoice.created handler) + the documents module. See
	// docs/implementation/agency/financial/invoice/.
	documentsModule := modules.NewDocumentsModule() // NEW: Documents Module for PDF generation
	maintenanceModule := modules.NewMaintenanceModule()
	reportingModule := modules.NewReportingModule()
	taxModule := modules.NewTaxModule()
	engagementModule := modules.NewEngagementModule()
	eventsModule := modules.NewEventsModule()
	schedulingModule := modules.NewSchedulingModule()   // Scheduling Module for schedules and calendar events
	messagingModule := modules.NewMessagingModule()     // Messaging Module for conversations, announcements, templates
	salesModule := modules.NewSalesModule()             // Sales Module for listings, offers, viewings, transactions
	ocrModule := modules.NewOCRModule()                 // Phase 10: Generic OCR capability (shared infra)
	temporalModule := modules.NewTemporalModule()       // Temporal.io workflow orchestration (Wave 5B.1 — off by default via TEMPORAL_ENABLED)
	tasksModule := modules.NewTasksModule()             // Home Phase 4: editable work items ("tasks") powering My Work
	entitlementModule := modules.NewEntitlementModule() // Subscription-plans S3: per-plan quotas, module toggles, storage reserve

	// Register modules with metadata
	app.ModuleRegistry.Register(authModule, bootstrap.ModuleInfo{Name: "Auth", Description: "Authentication & Authorization", Version: "1.0.0", Priority: 1})
	app.ModuleRegistry.Register(userModule, bootstrap.ModuleInfo{Name: "User", Description: "User Management", Version: "1.0.0", Priority: 2})
	app.ModuleRegistry.Register(reportingModule, bootstrap.ModuleInfo{Name: "Reporting", Description: "Analytics & Reporting", Version: "1.0.0", Priority: 3})
	app.ModuleRegistry.Register(tenantModule, bootstrap.ModuleInfo{Name: "Tenant", Description: "Multi-Tenancy", Version: "1.0.0", Priority: 0})
	// Entitlement starts early (only needs PilotPgxPool) so the service is in the
	// registry before any leaf module's RegisterRoutes wires a plan gate onto it.
	app.ModuleRegistry.Register(entitlementModule, bootstrap.ModuleInfo{Name: "Entitlement", Description: "Subscription-plan entitlements (quotas, modules, storage)", Version: "1.0.0", Priority: 1})
	app.ModuleRegistry.Register(notificationModule, bootstrap.ModuleInfo{Name: "Notification", Description: "Notifications", Version: "1.0.0", Priority: 4})
	app.ModuleRegistry.Register(filesModule, bootstrap.ModuleInfo{Name: "Files", Description: "File Storage", Version: "1.0.0", Priority: 5})
	app.ModuleRegistry.Register(documentsModule, bootstrap.ModuleInfo{Name: "Documents", Description: "Document Generation & Templates", Version: "1.0.0", Priority: 6}) // NEW
	app.ModuleRegistry.Register(propertyModule, bootstrap.ModuleInfo{Name: "Property", Description: "Property Management", Version: "1.0.0", Priority: 7})
	app.ModuleRegistry.Register(engagementModule, bootstrap.ModuleInfo{Name: "Engagement", Description: "Engagement Management", Version: "1.0.0", Priority: 8})
	app.ModuleRegistry.Register(ownerModule, bootstrap.ModuleInfo{Name: "Owner", Description: "Owner Management", Version: "1.0.0", Priority: 9})
	app.ModuleRegistry.Register(financialModule, bootstrap.ModuleInfo{Name: "Financial", Description: "Financial Operations", Version: "1.0.0", Priority: 10})
	app.ModuleRegistry.Register(rentalModule, bootstrap.ModuleInfo{Name: "Rental", Description: "Rental Management", Version: "1.0.0", Priority: 11})
	// invoice module retired (soft-deleted) — see comment at construction above.
	// Tasks (priority 12): after Tenant/Auth/User/Reporting/Notification (needed
	// for its TenantTimezoneReader/TaskNotifier adapters + My Work TasksReader
	// wiring), before the remaining leaf modules.
	app.ModuleRegistry.Register(tasksModule, bootstrap.ModuleInfo{Name: "Tasks", Description: "Editable work items (My Work)", Version: "1.0.0", Priority: 12})
	app.ModuleRegistry.Register(searchModule, bootstrap.ModuleInfo{Name: "Search", Description: "Search & Discovery", Version: "1.0.0", Priority: 13})
	app.ModuleRegistry.Register(taxModule, bootstrap.ModuleInfo{Name: "Tax", Description: "Tax Management", Version: "1.0.0", Priority: 14}) // Tax must start before Import for tax record imports
	app.ModuleRegistry.Register(importModule, bootstrap.ModuleInfo{Name: "Import", Description: "Data Import", Version: "1.0.0", Priority: 15})
	app.ModuleRegistry.Register(realtimeModule, bootstrap.ModuleInfo{Name: "Realtime", Description: "Realtime Updates", Version: "1.0.0", Priority: 16})
	app.ModuleRegistry.Register(maintenanceModule, bootstrap.ModuleInfo{Name: "Maintenance", Description: "Maintenance Management", Version: "1.0.0", Priority: 17})
	app.ModuleRegistry.Register(eventsModule, bootstrap.ModuleInfo{Name: "Events", Description: "Event Catalog & Discovery", Version: "1.0.0", Priority: 18})
	app.ModuleRegistry.Register(schedulingModule, bootstrap.ModuleInfo{Name: "Scheduling", Description: "Schedules & Calendar Events", Version: "1.0.0", Priority: 19})
	app.ModuleRegistry.Register(messagingModule, bootstrap.ModuleInfo{Name: "Messaging", Description: "Conversations & Announcements", Version: "1.0.0", Priority: 20})
	app.ModuleRegistry.Register(salesModule, bootstrap.ModuleInfo{Name: "Sales", Description: "Sales Listings & Transactions", Version: "1.0.0", Priority: 21})
	app.ModuleRegistry.Register(ocrModule, bootstrap.ModuleInfo{Name: "OCR", Description: "Generic OCR Capability", Version: "1.0.0", Priority: 22}) // Phase 10
	// Temporal starts last (Priority 99) so any future workflow registrations that depend on other modules' service registry entries find them populated.
	app.ModuleRegistry.Register(temporalModule, bootstrap.ModuleInfo{Name: "Temporal", Description: "Temporal.io workflow orchestration (Wave 5B.1 pilot)", Version: "1.0.0", Priority: 99})

	// Initialize backend i18n (message catalogs for EN/FR)
	i18nPkg.Init()

	// Startup all modules (Phase 1: Core initialization)
	if err := app.StartupModules(); err != nil {
		return fmt.Errorf("failed to startup modules: %w", err)
	}

	// CFG.1c: wire the L0 config provider into resolvers that were constructed during
	// Startup BEFORE the EntitlementModule registered the provider (tenant resolvers run
	// at Priority 0). SetL0Provider mutates the shared resolver pointer, so setting it
	// here — after StartupModules, before any request — is sufficient. Nil-safe.
	wireL0ConfigProviders(app)

	// Register tenant status checker for middleware enforcement.
	// This blocks requests from suspended/inactive tenants at the middleware layer.
	sharedMiddleware.SetTenantStatusChecker(tenantModule.GetTenantStatusCache())
	log.Println("✅ Tenant status checker registered for middleware enforcement")

	// Initialize cross-module dependencies
	if err := initializeCrossModuleDependencies(app, authModule, userModule, tenantModule, notificationModule, filesModule, realtimeModule); err != nil {
		return fmt.Errorf("failed to initialize cross-module dependencies: %w", err)
	}

	// Register all routes
	if err := registerModuleRoutes(app); err != nil {
		return fmt.Errorf("failed to register routes: %w", err)
	}

	// ===========================
	// Disbursement PayeeResolver — wired AFTER RegisterRoutes because the
	// financial module constructs its disbursement service there, not in
	// Startup. Wiring here swaps the Phase 1 stub (which made disbursement
	// snapshots show a bare UUID) for an owner-aware resolver that produces
	// {name, code} from the owner record.
	// ===========================
	{
		financialModuleAny := app.ModuleRegistry.GetModule("Financial")
		financialModule, ok := financialModuleAny.(*modules.FinancialModule)
		ownerModuleForPayee := app.ModuleRegistry.GetModule("Owner").(*modules.OwnerModule)
		ownerSvcForPayee := ownerModuleForPayee.GetOwnerService()
		var disbursementSvc *financialServices.DisbursementService
		if ok && financialModule != nil {
			disbursementSvc = financialModule.GetDisbursementService()
		}
		if disbursementSvc != nil && ownerSvcForPayee != nil {
			disbursementSvc.SetPayeeResolver(modules.NewOwnerAwarePayeeResolver(ownerSvcForPayee))
			log.Println("✅ Disbursement PayeeResolver wired (owner-aware)")
		} else {
			log.Printf("⚠️ Disbursement PayeeResolver NOT wired — disbursementSvc=%v ownerSvc=%v",
				disbursementSvc != nil, ownerSvcForPayee != nil)
		}

		// Bank account → payment destination syncer. Closes the gap between
		// owner-create (which writes owner.owner_financial_accounts) and the
		// Payment Center (which reads financial.payment_destination). Without
		// it, bank accounts captured on owner create stay invisible to the
		// Payment Destinations tab and the disbursement modal.
		paymentDestinationSvc := financialModule.GetPaymentDestinationService()
		bankAccountSvc := ownerModuleForPayee.GetBankAccountService()
		if bankAccountSvc != nil && paymentDestinationSvc != nil {
			bankAccountSvc.SetDestinationSyncer(modules.NewBankAccountDestinationSyncer(paymentDestinationSvc))
			if ownerSvcForPayee != nil {
				bankAccountSvc.SetOwnerLookup(func(ctx context.Context, tenantID, ownerID domain.ID) (string, error) {
					o, err := ownerSvcForPayee.GetOwner(ctx, tenantID, ownerID)
					if err != nil || o == nil {
						return "", err
					}
					return o.GetFullName(), nil
				})
			}
			log.Println("✅ BankAccount→Destination syncer wired")
		} else {
			log.Printf("⚠️ BankAccount→Destination syncer NOT wired — bankAccountSvc=%v paymentDestinationSvc=%v",
				bankAccountSvc != nil, paymentDestinationSvc != nil)
		}
	}

	// Phase 7 (API namespace cleanup): wire the financial reporting-read handler
	// into the reporting module's KPI handler, which is the single owner of the
	// /api/v1/reporting routes and delegates execution to this provider. This runs
	// here — AFTER registerModuleRoutes — because the financial module builds its
	// *ReportingHandler inside RegisterRoutes; doing it in Startup left it nil and
	// made /api/v1/reporting financial reads return 503.
	{
		financialModule := app.ModuleRegistry.GetModule("Financial").(*modules.FinancialModule)
		reportingModule := app.ModuleRegistry.GetModule("Reporting").(*modules.ReportingModule)
		if provider, ok := financialModule.GetReportingHandler().(reportingHandlers.FinancialReportsProvider); ok {
			reportingModule.GetKPIHandler().SetFinancialReports(provider)
			log.Println("✅ /api/v1/reporting financial reads wired into the reporting handler (single-owner)")
		} else {
			log.Println("⚠️ financial reporting handler does not satisfy FinancialReportsProvider; /api/v1/reporting financial reads will return 503")
		}

		// Financial Control Center (Build 2): wire the Collections/Disbursement
		// KPI reader ports onto the KPI tracker. Both source services
		// (CollectionsService, DisbursementService) are built inside
		// FinancialModule.RegisterRoutes, so — like the FinancialReportsProvider
		// wiring just above — this must happen here, not in financial_startup.go's
		// Startup (where both would still be nil).
		kpiTrackerSvc, _ := reportingModule.GetKPITrackerService().(*reportingServices.KPITrackerService)
		collectionsSvc := financialModule.GetCollectionsService()
		disbursementSvc := financialModule.GetDisbursementService()
		if kpiTrackerSvc != nil && collectionsSvc != nil && disbursementSvc != nil {
			kpiTrackerSvc.SetCollectionsKPIReader(newCollectionsKPIReaderAdapter(collectionsSvc))
			kpiTrackerSvc.SetDisbursementKPIReader(newDisbursementKPIReaderAdapter(disbursementSvc))
			log.Println("✅ Financial Control Center wired (Collections + Disbursement KPI readers)")
		} else {
			log.Printf("⚠️ Financial Control Center NOT fully wired — kpiTracker=%v collectionsSvc=%v disbursementSvc=%v",
				kpiTrackerSvc != nil, collectionsSvc != nil, disbursementSvc != nil)
		}
	}

	// Register event handlers
	if err := registerEventHandlers(app, userModule); err != nil {
		return fmt.Errorf("failed to register event handlers: %w", err)
	}

	// Wire the LedgerProjector onto the disbursement service AFTER
	// registerEventHandlers has constructed it. The disbursement service
	// itself is built earlier in financial.RegisterRoutes, so without this
	// post-hook the projector reference is nil and the mark_deposited
	// transition panics when it tries to derive ledger entries.
	{
		financialModule := app.ModuleRegistry.GetModule("Financial").(*modules.FinancialModule)
		disbursementSvc := financialModule.GetDisbursementService()
		projector := financialModule.GetLedgerProjector()
		if disbursementSvc != nil && projector != nil {
			disbursementSvc.SetLedgerProjector(projector)
			log.Println("✅ Disbursement LedgerProjector wired")
		} else {
			log.Printf("⚠️ Disbursement LedgerProjector NOT wired — disbursementSvc=%v projector=%v",
				disbursementSvc != nil, projector != nil)
		}
	}

	// Wave 2 — wire OwnerStatementSuperseder onto the rental PaymentService so
	// that Reverse() can supersede published owner statements when a cleared
	// cheque bounces. Both modules must already be registered at this point.
	// The rental package's OwnerStatementSuperseder interface declares
	// Supersede returning (interface{}, error) to avoid importing the owner
	// SupersedeResult type. A thin adapter bridges the real signature.
	{
		rentalMod := app.ModuleRegistry.GetModule("Rental").(*modules.RentalModule)
		ownerMod := app.ModuleRegistry.GetModule("Owner").(*modules.OwnerModule)
		rentalPaymentSvc := rentalMod.GetPaymentService()
		ownerStmtSvc := ownerMod.GetOwnerStatementService()
		if rentalPaymentSvc != nil && ownerStmtSvc != nil {
			rentalPaymentSvc.SetOwnerStatementSuperseder(&ownerStatementSupersederAdapter{svc: ownerStmtSvc})
			log.Println("✅ Rental PaymentService OwnerStatementSuperseder wired")
		} else {
			log.Printf("⚠️ Rental PaymentService OwnerStatementSuperseder NOT wired — rentalPaymentSvc=%v ownerStmtSvc=%v",
				rentalPaymentSvc != nil, ownerStmtSvc != nil)
		}
	}

	log.Println("✅ All modules initialized successfully")

	// Phase 2b: Ledger invariant check — warn if any ledger entry lacks a traceable source.
	// This is a warn-only check; existing pre-Phase-2b entries should not block boot.
	// Cross-tenant count on an RLS-protected table → run on SuperPgxPool, which
	// connects as the migration/superuser role and bypasses RLS (no tenant GUC).
	var orphanCount int64
	if err := app.SuperPgxPool.QueryRow(app.GetContext(),
		`SELECT COUNT(*) FROM financial.ledger_entries WHERE source_id IS NULL`).Scan(&orphanCount); err != nil {
		app.Logger.Warn("Failed to verify ledger invariant", domain.Field{Key: "error", Value: err})
	} else if orphanCount > 0 {
		app.Logger.Warn("Ledger invariant violation: entries without source_id exist",
			domain.Field{Key: "orphan_count", Value: orphanCount},
			domain.Field{Key: "remediation", Value: "Investigate these rows and either backfill source_id or reverse them via LedgerAdjustmentService."},
		)
	} else {
		app.Logger.Info("Ledger invariant check passed: all ledger entries have a source_id",
			domain.Field{Key: "orphan_count", Value: orphanCount},
		)
	}
	return nil
}

// wireL0ConfigProviders injects the L0 PlatformConfigProvider into every resolver
// that sources its Spec.Initial from it (config consolidation CFG.1c). Resolvers are
// resolved from the ServiceRegistry and wired via a structural SetL0Provider interface,
// so adding a resolver is one entry in the list below. Nil-safe: without the provider
// (or a resolver), resolvers keep their Go-constant L0 default (behaviour-neutral).
func wireL0ConfigProviders(app *bootstrap.Application) {
	p, err := bootstrap.GetService[*customizations.PlatformConfigProvider](app, modules.PlatformConfigProviderName)
	if err != nil || p == nil {
		log.Println("⚠️ L0 config provider unavailable — resolvers use Go-constant defaults (no DB L0)")
		return
	}
	type l0Settable interface {
		SetL0Provider(*customizations.PlatformConfigProvider)
	}
	keys := []string{
		"tenant.currencyResolver",
		"tenant.dialCodeResolver",
		"tenant.feeCatalogResolver",
		"tenant.renterDocumentCultureResolver",
		"tenant.moveInspectionTemplateResolver",
		"tenant.chargeScheduleResolver",
		"financial.paymentMethodCatalog",
	}
	wired := 0
	for _, key := range keys {
		if svc := app.ServiceRegistry.Get(key); svc != nil {
			if s, ok := svc.(l0Settable); ok {
				s.SetL0Provider(p)
				wired++
			}
		}
	}
	log.Printf("✅ L0 config provider wired into %d resolvers", wired)
}

// initializeCrossModuleDependencies sets up dependencies between modules
func initializeCrossModuleDependencies(
	app *bootstrap.Application,
	authModule *modules.AuthModule,
	userModule *modules.UserModule,
	tenantModule *modules.TenantModule,
	notificationModule *modules.NotificationModule,
	filesModule *modules.FilesModule,
	realtimeModule *modules.RealtimeModule,
) error {
	log.Println("🔧 Initializing cross-module dependencies...")

	// Get required services from modules
	authUserRepo := authModule.GetUserRepository()
	authRoleRepo := authModule.GetRoleRepository()
	notificationEmailService := notificationModule.GetEmailService()

	// Get frontend URL from config (for invitation email links)
	// This should point to the frontend application, not the API server
	baseURL := app.Config.GetFrontendURL()

	// ===========================
	// User Module Cross-Module Services
	// ===========================

	// Create email service adapter for user provisioning
	emailServiceAdapter := adapters.NewUserEmailServiceAdapter(notificationEmailService, baseURL)

	// Create activation code repository
	activationCodeRepo := userRepos.NewActivationCodeRepository(app.PilotPgxPool)

	// Create team invitation email service
	teamInvitationEmailService := userEmail.NewTeamInvitationEmailService(
		notificationEmailService,
		authUserRepo,
		app.Logger,
		baseURL,
	)

	// Initialize user module's cross-module services
	if err := userModule.InitializeCrossModuleServices(
		app,
		authUserRepo,
		authRoleRepo,
		activationCodeRepo,
		emailServiceAdapter,
		teamInvitationEmailService,
		baseURL,
		notificationEmailService,
	); err != nil {
		return fmt.Errorf("failed to initialize user cross-module services: %w", err)
	}

	log.Println("✅ User module cross-module services initialized")

	// ===========================
	// Owner Module Cross-Module Services
	// ===========================

	// Initialize owner module's cross-module services
	// This must happen after User module's TeamInvitationService is created
	ownerModule := app.ModuleRegistry.GetModule("Owner").(*modules.OwnerModule)

	// Create rental query adapter for owner module's event handler
	rentalModuleForOwner := app.ModuleRegistry.GetModule("Rental").(*modules.RentalModule)
	ownerQueryAdapter := rentalAdapters.NewOwnerQueryAdapter(
		rentalModuleForOwner.GetRentalRepository().Leases(),
		rentalModuleForOwner.GetRenterProfileRepository(),
	)

	if err := ownerModule.InitializeCrossModuleServices(
		app,
		userModule.GetTeamInvitationService(),
		ownerQueryAdapter,
	); err != nil {
		return fmt.Errorf("failed to initialize owner cross-module services: %w", err)
	}

	// Initialize sensitive data services (without audit service for now - audit is optional)
	// The audit service is created later in registerAuthRoutes, but the sensitive data
	// service can operate without it - audit logging is optional for masked data access
	if err := ownerModule.InitializeSensitiveDataServices(app, nil); err != nil {
		return fmt.Errorf("failed to initialize owner sensitive data services: %w", err)
	}

	// Wire owner-user FK backfill into both auto-link paths.
	// The owner repo is already constructed during OwnerModule.Startup; reading it here
	// is safe. Both setters are no-op if the linker is nil, so tests without an owner
	// repo still work correctly.
	ownerLinker := ownerServices.NewOwnerUserLinkerAdapter(ownerModule.GetOwnerRepository())
	userModule.GetUserProvisioningService().SetOwnerUserLinker(ownerLinker)
	// A new agency leaves onboarding once its owner has access (account activated,
	// or auto-approved at a wizard signup).
	if tenantService := tenantModule.GetTenantService(); tenantService != nil {
		userModule.GetUserProvisioningService().SetTenantActivator(tenantActivatorAdapter{tenants: tenantService})
		// Signing in also activates an agency still in onboarding (heals agencies
		// whose owner activated before this existed). The status cache keeps
		// sign-in cheap for agencies that are already active.
		if authService := authModule.GetAuthenticationService(); authService != nil {
			authService.SetSignInTenantActivator(signInTenantActivatorAdapter{
				status: tenantModule.GetTenantStatusCache(), activator: tenantActivatorAdapter{tenants: tenantService},
			})
		}
	}
	// TeamInvitationService dispatches accept-time linking through its
	// party-type registry (RegisterLinker) rather than a dedicated owner
	// setter. Vendor activation registers its own linker here the same way
	// (RegisterLinker("vendor", <vendorLinker>)) once a vendor entity/repo
	// exists to link to — vendors stay inactive until then.
	userModule.GetTeamInvitationService().RegisterLinker("owner", ownerLinker)
	app.Logger.Info("OwnerUserLinker wired into provisioning and invitation services")

	log.Println("✅ Owner module cross-module services initialized")

	// NOTE: Disbursement PayeeResolver wiring used to live here, but the
	// financial module creates its disbursementService inside RegisterRoutes
	// (not Startup), so this hook ran too early and got a nil service. The
	// wiring is now performed below, AFTER registerModuleRoutes(app).

	// ===========================
	// Rental Module Sensitive Data Services
	// ===========================

	// Initialize rental module's sensitive data services (for renter identity encryption)
	rentalModule := app.ModuleRegistry.GetModule("Rental").(*modules.RentalModule)
	if err := rentalModule.InitializeSensitiveDataServices(app, nil); err != nil {
		return fmt.Errorf("failed to initialize rental sensitive data services: %w", err)
	}

	log.Println("✅ Rental module sensitive data services initialized")

	// ===========================
	// Tax Module Cross-Module Services
	// ===========================

	// Initialize tax module's cross-module services (notification handler, schedule handlers)
	taxModule := app.ModuleRegistry.GetModule("Tax").(*modules.TaxModule)
	schedulingModule := app.ModuleRegistry.GetModule("Scheduling").(*modules.SchedulingModule)
	if err := taxModule.InitializeCrossModuleServices(
		app,
		notificationModule.GetEmailService(),
		notificationModule.GetSMSService(),
		authUserRepo,
		realtimeModule.GetHub(),
		baseURL,
		schedulingModule.GetExecutor(),
	); err != nil {
		return fmt.Errorf("failed to initialize tax cross-module services: %w", err)
	}

	log.Println("✅ Tax module cross-module services initialized")

	// ===========================
	// Owner statements: data-persisting schedule handler (axis F / G1)
	// ===========================
	// Register the owner-statement action handler on the universal scheduler,
	// OVERRIDING the document-only batch handler registered for
	// "monthly_owner_statements" during the scheduling module's Startup (this
	// cross-module phase runs after Startup, so the map entry is replaced). The
	// result: scheduled runs persist a real owner.owner_statements record (and its
	// PDF) instead of rendering a document with no underlying statement. If the
	// owner statement service is unavailable, the batch handler remains as the
	// document-only fallback (no regression).
	ownerModuleForStmt := app.ModuleRegistry.GetModule("Owner").(*modules.OwnerModule)
	if exec := schedulingModule.GetExecutor(); exec != nil {
		if stmtSvc := ownerModuleForStmt.GetStatementService(); stmtSvc != nil {
			exec.RegisterActionHandler(
				ownerIntegration.ScheduleTypeMonthlyOwnerStatements,
				ownerIntegration.NewOwnerStatementScheduleActionHandler(stmtSvc, app.Logger),
			)
			log.Println("✅ Owner statements: data-persisting schedule handler registered (overrides document-only batch handler)")
		} else {
			app.Logger.Warn("Owner statements: statement service unavailable — scheduled runs remain document-only")
		}
	}

	// G4 — auto-provision the monthly_owner_statements schedule for every active
	// agency tenant (seeding the cron from the owner generation-schedule knob), so
	// the G1 handler actually fires. Idempotent + non-destructive (skips tenants
	// that already have one). Best-effort.
	if err := modules.ProvisionOwnerStatementSchedules(
		app,
		schedulingModule.GetSchedulerService(),
		schedulingModule.GetTenantScheduleRepository(),
		schedulingModule.GetScheduleDefinitionRepository(),
	); err != nil {
		app.Logger.Warn("Owner statement schedule provisioning failed (will retry next startup)",
			domain.Field{Key: "error", Value: err.Error()})
	}

	// ===========================
	// Tax Module Document Services (PDF Generation)
	// ===========================

	// Initialize tax statement services with DocumentGenerationService
	// This enables PDF generation for tax statements and summaries
	documentsModule := app.ModuleRegistry.GetModule("Documents").(*modules.DocumentsModule)
	if err := taxModule.InitializeDocumentServices(
		documentsModule.GetDocumentGenerationService(),
	); err != nil {
		return fmt.Errorf("failed to initialize tax document services: %w", err)
	}

	log.Println("✅ Tax module document services initialized (PDF generation enabled)")

	// ===========================
	// Tenant Module Cross-Module Services
	// ===========================

	// Initialize tenant module's cross-module services (if any)
	// Currently tenant module doesn't have additional cross-module services to initialize
	// The tenant service is already created in its Startup() method

	log.Println("✅ Tenant module cross-module services initialized")

	log.Println("✅ All cross-module dependencies initialized successfully")
	return nil
}

// tenantActivatorAdapter activates an agency from the user module. The owner
// activation endpoint is public (no tenant middleware), so the tenant scope is
// set here for the tenant reads and writes under RLS.
type tenantActivatorAdapter struct {
	tenants interface {
		ActivateIfOnboarding(ctx context.Context, id domain.ID) (bool, error)
	}
}

func (a tenantActivatorAdapter) ActivateIfOnboarding(ctx context.Context, tenantID domain.ID) (bool, error) {
	return a.tenants.ActivateIfOnboarding(database.ContextWithTenant(ctx, tenantID.String()), tenantID)
}

// signInTenantActivatorAdapter skips the activation unless the cached status
// says the agency is still onboarding.
type signInTenantActivatorAdapter struct {
	status interface {
		GetStatus(ctx context.Context, tenantID string) (string, error)
	}
	activator tenantActivatorAdapter
}

func (a signInTenantActivatorAdapter) ActivateIfOnboarding(ctx context.Context, tenantID domain.ID) (bool, error) {
	if a.status != nil {
		status, err := a.status.GetStatus(ctx, tenantID.String())
		if err == nil && status != "onboarding" {
			return false, nil
		}
	}
	return a.activator.ActivateIfOnboarding(ctx, tenantID)
}
