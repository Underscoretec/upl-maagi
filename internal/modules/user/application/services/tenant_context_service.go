package services

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	authServices "maagi/internal/modules/auth/application/services"
	tenantDomain "maagi/internal/modules/tenant/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	sharedRepos "maagi/internal/shared/repositories"
)

// TenantContextService manages tenant context switching for system administrators
type TenantContextService struct {
	userRepo        sharedRepos.UserRepository
	tenantRepo      tenantDomain.TenantRepository
	roleRepo        userDomain.RoleRepository
	accessRepo      userDomain.CrossTenantAccessRepository
	jwtSecret       string
	tokenExpiration time.Duration
	logger          domain.Logger
}

// NewTenantContextService creates a new tenant context service
func NewTenantContextService(
	userRepo sharedRepos.UserRepository,
	tenantRepo tenantDomain.TenantRepository,
	roleRepo userDomain.RoleRepository,
	accessRepo userDomain.CrossTenantAccessRepository,
	jwtSecret string,
	tokenExpiration time.Duration,
	logger domain.Logger,
) *TenantContextService {
	return &TenantContextService{
		userRepo:        userRepo,
		tenantRepo:      tenantRepo,
		roleRepo:        roleRepo,
		accessRepo:      accessRepo,
		jwtSecret:       jwtSecret,
		tokenExpiration: tokenExpiration,
		logger:          logger,
	}
}

// SwitchTenantRequest represents a request to switch tenant context
type SwitchTenantRequest struct {
	UserID         domain.ID
	TargetTenantID domain.ID
}

// SwitchTenantResponse represents the response with new token
type SwitchTenantResponse struct {
	AccessToken       string   `json:"access_token"`
	RefreshToken      string   `json:"refresh_token"`
	ExpiresIn         int64    `json:"expires_in"`
	PrimaryTenantID   string   `json:"primary_tenant_id"`
	CurrentTenantID   string   `json:"current_tenant_id"`
	TenantName        string   `json:"tenant_name"`
	AccessType        string   `json:"access_type"`
	AvailableTenants  []string `json:"available_tenants"`
}

// ListAccessibleTenantsResponse represents the list of tenants a user can access
type ListAccessibleTenantsResponse struct {
	PrimaryTenant     *TenantInfo   `json:"primary_tenant"`
	AccessibleTenants []*TenantInfo `json:"accessible_tenants"`
}

