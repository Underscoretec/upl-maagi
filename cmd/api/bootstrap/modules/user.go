package modules

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"maagi/cmd/api/bootstrap"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	tenantDomain "maagi/internal/modules/tenant/domain"
	userServices "maagi/internal/modules/user/application/services"
	userDomain "maagi/internal/modules/user/domain"
	userEmail "maagi/internal/modules/user/infrastructure/email"
	userEvents "maagi/internal/modules/user/infrastructure/events"
	userRepos "maagi/internal/modules/user/infrastructure/repositories"
	userHandlers "maagi/internal/modules/user/interfaces/http/handlers"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
	sharedRepos "maagi/internal/shared/repositories"
)

// UserModule handles user management initialization
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Initialize user repositories (user, role, permission, activity, team invitation, etc.)
// - Create core user services (UserService, RoleManagementService, etc.)
// - Manage user-related event handlers
// - Register HTTP routes for user endpoints
type UserModule struct {
	// Repositories
	userRepo               sharedRepos.UserRepository
	roleRepo               sharedRepos.RoleRepository
	permissionRepo         sharedRepos.PermissionRepository
	userActivityRepo       *userRepos.UserActivityRepository
	teamInvitationRepo     *userRepos.PostgresTeamInvitationRepository
	onboardingProgressRepo *userRepos.OnboardingProgressRepository
	crossTenantAccessRepo  userDomain.CrossTenantAccessRepository
	membershipRepo         userDomain.TenantMembershipRepository

	// Core services
	userService               *userServices.UserService
	roleManagementService     *userServices.RoleManagementService
	userActivityService       *userServices.UserActivityService
	roleTemplateService       *userServices.RoleTemplateService
	teamInvitationService     *userServices.TeamInvitationService
	onboardingProgressService *userServices.OnboardingProgressService
	userProvisioningService   *userServices.UserProvisioningService

	// Event publishers
	userEventPublisher *userEvents.UserEventPublisher

	// Email services (kept for event handler registration)
	teamInvitationEmailService         *userEmail.TeamInvitationEmailService
	membershipNotificationEmailService *userEmail.MembershipNotificationEmailService
}

// NewUserModule creates a new user module
func NewUserModule() *UserModule {
	return &UserModule{}
}

// Name returns the module name for logging
func (m *UserModule) Name() string {
	return "User"
}

