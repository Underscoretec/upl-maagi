package main

// @title MAAGI Real Estate Management API
// @version 1.0.4
// @description Comprehensive API for real estate management in West Africa
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.maagi.com/support
// @contact.email support@maagi.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

// @schemes http https

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	nethttppprof "net/http/pprof"
	"os"
	"time"

	"maagi/cmd/api/bootstrap"
	"maagi/cmd/api/bootstrap/modules"
	migrationDatabase "maagi/internal/infrastructure/database"
	"maagi/internal/infrastructure/seed"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	"maagi/internal/modules/health/infrastructure/population"
	healthMiddleware "maagi/internal/modules/health/interfaces/http/middleware"
	ownerServices "maagi/internal/modules/owner/application/services"
	reportingServices "maagi/internal/modules/reporting/application/services"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/events"
	"maagi/internal/shared/infrastructure/logger"
	"maagi/internal/shared/infrastructure/messaging/outbox"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"

	grpcServer "maagi/internal/grpc/server"

	"github.com/joho/godotenv"
)

// Build-time variables injected via -ldflags
var (
	version   = "dev"
	buildTime = "unknown"
	gitCommit = "unknown"
)

func main() {
	// Dispatch "migrate" subcommand before any heavy initialization.
	// Usage: ./main migrate <up|down|status|version>
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		os.Exit(runMigrate(os.Args[2:]))
	}

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize feature flags from config file + environment variables
	if err := config.InitializeFlags("configs/features/feature_flags.json"); err != nil {
		log.Printf("Warning: could not load feature flags file: %v (using env vars and defaults)", err)
	}
	// Initialize logger
	domainLogger, err := logger.NewDomainLogger("info", cfg.Server.Env)
	if err != nil {
		log.Fatalf("Failed to create logger: %v", err)
	}

	// Connect to database for migrations. Uses GetMigrationDSN() which
	// prefers DB_MIGRATION_USER / DB_MIGRATION_PASSWORD when set (Phase 2
	// of dev/prod role parity), and otherwise falls back to DB_USER /
	// DB_PASSWORD — preserving the historical behaviour where one role
	// did both runtime and migration jobs.
	migrationDB, err := database.NewPostgresConnectionForMigrations(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database for migrations: %v", err)
	}

	// Run database migrations (requires superuser for DDL, CREATE ROLE, etc.)
	gooseConfig := &migrationDatabase.GooseMigrationConfig{
		MigrationDir: "internal/infrastructure/database/migrations",
		UseEmbedded:  true,
		Dialect:      "postgres",
		TableName:    "goose_db_version",
		Verbose:      true,
		AllowMissing: true, // Allow out-of-order migrations (needed when migrations are added after newer ones exist)
	}

	if os.Getenv("SKIP_STARTUP_MIGRATION") == "true" {
		log.Println("⏭️  Skipping startup migrations (SKIP_STARTUP_MIGRATION=true)")
	} else {
		coordinator := migrationDatabase.NewGooseStartupCoordinator(migrationDB, gooseConfig)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		if err := coordinator.ExecuteStartupSequence(ctx); err != nil {
			log.Fatalf("Database initialization failed: %v", err)
		}

		// Log database status
		status, _ := coordinator.GetStartupStatus()
		log.Printf("📊 Database Status: Connected=%v, Infrastructure=%v, Tables=%v, SeedData=%v",
			status["connected"], status["infrastructure_ready"],
			status["tables_ready"], status["seed_data_present"])

		// Seed platform reference data (permission catalog, …) AFTER migrations.
		// Idempotent upsert over the migration/superuser connection: today a no-op
		// over the rows the migration INSERTs already seeded, and the sole source
		// of that data once the baseline cutover archives those migrations.
		refSeedCtx, refSeedCancel := context.WithTimeout(context.Background(), 2*time.Minute)
		if err := seed.NewReferenceSeeder(migrationDB, "configs/reference").SeedAll(refSeedCtx); err != nil {
			refSeedCancel()
			log.Fatalf("Reference data seeding failed: %v", err)
		}
		refSeedCancel()
	}

	// (The former gorm-tag-reflection schema-vs-model boot check was retired with
	// the GORM exit — goose migrations are the schema authority and sqlc validates
	// reads against the real schema.)

	// The application's RLS database access now runs exclusively on the pgx pilot
	// pool (opened below as app.PilotPgxPool); the former GORM app.DB handle was
	// removed in the pool-collapse. When USE_VAULT_DYNAMIC_DB=true, the pool's
	// per-connection credential refresh uses cfg.GetDynamicDBProvider().

	// Start dynamic credential renewal loop (no-op if not enabled)
	cfg.StartDynamicCredentials()
	defer cfg.StopDynamicCredentials()

	// Initialize event system
	eventSystem, err := bootstrap.InitializeEventSystem(cfg, domainLogger)
	if err != nil {
		log.Fatalf("Failed to initialize event system: %v", err)
	}
	defer eventSystem.Close()

	// Create Gin router
	router := bootstrap.SetupRouter(cfg)

	// Create Application container
	app := bootstrap.NewApplication(
		context.Background(),
		cfg,
		router,
		domainLogger,
		eventSystem,
	)

	// Configure execution role for SET ROLE defense in depth (Phase 8.1).
	// When DB_EXECUTION_ROLE is set (e.g. "app_user"), the pgx RLS contexts issue
	// SET LOCAL ROLE before any queries, so the LOGIN role (maagi_app) never
	// touches tables directly.
	if cfg.Database.ExecutionRole != "" {
		database.SetExecutionRole(cfg.Database.ExecutionRole)
		log.Printf("Using DB execution role: %s", cfg.Database.ExecutionRole)
	}

	// Open the application's RLS-fenced pgx pool — the sole app-user DB pool now
	// that the GORM app.DB handle was removed (pool-collapse). It connects as the
	// app login role (subject to RLS); every tenant query on it MUST go through
	// database.RunInTenantTx / InTenantTx / the per-request PgxUoW. Close()d in
	// app.Shutdown.
	//
	// Fatal on failure: all app-user DB access is served exclusively by this pool,
	// so the app must not start without it.
	pilotPool, err := database.NewPilotPgxPool(context.Background(), cfg.GetAppDatabaseDSN(), cfg.GetDynamicDBProvider()) // provider = per-conn Vault cred refresh
	if err != nil {
		log.Fatalf("Failed to open financial sqlc/pgx pool: %v", err)
	}
	app.PilotPgxPool = pilotPool
	// Register the pool for the per-request pgx unit of work (Track C — Phase 2).
	// TenantContextMiddleware then attaches a lazy PgxUoW to every tenant request;
	// it opens a pgx tx only when a migrated handler calls database.RequestTx.
	sharedMiddleware.SetPilotPool(pilotPool)
	log.Println("Opened financial sqlc/pgx pool (Track C)")

	// Open the auth superuser pgx pool — the pgx equivalent of SuperDB. It uses
	// the migration/superuser DSN (same credentials as migrationDB/SuperDB) and
	// never issues SET ROLE, so it bypasses RLS. Auth-owned sqlc repos (session,
	// otp, magic link, passkey, password reset, authz audit, policy, permission
	// cache) run their pre-auth, tenant-less lookups on it. Fatal on failure:
	// login and session creation depend on it once the auth repos are pgx.
	superPool, err := database.NewPilotPgxPool(context.Background(), cfg.GetMigrationDSN(), nil) // static migration creds
	if err != nil {
		log.Fatalf("Failed to open auth superuser pgx pool: %v", err)
	}
	app.SuperPgxPool = superPool
	log.Println("Opened auth superuser pgx pool (bypasses RLS, for pre-auth reads)")

	// Health-scoring population (B2): async-batched api_call_logs writer + inline
	// security_events recorder, both on the RLS-bypassing super pool. Wired into the
	// HealthTelemetry gin middleware in register_routes; flushed in Shutdown.
	app.ApiCallLogWriter = population.NewApiCallLogWriter(superPool, slog.Default())
	app.ApiCallLogWriter.Start()
	app.SecurityEventRecorder = population.NewSecurityEventRecorder(superPool, slog.Default())
	// Register the telemetry middleware on the engine BEFORE routes are registered so
	// it wraps every API route; its deferred recording reads tenant_id/user_id set by
	// the auth middleware deeper in the chain.
	router.Use(healthMiddleware.HealthTelemetry(app.ApiCallLogWriter, app.SecurityEventRecorder))
	log.Println("Started health telemetry (api_call_logs writer + security_events recorder)")

	// Initialize OpenTelemetry observability (early, before other services)
	if err := app.InitializeTelemetry(); err != nil {
		log.Printf("Warning: Failed to initialize telemetry: %v", err)
	}

	// Wire otelgin onto the router now that the tracer provider exists.
	// MUST run after InitializeTelemetry; otelgin captures the provider at
	// middleware-creation time, so wiring earlier leaves a no-op baked in.
	bootstrap.SetupHTTPTracing(router, cfg)

	// Initialize messaging infrastructure (outbox/inbox stores)
	if err := app.InitializeMessaging(); err != nil {
		fatalCleanup(app)
		log.Fatalf("Failed to initialize messaging infrastructure: %v", err)
	}

	// Setup CORS middleware BEFORE registering routes
	// (CRITICAL: Middleware in Gin only applies to routes registered AFTER it)
	bootstrap.SetupMiddleware(router, cfg)

	// Register and initialize all modules (this includes route registration)
	if err := initializeModules(app); err != nil {
		fatalCleanup(app)
		log.Fatalf("Failed to initialize modules: %v", err)
	}

	// Setup Swagger
	bootstrap.SetupSwagger(router, cfg)

	// Start outbox processor
	if err := startOutboxProcessor(app); err != nil {
		fatalCleanup(app)
		log.Fatalf("Failed to start outbox processor: %v", err)
	}

	// Start background schedulers
	if err := startSchedulers(app); err != nil {
		fatalCleanup(app)
		log.Fatalf("Failed to start schedulers: %v", err)
	}

	// Initialize gRPC server if enabled
	var grpcSrv *grpcServer.GRPCServer
	if cfg.FeatureFlags.GRPCServerEnabled {
		log.Println("🔌 Initializing gRPC server...")
		grpcSrv = initializeGRPCServer(app, cfg, eventSystem, domainLogger)
	}

	// Diagnostic pprof listener — opt-in via MAAGI_PPROF_ADDR (e.g. "127.0.0.1:6060").
	// Served on its own mux and port so the profiles are never exposed on the public
	// API port; bind it to loopback. Exposes net/http/pprof, including Go 1.27's
	// "goroutineleak" profile at /debug/pprof/goroutineleak?debug=2 (a GC-backed scan
	// that reports goroutines both blocked and unreachable, i.e. true leaks).
	if addr := os.Getenv("MAAGI_PPROF_ADDR"); addr != "" {
		go func() {
			mux := http.NewServeMux()
			mux.HandleFunc("/debug/pprof/", nethttppprof.Index)
			mux.HandleFunc("/debug/pprof/cmdline", nethttppprof.Cmdline)
			mux.HandleFunc("/debug/pprof/profile", nethttppprof.Profile)
			mux.HandleFunc("/debug/pprof/symbol", nethttppprof.Symbol)
			mux.HandleFunc("/debug/pprof/trace", nethttppprof.Trace)
			log.Printf("🔬 pprof diagnostic listener on %s (/debug/pprof/)", addr)
			srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
			if err := srv.ListenAndServe(); err != nil {
				log.Printf("pprof listener stopped: %v", err)
			}
		}()
	}

	// Start servers
	bootstrap.StartServers(cfg, router, eventSystem, domainLogger, app, grpcSrv)
}