// TenantInfo represents basic tenant information
type TenantInfo struct {
	TenantID   string `json:"tenant_id"`
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	AccessType string `json:"access_type,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}

// SwitchTenant switches the active tenant context for a system administrator
func (s *TenantContextService) SwitchTenant(ctx context.Context, req SwitchTenantRequest) (*SwitchTenantResponse, error) {
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")

	// Verify user exists and is a system user
	user, err := s.userRepo.FindByID(ctx, req.UserID)
	if err != nil {
		s.logger.Error("Failed to find user for tenant switch",
			domain.Field{Key: "user_id", Value: req.UserID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Check if user belongs to system tenant
	if user.TenantID != systemTenantID {
		s.logger.Warn("Non-system user attempted tenant switch",
			domain.Field{Key: "user_id", Value: req.UserID.String()},
			domain.Field{Key: "user_tenant", Value: user.TenantID.String()})
		return nil, fmt.Errorf("only system administrators can switch tenants")
	}

	// Verify target tenant exists
	targetTenant, err := s.tenantRepo.FindByID(ctx, req.TargetTenantID)
	if err != nil {
		s.logger.Error("Failed to find target tenant",
			domain.Field{Key: "target_tenant_id", Value: req.TargetTenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("target tenant not found: %w", err)
	}

	// Check if switching to system tenant (stay in home tenant)
	var accessType string
	var accessGrant *userDomain.CrossTenantAccess

	if req.TargetTenantID == systemTenantID {
		// Switching back to home tenant
		accessType = "home"
	} else {
		// Verify user has cross-tenant access to target
		access, err := s.accessRepo.FindByUserAndTarget(ctx, req.UserID, req.TargetTenantID)
		if err != nil || access == nil || !access.IsValid() {
			s.logger.Warn("User attempted to switch to tenant without valid access",
				domain.Field{Key: "user_id", Value: req.UserID.String()},
				domain.Field{Key: "target_tenant_id", Value: req.TargetTenantID.String()})
			return nil, fmt.Errorf("no valid access grant to target tenant")
		}
		accessType = string(access.AccessType)
		accessGrant = access
	}

	// Get list of all accessible tenants for the response
	availableTenants, err := s.getAccessibleTenantIDs(ctx, req.UserID)
	if err != nil {
		s.logger.Warn("Failed to get accessible tenants list",
			domain.Field{Key: "user_id", Value: req.UserID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		availableTenants = []string{} // Continue with empty list
	}

	// Generate enhanced JWT token
	token, expiresIn, err := s.generateEnhancedToken(ctx, user, systemTenantID, req.TargetTenantID, availableTenants, accessGrant)
	if err != nil {
		s.logger.Error("Failed to generate token for tenant switch",
			domain.Field{Key: "user_id", Value: req.UserID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	s.logger.Info("Tenant context switched successfully",
		domain.Field{Key: "user_id", Value: req.UserID.String()},
		domain.Field{Key: "from_tenant", Value: systemTenantID.String()},
		domain.Field{Key: "to_tenant", Value: req.TargetTenantID.String()},
		domain.Field{Key: "access_type", Value: accessType})

	return &SwitchTenantResponse{
		AccessToken:      token,
		RefreshToken:     "", // TODO: Implement refresh token
		ExpiresIn:        expiresIn,
		PrimaryTenantID:  systemTenantID.String(),
		CurrentTenantID:  req.TargetTenantID.String(),
		TenantName:       targetTenant.Name,
		AccessType:       accessType,
		AvailableTenants: availableTenants,
	}, nil
}

// ListAccessibleTenants returns all tenants a user can access
func (s *TenantContextService) ListAccessibleTenants(ctx context.Context, userID domain.ID) (*ListAccessibleTenantsResponse, error) {
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")

	// Verify user exists
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Get primary tenant info
	primaryTenant, err := s.tenantRepo.FindByID(ctx, user.TenantID)
	if err != nil {
		return nil, fmt.Errorf("primary tenant not found: %w", err)
	}

	primaryInfo := &TenantInfo{
		TenantID: primaryTenant.ID.String(),
		Name:     primaryTenant.Name,
		Slug:     primaryTenant.Slug,
	}

	// If not a system user, only return primary tenant
	if user.TenantID != systemTenantID {
		return &ListAccessibleTenantsResponse{
			PrimaryTenant:     primaryInfo,
			AccessibleTenants: []*TenantInfo{},
		}, nil
	}

	// Get all active cross-tenant access grants
	accesses, err := s.accessRepo.FindActiveByUser(ctx, userID)
	if err != nil {
		s.logger.Warn("Failed to find accessible tenants",
			domain.Field{Key: "user_id", Value: userID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return &ListAccessibleTenantsResponse{
			PrimaryTenant:     primaryInfo,
			AccessibleTenants: []*TenantInfo{},
		}, nil
	}

	// Build list of accessible tenants
	accessibleTenants := make([]*TenantInfo, 0, len(accesses))
	for _, access := range accesses {
		tenant, err := s.tenantRepo.FindByID(ctx, access.TargetTenantID)
		if err != nil {
			s.logger.Warn("Failed to find accessible tenant",
				domain.Field{Key: "tenant_id", Value: access.TargetTenantID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			continue
		}

		accessibleTenants = append(accessibleTenants, &TenantInfo{
			TenantID:   tenant.ID.String(),
			Name:       tenant.Name,
			Slug:       tenant.Slug,
			AccessType: string(access.AccessType),
			ExpiresAt:  access.ExpiresAt,
		})
	}

	return &ListAccessibleTenantsResponse{
		PrimaryTenant:     primaryInfo,
		AccessibleTenants: accessibleTenants,
	}, nil
}

// getAccessibleTenantIDs returns list of tenant IDs the user can access
func (s *TenantContextService) getAccessibleTenantIDs(ctx context.Context, userID domain.ID) ([]string, error) {
	accesses, err := s.accessRepo.FindActiveByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	tenantIDs := make([]string, len(accesses))
	for i, access := range accesses {
		tenantIDs[i] = access.TargetTenantID.String()
	}

	return tenantIDs, nil
}

// generateEnhancedToken generates an enhanced JWT token with tenant context
func (s *TenantContextService) generateEnhancedToken(
	ctx context.Context,
	user *userDomain.User,
	primaryTenantID domain.ID,
	currentTenantID domain.ID,
	accessibleTenants []string,
	access *userDomain.CrossTenantAccess,
) (string, int64, error) {
	now := time.Now()
	expiresAt := now.Add(s.tokenExpiration)

	// Get user roles for claims
	roles := make([]string, len(user.Roles))
	for i, role := range user.Roles {
		roles[i] = role.Slug
	}

	// Get primary role
	primaryRole := ""
	uiProfile := ""
	if user.PrimaryRole != nil {
		primaryRole = user.PrimaryRole.Slug
		uiProfile = user.PrimaryRole.UIProfile
	}

	// Determine tenant type
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
	tenantType := "agency"
	isSystemUser := false
	if primaryTenantID == systemTenantID {
		tenantType = "system"
		isSystemUser = true
	}

	// Flatten permissions (simplified - in production, compute from roles)
	permissions := []string{}

	claims := authServices.EnhancedJWTClaims{
		UserID:            user.ID.String(),
		TenantID:          currentTenantID.String(),
		PrimaryTenantID:   primaryTenantID.String(),
		CurrentTenantID:   currentTenantID.String(),
		TenantType:        tenantType,
		IsSystemUser:      isSystemUser,
		CrossTenantAccess: accessibleTenants,
		Email:             user.Email.String(),
		Roles:             roles,
		Role:              primaryRole,
		UIProfile:         uiProfile,
		Permissions:       permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", 0, fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, int64(s.tokenExpiration.Seconds()), nil
}

// ReturnToHomeTenant returns the user to their primary tenant context
func (s *TenantContextService) ReturnToHomeTenant(ctx context.Context, userID domain.ID) (*SwitchTenantResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return s.SwitchTenant(ctx, SwitchTenantRequest{
		UserID:         userID,
		TargetTenantID: user.TenantID,
	})
}