// Startup initializes the user module with all dependencies
//
// Initialization flow:
// 1. Create repositories (user, role, permission, activity, team invitation, onboarding progress, cross-tenant access)
// 2. Register repositories in RepositoryRegistry
// 3. Create core services (order matters due to dependencies)
//   - RoleTemplateService (no dependencies on other user services)
//   - UserService
//   - RoleManagementService
//   - UserActivityService
//   - TeamInvitationService
//   - OnboardingProgressService
//   - UserProvisioningService (depends on multiple other services)
//
// 4. Register services in ServiceRegistry
//
// NOTE: Some services have cross-module dependencies:
// - UserProvisioningService needs auth repositories and services (from Auth module)
// - TeamInvitationService needs notification email service (from Notification module)
//
// These dependencies are currently satisfied via Application container or
// passed in via helper methods until full module migration is complete.
func (m *UserModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting User module...")

	// === Phase 1: Initialize Repositories ===
	app.Logger.Info("Initializing user repositories...")

	m.userRepo = userRepos.NewUserRepository(app.PilotPgxPool)
	m.roleRepo = userRepos.NewRoleRepository(app.PilotPgxPool)
	m.permissionRepo = userRepos.NewPermissionRepository(app.PilotPgxPool)
	m.userActivityRepo = userRepos.NewUserActivityRepository(app.PilotPgxPool)
	m.teamInvitationRepo = userRepos.NewPostgresTeamInvitationRepository(app.PilotPgxPool)
	m.onboardingProgressRepo = userRepos.NewOnboardingProgressRepository(app.PilotPgxPool)
	m.crossTenantAccessRepo = userRepos.NewCrossTenantAccessRepository(app.PilotPgxPool)
	m.membershipRepo = userRepos.NewTenantMembershipRepository(app.PilotPgxPool)

	// Register repositories in registry for cross-module access
	app.RepositoryRegistry.MustRegister("user.user", m.userRepo)
	app.RepositoryRegistry.MustRegister("user.role", m.roleRepo)
	app.RepositoryRegistry.MustRegister("user.permission", m.permissionRepo)
	app.RepositoryRegistry.MustRegister("user.userActivity", m.userActivityRepo)
	app.RepositoryRegistry.MustRegister("user.teamInvitation", m.teamInvitationRepo)
	app.RepositoryRegistry.MustRegister("user.onboardingProgress", m.onboardingProgressRepo)
	app.RepositoryRegistry.MustRegister("user.crossTenantAccess", m.crossTenantAccessRepo)
	app.RepositoryRegistry.MustRegister("user.tenantMembership", m.membershipRepo)

	app.Logger.Info("User repositories registered successfully")

	// === Phase 2: Initialize Core Services ===
	app.Logger.Info("Initializing user services...")

	// Create role template service (no dependencies on other user services)
	m.roleTemplateService = userServices.NewRoleTemplateService(
		m.roleRepo,
		m.permissionRepo,
		app.Logger,
	)
	// DB-first role templates (S4): read the config.role_template_* catalog; fall back to the
	// configs/roles/*.yaml files only if the catalog is empty/misses (logged loudly).
	m.roleTemplateService.SetCatalogReader(userRepos.NewPostgresRoleTemplateCatalogReader(app.PilotPgxPool))

	// Create core user and role services
	m.userService = userServices.NewUserService(
		m.userRepo,
		m.roleRepo,
		app.GetEventBus(),
		app.Logger,
		userRepos.NewUserTxWriter(app.PilotPgxPool, m.userRepo, app.OutboxStore),
	)

	// Subscription-plan agency-staff seat quota (S3b.3 users). EntitlementModule
	// (Priority 1) is up before this module. Nil-safe if unavailable.
	if entMod, ok := app.ModuleRegistry.GetModule("Entitlement").(*EntitlementModule); ok && entMod.GetEntitlementService() != nil {
		m.userService.SetQuotaChecker(NewEntitlementQuotaAdapter(entMod.GetEntitlementService()))
		app.Logger.Info("User (agency-staff) quota enforcement wired to EntitlementService")
	}

	m.roleManagementService = userServices.NewRoleManagementService(
		m.roleRepo,
		m.userRepo,
		m.permissionRepo,
		app.GetEventBus(),
		app.Logger,
	)

	// Plan-gate custom-role creation (S4.5): the custom_roles quota + the derived module ceiling
	// (permissions.category ∈ the plan's enabled modules). One adapter satisfies both the QuotaChecker
	// and ModuleChecker ports; the role repo supplies the custom-role count. Nil-safe if unavailable.
	if entMod, ok := app.ModuleRegistry.GetModule("Entitlement").(*EntitlementModule); ok && entMod.GetEntitlementService() != nil {
		adapter := NewEntitlementQuotaAdapter(entMod.GetEntitlementService())
		m.roleManagementService.SetQuotaChecker(adapter)
		m.roleManagementService.SetModuleChecker(adapter)
		if counter, ok := m.roleRepo.(userServices.CustomRoleCounter); ok {
			m.roleManagementService.SetCustomRoleCounter(counter)
		}
		app.Logger.Info("Custom-role quota + module ceiling wired to EntitlementService")
	}

	// Create user activity service for audit logging
	m.userActivityService = userServices.NewUserActivityService(m.userActivityRepo)

	// Create onboarding progress service
	m.onboardingProgressService = userServices.NewOnboardingProgressService(m.onboardingProgressRepo)

	// Register core services
	app.ServiceRegistry.MustRegister("user.userService", m.userService)
	app.ServiceRegistry.MustRegister("user.roleManagementService", m.roleManagementService)
	app.ServiceRegistry.MustRegister("user.userActivityService", m.userActivityService)
	app.ServiceRegistry.MustRegister("user.roleTemplateService", m.roleTemplateService)
	app.ServiceRegistry.MustRegister("user.onboardingProgressService", m.onboardingProgressService)

	app.Logger.Info("Core user services registered successfully")

	// === Phase 3: Cross-Module Services (Deferred) ===
	// NOTE: TeamInvitationService and UserProvisioningService creation deferred
	// until Notification and Auth modules provide required services
	// These will be created via helper methods called from main.go for now
	app.Logger.Info("User HTTP setup (partial - complex services managed by main.go)")
	app.Logger.Debug("User module services with cross-dependencies will be fully migrated in Phase 2.5")

	// === Phase 4: Event Handlers (Placeholder) ===
	// NOTE: Event handler registration will be added in Phase 2.2
	// User module publishes domain events for:
	// - UserCreated
	// - UserUpdated
	// - RoleAssigned
	// - PermissionGranted

	app.Logger.Info("User module started successfully")
	app.Logger.Info(fmt.Sprintf("  - Repositories: 8 (user, role, permission, userActivity, teamInvitation, onboardingProgress, crossTenantAccess, tenantMembership)"))
	app.Logger.Info(fmt.Sprintf("  - Services: 5 core services (userService, roleManagementService, userActivityService, roleTemplateService, onboardingProgressService)"))

	return nil
}