// fatalCleanup closes the already-opened pgx pools before a fatal startup exit.
// log.Fatalf calls os.Exit, which skips deferred cleanup and the graceful
// shutdown in StartServers, so a startup failure after the pools are opened
// (messaging/module/outbox/scheduler init) would otherwise leak those pooled
// connections until Postgres reaps them — and rapid dev restarts stack the
// leaks until max_connections is exhausted (SQLSTATE 53300). Nil-safe so it can
// run before every post-pool fatal regardless of how far startup got.
func fatalCleanup(app *bootstrap.Application) {
	if app == nil {
		return
	}
	if app.PilotPgxPool != nil {
		app.PilotPgxPool.Close()
	}
	if app.SuperPgxPool != nil {
		app.SuperPgxPool.Close()
	}
}

// startOutboxProcessor initializes and starts the outbox processor
func startOutboxProcessor(app *bootstrap.Application) error {
	log.Println("📦 Starting outbox processor...")

	// Configure processor with recommended settings
	// For production, consider using outbox.ProductionProcessorConfig() for LISTEN/NOTIFY
	processorConfig := outbox.DefaultProcessorConfig()
	processorConfig.PollInterval = 1 * time.Second        // Check every second
	processorConfig.BatchSize = 100                       // Process up to 100 events at once
	processorConfig.MaxRetries = 3                        // Retry failed events up to 3 times
	processorConfig.CleanupEnabled = true                 // Enable automatic cleanup
	processorConfig.CleanupInterval = 1 * time.Hour       // Cleanup every hour
	processorConfig.CleanupRetention = 7 * 24 * time.Hour // Keep events for 7 days

	// Create the processor
	processor := outbox.NewOutboxProcessor(
		app.OutboxStore,
		app.GetEventBus(),
		processorConfig,
		app.Logger,
	)

	// Store processor reference for shutdown
	app.OutboxProcessor = processor

	// Start the processor
	processor.Start(app.GetContext())

	// If LISTEN/NOTIFY is enabled, start the listener
	if processorConfig.UseListenNotify {
		log.Println("📡 Enabling PostgreSQL LISTEN/NOTIFY for zero-polling event processing...")

		// Get DSN from config for the listener
		dsn := app.Config.GetDatabaseDSN()

		listener := outbox.NewOutboxListener(
			processor,
			app.Logger,
			dsn,
		)

		if err := listener.Start(app.GetContext()); err != nil {
			app.Logger.Warn(fmt.Sprintf("Failed to start LISTEN/NOTIFY, falling back to polling: %v", err))
		} else {
			log.Printf("✅ LISTEN/NOTIFY enabled (fallback poll: %v)", processorConfig.FallbackPollInterval)
		}
	}

	// Determine which poll interval is actually being used
	actualPollInterval := processorConfig.PollInterval
	if processorConfig.UseListenNotify {
		actualPollInterval = processorConfig.FallbackPollInterval
	}

	log.Printf("✅ Outbox processor started (poll interval: %v, batch size: %d, LISTEN/NOTIFY: %v)",
		actualPollInterval, processorConfig.BatchSize, processorConfig.UseListenNotify)

	return nil
}

