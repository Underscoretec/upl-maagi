package modules

import (
	"context"
	"fmt"
	"time"

	"maagi/cmd/api/bootstrap"
	authHandlersPkg "maagi/internal/modules/auth/application/handlers"
	authInterfaces "maagi/internal/modules/auth/application/interfaces"
	authServices "maagi/internal/modules/auth/application/services"
	authCache "maagi/internal/modules/auth/infrastructure/cache"
	authEmail "maagi/internal/modules/auth/infrastructure/email"
	authRepos "maagi/internal/modules/auth/infrastructure/repositories"
	authHttp "maagi/internal/modules/auth/interfaces/http"
	authHandlers "maagi/internal/modules/auth/interfaces/http/handlers"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	tenantRepos "maagi/internal/modules/tenant/infrastructure/repositories"
	userRepos "maagi/internal/modules/user/infrastructure/repositories"
	"maagi/internal/shared/authz"
	sharedRepos "maagi/internal/shared/repositories"

	"github.com/gin-gonic/gin"
)

// AuthModule handles authentication and authorization initialization
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Initialize auth repositories (user, role, session, policy, magic link, password reset)
// - Initialize auth services (authentication, authorization, password reset)
// - Create auth middleware for route protection
// - Register HTTP routes for auth endpoints
// - Manage auth-related event handlers
type AuthModule struct {
	// Core repositories
	userRepo               sharedRepos.UserRepository
	roleRepo               sharedRepos.RoleRepository
	sessionRepo            authInterfaces.SessionRepository
	policyRepo             authInterfaces.PolicyRepository
	magicLinkRepo          *authRepos.PostgresMagicLinkRepository
	passwordResetTokenRepo authInterfaces.PasswordResetTokenRepository

	// Core services
	authService           *authServices.AuthService
	authzService          *authServices.AuthorizationService
	authenticationService *authServices.AuthenticationService
	passwordResetService  *authServices.PasswordResetService

	// Enhanced authorization services (Alternative 4)
	permissionCache *authCache.PostgresPermissionCache

	// Email services
	passwordResetEmailService *authEmail.PasswordResetEmailService

	// HTTP layer
	authMiddleware *authMiddleware.AuthMiddleware
	authHandler    *authHandlers.AuthHandler
}

// NewAuthModule creates a new auth module
func NewAuthModule() *AuthModule {
	return &AuthModule{}
}

// Name returns the module name for logging
func (m *AuthModule) Name() string {
	return "Auth"
}

