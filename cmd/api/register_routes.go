package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"maagi/cmd/api/bootstrap"
	"maagi/cmd/api/bootstrap/modules"
	auditServices "maagi/internal/modules/audit/application/services"
	auditRepositories "maagi/internal/modules/audit/infrastructure/repositories"
	authServices "maagi/internal/modules/auth/application/services"
	authEmail "maagi/internal/modules/auth/infrastructure/email"
	authRepos "maagi/internal/modules/auth/infrastructure/repositories"
	authHandlers "maagi/internal/modules/auth/interfaces/http/handlers"
	authMiddlewarePkg "maagi/internal/modules/auth/interfaces/http/middleware"
	healthRoutes "maagi/internal/modules/health/interfaces/http/routes"
	ownerStatementsAdapter "maagi/internal/modules/owner/infrastructure/adapters/statements"
	rentalStatementsAdapter "maagi/internal/modules/rental/infrastructure/adapters/statements"
	rentalRepos "maagi/internal/modules/rental/infrastructure/repositories"
	tenantDomain "maagi/internal/modules/tenant/domain"
	tenantRepos "maagi/internal/modules/tenant/infrastructure/repositories"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/events"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
	"maagi/internal/shared/statements"
	statementsHttp "maagi/internal/shared/statements/http"

	grpcMetrics "maagi/internal/grpc/metrics"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// registerModuleRoutes registers HTTP routes for all modules
