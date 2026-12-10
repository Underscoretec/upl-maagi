package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"maagi/internal/modules/auth/application/interfaces"
	authDomain "maagi/internal/modules/auth/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/authz/persona"
	"maagi/internal/shared/domain"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidToken       = errors.New("invalid token")
	ErrTokenExpired       = errors.New("token expired")
	ErrTenantSuspended    = errors.New("tenant account is suspended")
	ErrTenantInactive     = errors.New("tenant account has been deactivated")
	// ErrPortalNotAvailable: every role of the user is an external persona with no route grants in the
	// Casbin persona policy (today: vendors, whose portal is planned). No token is issued.
	ErrPortalNotAvailable = errors.New("portal access is not available for this account yet")
)

// tenantLoginReader performs the RLS-bypassing (SECURITY DEFINER) lookups the
// login flow needs before any tenant context is established. The concrete impl
// (repositories.TenantLoginReader) owns the persistence driver, keeping this
// service driver-free. Nil in tests/fallback, where these lookups are skipped
// and the tenant repository is used instead.
type tenantLoginReader interface {
	// MembershipTenantIDs returns tenant IDs from find_user_memberships_by_email.
	MembershipTenantIDs(ctx context.Context, email string) ([]domain.ID, error)
	// LookupActiveTenantName returns (name, funcAvailable): funcAvailable=false
	// means the function is unavailable/errored (fall back to the tenant repo);
	// name=="" with funcAvailable=true means the tenant is inactive/not found.
	LookupActiveTenantName(ctx context.Context, tenantID domain.ID) (string, bool)
}

// tenantStatusLookup is implemented by a tenant login reader that can also read
// a tenant's status before sign-in, so a suspended agency is told apart from a
// deactivated one.
type tenantStatusLookup interface {
	TenantStatus(ctx context.Context, tenantID domain.ID) (string, error)
}

// notActiveTenantError says why a tenant the active-name lookup did not return
// refuses sign-in: suspended, or inactive (also when its status can't be read).
func (s *AuthenticationService) notActiveTenantError(ctx context.Context, tenantID domain.ID) error {
	if r, ok := s.tenantReader.(tenantStatusLookup); ok {
		if status, err := r.TenantStatus(ctx, tenantID); err == nil && status == string(tenantDomain.TenantStatusSuspended) {
			return ErrTenantSuspended
		}
	}
	return ErrTenantInactive
}

// AuthenticationService handles core authentication operations
type AuthenticationService struct {
	userRepo     interfaces.AuthUserRepository
	sessionRepo  interfaces.SessionRepository
	tenantRepo   interfaces.TenantRepository
	tenantReader tenantLoginReader // for RLS-bypassing tenant lookups during login
	jwtSecret    []byte
	jwtExpiry    time.Duration
	eventBus     domain.EventBus
	logger       domain.Logger

	signInTenantActivator SignInTenantActivator
}

// AuthenticationService uses shared types from types.go

// NewAuthenticationService creates a new authentication service
func NewAuthenticationService(
	userRepo interfaces.AuthUserRepository,
	sessionRepo interfaces.SessionRepository,
	tenantRepo interfaces.TenantRepository,
	jwtSecret string,
	jwtExpiry time.Duration,
	eventBus domain.EventBus,
	logger domain.Logger,
) *AuthenticationService {
	return &AuthenticationService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		tenantRepo:  tenantRepo,
		jwtSecret:   []byte(jwtSecret),
		jwtExpiry:   jwtExpiry,
		eventBus:    eventBus,
		logger:      logger,
	}
}

// SetTenantReader injects the RLS-bypassing reader used for tenant lookups during
// login (e.g. multi-tenant membership discovery and tenant name resolution).
func (s *AuthenticationService) SetTenantReader(reader tenantLoginReader) {
	s.tenantReader = reader
}

// discoverMembershipOnlyTenants queries the SECURITY DEFINER function
// find_user_memberships_by_email (via the injected reader) and returns any
// tenant IDs that are NOT already present in knownTenantIDs. Returns nil (not an
// error) when the reader is not set or the lookup fails.
func (s *AuthenticationService) discoverMembershipOnlyTenants(ctx context.Context, email string, knownTenantIDs map[string]bool) []domain.ID {
	if s.tenantReader == nil {
		return nil
	}
	ids, err := s.tenantReader.MembershipTenantIDs(ctx, email)
	if err != nil {
		s.logger.Warn("Failed to query membership tenants during login",
			domain.Field{Key: "email", Value: email},
			domain.Field{Key: "error", Value: err.Error()})
		return nil
	}
	var extra []domain.ID
	for _, id := range ids {
		if !knownTenantIDs[id.String()] {
			extra = append(extra, id)
		}
	}
	return extra
}