// InitializeCrossModuleServices creates services that depend on other modules
// This is called from main.go after all required modules are initialized
func (m *UserModule) InitializeCrossModuleServices(
	app *bootstrap.Application,
	authUserRepo sharedRepos.UserRepository,
	authRoleRepo sharedRepos.RoleRepository,
	activationCodeRepo userServices.ActivationCodeRepository,
	emailService userServices.EmailService,
	teamInvitationEmailService *userEmail.TeamInvitationEmailService,
	baseURL string,
	notificationEmailService notificationInterfaces.EmailService,
) error {
	app.Logger.Info("Initializing user cross-module services...")

	// Store email service reference for event handler registration
	m.teamInvitationEmailService = teamInvitationEmailService

	// Create user event publisher for outbox pattern
	m.userEventPublisher = userEvents.NewUserEventPublisher(
		app.GetEventBus(),
		app.Logger,
		app.OutboxStore,
	)

	// Create team invitation service (needs notification email service and event publisher)
	m.teamInvitationService = userServices.NewTeamInvitationService(
		m.teamInvitationRepo,
		authUserRepo,
		authRoleRepo,
		teamInvitationEmailService,
		userRepos.NewTeamInvitationTxWriter(app.PilotPgxPool, m.teamInvitationRepo, m.userEventPublisher),
		app.Logger,
		baseURL,
	)

	// Wire tenant language lookup for locale fallback and organization name resolution
	if tenantLangAdapter := m.buildTenantLanguageLookup(app); tenantLangAdapter != nil {
		m.teamInvitationService.SetTenantLanguageLookup(tenantLangAdapter)
	}

	// Wire membership repository so AcceptInvitation can auto-link existing users
	// instead of creating duplicate user records when the invited email already has an
	// active account in another tenant.
	m.teamInvitationService.SetMembershipRepo(m.membershipRepo)
	// In-tenant user writes on accept go through the pilot (RLS-subject) repo so
	// they enlist in the accept transaction; the superuser userRepo stays for the
	// cross-tenant auto-link lookup (GORM-exit Phase 3).
	m.teamInvitationService.SetWriteUserRepo(m.userRepo)

	// Subscription-plan agency-staff seat quota on invite acceptance (S3b.3 users).
	// Only agency-staff invitations are gated; external parties use entity quotas.
	if entMod, ok := app.ModuleRegistry.GetModule("Entitlement").(*EntitlementModule); ok && entMod.GetEntitlementService() != nil {
		m.teamInvitationService.SetQuotaChecker(NewEntitlementQuotaAdapter(entMod.GetEntitlementService()))
		app.Logger.Info("Team-invitation agency-staff quota enforcement wired to EntitlementService")
	}

	// Create user provisioning service (needs auth repos and multiple services)
	m.userProvisioningService = userServices.NewUserProvisioningService(
		authUserRepo,
		authRoleRepo,
		activationCodeRepo,
		emailService,
		app.GetEventBus(),
		app.Logger,
		m.roleTemplateService,
		m.onboardingProgressService,
		// Writer runs on the pilot pool with the user module's pilot (enlisting) user
		// repo — so user + activation-code + membership + outbox commit in ONE pgx tx
		// (GORM-exit Phase 3). The service keeps authUserRepo (superuser) for its
		// cross-tenant reads (FindByEmailGlobal); only the writes go through the writer.
		userRepos.NewUserProvisioningTxWriter(app.PilotPgxPool, m.userRepo, activationCodeRepo, m.membershipRepo, app.OutboxStore),
	)

	// Wire membership auto-link dependencies into the provisioning service.
	m.userProvisioningService.SetMembershipRepo(m.membershipRepo)

	// Build and wire the membership notification email service.
	// We use the notification module's EmailService as the underlying sender, adapting it
	// to the userEmail.EmailSender interface via notificationEmailSenderAdapter.
	if notificationEmailService != nil {
		sender := newNotificationEmailSenderAdapter(notificationEmailService)
		m.membershipNotificationEmailService = userEmail.NewMembershipNotificationEmailService(
			sender,
			baseURL,
			app.Logger,
		)
		m.userProvisioningService.SetMembershipNotificationService(m.membershipNotificationEmailService)
	}

	// Register these services
	app.ServiceRegistry.MustRegister("user.teamInvitationService", m.teamInvitationService)
	app.ServiceRegistry.MustRegister("user.userProvisioningService", m.userProvisioningService)

	app.Logger.Info("User cross-module services registered successfully")
	return nil
}