// Startup initializes the auth module with all dependencies
//
// Initialization flow:
// 1. Create repositories (user, role, session, policy, magic link)
// 2. Register repositories in RepositoryRegistry
// 3. Create core auth services
// 4. Register services in ServiceRegistry
// 5. Create auth middleware
// 6. Create auth HTTP handlers (placeholder - full implementation pending)
// 7. Register HTTP routes (placeholder - full implementation pending)
//
// NOTE: This is a phased implementation. Full route registration and event handlers
// will be added once we've migrated dependent modules (User, Tenant).
func (m *AuthModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Auth module...")

	// === Phase 1: Initialize Repositories ===
	app.Logger.Info("Initializing auth repositories...")

	// Auth repos run before authentication (login, session creation, password
	// reset) — no tenant context is available, so they must bypass RLS, via the
	// superuser pgx pool (SuperPgxPool → database.RunInSuperTx). Phase 2 removed
	// the auth/user duplication: user & role now use the USER module's sqlc repos
	// in RLS-bypass mode (NewSuperUserRepository/NewSuperRoleRepository) — one
	// implementation, two wirings (the user module keeps its RLS-subject wiring).
	m.userRepo = userRepos.NewSuperUserRepository(app.SuperPgxPool)
	m.roleRepo = userRepos.NewSuperRoleRepository(app.SuperPgxPool)
	m.sessionRepo = authRepos.NewSessionRepository(app.SuperPgxPool)
	m.policyRepo = authRepos.NewPolicyRepository(app.SuperPgxPool)
	m.magicLinkRepo = authRepos.NewPostgresMagicLinkRepository(app.SuperPgxPool)
	m.passwordResetTokenRepo = authRepos.NewPasswordResetTokenRepository(app.SuperPgxPool)

	// Register repositories in registry for cross-module access
	app.RepositoryRegistry.MustRegister("auth.user", m.userRepo)
	app.RepositoryRegistry.MustRegister("auth.role", m.roleRepo)
	app.RepositoryRegistry.MustRegister("auth.session", m.sessionRepo)
	app.RepositoryRegistry.MustRegister("auth.policy", m.policyRepo)
	app.RepositoryRegistry.MustRegister("auth.magicLink", m.magicLinkRepo)
	app.RepositoryRegistry.MustRegister("auth.passwordResetToken", m.passwordResetTokenRepo)

	app.Logger.Info("Auth repositories registered successfully")

	// === Phase 2: Initialize Core Services ===
	app.Logger.Info("Initializing auth services...")

	// Tenant repository is needed by auth services (cross-module dependency)
	// For now, create it here - will be moved once TenantModule exists
	tenantRepo := tenantRepos.NewSqlcTenantRepository(app.PilotPgxPool)

	// Create base auth service
	m.authService = authServices.NewAuthService(
		m.userRepo,
		m.roleRepo,
		m.sessionRepo,
		tenantRepo,
		app.Config.JWT.Secret,
		app.Config.JWT.ExpiresIn,
		app.GetEventBus(),
		app.Logger,
		// Registration persists the user + flushes its events to the outbox in ONE
		// pgx transaction on the pilot pool (GORM-exit Phase 3). RegisterUser always
		// carries user.TenantID, so the user module's UserTxWriter (RunInTenantTx +
		// enlisting pilot user repo + SaveEventCtx) applies directly — replacing the
		// retired auth GORM RegistrationTxWriter, whose GORM tx no longer enlisted the
		// now-pgx user repo (writes had split across two connections).
		userRepos.NewUserTxWriter(app.PilotPgxPool, userRepos.NewUserRepository(app.PilotPgxPool), app.OutboxStore),
	)

	// Create authentication service (for magic link and login)
	m.authenticationService = authServices.NewAuthenticationService(
		m.userRepo,
		m.sessionRepo,
		tenantRepo,
		app.Config.JWT.Secret,
		app.Config.JWT.ExpiresIn,
		app.GetEventBus(),
		app.Logger,
	)
	// Wire the RLS-bypassing reader for tenant lookups during multi-tenant login
	tenantLoginReader := authRepos.NewTenantLoginReader(app.SuperPgxPool, app.Logger)
	m.authenticationService.SetTenantReader(tenantLoginReader)
	// The HTTP login/refresh path uses m.authService's own inner AuthenticationService;
	// it must get the same reader or tenant-status checks run under RLS and fail open.
	m.authService.SetTenantReader(tenantLoginReader)

	// Create authorization service
	m.authzService = authServices.NewAuthorizationService(
		m.userRepo,
		m.roleRepo,
		m.policyRepo,
	)

	// === Phase 2b: Initialize Enhanced Authorization Services (Alternative 4) ===
	app.Logger.Info("Initializing enhanced authorization services...")

	// Create permission cache with 15 minute TTL
	m.permissionCache = authCache.NewPostgresPermissionCache(
		app.SuperPgxPool,
		15*time.Minute,
		app.Logger,
	)

	// NOTE: UnifiedAuthorizationService (and its authorization audit log) is retired
	// from the runtime — it was never called on the request path (dormant since the
	// enforced decision is AuthorizationService.CanAccessResource, now overridden by
	// Casbin). The type is kept as the parity oracle for the authz_reconciliation
	// harness. permissionCache remains (used by the request path + registry).

	app.Logger.Info("Enhanced authorization services initialized successfully")

	// === Phase 2c: Initialize Password Reset Service ===
	app.Logger.Info("Initializing password reset service...")

	// Password reset service needs event publisher for async email delivery
	m.passwordResetService = authServices.NewPasswordResetService(
		m.passwordResetTokenRepo,
		m.userRepo,
		app.EventSystem.GetPublisherService(),
		app.Logger,
		app.Config.GetFrontendURL(),
	)

	app.Logger.Info("Password reset service initialized successfully")

	// Register services in registry
	app.ServiceRegistry.MustRegister("auth.authService", m.authService)
	app.ServiceRegistry.MustRegister("auth.authenticationService", m.authenticationService)
	app.ServiceRegistry.MustRegister("auth.authzService", m.authzService)
	app.ServiceRegistry.MustRegister("auth.permissionCache", m.permissionCache)
	app.ServiceRegistry.MustRegister("auth.passwordResetService", m.passwordResetService)

	app.Logger.Info("Auth services registered successfully")

	// === Phase 3: Create Auth Middleware ===
	app.Logger.Info("Creating auth middleware...")

	m.authMiddleware = authMiddleware.NewAuthMiddleware(m.authService, m.authzService)

	// Register middleware in service registry (many modules need it)
	app.ServiceRegistry.MustRegister("auth.middleware", m.authMiddleware)

	app.Logger.Info("Auth middleware created successfully")

	// === Phase 3b: Casbin live shadow (non-enforcing, log-only) ===
	// Build a Casbin enforcer from the live role/permission catalog and install
	// it as the global shadow observer. RequirePermission then computes the
	// Casbin decision alongside the enforced one and logs/metrics any
	// divergence. It NEVER affects the response. The catalog load happens on a
	// background goroutine, so this never blocks startup; on any failure the
	// shadow silently disables itself.
	if authz.ShadowEnabledFromEnv() {
		authz.StartShadow(m.roleRepo, app.Logger)
		app.Logger.Info("Casbin authz shadow starting (non-enforcing; logging divergences)")

		// === Phase 2: Casbin enforcement (default ON, off-able) ===
		// Casbin is now the authoritative decision at RequirePermission unless
		// AUTHZ_CASBIN_ENFORCE_ENABLED is explicitly falsey, with a fail-safe
		// fallback to CanAccessResource whenever the enforcer isn't loaded or
		// can't decide. Requires the shadow above, which builds and installs the
		// enforcer.
		if authz.EnforceEnabledFromEnv() {
			authz.SetEnforceEnabled(true)
			app.Logger.Info("Casbin authz ENFORCEMENT enabled (authoritative at RequirePermission; fail-safe fallback to legacy check)")
		} else {
			app.Logger.Info("Casbin authz enforcement disabled by configuration (shadow-only)")
		}
	} else {
		app.Logger.Info("Casbin authz shadow disabled by configuration")
		if authz.EnforceEnabledFromEnv() {
			app.Logger.Warn("Casbin authz enforcement requested but shadow is disabled; enforcement needs the shadow's enforcer — staying OFF")
		}
	}

	// === Phase 4: HTTP Handlers & Routes (Placeholder) ===
	// NOTE: Full implementation deferred until User and Tenant modules are migrated
	// The following components need cross-module dependencies:
	// - AuthHandler needs UserProvisioningService (from User module)
	// - MagicLinkHandler needs TenantService (from Tenant module)
	// - TenantSwitchingHandler needs UserService (from User module)
	//
	// For now, we register the services so main.go can still create handlers
	// In future iterations, these will be created here

	app.Logger.Info("Auth HTTP setup (partial - handlers/routes managed by main.go)")
	app.Logger.Debug("Auth module HTTP handlers will be fully migrated in Phase 2.2")

	// === Phase 5: Event Handlers (Placeholder) ===
	// NOTE: Event handler registration will be added in Phase 2.2
	// Auth module doesn't currently publish domain events, but authorization
	// events may be added later for audit trails

	app.Logger.Info("Auth module started successfully")
	app.Logger.Info(fmt.Sprintf("  - Repositories: 6 (user, role, session, policy, magicLink, passwordResetToken)"))
	app.Logger.Info(fmt.Sprintf("  - Services: 5 (authService, authenticationService, authzService, permissionCache, passwordResetService)"))
	app.Logger.Info(fmt.Sprintf("  - Middleware: authMiddleware available globally"))

	return nil
}

