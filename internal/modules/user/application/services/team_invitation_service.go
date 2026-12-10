package services

import (
	"context"
	"fmt"
	"net/url"
	"time"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// TenantLanguageLookup provides tenant locale lookup without importing the tenant module directly
type TenantLanguageLookup interface {
	GetPrimaryLanguage(ctx context.Context, tenantID domain.ID) (string, error)
	GetTenantName(ctx context.Context, tenantID domain.ID) (string, error)
}

// TeamInvitationService handles team invitation operations
// Uses outbox pattern for reliable event publishing
type TeamInvitationService struct {
	invitationRepo     TeamInvitationRepository
	userRepo           userDomain.UserRepository
	writeUserRepo      userDomain.UserRepository // Optional: RLS-subject pilot repo for in-tenant user writes on accept (enlists in the accept tx); falls back to userRepo
	roleRepo           userDomain.RoleRepository
	membershipRepo     userDomain.TenantMembershipRepository // Optional: for auto-link on accept
	emailService       TeamInvitationEmailService            // Kept for backwards compatibility / direct sending
	txWriter           teamInvitationTxWriter
	magicLinkValidator MagicLinkValidator          // Optional: for magic link authentication
	ownerLookupService OwnerLookupService          // Optional: for looking up owner information
	tenantLookup       TenantLanguageLookup        // Optional: for tenant-level language fallback
	linkers            map[string]InvitationLinker // party_type -> accept-time linker (owner today; renter/vendor plug in the same way)
	logger             domain.Logger
	baseURL            string // Frontend base URL for invitation links
	quota              QuotaChecker
}

// SetQuotaChecker wires the subscription-plan agency-staff seat quota enforcer.
// Optional; nil-safe. Only agency-staff invitations are gated (external
// owner/renter/vendor parties are governed by their own entity quotas), so the
// counts never mix.
func (s *TeamInvitationService) SetQuotaChecker(q QuotaChecker) {
	s.quota = q
}

// InvitationLinker performs the party-type-specific side-effect when an invitation
// is accepted — e.g. link an owner/renter/vendor record to the new user. One is
// registered per party_type via RegisterLinker (see the unified-invitation-service
// proposal). Both accept paths (new-user and existing-user auto-link) dispatch
// through this registry, keyed by TeamInvitation.PartyType(), so a linker runs
// only for the party types it is registered against (e.g. "owner" — staff
// invitations have no linker registered and are a no-op dispatch).
type InvitationLinker interface {
	LinkOnAccept(ctx context.Context, tenantID, userID domain.ID, email string) error
}

// InvitationPhoneProvider is implemented by an accept-time linker that knows
// the phone of the record it linked (an owner's). The accepted account takes
// that phone when it has none, so the person can sign in by phone.
type InvitationPhoneProvider interface {
	LinkedPhone(ctx context.Context, tenantID, userID domain.ID) (string, error)
}

// RegisterLinker wires an accept-time linker for a party_type (overwrites any
// existing one). Lazy-inits the registry.
func (s *TeamInvitationService) RegisterLinker(partyType string, linker InvitationLinker) {
	if s.linkers == nil {
		s.linkers = make(map[string]InvitationLinker)
	}
	s.linkers[partyType] = linker
}

// teamInvitationTxWriter persists an invitation with its created-event, and
// publishes accepted-events, to the outbox transactionally. The transaction
// boundary and the tx-taking event publisher live in infrastructure
// (repositories.TeamInvitationTxWriter), keeping this service free of a
// persistence driver. Nil selects the direct-email fallback path.
type teamInvitationTxWriter interface {
	CreateInvitationWithEvent(ctx context.Context, invitation *userDomain.TeamInvitation, event *userDomain.TeamInvitationCreatedEvent) error
	PublishAcceptedEvent(ctx context.Context, event *userDomain.TeamInvitationAcceptedEvent) error
}

// TeamInvitationRepository interface for team invitation persistence
// Repository implementations use database.GetDB(ctx, r.db) to automatically
// pick up transactions from context when called within RunInTransaction.
type TeamInvitationRepository interface {
	Create(ctx context.Context, invitation *userDomain.TeamInvitation) error
	FindByID(ctx context.Context, id, tenantID domain.ID) (*userDomain.TeamInvitation, error)
	FindByToken(ctx context.Context, token string) (*userDomain.TeamInvitation, error)
	FindByEmailAndTenant(ctx context.Context, email domain.Email, tenantID domain.ID) ([]*userDomain.TeamInvitation, error)
	List(ctx context.Context, tenantID domain.ID, filters InvitationFilters) ([]*userDomain.TeamInvitation, error)
	Update(ctx context.Context, invitation *userDomain.TeamInvitation) error
	Delete(ctx context.Context, id, tenantID domain.ID) error
	DeleteExpired(ctx context.Context) error
}

// TeamInvitationEmailService interface for sending invitation emails
type TeamInvitationEmailService interface {
	SendInvitationEmail(ctx context.Context, email, invitationURL, inviterName, agencyName, roleName, locale string) error
}

// MagicLinkValidator interface for validating magic link tokens
// This allows the invitation service to verify magic link tokens from the auth module
type MagicLinkValidator interface {
	// ValidateAndConsumeMagicLinkForInvitation validates a magic link token for invitation acceptance
	// Returns the email associated with the magic link if valid
	// The magic link is consumed (marked as used) if validation succeeds
	ValidateAndConsumeMagicLinkForInvitation(ctx context.Context, token string, expectedEmail domain.Email) error
}

// InvitationFilters represents filters for listing invitations
type InvitationFilters struct {
	Status    *userDomain.InvitationStatus
	Email     *domain.Email
	InvitedBy *domain.ID
	Role      *string
	// PartyType filters by the unified invitation party_type (staff|owner|renter|vendor).
	// Applied in-memory after the repository fetch, since PartyType() is derived from
	// metadata rather than a stored column (see TeamInvitation.PartyType).
	PartyType *string
	Limit     int
	Offset    int
}

// CreateInvitationRequest represents a request to create an invitation
type CreateInvitationRequest struct {
	Email     string                 `json:"email" binding:"required,email"`
	Role      string                 `json:"role" binding:"required"`
	Locale    string                 `json:"locale,omitempty"`   // Preferred language (e.g., "en", "fr")
	InvitedBy domain.ID              `json:"-"`                  // Set from authenticated user
	TenantID  domain.ID              `json:"-"`                  // Set from authenticated user
	Metadata  map[string]interface{} `json:"metadata,omitempty"` // Optional metadata for cross-module linking
}

// BulkInvitationRequest represents a request to create multiple invitations
type BulkInvitationRequest struct {
	Invitations []CreateInvitationRequest `json:"invitations" binding:"required,dive"`
}

// BulkInvitationResult represents the result of bulk invitation creation
type BulkInvitationResult struct {
	Successful        []*userDomain.TeamInvitation `json:"successful"`
	Failed            []BulkInvitationError        `json:"failed"`
	EmailSendFailures []EmailSendFailure           `json:"email_send_failures,omitempty"`
}

// BulkInvitationError represents an error for a single invitation
type BulkInvitationError struct {
	Email string `json:"email"`
	Role  string `json:"role"`
	Error string `json:"error"`
}

// EmailSendFailure represents an invitation that was created but email failed to send
type EmailSendFailure struct {
	Email        string `json:"email"`
	InvitationID string `json:"invitation_id"`
	Error        string `json:"error"`
}

// NewTeamInvitationService creates a new team invitation service
func NewTeamInvitationService(
	invitationRepo TeamInvitationRepository,
	userRepo userDomain.UserRepository,
	roleRepo userDomain.RoleRepository,
	emailService TeamInvitationEmailService,
	txWriter teamInvitationTxWriter,
	logger domain.Logger,
	baseURL string,
) *TeamInvitationService {
	return &TeamInvitationService{
		invitationRepo: invitationRepo,
		userRepo:       userRepo,
		roleRepo:       roleRepo,
		emailService:   emailService,
		txWriter:       txWriter,
		logger:         logger,
		baseURL:        baseURL,
	}
}

// SetMagicLinkValidator sets the magic link validator for passwordless authentication
// This is optional and allows magic link verification during invitation acceptance
func (s *TeamInvitationService) SetMagicLinkValidator(validator MagicLinkValidator) {
	s.magicLinkValidator = validator
}

// SetOwnerLookupService sets the owner lookup service for fetching owner information
// This is optional and allows pre-populating invitation acceptance forms with owner data
func (s *TeamInvitationService) SetOwnerLookupService(service OwnerLookupService) {
	s.ownerLookupService = service
}

// SetTenantLanguageLookup sets the tenant language lookup for locale fallback on invitation emails
func (s *TeamInvitationService) SetTenantLanguageLookup(lookup TenantLanguageLookup) {
	s.tenantLookup = lookup
}

// SetMembershipRepo sets the tenant membership repository for invitation auto-link.
// When set, AcceptInvitation will create a TenantMembership instead of a new User record
// when the invited email already has an active account in another tenant.
func (s *TeamInvitationService) SetMembershipRepo(repo userDomain.TenantMembershipRepository) {
	s.membershipRepo = repo
}

// SetWriteUserRepo sets the RLS-subject pilot user repo used for in-tenant user
// writes (create/update) during AcceptInvitation, so those writes enlist in the
// accept transaction opened by the handler (GORM-exit Phase 3). Reads stay on the
// (superuser) userRepo, which the cross-tenant auto-link lookup needs. When
// unset, writes fall back to userRepo.
func (s *TeamInvitationService) SetWriteUserRepo(repo userDomain.UserRepository) {
	s.writeUserRepo = repo
}

// userWriter returns the repo for in-tenant user writes on accept (pilot when
// configured, else the default userRepo).
func (s *TeamInvitationService) userWriter() userDomain.UserRepository {
	if s.writeUserRepo != nil {
		return s.writeUserRepo
	}
	return s.userRepo
}

// dispatchLinkOnAccept runs the party-type-specific accept-time linker for an
// invitation, if one is registered (RegisterLinker). It is best-effort/non-fatal
// on both accept paths (new-user and existing-user auto-link): a linker failure
// is logged, never returned, since the user/membership record is already
// persisted by the time this runs. Unregistered party types (e.g. "staff") are a
// silent no-op.
func (s *TeamInvitationService) dispatchLinkOnAccept(ctx context.Context, invitation *userDomain.TeamInvitation, user *userDomain.User) {
	linker := s.linkers[invitation.PartyType()]
	if linker == nil {
		return
	}
	userID := user.GetID()
	if err := linker.LinkOnAccept(ctx, invitation.TenantID, userID, invitation.Email.String()); err != nil {
		s.logger.Warn("Invitation accept-time linker failed (non-fatal)",
			domain.Field{Key: "party_type", Value: invitation.PartyType()},
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "email", Value: invitation.Email.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return
	}
	s.adoptLinkedPhone(ctx, invitation, linker, user)
}

// adoptLinkedPhone gives the accepted account the linked record's phone when it
// has none (best-effort: phone sign-in is a convenience, not part of accepting).
func (s *TeamInvitationService) adoptLinkedPhone(ctx context.Context, invitation *userDomain.TeamInvitation, linker InvitationLinker, user *userDomain.User) {
	provider, ok := linker.(InvitationPhoneProvider)
	if !ok || !user.Phone.IsEmpty() {
		return
	}
	phone, err := provider.LinkedPhone(ctx, invitation.TenantID, user.GetID())
	if err != nil || !user.AdoptPhoneIfEmpty(phone) {
		return
	}
	if err := s.userWriter().Update(ctx, user); err != nil {
		s.logger.Warn("Linked record's phone not saved on the account (non-fatal)",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "error", Value: err.Error()})
	}
}

// resolveLocale returns the best locale for an invitation, falling back to tenant primary language
func (s *TeamInvitationService) resolveLocale(ctx context.Context, locale string, tenantID domain.ID) string {
	// 1. Explicit locale from the invitation request
	if locale != "" {
		return locale
	}
	// 2. Tenant organization's primary language (the agency's configured language)
	if s.tenantLookup != nil && !tenantID.IsEmpty() {
		if lang, err := s.tenantLookup.GetPrimaryLanguage(ctx, tenantID); err == nil && lang != "" {
			return lang
		}
	}
	// 3. Empty — downstream email service will try user's preferred language,
	//    then fall back to "en"
	return ""
}

// resolveTenantName returns the tenant's name, falling back to a default
func (s *TeamInvitationService) resolveTenantName(ctx context.Context, tenantID domain.ID) string {
	if s.tenantLookup != nil && !tenantID.IsEmpty() {
		if name, err := s.tenantLookup.GetTenantName(ctx, tenantID); err == nil && name != "" {
			return name
		}
	}
	return "Your Organization"
}

// getRoleDisplayName converts a role slug to a human-readable display name
func getRoleDisplayName(roleSlug string) string {
	displayNames := map[string]string{
		"property_owner":      "Property Owner",
		"platform_admin":      "Platform Administrator",
		"agency_admin":        "Agency Administrator",
		"agency_manager":      "Agency Manager",
		"property_manager":    "Property Manager",
		"finance_manager":     "Finance Manager",
		"maintenance_manager": "Maintenance Manager",
		"leasing_agent":       "Leasing Agent",
		"service_provider":    "Service Provider",
		"renter":              "Renter",
		"tenant":              "Tenant",
		"vendor":              "Vendor",
	}

	if displayName, ok := displayNames[roleSlug]; ok {
		return displayName
	}

	// Fallback: capitalize and replace underscores with spaces
	// e.g., "some_role" -> "Some Role"
	return roleSlug
}

// CreateInvitation creates a new team invitation
func (s *TeamInvitationService) CreateInvitation(ctx context.Context, req CreateInvitationRequest) (*userDomain.TeamInvitation, error) {
	s.logger.Info("Creating team invitation",
		domain.Field{Key: "email", Value: req.Email},
		domain.Field{Key: "role", Value: req.Role},
		domain.Field{Key: "tenant_id", Value: req.TenantID.String()})

	// Validate email
	email, err := domain.NewEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email: %w", err)
	}

	// Validate tenant ID
	if req.TenantID.IsEmpty() {
		return nil, domain.NewValidationError("tenant_id", "tenant ID is required")
	}

	// Validate invited_by
	if req.InvitedBy.IsEmpty() {
		return nil, domain.NewValidationError("invited_by", "invited_by is required")
	}

	// Verify role exists for this tenant
	role, err := s.roleRepo.FindBySlug(ctx, req.TenantID, req.Role)
	if err != nil {
		return nil, domain.NewValidationError("role", fmt.Sprintf("role '%s' not found", req.Role))
	}

	// Check if user already exists in this tenant
	existingUser, _ := s.userRepo.FindByEmail(ctx, email, req.TenantID)
	if existingUser != nil {
		return nil, domain.NewBusinessLogicError("user_already_exists", "user with this email already exists in this tenant")
	}

	// Check for existing pending invitations
	existingInvitations, err := s.invitationRepo.FindByEmailAndTenant(ctx, email, req.TenantID)
	if err != nil {
		s.logger.Warn("Failed to check existing invitations", domain.Field{Key: "error", Value: err.Error()})
		// Don't fail the request for this
	}

	// Count pending invitations
	pendingCount := 0
	for _, inv := range existingInvitations {
		if inv.IsValid() {
			pendingCount++
		}
	}

	if pendingCount > 0 {
		return nil, domain.NewBusinessLogicError("invitation_already_exists", "pending invitation already exists for this email")
	}

	// Get inviter information for email
	inviter, err := s.userRepo.FindByID(ctx, req.InvitedBy)
	if err != nil {
		s.logger.Warn("Failed to get inviter information", domain.Field{Key: "error", Value: err.Error()})
		// Don't fail the request for this
	}

	// Create invitation with metadata
	invitation, err := userDomain.NewTeamInvitationWithMetadata(email, role.Slug, req.InvitedBy, req.TenantID, req.Metadata, req.Locale)
	if err != nil {
		return nil, fmt.Errorf("failed to create invitation: %w", err)
	}

	// Generate invitation URL with locale for frontend language selection
	locale := s.resolveLocale(ctx, invitation.Locale, req.TenantID)
	invitationURL := fmt.Sprintf("%s/invitations/accept?token=%s", s.baseURL, url.QueryEscape(invitation.Token))
	if locale != "" {
		invitationURL += "&locale=" + url.QueryEscape(locale)
	}

	// Get inviter name for the event
	inviterName := "MAAGI Team"
	if inviter != nil {
		inviterName = fmt.Sprintf("%s %s", inviter.FirstName, inviter.LastName)
	}

	// Resolve tenant name for email
	tenantName := s.resolveTenantName(ctx, req.TenantID)

	// Use outbox pattern: save invitation and event in same transaction
	if s.txWriter != nil {
		// The infra writer opens the transaction, persists the invitation, and
		// publishes the created-event to the outbox atomically.
		event := userDomain.NewTeamInvitationCreatedEventWithMetadata(
			invitation.ID,
			req.Email,
			getRoleDisplayName(invitation.Role),
			invitation.Token,
			req.InvitedBy,
			inviterName,
			req.TenantID,
			tenantName,
			invitationURL,
			invitation.ExpiresAt,
			invitation.Metadata,
			invitation.Locale,
		)

		err = s.txWriter.CreateInvitationWithEvent(ctx, invitation, event)

		if err != nil {
			s.logger.Error("Failed to create invitation with outbox pattern",
				domain.Field{Key: "email", Value: req.Email},
				domain.Field{Key: "error", Value: err.Error()})
			return nil, err
		}

		s.logger.Info("Team invitation created with outbox pattern",
			domain.Field{Key: "invitation_id", Value: invitation.ID.String()},
			domain.Field{Key: "email", Value: req.Email})

		return invitation, nil
	}

	// Fallback: Direct email sending (backwards compatibility)
	if err := s.invitationRepo.Create(ctx, invitation); err != nil {
		s.logger.Error("Failed to save invitation",
			domain.Field{Key: "email", Value: req.Email},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to save invitation: %w", err)
	}

	emailErr := s.emailService.SendInvitationEmail(ctx, req.Email, invitationURL, inviterName, tenantName, getRoleDisplayName(invitation.Role), s.resolveLocale(ctx, invitation.Locale, req.TenantID))
	if emailErr != nil {
		s.logger.Error("Failed to send invitation email",
			domain.Field{Key: "email", Value: req.Email},
			domain.Field{Key: "error", Value: emailErr.Error()})
		// Note: Invitation is created but email failed - caller should handle this
	} else {
		s.logger.Info("Team invitation email sent successfully",
			domain.Field{Key: "email", Value: req.Email})
	}

	s.logger.Info("Team invitation created successfully",
		domain.Field{Key: "invitation_id", Value: invitation.ID.String()},
		domain.Field{Key: "email", Value: req.Email},
		domain.Field{Key: "email_sent", Value: emailErr == nil})

	return invitation, emailErr
}

// CreateBulkInvitations creates multiple invitations
func (s *TeamInvitationService) CreateBulkInvitations(ctx context.Context, requests []CreateInvitationRequest) (*BulkInvitationResult, error) {
	result := &BulkInvitationResult{
		Successful:        make([]*userDomain.TeamInvitation, 0),
		Failed:            make([]BulkInvitationError, 0),
		EmailSendFailures: make([]EmailSendFailure, 0),
	}

	for _, req := range requests {
		invitation, err := s.CreateInvitation(ctx, req)
		if err != nil {
			// Check if invitation was created (non-nil) but email failed
			if invitation != nil {
				// Invitation created successfully, but email sending failed
				result.Successful = append(result.Successful, invitation)
				result.EmailSendFailures = append(result.EmailSendFailures, EmailSendFailure{
					Email:        req.Email,
					InvitationID: invitation.ID.String(),
					Error:        err.Error(),
				})
				s.logger.Warn("Invitation created but email failed to send",
					domain.Field{Key: "email", Value: req.Email},
					domain.Field{Key: "invitation_id", Value: invitation.ID.String()},
					domain.Field{Key: "error", Value: err.Error()})
			} else {
				// Invitation creation failed (validation, database, etc.)
				result.Failed = append(result.Failed, BulkInvitationError{
					Email: req.Email,
					Role:  req.Role,
					Error: err.Error(),
				})
			}
			continue
		}
		// Both invitation and email succeeded
		result.Successful = append(result.Successful, invitation)
	}

	s.logger.Info("Bulk invitations processed",
		domain.Field{Key: "total", Value: len(requests)},
		domain.Field{Key: "successful", Value: len(result.Successful)},
		domain.Field{Key: "failed", Value: len(result.Failed)},
		domain.Field{Key: "email_failures", Value: len(result.EmailSendFailures)})

	return result, nil
}

// AcceptInvitationRequest represents a request to accept an invitation
// Supports two authentication methods:
// 1. Password-based: requires password field
// 2. Magic link-based: requires magic_link_token field (for passwordless)
type AcceptInvitationRequest struct {
	Token          string `json:"token" binding:"required"`
	FirstName      string `json:"first_name"`       // Required for new users, optional for auto-link
	LastName       string `json:"last_name"`        // Required for new users, optional for auto-link
	Password       string `json:"password"`         // Required for password auth, omit for magic link/auto-link
	MagicLinkToken string `json:"magic_link_token"` // Required for magic link auth, omit for password
}

// AcceptInvitation accepts a team invitation and creates/updates user
// For new users: creates user account with provided credentials
// For existing users: adds the invitation role to their account
// Supports two authentication methods:
// 1. Password-based: requires password field (creates user with password)
// 2. Magic link-based: requires magic_link_token field (passwordless, verifies via magic link)
func (s *TeamInvitationService) AcceptInvitation(ctx context.Context, req AcceptInvitationRequest) (*userDomain.User, error) {
	s.logger.Info("Accepting team invitation")

	// Validate token
	if req.Token == "" {
		return nil, domain.NewValidationError("token", "token is required")
	}

	// Determine authentication method (may be empty for auto-link flow)
	isMagicLinkAuth := req.MagicLinkToken != ""
	isPasswordAuth := req.Password != ""
	isAutoLinkAttempt := !isMagicLinkAuth && !isPasswordAuth && req.FirstName == "" && req.LastName == ""

	// Find invitation by token
	invitation, err := s.invitationRepo.FindByToken(ctx, req.Token)
	if err != nil {
		s.logger.Warn("Invitation not found", domain.Field{Key: "error", Value: err.Error()})
		return nil, domain.NewBusinessLogicError("invalid_token", "invalid or expired invitation")
	}

	// Accept invitation (validates expiration and status)
	if err := invitation.Accept(); err != nil {
		s.logger.Warn("Invitation acceptance failed",
			domain.Field{Key: "email", Value: invitation.Email.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, err
	}

	// Get role for invitation
	role, err := s.roleRepo.FindBySlug(ctx, invitation.TenantID, invitation.Role)
	if err != nil {
		s.logger.Error("Role not found for invitation",
			domain.Field{Key: "role", Value: invitation.Role},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, domain.NewBusinessLogicError("role_not_found", "role specified in invitation not found")
	}

	// Auto-link: if this is a token-only request (no password, no magic link, no name),
	// check if the invited email already has an active account. If so, create a membership
	// and return immediately — no credentials needed.
	if isAutoLinkAttempt && s.membershipRepo != nil {
		globalUser, globalErr := s.userRepo.FindByEmailGlobal(ctx, invitation.Email)
		if globalErr == nil && globalUser != nil && globalUser.Status == userDomain.UserStatusActive {
			s.logger.Info("Auto-link: existing active user found — creating membership",
				domain.Field{Key: "email", Value: invitation.Email.String()},
				domain.Field{Key: "existing_user_id", Value: globalUser.GetID().String()},
				domain.Field{Key: "target_tenant_id", Value: invitation.TenantID.String()})
			return s.addMembershipFromInvitation(ctx, globalUser, invitation, role)
		}
		// Not an existing user — this is an invalid auto-link attempt.
		// Fall through to require name + credentials.
		return nil, domain.NewValidationError("authentication", "first_name, last_name, and password or magic_link_token are required")
	}

	// For non-auto-link: validate name and credentials
	if req.FirstName == "" {
		return nil, domain.NewValidationError("first_name", "first name is required")
	}
	if req.LastName == "" {
		return nil, domain.NewValidationError("last_name", "last name is required")
	}
	if !isMagicLinkAuth && !isPasswordAuth {
		return nil, domain.NewValidationError("authentication", "either password or magic_link_token is required")
	}
	if isPasswordAuth && len(req.Password) < 8 {
		return nil, domain.NewValidationError("password", "password must be at least 8 characters")
	}

	// If using magic link authentication, validate the magic link token
	if isMagicLinkAuth {
		if s.magicLinkValidator == nil {
			s.logger.Error("Magic link authentication requested but validator not configured")
			return nil, domain.NewBusinessLogicError("magic_link_not_supported", "magic link authentication is not configured")
		}

		// Validate magic link token matches the invitation email
		if err := s.magicLinkValidator.ValidateAndConsumeMagicLinkForInvitation(ctx, req.MagicLinkToken, invitation.Email); err != nil {
			s.logger.Warn("Magic link validation failed",
				domain.Field{Key: "email", Value: invitation.Email.String()},
				domain.Field{Key: "error", Value: err.Error()})
			return nil, domain.NewBusinessLogicError("invalid_magic_link", "magic link token is invalid or expired")
		}

		s.logger.Info("Magic link validated successfully for invitation",
			domain.Field{Key: "email", Value: invitation.Email.String()})
	}

	// Check if user already exists in this tenant
	user, err := s.userRepo.FindByEmail(ctx, invitation.Email, invitation.TenantID)

	if err != nil {

		s.logger.Info("Creating new user from invitation",
			domain.Field{Key: "email", Value: invitation.Email.String()},
			domain.Field{Key: "tenant_id", Value: invitation.TenantID.String()},
			domain.Field{Key: "auth_method", Value: map[bool]string{true: "magic_link", false: "password"}[isMagicLinkAuth]})

		// Create user based on authentication method
		if isMagicLinkAuth {
			// Create passwordless user for magic link authentication
			user, err = userDomain.NewUserPasswordlessWithRole(
				invitation.Email,
				req.FirstName,
				req.LastName,
				*role,
				invitation.TenantID,
			)
		} else {
			// Create user with password
			user, err = userDomain.NewUserWithRole(
				invitation.Email,
				req.Password,
				req.FirstName,
				req.LastName,
				*role,
				invitation.TenantID,
			)
		}
		if err != nil {
			s.logger.Error("Failed to create user",
				domain.Field{Key: "error", Value: err.Error()})
			return nil, fmt.Errorf("failed to create user: %w", err)
		}

		// Set preferred language from invitation locale
		if invitation.Locale != "" {
			user.PreferredLanguage = invitation.Locale
		}

		// Enforce the agency-staff seat quota before minting a NEW staff user.
		// Only agency-category roles (except the agency owner) count against the
		// "users" quota; external owner/renter/vendor invitations are governed by
		// their own entity quotas, so this never double-counts them.
		if s.quota != nil && role != nil && role.Category == "agency" && role.Slug != "agency_owner" {
			count, cErr := s.userRepo.CountAgencyStaff(ctx, invitation.TenantID)
			if cErr != nil {
				return nil, fmt.Errorf("failed to count agency staff for quota check: %w", cErr)
			}
			ok, qErr := s.quota.WithinQuota(ctx, invitation.TenantID, "users", count)
			if qErr != nil {
				return nil, fmt.Errorf("failed to check users quota: %w", qErr)
			}
			if !ok {
				return nil, userDomain.ErrUserQuotaExceeded
			}
		}

		// Save user to repository (in-tenant write → pilot repo enlists in the accept tx)
		if err := s.userWriter().Create(ctx, user); err != nil {
			s.logger.Error("Failed to save user",
				domain.Field{Key: "error", Value: err.Error()})
			return nil, fmt.Errorf("failed to save user: %w", err)
		}

		s.logger.Info("User created successfully from invitation",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "email", Value: user.Email.String()},
			domain.Field{Key: "auth_method", Value: map[bool]string{true: "magic_link", false: "password"}[isMagicLinkAuth]})

		// Create a tenant membership for the new user's home tenant, so tenant
		// access has a single source of truth (tenant_memberships) and never relies
		// on users.tenant_id alone. Best-effort: a membership failure must not block
		// onboarding — the home-membership backfill migration is the safety net.
		if s.membershipRepo != nil {
			membership := userDomain.NewTenantMembership(user.GetID(), invitation.TenantID, &role.ID, invitation.Locale)
			if err := s.membershipRepo.Create(ctx, membership); err != nil {
				s.logger.Warn("Failed to create home tenant membership for new user (non-fatal)",
					domain.Field{Key: "user_id", Value: user.GetID().String()},
					domain.Field{Key: "tenant_id", Value: invitation.TenantID.String()},
					domain.Field{Key: "error", Value: err.Error()})
			}
		}
	} else {
		// User exists - add role from invitation
		s.logger.Info("Adding role to existing user",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "role", Value: role.Slug})

		if err := user.AddRole(*role); err != nil {
			s.logger.Error("Failed to add role to user",
				domain.Field{Key: "error", Value: err.Error()})
			return nil, err
		}

		if err := s.userWriter().Update(ctx, user); err != nil {
			s.logger.Error("Failed to update user with new role",
				domain.Field{Key: "error", Value: err.Error()})
			return nil, fmt.Errorf("failed to update user: %w", err)
		}

		s.logger.Info("Role added to existing user",
			domain.Field{Key: "user_id", Value: user.GetID().String()})
	}

	// Update invitation to mark as accepted
	if err := s.invitationRepo.Update(ctx, invitation); err != nil {
		s.logger.Error("Failed to update invitation",
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to update invitation: %w", err)
	}

	// Publish team invitation accepted event (if a tx writer is configured)
	if s.txWriter != nil {
		event := userDomain.NewTeamInvitationAcceptedEventWithMetadata(
			invitation.ID,
			invitation.Email.String(),
			invitation.Role,
			user.GetID(),
			invitation.TenantID,
			invitation.Metadata,
		)

		publishErr := s.txWriter.PublishAcceptedEvent(ctx, event)

		if publishErr != nil {
			// Log error but don't fail the acceptance
			s.logger.Warn("Failed to publish invitation accepted event",
				domain.Field{Key: "error", Value: publishErr.Error()})
		}
	}

	// Run the party-type-specific accept-time linker (e.g. backfill the owner
	// entity link, email-based, best-effort). The main signup path creates a
	// property_owner user but previously never linked the owner.owners row, so
	// the owner portal couldn't resolve "my properties" by user_id. Email-based
	// so it is robust to stale/absent metadata.owner_id. No-op for party types
	// with no registered linker (staff/vendor today).
	s.dispatchLinkOnAccept(ctx, invitation, user)

	s.logger.Info("Team invitation accepted successfully",
		domain.Field{Key: "user_id", Value: user.GetID().String()},
		domain.Field{Key: "email", Value: user.Email.String()})

	return user, nil
}

// addMembershipFromInvitation creates a TenantMembership for an existing active user
// and marks the invitation as accepted. It is called when the invited email already
// belongs to an active user account in another tenant.
func (s *TeamInvitationService) addMembershipFromInvitation(
	ctx context.Context,
	existingUser *userDomain.User,
	invitation *userDomain.TeamInvitation,
	role *userDomain.Role,
) (*userDomain.User, error) {
	// Build membership with the invitation's preferred language
	membership := userDomain.NewTenantMembership(
		existingUser.GetID(),
		invitation.TenantID,
		&role.ID,
		invitation.Locale,
	)

	if err := s.membershipRepo.Create(ctx, membership); err != nil {
		s.logger.Error("Failed to create tenant membership from invitation",
			domain.Field{Key: "user_id", Value: existingUser.GetID().String()},
			domain.Field{Key: "tenant_id", Value: invitation.TenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to create membership: %w", err)
	}

	s.logger.Info("Tenant membership created from invitation",
		domain.Field{Key: "membership_id", Value: membership.ID.String()},
		domain.Field{Key: "user_id", Value: existingUser.GetID().String()},
		domain.Field{Key: "tenant_id", Value: invitation.TenantID.String()})

	// Run the party-type-specific accept-time linker (e.g. backfill
	// owner.owners.user_id if the owner record predates portal access).
	// Non-fatal: membership is already persisted, linker failure shouldn't roll
	// it back.
	s.dispatchLinkOnAccept(ctx, invitation, existingUser)

	// Persist the accepted state (Accept() was already called in AcceptInvitation before
	// this helper is invoked, so the invitation is already in InvitationStatusAccepted).
	if err := s.invitationRepo.Update(ctx, invitation); err != nil {
		s.logger.Error("Failed to update invitation after membership creation",
			domain.Field{Key: "invitation_id", Value: invitation.ID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to update invitation: %w", err)
	}

	// Publish accepted event if a tx writer is configured
	if s.txWriter != nil {
		event := userDomain.NewTeamInvitationAcceptedEventWithMetadata(
			invitation.ID,
			invitation.Email.String(),
			invitation.Role,
			existingUser.GetID(),
			invitation.TenantID,
			invitation.Metadata,
		)
		publishErr := s.txWriter.PublishAcceptedEvent(ctx, event)
		if publishErr != nil {
			s.logger.Warn("Failed to publish invitation accepted event after membership creation",
				domain.Field{Key: "error", Value: publishErr.Error()})
		}
	}

	s.logger.Info("Invitation accepted via membership auto-link",
		domain.Field{Key: "user_id", Value: existingUser.GetID().String()},
		domain.Field{Key: "email", Value: existingUser.Email.String()})

	return existingUser, nil
}

// RevokeInvitation revokes a pending invitation
func (s *TeamInvitationService) RevokeInvitation(ctx context.Context, invitationID, revokedBy, tenantID domain.ID) error {
	s.logger.Info("Revoking team invitation",
		domain.Field{Key: "invitation_id", Value: invitationID.String()},
		domain.Field{Key: "revoked_by", Value: revokedBy.String()})

	// SECURITY: Validate tenant ownership
	invitation, err := s.invitationRepo.FindByID(ctx, invitationID, tenantID)
	if err != nil {
		return err
	}

	// Revoke invitation
	if err := invitation.Revoke(revokedBy); err != nil {
		return err
	}

	// Update in database
	if err := s.invitationRepo.Update(ctx, invitation); err != nil {
		s.logger.Error("Failed to update invitation",
			domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to update invitation: %w", err)
	}

	s.logger.Info("Team invitation revoked successfully",
		domain.Field{Key: "invitation_id", Value: invitationID.String()})

	return nil
}

// ResendInvitation resends an invitation email
func (s *TeamInvitationService) ResendInvitation(ctx context.Context, invitationID, tenantID domain.ID) error {
	s.logger.Info("Resending team invitation",
		domain.Field{Key: "invitation_id", Value: invitationID.String()})

	// SECURITY: Validate tenant ownership
	invitation, err := s.invitationRepo.FindByID(ctx, invitationID, tenantID)
	if err != nil {
		return err
	}

	// Check if can be resent
	if !invitation.CanBeResent() {
		return domain.NewBusinessLogicError("cannot_resend", "invitation cannot be resent")
	}

	// Regenerate token if expired or revoked; extend expiry for still-pending invitations
	if invitation.IsExpired() || invitation.Status == userDomain.InvitationStatusRevoked {
		if err := invitation.RegenerateToken(); err != nil {
			return err
		}
		if err := s.invitationRepo.Update(ctx, invitation); err != nil {
			return fmt.Errorf("failed to update invitation: %w", err)
		}
	} else if invitation.Status == userDomain.InvitationStatusPending {
		// Extend expiry on resend so the recipient has a fresh window
		invitation.ExpiresAt = time.Now().UTC().Add(7 * 24 * time.Hour)
		invitation.UpdatedAt = time.Now().UTC()
		if err := s.invitationRepo.Update(ctx, invitation); err != nil {
			return fmt.Errorf("failed to update invitation expiry: %w", err)
		}
	}

	// Get inviter information
	inviter, err := s.userRepo.FindByID(ctx, invitation.InvitedBy)
	if err != nil {
		s.logger.Warn("Failed to get inviter information", domain.Field{Key: "error", Value: err.Error()})
	}

	// Generate invitation URL with locale for frontend language selection
	resendLocale := s.resolveLocale(ctx, invitation.Locale, invitation.TenantID)
	invitationURL := fmt.Sprintf("%s/invitations/accept?token=%s", s.baseURL, url.QueryEscape(invitation.Token))
	if resendLocale != "" {
		invitationURL += "&lang=" + url.QueryEscape(resendLocale)
	}

	// Send invitation email
	inviterName := "MAAGI Team"
	if inviter != nil {
		inviterName = fmt.Sprintf("%s %s", inviter.FirstName, inviter.LastName)
	}

	// Resolve tenant name for email
	tenantName := s.resolveTenantName(ctx, tenantID)

	if err := s.emailService.SendInvitationEmail(ctx, invitation.Email.String(), invitationURL, inviterName, tenantName, getRoleDisplayName(invitation.Role), resendLocale); err != nil {
		s.logger.Error("Failed to send invitation email",
			domain.Field{Key: "email", Value: invitation.Email.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to send invitation email: %w", err)
	}

	s.logger.Info("Team invitation resent successfully",
		domain.Field{Key: "invitation_id", Value: invitationID.String()})

	return nil
}

// ListInvitations lists invitations for a tenant with filters
// FindMemberByEmail resolves the user account linked to an invitation email within
// a tenant (email is globally unique). Used to enrich accepted invitation rows with
// their user id + active state so the invitations UI can offer account actions.
// Returns found=false when no user matches (e.g. a pending invitation).
func (s *TeamInvitationService) FindMemberByEmail(ctx context.Context, tenantID domain.ID, email string) (userID domain.ID, active bool, found bool) {
	em, err := domain.NewEmail(email)
	if err != nil {
		return domain.ID{}, false, false
	}
	// Global lookup (email is globally unique): a member can belong to this tenant
	// via an active membership while their user row's home tenant is another, so a
	// tenant-scoped lookup would miss cross-tenant members. tenantID is retained for
	// signature stability / future scoping.
	_ = tenantID
	u, err := s.userRepo.FindByEmailGlobal(ctx, em)
	if err != nil || u == nil {
		return domain.ID{}, false, false
	}
	return u.GetID(), u.Status == userDomain.UserStatusActive, true
}

func (s *TeamInvitationService) ListInvitations(ctx context.Context, tenantID domain.ID, filters InvitationFilters) ([]*userDomain.TeamInvitation, error) {
	s.logger.Info("Listing team invitations",
		domain.Field{Key: "tenant_id", Value: tenantID.String()})

	// SECURITY: Validate tenant ID
	if tenantID.IsEmpty() {
		return nil, domain.NewValidationError("tenant_id", "tenant ID is required")
	}

	invitations, err := s.invitationRepo.List(ctx, tenantID, filters)
	if err != nil {
		s.logger.Error("Failed to list invitations",
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to list invitations: %w", err)
	}

	// PartyType is derived (not a stored column), so filter in-memory.
	if filters.PartyType != nil && *filters.PartyType != "" {
		filtered := make([]*userDomain.TeamInvitation, 0, len(invitations))
		for _, inv := range invitations {
			if inv.PartyType() == *filters.PartyType {
				filtered = append(filtered, inv)
			}
		}
		invitations = filtered
	}

	return invitations, nil
}

// CleanupExpiredInvitations removes expired invitations
func (s *TeamInvitationService) CleanupExpiredInvitations(ctx context.Context) error {
	s.logger.Info("Cleaning up expired team invitations")

	if err := s.invitationRepo.DeleteExpired(ctx); err != nil {
		s.logger.Error("Failed to cleanup expired invitations",
			domain.Field{Key: "error", Value: err.Error()})
		return err
	}

	s.logger.Info("Expired team invitations cleaned up successfully")
	return nil
}

// ValidateInvitationTokenResponse contains enriched invitation details for validation
type ValidateInvitationTokenResponse struct {
	ID               domain.ID `json:"id"`
	Email            string    `json:"email"`
	Role             string    `json:"role"`
	RoleName         string    `json:"role_name"`
	OrganizationName string    `json:"organization_name"`
	InviterName      string    `json:"inviter_name"`
	ExpiresAt        string    `json:"expires_at"`
	Status           string    `json:"status"`
	// Pre-populated name fields from linked entity (e.g., owner)
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	// Entity type for context (e.g., "individual", "company", "joint_tenancy")
	EntityType string `json:"entity_type,omitempty"`
	// Cross-tenant auto-link flags
	// ExistingUser is true when the invited email already has an active account in another tenant.
	// The frontend should skip the account-creation form and go straight to acceptance.
	ExistingUser bool `json:"existing_user"`
	// RequiresAuth is true when the existing user has no usable password (passwordless / wizard
	// auto-generated hash) and must authenticate via another method before accepting.
	RequiresAuth bool `json:"requires_auth"`
	// PartyType classifies the invitation for the canonical, party-type-agnostic
	// validate endpoint: staff|owner|vendor for team-invitations-engine rows,
	// "renter" when this response was built from a renter-token fallback (see
	// TeamInvitationHandler.ValidateInvitation).
	PartyType string `json:"party_type"`
}

// OwnerLookupService interface for fetching owner data from the owner module
// This allows the invitation service to look up owner information without tight coupling
type OwnerLookupService interface {
	GetOwnerNameByID(ctx context.Context, tenantID, ownerID domain.ID) (firstName, lastName, ownerType string, err error)
}

// ValidateInvitationToken validates an invitation token and returns enriched details
// This is a public endpoint - no authentication required
func (s *TeamInvitationService) ValidateInvitationToken(ctx context.Context, token string) (*ValidateInvitationTokenResponse, error) {
	s.logger.Info("Validating invitation token")

	if token == "" {
		return nil, domain.NewValidationError("token", "token is required")
	}

	// Find invitation by token
	invitation, err := s.invitationRepo.FindByToken(ctx, token)
	if err != nil {
		s.logger.Warn("Invitation not found", domain.Field{Key: "error", Value: err.Error()})
		return nil, domain.NewNotFoundError("invitation", "invitation not found")
	}

	// Check if invitation is valid (not expired, not already used)
	if !invitation.IsValid() {
		if invitation.IsExpired() {
			return nil, domain.NewBusinessLogicError("invitation_expired", "invitation has expired")
		}
		if invitation.Status == userDomain.InvitationStatusAccepted {
			return nil, domain.NewBusinessLogicError("invitation_already_used", "invitation has already been accepted")
		}
		if invitation.Status == userDomain.InvitationStatusRevoked {
			return nil, domain.NewBusinessLogicError("invitation_revoked", "invitation has been revoked")
		}
		return nil, domain.NewBusinessLogicError("invitation_invalid", "invitation is not valid")
	}

	// Fetch role information
	roleName := invitation.Role
	role, err := s.roleRepo.FindBySlug(ctx, invitation.TenantID, invitation.Role)
	if err == nil && role != nil {
		roleName = role.Name
	} else {
		s.logger.Warn("Failed to fetch role information",
			domain.Field{Key: "role", Value: invitation.Role},
			domain.Field{Key: "error", Value: err})
	}

	// Fetch inviter information
	inviterName := "MAAGI Team"
	inviter, err := s.userRepo.FindByID(ctx, invitation.InvitedBy)
	if err == nil && inviter != nil {
		inviterName = fmt.Sprintf("%s %s", inviter.FirstName, inviter.LastName)
	} else {
		s.logger.Warn("Failed to fetch inviter information",
			domain.Field{Key: "inviter_id", Value: invitation.InvitedBy.String()},
			domain.Field{Key: "error", Value: err})
	}

	// Fetch organization name from tenant
	organizationName := s.resolveTenantName(ctx, invitation.TenantID)

	// Try to fetch pre-populated name from linked entity (e.g., owner)
	var firstName, lastName, entityType string
	if s.ownerLookupService != nil && invitation.Metadata != nil {
		// Check if this invitation is linked to an owner
		if ownerIDStr, ok := invitation.Metadata["owner_id"].(string); ok && ownerIDStr != "" {
			ownerID, err := domain.ParseID(ownerIDStr)
			if err == nil {
				fetchedFirstName, fetchedLastName, fetchedOwnerType, err := s.ownerLookupService.GetOwnerNameByID(ctx, invitation.TenantID, ownerID)
				if err == nil {
					firstName = fetchedFirstName
					lastName = fetchedLastName
					entityType = fetchedOwnerType
					s.logger.Info("Fetched owner name for invitation",
						domain.Field{Key: "owner_id", Value: ownerIDStr},
						domain.Field{Key: "first_name", Value: firstName},
						domain.Field{Key: "last_name", Value: lastName},
						domain.Field{Key: "owner_type", Value: entityType})
				} else {
					s.logger.Warn("Failed to fetch owner information for invitation",
						domain.Field{Key: "owner_id", Value: ownerIDStr},
						domain.Field{Key: "error", Value: err.Error()})
				}
			}
		}
	}

	// Check whether the invited email already has an active account in any tenant.
	// This information lets the frontend skip the sign-up form and show a one-click
	// "join this workspace" flow instead.
	existingUser := false
	requiresAuth := false
	if globalUser, globalErr := s.userRepo.FindByEmailGlobal(ctx, invitation.Email); globalErr == nil && globalUser != nil {
		if globalUser.Status == userDomain.UserStatusActive {
			existingUser = true
			// A passwordless or wizard-auto-generated password hash means the user
			// cannot log in with a password and must use another auth method first.
			ph := globalUser.PasswordHash
			if ph == "" || len(ph) < 8 ||
				len(ph) >= 5 && ph[:5] == "temp_" ||
				len(ph) >= 12 && ph[:12] == "wizard_auto_" {
				requiresAuth = true
			}
		}
	}

	s.logger.Info("Invitation token validated successfully",
		domain.Field{Key: "invitation_id", Value: invitation.ID.String()},
		domain.Field{Key: "email", Value: invitation.Email.String()},
		domain.Field{Key: "existing_user", Value: existingUser})

	return &ValidateInvitationTokenResponse{
		ID:               invitation.ID,
		Email:            invitation.Email.String(),
		Role:             invitation.Role,
		RoleName:         roleName,
		OrganizationName: organizationName,
		InviterName:      inviterName,
		ExpiresAt:        invitation.ExpiresAt.Format(time.RFC3339),
		Status:           string(invitation.Status),
		FirstName:        firstName,
		LastName:         lastName,
		EntityType:       entityType,
		ExistingUser:     existingUser,
		RequiresAuth:     requiresAuth,
		PartyType:        invitation.PartyType(),
	}, nil
}