// RegisterRoutes sets up all user management and role management routes
func (m *UserModule) RegisterRoutes(app *bootstrap.Application, authMw *authMiddleware.AuthMiddleware) error {
	app.Logger.Info("Registering user management and role routes...")

	// Create handlers
	userHandler := userHandlers.NewUserHandler(m.userService, m.roleManagementService, app.Logger)
	roleHandler := userHandlers.NewRoleHandler(m.roleManagementService)

	// === User Management Routes ===
	userGroup := app.Router.Group("/api/v1/users")
	userGroup.Use(authMw.RequireAuth())
	userGroup.Use(sharedMiddleware.TenantContextMiddleware())
	{
		// List users - paginated
		userGroup.GET("", userHandler.ListUsers)

		// Backward compatibility alias: /api/v1/users/me -> /api/v1/users/profile
		// IMPORTANT: This MUST come before /:id to avoid conflicts
		userGroup.GET("/me", func(c *gin.Context) {
			// Get user ID from context (set by auth middleware)
			userID, exists := c.Get("user_id")
			if !exists {
				c.JSON(401, gin.H{
					"success": false,
					"error":   "unauthorized",
					"message": "User not authenticated",
				})
				return
			}

			// Get user from service
			user, err := m.userService.GetUser(c.Request.Context(), userID.(domain.ID))
			if err != nil {
				c.JSON(500, gin.H{
					"success": false,
					"error":   "internal_error",
					"message": "Failed to retrieve user",
				})
				return
			}

			c.JSON(200, gin.H{
				"success": true,
				"data":    user,
			})
		})

		// Get specific user by ID
		// IMPORTANT: This MUST come after all specific routes like /me
		userGroup.GET("/:id", userHandler.GetUser)

		// Get user effective permissions (from role management)
		// Must use :id to match the parent route pattern
		userGroup.GET("/:id/permissions", roleHandler.GetUserEffectivePermissions)

		// Update user profile, status, and roles
		userGroup.PATCH("/:id", userHandler.UpdateUser)

		// Change user password (authenticated - users can only change their own password)
		userGroup.PUT("/:id/password", userHandler.ChangePassword)
	}

	app.Logger.Info("User management routes registered successfully")
	app.Logger.Info("  - GET /api/v1/users (list users)")
	app.Logger.Info("  - GET /api/v1/users/me (get current user - backward compatibility)")
	app.Logger.Info("  - GET /api/v1/users/:id (get user by ID)")
	app.Logger.Info("  - PATCH /api/v1/users/:id (update user)")
	app.Logger.Info("  - GET /api/v1/users/:id/permissions (get user permissions)")
	app.Logger.Info("  - PUT /api/v1/users/:id/password (change user password)")

	// === Role Management Routes ===
	apiGroup := app.Router.Group("/api/v1")
	apiGroup.Use(authMw.RequireAuth())
	apiGroup.Use(sharedMiddleware.TenantContextMiddleware())

	// Role CRUD operations.
	// Writes are permission-gated to prevent privilege escalation — without this any
	// authenticated tenant user could mint or edit roles. Reads stay open (ListRoles
	// self-filters to the caller's scope). roles:* (agency_owner/admin) satisfies the
	// write checks; platform_admin bypasses. See permission-matrix.md §5 (P0 #2).
	roles := apiGroup.Group("/roles")
	{
		roles.POST("", authMw.RequirePermission("roles", "create"), roleHandler.CreateRole)
		roles.GET("", roleHandler.ListRoles)
		roles.GET("/:id", roleHandler.GetRole)
		roles.PUT("/:id", authMw.RequirePermission("roles", "update"), roleHandler.UpdateRole)
		roles.DELETE("/:id", authMw.RequirePermission("roles", "delete"), roleHandler.DeleteRole)
		roles.GET("/hierarchy", roleHandler.GetRoleHierarchy)
		roles.GET("/:id/users", roleHandler.GetRoleUsers)
		roles.GET("/:id/permissions", roleHandler.GetRolePermissions)
	}

	// Role assignment operations — gated by roles:assign (held by agency_owner/admin).
	assignments := apiGroup.Group("/role-assignments")
	{
		assignments.POST("", authMw.RequirePermission("roles", "assign"), roleHandler.AssignRole)
		assignments.POST("/bulk", authMw.RequirePermission("roles", "assign"), roleHandler.BulkAssignRoles)
		assignments.DELETE("/users/:user_id/roles/:role_id", authMw.RequirePermission("roles", "assign"), roleHandler.RemoveRole)
	}

	app.Logger.Info("Role management routes registered successfully")
	app.Logger.Info("  - GET /api/v1/roles (list roles)")
	app.Logger.Info("  - POST /api/v1/roles (create role)")
	app.Logger.Info("  - GET /api/v1/roles/:id (get role by ID)")
	app.Logger.Info("  - PUT /api/v1/roles/:id (update role)")
	app.Logger.Info("  - DELETE /api/v1/roles/:id (delete role)")
	app.Logger.Info("  - GET /api/v1/roles/hierarchy (get role hierarchy)")
	app.Logger.Info("  - GET /api/v1/roles/:id/users (get users assigned to role)")
	app.Logger.Info("  - GET /api/v1/roles/:id/permissions (get role permissions)")
	app.Logger.Info("  - POST /api/v1/role-assignments (assign role)")
	app.Logger.Info("  - POST /api/v1/role-assignments/bulk (bulk assign roles)")
	app.Logger.Info("  - DELETE /api/v1/role-assignments/users/:user_id/roles/:role_id (remove role)")

	return nil
}