// RegisterRoutes is a helper to set up auth routes (to be called from main.go for now)
// This will be integrated into Startup() once dependencies are resolved
func (m *AuthModule) RegisterRoutes(
	app *bootstrap.Application,
	authHandler *authHandlers.AuthHandler,
	magicLinkHandler *authHandlers.MagicLinkHandler,
	passkeyHandler *authHandlers.PasskeyHandler,
	tenantSwitchingHandler *authHandlers.TenantSwitchingHandler,
	discoveryHandler *authHandlers.DiscoveryHandler,
	otpHandler *authHandlers.OTPHandler,
	passwordResetHandler *authHandlers.PasswordResetHandler,
	auditMiddleware gin.HandlerFunc,
) error {
	app.Logger.Info("Registering auth HTTP routes...")

	authHttp.SetupAuthRoutes(
		app.Router,
		authHandler,
		magicLinkHandler,
		passkeyHandler,
		tenantSwitchingHandler,
		discoveryHandler,
		otpHandler,
		passwordResetHandler,
		m.authMiddleware,
		auditMiddleware,
	)

	app.Logger.Info("Auth routes registered successfully")
	return nil
}

// GetAuthMiddleware returns the auth middleware for use by other modules
func (m *AuthModule) GetAuthMiddleware() *authMiddleware.AuthMiddleware {
	return m.authMiddleware
}

