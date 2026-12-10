package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/auth/application/interfaces"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// AuthService now acts as a facade that delegates to focused services
// This maintains backward compatibility while using the new architecture
type AuthService struct {
	authenticationSvc *AuthenticationService
	registrationSvc   *RegistrationService
	userRepo          interfaces.AuthUserRepository
}

// AuthService now uses shared types from types.go

// NewAuthService creates a new AuthService with all the focused services
func NewAuthService(
	authUserRepo interfaces.AuthUserRepository,
	roleRepo interfaces.RoleRepository,
	sessionRepo interfaces.SessionRepository,
	tenantRepo interfaces.TenantRepository,
	jwtSecret string,
	jwtExpiry time.Duration,
	eventBus domain.EventBus,
	logger domain.Logger,
	registrationTxWriter registrationTxWriter,
) *AuthService {
	// Create the focused services
	authenticationSvc := NewAuthenticationService(authUserRepo, sessionRepo, tenantRepo, jwtSecret, jwtExpiry, eventBus, logger)
	registrationSvc := NewRegistrationService(authUserRepo, roleRepo, eventBus, logger, registrationTxWriter)

	return &AuthService{
		authenticationSvc: authenticationSvc,
		registrationSvc:   registrationSvc,
		userRepo:          authUserRepo,
	}
}

// SetTenantReader wires the RLS-bypassing tenant reader into the inner
// AuthenticationService used by the HTTP login/refresh path. Without it, tenant
// status checks and membership discovery would run under RLS with no tenant
// context.
func (s *AuthService) SetTenantReader(reader tenantLoginReader) {
	s.authenticationSvc.SetTenantReader(reader)
}

// Login delegates to AuthenticationService
func (s *AuthService) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	return s.authenticationSvc.Login(ctx, req)
}

// RegisterUser delegates to RegistrationService
func (s *AuthService) RegisterUser(ctx context.Context, req RegisterUserRequest) (*userDomain.User, error) {
	return s.registrationSvc.RegisterUser(ctx, req)
}

// RefreshToken delegates to AuthenticationService
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error) {
	return s.authenticationSvc.RefreshToken(ctx, refreshToken)
}

// Logout delegates to AuthenticationService
func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	return s.authenticationSvc.Logout(ctx, refreshToken)
}

// ValidateToken delegates to AuthenticationService
func (s *AuthService) ValidateToken(tokenString string) (*JWTClaims, error) {
	return s.authenticationSvc.ValidateToken(tokenString)
}

// GetUserProfile delegates to repository (simple read operation)
func (s *AuthService) GetUserProfile(ctx context.Context, userID domain.ID) (*userDomain.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// UpdateUserProfile handles profile updates (could be moved to a dedicated service later)
func (s *AuthService) UpdateUserProfile(ctx context.Context, userID domain.ID, updates map[string]interface{}) (*userDomain.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Extract updates. Default to the user's existing values so a PARTIAL update
	// (e.g. only preferred_language from the language switcher) doesn't wipe
	// name/phone or trip UpdateProfile's required-field checks.
	firstName := user.FirstName
	if v, ok := updates["first_name"].(string); ok && v != "" {
		firstName = v
	}
	lastName := user.LastName
	if v, ok := updates["last_name"].(string); ok && v != "" {
		lastName = v
	}
	phoneValue := user.Phone
	if v, ok := updates["phone"].(string); ok && v != "" {
		phoneValue, err = domain.NewPhone(v)
		if err != nil {
			return nil, fmt.Errorf("invalid phone: %w", err)
		}
	}

	// Update profile using domain method
	if err := user.UpdateProfile(firstName, lastName, phoneValue); err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}

	// Per-user language preference (the client-chosen locale). Optional.
	if v, ok := updates["preferred_language"].(string); ok && v != "" {
		if err := user.SetPreferredLanguage(v); err != nil {
			return nil, fmt.Errorf("invalid preferred_language: %w", err)
		}
	}

	// Save to repository
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to save user: %w", err)
	}

	return user, nil
}
