package services

import (
	"context"
	"encoding/json"
	"fmt"

	authDomain "maagi/internal/modules/auth/domain"
	userDomain "maagi/internal/modules/user/domain"
	tenantServices "maagi/internal/modules/tenant/application/services"
	"maagi/internal/modules/auth/application/interfaces"
	"maagi/internal/shared/domain"
)

// MagicLinkService handles magic link authentication operations
type MagicLinkService struct {
	magicLinkRepo MagicLinkRepository
	userRepo      interfaces.AuthUserRepository
	roleRepo      RoleRepository
	tenantService TenantService
	emailService  EmailService
	authService   *AuthenticationService
	cache         domain.CacheManager // For wizard status tracking
	logger        domain.Logger
	baseURL       string // Frontend base URL for magic links
}

// MagicLinkRepository interface for magic link persistence
type MagicLinkRepository interface {
	Save(ctx context.Context, link *authDomain.MagicLink) error
	FindByToken(ctx context.Context, token string) (*authDomain.MagicLink, error)
	FindByEmailAndTenant(ctx context.Context, email domain.Email, tenantID domain.ID) ([]*authDomain.MagicLink, error)
	FindByEmail(ctx context.Context, email domain.Email) ([]*authDomain.MagicLink, error)
	DeleteExpired(ctx context.Context) error
	Delete(ctx context.Context, id domain.ID) error
}

// RoleRepository interface for role operations
type RoleRepository interface {
	FindBySlug(ctx context.Context, tenantID domain.ID, slug string) (*userDomain.Role, error)
}

// TenantService interface for tenant operations
type TenantService interface {
	CreateTenantExpress(ctx context.Context, req tenantServices.ExpressTenantRequest) (*tenantServices.ExpressTenantResponse, error)
}

// EmailService interface for sending emails
type EmailService interface {
	SendMagicLinkEmail(ctx context.Context, email, magicLinkURL string) error
}

// NewMagicLinkService creates a new magic link service
func NewMagicLinkService(
	magicLinkRepo MagicLinkRepository,
	userRepo interfaces.AuthUserRepository,
	roleRepo RoleRepository,
	tenantService TenantService,
	emailService EmailService,
	authService *AuthenticationService,
	cache domain.CacheManager,
	logger domain.Logger,
	baseURL string,
) *MagicLinkService {
	return &MagicLinkService{
		magicLinkRepo: magicLinkRepo,
		userRepo:      userRepo,
		roleRepo:      roleRepo,
		tenantService: tenantService,
		emailService:  emailService,
		authService:   authService,
		cache:         cache,
		logger:        logger,
		baseURL:       baseURL,
	}
}