func registerModuleRoutes(app *bootstrap.Application) error {
	log.Println("🔧 Registering module routes...")

	// Get modules from registry
	authModule := app.ModuleRegistry.GetModule("Auth").(*modules.AuthModule)
	userModule := app.ModuleRegistry.GetModule("User").(*modules.UserModule)
	tenantModule := app.ModuleRegistry.GetModule("Tenant").(*modules.TenantModule)
	propertyModule := app.ModuleRegistry.GetModule("Property").(*modules.PropertyModule)
	ownerModule := app.ModuleRegistry.GetModule("Owner").(*modules.OwnerModule)
	financialModule := app.ModuleRegistry.GetModule("Financial").(*modules.FinancialModule)
	documentsModule := app.ModuleRegistry.GetModule("Documents").(*modules.DocumentsModule)
	rentalModule := app.ModuleRegistry.GetModule("Rental").(*modules.RentalModule)
	notificationModule := app.ModuleRegistry.GetModule("Notification").(*modules.NotificationModule)
	filesModule := app.ModuleRegistry.GetModule("Files").(*modules.FilesModule)
	realtimeModule := app.ModuleRegistry.GetModule("Realtime").(*modules.RealtimeModule)

	// Get services from modules for route registration
	authService := authModule.GetAuthService()
	authzService := authModule.GetAuthorizationService()
	authMiddleware := authModule.GetAuthMiddleware()
	userActivityService := userModule.GetUserActivityService()
	ownerRepo := ownerModule.GetOwnerRepository()

	// === Property Module Routes ===
	log.Println("📦 Registering property routes...")
	// Pattern B: Module creates handlers and manages route registration
	// Pass owner repository for proper user_id to owner_id lookup when user is a property owner
	if err := propertyModule.RegisterRoutes(app, userActivityService, ownerRepo, authService, authzService); err != nil {
		return fmt.Errorf("failed to register property routes: %w", err)
	}

	// === Owner Module Routes ===
	log.Println("📦 Registering owner routes...")
	// Pattern B: Module creates handlers and manages route registration
	// Pass property handler for RESTful property routes under /owners/:id/properties
	propertyHandler := propertyModule.GetPropertyHandler()
	if err := ownerModule.RegisterRoutes(app, propertyHandler, userActivityService, authService, authzService); err != nil {
		return fmt.Errorf("failed to register owner routes: %w", err)
	}

	// === Statements Read Seam (shared, cross-cutting) ===
	// Owner (persisted aggregate, step 1) + renter (computed, step 2) — see
	// docs/proposals/agency/renter-statements-and-document-culture.md §6.
	log.Println("📦 Registering statements routes...")
	if err := registerStatementsRoutes(app, ownerModule, rentalModule, authMiddleware); err != nil {
		return fmt.Errorf("failed to register statements routes: %w", err)
	}

	// === Financial Module Routes ===
	log.Println("📦 Registering financial routes...")
	// Pattern B: Module creates handlers and manages route registration
	if err := financialModule.RegisterRoutes(app, authService, authzService, userActivityService); err != nil {
		return fmt.Errorf("failed to register financial routes: %w", err)
	}

	// === Documents Module Routes ===
	log.Println("📦 Registering documents routes...")
	// Pattern B: Module creates handlers and manages route registration
	if err := documentsModule.RegisterRoutes(app, authService, authzService, userActivityService); err != nil {
		return fmt.Errorf("failed to register documents routes: %w", err)
	}

	// === Notification Module Routes ===
	log.Println("📦 Registering notification routes...")
	// Pattern B: Module creates handlers and manages route registration
	if err := notificationModule.RegisterRoutes(app, authService, authzService); err != nil {
		return fmt.Errorf("failed to register notification routes: %w", err)
	}

	// === Files Module Routes ===
	log.Println("📦 Registering file routes...")
	if err := filesModule.RegisterRoutes(app, authMiddleware); err != nil {
		return fmt.Errorf("failed to register file routes: %w", err)
	}

	// === Entitlement Module Routes (subscription-plan usage) ===
	log.Println("📦 Registering entitlement routes...")
	if entMod, ok := app.ModuleRegistry.GetModule("Entitlement").(*modules.EntitlementModule); ok {
		if err := entMod.RegisterRoutes(app, authMiddleware); err != nil {
			return fmt.Errorf("failed to register entitlement routes: %w", err)
		}
	}

	// === Engagement Module Routes ===
	log.Println("📦 Registering engagement routes...")
	engagementModule := app.ModuleRegistry.GetModule("Engagement").(*modules.EngagementModule)
	if err := engagementModule.RegisterRoutes(app, authMiddleware); err != nil {
		return fmt.Errorf("failed to register engagement routes: %w", err)
	}

	// === Sales Module Routes ===
	log.Println("📦 Registering sales routes...")
	salesModule := app.ModuleRegistry.GetModule("Sales").(*modules.SalesModule)
	if err := salesModule.RegisterRoutes(app, authMiddleware); err != nil {
		return fmt.Errorf("failed to register sales routes: %w", err)
	}

	// === Rental Module Routes ===
	log.Println("📦 Registering rental routes...")
	// Pattern B: Module creates handlers and manages route registration
	if err := rentalModule.RegisterRoutes(app, authMiddleware); err != nil {
		return fmt.Errorf("failed to register rental routes: %w", err)
	}

	// === Maintenance Module Routes ===
	// Routes are registered during module Startup phase (Alternative 1+ pattern)
	log.Println("✅ Maintenance routes registered during module startup")

	// === Tenant Module Routes ===
	log.Println("📦 Registering tenant routes...")
	onboardingProgressService := userModule.GetOnboardingProgressService()
	if err := tenantModule.RegisterRoutes(app, onboardingProgressService, authMiddleware.RequireAuth()); err != nil {
		return fmt.Errorf("failed to register tenant routes: %w", err)
	}

	// === Realtime Module Routes ===
	log.Println("📦 Registering realtime routes (WebSocket /ws)...")
	if err := realtimeModule.RegisterRoutes(app, app.Router, authMiddleware); err != nil {
		return fmt.Errorf("failed to register realtime routes: %w", err)
	}

	// === Auth Module Routes ===
	// Auth routes need cross-module dependencies, so we register them here
	if err := registerAuthRoutes(app, authModule, userModule, tenantModule, notificationModule); err != nil {
		return fmt.Errorf("failed to register auth routes: %w", err)
	}

	// === User Module Routes ===
	// User management and role routes
	log.Println("📦 Registering user and role routes...")
	if err := userModule.RegisterRoutes(app, authMiddleware); err != nil {
		return fmt.Errorf("failed to register user routes: %w", err)
	}

	// Team invitation routes (requires auth service for token generation)
	log.Println("📦 Registering team invitation routes...")
	authenticationService := authModule.GetAuthenticationService()
	if err := userModule.RegisterInvitationRoutes(app, authMiddleware, authenticationService); err != nil {
		return fmt.Errorf("failed to register invitation routes: %w", err)
	}

	// === Bulk Import Routes ===
	// NOTE: Import routes are now registered in ImportModule.Startup()
	// using the new registry-based architecture (Phase 1 refactoring complete)
	// OLD system (registerBulkImportRoutes) is deprecated and will be removed in cleanup phase
	log.Println("📦 Import routes registered by Import module (new system)")

	// === Events Module Routes ===
	log.Println("📦 Registering Events module routes...")
	eventsModule := app.ModuleRegistry.GetModule("Events").(*modules.EventsModule)
	if err := eventsModule.RegisterRoutes(app); err != nil {
		return fmt.Errorf("failed to register events routes: %w", err)
	}

	// === Scheduling Module Routes ===
	log.Println("📅 Registering Scheduling module routes...")
	schedulingModule := app.ModuleRegistry.GetModule("Scheduling").(*modules.SchedulingModule)
	if err := schedulingModule.RegisterRoutes(app); err != nil {
		return fmt.Errorf("failed to register scheduling routes: %w", err)
	}

	// === Messaging Module Routes ===
	log.Println("💬 Registering Messaging module routes...")
	messagingModule := app.ModuleRegistry.GetModule("Messaging").(*modules.MessagingModule)
	if err := messagingModule.RegisterRoutes(app, authMiddleware); err != nil {
		return fmt.Errorf("failed to register messaging routes: %w", err)
	}

	// === OCR Module Routes (Phase 10) ===
	log.Println("🔎 Registering OCR module routes...")
	ocrModule := app.ModuleRegistry.GetModule("OCR").(*modules.OCRModule)
	if err := ocrModule.RegisterRoutes(app); err != nil {
		return fmt.Errorf("failed to register OCR routes: %w", err)
	}
	// Wire file downloader so OCR can fetch actual file bytes from S3/storage
	if fm, ok := app.ModuleRegistry.GetModule("Files").(*modules.FilesModule); ok && fm.GetFileService() != nil {
		ocrModule.WireFileDownloader(fm.GetFileService())
		log.Println("  - OCR file downloader wired to Files module")
	}

	// === Search Routes ===
	log.Println("🔍 Registering search module routes...")
	searchMod := app.ModuleRegistry.GetModule("Search").(*modules.SearchModule)
	if err := searchMod.RegisterRoutes(app); err != nil {
		return fmt.Errorf("failed to register search routes: %w", err)
	}

	// === Health Monitoring Routes ===
	log.Println("🔧 Setting up health monitoring routes...")

	// Basic health check endpoint (no auth required)
	app.Router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":     "healthy",
			"service":    "MAAGI Real Estate API",
			"version":    version,
			"build_time": buildTime,
			"git_commit": gitCommit,
		})
	})

	// Database health check endpoint (no auth required)
	app.Router.GET("/health/db", func(c *gin.Context) {
		if err := app.PilotPgxPool.Ping(c.Request.Context()); err != nil {
			c.JSON(500, gin.H{"status": "unhealthy", "error": "database ping failed"})
			return
		}

		c.JSON(200, gin.H{"status": "healthy", "database": "connected"})
	})

	// Readiness check — verifies the app can serve traffic (DB reachable)
	app.Router.GET("/health/ready", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		if err := app.PilotPgxPool.Ping(ctx); err != nil {
			c.JSON(503, gin.H{"ready": false, "error": "database ping failed"})
			return
		}

		c.JSON(200, gin.H{"ready": true})
	})

	// Advanced health monitoring routes (with auth). The health services persist
	// via the pgx/sqlc repository (pilot + super pools), so no *sql.DB is needed.
	healthRoutes.SetupHealthRoutes(app.Router, app.Config, authMiddleware.RequireAuth(), app)
	log.Println("✅ Health monitoring routes enabled with authentication")

	// === Metrics Endpoint for Prometheus ===
	log.Println("🔧 Setting up Prometheus metrics endpoint...")
	app.Router.GET("/metrics", func(c *gin.Context) {
		// Get the global gRPC metrics instance
		grpcMetricsInstance := grpcMetrics.GetGlobalMetrics()

		// Set current migration progress (based on gRPC traffic percentage)
		if app.Config.FeatureFlags.GRPCServerEnabled {
			grpcMetricsInstance.SetMigrationProgress(float64(app.Config.FeatureFlags.GRPCTrafficPercent))
		}

		// Combine the default registry (everything registered via promauto / the
		// global registerer, including Go runtime + process metrics and the
		// per-module legacy-verb counters) with the custom registries the gRPC
		// and NATS layers keep separate.
		//
		// The events registry comes FIRST so that on duplicate metric names
		// (the events registry exposes nats_* gauges that the JetStream metrics
		// collector updates, and the default registry can pick up a stale 0 from
		// another path), Gatherers merges deterministically with the events
		// values winning.
		gatherers := prometheus.Gatherers{
			events.GetGlobalEventMetrics().GetRegistry(),
			grpcMetricsInstance.GetRegistry(),
			prometheus.DefaultGatherer,
		}

		handler := promhttp.HandlerFor(gatherers, promhttp.HandlerOpts{})
		handler.ServeHTTP(c.Writer, c.Request)
	})
	log.Println("✅ Prometheus metrics endpoint enabled at /metrics")

	// NOTE: User, Files, Search, Import (NEW), and Realtime modules register their routes
	// directly in their Startup() methods, so no registration needed here

	log.Println("✅ Module routes registered successfully")
	return nil
}