// lookupTenantNameBypassRLS resolves an active tenant's name without RLS context
// via the injected reader. Returns (name, true) on success, ("", true) if the
// function ran but the tenant is inactive/not found, or ("", false) if the
// reader is unset, the function doesn't exist, or a DB error occurred (caller
// should fallback).
func (s *AuthenticationService) lookupTenantNameBypassRLS(ctx context.Context, tenantID domain.ID) (string, bool) {
	if s.tenantReader == nil {
		return "", false
	}
	return s.tenantReader.LookupActiveTenantName(ctx, tenantID)
}

// resolveTenantForSignIn returns the tenant's display name and refuses sign-in
// (ErrTenantSuspended / ErrTenantInactive) when the tenant is not usable. It
// fails CLOSED: if the tenant status cannot be determined (reader unavailable
// and the repository errors or finds nothing) a non-system tenant is refused
// with ErrTenantInactive. The system tenant is exempt.
func (s *AuthenticationService) resolveTenantForSignIn(ctx context.Context, tenantID domain.ID, email string) (string, error) {
	isSystem := tenantID.String() == SystemTenantID
	fields := []domain.Field{
		{Key: "tenant_id", Value: tenantID.String()},
		{Key: "email", Value: email},
	}

	// SECURITY DEFINER lookup first (works without RLS context). It only returns
	// active tenants: an empty name means inactive/suspended/not found.
	orgName, funcAvailable := s.lookupTenantNameBypassRLS(ctx, tenantID)
	if funcAvailable && orgName == "" && !isSystem {
		s.logger.Warn("Sign-in blocked - tenant not active (via SECURITY DEFINER lookup)", fields...)
		return "", s.notActiveTenantError(ctx, tenantID)
	}
	if funcAvailable && orgName != "" {
		return orgName, nil
	}

	// Fallback to the repository (runs under RLS; may not see the row at login).
	tenant, err := s.tenantRepo.FindByID(ctx, tenantID)
	if err != nil || tenant == nil {
		if isSystem {
			return "", nil
		}
		s.logger.Warn("Sign-in blocked - tenant status could not be determined", append(fields,
			domain.Field{Key: "error", Value: err})...)
		return "", ErrTenantInactive
	}
	if !isSystem {
		switch tenant.Status {
		case tenantDomain.TenantStatusSuspended:
			s.logger.Warn("Sign-in blocked - tenant suspended", fields...)
			return "", ErrTenantSuspended
		case tenantDomain.TenantStatusInactive:
			s.logger.Warn("Sign-in blocked - tenant inactive", fields...)
			return "", ErrTenantInactive
		}
	}
	return tenant.Name, nil
}

