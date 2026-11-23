package services

import (
	"context"
	"regexp"
	"strings"

	"maagi/internal/modules/auth/application/interfaces"
	"maagi/internal/shared/domain"
)

// tenantNameResolver resolves an active tenant's name without RLS context via a
// SECURITY DEFINER function. The concrete impl (repositories.TenantLoginReader)
// owns the persistence driver, keeping this service driver-free. It returns
// (name, funcAvailable): funcAvailable=false means the function is
// unavailable/errored (fall back to the tenant repo); name=="" with
// funcAvailable=true means the tenant is inactive/not found.
type tenantNameResolver interface {
	LookupActiveTenantName(ctx context.Context, tenantID domain.ID) (string, bool)
}

// AuthMethod represents an available authentication method
type AuthMethod struct {
	Method      string `json:"method"`
	Enabled     bool   `json:"enabled"`
	DisplayName string `json:"display_name"`
	Hint        string `json:"hint,omitempty"`
}

// DiscoverResponse contains the discovered authentication methods
type DiscoverResponse struct {
	IdentifierType    string         `json:"identifier_type"`
	DisplayName       string         `json:"display_name"`
	AvailableMethods  []AuthMethod   `json:"available_methods"`
	RecommendedMethod string         `json:"recommended_method"`
	UserHint          string         `json:"user_hint,omitempty"`
	Tenants           []TenantOption `json:"tenants,omitempty"`
}

// DiscoveryService handles authentication method discovery
type DiscoveryService struct {
	userRepo        interfaces.UserRepository
	passkeyCredRepo interfaces.PasskeyCredentialRepository
	tenantRepo      interfaces.TenantRepository
	tenantReader    tenantNameResolver // for SECURITY DEFINER tenant name lookup
}