// registerStatementsRoutes wires the shared, read-only statements seam
// (internal/shared/statements): an owner Source adapter over the owner
// module's FinancialRepository, aggregated behind one Reader, exposed at
// GET /api/v1/statements and GET /api/v1/statements/:party_type/:id, both
// gated by agency_financials:view. See
// docs/proposals/agency/renter-statements-and-document-culture.md §6
// (build order step 1 — owner side). The renter computed-statement Source is
// a later increment; statements.NewReader panics on a duplicate PartyType, so
// registering it here is a one-line addition when it lands.
func registerStatementsRoutes(
	app *bootstrap.Application,
	ownerModule *modules.OwnerModule,
	rentalModule *modules.RentalModule,
	authMiddleware *authMiddlewarePkg.AuthMiddleware,
) error {
	ownerSource := ownerStatementsAdapter.NewOwnerStatementSource(ownerModule.GetFinancialRepository())

	// Renter side (build-order step 2) — per-lease summary rows, sourced from
	// the existing LeaseArrearsResolver (NOT the full computed ledger; see
	// docs/proposals/agency/renter-statements-and-document-culture.md §6).
	// NewReader panics on a duplicate PartyType, so this addition is additive
	// and safe.
	renterSource := rentalStatementsAdapter.NewRenterStatementSource(
		rentalRepos.NewLeaseRepositoryWithStoreHydration(app.PilotPgxPool),
		rentalModule.GetRenterProfileRepository(),
		modules.NewRentalLeaseArrearsResolver(app),
	)

	reader := statements.NewReader(ownerSource, renterSource)
	handler := statementsHttp.NewHandler(reader)

	apiV1 := app.Router.Group("/api/v1")
	apiV1.Use(authMiddleware.RequireAuth())
	apiV1.Use(sharedMiddleware.TenantContextMiddleware())

	statementsHttp.RegisterRoutes(apiV1, handler, authMiddleware)

	log.Println("   - GET /api/v1/statements (list, owner + renter party types)")
	log.Println("   - GET /api/v1/statements/:party_type/:id (get one)")
	return nil
}