// Login authenticates a user and returns tokens
func (s *AuthenticationService) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	s.logger.Info("User login attempt", domain.Field{Key: "email", Value: req.Email})

	email, err := domain.NewEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email: %w", err)
	}

	var user *userDomain.User

	if req.TenantID != "" {
		// Explicit tenant selection — look up user in that specific tenant
		tenantID, parseErr := domain.ParseID(req.TenantID)
		if parseErr != nil {
			return nil, fmt.Errorf("invalid tenant ID: %w", parseErr)
		}
		user, err = s.userRepo.FindByEmail(ctx, email, tenantID)
		if err != nil {
			s.logger.Warn("Login failed - user not found in tenant",
				domain.Field{Key: "email", Value: req.Email},
				domain.Field{Key: "tenant_id", Value: req.TenantID})
			return nil, ErrInvalidCredentials
		}
	} else {
		// No tenant specified — check for multi-tenant membership
		users, findErr := s.userRepo.FindAllByEmail(ctx, email)
		if findErr != nil || len(users) == 0 {
			s.logger.Warn("Login failed - user not found", domain.Field{Key: "email", Value: req.Email})
			return nil, ErrInvalidCredentials
		}

		if len(users) == 1 {
			// Check whether membership records exist in additional tenants (auto-link path).
			// If so, we have a multi-tenant user even though FindAllByEmail returned a single
			// user record, and we should present the tenant selector.
			knownTenantIDs := map[string]bool{users[0].GetTenantID().String(): true}
			extraTenantIDs := s.discoverMembershipOnlyTenants(ctx, req.Email, knownTenantIDs)
			if len(extraTenantIDs) > 0 {
				// Verify password on the single known account before revealing tenants.
				if !users[0].VerifyPassword(req.Password) {
					s.logger.Warn("Login failed - invalid password (membership multi-tenant)", domain.Field{Key: "email", Value: req.Email})
					return nil, ErrInvalidCredentials
				}

				// Build tenant options: start with the existing user record's tenant.
				options := make([]TenantOption, 0, 1+len(extraTenantIDs))
				{
					u := users[0]
					tenantName, funcAvailable := s.lookupTenantNameBypassRLS(ctx, u.GetTenantID())
					if !funcAvailable {
						if t, tErr := s.tenantRepo.FindByID(ctx, u.GetTenantID()); tErr == nil && t != nil {
							tenantName = t.Name
						}
					}
					if funcAvailable && tenantName == "" {
						// Primary tenant inactive — still include it so the selector can warn.
						s.logger.Debug("Primary tenant appears inactive for membership multi-tenant login",
							domain.Field{Key: "tenant_id", Value: u.GetTenantID().String()})
					}
					role, roleSlug := "", ""
					if u.PrimaryRole != nil {
						role = u.PrimaryRole.Name
						roleSlug = u.PrimaryRole.Slug
					}
					options = append(options, TenantOption{
						TenantID:     u.GetTenantID().String(),
						TenantName:   tenantName,
						UserRole:     role,
						UserRoleSlug: roleSlug,
					})
				}
				// Add membership-only tenants.
				for _, tid := range extraTenantIDs {
					tenantName, funcAvailable := s.lookupTenantNameBypassRLS(ctx, tid)
					if funcAvailable && tenantName == "" {
						// Membership tenant is inactive — skip it.
						s.logger.Debug("Skipping inactive membership tenant during login",
							domain.Field{Key: "tenant_id", Value: tid.String()})
						continue
					}
					if !funcAvailable {
						if t, tErr := s.tenantRepo.FindByID(ctx, tid); tErr == nil && t != nil {
							tenantName = t.Name
						}
					}
					options = append(options, TenantOption{
						TenantID:   tid.String(),
						TenantName: tenantName,
					})
				}

				if len(options) == 1 {
					// Only one active tenant after filtering — auto-select it.
					s.logger.Info("Membership multi-tenant user has only one active tenant, auto-selecting",
						domain.Field{Key: "email", Value: req.Email},
						domain.Field{Key: "tenant_id", Value: options[0].TenantID})
					// The single active option is the known user record tenant.
					user = users[0]
				} else if len(options) == 0 {
					s.logger.Warn("Login failed - all tenants inactive for membership multi-tenant user",
						domain.Field{Key: "email", Value: req.Email})
					return nil, ErrTenantInactive
				} else {
					s.logger.Info("Membership multi-tenant user detected, returning tenant selection",
						domain.Field{Key: "email", Value: req.Email},
						domain.Field{Key: "tenant_count", Value: len(options)})
					preferredLanguage := users[0].PreferredLanguage
					return nil, &MultiTenantError{Tenants: options, PreferredLanguage: preferredLanguage}
				}
			} else {
				user = users[0]
			}
		} else {
			// Multiple tenants — build tenant options and return selection error
			// First verify password against any of the accounts (all should share the same password)
			passwordValid := false
			for _, u := range users {
				if u.VerifyPassword(req.Password) {
					passwordValid = true
					break
				}
			}
			if !passwordValid {
				s.logger.Warn("Login failed - invalid password (multi-tenant)", domain.Field{Key: "email", Value: req.Email})
				return nil, ErrInvalidCredentials
			}

			// Build tenant options with resolved names
			// Use SECURITY DEFINER function to bypass RLS (no tenant context set during login)
			// Only active tenants are returned by lookup_tenant_name — inactive/suspended are skipped
			options := make([]TenantOption, 0, len(users))
			for _, u := range users {
				tenantName, functionAvailable := s.lookupTenantNameBypassRLS(ctx, u.GetTenantID())
				if functionAvailable && tenantName == "" {
					// Function ran but returned empty — tenant is inactive/suspended, skip
					s.logger.Debug("Skipping tenant for multi-tenant login (inactive or not found)",
						domain.Field{Key: "tenant_id", Value: u.GetTenantID().String()})
					continue
				}
				if !functionAvailable {
					// Function not available (migration not applied yet) — fallback to repo
					if tenant, tErr := s.tenantRepo.FindByID(ctx, u.GetTenantID()); tErr == nil && tenant != nil {
						tenantName = tenant.Name
					}
				}
				role := ""
				roleSlug := ""
				if u.PrimaryRole != nil {
					role = u.PrimaryRole.Name
					roleSlug = u.PrimaryRole.Slug
				}
				options = append(options, TenantOption{
					TenantID:     u.GetTenantID().String(),
					TenantName:   tenantName,
					UserRole:     role,
					UserRoleSlug: roleSlug,
				})
			}

			// If all tenants were inactive, deny login
			if len(options) == 0 {
				s.logger.Warn("Login failed - all tenants inactive for multi-tenant user",
					domain.Field{Key: "email", Value: req.Email})
				return nil, ErrTenantInactive
			}

			// If only one active tenant remains after filtering, auto-select it
			if len(options) == 1 {
				s.logger.Info("Multi-tenant user has only one active tenant, auto-selecting",
					domain.Field{Key: "email", Value: req.Email},
					domain.Field{Key: "tenant_id", Value: options[0].TenantID})
				tenantID, _ := domain.ParseID(options[0].TenantID)
				user, err = s.userRepo.FindByEmail(ctx, email, tenantID)
				if err != nil {
					return nil, ErrInvalidCredentials
				}
			} else {
				s.logger.Info("Multi-tenant user detected, returning tenant selection",
					domain.Field{Key: "email", Value: req.Email},
					domain.Field{Key: "tenant_count", Value: len(options)})
				preferredLanguage := ""
				if len(users) > 0 {
					preferredLanguage = users[0].PreferredLanguage
				}
				return nil, &MultiTenantError{Tenants: options, PreferredLanguage: preferredLanguage}
			}
		}
	}

	if !user.IsActive() {
		s.logger.Warn("Login failed - user not active",
			domain.Field{Key: "email", Value: req.Email},
			domain.Field{Key: "status", Value: string(user.GetStatus())})
		return nil, fmt.Errorf("user account is not active")
	}

	if !user.VerifyPassword(req.Password) {
		s.logger.Warn("Login failed - invalid password", domain.Field{Key: "email", Value: req.Email})
		return nil, ErrInvalidCredentials
	}

	// Fetch tenant/organization information and add to user metadata
	if user.GetTenantID() != (domain.ID{}) {
		orgName, tErr := s.resolveTenantForSignIn(ctx, user.GetTenantID(), req.Email)
		if tErr != nil {
			return nil, tErr
		}

		// Add organization name to metadata for frontend access
		if orgName != "" {
			if user.Metadata == nil {
				user.Metadata = make(domain.JSONMap)
			}
			user.Metadata["organization_name"] = orgName
			s.logger.Info("Added organization name to user metadata",
				domain.Field{Key: "organization", Value: orgName},
				domain.Field{Key: "user_id", Value: user.GetID().String()})
		}
	}

	// Generate tokens
	accessToken, refreshToken, err := s.generateTokens(user)
	if err != nil {
		s.logger.Error("Failed to generate tokens", domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Create session
	session, err := authDomain.NewSession(user.GetID(), domain.NewID().String(), refreshToken, time.Now().Add(7*24*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}
	if err := s.sessionRepo.Create(ctx, session); err != nil {
		s.logger.Error("Failed to create session", domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	// Record login - use targeted update to avoid overwriting other fields
	user.RecordLogin()
	if err := s.userRepo.UpdateLastLoginAt(ctx, user.GetID()); err != nil {
		s.logger.Error("Failed to update last login", domain.Field{Key: "error", Value: err.Error()})
		// Don't fail login for this
	}
	s.activateOnboardingTenant(ctx, user.GetTenantID())

	// Note: Login event publishing would be handled by event handlers
	// listening to session creation events to maintain module separation

	s.logger.Info("User login successful", domain.Field{Key: "user_id", Value: user.GetID().String()})

	return &AuthResponse{
		User:         user, // Return the complete User
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.jwtExpiry.Seconds()),
	}, nil
}

// RefreshToken generates new tokens using a refresh token
func (s *AuthenticationService) RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error) {
	// FindByToken uses SECURITY DEFINER to bypass RLS (refresh endpoint is public,
	// no tenant context middleware sets app.current_tenant_id).
	session, err := s.sessionRepo.FindByToken(ctx, refreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}

	if session.IsExpired() {
		return nil, ErrTokenExpired
	}

	user, err := s.userRepo.FindByID(ctx, session.UserID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	if !user.IsActive() {
		return nil, fmt.Errorf("user account is not active")
	}

	// Check tenant status on token refresh (exempt: system tenant)
	if user.GetTenantID() != (domain.ID{}) {
		if _, tErr := s.resolveTenantForSignIn(ctx, user.GetTenantID(), user.Email.String()); tErr != nil {
			return nil, tErr
		}
	}

	accessToken, newRefreshToken, err := s.generateTokens(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	session.RefreshToken = newRefreshToken
	session.ExpiresAt = time.Now().Add(7 * 24 * time.Hour)

	if err := s.sessionRepo.Update(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to update session: %w", err)
	}

	return &AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    int64(s.jwtExpiry.Seconds()),
	}, nil
}

// Logout invalidates a user session
func (s *AuthenticationService) Logout(ctx context.Context, refreshToken string) error {
	session, err := s.sessionRepo.FindByToken(ctx, refreshToken)
	if err != nil {
		return nil // Already logged out or invalid token
	}

	return s.sessionRepo.Delete(ctx, session.ID)
}

// ValidateToken validates a JWT access token
func (s *AuthenticationService) ValidateToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})

	if err != nil {
		return nil, ErrInvalidToken
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, ErrInvalidToken
}

// GenerateTokens generates access and refresh tokens for a user (public wrapper for cross-module use)
func (s *AuthenticationService) GenerateTokens(user *userDomain.User) (string, string, error) {
	return s.generateTokens(user)
}

// generateTokens generates access and refresh tokens for a user
func (s *AuthenticationService) generateTokens(user *userDomain.User) (string, string, error) {
	now := time.Now()

	userRoles := s.getUserRoles(user)
	if !persona.CanSignIn(userRoles) {
		return "", "", ErrPortalNotAvailable
	}
	claims := &JWTClaims{
		UserID:   user.GetID().String(),
		TenantID: user.GetTenantID().String(),
		Email:    user.GetEmail().String(),
		Roles:    userRoles,
		Role:     s.getUserPrimaryRole(user),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.jwtExpiry)),
			Subject:   user.GetID().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", "", err
	}

	refreshTokenClaims := &jwt.RegisteredClaims{
		// Unique token id (jti): without it, two logins for the same user within
		// the same second produce identical claims -> identical signed JWTs ->
		// a duplicate on the sessions.refresh_token unique index.
		ID:        domain.NewID().String(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
		Subject:   user.GetID().String(),
	}

	refreshTokenJWT := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshTokenClaims)
	refreshToken, err := refreshTokenJWT.SignedString(s.jwtSecret)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// getUserPrimaryRole returns the user's primary role
func (s *AuthenticationService) getUserPrimaryRole(user *userDomain.User) string {
	if user.PrimaryRole != nil {
		return user.PrimaryRole.Name
	}
	if len(user.Roles) > 0 {
		return user.Roles[0].Name
	}
	// Fallback to legacy UserType if available in metadata
	legacyUserType := user.GetLegacyUserType()
	if legacyUserType != "" {
		return legacyUserType
	}
	return "renter" // Default fallback
}

func (s *AuthenticationService) getUserRoles(user *userDomain.User) []string {
	seen := make(map[string]bool)
	var roles []string
	for _, role := range user.Roles {
		if role.Name != "" && !seen[role.Name] {
			roles = append(roles, role.Name)
			seen[role.Name] = true
		}
		if role.Slug != "" && !seen[role.Slug] {
			roles = append(roles, role.Slug)
			seen[role.Slug] = true
		}
	}
	// If no explicit roles, use legacy UserType as fallback
	if len(roles) == 0 {
		legacyUserType := user.GetLegacyUserType()
		if legacyUserType != "" {
			roles = []string{legacyUserType}
		} else {
			roles = []string{"renter"} // Default fallback
		}
	}
	return roles
}