// RegisterEventHandlers registers user event handlers with the event system
// This must be called after InitializeCrossModuleServices since it needs userProvisioningService
func (m *UserModule) RegisterEventHandlers(app *bootstrap.Application) error {
	app.Logger.Info("📧 USER MODULE: Starting event handler registration...")

	eventBus := app.GetEventBus()

	// Repair agencies whose roles were provisioned without permissions (one-time,
	// background, no-op once healthy). See role_permissions_self_heal.go.
	go healRolesWithoutPermissions(context.Background(), app.SuperPgxPool, app.PilotPgxPool, m.roleTemplateService, app.Logger)

	// Register role provisioning handler (handles TenantCreated event -> apply role template).
	// Registered BEFORE the user provisioning handler: the handlers of one event run in
	// registration order, and provisioning the owner needs the agency's roles. In the
	// other order the owner provisioning found no roles, its synchronous fallback failed,
	// and the agency was left without an owner.
	app.Logger.Info("📧 USER MODULE: Registering RoleProvisioningHandler for role templates...")
	if err := userEvents.RegisterRoleProvisioningHandler(eventBus, m.roleTemplateService, app.Logger, app.InboxStore, app.PilotPgxPool); err != nil {
		return fmt.Errorf("failed to register role provisioning handler: %w", err)
	}
	app.Logger.Info("📧 USER MODULE: RoleProvisioningHandler registered successfully")

	// Register user provisioning handler (handles TenantCreated event -> provision admin user)
	app.Logger.Info("📧 USER MODULE: Registering TenantCreatedHandler for user provisioning...")
	if err := userEvents.RegisterUserEventHandlers(eventBus, m.userProvisioningService, app.Logger, app.InboxStore, app.PilotPgxPool); err != nil {
		return fmt.Errorf("failed to register user event handlers: %w", err)
	}
	app.Logger.Info("📧 USER MODULE: TenantCreatedHandler registered successfully")

	// Register invitation email handler (handles TeamInvitationCreated event -> send email)
	if m.teamInvitationEmailService != nil {
		// Wire tenant language lookup for locale fallback on invitation emails
		var tenantLookup userEvents.TenantLanguageLookup
		if tenantLangAdapter := m.buildTenantLanguageLookup(app); tenantLangAdapter != nil {
			tenantLookup = tenantLangAdapter
		}
		if err := userEvents.RegisterInvitationEmailHandler(eventBus, m.teamInvitationEmailService, app.Logger, app.InboxStore, tenantLookup); err != nil {
			return fmt.Errorf("failed to register invitation email handler: %w", err)
		}
		app.Logger.Info("Invitation email handler registered for user.invitation.created events")
	}

	app.Logger.Info("User event handlers registered successfully (user provisioning + role provisioning + invitation email)")
	return nil
}

