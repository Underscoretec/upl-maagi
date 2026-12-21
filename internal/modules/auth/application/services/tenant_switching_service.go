package services

import (
	"context"
	"fmt"
	"time"

	authInterfaces "maagi/internal/modules/auth/application/interfaces"
	tenantDomain "maagi/internal/modules/tenant/domain"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"

	"github.com/golang-jwt/jwt/v5"
)

// tenantInfo holds the minimal tenant data returned by the SECURITY DEFINER lookup.
type tenantInfo struct {
	ID         domain.ID
	Name       string
	AgencyType tenantDomain.AgencyType
	Status     tenantDomain.TenantStatus
}

// TenantSwitchingService handles cross-tenant context switching for system admins and multi-tenant users
type TenantSwitchingService struct {
	userRepo              userDomain.UserRepository
	tenantRepo            tenantDomain.TenantRepository
	crossTenantAccessRepo userDomain.CrossTenantAccessRepository
	authUserRepo          authInterfaces.UserRepository
	reader                authInterfaces.TenantSwitchReader // RLS-bypassing SECURITY DEFINER lookups
	jwtSecret             []byte
	jwtExpiry             time.Duration
	logger                domain.Logger
}

// TenantSwitchingOption is a functional option for TenantSwitchingService
type TenantSwitchingOption func(*TenantSwitchingService)

// WithAuthUserRepo sets the auth user repository for multi-tenant user lookup
func WithAuthUserRepo(repo authInterfaces.UserRepository) TenantSwitchingOption {
	return func(s *TenantSwitchingService) {
		s.authUserRepo = repo
	}
}

// WithTenantSwitchReader sets the RLS-bypassing reader used for SECURITY DEFINER
// tenant/user/role lookups during tenant switching.
func WithTenantSwitchReader(reader authInterfaces.TenantSwitchReader) TenantSwitchingOption {
	return func(s *TenantSwitchingService) {
		s.reader = reader
	}
}

// lookupTenantByID resolves tenant details via the SECURITY DEFINER function
// tenant.lookup_tenant_by_id(), which bypasses RLS. Falls back to tenantRepo
// if no db handle is configured.
func (s *TenantSwitchingService) lookupTenantByID(ctx context.Context, id domain.ID) (*tenantInfo, error) {
	if s.reader != nil {
		info, err := s.reader.LookupTenantByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("tenant lookup failed: %w", err)
		}
		if info == nil {
			return nil, nil // not found
		}
		return &tenantInfo{
			ID:         id,
			Name:       info.Name,
			AgencyType: tenantDomain.AgencyType(info.AgencyType),
			Status:     tenantDomain.TenantStatus(info.Status),
		}, nil
	}

	// Fallback to repository (may fail under RLS when no tenant context is set)
	tenant, err := s.tenantRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if tenant == nil {
		return nil, nil
	}
	return &tenantInfo{
		ID:         tenant.ID,
		Name:       tenant.Name,
		AgencyType: tenant.AgencyType,
		Status:     tenant.Status,
	}, nil
}