// startSchedulers initializes and starts all background schedulers
func startSchedulers(app *bootstrap.Application) error {
	log.Println("⏰ Starting background schedulers...")

	// One River client carries every module's background jobs (financial sweeps and rolling invoices,
	// messaging, tasks, entitlement, scheduling, tax, rental). River runs periodic jobs only on its
	// elected leader — one per schema — so one client per module left all but the leading module's
	// periodic jobs unscheduled. Modules registered their jobs during Startup.
	if err := modules.StartRiverJobs(app); err != nil {
		return fmt.Errorf("failed to start background jobs: %w", err)
	}

	log.Println("✅ All schedulers started successfully")
	return nil
}

// initializeGRPCServer creates and configures the gRPC server
func initializeGRPCServer(app *bootstrap.Application, cfg *config.Config, eventSystem *events.EventSystem, logger domain.Logger) *grpcServer.GRPCServer {
	logger.Info("Initializing gRPC server with module services...")

	// Get modules from registry
	authModule := app.ModuleRegistry.GetModule("Auth").(*modules.AuthModule)
	userModule := app.ModuleRegistry.GetModule("User").(*modules.UserModule)
	rentalModule := app.ModuleRegistry.GetModule("Rental").(*modules.RentalModule)
	notificationModule := app.ModuleRegistry.GetModule("Notification").(*modules.NotificationModule)
	financialModule := app.ModuleRegistry.GetModule("Financial").(*modules.FinancialModule)
	propertyModule := app.ModuleRegistry.GetModule("Property").(*modules.PropertyModule)

	// Get services from modules
	authService := authModule.GetAuthService()
	authzService := authModule.GetAuthorizationService()
	userService := userModule.GetUserService()
	notificationService := notificationModule.GetNotificationService()
	renterProfileService := rentalModule.GetRenterProfileService()
	paymentService := financialModule.GetPaymentService()
	invoiceService := financialModule.GetBaseInvoiceService()
	propertyService := propertyModule.GetBasePropertyService()
	listingService := propertyModule.GetListingService()

	// Initialize metrics if needed for traffic split ratio
	if cfg.FeatureFlags.EnableMetrics {
		// Note: Metrics initialization would go here if needed
		logger.Info("gRPC metrics enabled", domain.Field{Key: "traffic_percent", Value: cfg.FeatureFlags.GRPCTrafficPercent})
	}

	// Create gRPC server configuration
	grpcConfig := grpcServer.DefaultGRPCServerConfig()
	if cfg.GRPC.Port > 0 {
		grpcConfig.Port = cfg.GRPC.Port
	} else {
		grpcConfig.Port = 9090 // Default gRPC port
	}

	// Create gRPC server with all required services
	grpcSrv := grpcServer.NewGRPCServer(
		grpcConfig,
		logger,
		paymentService,
		invoiceService,
		authService,
		authzService,
		notificationService,
		userService,
		renterProfileService,
		propertyService,
		listingService,
	)

	logger.Info("gRPC server initialized successfully",
		domain.Field{Key: "port", Value: grpcConfig.Port},
		domain.Field{Key: "metrics_enabled", Value: cfg.FeatureFlags.EnableMetrics},
	)

	return grpcSrv
}