// GetUserRepository returns the user repository for cross-module access
func (m *AuthModule) GetUserRepository() sharedRepos.UserRepository {
	return m.userRepo
}

// GetRoleRepository returns the role repository for cross-module access
func (m *AuthModule) GetRoleRepository() sharedRepos.RoleRepository {
	return m.roleRepo
}

// GetAuthService returns the auth service for cross-module access
func (m *AuthModule) GetAuthService() *authServices.AuthService {
	return m.authService
}

// GetAuthenticationService returns the authentication service for cross-module access
func (m *AuthModule) GetAuthenticationService() *authServices.AuthenticationService {
	return m.authenticationService
}

// GetAuthorizationService returns the authorization service for cross-module access
func (m *AuthModule) GetAuthorizationService() *authServices.AuthorizationService {
	return m.authzService
}

// GetPermissionCache returns the permission cache for cross-module access
func (m *AuthModule) GetPermissionCache() *authCache.PostgresPermissionCache {
	return m.permissionCache
}

// GetPasswordResetService returns the password reset service for cross-module access
func (m *AuthModule) GetPasswordResetService() *authServices.PasswordResetService {
	return m.passwordResetService
}

// GetPasswordResetTokenRepository returns the password reset token repository
func (m *AuthModule) GetPasswordResetTokenRepository() authInterfaces.PasswordResetTokenRepository {
	return m.passwordResetTokenRepo
}

// InitializePasswordResetEmailService creates the password reset email service
// This must be called after notification module is initialized
func (m *AuthModule) InitializePasswordResetEmailService(
	app *bootstrap.Application,
	emailService notificationInterfaces.EmailService,
	userRepo authEmail.PasswordResetUserRepository,
	baseURL string,
) {
	// Create password reset email service for event handler
	m.passwordResetEmailService = authEmail.NewPasswordResetEmailService(
		emailService,
		userRepo,
		app.Logger,
		baseURL,
	)
	app.Logger.Info("Password reset email service initialized successfully")
}

// RegisterEventHandlers registers auth event handlers with the event system
func (m *AuthModule) RegisterEventHandlers(app *bootstrap.Application) error {
	app.Logger.Info("Registering auth event handlers...")

	// Register password reset email handlers if email service is configured
	if m.passwordResetEmailService != nil {
		// Create handler for password reset requested events
		passwordResetRequestedHandler := authHandlersPkg.NewPasswordResetRequestedHandler(
			m.passwordResetEmailService,
			app.Logger,
			app.InboxStore,
		)

		// Create handler for password reset completed events
		passwordResetCompletedHandler := authHandlersPkg.NewPasswordResetCompletedHandler(
			m.passwordResetEmailService,
			app.Logger,
			app.InboxStore,
		)

		// Subscribe to password reset requested event
		eventBus := app.GetEventBus()
		if err := eventBus.Subscribe("user.password_reset_requested", passwordResetRequestedHandler); err != nil {
			return fmt.Errorf("failed to subscribe to password_reset_requested event: %w", err)
		}

		// Subscribe to password reset completed event
		if err := eventBus.Subscribe("user.password_reset_completed", passwordResetCompletedHandler); err != nil {
			return fmt.Errorf("failed to subscribe to password_reset_completed event: %w", err)
		}

		app.Logger.Info("Password reset email handlers registered successfully")
	} else {
		app.Logger.Warn("Password reset email service not configured - email handlers not registered")
	}

	// End every session of a tenant when it is suspended or deactivated.
	revoker, ok := m.sessionRepo.(authHandlersPkg.TenantSessionRevoker)
	if !ok {
		return fmt.Errorf("session repository %T cannot end a tenant's sessions", m.sessionRepo)
	}
	for _, eventType := range []string{authHandlersPkg.TenantSuspendedEventType, authHandlersPkg.TenantDeletedEventType} {
		handler := authHandlersPkg.NewTenantSessionRevocationHandler(eventType, revoker, app.Logger, app.InboxStore)
		if err := app.GetEventBus().Subscribe(eventType, handler); err != nil {
			return fmt.Errorf("failed to subscribe to %s for session revocation: %w", eventType, err)
		}
	}

	app.Logger.Info("Auth event handlers registered successfully")
	return nil
}