// registerAuthRoutes creates auth handlers with cross-module dependencies and registers routes
func registerAuthRoutes(
	app *bootstrap.Application,
	authModule *modules.AuthModule,
	userModule *modules.UserModule,
	tenantModule *modules.TenantModule,
	notificationModule *modules.NotificationModule,
) error {
	log.Println("📦 Registering auth routes...")

	// Get services from modules
	authService := authModule.GetAuthService()
	authenticationService := authModule.GetAuthenticationService()
	userRepo := authModule.GetUserRepository()
	roleRepo := authModule.GetRoleRepository()
	userProvisioningService := userModule.GetUserProvisioningService()

	// Get tenant services
	tenantService := tenantModule.GetTenantService()

	// Create auth handler with tenant name resolution. Login runs before any
	// tenant context is set, so the resolver scopes the read via RunInTenantTx(id)
	// on the pilot pool — tenant_isolation resolves the row without superuser (the
	// pgx replacement for the retired SuperDB pluck).
	tenantNameRepo := tenantRepos.NewSqlcTenantRepository(app.PilotPgxPool)
	tenantNameResolver := authHandlers.NewTenantServiceAdapter(func(ctx context.Context, id domain.ID) (string, error) {
		return tenantNameRepo.GetNameByID(ctx, id.String())
	})
	authHandler := authHandlers.NewAuthHandler(authService, userProvisioningService,
		authHandlers.WithTenantNameResolver(tenantNameResolver),
		authHandlers.WithSelfSignupChecker(config.GetGlobalFlags()),
	)

	// Create magic link service and handler
	// Get magic link repository from registry
	magicLinkRepo := app.RepositoryRegistry.Get("auth.magicLink").(*authRepos.PostgresMagicLinkRepository)

	// Create wizard cache (simple in-memory for now)
	wizardCache := bootstrap.NewSimpleMemoryCache()

	// Frontend URL for email links — resolved once from config
	// Config checks FRONTEND_URL first, then EMAIL_BASE_URL, then defaults to localhost
	frontendURL := app.Config.GetFrontendURL()

	// Create magic link email service using the notification module's email service
	// This uses the SMTP-based email service with proper templates
	magicLinkEmailService := authEmail.NewMagicLinkEmailService(
		notificationModule.GetEmailService(),
		userRepo,
		app.Logger,
		frontendURL,
	)

	// Create magic link service
	magicLinkService := authServices.NewMagicLinkService(
		magicLinkRepo,
		userRepo,
		roleRepo,
		tenantService,
		magicLinkEmailService,
		authenticationService,
		wizardCache,
		app.Logger,
		frontendURL,
	)

	// Create magic link handler with tenant name resolution
	magicLinkHandler := authHandlers.NewMagicLinkHandler(magicLinkService, userRepo,
		authHandlers.WithMagicLinkTenantNameResolver(tenantNameResolver),
		authHandlers.WithMagicLinkSelfSignupChecker(config.GetGlobalFlags()),
	)

	// Wire up magic link validator for team invitation service
	// This enables magic link authentication for invitation acceptance
	teamInvitationService := userModule.GetTeamInvitationService()
	teamInvitationService.SetMagicLinkValidator(magicLinkService)
	log.Println("✅ Magic link validator wired to team invitation service")

	// Get tenant repo from registry (used by multiple services below)
	tenantRepo := app.RepositoryRegistry.Get("tenant.tenant").(tenantDomain.TenantRepository)

	// Wire tenant language lookup for invitation email locale fallback
	tenantLangAdapter := modules.NewTenantLanguageAdapter(tenantRepo)
	teamInvitationService.SetTenantLanguageLookup(tenantLangAdapter)

	// Auth repos run on the superuser pgx pool (SuperPgxPool): auth flows execute
	// before tenant context is set, so they bypass RLS via database.RunInSuperTx —
	// the pgx equivalent of the GORM SuperDB path they replaced (GORM-exit Phase 1).

	// Create passkey service and handler
	passkeyCredentialRepo := authRepos.NewPasskeyCredentialRepository(app.SuperPgxPool)
	passkeySessionRepo := authRepos.NewPasskeySessionRepository(app.SuperPgxPool)
	sessionRepo := authRepos.NewSessionRepository(app.SuperPgxPool)

	passkeyService, err := authServices.NewPasskeyService(
		passkeyCredentialRepo,
		passkeySessionRepo,
		userRepo,
		sessionRepo,
		tenantRepo,
		authenticationService,
		app.Logger,
		authServices.PasskeyConfig{
			RPDisplayName: app.Config.Passkey.RPDisplayName,
			RPID:          app.Config.Passkey.RPID,
			RPOrigins:     app.Config.Passkey.RPOrigins,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to create passkey service: %w", err)
	}

	passkeyHandler := authHandlers.NewPasskeyHandler(passkeyService,
		authHandlers.WithPasskeyTenantNameResolver(tenantNameResolver),
	)

	// Create tenant switching service and handler
	crossTenantAccessRepo := app.RepositoryRegistry.Get("user.crossTenantAccess").(userDomain.CrossTenantAccessRepository)

	tenantSwitchingService := authServices.NewTenantSwitchingService(
		userRepo,
		tenantRepo,
		crossTenantAccessRepo,
		app.Config.JWT.Secret,
		app.Config.JWT.ExpiresIn,
		app.Logger,
		authServices.WithAuthUserRepo(userRepo),
		authServices.WithTenantSwitchReader(authRepos.NewTenantSwitchReader(app.SuperPgxPool)), // SECURITY DEFINER tenant lookups (bypasses RLS)
	)

	tenantSwitchingHandler := authHandlers.NewTenantSwitchingHandler(
		tenantSwitchingService,
		app.Logger,
	)

	// Create discovery service and handler for unified auth UX
	discoveryService := authServices.NewDiscoveryService(userRepo, passkeyCredentialRepo,
		authServices.WithDiscoveryTenantRepo(tenantRepo),
		authServices.WithDiscoveryTenantReader(authRepos.NewTenantLoginReader(app.SuperPgxPool, app.Logger)),
	)
	discoveryHandler := authHandlers.NewDiscoveryHandler(discoveryService)

	// Create OTP service and handler for SMS authentication (unified auth UX)
	otpRepo := authRepos.NewOTPRepository(app.SuperPgxPool)
	smsService := notificationModule.GetSMSService()
	otpService := authServices.NewOTPService(otpRepo, userRepo, smsService, authenticationService, app.Logger)
	otpService.SetPhoneAccountReader(authRepos.NewPhoneAccountReader(app.SuperPgxPool)) // cross-agency account lookup by phone (bypasses RLS)
	otpHandler := authHandlers.NewOTPHandler(otpService,
		authHandlers.WithOTPTenantNameResolver(tenantNameResolver),
	)

	// Create audit service and middleware.
	// Audit uses the superuser pgx pool (bypasses RLS) because audit events are
	// written for unauthenticated requests (e.g. failed login) where no tenant
	// context exists. SuperPgxPool is opened (fatal-on-failure) at startup, the same
	// pool the auth sqlc repos use. Fully sqlc/pgx since the GORM-exit §3 migration.
	auditRepo := auditRepositories.NewPostgresAuditRepository(app.SuperPgxPool, app.Logger)
	auditEnricher := auditServices.NewAuditEventEnricher(app.Logger)
	auditValidator := auditServices.NewAuditEventValidator(app.Logger)
	auditService := auditServices.NewAuditService(auditRepo, auditEnricher, auditValidator, app.Logger)
	auditMiddleware := sharedMiddleware.AuditMiddleware(auditService)

	// Create password reset handler
	passwordResetHandler := authHandlers.NewPasswordResetHandler(authModule.GetPasswordResetService())

	// Register auth routes
	if routeErr := authModule.RegisterRoutes(app, authHandler, magicLinkHandler, passkeyHandler, tenantSwitchingHandler, discoveryHandler, otpHandler, passwordResetHandler, auditMiddleware); routeErr != nil {
		return fmt.Errorf("failed to register auth routes: %w", routeErr)
	}

	log.Println("✅ Auth routes registered successfully")
	return nil
}

// registerEventHandlers registers event handlers for modules
func registerEventHandlers(app *bootstrap.Application, userModule *modules.UserModule) error {
	log.Println("🔧 Registering event handlers...")

	// Get owner module to access propertyOwnerRepo for property event handlers
	ownerModule := app.ModuleRegistry.GetModule("Owner").(*modules.OwnerModule)
	propertyOwnerRepo := ownerModule.GetPropertyOwnerRepository()

	// Initialize EventSystem with property event handlers
	if err := app.EventSystem.Initialize(propertyOwnerRepo, app.InboxStore); err != nil {
		return fmt.Errorf("failed to initialize event system: %w", err)
	}

	// Register User module event handlers
	if err := userModule.RegisterEventHandlers(app); err != nil {
		return fmt.Errorf("failed to register user event handlers: %w", err)
	}

	// Register Messaging module event handlers for announcement delivery
	messagingModule := app.ModuleRegistry.GetModule("Messaging").(*modules.MessagingModule)
	notificationModule := app.ModuleRegistry.GetModule("Notification").(*modules.NotificationModule)
	authModule := app.ModuleRegistry.GetModule("Auth").(*modules.AuthModule)
	rentalModule := app.ModuleRegistry.GetModule("Rental").(*modules.RentalModule)

	if err := messagingModule.RegisterEventHandlers(
		app,
		notificationModule.GetEmailService(),
		notificationModule.GetSMSService(),
		authModule.GetUserRepository(),
		rentalModule.GetRentalRepository().Leases(),
		app.Config.GetFrontendURL(),
	); err != nil {
		return fmt.Errorf("failed to register messaging event handlers: %w", err)
	}

	// Register Tax module event handlers for payment reminders
	taxModule := app.ModuleRegistry.GetModule("Tax").(*modules.TaxModule)
	if err := taxModule.RegisterEventHandlers(app); err != nil {
		return fmt.Errorf("failed to register tax event handlers: %w", err)
	}

	// Initialize password reset email service (needed for email handlers)
	// The user repository from auth module implements PasswordResetUserRepository interface
	authModule.InitializePasswordResetEmailService(
		app,
		notificationModule.GetEmailService(),
		authModule.GetUserRepository(),
		app.Config.GetFrontendURL(),
	)

	// Register auth event handlers (password reset email handlers)
	if err := authModule.RegisterEventHandlers(app); err != nil {
		return fmt.Errorf("failed to register auth event handlers: %w", err)
	}

	// Register Rental module event handlers: lease activation promotes the renter from upcoming to active
	// (and termination demotes it). The portal-invite email on activation is not enabled here (no email
	// service passed): turning it on sends real emails to renters.
	if err := rentalModule.RegisterEventHandlers(app, app.GetEventBus(), nil, app.Config.GetFrontendURL()); err != nil {
		return fmt.Errorf("failed to register rental event handlers: %w", err)
	}

	// Register Financial module event handlers (settlement processing)
	financialModule := app.ModuleRegistry.GetModule("Financial").(*modules.FinancialModule)
	if err := financialModule.RegisterEventHandlers(app); err != nil {
		return fmt.Errorf("failed to register financial event handlers: %w", err)
	}

	// Register Sales module event handlers (commission posting, auto-listing)
	if salesMod := app.ModuleRegistry.GetModule("Sales"); salesMod != nil {
		if salesModule, ok := salesMod.(*modules.SalesModule); ok {
			if err := salesModule.RegisterEventHandlers(app); err != nil {
				return fmt.Errorf("failed to register sales event handlers: %w", err)
			}
		}
	}

	// Register tenant status cache invalidation on tenant lifecycle events.
	// When a tenant is suspended, activated, or deleted the cached status must be evicted
	// so the middleware picks up the new status within one request instead of waiting for TTL.
	tenantMod := app.ModuleRegistry.GetModule("Tenant").(*modules.TenantModule)
	statusCache := tenantMod.GetTenantStatusCache()

	for _, eventName := range []string{"tenant.suspended", "tenant.activated", "tenant.deleted"} {
		handler := &tenantStatusCacheInvalidator{eventType: eventName, cache: statusCache}
		if err := app.GetEventBus().Subscribe(eventName, handler); err != nil {
			log.Printf("WARNING: failed to subscribe tenant status cache invalidation for %s: %v", eventName, err)
		}
	}

	log.Println("✅ Event handlers registered")
	return nil
}