// tenantStatusCacheInvalidator implements domain.EventHandler to evict
// cached tenant status entries when tenants are suspended, activated, or deleted.
type tenantStatusCacheInvalidator struct {
	eventType string
	cache     interface{ Invalidate(tenantID string) }
}

func (h *tenantStatusCacheInvalidator) Handle(_ context.Context, event domain.DomainEvent) error {
	h.cache.Invalidate(event.GetAggregateID().String())
	log.Printf("Tenant status cache invalidated for %s (event: %s)", event.GetAggregateID().String(), h.eventType)
	return nil
}

func (h *tenantStatusCacheInvalidator) GetEventType() string {
	return h.eventType
}

// ownerStatementSupersederAdapter bridges *ownerServices.OwnerStatementService
// to the rental package's OwnerStatementSuperseder interface. The rental
// interface declares Supersede returning (interface{}, error) to avoid
// importing the owner SupersedeResult type — this adapter discards the result
// (rental's Reverse only checks for error).
type ownerStatementSupersederAdapter struct {
	svc *ownerServices.OwnerStatementService
}

func (a *ownerStatementSupersederAdapter) FindIssuedStatementForPayment(
	ctx context.Context, paidDate time.Time, leaseID, tenantID domain.ID,
) (*domain.ID, error) {
	return a.svc.FindIssuedStatementForPayment(ctx, paidDate, leaseID, tenantID)
}