// NewTenantSwitchingService creates a new tenant switching service
func NewTenantSwitchingService(
	userRepo userDomain.UserRepository,
	tenantRepo tenantDomain.TenantRepository,
	crossTenantAccessRepo userDomain.CrossTenantAccessRepository,
	jwtSecret string,
	jwtExpiry time.Duration,
	logger domain.Logger,
	opts ...TenantSwitchingOption,
) *TenantSwitchingService {
	s := &TenantSwitchingService{
		userRepo:              userRepo,
		tenantRepo:            tenantRepo,
		crossTenantAccessRepo: crossTenantAccessRepo,
		jwtSecret:             []byte(jwtSecret),
		jwtExpiry:             jwtExpiry,
		logger:                logger,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// SwitchTenantRequest represents a request to switch tenant context
type SwitchTenantRequest struct {
	TargetTenantID string `json:"target_tenant_id" validate:"required,uuid"`
}

// SwitchTenantResponse represents the response after switching tenant
type SwitchTenantResponse struct {
	AccessToken     string `json:"access_token"`
	CurrentTenantID string `json:"current_tenant_id"`
	TenantName      string `json:"tenant_name"`
	TenantType      string `json:"tenant_type"`
	UIProfile       string `json:"ui_profile"`
	ExpiresIn       int64  `json:"expires_in"`
}

// SwitchTenant switches the user's tenant context and generates a new JWT
func (s *TenantSwitchingService) SwitchTenant(ctx context.Context, userID domain.ID, req SwitchTenantRequest) (*SwitchTenantResponse, error) {
	targetTenantID, err := domain.ParseID(req.TargetTenantID)
	if err != nil {
		return nil, fmt.Errorf("invalid target tenant ID: %w", err)
	}

	s.logger.Info("Tenant switch requested",
		domain.Field{Key: "user_id", Value: userID},
		domain.Field{Key: "target_tenant_id", Value: targetTenantID})

	// Load user
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	// Get user's primary (home) tenant
	primaryTenantID := user.TenantID
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")

	// If switching to primary tenant, allow it
	if targetTenantID == primaryTenantID {
		s.logger.Info("Switching to primary tenant",
			domain.Field{Key: "user_id", Value: userID},
			domain.Field{Key: "tenant_id", Value: primaryTenantID})
		return s.generateSwitchResponse(ctx, user, targetTenantID, primaryTenantID)
	}

	// Check if regular multi-tenant user (same email, different tenants)
	// Uses SECURITY DEFINER functions to bypass RLS — the normal FindAllByEmail is
	// scoped to the current tenant, so after switching it can't see user records
	// in the original tenant.
	if primaryTenantID != systemTenantID {
		// Path A: duplicate user record lookup via SECURITY DEFINER (existing flow).
		targetUser, loadErr := s.loadTargetTenantUser(ctx, user.Email.String(), targetTenantID)
		if loadErr == nil && targetUser != nil {
			s.logger.Info("Multi-tenant user switching to alternate tenant",
				domain.Field{Key: "user_id", Value: userID},
				domain.Field{Key: "target_tenant", Value: targetTenantID})
			return s.generateSwitchResponse(ctx, targetUser, targetTenantID, targetTenantID)
		}

		// Path C: repo-based fallback (works when RLS context matches).
		if s.authUserRepo != nil {
			users, findErr := s.authUserRepo.FindAllByEmail(ctx, user.Email)
			if findErr == nil && len(users) > 1 {
				for _, u := range users {
					if u.GetTenantID() == targetTenantID {
						s.logger.Info("Multi-tenant user switching to alternate tenant (repo fallback)",
							domain.Field{Key: "user_id", Value: userID},
							domain.Field{Key: "target_tenant", Value: targetTenantID})
						return s.generateSwitchResponse(ctx, u, targetTenantID, targetTenantID)
					}
				}
			}
		}

		// Path B: membership-based switch (fallback for auto-linked users with
		// no duplicate user record in the target tenant).
		if s.reader != nil {
			mRows, mErr := s.reader.FindUserMembershipsByEmail(ctx, user.Email.String())
			if mErr == nil {
				for _, mr := range mRows {
					if mr.TenantID == targetTenantID {
						s.logger.Info("Membership-based tenant switch (no duplicate user record)",
							domain.Field{Key: "user_id", Value: userID},
							domain.Field{Key: "target_tenant", Value: targetTenantID})

						// Load the membership's role so the JWT carries the correct
						// role/permissions/UI profile for the target tenant — not the
						// home tenant's role.
						if mr.RoleID != nil {
							switchUser := s.applyMembershipRole(ctx, user, *mr.RoleID)
							return s.generateSwitchResponse(ctx, switchUser, targetTenantID, primaryTenantID)
						}
						return s.generateSwitchResponse(ctx, user, targetTenantID, primaryTenantID)
					}
				}
			}
		}

		s.logger.Warn("Non-system user attempted cross-tenant switch to unauthorized tenant",
			domain.Field{Key: "user_id", Value: userID},
			domain.Field{Key: "primary_tenant", Value: primaryTenantID},
			domain.Field{Key: "target_tenant", Value: targetTenantID})
		return nil, fmt.Errorf("you do not have an account in the target organization")
	}

	// System admin: verify cross-tenant access grant exists and is valid
	if primaryTenantID != systemTenantID {
		return nil, fmt.Errorf("cross-tenant switching is not available for your account")
	}

	access, err := s.crossTenantAccessRepo.FindByUserAndTarget(ctx, userID, targetTenantID)
	if err != nil {
		s.logger.Warn("Cross-tenant access not found",
			domain.Field{Key: "user_id", Value: userID},
			domain.Field{Key: "target_tenant", Value: targetTenantID},
			domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("you do not have access to tenant %s", targetTenantID)
	}

	if !access.IsValid() {
		s.logger.Warn("Cross-tenant access is not valid",
			domain.Field{Key: "user_id", Value: userID},
			domain.Field{Key: "target_tenant", Value: targetTenantID},
			domain.Field{Key: "is_active", Value: access.IsActive},
			domain.Field{Key: "is_expired", Value: access.IsExpired()})
		return nil, fmt.Errorf("your access to tenant %s is not valid (expired or revoked)", targetTenantID)
	}

	s.logger.Info("Cross-tenant access validated",
		domain.Field{Key: "user_id", Value: userID},
		domain.Field{Key: "target_tenant", Value: targetTenantID},
		domain.Field{Key: "access_type", Value: access.AccessType})

	// Generate new token with switched context
	return s.generateSwitchResponse(ctx, user, targetTenantID, primaryTenantID)
}

// loadTargetTenantUser uses SECURITY DEFINER functions to load a user record from
// the target tenant, bypassing RLS. It first finds the user_id via email lookup,
// then loads the full auth context (roles + permissions) for JWT generation.
// Returns nil, nil if no matching user exists in the target tenant.
func (s *TenantSwitchingService) loadTargetTenantUser(ctx context.Context, email string, targetTenantID domain.ID) (*userDomain.User, error) {
	if s.reader == nil {
		return nil, fmt.Errorf("no database handle available")
	}

	// Step 1: Find the user_id in the target tenant via SECURITY DEFINER function
	rows, err := s.reader.FindUserTenantIDsByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("email lookup failed: %w", err)
	}

	// Find the row matching the target tenant
	var targetUserID domain.ID
	found := false
	for _, row := range rows {
		if row.TenantID == targetTenantID {
			targetUserID = row.UserID
			found = true
			break
		}
	}
	if !found {
		return nil, nil // No account in target tenant
	}

	// Step 2: Load full auth context via SECURITY DEFINER function
	contextRows, err := s.reader.FindUserAuthContext(ctx, targetUserID)
	if err != nil {
		return nil, fmt.Errorf("auth context lookup failed: %w", err)
	}
	if len(contextRows) == 0 {
		return nil, nil // User not found or not active
	}

	// Step 3: Assemble the User domain object from the denormalized rows
	first := contextRows[0]
	userEmail, _ := domain.NewEmail(first.Email)
	user := &userDomain.User{
		AggregateRoot: domain.AggregateRoot{
			Entity: domain.Entity{
				ID:       first.UserID,
				TenantID: first.TenantID,
			},
		},
		Email:         userEmail,
		FirstName:     first.FirstName,
		LastName:      first.LastName,
		Status:        userDomain.UserStatus(first.Status),
		PrimaryRoleID: first.PrimaryRoleID,
	}

	// Build roles map (dedup by role ID) and collect permissions per role
	type roleBuilder struct {
		role  userDomain.Role
		perms map[domain.ID]userDomain.Permission
	}
	rolesMap := make(map[domain.ID]*roleBuilder)

	for _, row := range contextRows {
		if row.RoleID == nil {
			continue // user has no roles (LEFT JOIN produced NULL)
		}
		rb, exists := rolesMap[*row.RoleID]
		if !exists {
			orgLevel := 3 // default
			if row.RoleOrgLevel != nil {
				orgLevel = *row.RoleOrgLevel
			}
			rb = &roleBuilder{
				role: userDomain.Role{
					AggregateRoot: domain.AggregateRoot{
						Entity: domain.Entity{ID: *row.RoleID},
					},
					Name:              derefStr(row.RoleName),
					Slug:              derefStr(row.RoleSlug),
					UIProfile:         derefStr(row.RoleUIProfile),
					Category:          derefStr(row.RoleCategory),
					OrganizationLevel: orgLevel,
				},
				perms: make(map[domain.ID]userDomain.Permission),
			}
			rolesMap[*row.RoleID] = rb
		}
		if row.PermID != nil {
			rb.perms[*row.PermID] = userDomain.Permission{
				Entity: domain.Entity{ID: *row.PermID},
				Slug:   derefStr(row.PermSlug),
			}
		}
	}

	// Convert map to slices
	for _, rb := range rolesMap {
		perms := make([]userDomain.Permission, 0, len(rb.perms))
		for _, p := range rb.perms {
			perms = append(perms, p)
		}
		rb.role.Permissions = perms
		user.Roles = append(user.Roles, rb.role)

		// Set PrimaryRole reference if it matches
		if user.PrimaryRoleID != nil && rb.role.ID == *user.PrimaryRoleID {
			roleCopy := rb.role
			roleCopy.Permissions = perms
			user.PrimaryRole = &roleCopy
		}
	}

	// If no explicit primary role but user has roles, use the first one
	if user.PrimaryRole == nil && len(user.Roles) > 0 {
		roleCopy := user.Roles[0]
		user.PrimaryRole = &roleCopy
	}

	return user, nil
}

// applyMembershipRole creates a shallow copy of the user with the role from the
// membership, so the JWT carries the correct role/permissions/UI profile for the
// target tenant rather than the home tenant's role.
func (s *TenantSwitchingService) applyMembershipRole(ctx context.Context, user *userDomain.User, roleID domain.ID) *userDomain.User {
	// Load role with permissions via SECURITY DEFINER (bypasses RLS since the role
	// belongs to the target tenant, not the user's home tenant).
	type roleRow struct {
		ID                domain.ID
		Name              string
		Slug              string
		UIProfile         string
		Category          string
		OrganizationLevel int
	}
	// Use SECURITY DEFINER function to bypass FORCE RLS on identity.roles.
	// The role belongs to the TARGET tenant — RLS on the roles table (scoped to
	// the home tenant) filters it out. lookup_role_with_permissions() returns the
	// role + its permissions in a single denormalized result set.
	if s.reader == nil {
		return user
	}
	resultRows, err := s.reader.LookupRoleWithPermissions(ctx, roleID)
	if err != nil || len(resultRows) == 0 {
		s.logger.Warn("Failed to load membership role — using user's default role",
			domain.Field{Key: "role_id", Value: roleID.String()},
			domain.Field{Key: "error", Value: fmt.Sprintf("%v", err)})
		return user
	}

	// First row has the role info; all rows have one permission each
	rr := roleRow{
		ID:                resultRows[0].RoleID,
		Name:              resultRows[0].RoleName,
		Slug:              resultRows[0].RoleSlug,
		UIProfile:         resultRows[0].UIProfile,
		Category:          resultRows[0].Category,
		OrganizationLevel: resultRows[0].OrgLevel,
	}

	type permRow struct {
		Slug string
	}
	var perms []permRow
	for _, rr := range resultRows {
		if rr.PermSlug != "" {
			perms = append(perms, permRow{Slug: rr.PermSlug})
		}
	}

	permissions := make([]userDomain.Permission, len(perms))
	for i, p := range perms {
		permissions[i] = userDomain.Permission{Slug: p.Slug}
	}

	role := userDomain.Role{
		Name:              rr.Name,
		Slug:              rr.Slug,
		UIProfile:         rr.UIProfile,
		Category:          rr.Category,
		OrganizationLevel: rr.OrganizationLevel,
		Permissions:       permissions,
	}
	role.ID = rr.ID

	// Shallow copy the user with the membership's role overriding PrimaryRole and Roles.
	switchUser := *user
	switchUser.PrimaryRole = &role
	switchUser.Roles = []userDomain.Role{role}

	s.logger.Info("Applied membership role for tenant switch",
		domain.Field{Key: "user_id", Value: user.ID.String()},
		domain.Field{Key: "role", Value: role.Slug},
		domain.Field{Key: "ui_profile", Value: role.UIProfile})

	return &switchUser
}

// derefStr safely dereferences a string pointer, returning "" for nil.
func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// generateSwitchResponse generates a new JWT with the switched tenant context
func (s *TenantSwitchingService) generateSwitchResponse(
	ctx context.Context,
	user *userDomain.User,
	currentTenantID domain.ID,
	primaryTenantID domain.ID,
) (*SwitchTenantResponse, error) {
	// Load target tenant via SECURITY DEFINER function (bypasses RLS)
	tenant, err := s.lookupTenantByID(ctx, currentTenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find target tenant: %w", err)
	}
	if tenant == nil {
		return nil, fmt.Errorf("target tenant %s not found", currentTenantID)
	}
	// Only platform admins (home tenant = system) may enter a suspended or deactivated
	// organization, to support it; everyone else is refused like at sign-in.
	if user.TenantID.String() != SystemTenantID {
		switch tenant.Status {
		case tenantDomain.TenantStatusSuspended:
			return nil, ErrTenantSuspended
		case tenantDomain.TenantStatusInactive:
			return nil, ErrTenantInactive
		}
	}

	// Get all cross-tenant access grants for this user
	accessGrants, err := s.crossTenantAccessRepo.FindActiveByUser(ctx, user.ID)
	if err != nil {
		s.logger.Warn("Failed to load cross-tenant access grants",
			domain.Field{Key: "error", Value: err.Error()})
		accessGrants = []*userDomain.CrossTenantAccess{} // Continue with empty list
	}

	crossTenantAccessIDs := make([]string, 0, len(accessGrants))
	for _, grant := range accessGrants {
		if grant.IsValid() {
			crossTenantAccessIDs = append(crossTenantAccessIDs, grant.TargetTenantID.String())
		}
	}

	// Generate enhanced JWT
	token, err := s.generateEnhancedToken(user, currentTenantID, primaryTenantID, tenant, crossTenantAccessIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	s.logger.Info("Tenant switch successful",
		domain.Field{Key: "user_id", Value: user.ID},
		domain.Field{Key: "current_tenant", Value: currentTenantID},
		domain.Field{Key: "tenant_name", Value: tenant.Name})

	// Determine UI profile from user's primary role
	uiProfile := ""
	if user.PrimaryRole != nil && user.PrimaryRole.UIProfile != "" {
		uiProfile = user.PrimaryRole.UIProfile
	} else if len(user.Roles) > 0 {
		for _, role := range user.Roles {
			if role.UIProfile != "" {
				uiProfile = role.UIProfile
				break
			}
		}
	}

	return &SwitchTenantResponse{
		AccessToken:     token,
		CurrentTenantID: currentTenantID.String(),
		TenantName:      tenant.Name,
		TenantType:      string(tenant.AgencyType),
		UIProfile:       uiProfile,
		ExpiresIn:       int64(s.jwtExpiry.Seconds()),
	}, nil
}

// generateEnhancedToken generates an enhanced JWT with cross-tenant support
func (s *TenantSwitchingService) generateEnhancedToken(
	user *userDomain.User,
	currentTenantID domain.ID,
	primaryTenantID domain.ID,
	tenant *tenantInfo,
	crossTenantAccess []string,
) (string, error) {
	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
	now := time.Now()

	// Get user roles and permissions
	userRoles := make([]string, len(user.Roles))
	permissions := make([]string, 0)
	uiProfile := ""

	for i, role := range user.Roles {
		userRoles[i] = role.Name
		if role.UIProfile != "" && uiProfile == "" {
			uiProfile = role.UIProfile
		}
		// Collect permissions from roles
		for _, perm := range role.Permissions {
			permissions = append(permissions, perm.Slug)
		}
	}

	primaryRole := ""
	if user.PrimaryRole != nil {
		primaryRole = user.PrimaryRole.Name
		if user.PrimaryRole.UIProfile != "" {
			uiProfile = user.PrimaryRole.UIProfile
		}
	} else if len(user.Roles) > 0 {
		primaryRole = user.Roles[0].Name
	}

	claims := &EnhancedJWTClaims{
		UserID:            user.ID.String(),
		TenantID:          currentTenantID.String(),
		PrimaryTenantID:   primaryTenantID.String(),
		CurrentTenantID:   currentTenantID.String(),
		TenantType:        string(tenant.AgencyType),
		IsSystemUser:      primaryTenantID == systemTenantID,
		CrossTenantAccess: crossTenantAccess,
		Email:             user.Email.String(),
		Roles:             userRoles,
		Role:              primaryRole,
		UIProfile:         uiProfile,
		Permissions:       permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.jwtExpiry)),
			Subject:   user.ID.String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return signedToken, nil
}

// GetAvailableTenants returns a list of tenants the user can switch to
func (s *TenantSwitchingService) GetAvailableTenants(ctx context.Context, userID domain.ID) (*AvailableTenantsResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	systemTenantID := domain.MustParseID("00000000-0000-0000-0000-000000000001")
	primaryTenantID := user.TenantID

	tenants := []TenantSummary{}

	// Add primary tenant (uses SECURITY DEFINER function to bypass RLS)
	primaryTenant, err := s.lookupTenantByID(ctx, primaryTenantID)
	if err == nil && primaryTenant != nil {
		tenants = append(tenants, TenantSummary{
			TenantID:   primaryTenantID.String(),
			Name:       primaryTenant.Name,
			TenantType: string(primaryTenant.AgencyType),
			IsPrimary:  true,
		})
	}

	// Check for multi-tenant user (same email across different tenants)
	// Uses SECURITY DEFINER function to bypass RLS — the normal FindAllByEmail is
	// scoped to the current tenant, so it can't see user records in other tenants.
	if s.reader != nil {
		rows, err := s.reader.FindUserTenantIDsByEmail(ctx, user.Email.String())
		if err == nil && len(rows) > 1 {
			for _, row := range rows {
				if row.TenantID == primaryTenantID {
					continue // Already added as primary
				}
				tenant, tErr := s.lookupTenantByID(ctx, row.TenantID)
				if tErr != nil || tenant == nil {
					continue
				}
				tenants = append(tenants, TenantSummary{
					TenantID:   tenant.ID.String(),
					Name:       tenant.Name,
					TenantType: string(tenant.AgencyType),
					IsPrimary:  false,
				})
			}
		}

		// Also check tenant_memberships for tenants added via auto-link provisioning
		// or invitation (where no duplicate user record was created).
		{
			mRows, mErr := s.reader.FindUserMembershipsByEmail(ctx, user.Email.String())
			if mErr == nil {
				for _, mr := range mRows {
					// Skip tenants already present in the response (primary or duplicate-record tenants).
					alreadyAdded := false
					for _, existing := range tenants {
						if existing.TenantID == mr.TenantID.String() {
							alreadyAdded = true
							break
						}
					}
					if alreadyAdded {
						continue
					}
					tenant, tErr := s.lookupTenantByID(ctx, mr.TenantID)
					if tErr != nil || tenant == nil {
						continue
					}
					tenants = append(tenants, TenantSummary{
						TenantID:   tenant.ID.String(),
						Name:       tenant.Name,
						TenantType: string(tenant.AgencyType),
						IsPrimary:  false,
					})
				}
			}
		}
	} else if s.authUserRepo != nil {
		// Fallback to repo-based lookup (may be RLS-limited)
		allUsers, findErr := s.authUserRepo.FindAllByEmail(ctx, user.Email)
		if findErr == nil && len(allUsers) > 1 {
			for _, u := range allUsers {
				if u.GetTenantID() == primaryTenantID {
					continue
				}
				tenant, tErr := s.lookupTenantByID(ctx, u.GetTenantID())
				if tErr != nil || tenant == nil {
					continue
				}
				role := ""
				if u.PrimaryRole != nil {
					role = u.PrimaryRole.Name
				}
				tenants = append(tenants, TenantSummary{
					TenantID:   tenant.ID.String(),
					Name:       tenant.Name,
					TenantType: string(tenant.AgencyType),
					IsPrimary:  false,
					AccessType: role,
				})
			}
		}
	}

	// If user is from system tenant, add all accessible agency tenants via cross-tenant grants
	if primaryTenantID == systemTenantID {
		accessGrants, err := s.crossTenantAccessRepo.FindActiveByUser(ctx, userID)
		if err != nil {
			s.logger.Warn("Failed to load cross-tenant access",
				domain.Field{Key: "error", Value: err.Error()})
		} else {
			// Collect already-added tenant IDs to avoid duplicates
			seen := make(map[string]bool)
			for _, t := range tenants {
				seen[t.TenantID] = true
			}
			for _, grant := range accessGrants {
				if !grant.IsValid() || seen[grant.TargetTenantID.String()] {
					continue
				}

				tenant, err := s.lookupTenantByID(ctx, grant.TargetTenantID)
				if err != nil {
					s.logger.Warn("Failed to load tenant",
						domain.Field{Key: "tenant_id", Value: grant.TargetTenantID},
						domain.Field{Key: "error", Value: err.Error()})
					continue
				}
				if tenant == nil {
					continue
				}

				tenants = append(tenants, TenantSummary{
					TenantID:   tenant.ID.String(),
					Name:       tenant.Name,
					TenantType: string(tenant.AgencyType),
					IsPrimary:  false,
					AccessType: string(grant.AccessType),
				})
			}
		}
	}

	return &AvailableTenantsResponse{
		PrimaryTenantID: primaryTenantID.String(),
		IsSystemUser:    primaryTenantID == systemTenantID,
		Tenants:         tenants,
	}, nil
}

// AvailableTenantsResponse represents available tenants for switching
type AvailableTenantsResponse struct {
	PrimaryTenantID string          `json:"primary_tenant_id"`
	IsSystemUser    bool            `json:"is_system_user"`
	Tenants         []TenantSummary `json:"tenants"`
}

// TenantSummary represents a tenant summary for switching
type TenantSummary struct {
	TenantID   string `json:"tenant_id"`
	Name       string `json:"name"`
	TenantType string `json:"tenant_type"`
	IsPrimary  bool   `json:"is_primary"`
	AccessType string `json:"access_type,omitempty"`
}
