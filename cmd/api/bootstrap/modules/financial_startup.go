package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	financialServices "maagi/internal/modules/financial/application/services"
	gateways "maagi/internal/modules/financial/infrastructure/gateways"
	stripeGateway "maagi/internal/modules/financial/infrastructure/gateways/stripe"
	financialJobs "maagi/internal/modules/financial/infrastructure/jobs"
	"maagi/internal/modules/financial/infrastructure/reconciliation"
	"maagi/internal/modules/financial/infrastructure/repositories"
	reportingServices "maagi/internal/modules/reporting/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedConfig "maagi/internal/shared/config"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/encryption"
	"os"
	"time"
)

// Startup initializes the financial module with all dependencies
//
// Initialization flow:
// 1. Create repository factory and initialize repositories
// 2. Create financial services (invoice, payment, transaction, commission, revenue, tracking, recurring)
// 3. Register repositories and services in registries
//
// NOTE: Handlers are created in RegisterRoutes() when UserActivityService is available
func (m *FinancialModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Financial module...")

	// === Phase 1: Initialize Repository Factory ===
	app.Logger.Info("Initializing financial repository factory...")
	m.repoFactory = repositories.NewRepositoryFactory(app.PilotPgxPool)

	// Create repositories using the factory
	m.invoiceRepo = m.repoFactory.CreateInvoiceRepository()

	// Invoice numbering + legacy-import writer + payment correlation are built
	// HERE in Startup (not RegisterRoutes) so they're available to the import
	// module's processors, which register during their own Startup — before any
	// module's RegisterRoutes runs. (RegisterRoutes only wires them into routes.)
	m.invoiceNumberer = financialServices.NewInvoiceNumberer()
	// Renter statement (rent notice) numbering — its own gap-free sequence
	// (document_type = renter_statement), distinct from the invoice number.
	m.statementNumberer = financialServices.NewStatementNumberer()
	// Inject the sqlc pilot pgx pool (nil when the pilot flag is off) so the
	// renter-statement read path can run through the generated sqlc querier under
	// database.RunInTenantTx; a nil pool falls back to the GORM implementation.
	m.renterStatementRepo = repositories.NewRenterStatementRepository(app.PilotPgxPool)
	// Payment receipt numbering — its own gap-free sequence (document_type =
	// receipt), distinct from both the invoice and statement numbers.
	m.receiptNumberer = financialServices.NewReceiptNumberer()
	m.receiptRepo = repositories.NewReceiptRepository(app.PilotPgxPool)
	if concreteInv, ok := m.invoiceRepo.(*repositories.InvoiceRepository); ok {
		m.legacyInvoiceWriter = financialServices.NewLegacyInvoiceImportService(concreteInv).
			WithLeaseProperty(leasePropertyAdapter{app: app})
		// Emit invoice.created per imported invoice so the renter-AR ledger charge
		// posts (otherwise imported invoices are only credited by payments →
		// negative balances + 0 outstanding). PDF render is skipped for imports.
		if app.OutboxStore != nil {
			m.legacyInvoiceWriter = m.legacyInvoiceWriter.WithOutbox(app.OutboxStore)
		}
		// Track C GORM-exit: route the legacy-import WRITE (numbering + insert +
		// invoice.created) through the pgx pilot pool. pgx-only now (Phase 0 —
		// §5.5a); the pool is unwired only in unit tests, which keep the GORM path.
		if app.PilotPgxPool != nil && m.invoiceNumberer != nil {
			m.legacyInvoiceWriter = m.legacyInvoiceWriter.WithSQLCPilot(
				database.NewPgxTxManager(app.PilotPgxPool),
				concreteInv,
				m.invoiceNumberer,
			)
			if app.Logger != nil {
				m.legacyInvoiceWriter = m.legacyInvoiceWriter.WithLogger(app.Logger)
			}
		}
		m.paymentCorrelation = financialServices.NewPaymentCorrelationService(
			concreteInv,
			repositories.NewPaymentAllocationRepository(app.PilotPgxPool),
			repositories.NewRenterCreditRepository(app.PilotPgxPool),
			pgxTransactor{pool: app.PilotPgxPool},
		)
		// IF-11 P4 — opening-balance seeder. Persistence is pgx-only (Phase 0 —
		// §5.5a): the probe + numbering + insert + invoice.created run on ONE
		// database.RunInTenantTx. The charge it posts is still flag-gated
		// downstream. The pilot pool is wired in every runtime that seeds.
		if app.PilotPgxPool != nil {
			m.openingBalanceGenerator = financialServices.
				NewOpeningBalanceGenerator(database.NewPgxTxManager(app.PilotPgxPool), concreteInv).
				WithNumberer(m.invoiceNumberer).
				WithOutbox(app.OutboxStore)
		}
	}

	m.paymentRepo = m.repoFactory.CreatePaymentRepository()

	// IF-11 — build the invoice-native payment service HERE in Startup (not in
	// RegisterRoutes) so the import module — which registers the invoice-native
	// renter-payment processor during its own Startup — can read it via
	// GetInvoicePaymentService(). RegisterRoutes runs after every module's
	// Startup, so constructing it there left `renter_payments_invoice` unwired
	// ("No processor registered"). Dependencies (paymentCorrelation, paymentRepo)
	// are both set above, so this is safe here.
	if m.paymentCorrelation != nil {
		if pc, ok := m.paymentRepo.(financialServices.PaymentCreator); ok {
			m.invoicePaymentService = financialServices.NewInvoicePaymentService(pc, m.paymentCorrelation, pgxTransactor{pool: app.PilotPgxPool})
		} else {
			app.Logger.Warn("Invoice-settlement service not built: payment repository does not implement PaymentCreator")
		}
	} else {
		app.Logger.Warn("Invoice-settlement service not built: payment correlation unavailable")
	}

	m.transactionRepo = m.repoFactory.CreateTransactionRepository()
	m.commissionRepo = m.repoFactory.CreateCommissionRepository()
	m.revenueRepo = m.repoFactory.CreateRevenueRepository()
	m.recurringScheduleRepo = m.repoFactory.CreateRecurringScheduleRepository()

	// Account & Ledger repositories
	m.renterAccountRepo = m.repoFactory.CreateRenterAccountRepository()
	m.ownerAccountRepo = m.repoFactory.CreateOwnerAccountRepository()
	m.agencyAccountRepo = m.repoFactory.CreateAgencyAccountRepository()
	m.ledgerRepo = m.repoFactory.CreateLedgerRepository()

	// Expense / Vendor repositories
	m.expenseRepo = repositories.NewExpenseRepository(app.PilotPgxPool)
	partyAccountRepo, err := newPartyAccountRepository(app)
	if err != nil {
		return err
	}
	m.partyAccountRepo = partyAccountRepo
	if m.invoicePaymentService != nil {
		m.invoicePaymentService.WithCollectionAccounts(m.partyAccountRepo)
	}
	m.vendorRepo = repositories.NewVendorRepository(app.PilotPgxPool, m.partyAccountRepo)
	m.vendorAccountRepo = repositories.NewVendorAccountRepository(app.PilotPgxPool)

	// Phase 2b: LedgerAdjustment repository
	m.ledgerAdjustmentRepo = repositories.NewLedgerAdjustmentRepository(app.PilotPgxPool)

	// Phase 5: RecurringExpenseSchedule repository
	m.recurringExpenseScheduleRepo = repositories.NewRecurringExpenseScheduleRepository(app.PilotPgxPool)

	// Phase 8 — Owner Advances: repositories
	m.ownerAdvanceRepo = repositories.NewOwnerAdvanceRepository(app.PilotPgxPool)
	m.advanceRecoupmentRepo = repositories.NewAdvanceRecoupmentEntryRepository(app.PilotPgxPool)

	// Phase 1 (Cheque): bank catalog repository (global table — no RLS)
	m.bankCatalogRepo = repositories.NewBankCatalogRepository(app.PilotPgxPool)

	// P1 Wave 4: Disbursement + PartyAccount repositories.
	// Phase B: disbursement is GORM-free — pgx pool only (no db param).
	m.disbursementRepo = repositories.NewDisbursementRepository(app.PilotPgxPool)

	// === Payment Method Catalog ===
	// Instantiate early (before services) so later phases can inject it as a
	// dependency. Fail fast — a malformed YAML means the binary was built
	// incorrectly and no payment operation should proceed.
	app.Logger.Info("Loading payment method catalog from embedded YAML...")
	var catalogErr error
	m.paymentMethodCatalog, catalogErr = financialServices.NewPaymentMethodCatalog()
	if catalogErr != nil {
		return fmt.Errorf("failed to load payment method catalog: %w", catalogErr)
	}
	app.Logger.Info("Payment method catalog loaded successfully")

	// Universal clearance (parity with schedule-mode): wire the async-clearance
	// gate into the invoice-settlement service now that the method catalog exists,
	// so a cheque/bank payment on the invoice path stages as pending clearance and
	// settles only when marked cleared — exactly like PaymentService.ProcessPayment.
	if m.invoicePaymentService != nil {
		if clearer, ok := m.paymentRepo.(financialServices.PaymentClearer); ok {
			m.invoicePaymentService.WithClearanceGate(
				clearanceGateAdapter{flags: sharedConfig.GetGlobalFlags(), catalog: m.paymentMethodCatalog},
				clearer,
			)
		}
	}

	// Register repositories in registry for cross-module access
	app.RepositoryRegistry.MustRegister("financial.invoice", m.invoiceRepo)
	if m.renterStatementRepo != nil {
		app.RepositoryRegistry.MustRegister("financial.renter_statement", m.renterStatementRepo)
	}
	if m.receiptRepo != nil {
		app.RepositoryRegistry.MustRegister("financial.receipt", m.receiptRepo)
	}
	app.RepositoryRegistry.MustRegister("financial.payment", m.paymentRepo)
	app.RepositoryRegistry.MustRegister("financial.transaction", m.transactionRepo)
	app.RepositoryRegistry.MustRegister("financial.commission", m.commissionRepo)
	app.RepositoryRegistry.MustRegister("financial.revenue", m.revenueRepo)
	app.RepositoryRegistry.MustRegister("financial.recurringSchedule", m.recurringScheduleRepo)
	app.RepositoryRegistry.MustRegister("financial.renterAccount", m.renterAccountRepo)
	app.RepositoryRegistry.MustRegister("financial.ownerAccount", m.ownerAccountRepo)
	app.RepositoryRegistry.MustRegister("financial.agencyAccount", m.agencyAccountRepo)
	app.RepositoryRegistry.MustRegister("financial.ledger", m.ledgerRepo)

	app.Logger.Info("Financial repositories registered successfully (10 repositories)")

	// === Phase 2: Initialize Services ===
	app.Logger.Info("Initializing financial services...")

	// Get KPI tracker service from reporting module
	reportingModule := app.ModuleRegistry.GetModule("Reporting").(*ReportingModule)
	kpiTracker := reportingModule.GetKPITrackerService()

	// Get Documents Module service for invoice PDF generation
	documentsModule := app.ModuleRegistry.GetModule("Documents").(*DocumentsModule)
	documentGenerationService := documentsModule.GetDocumentGenerationService()

	// Payment receipt PDF generation (at issuance for online payments, otherwise
	// on first download) reuses
	// the lease-receipt assembler via DocumentGenerationService — the same
	// templated PDF path the legacy rent_payments receipt flow uses. See
	// financial_receipt_adapters.go.
	m.receiptPDFGenerator = &receiptPDFGeneratorAdapter{genService: documentGenerationService}

	// Create base invoice service with Documents Module dependency
	m.baseInvoiceService = financialServices.NewInvoiceService(
		m.invoiceRepo,
		documentGenerationService, // NEW: Documents Module integration
		app.EventSystem.GetEventBus(),
		app.Logger,
		app.OutboxStore,
	)

	// Create revenue service with KPI tracking
	m.revenueService = financialServices.NewRevenueService(
		m.revenueRepo,
		m.transactionRepo,
		m.invoiceRepo,
		m.paymentRepo,
		app.EventSystem.GetEventBus(),
		app.Logger,
		financialServices.RevenueConfig{
			DefaultCurrency:     "XOF",
			ReportingTimezone:   "UTC",
			RecognitionMethods:  []string{"accrual", "cash"},
			DefaultReportFormat: "monthly",
			EnableProjections:   true,
			ProjectionMonths:    6,
			GrowthTargetPercent: 10.0,
		},
		kpiTracker.(*reportingServices.KPITrackerService),
	)

	// Create payment service
	m.paymentService = financialServices.NewPaymentService(
		m.paymentRepo,
		app.EventSystem.GetEventBus(),
		app.Logger,
		repositories.NewPropertyOwnerReader(app.PilotPgxPool),
		app.OutboxStore,
	)
	// Settle-then-post (P0-3): the unit-of-work manager + outbox for the atomic
	// status-flip + PaymentCompletedEvent enqueue on webhook settlement.
	m.paymentService.WithSettlement(database.NewPgxTxManager(app.PilotPgxPool), app.OutboxStore)

	// Register Stripe gateway (placeholder). The gateway will be created
	// regardless of whether STRIPE_API_KEY is set so local/mock flows still work.
	// We make logging more permissive and clearer for dev/test keys that may
	// not follow exact production prefixes (pk_/sk_/whsec_).
	stripeKey := os.Getenv("STRIPE_API_KEY")
	gateway := stripeGateway.NewStripeGateway(stripeKey)
	m.paymentService.RegisterPaymentGateway("stripe", gateway)

	if stripeKey == "" {
		app.Logger.Info("Stripe gateway registered in MOCK mode (STRIPE_API_KEY not set)")
	} else {
		// masked sample for logs (show small suffix) - avoid printing secrets
		masked := "<masked>"
		if len(stripeKey) > 8 {
			masked = stripeKey[:4] + "..." + stripeKey[len(stripeKey)-4:]
		}
		app.Logger.Info("Stripe gateway registered", sharedDomain.Field{Key: "key_masked_sample", Value: masked})
	}

	// Mobile-money Phase 0 (P0-2): wire per-tenant webhook hardening. The credential
	// store + GatewayResolver replace the global registry for momo providers; the
	// tenant resolver (SECURITY DEFINER reference→tenant lookup) + provider parsers
	// let unauthenticated webhooks resolve their tenant and validate the signature
	// against that tenant's own credentials before any state change.
	if momoKeyProvider, momoKeyErr := encryption.NewKeyProviderWithFallback(); momoKeyErr != nil {
		app.Logger.Warn("Mobile-money credential encryptor unavailable — momo webhook hardening disabled",
			sharedDomain.Field{Key: "error", Value: momoKeyErr.Error()})
	} else {
		momoEncryptor := encryption.NewFieldEncryptor(momoKeyProvider)
		momoCredRepo := repositories.NewPaymentProviderCredentialRepository(app.PilotPgxPool, momoEncryptor)
		momoResolver := gateways.NewGatewayResolver(
			momoCredRepo,
			gateways.DefaultAdapterFactories(),
			gateways.AdapterDeps{
				Logger:     app.Logger,
				HTTPClient: gateways.NewHTTPClient(),
				// Mock provider posts its signed callback here (P1-2). Empty → the mock
				// emits no callback and the reconciliation sweeper resolves payments.
				SelfWebhookBaseURL: os.Getenv("MOMO_MOCK_CALLBACK_BASE_URL"),
				// Per-provider mock selection (Phase 1). e.g. MOMO_MOCK_PROVIDERS=wave,orange_money.
				// Going live = drop the provider here + store real keys.
				MockProviders: parseMockProviders(os.Getenv("MOMO_MOCK_PROVIDERS")),
			},
		)
		momoWebhookTenant := repositories.NewPaymentWebhookTenantResolver(app.PilotPgxPool)
		m.paymentService.SetWebhookHardening(momoResolver, momoWebhookTenant, financialServices.DefaultWebhookParsers())
		app.Logger.Info("Mobile-money webhook hardening wired (per-tenant credentials + resolver)")

		// Tenant-facing credential management API (BYO keys). Shares the same
		// encryptor + repo so stored secrets round-trip with the resolver.
		m.paymentProviderCredentialService = financialServices.NewPaymentProviderCredentialService(momoCredRepo, app.Logger)
		// "Test connection" builds the adapter from a stored credential, enabled or not.
		m.paymentProviderCredentialService.SetGatewayBuilder(momoResolver)
		app.Logger.Info("Mobile-money credential-management service wired (handler built after tenantRepo resolves)")

		// Dev-only: when mock providers are active, serve the mock hosted-checkout
		// pages at the redirect_url the mock gateways return (base_url/webpayment/:token,
		// base_url/c/:token) so the redirect leg isn't a dead 404. Gated on
		// MOMO_MOCK_PROVIDERS; real providers host their own pages (never registered
		// in prod). MOMO_MOCK_FRONTEND_BASE_URL is where the page returns the browser.
		if len(parseMockProviders(os.Getenv("MOMO_MOCK_PROVIDERS"))) > 0 && app.Router != nil {
			frontendBase := os.Getenv("MOMO_MOCK_FRONTEND_BASE_URL")
			if frontendBase == "" {
				frontendBase = "http://localhost:5173"
			}
			registerMockCheckoutPages(app.Router, frontendBase)
			app.Logger.Info("Mobile-money MOCK hosted-checkout pages registered (dev only)",
				sharedDomain.Field{Key: "frontend_base", Value: frontendBase})
		}
	}

	// Create transaction service
	m.transactionService = financialServices.NewTransactionService(
		m.transactionRepo,
		m.commissionRepo,
		m.paymentRepo,
		app.EventSystem.GetEventBus(),
		app.Logger,
		financialServices.TransactionConfig{
			DefaultCommissionRate: 5.0,
			CommissionDueDays:     30,
			AutoApproveThreshold:  1000000, // 10,000 XOF
			RequireApprovalAbove:  5000000,
			MaxCommissionRate:     30.0,
			EnableAutoCalculation: true,
		},
		app.OutboxStore,
	)

	// Wire the async CreateTransaction write path onto pgx (Phase B — Bundle
	// 5b-1). m.transactionRepo is concretely *repositories.TransactionRepository,
	// which implements the TransactionPgxWriter port (CreateTransactionOnTx /
	// FindByIdempotencyKeyOnTx). A nil writer would leave CreateTransaction's
	// pgx unit-of-work unable to persist, so fail loud if the assertion misses.
	if w, ok := m.transactionRepo.(financialServices.TransactionPgxWriter); ok {
		m.transactionService.WithTransactionPgxWriter(w).WithTxManager(database.NewPgxTxManager(app.PilotPgxPool))
	} else {
		app.Logger.Fatal("financial bootstrap: transactionRepo does not implement TransactionPgxWriter; async CreateTransaction pgx write path cannot be wired")
	}

	// Create commission service
	m.commissionService = financialServices.NewCommissionService(
		m.commissionRepo,
		m.transactionRepo,
		m.paymentRepo,
		app.EventSystem.GetEventBus(),
		app.Logger,
		financialServices.CommissionConfig{
			DefaultDueDays:        30,
			AutoApproveThreshold:  1000000, // 10,000 XOF
			MaxCommissionRate:     30.0,
			EnableAutoCalculation: true,
		},
		database.NewPgxTxManager(app.PilotPgxPool),
		app.OutboxStore,
	)

	// Create financial tracking service
	m.trackingService = financialServices.NewFinancialTrackingService(
		m.transactionRepo,
		m.paymentRepo,
		m.commissionRepo,
		m.revenueRepo,
		app.EventSystem.GetEventBus(),
		app.Logger,
		financialServices.FinancialTrackingConfig{
			DefaultCurrency:        "XOF",
			ReportingTimezone:      "UTC",
			CacheExpiryMinutes:     60,
			EnableRealTimeTracking: true,
			AlertThresholds: financialServices.AlertThresholds{
				LowPaymentSuccessRate:  85.0,
				HighFailureRate:        15.0,
				LargeTransactionAmount: 5000000, // 50,000 XOF
				UnusualCommissionRate:  20.0,
				OverdueCommissionDays:  45,
			},
		},
	)

	// Create recurring schedule service
	m.recurringScheduleService = financialServices.NewRecurringScheduleService(
		m.recurringScheduleRepo,
		app.EventSystem.GetEventBus(),
		app.Logger,
	)

	// Create recurring invoice generation service
	m.recurringInvoiceGenerationService = financialServices.NewRecurringInvoiceGenerationService(
		m.recurringScheduleRepo,
		m.invoiceRepo,
		m.baseInvoiceService,
		app.OutboxStore,
		app.Logger,
	)

	// Create renter account service
	// Commission resolver (commission-resolution.md §14) — built once and shared by
	// every converted consumer so commission resolves from the one source. Strangler-
	// safe: with no commission_rules authored it returns nil and each consumer keeps
	// its legacy rate path.
	if app.PilotPgxPool != nil {
		m.commissionResolver = financialServices.NewCommissionResolver(
			repositories.NewCommissionRuleRepository(app.PilotPgxPool)).
			WithLeaseRent(leaseMonthlyRentAdapter{pool: app.PilotPgxPool}).
			// Every consumer completes a lease's chain the same way: its unit, its engagement and its property.
			WithLeaseScope(rentalEngagementReaderAdapter{pool: app.PilotPgxPool}, leasePropertyAdapter{app: app})
	}

	m.renterAccountService = financialServices.NewRenterAccountService(
		m.renterAccountRepo,
		m.ledgerRepo,
		app.EventSystem.GetEventBus(),
		app.Logger,
		app.OutboxStore,
	)

	// Wire the driver-free renter-account write path (Phase B — pgx cluster).
	// m.renterAccountRepo is concretely *repositories.RenterAccountRepository,
	// which implements the service-local ctx-only renterAccountTxWriter port
	// (CreateCtx / GetByIDForUpdate / UpdateCtx); the unit-of-work runs on a pgx
	// TxManager. The lease-billing-mode + renter-language pgx readers replace the
	// former raw GORM cross-schema reads. Fail loud if the assertion misses.
	if w, ok := m.renterAccountRepo.(*repositories.RenterAccountRepository); ok {
		// CFG.1c: L0 settlement-policy default from config.platform_configs (else the
		// Go floor). Provider available here (EntitlementModule Priority 1 < financial).
		settlementPolicyResolver := financialServices.NewSettlementPolicyResolver(
			repositories.NewSettlementPolicySettingsReader(app.PilotPgxPool),
		)
		if p, err := bootstrap.GetService[*customizations.PlatformConfigProvider](app, PlatformConfigProviderName); err == nil && p != nil {
			settlementPolicyResolver.SetL0Provider(p)
		}
		m.renterAccountService.
			WithRenterAccountPgxWriter(w).
			WithTxManager(database.NewPgxTxManager(app.PilotPgxPool)).
			WithRenterLanguageReader(repositories.NewRenterLanguageReader(app.PilotPgxPool)).
			// Phase 3 #3 — move-out deposit application: the owner-account reader
			// drives the arrears owner/commission recognition; the settlement-policy
			// resolver makes the recognition split + commission-on-arrears per-tenant
			// configurable (L0 AGIRE default + L2 organizations.settings override).
			WithOwnerAccountReader(m.ownerAccountRepo).
			WithDepositCustodyReader(leaseDepositCustodyReader{pool: app.PilotPgxPool}).
			WithSettlementPolicyResolver(settlementPolicyResolver).
			// §14 — authored commission rules drive the arrears commission (% or
			// fixed, incl. overrides); nil-safe, legacy rate otherwise.
			WithCommissionResolver(m.commissionResolver)
	} else {
		app.Logger.Fatal("financial bootstrap: renterAccountRepo is not *repositories.RenterAccountRepository; renter account pgx write path cannot be wired")
	}

	// Create owner account service
	m.ownerAccountService = financialServices.NewOwnerAccountService(
		m.ownerAccountRepo,
		m.ledgerRepo,
		app.EventSystem.GetEventBus(),
		app.Logger,
		app.OutboxStore,
	)

	// Wire the driver-free owner-account write path (Phase B — pgx cluster).
	// m.ownerAccountRepo is concretely *repositories.OwnerAccountRepository,
	// which implements the service-local ctx-only ownerAccountTxWriter port
	// (CreateCtx / GetByIDForUpdate / UpdateCtx); the unit-of-work runs on a pgx
	// TxManager. Fail loud if the assertion misses.
	if w, ok := m.ownerAccountRepo.(*repositories.OwnerAccountRepository); ok {
		m.ownerAccountService.
			WithOwnerAccountPgxWriter(w).
			WithTxManager(database.NewPgxTxManager(app.PilotPgxPool))
	} else {
		app.Logger.Fatal("financial bootstrap: ownerAccountRepo is not *repositories.OwnerAccountRepository; owner account pgx write path cannot be wired")
	}

	// Create agency account service
	m.agencyAccountService = financialServices.NewAgencyAccountService(
		m.agencyAccountRepo,
		m.ledgerRepo,
		app.EventSystem.GetEventBus(),
		app.Logger,
		app.OutboxStore,
	)

	// Wire the driver-free agency-account write path (Phase B — pgx cluster).
	// m.agencyAccountRepo is concretely *repositories.AgencyAccountRepository,
	// which implements the service-local ctx-only agencyAccountTxWriter port
	// (GetOrCreateCtx / GetByIDForUpdate / UpdateCtx / CreateCashIfAbsentCtx);
	// the unit-of-work runs on a pgx TxManager. Fail loud if the assertion misses.
	if w, ok := m.agencyAccountRepo.(*repositories.AgencyAccountRepository); ok {
		m.agencyAccountService.WithAgencyAccountPgxWriter(w).WithTxManager(database.NewPgxTxManager(app.PilotPgxPool))
	} else {
		app.Logger.Fatal("financial bootstrap: agencyAccountRepo is not *repositories.AgencyAccountRepository; agency account pgx write path cannot be wired")
	}

	// M2: GetStats reads NetBalance (commission) + TrustCash (cash) from the
	// per-bucket ledger projection — the source of truth once the three agency
	// rows collapse to one.
	m.agencyAccountService.WithBucketBalanceReader(repositories.NewAgencyBucketBalanceReader(app.PilotPgxPool))

	// P5: wire agency account repo into owner account service for the payout cash leg.
	m.ownerAccountService.SetAgencyAccountRepo(m.agencyAccountRepo)

	// Owner and agency accounts open in the agency's currency (Settings →
	// Localization, filled from its country), not a hard-coded one. The tenant
	// repository registers in its own module, so it is looked up when needed.
	tenantCurrency := func(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
		if r, ok := app.RepositoryRegistry.Get("tenant.tenant").(tenantDomain.TenantRepository); ok {
			return r.GetTenantCurrency(ctx, tenantID)
		}
		return "", nil
	}
	m.ownerAccountService.WithTenantCurrency(tenantCurrency)
	m.agencyAccountService.WithTenantCurrency(tenantCurrency)

	// An owner's ledger account opens when one of their engagements activates. A
	// direct call: the engagement module does not publish its events.
	if engagementModule, ok := app.ModuleRegistry.GetModule("Engagement").(*EngagementModule); ok && engagementModule.GetEngagementService() != nil {
		engagementModule.GetEngagementService().WithOwnerAccounts(engagementOwnerAccountAdapter{accounts: m.ownerAccountService, logger: app.Logger})
	}

	// Owners with an active engagement but no ledger account (created in the app
	// before engagement activation opened one) get theirs now. Idempotent, in the
	// background so it never delays the start.
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		n, err := m.ownerAccountService.OpenMissingAccounts(ctx, repositories.NewOwnersWithoutAccountReader(app.PilotPgxPool))
		if err != nil {
			app.Logger.Warn("Opening missing owner accounts failed", sharedDomain.Field{Key: "error", Value: err.Error()})
		} else if n > 0 {
			app.Logger.Info("Opened missing owner accounts", sharedDomain.Field{Key: "count", Value: n})
		}
	}()

	// Wire engagement + agency stats into KPI tracker for dashboard KPIs
	kpiTrackerTyped := kpiTracker.(*reportingServices.KPITrackerService)
	engagementModule := app.ModuleRegistry.GetModule("Engagement").(*EngagementModule)
	// The owner-account service needs the engagement repo to project the owner
	// lifecycle (GetOwnerLifecycle) and to count managed properties
	// (HasNoManagedProperties). Without this it falls back to draft/conservative.
	m.ownerAccountService.SetEngagementRepo(engagementModule.GetEngagementRepository())
	kpiTrackerTyped.SetEngagementService(newEngagementStatsAdapter(engagementModule.GetEngagementService()))
	kpiTrackerTyped.SetAgencyAccountService(newAgencyStatsAdapter(m.agencyAccountService))
	app.Logger.Info("  - KPI Tracker wired with engagement + agency account stats")

	// Home/Overview (Phase 2): the financial_cycle block's rent-collection-rate
	// reader is wired here, not in reporting.go's own Startup, because it
	// depends on m.invoiceRepo (Financial, priority 10) which starts after
	// Reporting (priority 3) — mirroring the engagement/agency-stats wiring
	// above. The reader needs the concrete repo for the due-date-windowed
	// collection aggregate; if the pilot repo type is unavailable the adapter
	// degrades to a 0% rate rather than panicking.
	var collectionRepo collectionStatsReader
	if concreteInv, ok := m.invoiceRepo.(*repositories.InvoiceRepository); ok {
		collectionRepo = concreteInv
	}
	kpiTrackerTyped.SetCollectionRateReader(newCollectionRateAdapter(collectionRepo))
	app.Logger.Info("  - Agency Overview wired with collection-rate reader")

	// Financial Control Center, Increment 2 (statements status): combines the
	// Owner module's statement service with financial's own renter-statement
	// repo into one adapter (control_center_statements_adapter.go). Owner
	// (priority 9) starts before Financial (priority 10) in the same
	// app.StartupModules() pass, so its statement service already exists here.
	if ownerModuleAny := app.ModuleRegistry.GetModule("Owner"); ownerModuleAny != nil {
		if ownerModule, ok := ownerModuleAny.(*OwnerModule); ok {
			kpiTrackerTyped.SetStatementsStatusReader(newStatementsStatusAdapter(ownerModule.GetOwnerStatementService(), m.renterStatementRepo))
			app.Logger.Info("  - Control Center wired with statements-status reader")
		}
	} else {
		app.Logger.Warn("Owner module not available; Control Center statements status will omit owner buckets")
	}

	// Phase 7 (API namespace cleanup): reporting is the single owner of
	// /api/v1/reporting. Financial no longer registers there; instead the
	// financial reporting-read handler is wired into reporting's KPI handler,
	// which owns and registers those routes and delegates to this provider.
	//
	// NOTE: that wiring is performed in init_modules.go AFTER registerModuleRoutes,
	// NOT here — m.reportingHandler is constructed in RegisterRoutes, which runs
	// after StartupAll, so it is still nil at this point. Wiring it here left it
	// unsatisfied and made /api/v1/reporting financial reads return 503.

	// Create ledger service (with agency account repo for triple-entry, vendor account repo for expense postings)
	m.ledgerService = financialServices.NewLedgerService(
		m.ledgerRepo,
		m.renterAccountRepo,
		m.ownerAccountRepo,
		m.agencyAccountRepo,
		m.vendorAccountRepo,
		app.EventSystem.GetEventBus(),
		app.Logger,
		app.OutboxStore,
	)
	m.ledgerService.WithTxManager(database.NewPgxTxManager(app.PilotPgxPool))

	// Phase 2b: Create LedgerAdjustmentService — the only UI-driven path to write
	// corrective entries to financial.ledger_entries.
	m.ledgerAdjustmentService = financialServices.NewLedgerAdjustmentService(
		m.ledgerAdjustmentRepo,
		m.ledgerRepo,
		m.renterAccountRepo,
		m.ownerAccountRepo,
		m.agencyAccountRepo,
		m.vendorAccountRepo,
		app.EventSystem.GetEventBus(),
		app.Logger,
		app.OutboxStore,
	)
	app.ServiceRegistry.MustRegister("financial.ledgerAdjustmentService", m.ledgerAdjustmentService)

	// Phase B (option 2): LedgerAdjustmentService is driver-free — it runs on the
	// TxManager unit-of-work and persists through ctx-only writer ports satisfied
	// structurally by the concrete factory repos (which carry both the *OnTx
	// primitives and the ctx-only siblings). Fail loud if any concrete type is
	// missing so the live adjustment path never silently loses a writer.
	adjRepo, ok1 := m.ledgerAdjustmentRepo.(*repositories.LedgerAdjustmentRepository)
	ledRepo, ok2 := m.ledgerRepo.(*repositories.LedgerRepository)
	renRepo, ok3 := m.renterAccountRepo.(*repositories.RenterAccountRepository)
	ownRepo, ok4 := m.ownerAccountRepo.(*repositories.OwnerAccountRepository)
	agyRepo, ok5 := m.agencyAccountRepo.(*repositories.AgencyAccountRepository)
	venRepo, ok6 := m.vendorAccountRepo.(*repositories.VendorAccountRepository)
	if !(ok1 && ok2 && ok3 && ok4 && ok5 && ok6) {
		app.Logger.Fatal("financial bootstrap: ledger-adjustment concrete repos missing; pgx write path cannot be wired")
	}
	m.ledgerAdjustmentService.
		WithTxManager(database.NewPgxTxManager(app.PilotPgxPool)).
		WithLedgerAdjustmentPgxWriter(adjRepo).
		WithLedgerPgxWriter(ledRepo).
		WithRenterAccountPgxWriter(renRepo).
		WithOwnerAccountPgxWriter(ownRepo).
		WithAgencyAccountPgxWriter(agyRepo).
		WithVendorAccountPgxWriter(venRepo)

	// Wire ledger integration for automation (invoice sent → auto-charge, payment completed → triple-entry)
	m.baseInvoiceService.SetLedgerIntegration(m.ledgerService, m.renterAccountRepo, m.ledgerRepo)
	// A user's first PDF of an invoice renders as the invoice's render job,
	// waited for a moment.
	m.baseInvoiceService.SetRenderQueue(documentRenderQueueImpl(app), interactiveWait())
	m.paymentService.SetLedgerIntegration(m.ledgerService, m.renterAccountRepo, m.ownerAccountRepo, m.ledgerRepo)
	// §14 — authored commission rules drive the legacy schedule-mode rent-payment
	// commission (% or fixed, incl. overrides); nil-safe, owner-account rate otherwise.
	if m.commissionResolver != nil {
		m.paymentService.WithCommissionResolver(m.commissionResolver)
	}

	// Renter self-service invoice application (mobile-money): a completed
	// payment carrying InvoiceID (PaymentHandler.InitiateMyPayment) is applied
	// to that specific invoice via the same correlation machinery used
	// elsewhere (IF-11 invoice-native payments), independently of the ledger
	// posting wired above.
	if m.paymentCorrelation != nil {
		if concreteInv, ok := m.invoiceRepo.(*repositories.InvoiceRepository); ok {
			m.paymentService.SetInvoiceApplication(m.paymentCorrelation, concreteInv)
		}
	}

	// G4 — invoice-first close-out (docs/BACKLOG.md §A IF-4): post the renter AR
	// legs (charge on invoice issue, payment on settlement) into the existing
	// double-entry ledger. Gated on IsInvoiceGenerationEnabled (default OFF) and
	// idempotent by (source_type, source_id) — dormant by default so this cannot
	// double-post against the live schedule-driven 4-leg path. See
	// docs/proposals/agency/financial/invoice/10-target-accounting-model.md.
	m.invoiceLedgerPoster = financialServices.NewInvoiceLedgerPoster(
		m.invoiceRepo,
		m.renterAccountRepo,
		m.ownerAccountRepo,
		m.ledgerRepo,
		m.ledgerService,
		func() bool { return sharedConfig.GetGlobalFlags().IsInvoiceGenerationEnabled() },
		app.Logger,
	)
	// Per-property commission rate (#1171): resolve the active rental
	// engagement's rate per invoice property, falling back to the owner-account
	// rate. Nil-safe — if the engagement module is absent the poster keeps the
	// owner-account rate.
	if em, ok := app.ModuleRegistry.GetModule("Engagement").(*EngagementModule); ok && em != nil {
		m.invoiceLedgerPoster.SetEngagementReader(rentalEngagementReaderAdapter{repo: em.GetEngagementRepository(), pool: app.PilotPgxPool})
	}
	// Who holds each lease's deposit: an owner-held deposit is credited to the owner.
	if app.PilotPgxPool != nil {
		m.invoiceLedgerPoster.SetDepositCustodyReader(leaseDepositCustodyReader{pool: app.PilotPgxPool})
	}
	// Commission-resolution seam (commission-resolution.md §14, authored-first
	// shim): an authored financial.commission_rules row overrides the legacy
	// engagement/owner-account rate and brings per-unit/per-lease overrides and
	// fixed amounts online. Strangler-safe — with no rules authored (the case
	// today) the resolver returns nil and the poster's legacy rate path is
	// unchanged. Reads the GLOBAL authored rules only (no legacy fallback here);
	// the legacy rate stays the poster's own fallback.
	if m.commissionResolver != nil {
		m.invoiceLedgerPoster.SetCommissionResolver(m.commissionResolver)
	}
	if m.paymentCorrelation != nil {
		// Payment leg: posts a Cr renter-AR entry per settlement allocation,
		// inside PaymentCorrelationService's own transaction.
		m.paymentCorrelation.SetLedgerPosting(m.invoiceLedgerPoster)
		// invoice.paid emitter: the payment.completed settlement path opts in so
		// the cross-module invoice.paid event is written to the outbox atomically
		// with the allocation + invoice-paid write (the ledger handler no longer
		// marks invoices paid). Nil-safe.
		if app.OutboxStore != nil {
			m.paymentCorrelation.SetSettlementEventOutbox(app.OutboxStore)
		}
	}

	// Renter statement issuance: mint the official numbered rent notice per
	// go-forward period invoice (proposal 22 §6). Same flag + per-lease
	// invoice-mode gating as the ledger poster; idempotent per (lease, period);
	// excludes the importer (AutoGeneratePDF=false). Dormant by default.
	if concreteInv, ok := m.invoiceRepo.(*repositories.InvoiceRepository); ok && m.statementNumberer != nil {
		m.renterStatementIssuer = financialServices.NewRenterStatementIssuer(
			m.invoiceRepo,
			m.renterAccountRepo,
			statementOpenInvoicesReaderAdapter{repo: concreteInv},
			m.statementNumberer,
			func() bool { return sharedConfig.GetGlobalFlags().IsInvoiceGenerationEnabled() },
			app.Logger,
		)
		// sqlc pilot WRITE path (Track C — C-writes): route the atomic mutation
		// (idempotency probe + number reservation + persist) onto ONE
		// TxManager.WithinTenantTx. The pgxWriter is the concrete renter-statement
		// repository's ctx-only sqlc methods. The pgx write path is mandatory
		// (Phase 0 — §5.5a; the GORM write path was retired), so the TxManager is
		// wired in every runtime that issues statements.
		if app.PilotPgxPool != nil {
			if writer, ok := m.renterStatementRepo.(financialServices.StatementPgxWriter); ok {
				m.renterStatementIssuer = m.renterStatementIssuer.WithSQLCPilot(
					database.NewPgxTxManager(app.PilotPgxPool),
					writer,
				)
			}
		}
	}

	// A rent notice carries its renter statement's number, the statement
	// issued just before the PDF renders (idempotent) so the render never
	// runs ahead of it.
	if m.renterStatementIssuer != nil && m.renterStatementRepo != nil {
		m.baseInvoiceService.SetRentNoticeNumberer(
			financialServices.NewStatementRentNoticeNumberer(m.renterStatementIssuer, m.renterStatementRepo))
	}

	// Payment receipt issuance: mint the official numbered receipt for EVERY
	// completed payment — NOT flag-gated and NOT billing-mode gated (unlike the
	// statement above). ClientID is resolved from the payment's invoice when one
	// exists; a payment with no invoice still gets a basic receipt (see
	// receipt_issuer.go).
	if concreteInv, ok := m.invoiceRepo.(*repositories.InvoiceRepository); ok && m.receiptNumberer != nil {
		m.receiptIssuer = financialServices.NewReceiptIssuer(
			m.paymentRepo,
			concreteInv,
			m.receiptNumberer,
			app.Logger,
		)
		if app.PilotPgxPool != nil {
			m.receiptIssuer = m.receiptIssuer.WithSQLCPilot(
				database.NewPgxTxManager(app.PilotPgxPool),
				m.receiptRepo,
			)
		}
		// Online payments (portal, payment link) get their PDF rendered by a
		// render job after issuance (a new payment-link receipt is sent once
		// rendered); other payments on first download.
		if m.receiptPDFGenerator != nil && m.receiptRepo != nil {
			m.receiptIssuer = m.receiptIssuer.WithDocuments(m.receiptPDFGenerator, m.receiptRepo).
				WithRenderQueue(documentRenderQueue(app))
			documentRenderTasks(app).Register(documentrender.KindPaymentReceipt, m.receiptIssuer.RenderReceipt)
		}
		// Payments the agency records against an invoice get their receipt too
		// (they publish no payment.completed): issued once completed, its PDF
		// rendered when the agency asks for it.
		if m.invoicePaymentService != nil {
			m.invoicePaymentService.WithReceipts(concreteInv, m.receiptIssuer)
		}
	}

	// Rent notice batch (Documents Hub gap after legacy import):
	// same flag as the rest of invoice-first (IsInvoiceGenerationEnabled,
	// default OFF). Queues one render job per lease (KindInvoiceNotice, rendered
	// by m.baseInvoiceService.EnsureInvoicePDF, idempotent), so this batch is safe
	// to re-run per import.
	if concreteInv, ok := m.invoiceRepo.(*repositories.InvoiceRepository); ok {
		m.rentNoticeBatchService = financialServices.NewRentNoticeBatchService(
			latestRentNoticeInvoicesReaderAdapter{repo: concreteInv},
			documentRenderQueue(app),
			func() bool { return sharedConfig.GetGlobalFlags().IsInvoiceGenerationEnabled() },
			app.Logger,
		)
	}

	// Create expense and vendor services.
	// Phase 2: pass m.ledgerService so Approve/MarkPaid/Void post ledger entries atomically.
	m.expenseService = financialServices.NewExpenseService(
		m.expenseRepo,
		m.vendorRepo,
		m.vendorAccountRepo,
		m.ledgerService, // Phase 2: ledger wiring
		app.EventSystem.GetEventBus(),
		app.Logger,
		repositories.NewPropertyOwnerReader(app.PilotPgxPool),
		app.OutboxStore,
	)
	m.vendorService = financialServices.NewVendorService(
		m.vendorRepo,
		m.vendorAccountRepo,
		m.expenseRepo,
		app.EventSystem.GetEventBus(),
		app.Logger,
		database.NewPgxTxManager(app.PilotPgxPool),
		app.OutboxStore,
	)
	m.vendorService.WithTenantCurrency(tenantCurrency)

	// Subscription-plan vendor quota (S3b.3). EntitlementModule (Priority 1) is up
	// before this module, so the service resolves here. Nil-safe if unavailable.
	if entMod, ok := app.ModuleRegistry.GetModule("Entitlement").(*EntitlementModule); ok && entMod.GetEntitlementService() != nil {
		m.vendorService.SetQuotaChecker(NewEntitlementQuotaAdapter(entMod.GetEntitlementService()))
		app.Logger.Info("Vendor quota enforcement wired to EntitlementService")
	}

	// Phase 5: Create RecurringExpenseScheduleService — generates expenses on a cron cadence.
	m.recurringExpenseScheduleService = financialServices.NewRecurringExpenseScheduleService(
		m.recurringExpenseScheduleRepo,
		m.expenseService,
		app.EventSystem.GetEventBus(),
		app.Logger,
		database.NewPgxTxManager(app.PilotPgxPool),
		app.OutboxStore,
	)

	// Phase 8 — Owner Advances: create service and wire recoupment hook into PaymentService.
	m.ownerAdvanceService = financialServices.NewOwnerAdvanceService(
		m.ownerAdvanceRepo,
		m.advanceRecoupmentRepo,
		m.ownerAccountRepo,
		m.agencyAccountRepo,
		m.ledgerRepo,
		app.EventSystem.GetEventBus(),
		app.Logger,
		app.OutboxStore,
	)
	m.ownerAdvanceService.WithTxManager(database.NewPgxTxManager(app.PilotPgxPool))
	// Owner costs funded by an agency advance get their advance record when approved.
	m.expenseService.SetCostAdvanceRecorder(m.ownerAdvanceService)
	// Rent collected on invoice billing recovers open advances once the owner's
	// share is credited.
	if m.invoiceLedgerPoster != nil {
		m.invoiceLedgerPoster.SetAdvanceRecoverer(m.ownerAdvanceService)
	}
	m.paymentService.SetAdvanceService(m.ownerAdvanceService)
	app.Logger.Info("  - Owner advance service wired into payment service for recoupment")

	// Wire the self-contained (Tier-A) owner-advance write methods onto pgx.
	// m.ownerAdvanceRepo is concretely *repositories.OwnerAdvanceRepository,
	// implementing the OwnerAdvancePgxWriter port (CreateCtx / UpdateCtx, which
	// enlist in the ctx tx opened by the wired TxManager). Fail loud if the
	// assertion misses.
	if w, ok := m.ownerAdvanceRepo.(financialServices.OwnerAdvancePgxWriter); ok {
		m.ownerAdvanceService.WithOwnerAdvancePgxWriter(w)
	} else {
		app.Logger.Fatal("financial bootstrap: ownerAdvanceRepo does not implement OwnerAdvancePgxWriter; owner advance pgx write path cannot be wired")
	}

	// Wire the WriteOff ctx-only ledger + owner-account write ports. m.ledgerRepo
	// is concretely *repositories.LedgerRepository (PostEntriesCtx) and
	// m.ownerAccountRepo is *repositories.OwnerAccountRepository (UpdateCtx); both
	// enlist in the ctx tx opened by the wired TxManager. Fail loud if either
	// assertion misses.
	woLedger, okL := m.ledgerRepo.(*repositories.LedgerRepository)
	woOwnerAcct, okO := m.ownerAccountRepo.(*repositories.OwnerAccountRepository)
	if okL && okO {
		m.ownerAdvanceService.WithWriteOffPgxWriters(woLedger, woOwnerAcct)
	} else {
		app.Logger.Fatal("financial bootstrap: ledgerRepo/ownerAccountRepo are not the concrete pgx repositories; owner advance write-off pgx write path cannot be wired")
	}

	// Wire the agency-account pgx write port used by the flipped
	// approveAndDisburseAltB (Phase B — Bundle 5b-5d). m.agencyAccountRepo is
	// concretely *repositories.AgencyAccountRepository, whose GetOrCreateOnTx
	// satisfies the OwnerAdvanceService agency pgx writer port. Fail loud if the
	// assertion misses.
	if w, ok := m.agencyAccountRepo.(*repositories.AgencyAccountRepository); ok {
		m.ownerAdvanceService.WithAgencyAccountPgxWriter(w)
	} else {
		app.Logger.Fatal("financial bootstrap: agencyAccountRepo is not *repositories.AgencyAccountRepository; owner advance disburse pgx write path cannot be wired")
	}

	// P4.3 — wire Alt-B pipeline into OwnerAdvanceService (the only path).
	m.ownerAdvanceService.WithTransactionService(m.transactionService)
	app.Logger.Info("  - OwnerAdvanceService Alt-B pipeline wired")

	// Always-on financial background sweeps on River (replaces the robfig/cron
	// FinancialScheduler): Phase-5 recurring-expense generation (daily 06:30 UTC)
	// + mobile-money payment reconciliation (every 15m). Both are cross-tenant and
	// RLS-self-sufficient (readers use RunInSystemTx + SECDEF functions), so no
	// GORM RunInSystemContext wrapper is needed. On a dedicated client/queue,
	// separate from the flag-gated IF-5a invoice sweep, so they always run.
	//
	// Not migrated (dropped as non-functional): the old scheduler's recurring-
	// invoice-generation + overdue-refund-check jobs both used a throwaway
	// demoTenantID (generated/listed nothing). Real invoice generation is the
	// IF-5a River sweep (recurring_invoice_wiring.go).
	//
	// Mobile-money Phase 0 (P0-4): reconciliation sweep for stuck-pending payments —
	// backstop for lost/never-delivered webhooks (polls the provider and drives each
	// stuck payment terminal: completed → settle-then-post, failed, or expired).
	momoReconSweeper := reconciliation.NewSweeper(
		repositories.NewPaymentReconciliationReader(app.PilotPgxPool),
		m.paymentService,
		reconciliation.Config{}, // defaults: batch 100, minAge 15m, maxAge 24h
		app.Logger,
	)

	// Payment-promise daily evaluation (arrears case management). Cross-tenant +
	// RLS-self-sufficient (enumeration via SECDEF financial.list_tenants_with_open_promises,
	// per-tenant reads/writes via RunInTenantTx), so it rides the always-on sweep
	// runtime. Reuses the arrears reader for scoped-outstanding (own instance —
	// Startup runs before RegisterRoutes, where the handler's reader is built).
	promiseEvaluator := financialServices.NewPaymentPromiseEvaluator(
		repositories.NewPaymentPromiseRepository(app.PilotPgxPool),
		repositories.NewArrearsReader(app.PilotPgxPool),
	)
	promiseInterval := time.Duration(0)
	if v := os.Getenv("PROMISE_SWEEP_INTERVAL"); v != "" {
		if d, perr := time.ParseDuration(v); perr == nil && d > 0 {
			promiseInterval = d
			app.Logger.Info(fmt.Sprintf("Payment-promise sweep interval overridden to %s via PROMISE_SWEEP_INTERVAL", d))
		}
	}

	host := riverJobHost(app)
	riverLog := riverJobsLogger()
	sweepCfg, err := financialJobs.FinancialSweepJobConfig(
		host.Workers(),
		m.recurringExpenseScheduleService,
		momoReconSweeper,
		promiseEvaluator,
		os.Getenv("FINANCIAL_EXPENSE_GEN_CRON"),
		0, // reconcile interval: default 15m
		promiseInterval,
		riverLog,
	)
	if err != nil {
		return fmt.Errorf("failed to build financial sweep job config: %w", err)
	}
	if err := host.Add("financial.sweeps", sweepCfg); err != nil {
		return err
	}

	// Register services in registry
	app.ServiceRegistry.MustRegister("financial.baseInvoiceService", m.baseInvoiceService)
	app.ServiceRegistry.MustRegister("financial.revenueService", m.revenueService)
	app.ServiceRegistry.MustRegister("financial.paymentService", m.paymentService)
	app.ServiceRegistry.MustRegister("financial.transactionService", m.transactionService)
	app.ServiceRegistry.MustRegister("financial.commissionService", m.commissionService)
	app.ServiceRegistry.MustRegister("financial.trackingService", m.trackingService)
	app.ServiceRegistry.MustRegister("financial.recurringScheduleService", m.recurringScheduleService)
	app.ServiceRegistry.MustRegister("financial.recurringInvoiceGenerationService", m.recurringInvoiceGenerationService)
	app.ServiceRegistry.MustRegister("financial.renterAccountService", m.renterAccountService)
	if m.openingBalanceGenerator != nil {
		app.ServiceRegistry.MustRegister("financial.openingBalanceGenerator", m.openingBalanceGenerator)
	}
	app.ServiceRegistry.MustRegister("financial.ownerAccountService", m.ownerAccountService)
	app.ServiceRegistry.MustRegister("financial.agencyAccountService", m.agencyAccountService)
	app.ServiceRegistry.MustRegister("financial.ledgerService", m.ledgerService)
	// Phase 5
	app.ServiceRegistry.MustRegister("financial.recurringExpenseScheduleService", m.recurringExpenseScheduleService)

	// Payment Method Catalog Phase 2, Stage C — expose the catalog service so
	// the tenant module can wire it into TenantSettingsHandler (C1b provenance
	// read + C2 cache invalidation) without the tenant module importing
	// internal/modules/financial/.... Registered as the concrete type; the
	// consumer looks it up through its own narrow interface
	// (tenantHandlers.PaymentMethodCatalogPort) — Go interface satisfaction
	// is structural so bootstrap.GetTyped's assertion succeeds without either
	// side importing the other. Safe to register here even though
	// SetResolverPorts is only called later in RegisterRoutes: main.go runs
	// StartupAll() for every module (this included) before ANY module's
	// RegisterRoutes, so by the time TenantModule.RegisterRoutes looks this
	// up, both this registration AND the resolver-port wiring below are done.
	app.ServiceRegistry.MustRegister("financial.paymentMethodCatalog", m.paymentMethodCatalog)

	app.Logger.Info("Financial services registered successfully (11 services + scheduler)")

	// === Phase 3: Event Handlers ===
	// Event handlers are registered via RegisterEventHandlers() called from main.go
	// Currently handles:
	// - rental.lease.settlement_calculated → SettlementEventHandler → ProcessSettlement

	app.Logger.Info("Financial module started successfully")
	app.Logger.Info("  - Repositories: 7 (invoice, payment, transaction, commission, revenue, recurring, workflow)")
	app.Logger.Info("  - Services: 8 (base invoice, revenue, payment, transaction, commission, tracking, recurring schedule, recurring invoice generation)")

	return nil
}