func (a *ownerStatementSupersederAdapter) Supersede(
	ctx context.Context, originalStatementID, actorID, tenantID domain.ID, reason string,
) (interface{}, error) {
	return a.svc.Supersede(ctx, originalStatementID, actorID, tenantID, reason)
}

// ─── Financial Control Center (Build 2) adapters ───────────────────────────
//
// Both wrap financial services built inside FinancialModule.RegisterRoutes
// (financial_routes.go), which runs AFTER every module's Startup — so, like
// ownerStatementSupersederAdapter above and the FinancialReportsProvider/
// PayeeResolver wiring, these are defined here (not in
// cmd/api/bootstrap/modules/kpi_adapters.go) and wired in init_modules.go
// AFTER registerModuleRoutes(app). See control_center_ports.go's header
// comment for the full rationale.

// collectionsKPIReaderAdapter wraps *financialServices.CollectionsService to
// satisfy reportingServices.CollectionsKPIReader for the Financial Control
// Center's FundsInTransit/ReconciledReceipts/Receivables.ToMatch blocks.
type collectionsKPIReaderAdapter struct {
	svc *financialServices.CollectionsService
}

func newCollectionsKPIReaderAdapter(svc *financialServices.CollectionsService) reportingServices.CollectionsKPIReader {
	return &collectionsKPIReaderAdapter{svc: svc}
}

// controlCenterInTransitPageSize bounds the Go-side ListCollections pass
// GetCollectionsKPIs uses below to re-derive a PERIOD-scoped InTransit
// bucket. A known Phase-1 approximation — same precedent as
// GetBlockedDisbursements' PageSize(100) cap below and
// DisbursementService.GetKPIAggregate's doc comment — rather than a new SQL
// query (financial's own GetKPIs query keeps InTransit UNBOUNDED by design,
// for the Collections page's own current-queue semantics; see
// collections.sql's header comment, which this adapter deliberately does
// NOT change).
const controlCenterInTransitPageSize = 500