// GetUserRepository returns the user repository for use by other modules
func (m *UserModule) GetUserRepository() sharedRepos.UserRepository {
	return m.userRepo
}

// GetRoleRepository returns the role repository
func (m *UserModule) GetRoleRepository() sharedRepos.RoleRepository {
	return m.roleRepo
}

// GetPermissionRepository returns the permission repository
func (m *UserModule) GetPermissionRepository() sharedRepos.PermissionRepository {
	return m.permissionRepo
}

// GetUserActivityService returns the user activity service
func (m *UserModule) GetUserActivityService() *userServices.UserActivityService {
	return m.userActivityService
}

// GetUserProvisioningService returns the user provisioning service
func (m *UserModule) GetUserProvisioningService() *userServices.UserProvisioningService {
	return m.userProvisioningService
}

// GetTeamInvitationService returns the team invitation service
func (m *UserModule) GetTeamInvitationService() *userServices.TeamInvitationService {
	return m.teamInvitationService
}

// GetOnboardingProgressService returns the onboarding progress service
func (m *UserModule) GetOnboardingProgressService() *userServices.OnboardingProgressService {
	return m.onboardingProgressService
}

// GetRoleTemplateService returns the role template service
func (m *UserModule) GetRoleTemplateService() *userServices.RoleTemplateService {
	return m.roleTemplateService
}