// GenerateMagicLink generates and sends a magic link to the user's email
func (s *MagicLinkService) GenerateMagicLink(ctx context.Context, emailStr string, tenantID domain.ID) error {
	s.logger.Info("Generating magic link",
		domain.Field{Key: "email", Value: emailStr},
		domain.Field{Key: "tenant_id", Value: tenantID.String()})

	// Validate email
	email, err := domain.NewEmail(emailStr)
	if err != nil {
		return fmt.Errorf("invalid email: %w", err)
	}

	// tenant_id is optional for new agency signups
	// For new signups (empty tenantID), we'll skip tenant-specific checks

	// Check for rate limiting: max 3 unused magic links per hour
	var existingLinks []*authDomain.MagicLink
	if !tenantID.IsEmpty() {
		// For existing tenants: check rate limiting within the tenant
		existingLinks, err = s.magicLinkRepo.FindByEmailAndTenant(ctx, email, tenantID)
		if err != nil {
			return fmt.Errorf("failed to check existing magic links: %w", err)
		}
	} else {
		// For new signups: check rate limiting across all tenants for this email
		// This prevents abuse while allowing new signups
		existingLinks, err = s.magicLinkRepo.FindByEmail(ctx, email)
		if err != nil {
			s.logger.Info("No existing magic links found for email (new signup)",
				domain.Field{Key: "email", Value: emailStr})
			// Continue with empty list if error (could be "not found")
			existingLinks = []*authDomain.MagicLink{}
		}
	}

	// Count unused, non-expired links
	unusedCount := 0
	for _, link := range existingLinks {
		if !link.IsExpired() && !link.IsUsed() {
			unusedCount++
		}
	}

	if unusedCount >= 3 {
		s.logger.Warn("Magic link rate limit exceeded",
			domain.Field{Key: "email", Value: emailStr},
			domain.Field{Key: "tenant_id", Value: tenantID.String()})
		return domain.NewBusinessLogicError("rate_limit_exceeded", "too many magic link requests, please try again later")
	}

	// Verify user exists in this tenant
	var user *userDomain.User
	if !tenantID.IsEmpty() {
		user, err = s.userRepo.FindByEmail(ctx, email, tenantID)
		if err != nil {
			// User doesn't exist in this tenant — do not send email
			// Log for audit trail and return nil (caller returns success to prevent enumeration)
			s.logger.Info("Magic link skipped - user not found in tenant",
				domain.Field{Key: "email", Value: emailStr},
				domain.Field{Key: "tenant_id", Value: tenantID.String()})
			return nil
		}
	} else {
		// No tenant ID — handler should have already caught non-existent users
		// This path should only be reached for signup flows
		s.logger.Info("Magic link request without tenant ID (signup flow)",
			domain.Field{Key: "email", Value: emailStr})
	}

	// Use system user ID as creator for now (or user ID if found)
	createdBy := domain.NewID()
	if user != nil {
		createdBy = user.GetID()
	}

	// Create magic link
	magicLink, err := authDomain.NewMagicLink(email, tenantID, createdBy)
	if err != nil {
		return fmt.Errorf("failed to create magic link: %w", err)
	}

	// Save to database
	if err := s.magicLinkRepo.Save(ctx, magicLink); err != nil {
		s.logger.Error("Failed to save magic link",
			domain.Field{Key: "email", Value: emailStr},
			domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to save magic link: %w", err)
	}

	// Generate magic link URL using configured base URL (include email for wizard flow)
	magicLinkURL := fmt.Sprintf("%s/auth/verify?token=%s&email=%s", s.baseURL, magicLink.Token, emailStr)

	// Send email with magic link
	if err := s.emailService.SendMagicLinkEmail(ctx, emailStr, magicLinkURL); err != nil {
		s.logger.Error("Failed to send magic link email",
			domain.Field{Key: "email", Value: emailStr},
			domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to send magic link email: %w", err)
	}

	s.logger.Info("Magic link sent successfully",
		domain.Field{Key: "email", Value: emailStr},
		domain.Field{Key: "tenant_id", Value: tenantID.String()})

	return nil
}

// ValidateMagicLink validates a magic link token and returns authentication result
func (s *MagicLinkService) ValidateMagicLink(ctx context.Context, token string) (*AuthResponse, error) {
	s.logger.Info("Validating magic link token")

	if token == "" {
		return nil, domain.NewValidationError("token", "token is required")
	}

	// Find magic link by token
	magicLink, err := s.magicLinkRepo.FindByToken(ctx, token)
	if err != nil {
		s.logger.Warn("Magic link not found", domain.Field{Key: "error", Value: err.Error()})
		return nil, domain.NewBusinessLogicError("invalid_token", "invalid or expired magic link")
	}

	// Check basic validation (expiration and usage) WITHOUT marking as used yet
	if magicLink.IsExpired() {
		s.logger.Warn("Magic link expired",
			domain.Field{Key: "email", Value: magicLink.Email.String()})
		return nil, domain.NewBusinessLogicError("magic_link_expired", "magic link has expired")
	}

	if magicLink.IsUsed() {
		s.logger.Warn("Magic link already used",
			domain.Field{Key: "email", Value: magicLink.Email.String()})
		return nil, domain.NewBusinessLogicError("magic_link_used", "magic link has already been used")
	}

	// Handle two cases: existing user login vs new agency signup
	var user *userDomain.User

	if magicLink.TenantID == nil {
		// New agency signup flow - tenant and user don't exist yet
		// Do NOT mark the link as used yet - it will be consumed when they complete the wizard
		s.logger.Info("Processing magic link for new agency signup",
			domain.Field{Key: "email", Value: magicLink.Email.String()})

		// Return error indicating they should complete the signup wizard
		// The link remains valid until they complete the wizard or it expires
		return nil, domain.NewBusinessLogicError("signup_incomplete",
			"Please complete the agency signup wizard to create your account")
	}

	// Existing user login flow - find user by email and tenant
	user, err = s.userRepo.FindByEmail(ctx, magicLink.Email, *magicLink.TenantID)
	if err != nil {
		s.logger.Error("User not found for magic link",
			domain.Field{Key: "email", Value: magicLink.Email.String()},
			domain.Field{Key: "tenant_id", Value: magicLink.TenantID.String()})
		return nil, domain.NewBusinessLogicError("user_not_found", "no user found with this email")
	}

	// Verify user is active
	if !user.IsActive() {
		s.logger.Warn("Inactive user attempted login via magic link",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "status", Value: string(user.GetStatus())})
		return nil, domain.NewBusinessLogicError("user_inactive", "user account is not active")
	}

	// Refuse sign-in for suspended/inactive tenants (fails closed)
	if user.GetTenantID() != (domain.ID{}) {
		if _, tErr := s.authService.resolveTenantForSignIn(ctx, user.GetTenantID(), magicLink.Email.String()); tErr != nil {
			return nil, tErr
		}
	}

	// Every check passed: use the link up now. A link refused above (no account,
	// inactive account, suspended or deactivated agency) stays usable until it
	// expires, for when the account or agency is active again.
	if err := magicLink.Validate(); err != nil {
		s.logger.Warn("Magic link validation failed",
			domain.Field{Key: "email", Value: magicLink.Email.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, err
	}
	if err := s.magicLinkRepo.Save(ctx, magicLink); err != nil {
		s.logger.Error("Failed to update magic link",
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to update magic link: %w", err)
	}

	// Generate JWT tokens using existing auth service
	accessToken, refreshToken, err := s.authService.generateTokens(user)
	if err != nil {
		s.logger.Error("Failed to generate tokens",
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Create session
	session, err := authDomain.NewSession(user.GetID(), domain.NewID().String(), refreshToken,
		magicLink.ExpiresAt.Add(7*24*60*60*1000000000)) // 7 days from now
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	session.UpdateMetadata(magicLink.UserAgent, magicLink.IPAddress)

	if err := s.authService.sessionRepo.Create(ctx, session); err != nil {
		s.logger.Error("Failed to create session",
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	// Record login
	user.RecordLogin()
	if err := s.userRepo.Update(ctx, user); err != nil {
		s.logger.Error("Failed to update last login",
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail authentication for this
	}
	s.authService.activateOnboardingTenant(ctx, user.GetTenantID())

	s.logger.Info("Magic link authentication successful",
		domain.Field{Key: "user_id", Value: user.GetID().String()},
		domain.Field{Key: "email", Value: user.GetEmail().String()})

	return &AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.authService.jwtExpiry.Seconds()),
	}, nil
}

// SignupTenantResponse represents the response from async signup
type SignupTenantResponse struct {
	TenantID      string
	CorrelationID string
}

// CompleteSignup initiates async magic link signup by creating tenant with metadata
// This method handles the initial part of the agency signup flow:
// 1. Validates magic link token
// 2. Creates tenant/organization with wizard metadata
// 3. Marks magic link as used
// 4. Returns tenant info and correlation ID for SSE tracking
//
// Note: User provisioning happens asynchronously via event handlers
func (s *MagicLinkService) CompleteSignup(ctx context.Context, correlationID string, token string, agencyName string, firstName string, lastName string, planType string) (*SignupTenantResponse, error) {
	s.logger.Info("Starting async signup with magic link",
		domain.Field{Key: "correlation_id", Value: correlationID},
		domain.Field{Key: "agency_name", Value: agencyName},
		domain.Field{Key: "plan_type", Value: planType})

	if token == "" {
		return nil, domain.NewValidationError("token", "token is required")
	}

	if correlationID == "" {
		return nil, domain.NewValidationError("correlation_id", "correlation ID is required")
	}

	// Find magic link by token
	magicLink, err := s.magicLinkRepo.FindByToken(ctx, token)
	if err != nil {
		s.logger.Warn("Magic link not found", domain.Field{Key: "error", Value: err.Error()})
		return nil, domain.NewBusinessLogicError("invalid_token", "invalid or expired magic link")
	}

	// Validate magic link is still valid and unused
	if magicLink.IsExpired() {
		s.logger.Warn("Magic link expired",
			domain.Field{Key: "email", Value: magicLink.Email.String()})
		return nil, domain.NewBusinessLogicError("magic_link_expired", "magic link has expired")
	}

	if magicLink.IsUsed() {
		s.logger.Warn("Magic link already used",
			domain.Field{Key: "email", Value: magicLink.Email.String()})
		return nil, domain.NewBusinessLogicError("magic_link_used", "magic link has already been used")
	}

	// Verify this is a new signup (no tenant_id)
	if magicLink.TenantID != nil {
		s.logger.Warn("Magic link already has tenant, cannot complete signup",
			domain.Field{Key: "email", Value: magicLink.Email.String()},
			domain.Field{Key: "tenant_id", Value: magicLink.TenantID.String()})
		return nil, domain.NewBusinessLogicError("invalid_operation", "this magic link is for existing tenant login, not signup")
	}

	// Create tenant using express flow with wizard metadata
	// NOTE: The tenant.created event will trigger async role and user provisioning
	// Setting CreatedBy to "wizard:{correlation_id}" allows the provisioning handler to:
	// 1. Detect this is a wizard signup
	// 2. Auto-activate the user without email verification
	// 3. Generate JWT tokens and cache them for SSE/polling endpoints
	s.logger.Info("Creating tenant for async wizard signup",
		domain.Field{Key: "correlation_id", Value: correlationID},
		domain.Field{Key: "agency_name", Value: agencyName},
		domain.Field{Key: "email", Value: magicLink.Email.String()})

	tenantResp, err := s.tenantService.CreateTenantExpress(ctx, tenantServices.ExpressTenantRequest{
		OrganizationName: agencyName,
		AdminEmail:       magicLink.Email.String(),
		AdminFirstName:   firstName,
		AdminLastName:    lastName,
		PlanType:         planType,
		Template:         "real-estate",
		Language:         "en",
		CreatedBy:        fmt.Sprintf("wizard:%s", correlationID), // Mark as wizard signup
	})
	if err != nil {
		s.logger.Error("Failed to create tenant",
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}

	s.logger.Info("Tenant created successfully - provisioning will continue asynchronously",
		domain.Field{Key: "tenant_id", Value: tenantResp.TenantID},
		domain.Field{Key: "correlation_id", Value: correlationID},
		domain.Field{Key: "agency_name", Value: agencyName})

	// Mark magic link as used
	if err := magicLink.Validate(); err != nil {
		s.logger.Warn("Magic link validation failed",
			domain.Field{Key: "email", Value: magicLink.Email.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, err
	}

	if err := s.magicLinkRepo.Save(ctx, magicLink); err != nil {
		s.logger.Error("Failed to mark magic link as used",
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to update magic link: %w", err)
	}

	s.logger.Info("Magic link marked as used - returning tenant info for SSE tracking",
		domain.Field{Key: "correlation_id", Value: correlationID},
		domain.Field{Key: "tenant_id", Value: tenantResp.TenantID})

	// Cache wizard signup metadata for polling endpoint
	// This allows the /wizard-status/:id endpoint to look up tenant/email by correlation_id
	wizardData := map[string]interface{}{
		"tenant_id":  tenantResp.TenantID,
		"email":      magicLink.Email.String(),
		"first_name": firstName,
		"last_name":  lastName,
		"status":     "provisioning", // Will be updated to "completed" by UserProvisioningHandler
	}

	wizardJSON, err := json.Marshal(wizardData)
	if err != nil {
		s.logger.Error("Failed to marshal wizard data for cache",
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail the whole signup for caching errors
	} else {
		cacheKey := fmt.Sprintf("wizard:signup:%s", correlationID)
		if err := s.cache.Set(ctx, cacheKey, wizardJSON, 300); err != nil { // 5 min TTL
			s.logger.Error("Failed to cache wizard signup data",
				domain.Field{Key: "correlation_id", Value: correlationID},
				domain.Field{Key: "error", Value: err.Error()})
			// Don't fail the whole signup for caching errors
		} else {
			s.logger.Info("Cached wizard signup data for polling",
				domain.Field{Key: "correlation_id", Value: correlationID},
				domain.Field{Key: "cache_key", Value: cacheKey})
		}
	}

	// Return tenant info - user provisioning happens asynchronously via events
	return &SignupTenantResponse{
		TenantID:      tenantResp.TenantID,
		CorrelationID: correlationID,
	}, nil
}

// WizardStatusResponse represents the status of an async wizard signup
type WizardStatusResponse struct {
	Status       string                 `json:"status"` // "provisioning", "completed", "failed"
	TenantID     string                 `json:"tenant_id,omitempty"`
	User         map[string]interface{} `json:"user,omitempty"`
	AccessToken  string                 `json:"access_token,omitempty"`
	RefreshToken string                 `json:"refresh_token,omitempty"`
	ExpiresIn    int64                  `json:"expires_in,omitempty"`
	Message      string                 `json:"message,omitempty"`
	Progress     int                    `json:"progress,omitempty"` // 0-100 percentage
}

// GetWizardStatus checks the status of an async wizard signup
// This is used by the polling fallback endpoint
func (s *MagicLinkService) GetWizardStatus(ctx context.Context, correlationID string) (*WizardStatusResponse, error) {
	s.logger.Info("Checking wizard signup status",
		domain.Field{Key: "correlation_id", Value: correlationID})

	// Get wizard data from cache
	cacheKey := fmt.Sprintf("wizard:signup:%s", correlationID)
	wizardDataJSON, err := s.cache.Get(ctx, cacheKey)
	if err != nil || len(wizardDataJSON) == 0 {
		s.logger.Warn("Wizard signup data not found in cache",
			domain.Field{Key: "correlation_id", Value: correlationID},
			domain.Field{Key: "error", Value: err})
		return nil, domain.NewNotFoundError("wizard signup", correlationID)
	}

	// Parse wizard data
	var wizardData map[string]interface{}
	if err := json.Unmarshal(wizardDataJSON, &wizardData); err != nil {
		s.logger.Error("Failed to unmarshal wizard data",
			domain.Field{Key: "correlation_id", Value: correlationID},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to parse wizard data: %w", err)
	}

	tenantIDStr, _ := wizardData["tenant_id"].(string)
	emailStr, _ := wizardData["email"].(string)
	status, _ := wizardData["status"].(string)

	// If status is already "completed" in cache, return the cached tokens
	if status == "completed" {
		s.logger.Info("Wizard signup already completed",
			domain.Field{Key: "correlation_id", Value: correlationID})

		return &WizardStatusResponse{
			Status:       "completed",
			TenantID:     tenantIDStr,
			User:         wizardData["user"].(map[string]interface{}),
			AccessToken:  wizardData["access_token"].(string),
			RefreshToken: wizardData["refresh_token"].(string),
			ExpiresIn:    int64(wizardData["expires_in"].(float64)),
			Message:      "Account setup completed successfully",
			Progress:     100,
		}, nil
	}

	// Otherwise, check if user has been provisioned
	tenantID, err := domain.ParseID(tenantIDStr)
	if err != nil {
		s.logger.Error("Invalid tenant ID in wizard data",
			domain.Field{Key: "tenant_id", Value: tenantIDStr},
			domain.Field{Key: "error", Value: err.Error()})
		return &WizardStatusResponse{
			Status:   "failed",
			Message:  "Invalid tenant ID",
			Progress: 0,
		}, nil
	}

	email, err := domain.NewEmail(emailStr)
	if err != nil {
		s.logger.Error("Invalid email in wizard data",
			domain.Field{Key: "email", Value: emailStr},
			domain.Field{Key: "error", Value: err.Error()})
		return &WizardStatusResponse{
			Status:   "failed",
			Message:  "Invalid email",
			Progress: 0,
		}, nil
	}

	// Try to find the user
	user, err := s.userRepo.FindByEmail(ctx, email, tenantID)
	if err != nil || user == nil {
		// User not yet provisioned
		s.logger.Debug("User not yet provisioned",
			domain.Field{Key: "correlation_id", Value: correlationID},
			domain.Field{Key: "email", Value: emailStr})
		return &WizardStatusResponse{
			Status:   "provisioning",
			TenantID: tenantIDStr,
			Message:  "Setting up your account...",
			Progress: 50, // Halfway through - tenant created, waiting for user
		}, nil
	}

	// User found! Check if active
	if user.Status != "active" {
		s.logger.Warn("User found but not active",
			domain.Field{Key: "correlation_id", Value: correlationID},
			domain.Field{Key: "user_status", Value: user.Status})
		return &WizardStatusResponse{
			Status:   "provisioning",
			TenantID: tenantIDStr,
			Message:  "Activating your account...",
			Progress: 75,
		}, nil
	}

	// User is active! Generate tokens and return
	s.logger.Info("User provisioned and active - generating tokens",
		domain.Field{Key: "correlation_id", Value: correlationID},
		domain.Field{Key: "user_id", Value: user.GetID().String()})

	// Generate authentication tokens
	accessToken, refreshToken, err := s.authService.generateTokens(user)
	if err != nil {
		s.logger.Error("Failed to generate tokens for wizard signup",
			domain.Field{Key: "correlation_id", Value: correlationID},
			domain.Field{Key: "error", Value: err.Error()})
		return &WizardStatusResponse{
			Status:   "failed",
			Message:  "Failed to generate authentication tokens",
			Progress: 90,
		}, nil
	}

	// Prepare user data for response
	userData := map[string]interface{}{
		"id":           user.GetID().String(),
		"email":        user.Email.String(),
		"first_name":   user.FirstName,
		"last_name":    user.LastName,
		"tenant_id":    user.TenantID.String(),
		"status":       user.Status,
		"primary_role": func() *string {
			if role := user.GetPrimaryRole(); role != nil {
				return &role.Name
			}
			return nil
		}(),
		"roles":      user.GetRoleNames(),
		"ui_profile": user.GetUIProfile(),
	}

	// Cache the completion data for future polls
	completionData := map[string]interface{}{
		"status":        "completed",
		"tenant_id":     tenantIDStr,
		"email":         emailStr,
		"user":          userData,
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"expires_in":    int64(s.authService.jwtExpiry.Seconds()),
	}

	completionJSON, err := json.Marshal(completionData)
	if err == nil {
		if err := s.cache.Set(ctx, cacheKey, completionJSON, 300); err != nil { // 5 min TTL
			s.logger.Error("Failed to cache completion data",
				domain.Field{Key: "correlation_id", Value: correlationID},
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	return &WizardStatusResponse{
		Status:       "completed",
		TenantID:     tenantIDStr,
		User:         userData,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.authService.jwtExpiry.Seconds()),
		Message:      "Account setup completed successfully",
		Progress:     100,
	}, nil
}

// The following code has been removed as it's now handled asynchronously:
// - Role provisioning retry logic
// - User creation
// - JWT token generation
// - Session creation
//
// These are now handled by:
// - RoleProvisioningHandler (roles created via tenant.created event)
// - UserProvisioningHandler (user created + auto-activated + tokens cached)
// - SSE stream (frontend gets tokens when provisioning complete)

// Preserving this commented block for reference during transition:
// OLD SYNCHRONOUS FLOW (REMOVED):
/*
	// Step 2: Wait for role provisioning (CAUSED TIMEOUTS)
	var agencyAdminRole *userDomain.Role
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		agencyAdminRole, err = s.roleRepo.FindBySlug(ctx, tenantID, "agency_admin")
		if err == nil { break }
		time.Sleep(retryDelay)
		retryDelay *= 2
	}

	// Step 3: Create user with agency admin role
	user, err := userDomain.NewUserWithRole(...)
	user.VerifyEmail()
	s.userRepo.Create(ctx, user)

	// Step 4: Generate JWT tokens
	accessToken, refreshToken, err := s.authService.generateTokens(user)

	// Step 5: Create session
	session, err := authDomain.NewSession(...)
	s.authService.sessionRepo.Create(ctx, session)

	// Step 6: Record login
	user.RecordLogin()
	s.userRepo.Update(ctx, user)
*/

// CleanupExpiredLinks removes expired magic links from the database
func (s *MagicLinkService) CleanupExpiredLinks(ctx context.Context) error {
	s.logger.Info("Cleaning up expired magic links")

	if err := s.magicLinkRepo.DeleteExpired(ctx); err != nil {
		s.logger.Error("Failed to cleanup expired magic links",
			domain.Field{Key: "error", Value: err.Error()})
		return err
	}

	s.logger.Info("Expired magic links cleaned up successfully")
	return nil
}

// ValidateAndConsumeMagicLinkForInvitation validates a magic link token for team invitation acceptance
// This method is specifically designed for the invitation flow where:
// 1. The magic link must be valid (not expired, not used)
// 2. The magic link email must match the expected invitation email
// 3. The magic link is consumed (marked as used) upon successful validation
//
// This implements the MagicLinkValidator interface for the invitation service
func (s *MagicLinkService) ValidateAndConsumeMagicLinkForInvitation(ctx context.Context, token string, expectedEmail domain.Email) error {
	s.logger.Info("Validating magic link for invitation",
		domain.Field{Key: "expected_email", Value: expectedEmail.String()})

	if token == "" {
		return domain.NewValidationError("token", "magic link token is required")
	}

	// Find magic link by token
	magicLink, err := s.magicLinkRepo.FindByToken(ctx, token)
	if err != nil {
		s.logger.Warn("Magic link not found for invitation",
			domain.Field{Key: "error", Value: err.Error()})
		return domain.NewBusinessLogicError("invalid_token", "invalid or expired magic link")
	}

	// Check if magic link is expired
	if magicLink.IsExpired() {
		s.logger.Warn("Magic link expired for invitation",
			domain.Field{Key: "email", Value: magicLink.Email.String()})
		return domain.NewBusinessLogicError("magic_link_expired", "magic link has expired")
	}

	// Check if magic link is already used
	if magicLink.IsUsed() {
		s.logger.Warn("Magic link already used for invitation",
			domain.Field{Key: "email", Value: magicLink.Email.String()})
		return domain.NewBusinessLogicError("magic_link_used", "magic link has already been used")
	}

	// SECURITY: Verify the magic link email matches the expected invitation email
	if magicLink.Email.String() != expectedEmail.String() {
		s.logger.Warn("Magic link email mismatch for invitation",
			domain.Field{Key: "magic_link_email", Value: magicLink.Email.String()},
			domain.Field{Key: "expected_email", Value: expectedEmail.String()})
		return domain.NewBusinessLogicError("email_mismatch", "magic link email does not match invitation email")
	}

	// Mark magic link as used (validate consumes the link)
	if err := magicLink.Validate(); err != nil {
		s.logger.Warn("Magic link validation failed for invitation",
			domain.Field{Key: "email", Value: magicLink.Email.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return err
	}

	// Save the updated magic link (marked as used)
	if err := s.magicLinkRepo.Save(ctx, magicLink); err != nil {
		s.logger.Error("Failed to update magic link for invitation",
			domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to update magic link: %w", err)
	}

	s.logger.Info("Magic link validated and consumed for invitation",
		domain.Field{Key: "email", Value: magicLink.Email.String()})

	return nil
}