func (a *collectionsKPIReaderAdapter) GetCollectionsKPIs(
	ctx context.Context, tenantID domain.ID, periodFrom, periodTo time.Time,
) (reportingServices.CollectionsKPISummary, error) {
	totals, err := a.svc.GetKPIs(ctx, tenantID, periodFrom, periodTo)
	if err != nil {
		return reportingServices.CollectionsKPISummary{}, err
	}

	// Fix 1 (finance-control-center-and-clearance.md): re-derive InTransit
	// scoped to [periodFrom, periodTo] by payment date — financial's own
	// GetKPIs call above intentionally keeps InTransit UNBOUNDED (it backs
	// the Collections page's own "current queue" semantics, not the Control
	// Center's month navigation). ListCollections' "exceptions"-free,
	// date-filtered pass gives the SAME predicate
	// (status IN pending/processing/on_hold, derived server-side as
	// clearance_state="in_transit") already scoped by payment_date — a
	// Go-side re-filter, no new SQL query. A failing pass leaves InTransit at
	// financial's unbounded value rather than failing the whole read.
	if resp, listErr := a.svc.ListCollections(ctx, tenantID, financialServices.ListCollectionsRequest{
		DateFrom: &periodFrom, DateTo: &periodTo, Page: 1, PageSize: controlCenterInTransitPageSize,
	}); listErr == nil {
		var inTransitAmount, inTransitCount int64
		for _, it := range resp.Items {
			if it.ClearanceState == "in_transit" {
				inTransitAmount += it.Amount
				inTransitCount++
			}
		}
		totals.InTransitAmount, totals.InTransitCount = inTransitAmount, inTransitCount
	}

	return reportingServices.CollectionsKPISummary{
		ReceivedThisMonthAmount: totals.ReceivedThisMonthAmount,
		ReceivedThisMonthCount:  totals.ReceivedThisMonthCount,
		InTransitAmount:         totals.InTransitAmount,
		InTransitCount:          totals.InTransitCount,
		ToBeMatchedAmount:       totals.ToBeMatchedAmount,
		ToBeMatchedCount:        totals.ToBeMatchedCount,
		ReconciledAmount:        totals.ReconciledAmount,
		ReconciledCount:         totals.ReconciledCount,
		ReadyToPayAmount:        totals.ReadyToPayAmount,
		ReadyToPayCount:         totals.ReadyToPayCount,
		Currency:                totals.Currency,
	}, nil
}

// GetCollectionsExceptions satisfies reportingServices.CollectionsKPIReader's
// row-level exceptions read for the Control Center's priority-exceptions
// table, scoped to [periodFrom, periodTo] (Fix 1). Reuses
// CollectionsService.ListCollections with Tab: "exceptions"
// (financial/application/services/collections_service.go) rather than a new
// query — that tab's predicate (flagged OR status IN failed/disputed) is
// exactly the Collections-side exceptions population; see collections.sql's
// tab-filter comment.
func (a *collectionsKPIReaderAdapter) GetCollectionsExceptions(
	ctx context.Context, tenantID domain.ID, periodFrom, periodTo time.Time, limit int,
) ([]reportingServices.ControlCenterExceptionItem, int, error) {
	resp, err := a.svc.ListCollections(ctx, tenantID, financialServices.ListCollectionsRequest{
		Tab: "exceptions", DateFrom: &periodFrom, DateTo: &periodTo, Page: 1, PageSize: limit,
	})
	if err != nil {
		return nil, 0, err
	}
	items := make([]reportingServices.ControlCenterExceptionItem, 0, len(resp.Items))
	for _, it := range resp.Items {
		itemType := "fund_transfer"
		if it.ClearanceState == "flagged" {
			itemType = "receipt"
		}
		items = append(items, reportingServices.ControlCenterExceptionItem{
			Type:        itemType,
			Amount:      it.Amount,
			Currency:    it.Currency,
			Responsible: it.PayerName,
			OccurredAt:  it.Date,
		})
	}
	return items, int(resp.Total), nil
}

// disbursementKPIReaderAdapter wraps *financialServices.DisbursementService
// to satisfy reportingServices.DisbursementKPIReader for the Financial
// Control Center's AmountToPay/Payables blocks.
type disbursementKPIReaderAdapter struct {
	svc *financialServices.DisbursementService
}

func newDisbursementKPIReaderAdapter(svc *financialServices.DisbursementService) reportingServices.DisbursementKPIReader {
	return &disbursementKPIReaderAdapter{svc: svc}
}

