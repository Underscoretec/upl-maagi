package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	tenantDomain "maagi/internal/modules/tenant/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/repositories"
)

// RoleTemplateServiceInterface defines interface for role template service
type RoleTemplateServiceInterface interface {
	ProvisionRoles(ctx context.Context, tenantID domain.ID, templateType, planType string) error
	GetTenantCreatorRole(templateType, planType string) (string, error)
}

// MembershipNotificationService is the interface for sending membership notification emails.
type MembershipNotificationService interface {
	SendMembershipNotification(ctx context.Context, email, firstName, organizationName, locale string) error
}

// UserProvisioningService handles asynchronous user provisioning in response to tenant creation events
type UserProvisioningService struct {
	userRepo                      repositories.UserRepository
	roleRepo                      repositories.RoleRepository
	activationRepo                ActivationCodeRepository
	emailService                  EmailService
	eventBus                      domain.EventBus
	logger                        domain.Logger
	roleTemplateService           RoleTemplateServiceInterface
	onboardingProgressService     *OnboardingProgressService
	txWriter                      userProvisioningTxWriter
	membershipRepo                userDomain.TenantMembershipRepository
	membershipNotificationService MembershipNotificationService
	ownerUserLinker               OwnerUserLinker
	tenantActivator               TenantActivator
}

// userProvisioningTxWriter owns the transactional units of work for user
// provisioning (persist user/activation-code + flush events atomically, create
// memberships). The concrete impl (repositories.UserProvisioningTxWriter) owns
// the persistence driver, keeping this service driver-free.
type userProvisioningTxWriter interface {
	CreateUserWithActivation(ctx context.Context, user *userDomain.User, activationCode *userDomain.ActivationCode, events []domain.DomainEvent) error
	ActivateUser(ctx context.Context, tenantID string, user *userDomain.User, activationCode *userDomain.ActivationCode, events []domain.DomainEvent) error
	CreateMembership(ctx context.Context, membership *userDomain.TenantMembership) error
	SaveActivationWithEvents(ctx context.Context, activationCode *userDomain.ActivationCode, events []domain.DomainEvent) error
}

// EmailService interface for sending activation emails
type EmailService interface {
	SendActivationEmail(ctx context.Context, email, activationCode, tenantName, firstName, lastName, locale string) error
}

// ActivationCodeRepository interface for managing activation codes.
// Repository implementations use database.GetDB(ctx, r.db) to automatically
// pick up transactions from context when called within RunInTransaction.
type ActivationCodeRepository interface {
	Save(ctx context.Context, activationCode *userDomain.ActivationCode) error
	FindByUserEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.ActivationCode, error)
	FindByCodeHash(ctx context.Context, codeHash string) (*userDomain.ActivationCode, error)
	DeleteExpired(ctx context.Context) error
}

// NewUserProvisioningService creates a new user provisioning service
func NewUserProvisioningService(
	userRepo repositories.UserRepository,
	roleRepo repositories.RoleRepository,
	activationRepo ActivationCodeRepository,
	emailService EmailService,
	eventBus domain.EventBus,
	logger domain.Logger,
	roleTemplateService RoleTemplateServiceInterface,
	onboardingProgressService *OnboardingProgressService,
	txWriter userProvisioningTxWriter,
) *UserProvisioningService {
	return &UserProvisioningService{
		userRepo:                  userRepo,
		roleRepo:                  roleRepo,
		activationRepo:            activationRepo,
		emailService:              emailService,
		eventBus:                  eventBus,
		logger:                    logger,
		roleTemplateService:       roleTemplateService,
		onboardingProgressService: onboardingProgressService,
		txWriter:                  txWriter,
	}
}

// SetMembershipRepo sets the TenantMembershipRepository dependency.
// Must be called before ProvisionUserFromTenantCreation is used.
func (s *UserProvisioningService) SetMembershipRepo(repo userDomain.TenantMembershipRepository) {
	s.membershipRepo = repo
}

// SetMembershipNotificationService sets the service used to send membership notification emails.
func (s *UserProvisioningService) SetMembershipNotificationService(svc MembershipNotificationService) {
	s.membershipNotificationService = svc
}

// SetOwnerUserLinker wires the cross-module backfill port.
func (s *UserProvisioningService) SetOwnerUserLinker(linker OwnerUserLinker) {
	s.ownerUserLinker = linker
}