// clearanceGateAdapter satisfies financialServices.ClearanceGate over the shared
// feature flags + the financial payment-method catalog, so the invoice-settlement
// path applies the SAME async-clearance decision as schedule-mode: stage
// cheque/bank (settles_async) as pending, settle cash/mobile/card immediately.
type clearanceGateAdapter struct {
	flags   *sharedConfig.FeatureFlags
	catalog *financialServices.PaymentMethodCatalog
}

func (g clearanceGateAdapter) IsAsyncClearanceEnabled() bool {
	return g.flags != nil && g.flags.IsAsyncPaymentClearanceEnabled()
}

func (g clearanceGateAdapter) IsSynchronousMethod(code string) bool {
	if g.catalog == nil {
		return true
	}
	return g.catalog.IsSynchronousMethod(code)
}

// newPartyAccountRepository builds the party account repository (agency,
// owner, vendor and renter accounts). Account numbers are stored encrypted with
// the same key provider as the owner module's sensitive data, unless
// SENSITIVE_DATA_ENCRYPTION_ENABLED=false. Every repository that reads these
// accounts (financial, and maintenance's vendor sync) is built here so they
// can all decrypt them.
func newPartyAccountRepository(app *bootstrap.Application) (*repositories.PartyAccountRepository, error) {
	enc, err := encryption.NewSensitiveDataEncryptor()
	if err != nil {
		return nil, fmt.Errorf("party account encryption: %w", err)
	}
	return repositories.NewPartyAccountRepository(app.PilotPgxPool, enc), nil
}