func (a *disbursementKPIReaderAdapter) GetDisbursementKPIs(
	ctx context.Context, tenantID domain.ID, periodFrom, periodTo time.Time,
) (reportingServices.DisbursementKPISummary, error) {
	// Fix 1 (finance-control-center-and-clearance.md): scope every bucket to
	// disbursements created within [periodFrom, periodTo] via
	// GetKPIAggregateForPeriod (DisbursementFilters.DateFrom/DateTo —
	// created_at), rather than the always-unbounded GetKPIAggregate.
	agg, err := a.svc.GetKPIAggregateForPeriod(ctx, tenantID, &periodFrom, &periodTo)
	if err != nil {
		return reportingServices.DisbursementKPISummary{}, err
	}
	return reportingServices.DisbursementKPISummary{
		PendingSignatureCount:    agg.PendingSignatureCount,
		PendingSignatureTotal:    agg.PendingSignatureTotal,
		PendingDepositCount:      agg.PendingDepositCount,
		PendingDepositTotal:      agg.PendingDepositTotal,
		PendingConfirmationCount: agg.PendingConfirmationCount,
		PendingConfirmationTotal: agg.PendingConfirmationTotal,
		PendingValidationCount:   agg.PendingValidationCount,
		PendingValidationTotal:   agg.PendingValidationTotal,
		BlockedCount:             agg.BlockedCount,
		BlockedTotal:             agg.BlockedTotal,
		Currency:                 agg.Currency,

		OwnersReadyCount:             agg.OwnersReadyCount,
		SuppliersReadyCount:          agg.SuppliersReadyCount,
		BatchesAwaitingApprovalCount: agg.BatchesAwaitingApprovalCount,
	}, nil
}

// GetBlockedDisbursements satisfies reportingServices.DisbursementKPIReader's
// row-level exceptions read for the Control Center's priority-exceptions
// table: owner/vendor disbursements in status=failed whose created_at falls
// in [periodFrom, periodTo] (Fix 1), newest-failed first. Reuses
// DisbursementService.List (the same List already backing GetKPIAggregate
// above) with a Status + DateFrom/DateTo filter rather than a new query;
// List has no "payee_type IN (...)" filter, so owner/vendor selection and the
// true matching total are both derived in Go from the fetched page — same
// Phase-1 PageSize cap (100) GetKPIAggregate already accepts as a known
// approximation (disbursement_service.go's GetKPIAggregate doc comment).
func (a *disbursementKPIReaderAdapter) GetBlockedDisbursements(
	ctx context.Context, tenantID domain.ID, periodFrom, periodTo time.Time, limit int,
) ([]reportingServices.ControlCenterExceptionItem, int, error) {
	failed := financialDomain.DisbursementStatusFailed
	disbursements, _, err := a.svc.List(ctx, financialDomain.DisbursementFilters{
		Status: &failed, Page: 1, PageSize: 100, DateFrom: &periodFrom, DateTo: &periodTo,
	}, tenantID)
	if err != nil {
		return nil, 0, err
	}

	matchingTotal := 0
	items := make([]reportingServices.ControlCenterExceptionItem, 0, limit)
	for _, d := range disbursements {
		if d.PayeeType != financialDomain.PayeeTypeOwner && d.PayeeType != financialDomain.PayeeTypeVendor {
			continue
		}
		matchingTotal++
		if len(items) >= limit {
			continue
		}

		itemType := "supplier_invoice"
		if d.PayeeType == financialDomain.PayeeTypeOwner {
			itemType = "owner_payment"
		}

		name := d.PayeeID.String()
		if d.PayeeSnapshot != nil {
			var snap map[string]interface{}
			if jsonErr := json.Unmarshal(d.PayeeSnapshot, &snap); jsonErr == nil {
				if n, ok := snap["name"].(string); ok && n != "" {
					name = n
				}
			}
		}

		occurredAt := d.CreatedAt
		if d.FailedAt != nil {
			occurredAt = *d.FailedAt
		}

		items = append(items, reportingServices.ControlCenterExceptionItem{
			Type:        itemType,
			Amount:      d.Amount.Amount,
			Currency:    d.Amount.Currency,
			Responsible: name,
			OccurredAt:  occurredAt,
		})
	}
	return items, matchingTotal, nil
}
