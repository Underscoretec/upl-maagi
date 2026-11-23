package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"

	"maagi/internal/modules/auth/application/interfaces"
	authDomain "maagi/internal/modules/auth/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// PasskeyService errors
var (
	ErrPasskeyNotConfigured     = errors.New("passkey authentication is not configured")
	ErrPasskeySessionNotFound   = errors.New("passkey session not found")
	ErrPasskeySessionExpired    = errors.New("passkey session has expired")
	ErrPasskeyVerificationFailed = errors.New("passkey verification failed")
	ErrInvitationRequired       = errors.New("invitation token is required for registration")
	ErrUserAlreadyHasPasskey    = errors.New("user already has a passkey for this credential")
)

// PasskeyConfig holds WebAuthn configuration
type PasskeyConfig struct {
	RPDisplayName string // Relying Party display name (e.g., "MAAGI")
	RPID          string // Relying Party ID (e.g., "localhost" or "maagi.com")
	RPOrigins     []string // Allowed origins (e.g., ["http://localhost:5173", "https://maagi.com"])
}

// PasskeyService handles WebAuthn/Passkey authentication operations
type PasskeyService struct {
	webAuthn          *webauthn.WebAuthn
	credentialRepo    interfaces.PasskeyCredentialRepository
	sessionRepo       interfaces.PasskeySessionRepository
	userRepo          interfaces.AuthUserRepository
	authSessionRepo   interfaces.SessionRepository
	tenantRepo        interfaces.TenantRepository
	authService       *AuthenticationService
	logger            domain.Logger
	config            PasskeyConfig
}

// NewPasskeyService creates a new passkey service
func NewPasskeyService(
	credentialRepo interfaces.PasskeyCredentialRepository,
	sessionRepo interfaces.PasskeySessionRepository,
	userRepo interfaces.AuthUserRepository,
	authSessionRepo interfaces.SessionRepository,
	tenantRepo interfaces.TenantRepository,
	authService *AuthenticationService,
	logger domain.Logger,
	config PasskeyConfig,
) (*PasskeyService, error) {
	// Create WebAuthn configuration
	wconfig := &webauthn.Config{
		RPDisplayName: config.RPDisplayName,
		RPID:          config.RPID,
		RPOrigins:     config.RPOrigins,
		// Attestation preference - none for simpler flow
		AttestationPreference: protocol.PreferNoAttestation,
		// Authenticator selection
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			// Allow any authenticator (platform or cross-platform)
			AuthenticatorAttachment: protocol.AuthenticatorAttachment(""),
			// Require resident key for better UX (allows username-less login)
			ResidentKey: protocol.ResidentKeyRequirementPreferred,
			// Require user verification (PIN/biometric)
			UserVerification: protocol.VerificationPreferred,
		},
	}

	webAuthnInstance, err := webauthn.New(wconfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create WebAuthn instance: %w", err)
	}

	return &PasskeyService{
		webAuthn:        webAuthnInstance,
		credentialRepo:  credentialRepo,
		sessionRepo:     sessionRepo,
		userRepo:        userRepo,
		authSessionRepo: authSessionRepo,
		tenantRepo:      tenantRepo,
		authService:     authService,
		logger:          logger,
		config:          config,
	}, nil
}