// NewDiscoveryService creates a new discovery service
func NewDiscoveryService(
	userRepo interfaces.UserRepository,
	passkeyCredRepo interfaces.PasskeyCredentialRepository,
	opts ...func(*DiscoveryService),
) *DiscoveryService {
	s := &DiscoveryService{
		userRepo:        userRepo,
		passkeyCredRepo: passkeyCredRepo,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// WithDiscoveryTenantRepo sets the tenant repository for multi-tenant discovery
func WithDiscoveryTenantRepo(repo interfaces.TenantRepository) func(*DiscoveryService) {
	return func(s *DiscoveryService) {
		s.tenantRepo = repo
	}
}

// WithDiscoveryTenantReader sets the RLS-bypassing reader for SECURITY DEFINER
// tenant name lookup.
func WithDiscoveryTenantReader(reader tenantNameResolver) func(*DiscoveryService) {
	return func(s *DiscoveryService) {
		s.tenantReader = reader
	}
}

// lookupTenantName resolves a tenant name using SECURITY DEFINER function (RLS bypass),
// falling back to tenantRepo if the function is not available.
func (s *DiscoveryService) lookupTenantName(ctx context.Context, tenantID domain.ID) string {
	// Try SECURITY DEFINER function first (works without RLS context)
	if s.tenantReader != nil {
		if name, ok := s.tenantReader.LookupActiveTenantName(ctx, tenantID); ok && name != "" {
			return name
		}
	}
	// Fallback to repo (may fail if RLS blocks)
	if s.tenantRepo != nil {
		if t, tErr := s.tenantRepo.FindByID(ctx, tenantID); tErr == nil && t != nil {
			return t.Name
		}
	}
	return ""
}

// DiscoverMethods returns available authentication methods for an identifier
// This endpoint is designed to NOT reveal whether an account exists (security)
func (s *DiscoveryService) DiscoverMethods(ctx context.Context, identifier string) (*DiscoverResponse, error) {
	identifier = strings.TrimSpace(identifier)
	identifierType := s.detectIdentifierType(identifier)

	// Build base response (safe for both existing and non-existing users)
	response := &DiscoverResponse{
		IdentifierType:    identifierType,
		DisplayName:       s.maskIdentifier(identifier, identifierType),
		AvailableMethods:  s.getBaseMethods(identifierType),
		RecommendedMethod: s.getDefaultRecommendation(identifierType),
	}

	// Try to find user(s) to enhance response (but don't reveal if not found)
	if identifierType == "email" {
		email, err := domain.NewEmail(identifier)
		if err == nil {
			users, err := s.userRepo.FindAllByEmail(ctx, email)
			if err == nil && len(users) > 0 {
				// User exists - enhance response
				response.UserHint = "Welcome back"

				// Multi-tenant: include tenant options so frontend can show org selector before password
				if len(users) > 1 {
					tenants := make([]TenantOption, 0, len(users))
					for _, u := range users {
						tenantName := s.lookupTenantName(ctx, u.GetTenantID())
						if tenantName == "" {
							continue // Skip tenants we can't resolve (inactive/suspended)
						}
						role := ""
						roleSlug := ""
						if u.PrimaryRole != nil {
							role = u.PrimaryRole.Name
							roleSlug = u.PrimaryRole.Slug
						}
						tenants = append(tenants, TenantOption{
							TenantID:     u.GetTenantID().String(),
							TenantName:   tenantName,
							UserRole:     role,
							UserRoleSlug: roleSlug,
						})
					}
					response.Tenants = tenants
				}

				// Check if user has passkeys registered (use first user for passkey check)
				if s.passkeyCredRepo != nil {
					count, _ := s.passkeyCredRepo.CountActiveByUserID(ctx, users[0].GetID())
					if count > 0 {
						response.RecommendedMethod = "passkey"
						s.updateMethodHint(response, "passkey", "Use your saved passkey")
					}
				}
			}
		}
	}
	// Note: Phone lookup not implemented yet - would need FindByPhone method

	return response, nil
}

// detectIdentifierType determines if the identifier is an email or phone number
func (s *DiscoveryService) detectIdentifierType(identifier string) string {
	if strings.Contains(identifier, "@") {
		return "email"
	}
	// Check for phone number patterns (E.164 format or common formats)
	phoneRegex := regexp.MustCompile(`^\+?[1-9]\d{1,14}$`)
	if phoneRegex.MatchString(strings.ReplaceAll(identifier, " ", "")) {
		return "phone"
	}
	// Default to email if ambiguous
	return "email"
}

// getBaseMethods returns the base authentication methods for an identifier type
func (s *DiscoveryService) getBaseMethods(identifierType string) []AuthMethod {
	methods := []AuthMethod{
		{Method: "passkey", Enabled: true, DisplayName: "Passkey"},
	}

	if identifierType == "email" {
		methods = append(methods,
			AuthMethod{Method: "password", Enabled: true, DisplayName: "Password"},
			AuthMethod{Method: "magic_link", Enabled: true, DisplayName: "Email Magic Link"},
		)
	}

	if identifierType == "phone" {
		methods = append(methods,
			AuthMethod{Method: "sms_otp", Enabled: true, DisplayName: "SMS Code"},
		)
	}

	return methods
}

// getDefaultRecommendation returns the default recommended auth method
func (s *DiscoveryService) getDefaultRecommendation(identifierType string) string {
	if identifierType == "phone" {
		return "sms_otp"
	}
	return "passkey"
}

// maskIdentifier masks the identifier for display
func (s *DiscoveryService) maskIdentifier(identifier, identifierType string) string {
	if identifierType == "phone" && len(identifier) > 7 {
		// +1415***1234
		prefix := identifier[:5]
		suffix := identifier[len(identifier)-4:]
		return prefix + "***" + suffix
	}
	// For email, return as-is (user typed it)
	return identifier
}

// updateMethodHint updates the hint for a specific method
func (s *DiscoveryService) updateMethodHint(response *DiscoverResponse, method, hint string) {
	for i := range response.AvailableMethods {
		if response.AvailableMethods[i].Method == method {
			response.AvailableMethods[i].Hint = hint
			break
		}
	}
}

// ValidateIdentifier validates the identifier format
func (s *DiscoveryService) ValidateIdentifier(identifier string) error {
	identifier = strings.TrimSpace(identifier)
	if identifier == "" {
		return domain.NewValidationError("identifier", "identifier is required")
	}

	identifierType := s.detectIdentifierType(identifier)

	if identifierType == "email" {
		// Validate email format
		emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
		if !emailRegex.MatchString(identifier) {
			return domain.NewValidationError("identifier", "invalid email format")
		}
		return nil
	}

	if identifierType == "phone" {
		// Validate E.164 format
		phoneRegex := regexp.MustCompile(`^\+[1-9]\d{1,14}$`)
		cleanPhone := strings.ReplaceAll(identifier, " ", "")
		if !phoneRegex.MatchString(cleanPhone) {
			return domain.NewValidationError("identifier", "invalid phone number format (use E.164: +1234567890)")
		}
		return nil
	}

	return domain.NewValidationError("identifier", "identifier must be a valid email or phone number")
}