// GetUserService returns the user service
func (m *UserModule) GetUserService() *userServices.UserService {
	return m.userService
}

// GetRoleManagementService returns the role management service
func (m *UserModule) GetRoleManagementService() *userServices.RoleManagementService {
	return m.roleManagementService
}

// RegisterInvitationRoutes registers team invitation routes with auth service dependency
// This must be called after both User and Auth modules are initialized
func (m *UserModule) RegisterInvitationRoutes(app *bootstrap.Application, authMw *authMiddleware.AuthMiddleware, authService userHandlers.AuthenticationServiceInterface) error {
	// Check if teamInvitationService is initialized (depends on cross-module initialization)
	if m.teamInvitationService == nil {
		app.Logger.Warn("Team invitation routes not registered - service not initialized")
		return nil
	}

	// Create handler with auth service dependency
	teamInvitationHandler := userHandlers.NewTeamInvitationHandler(
		m.teamInvitationService,
		authService,
		app.Logger,
	)

	// Wire RLS deps for public invitation endpoints
	teamInvitationHandler.SetRLSDeps(app.PilotPgxPool, m.teamInvitationRepo)
	// Wire the renter-token fallback: when a token on the canonical public
	// endpoints (below) doesn't resolve as a team invitation, fall back to
	// the renter flow — so renter-invitation emails can point at this same
	// canonical path. Resolves the rental handler lazily from the registry
	// (rental registers it during its own RegisterRoutes, which runs after
	// this one — see renterInvitationPortAdapter).
	teamInvitationHandler.SetRenterPort(renterInvitationPortAdapter{registry: app.ServiceRegistry})

	// Invitation management (authenticated)
	userGroup := app.Router.Group("/api/v1/users")
	userGroup.Use(authMw.RequireAuth())
	userGroup.Use(sharedMiddleware.TenantContextMiddleware())
	invitations := userGroup.Group("/invitations")
	{
		// Deprecated — superseded by the unified POST /api/v1/invitations/bulk
		// (party-type-aware). Kept working with Deprecation/Sunset headers.
		invitations.POST("/bulk",
			presentation.Deprecated(presentation.DeprecationInfo{
				Successor: "/api/v1/invitations/bulk",
				Sunset:    "Thu, 31 Dec 2026 00:00:00 GMT",
				Message:   "Use POST /api/v1/invitations/bulk (unified, party-type-aware).",
			}),
			teamInvitationHandler.CreateBulkInvitations)
		invitations.GET("", teamInvitationHandler.ListInvitations)
		// Deprecated — superseded by the unified PATCH /api/v1/invitations/:id
		// (action=revoke|resend). Kept working with Deprecation/Sunset headers.
		invitations.DELETE("/:id",
			presentation.Deprecated(presentation.DeprecationInfo{
				Successor: "/api/v1/invitations/:id",
				Sunset:    "Thu, 31 Dec 2026 00:00:00 GMT",
				Message:   "Use PATCH /api/v1/invitations/:id with action=revoke|resend.",
			}),
			teamInvitationHandler.RevokeInvitation)
		invitations.POST("/:id/resend",
			presentation.Deprecated(presentation.DeprecationInfo{
				Successor: "/api/v1/invitations/:id",
				Sunset:    "Thu, 31 Dec 2026 00:00:00 GMT",
				Message:   "Use PATCH /api/v1/invitations/:id with action=revoke|resend.",
			}),
			teamInvitationHandler.ResendInvitation)
	}

	// Public routes for invitations (no auth required)
	// NOTE: These are under /api/v1/invitations to avoid route conflicts with
	// authenticated /api/v1/users/invitations/:id routes
	publicInvitations := app.Router.Group("/api/v1/invitations")
	{
		publicInvitations.GET("/validate", teamInvitationHandler.ValidateInvitation)
		publicInvitations.POST("/accept", teamInvitationHandler.AcceptInvitation)
	}

	// Unified invitation surface (party-type-aware; delegates to the staff/owner
	// engine or the renter flow). The renter delegate is resolved from the service
	// registry — rental registers it during Setup, which runs before RegisterRoutes.
	// See docs/proposals/architecture/unified-invitation-service.md.
	invitationFacade := userServices.NewInvitationFacade(m.teamInvitationService, app.Logger)
	// Renter delegate resolves lazily from the registry at call time (rental
	// registers it in its own RegisterRoutes, which runs after this one).
	invitationFacade.SetRenterPort(renterInvitationPortAdapter{registry: app.ServiceRegistry})
	// Owner eligibility gate resolves lazily from the repository registry at
	// call time (bootstrap-order-independent, like the renter delegate).
	invitationFacade.SetOwnerEligibilityPort(ownerEligibilityPortAdapter{repos: app.RepositoryRegistry})
	invitationHandler := userHandlers.NewInvitationHandler(invitationFacade, app.Logger)
	unifiedInvites := app.Router.Group("/api/v1/invitations")
	unifiedInvites.Use(authMw.RequireAuth())
	unifiedInvites.Use(sharedMiddleware.TenantContextMiddleware())
	{
		unifiedInvites.GET("", invitationHandler.List)
		unifiedInvites.POST("", invitationHandler.Create)
		unifiedInvites.POST("/bulk", invitationHandler.CreateBulk)
		unifiedInvites.PATCH("/:id", invitationHandler.Action)
	}

	app.Logger.Info("Team invitation routes registered successfully")
	app.Logger.Info("  - GET /api/v1/invitations (unified list; party_type/status filters)")
	app.Logger.Info("  - POST /api/v1/invitations (unified create; party_type=staff|owner|renter)")
	app.Logger.Info("  - POST /api/v1/invitations/bulk (unified bulk, party-type-aware)")
	app.Logger.Info("  - PATCH /api/v1/invitations/:id (unified revoke/resend; action=revoke|resend, party_type=staff|owner|renter|vendor)")
	app.Logger.Info("  - POST /api/v1/users/invitations/bulk (create bulk invitations)")
	app.Logger.Info("  - GET /api/v1/users/invitations (list invitations)")
	app.Logger.Info("  - DELETE /api/v1/users/invitations/:id (revoke invitation)")
	app.Logger.Info("  - POST /api/v1/users/invitations/:id/resend (resend invitation)")
	app.Logger.Info("  - GET /api/v1/invitations/validate (validate invitation token - public)")
	app.Logger.Info("  - POST /api/v1/invitations/accept (accept invitation - public)")

	return nil
}

// notificationEmailSenderAdapter adapts notificationInterfaces.EmailService to the
// userEmail.EmailSender interface required by MembershipNotificationEmailService.
// It sends pre-rendered HTML bodies via the notification service's raw-HTML path.
type notificationEmailSenderAdapter struct {
	svc notificationInterfaces.EmailService
}

func newNotificationEmailSenderAdapter(svc notificationInterfaces.EmailService) *notificationEmailSenderAdapter {
	return &notificationEmailSenderAdapter{svc: svc}
}

func (a *notificationEmailSenderAdapter) SendHTML(ctx context.Context, to, subject, htmlBody string) error {
	// Use the "raw_html" template ID — the notification service passes the body through as-is.
	// If the template is not registered, the notification service will return an error and the
	// sendMembershipNotification caller treats it as non-fatal.
	_, err := a.svc.SendLocalizedTemplatedEmail(ctx, "raw_html", "en", subject, to, map[string]interface{}{
		"HTMLBody": htmlBody,
	})
	return err
}

// buildTenantLanguageLookup creates a TenantLanguageLookup from the registry if available
func (m *UserModule) buildTenantLanguageLookup(app *bootstrap.Application) *TenantLanguageAdapter {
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