// BeginRegistrationRequest contains the data needed to start passkey registration
type BeginRegistrationRequest struct {
	Email           string `json:"email"`
	InvitationToken string `json:"invitation_token"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
}

// BeginRegistrationResponse contains the WebAuthn options for registration
type BeginRegistrationResponse struct {
	Options   *protocol.CredentialCreation `json:"options"`
	SessionID string                       `json:"session_id"`
}

// BeginRegistration starts the passkey registration flow for invitation acceptance
func (s *PasskeyService) BeginRegistration(ctx context.Context, req BeginRegistrationRequest) (*BeginRegistrationResponse, error) {
	s.logger.Info("Starting passkey registration",
		domain.Field{Key: "email", Value: req.Email})

	if req.Email == "" {
		return nil, domain.NewValidationError("email", "email is required")
	}
	if req.InvitationToken == "" {
		return nil, domain.NewValidationError("invitation_token", "invitation token is required for registration")
	}

	// Create a WebAuthn user for registration
	webAuthnUser := authDomain.NewWebAuthnUserForRegistration(req.Email, req.FirstName, req.LastName)

	// Generate registration options
	options, sessionData, err := s.webAuthn.BeginRegistration(webAuthnUser)
	if err != nil {
		s.logger.Error("Failed to begin WebAuthn registration",
			domain.Field{Key: "email", Value: req.Email},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to begin passkey registration: %w", err)
	}

	// Create and store the passkey session
	passkeySession, err := authDomain.NewPasskeySessionForRegistration(
		sessionData,
		req.Email,
		req.InvitationToken,
		req.FirstName,
		req.LastName,
	)
	if err != nil {
		s.logger.Error("Failed to create passkey session",
			domain.Field{Key: "email", Value: req.Email},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to create passkey session: %w", err)
	}

	if err := s.sessionRepo.Create(ctx, passkeySession); err != nil {
		s.logger.Error("Failed to save passkey session",
			domain.Field{Key: "email", Value: req.Email},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to save passkey session: %w", err)
	}

	s.logger.Info("Passkey registration started successfully",
		domain.Field{Key: "email", Value: req.Email},
		domain.Field{Key: "session_id", Value: passkeySession.ID.String()})

	return &BeginRegistrationResponse{
		Options:   options,
		SessionID: passkeySession.ID.String(),
	}, nil
}

// BeginAuthenticatedRegistration starts the passkey registration flow for already authenticated users
func (s *PasskeyService) BeginAuthenticatedRegistration(ctx context.Context, userID, tenantID domain.ID) (*BeginRegistrationResponse, error) {
	s.logger.Info("Starting authenticated passkey registration",
		domain.Field{Key: "user_id", Value: userID.String()})

	// Fetch the user to get their details
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		s.logger.Error("Failed to find user for authenticated registration",
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	// Verify the user belongs to the tenant
	if user.GetTenantID() != tenantID {
		return nil, domain.NewBusinessLogicError("tenant_mismatch", "user does not belong to the specified tenant")
	}

	// Create a WebAuthn user for registration with the actual user ID
	// This ensures the user ID in the session matches the one used during FinishRegistration
	webAuthnUser := authDomain.NewWebAuthnUserWithID(
		userID,
		user.GetEmail().String(),
		user.FirstName,
		user.LastName,
	)

	// Fetch user's existing credentials and add them to the WebAuthn user
	// This populates excludeCredentials to prevent duplicate registrations on the same authenticator
	existingCredentials, err := s.credentialRepo.FindActiveByUserID(ctx, userID)
	if err != nil {
		s.logger.Warn("Failed to fetch existing credentials for excludeCredentials",
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		// Continue without existing credentials - registration will still work
	} else {
		for _, cred := range existingCredentials {
			webAuthnUser.AddCredential(*cred)
		}
		s.logger.Info("Added existing credentials to excludeCredentials",
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "credential_count", Value: len(existingCredentials)})
	}

	// Generate registration options (includes excludeCredentials from webAuthnUser.WebAuthnCredentials())
	options, sessionData, err := s.webAuthn.BeginRegistration(webAuthnUser)
	if err != nil {
		s.logger.Error("Failed to begin WebAuthn registration",
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to begin passkey registration: %w", err)
	}

	// Create and store the passkey session for authenticated registration
	passkeySession, err := authDomain.NewPasskeySessionForAuthenticatedRegistration(
		sessionData,
		userID,
		tenantID,
		user.GetEmail().String(),
		user.FirstName,
		user.LastName,
	)
	if err != nil {
		s.logger.Error("Failed to create passkey session",
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to create passkey session: %w", err)
	}

	if err := s.sessionRepo.Create(ctx, passkeySession); err != nil {
		s.logger.Error("Failed to save passkey session",
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to save passkey session: %w", err)
	}

	s.logger.Info("Authenticated passkey registration started successfully",
		domain.Field{Key: "user_id", Value: userID.String()},
		domain.Field{Key: "session_id", Value: passkeySession.ID.String()})

	return &BeginRegistrationResponse{
		Options:   options,
		SessionID: passkeySession.ID.String(),
	}, nil
}

// FinishRegistrationRequest contains the WebAuthn response for registration
type FinishRegistrationRequest struct {
	SessionID           string `json:"session_id"`
	CredentialResponse  string `json:"credential_response"` // JSON string of the credential response
	CredentialName      string `json:"credential_name"`     // Optional name for the passkey
}

// FinishRegistrationResponse contains the result of registration completion
// Note: User creation and JWT token generation happen in the invitation acceptance flow,
// not here. This service only handles the passkey credential storage.
type FinishRegistrationResponse struct {
	CredentialID string `json:"credential_id"`
	Success      bool   `json:"success"`
	Message      string `json:"message"`
}

// FinishRegistration completes the passkey registration flow
// Returns credential info. User creation happens separately in invitation acceptance.
func (s *PasskeyService) FinishRegistration(
	ctx context.Context,
	sessionID string,
	credentialResponse *protocol.ParsedCredentialCreationData,
	credentialName string,
	userID domain.ID,
	tenantID domain.ID,
) (*authDomain.PasskeyCredential, error) {
	s.logger.Info("Finishing passkey registration",
		domain.Field{Key: "session_id", Value: sessionID})

	// Parse session ID
	parsedSessionID, err := domain.ParseID(sessionID)
	if err != nil {
		return nil, domain.NewValidationError("session_id", "invalid session ID format")
	}

	// Find the passkey session
	passkeySession, err := s.sessionRepo.FindByID(ctx, parsedSessionID)
	if err != nil {
		if errors.Is(err, authDomain.ErrSessionNotFound) {
			return nil, ErrPasskeySessionNotFound
		}
		return nil, fmt.Errorf("failed to find passkey session: %w", err)
	}

	// Validate session
	if err := passkeySession.Validate(); err != nil {
		if errors.Is(err, authDomain.ErrSessionExpired) {
			return nil, ErrPasskeySessionExpired
		}
		return nil, err
	}

	// Verify this is a registration session
	if !passkeySession.IsRegistration() {
		return nil, domain.NewBusinessLogicError("invalid_session", "this session is not for registration")
	}

	// Get session data for verification
	sessionData, err := passkeySession.GetSessionData()
	if err != nil {
		return nil, fmt.Errorf("failed to get session data: %w", err)
	}

	// Create WebAuthn user for verification
	// For authenticated registration, use the stored user ID to ensure consistency
	// with the ID used during BeginAuthenticatedRegistration
	var webAuthnUser *authDomain.WebAuthnUser
	if passkeySession.UserID != nil {
		// Authenticated registration - use the stored user ID
		webAuthnUser = authDomain.NewWebAuthnUserWithID(
			*passkeySession.UserID,
			passkeySession.Email,
			passkeySession.FirstName,
			passkeySession.LastName,
		)
	} else {
		// Invitation-based registration - generate new ID (user doesn't exist yet)
		webAuthnUser = authDomain.NewWebAuthnUserForRegistration(
			passkeySession.Email,
			passkeySession.FirstName,
			passkeySession.LastName,
		)
	}

	// Verify the credential with WebAuthn library
	credential, err := s.webAuthn.CreateCredential(webAuthnUser, *sessionData, credentialResponse)
	if err != nil {
		s.logger.Error("Failed to verify WebAuthn credential",
			domain.Field{Key: "session_id", Value: sessionID},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, ErrPasskeyVerificationFailed
	}

	// Check if credential already exists
	existingCred, err := s.credentialRepo.FindByCredentialID(ctx, credential.ID)
	if err == nil && existingCred != nil {
		return nil, ErrUserAlreadyHasPasskey
	}

	// Set default name if not provided
	if credentialName == "" {
		credentialName = "My Passkey"
	}

	// Create the domain credential
	passkeyCredential, err := authDomain.NewPasskeyCredential(userID, tenantID, credential, credentialName)
	if err != nil {
		return nil, fmt.Errorf("failed to create passkey credential: %w", err)
	}

	// Save the credential
	if err := s.credentialRepo.Create(ctx, passkeyCredential); err != nil {
		s.logger.Error("Failed to save passkey credential",
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to save passkey credential: %w", err)
	}

	// Delete the used session
	if err := s.sessionRepo.Delete(ctx, passkeySession.ID); err != nil {
		s.logger.Warn("Failed to delete used passkey session",
			domain.Field{Key: "session_id", Value: sessionID},
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail registration for this
	}

	s.logger.Info("Passkey registration completed successfully",
		domain.Field{Key: "user_id", Value: userID.String()},
		domain.Field{Key: "credential_id", Value: passkeyCredential.ID.String()})

	return passkeyCredential, nil
}

// GetPasskeySession retrieves a passkey session by ID
func (s *PasskeyService) GetPasskeySession(ctx context.Context, sessionID string) (*authDomain.PasskeySession, error) {
	parsedSessionID, err := domain.ParseID(sessionID)
	if err != nil {
		return nil, domain.NewValidationError("session_id", "invalid session ID format")
	}

	session, err := s.sessionRepo.FindByID(ctx, parsedSessionID)
	if err != nil {
		if errors.Is(err, authDomain.ErrSessionNotFound) {
			return nil, ErrPasskeySessionNotFound
		}
		return nil, err
	}

	return session, nil
}

// BeginLoginRequest contains the data needed to start passkey login
type BeginLoginRequest struct {
	Email    string `json:"email"` // Optional: if provided, allows filtering credentials
	TenantID string `json:"tenant_id"` // Optional: for multi-tenant scenarios
}

// BeginLoginResponse contains the WebAuthn options for login
type BeginLoginResponse struct {
	Options   *protocol.CredentialAssertion `json:"options"`
	SessionID string                        `json:"session_id"`
}

// BeginLogin starts the passkey login flow
func (s *PasskeyService) BeginLogin(ctx context.Context, req BeginLoginRequest) (*BeginLoginResponse, error) {
	s.logger.Info("Starting passkey login",
		domain.Field{Key: "email", Value: req.Email})

	var user *userDomain.User
	var credentials []*authDomain.PasskeyCredential
	var err error

	// If email is provided, find user and their credentials
	if req.Email != "" {
		email, emailErr := domain.NewEmail(req.Email)
		if emailErr != nil {
			return nil, domain.NewValidationError("email", "invalid email format")
		}

		user, err = s.userRepo.FindByEmailGlobal(ctx, email)
		if err != nil {
			s.logger.Warn("User not found for passkey login",
				domain.Field{Key: "email", Value: req.Email})
			return nil, domain.NewBusinessLogicError("user_not_found", "no user found with this email")
		}

		credentials, err = s.credentialRepo.FindActiveByUserID(ctx, user.GetID())
		if err != nil {
			return nil, fmt.Errorf("failed to find user credentials: %w", err)
		}

		if len(credentials) == 0 {
			return nil, domain.NewBusinessLogicError("no_passkeys", "no passkeys registered for this user")
		}
	}

	// Create WebAuthn user with credentials
	var webAuthnUser *authDomain.WebAuthnUser
	if user != nil {
		webAuthnUser = authDomain.NewWebAuthnUser(
			user.GetID(),
			user.GetTenantID(),
			user.GetEmail().String(),
			user.FullName(),
		)
		for _, cred := range credentials {
			webAuthnUser.AddCredential(*cred)
		}
	}

	// Generate login options
	var options *protocol.CredentialAssertion
	var sessionData *webauthn.SessionData

	if webAuthnUser != nil && webAuthnUser.HasCredentials() {
		// Known user with credentials - require their specific credentials
		options, sessionData, err = s.webAuthn.BeginLogin(webAuthnUser)
	} else {
		// Discoverable credentials flow (resident key)
		options, sessionData, err = s.webAuthn.BeginDiscoverableLogin()
	}

	if err != nil {
		s.logger.Error("Failed to begin WebAuthn login",
			domain.Field{Key: "email", Value: req.Email},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to begin passkey login: %w", err)
	}

	// Create and store the passkey session
	var passkeySession *authDomain.PasskeySession
	if user != nil {
		passkeySession, err = authDomain.NewPasskeySessionForLogin(user.GetID(), user.GetTenantID(), sessionData)
	} else {
		// For discoverable login, we don't have user info yet - use nil user_id
		passkeySession, err = authDomain.NewPasskeySessionForDiscoverableLogin(sessionData)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create passkey session: %w", err)
	}

	if err := s.sessionRepo.Create(ctx, passkeySession); err != nil {
		return nil, fmt.Errorf("failed to save passkey session: %w", err)
	}

	s.logger.Info("Passkey login started successfully",
		domain.Field{Key: "session_id", Value: passkeySession.ID.String()})

	return &BeginLoginResponse{
		Options:   options,
		SessionID: passkeySession.ID.String(),
	}, nil
}

// FinishLoginRequest contains the WebAuthn response for login
type FinishLoginRequest struct {
	SessionID          string `json:"session_id"`
	CredentialResponse string `json:"credential_response"` // JSON string of the credential response
}

// FinishLogin completes the passkey login flow and returns authentication tokens
func (s *PasskeyService) FinishLogin(
	ctx context.Context,
	sessionID string,
	credentialResponse *protocol.ParsedCredentialAssertionData,
) (*AuthResponse, error) {
	s.logger.Info("Finishing passkey login",
		domain.Field{Key: "session_id", Value: sessionID})

	// Parse session ID
	parsedSessionID, err := domain.ParseID(sessionID)
	if err != nil {
		return nil, domain.NewValidationError("session_id", "invalid session ID format")
	}

	// Find the passkey session
	passkeySession, err := s.sessionRepo.FindByID(ctx, parsedSessionID)
	if err != nil {
		if errors.Is(err, authDomain.ErrSessionNotFound) {
			return nil, ErrPasskeySessionNotFound
		}
		return nil, fmt.Errorf("failed to find passkey session: %w", err)
	}

	// Validate session
	if err := passkeySession.Validate(); err != nil {
		if errors.Is(err, authDomain.ErrSessionExpired) {
			return nil, ErrPasskeySessionExpired
		}
		return nil, err
	}

	// Verify this is a login session
	if !passkeySession.IsLogin() {
		return nil, domain.NewBusinessLogicError("invalid_session", "this session is not for login")
	}

	// Get session data for verification
	sessionData, err := passkeySession.GetSessionData()
	if err != nil {
		return nil, fmt.Errorf("failed to get session data: %w", err)
	}

	// Find the credential that was used
	s.logger.Info("Looking up credential for passkey login",
		domain.Field{Key: "session_id", Value: sessionID},
		domain.Field{Key: "credential_id_hex", Value: fmt.Sprintf("%x", credentialResponse.RawID)},
		domain.Field{Key: "credential_id_len", Value: len(credentialResponse.RawID)},
		domain.Field{Key: "is_discoverable", Value: passkeySession.IsDiscoverableLogin()})

	credential, err := s.credentialRepo.FindByCredentialID(ctx, credentialResponse.RawID)
	if err != nil {
		s.logger.Error("Credential not found for login",
			domain.Field{Key: "session_id", Value: sessionID},
			domain.Field{Key: "credential_id_hex", Value: fmt.Sprintf("%x", credentialResponse.RawID)},
			domain.Field{Key: "error", Value: err.Error()})
		// Provide a more helpful error message
		return nil, domain.NewBusinessLogicError("credential_not_found",
			"This passkey is not registered with MAAGI. Please log in with your password first, then register a passkey in your account settings.")
	}

	// Validate credential is active
	if !credential.IsValid() {
		return nil, domain.NewBusinessLogicError("credential_invalid", "passkey credential is not valid")
	}

	// Get the user
	user, err := s.userRepo.FindByID(ctx, credential.UserID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	if !user.IsActive() {
		return nil, domain.NewBusinessLogicError("user_inactive", "user account is not active")
	}

	// Create WebAuthn user for verification
	webAuthnUser := authDomain.NewWebAuthnUser(
		user.GetID(),
		user.GetTenantID(),
		user.GetEmail().String(),
		user.FullName(),
	)
	webAuthnUser.AddCredential(*credential)

	// Debug logging for WebAuthn validation
	s.logger.Info("WebAuthn ValidateLogin - DEBUG",
		domain.Field{Key: "session_id", Value: sessionID},
		domain.Field{Key: "user_id", Value: user.GetID().String()},
		domain.Field{Key: "credential_user_id", Value: credential.UserID.String()},
		domain.Field{Key: "webauthn_user_id_bytes", Value: fmt.Sprintf("%x", webAuthnUser.WebAuthnID())},
		domain.Field{Key: "webauthn_user_id_len", Value: len(webAuthnUser.WebAuthnID())},
		domain.Field{Key: "session_user_id_bytes", Value: fmt.Sprintf("%x", sessionData.UserID)},
		domain.Field{Key: "session_user_id_len", Value: len(sessionData.UserID)},
		domain.Field{Key: "session_challenge", Value: sessionData.Challenge},
		domain.Field{Key: "credential_id_bytes", Value: fmt.Sprintf("%x", credential.CredentialID)},
		domain.Field{Key: "response_raw_id_bytes", Value: fmt.Sprintf("%x", credentialResponse.RawID)},
		domain.Field{Key: "webauthn_creds_count", Value: len(webAuthnUser.WebAuthnCredentials())},
		domain.Field{Key: "webauthn_user_name", Value: webAuthnUser.WebAuthnName()},
		domain.Field{Key: "session_allowed_creds_count", Value: len(sessionData.AllowedCredentialIDs)},
		domain.Field{Key: "is_discoverable_login", Value: passkeySession.IsDiscoverableLogin()})

	var verifiedCredential *webauthn.Credential

	// Use appropriate validation method based on session type
	if passkeySession.IsDiscoverableLogin() {
		// For discoverable login, use ValidateDiscoverableLogin with a handler
		// The handler looks up the user based on the userHandle from the credential response
		s.logger.Info("Using ValidateDiscoverableLogin for discoverable credentials",
			domain.Field{Key: "session_id", Value: sessionID})

		discoverableHandler := func(rawID, userHandle []byte) (webauthn.User, error) {
			s.logger.Info("DiscoverableUserHandler called",
				domain.Field{Key: "raw_id_hex", Value: fmt.Sprintf("%x", rawID)},
				domain.Field{Key: "user_handle_hex", Value: fmt.Sprintf("%x", userHandle)},
				domain.Field{Key: "user_handle_len", Value: len(userHandle)})

			// userHandle contains the user ID as raw UUID bytes (16 bytes)
			// We need to convert it back to a domain.ID
			if len(userHandle) != 16 {
				s.logger.Error("Invalid userHandle length - expected 16 bytes for UUID",
					domain.Field{Key: "user_handle_len", Value: len(userHandle)})
				return nil, fmt.Errorf("invalid user handle length: expected 16 bytes, got %d", len(userHandle))
			}

			// Convert raw bytes to UUID
			userUUID, uuidErr := uuid.FromBytes(userHandle)
			if uuidErr != nil {
				s.logger.Error("Failed to parse UUID from userHandle bytes",
					domain.Field{Key: "user_handle_hex", Value: fmt.Sprintf("%x", userHandle)},
					domain.Field{Key: "error", Value: uuidErr.Error()})
				return nil, fmt.Errorf("invalid user handle: %w", uuidErr)
			}

			handlerUserID := domain.IDFromUUID(userUUID)

			// Find the user
			handlerUser, findErr := s.userRepo.FindByID(ctx, handlerUserID)
			if findErr != nil {
				s.logger.Error("User not found for userHandle",
					domain.Field{Key: "user_id", Value: handlerUserID.String()},
					domain.Field{Key: "error", Value: findErr.Error()})
				return nil, ErrUserNotFound
			}

			// Create WebAuthn user with credentials
			waUser := authDomain.NewWebAuthnUser(
				handlerUser.GetID(),
				handlerUser.GetTenantID(),
				handlerUser.GetEmail().String(),
				handlerUser.FullName(),
			)

			// Add user's credentials
			userCreds, credsErr := s.credentialRepo.FindActiveByUserID(ctx, handlerUser.GetID())
			if credsErr != nil {
				s.logger.Error("Failed to find credentials for user",
					domain.Field{Key: "user_id", Value: handlerUser.GetID().String()},
					domain.Field{Key: "error", Value: credsErr.Error()})
				return nil, fmt.Errorf("failed to find user credentials: %w", credsErr)
			}

			for _, cred := range userCreds {
				waUser.AddCredential(*cred)
			}

			s.logger.Info("DiscoverableUserHandler returning user",
				domain.Field{Key: "user_id", Value: handlerUser.GetID().String()},
				domain.Field{Key: "credentials_count", Value: len(userCreds)})

			return waUser, nil
		}

		verifiedCredential, err = s.webAuthn.ValidateDiscoverableLogin(discoverableHandler, *sessionData, credentialResponse)
	} else {
		// For regular login (email was provided), use ValidateLogin
		verifiedCredential, err = s.webAuthn.ValidateLogin(webAuthnUser, *sessionData, credentialResponse)
	}

	if err != nil {
		// Enhanced error logging to help diagnose WebAuthn validation failures
		s.logger.Error("Failed to verify WebAuthn login",
			domain.Field{Key: "session_id", Value: sessionID},
			domain.Field{Key: "user_id", Value: user.GetID().String()},
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "error_type", Value: fmt.Sprintf("%T", err)},
			domain.Field{Key: "is_discoverable", Value: passkeySession.IsDiscoverableLogin()},
			domain.Field{Key: "response_user_handle_len", Value: len(credentialResponse.Response.UserHandle)},
			domain.Field{Key: "response_user_handle_bytes", Value: fmt.Sprintf("%x", credentialResponse.Response.UserHandle)},
			domain.Field{Key: "response_client_data_origin", Value: credentialResponse.Response.CollectedClientData.Origin},
			domain.Field{Key: "response_client_data_type", Value: credentialResponse.Response.CollectedClientData.Type},
			domain.Field{Key: "response_client_data_challenge", Value: credentialResponse.Response.CollectedClientData.Challenge})
		return nil, ErrPasskeyVerificationFailed
	}

	// Update the sign count for clone detection
	if err := credential.UpdateSignCount(verifiedCredential.Authenticator.SignCount); err != nil {
		if errors.Is(err, authDomain.ErrPossibleClonedAuthenticator) {
			s.logger.Warn("Possible cloned authenticator detected",
				domain.Field{Key: "user_id", Value: user.GetID().String()},
				domain.Field{Key: "credential_id", Value: credential.ID.String()})
			// Continue but save the warning
		}
	}

	// Mark credential as used
	credential.MarkUsed()
	if err := s.credentialRepo.Update(ctx, credential); err != nil {
		s.logger.Error("Failed to update credential after login",
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail login for this
	}

	// Fetch tenant information
	if user.GetTenantID() != (domain.ID{}) {
		tenant, err := s.tenantRepo.FindByID(ctx, user.GetTenantID())
		if err == nil && tenant != nil {
			if user.Metadata == nil {
				user.Metadata = make(domain.JSONMap)
			}
			user.Metadata["organization_name"] = tenant.Name
		}
	}

	// Generate JWT tokens using the authentication service
	accessToken, refreshToken, err := s.authService.GenerateTokens(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Create auth session
	session, err := authDomain.NewSession(user.GetID(), domain.NewID().String(), refreshToken, time.Now().Add(7*24*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	if err := s.authSessionRepo.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to save session: %w", err)
	}

	// Record login
	user.RecordLogin()
	if err := s.userRepo.UpdateLastLoginAt(ctx, user.GetID()); err != nil {
		s.logger.Error("Failed to update last login",
			domain.Field{Key: "error", Value: err.Error()})
		// Don't fail login for this
	}

	// Delete the used passkey session
	if err := s.sessionRepo.Delete(ctx, passkeySession.ID); err != nil {
		s.logger.Warn("Failed to delete used passkey session",
			domain.Field{Key: "session_id", Value: sessionID},
			domain.Field{Key: "error", Value: err.Error()})
	}

	s.logger.Info("Passkey login successful",
		domain.Field{Key: "user_id", Value: user.GetID().String()},
		domain.Field{Key: "email", Value: user.GetEmail().String()})

	return &AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(time.Hour.Seconds()), // Default 1 hour
	}, nil
}

// GetUserCredentials returns all passkey credentials for a user
func (s *PasskeyService) GetUserCredentials(ctx context.Context, userID domain.ID) ([]*authDomain.PasskeyCredential, error) {
	return s.credentialRepo.FindActiveByUserID(ctx, userID)
}

// DeleteCredential removes a passkey credential
func (s *PasskeyService) DeleteCredential(ctx context.Context, credentialID domain.ID, userID domain.ID) error {
	// Verify the credential belongs to the user
	credential, err := s.credentialRepo.FindByID(ctx, credentialID)
	if err != nil {
		return err
	}

	if credential.UserID != userID {
		return domain.NewBusinessLogicError("unauthorized", "credential does not belong to user")
	}

	// Check if this is the user's last credential
	count, err := s.credentialRepo.CountActiveByUserID(ctx, userID)
	if err != nil {
		return err
	}

	if count <= 1 {
		return domain.NewBusinessLogicError("last_credential", "cannot delete last passkey credential")
	}

	// Deactivate the credential (soft delete)
	return s.credentialRepo.Deactivate(ctx, credentialID)
}

// RenameCredential changes the display name of a passkey credential
func (s *PasskeyService) RenameCredential(ctx context.Context, credentialID domain.ID, userID domain.ID, newName string) error {
	credential, err := s.credentialRepo.FindByID(ctx, credentialID)
	if err != nil {
		return err
	}

	if credential.UserID != userID {
		return domain.NewBusinessLogicError("unauthorized", "credential does not belong to user")
	}

	if err := credential.Rename(newName); err != nil {
		return err
	}

	return s.credentialRepo.Update(ctx, credential)
}

// CleanupExpiredSessions removes expired passkey sessions
func (s *PasskeyService) CleanupExpiredSessions(ctx context.Context) (int64, error) {
	return s.sessionRepo.DeleteExpired(ctx)
}

// DeleteSessionsByInvitationToken removes sessions associated with a completed invitation
func (s *PasskeyService) DeleteSessionsByInvitationToken(ctx context.Context, token string) error {
	return s.sessionRepo.DeleteByInvitationToken(ctx, token)
}