// ProvisionUserFromTenantCreation handles the async creation of a tenant admin user
// For wizard signups (CreatedBy starts with "wizard:"), users are auto-activated without email verification
// For admin-created tenants, users must activate via email
func (s *UserProvisioningService) ProvisionUserFromTenantCreation(ctx context.Context, event *tenantDomain.TenantCreatedEvent) error {
	// Detect if this is a wizard signup
	isWizardSignup := strings.HasPrefix(event.CreatedBy, "wizard:")
	var correlationID string
	if isWizardSignup {
		// Extract correlation ID from "wizard:{correlation_id}" format
		parts := strings.SplitN(event.CreatedBy, ":", 2)
		if len(parts) == 2 {
			correlationID = parts[1]
		}
	}

	s.logger.Info("Starting user provisioning for tenant",
		domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
		domain.Field{Key: "tenant_name", Value: event.TenantName},
		domain.Field{Key: "admin_email", Value: event.AdminEmail},
		domain.Field{Key: "created_by", Value: event.CreatedBy},
		domain.Field{Key: "is_wizard_signup", Value: isWizardSignup},
		domain.Field{Key: "correlation_id", Value: correlationID},
	)

	// Parse admin email
	adminEmail, err := domain.NewEmail(event.AdminEmail)
	if err != nil {
		s.logger.Error("Invalid admin email in tenant created event",
			domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
			domain.Field{Key: "email", Value: event.AdminEmail},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("invalid admin email: %w", err)
	}

	// Check if an active user already exists globally (any tenant).
	// If so, create a membership rather than a duplicate user record.
	if s.membershipRepo != nil {
		globalUser, findErr := s.userRepo.FindByEmailGlobal(ctx, adminEmail)
		if findErr == nil && globalUser != nil && globalUser.Status == userDomain.UserStatusActive {
			// Get the appropriate admin role for the new tenant first.
			agencyOwnerRole, roleErr := s.findOrProvisionOwnerRole(ctx, event)
			if roleErr != nil {
				s.logger.Error("Failed to find or provision admin role for existing-user membership",
					domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
					domain.Field{Key: "error", Value: roleErr.Error()},
				)
				return fmt.Errorf("failed to find or provision admin role: %w", roleErr)
			}
			return s.addTenantMembership(ctx, globalUser, event, agencyOwnerRole)
		}
	}

	// Check if user already exists within this tenant
	existingUser, err := s.userRepo.FindByEmail(ctx, adminEmail, event.AggregateID)
	if err != nil {
		isNotFound := isNotFoundError(err)

		// Check if this is a "not found" error - this is expected for new user provisioning
		if !isNotFound {
			s.logger.Error("Error checking for existing user (unexpected error)",
				domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
				domain.Field{Key: "email", Value: adminEmail.String()},
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "error_type", Value: fmt.Sprintf("%T", err)},
			)
			return fmt.Errorf("error checking for existing user: %w", err)
		}
		// User not found - this is expected for new tenant provisioning
		s.logger.Info("User not found (expected for new tenant), proceeding with user creation",
			domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
			domain.Field{Key: "email", Value: adminEmail.String()},
		)
	}

	if existingUser != nil {
		s.logger.Info("User already exists, skipping provisioning",
			domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
			domain.Field{Key: "user_id", Value: existingUser.ID.String()},
			domain.Field{Key: "email", Value: adminEmail.String()},
		)
		return nil
	}

	// Get the appropriate admin role for the tenant with retry and fallback provisioning
	agencyOwnerRole, err := s.findOrProvisionOwnerRole(ctx, event)
	if err != nil {
		s.logger.Error("Failed to find or provision admin role for tenant",
			domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
			domain.Field{Key: "plan_type", Value: event.PlanType},
			domain.Field{Key: "template", Value: event.Template},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("failed to find or provision admin role: %w", err)
	}

	// Create user - wizard signups are Active, admin-created are Pending
	var user *userDomain.User
	if isWizardSignup {
		// Wizard signup: create Active user without activation requirement
		user, err = s.createActiveUser(adminEmail, event, agencyOwnerRole)
		if err != nil {
			s.logger.Error("Failed to create active user for wizard signup",
				domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
				domain.Field{Key: "email", Value: adminEmail.String()},
				domain.Field{Key: "correlation_id", Value: correlationID},
				domain.Field{Key: "error", Value: err.Error()},
			)
			return fmt.Errorf("failed to create active user: %w", err)
		}

		s.logger.Info("Created active user for wizard signup (no activation required)",
			domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
			domain.Field{Key: "user_id", Value: user.ID.String()},
			domain.Field{Key: "correlation_id", Value: correlationID},
		)
	} else {
		// Admin-created tenant: create Pending user requiring activation
		user, err = s.createPendingUser(adminEmail, event, agencyOwnerRole)
		if err != nil {
			s.logger.Error("Failed to create pending user",
				domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
				domain.Field{Key: "email", Value: adminEmail.String()},
				domain.Field{Key: "error", Value: err.Error()},
			)
			return fmt.Errorf("failed to create pending user: %w", err)
		}

		s.logger.Info("Created pending user for admin-created tenant (activation required)",
			domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
			domain.Field{Key: "user_id", Value: user.ID.String()},
		)
	}

	// Start transaction for atomic user creation, activation code save, and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	var activationCode *userDomain.ActivationCode
	var plainCode string

	// Build the events to persist alongside the user. For admin-created tenants,
	// generate the activation code + the user.provisioned event (with the plain
	// code) up front; the writer persists the user, the activation code, and all
	// events atomically. Event order (activation-code events, user.provisioned,
	// user events) is preserved.
	var events []domain.DomainEvent
	if !isWizardSignup {
		activationCode, plainCode, err = userDomain.NewActivationCode(adminEmail, event.AggregateID)
		if err != nil {
			s.logger.Error("Failed to generate activation code",
				domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
				domain.Field{Key: "user_id", Value: user.ID.String()},
				domain.Field{Key: "error", Value: err.Error()},
			)
			return fmt.Errorf("failed to generate activation code: %w", err)
		}

		events = append(events, activationCode.GetEvents()...)

		userProvisionedEvent := userDomain.NewUserProvisionedEvent(
			user.ID,
			user.TenantID,
			user.Email.String(),
			user.FirstName,
			user.LastName,
			agencyOwnerRole.Name,
			plainCode,
			event.TenantName,
		)
		events = append(events, userProvisionedEvent)
	}

	// Save user domain events to outbox (common for both wizard and admin-created)
	events = append(events, user.GetEvents()...)

	if err := s.txWriter.CreateUserWithActivation(ctx, user, activationCode, events); err != nil {
		s.logger.Error("Failed to persist provisioned user",
			domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
			domain.Field{Key: "user_id", Value: user.ID.String()},
			domain.Field{Key: "is_wizard", Value: isWizardSignup},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("transaction failed: %w", err)
	}

	// A wizard signup's owner is auto-approved (active, email proven by the magic
	// link, no activation step): the agency leaves onboarding now.
	if isWizardSignup {
		s.activateTenant(ctx, event.AggregateID, "owner_auto_approved")
	}

	// Create a membership for the provisioned user's home tenant so tenant access
	// is expressible purely via tenant_memberships (single source of truth), not
	// users.tenant_id. Best-effort and non-fatal — the home-membership backfill
	// migration is the safety net.
	if s.membershipRepo != nil {
		preferredLanguage := event.PreferredLanguage
		if preferredLanguage == "" {
			preferredLanguage = user.PreferredLanguage
		}
		if preferredLanguage == "" {
			preferredLanguage = "fr"
		}
		membership := userDomain.NewTenantMembership(user.ID, user.TenantID, &agencyOwnerRole.ID, preferredLanguage)
		if err := s.txWriter.CreateMembership(ctx, membership); err != nil {
			s.logger.Warn("Failed to create home tenant membership for provisioned user (non-fatal)",
				domain.Field{Key: "user_id", Value: user.ID.String()},
				domain.Field{Key: "tenant_id", Value: user.TenantID.String()},
				domain.Field{Key: "error", Value: err.Error()},
			)
		}
	}

	// Initialize onboarding progress AFTER transaction (non-transactional, non-fatal)
	// This is done outside transaction as it's marked non-fatal in original implementation
	if s.onboardingProgressService != nil {
		_, onboardingErr := s.onboardingProgressService.InitializeOnboarding(
			ctx,
			user.ID,
			user.TenantID,
			userDomain.TeamSizeSolo, // Default to solo, can be updated later
			false,                   // Default to no migration data
		)
		if onboardingErr != nil {
			s.logger.Warn("Failed to initialize onboarding progress (non-fatal)",
				domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
				domain.Field{Key: "user_id", Value: user.ID.String()},
				domain.Field{Key: "error", Value: onboardingErr.Error()},
			)
			// Continue without returning error - onboarding initialization is non-critical
		} else {
			s.logger.Info("Successfully initialized onboarding progress",
				domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
				domain.Field{Key: "user_id", Value: user.ID.String()},
			)
		}
	}

	// Send activation email AFTER transaction commit (async operation, can fail without rollback)
	// Only for admin-created tenants
	emailSent := false
	if !isWizardSignup && activationCode != nil {
		if err := s.emailService.SendActivationEmail(
			ctx,
			adminEmail.String(),
			plainCode,
			event.TenantName,
			event.AdminFirstName,
			event.AdminLastName,
			user.PreferredLanguage,
		); err != nil {
			s.logger.Error("Failed to send activation email - user created but email delivery failed",
				domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
				domain.Field{Key: "user_id", Value: user.ID.String()},
				domain.Field{Key: "activation_code_id", Value: activationCode.ID.String()},
				domain.Field{Key: "email", Value: adminEmail.String()},
				domain.Field{Key: "error", Value: err.Error()},
			)
			// Note: We don't return error here as the user and activation code are created.
			// The email can be retried via ResendActivationCode.
		} else {
			emailSent = true
			s.logger.Info("Sent activation email for admin-created tenant",
				domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
				domain.Field{Key: "user_id", Value: user.ID.String()},
				domain.Field{Key: "email", Value: adminEmail.String()},
			)
		}
	}

	// Final success logging
	if isWizardSignup {
		s.logger.Info("Successfully provisioned active user for wizard signup",
			domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
			domain.Field{Key: "user_id", Value: user.ID.String()},
			domain.Field{Key: "email", Value: adminEmail.String()},
			domain.Field{Key: "correlation_id", Value: correlationID},
			domain.Field{Key: "status", Value: "active"},
			domain.Field{Key: "tenant_name", Value: event.TenantName},
		)
	} else {
		s.logger.Info("Successfully provisioned pending user for admin-created tenant",
			domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
			domain.Field{Key: "user_id", Value: user.ID.String()},
			domain.Field{Key: "email", Value: adminEmail.String()},
			domain.Field{Key: "status", Value: "pending"},
			domain.Field{Key: "email_sent", Value: emailSent},
			domain.Field{Key: "tenant_name", Value: event.TenantName},
		)
	}

	return nil
}

// ActivateUser activates a pending user with the provided activation code
func (s *UserProvisioningService) ActivateUser(ctx context.Context, email, activationCode, password string) (*userDomain.User, error) {
	adminEmail, err := domain.NewEmail(email)
	if err != nil {
		return nil, fmt.Errorf("invalid email: %w", err)
	}

	// Find the activation code by code hash
	codeHash := userDomain.HashCode(activationCode)
	storedActivationCode, err := s.activationRepo.FindByCodeHash(ctx, codeHash)
	if err != nil {
		if isNotFoundError(err) {
			return nil, domain.NewValidationError("activation_code", "invalid activation code")
		}
		return nil, fmt.Errorf("error finding activation code: %w", err)
	}

	// Validate the activation code
	if err := storedActivationCode.ValidateCode(activationCode); err != nil {
		// Save the updated activation code (with incremented attempt count)
		_ = s.activationRepo.Save(ctx, storedActivationCode)
		return nil, err
	}

	// Find the pending user
	user, err := s.userRepo.FindByEmail(ctx, adminEmail, storedActivationCode.TenantID)
	if err != nil {
		return nil, fmt.Errorf("error finding user: %w", err)
	}

	if user.Status != userDomain.UserStatusPending {
		return nil, domain.NewValidationError("user", "user is not in pending status")
	}

	// Set the user's password and activate (for pending users during activation)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("error hashing password: %w", err)
	}
	user.PasswordHash = string(hashedPassword)

	user.Status = userDomain.UserStatusActive
	now := time.Now()
	user.EmailVerifiedAt = &now

	// Mark activation code as used
	if err := storedActivationCode.UseCode(); err != nil {
		return nil, fmt.Errorf("error using activation code: %w", err)
	}

	// Start transaction with RLS context for atomic activation and event publishing.
	// The activation endpoint is public (no auth middleware), so we must explicitly set
	// the tenant context for RLS policies to allow writes to tenant-scoped tables.
	tenantID := storedActivationCode.TenantID.String()
	// Persist the activated user + used activation code and flush their events
	// (user events first, then activation-code events) inside an RLS context.
	var events []domain.DomainEvent
	events = append(events, user.GetEvents()...)
	events = append(events, storedActivationCode.GetEvents()...)
	if err := s.txWriter.ActivateUser(ctx, tenantID, user, storedActivationCode, events); err != nil {
		return nil, fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Successfully activated user",
		domain.Field{Key: "user_id", Value: user.ID.String()},
		domain.Field{Key: "tenant_id", Value: user.TenantID.String()},
		domain.Field{Key: "email", Value: user.Email.String()},
	)

	// Activation codes are only issued to the agency's owner (provisioning and
	// resend), so the owner now has access: the agency leaves onboarding.
	s.activateTenant(ctx, storedActivationCode.TenantID, "owner_activated")

	return user, nil
}

// addTenantMembership creates a TenantMembership for an existing active user instead of
// provisioning a duplicate user record. This is the "auto-link" path.
func (s *UserProvisioningService) addTenantMembership(
	ctx context.Context,
	existingUser *userDomain.User,
	event *tenantDomain.TenantCreatedEvent,
	role *userDomain.Role,
) error {
	s.logger.Info("User already active — creating tenant membership instead of duplicate user",
		domain.Field{Key: "user_id", Value: existingUser.GetID().String()},
		domain.Field{Key: "email", Value: existingUser.Email.String()},
		domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
	)

	preferredLanguage := event.PreferredLanguage
	if preferredLanguage == "" {
		preferredLanguage = existingUser.PreferredLanguage
	}
	if preferredLanguage == "" {
		preferredLanguage = "fr"
	}

	membership := userDomain.NewTenantMembership(
		existingUser.GetID(),
		event.AggregateID,
		&role.ID,
		preferredLanguage,
	)

	// Persist the membership inside an RLS-aware transaction.
	// The caller (event handler) has already set an RLS context for the new tenant,
	// so RunInTransaction inherits that context.
	if err := s.txWriter.CreateMembership(ctx, membership); err != nil {
		s.logger.Error("Failed to create tenant membership for existing user",
			domain.Field{Key: "user_id", Value: existingUser.GetID().String()},
			domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("transaction failed: %w", err)
	}

	s.logger.Info("Successfully created tenant membership for existing active user",
		domain.Field{Key: "user_id", Value: existingUser.GetID().String()},
		domain.Field{Key: "membership_id", Value: membership.ID.String()},
		domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
	)

	// Backfill owner.owners.user_id if the owner record predates portal access
	// (non-fatal: membership is already persisted, linker failure shouldn't roll it back).
	if s.ownerUserLinker != nil {
		if err := s.ownerUserLinker.LinkUserByEmail(ctx, event.AggregateID, existingUser.GetID(), existingUser.Email.String()); err != nil {
			s.logger.Error("Failed to backfill owner user_id after membership creation (non-fatal)",
				domain.Field{Key: "user_id", Value: existingUser.GetID().String()},
				domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
				domain.Field{Key: "error", Value: err.Error()},
			)
		}
	}

	// Send membership notification email (non-fatal — membership is already persisted).
	s.sendMembershipNotification(ctx, existingUser, event)

	return nil
}

// sendMembershipNotification sends a non-fatal notification email informing the user
// that they have been added to a new tenant via the auto-link flow.
func (s *UserProvisioningService) sendMembershipNotification(
	ctx context.Context,
	user *userDomain.User,
	event *tenantDomain.TenantCreatedEvent,
) {
	if s.membershipNotificationService == nil {
		return
	}

	locale := event.PreferredLanguage
	if locale == "" {
		locale = user.PreferredLanguage
	}
	if locale == "" {
		locale = "fr"
	}

	if err := s.membershipNotificationService.SendMembershipNotification(
		ctx,
		user.Email.String(),
		user.FirstName,
		event.TenantName,
		locale,
	); err != nil {
		// Non-fatal: membership is already persisted; email can be retried later.
		s.logger.Error("Failed to send membership notification email (non-fatal)",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "email", Value: user.Email.String()},
			domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
	} else {
		s.logger.Info("Sent membership notification email",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "email", Value: user.Email.String()},
			domain.Field{Key: "tenant_id", Value: event.AggregateID.String()},
		)
	}
}

// createPendingUser creates a user in pending status awaiting activation
// francophoneTemplates lists tenant templates whose users default to French when
// the tenant-created event carries no explicit preferred language. MAAGI targets
// francophone African markets, so these packs are French-first.
var francophoneTemplates = map[string]bool{
	"francophone":  true,
	"senegal":      true,
	"cote_ivoire":  true,
	"cote-ivoire":  true,
	"ivory_coast":  true,
	"mali":         true,
	"benin":        true,
	"burkina_faso": true,
	"togo":         true,
	"guinea":       true,
	"guinee":       true,
	"niger":        true,
	"cameroon":     true,
	"cameroun":     true,
	"gabon":        true,
	"congo":        true,
	"chad":         true,
	"tchad":        true,
	"madagascar":   true,
}

// defaultLanguageForTemplate returns the fallback UI language for a tenant
// template when the event does not specify a preferred language. Francophone
// templates default to French; everything else defaults to English.
func defaultLanguageForTemplate(template string) string {
	t := strings.ToLower(strings.TrimSpace(template))
	if strings.Contains(t, "francophone") || francophoneTemplates[t] {
		return "fr"
	}
	return "en"
}

func (s *UserProvisioningService) createPendingUser(
	email domain.Email,
	event *tenantDomain.TenantCreatedEvent,
	role *userDomain.Role,
) (*userDomain.User, error) {
	// Create user with a temporary password (will be set during activation)
	tempPassword := "temp_" + domain.NewID().String()

	user, err := userDomain.NewUser(
		email,
		tempPassword,
		event.AdminFirstName,
		event.AdminLastName,
		event.AggregateID,
	)
	if err != nil {
		return nil, err
	}

	// Set status to pending (awaiting activation)
	user.Status = userDomain.UserStatusPending

	// Assign the admin role
	user.Roles = []userDomain.Role{*role}
	user.PrimaryRoleID = &role.ID
	user.PrimaryRole = role

	// Set preferred language from tenant's localization settings, falling back to
	// the template's default language (francophone templates default to French).
	if event.PreferredLanguage != "" {
		user.PreferredLanguage = event.PreferredLanguage
	} else {
		user.PreferredLanguage = defaultLanguageForTemplate(event.Template)
	}

	// Add metadata about the provisioning
	if user.Metadata == nil {
		user.Metadata = make(domain.JSONMap)
	}
	user.Metadata["provisioned_from_tenant_creation"] = true
	user.Metadata["created_by_system_admin"] = event.CreatedBy
	user.Metadata["tenant_plan_type"] = event.PlanType
	user.Metadata["tenant_template"] = event.Template

	return user, nil
}

// createActiveUser creates a user in active status for wizard signups (no activation required)
func (s *UserProvisioningService) createActiveUser(
	email domain.Email,
	event *tenantDomain.TenantCreatedEvent,
	role *userDomain.Role,
) (*userDomain.User, error) {
	// For wizard signups, generate a secure random password
	// User will set their own password via magic link (which they already used to get here)
	tempPassword := "wizard_auto_" + domain.NewID().String()

	user, err := userDomain.NewUser(
		email,
		tempPassword,
		event.AdminFirstName,
		event.AdminLastName,
		event.AggregateID,
	)
	if err != nil {
		return nil, err
	}

	// Set status to active immediately (no activation required for wizard signups)
	user.Status = userDomain.UserStatusActive

	// Mark email as verified (magic link already validated the email)
	now := time.Now()
	user.EmailVerifiedAt = &now

	// Assign the admin role
	user.Roles = []userDomain.Role{*role}
	user.PrimaryRoleID = &role.ID
	user.PrimaryRole = role

	// Set preferred language from tenant's localization settings, falling back to
	// the template's default language (francophone templates default to French).
	if event.PreferredLanguage != "" {
		user.PreferredLanguage = event.PreferredLanguage
	} else {
		user.PreferredLanguage = defaultLanguageForTemplate(event.Template)
	}

	// Add metadata about wizard provisioning
	if user.Metadata == nil {
		user.Metadata = make(domain.JSONMap)
	}
	user.Metadata["provisioned_from_tenant_creation"] = true
	user.Metadata["created_by_wizard"] = true
	user.Metadata["wizard_signup"] = true
	user.Metadata["auto_activated"] = true
	user.Metadata["tenant_plan_type"] = event.PlanType
	user.Metadata["tenant_template"] = event.Template

	return user, nil
}

// CleanupExpiredActivationCodes removes expired activation codes
func (s *UserProvisioningService) CleanupExpiredActivationCodes(ctx context.Context) error {
	s.logger.Info("Starting cleanup of expired activation codes")

	if err := s.activationRepo.DeleteExpired(ctx); err != nil {
		s.logger.Error("Failed to cleanup expired activation codes",
			domain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("failed to cleanup expired activation codes: %w", err)
	}

	s.logger.Info("Successfully cleaned up expired activation codes")
	return nil
}

// ResendActivationCode resends an activation code for a pending user
// ResendActivationCodeByEmail resends the activation email to a pending
// account identified by its email alone (the public resend form has no tenant
// context): the pending user is looked up across agencies and the code is
// reissued for that user's agency.
func (s *UserProvisioningService) ResendActivationCodeByEmail(ctx context.Context, email string) error {
	addr, err := domain.NewEmail(email)
	if err != nil {
		return domain.NewValidationError("email", "invalid email")
	}
	user, err := s.userRepo.FindByEmailGlobal(ctx, addr)
	if err != nil || user == nil {
		return domain.NewValidationError("email", "no pending account for this email")
	}
	return s.ResendActivationCode(ctx, email, user.TenantID)
}

func (s *UserProvisioningService) ResendActivationCode(ctx context.Context, email string, tenantID domain.ID) error {
	adminEmail, err := domain.NewEmail(email)
	if err != nil {
		return fmt.Errorf("invalid email: %w", err)
	}

	// Find the user
	user, err := s.userRepo.FindByEmail(ctx, adminEmail, tenantID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	if user.Status != userDomain.UserStatusPending {
		return domain.NewValidationError("user", "user is not in pending status")
	}

	// Find existing activation code
	existingCode, err := s.activationRepo.FindByUserEmail(ctx, adminEmail, tenantID)
	if err != nil && !isNotFoundError(err) {
		return fmt.Errorf("error finding activation code: %w", err)
	}

	// Revoke existing code if it exists
	if existingCode != nil && existingCode.IsUsable() {
		existingCode.RevokeCode("new activation code requested")
		_ = s.activationRepo.Save(ctx, existingCode)
	}

	// Generate new activation code
	activationCode, plainCode, err := userDomain.NewActivationCode(adminEmail, tenantID)
	if err != nil {
		return fmt.Errorf("failed to generate activation code: %w", err)
	}

	// Start transaction for atomic activation code save and event publishing
	// Uses context-based transaction pattern - repositories pick up tx from context via GetDB
	if err := s.txWriter.SaveActivationWithEvents(ctx, activationCode, activationCode.GetEvents()); err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	// Send activation email AFTER transaction commit (async operation, can fail without rollback)
	tenantName := "Your Organization" // Default fallback
	if user.Metadata != nil {
		if name, exists := user.Metadata["tenant_name"].(string); exists {
			tenantName = name
		}
	}

	if err := s.emailService.SendActivationEmail(
		ctx,
		adminEmail.String(),
		plainCode,
		tenantName,
		user.FirstName,
		user.LastName,
		user.PreferredLanguage,
	); err != nil {
		s.logger.Error("Failed to send activation email",
			domain.Field{Key: "user_id", Value: user.ID.String()},
			domain.Field{Key: "email", Value: adminEmail.String()},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("failed to send activation email: %w", err)
	}

	s.logger.Info("Successfully resent activation code",
		domain.Field{Key: "user_id", Value: user.ID.String()},
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "email", Value: adminEmail.String()},
	)

	return nil
}

// findOrProvisionOwnerRole finds the agency owner role for the tenant with retry and fallback provisioning
func (s *UserProvisioningService) findOrProvisionOwnerRole(ctx context.Context, event *tenantDomain.TenantCreatedEvent) (*userDomain.Role, error) {
	tenantID := event.AggregateID
	template := event.Template
	if template == "" {
		template = "real-estate" // Default template
	}
	planType := event.PlanType
	if planType == "" {
		planType = "starter" // Default plan
	}

	s.logger.Info("Finding or provisioning admin role for tenant",
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "template", Value: template},
		domain.Field{Key: "plan_type", Value: planType},
	)

	// Step 1: Try to find the expected creator role from the template
	var expectedRoleSlug string
	if s.roleTemplateService != nil {
		roleSlug, err := s.roleTemplateService.GetTenantCreatorRole(template, planType)
		if err == nil && roleSlug != "" {
			expectedRoleSlug = roleSlug
			s.logger.Info("Expected creator role from template",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "role_slug", Value: expectedRoleSlug},
			)

			role, err := s.roleRepo.FindBySlug(ctx, tenantID, expectedRoleSlug)
			if err == nil && role != nil {
				s.logger.Info("Found expected creator role",
					domain.Field{Key: "tenant_id", Value: tenantID.String()},
					domain.Field{Key: "role_id", Value: role.ID.String()},
					domain.Field{Key: "role_slug", Value: role.Slug},
				)
				return role, nil
			}

			s.logger.Warn("Expected creator role not found, will try fallbacks",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "expected_role_slug", Value: expectedRoleSlug},
				domain.Field{Key: "error", Value: err.Error()},
			)
		}
	}

	// Step 2: Try standard fallback roles (agency_owner first as preferred for tenant creators)
	fallbackRoles := []string{"agency_owner", "agency_admin", "system_admin", "admin", "administrator"}
	for _, roleSlug := range fallbackRoles {
		role, err := s.roleRepo.FindBySlug(ctx, tenantID, roleSlug)
		if err == nil && role != nil {
			s.logger.Info("Found fallback admin role",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "role_id", Value: role.ID.String()},
				domain.Field{Key: "role_slug", Value: role.Slug},
			)
			return role, nil
		}
	}

	// Step 3: No roles found - provision roles synchronously as fallback
	s.logger.Warn("No admin roles found for tenant, triggering synchronous role provisioning",
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "template", Value: template},
		domain.Field{Key: "plan_type", Value: planType},
	)

	if s.roleTemplateService != nil {
		if err := s.roleTemplateService.ProvisionRoles(ctx, tenantID, template, planType); err != nil {
			s.logger.Error("Failed to provision roles synchronously",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "error", Value: err.Error()},
			)
			return nil, fmt.Errorf("failed to provision roles: %w", err)
		}

		s.logger.Info("Successfully provisioned roles synchronously, retrying role lookup",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
		)

		// Retry finding the expected creator role after provisioning
		if expectedRoleSlug != "" {
			role, err := s.roleRepo.FindBySlug(ctx, tenantID, expectedRoleSlug)
			if err == nil && role != nil {
				s.logger.Info("Found creator role after synchronous provisioning",
					domain.Field{Key: "tenant_id", Value: tenantID.String()},
					domain.Field{Key: "role_id", Value: role.ID.String()},
					domain.Field{Key: "role_slug", Value: role.Slug},
				)
				return role, nil
			}
		}

		// Try fallback roles again after provisioning
		for _, roleSlug := range fallbackRoles {
			role, err := s.roleRepo.FindBySlug(ctx, tenantID, roleSlug)
			if err == nil && role != nil {
				s.logger.Info("Found fallback role after synchronous provisioning",
					domain.Field{Key: "tenant_id", Value: tenantID.String()},
					domain.Field{Key: "role_id", Value: role.ID.String()},
					domain.Field{Key: "role_slug", Value: role.Slug},
				)
				return role, nil
			}
		}
	}

	// Step 4: All attempts failed
	s.logger.Error("Failed to find or provision any suitable admin role",
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "template", Value: template},
		domain.Field{Key: "plan_type", Value: planType},
	)

	return nil, fmt.Errorf("no suitable admin role found after provisioning attempts")
}

// Helper function to expose hashCode for testing
func HashCode(code string) string {
	return userDomain.HashCode(code)
}

// isNotFoundError checks if an error is a "not found" type error
func isNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	// Check for domain.ErrNotFound
	if errors.Is(err, domain.ErrNotFound) {
		return true
	}
	// Check for domain.NotFoundError type
	var notFoundErr *domain.NotFoundError
	if errors.As(err, &notFoundErr) {
		return true
	}

	// Check for common error strings that indicate "not found"
	errStr := err.Error()
	return strings.Contains(errStr, "not found") ||
		strings.Contains(errStr, "record not found") ||
		strings.Contains(errStr, "user not found")
}
