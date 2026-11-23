package services

import (
	"context"
	"fmt"

	"maagi/internal/modules/auth/application/interfaces"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

type AuthorizationService struct {
	userRepo   interfaces.UserRepository
	roleRepo   interfaces.RoleRepository
	policyRepo interfaces.PolicyRepository
}

type ResourcePermission struct {
	Resource string   `json:"resource"`
	Actions  []string `json:"actions"`
}

type PermissionCheck struct {
	UserID   domain.ID `json:"user_id"`
	Resource string    `json:"resource"`
	Action   string    `json:"action"`
	Context  map[string]interface{} `json:"context,omitempty"`
}

func NewAuthorizationService(
	userRepo interfaces.UserRepository,
	roleRepo interfaces.RoleRepository,
	policyRepo interfaces.PolicyRepository,
) *AuthorizationService {
	return &AuthorizationService{
		userRepo:   userRepo,
		roleRepo:   roleRepo,
		policyRepo: policyRepo,
	}
}

func (s *AuthorizationService) CheckPermission(ctx context.Context, check PermissionCheck) (bool, error) {
	user, err := s.userRepo.FindByID(ctx, check.UserID)
	if err != nil {
		return false, fmt.Errorf("user not found: %w", err)
	}

	if !user.IsActive() {
		return false, fmt.Errorf("user is not active")
	}

	for _, role := range user.Roles {
		if hasPermission, err := s.roleHasPermission(ctx, &role, check.Resource, check.Action); err != nil {
			return false, err
		} else if hasPermission {
			if allowed, err := s.checkPolicies(ctx, user, check); err != nil {
				return false, err
			} else if allowed {
				return true, nil
			}
		}
	}

	return false, nil
}

func (s *AuthorizationService) GetUserPermissions(ctx context.Context, userID domain.ID) ([]ResourcePermission, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	permissionMap := make(map[string][]string)

	for _, role := range user.Roles {
		for _, permission := range role.Permissions {
			if actions, exists := permissionMap[permission.Resource]; exists {
				permissionMap[permission.Resource] = s.mergeActions(actions, []string{permission.Action})
			} else {
				permissionMap[permission.Resource] = []string{permission.Action}
			}
		}
	}

	var permissions []ResourcePermission
	for resource, actions := range permissionMap {
		permissions = append(permissions, ResourcePermission{
			Resource: resource,
			Actions:  actions,
		})
	}

	return permissions, nil
}

func (s *AuthorizationService) CanAccessResource(ctx context.Context, userID domain.ID, resource string, action string) (bool, error) {
	return s.CheckPermission(ctx, PermissionCheck{
		UserID:   userID,
		Resource: resource,
		Action:   action,
	})
}

func (s *AuthorizationService) CanAccessTenant(ctx context.Context, userID domain.ID, tenantID domain.ID) (bool, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("user not found: %w", err)
	}

	if user.TenantID.IsEmpty() {
		return false, fmt.Errorf("user has no tenant")
	}

	return user.TenantID == tenantID, nil
}

func (s *AuthorizationService) IsAgencyAdmin(ctx context.Context, userID domain.ID) (bool, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("user not found: %w", err)
	}

	// Agency administrator or agency owner — the single definition in
	// shared/domain.IsAgencyAdminRole (also used by the AgencyAdminOnly middleware).
	for _, role := range user.Roles {
		if domain.IsAgencyAdminRole(role.Slug) || domain.IsAgencyAdminRole(role.Name) {
			return true, nil
		}
	}

	// Check legacy user type as fallback
	return domain.IsAgencyAdminRole(user.GetLegacyUserType()), nil
}

func (s *AuthorizationService) CanManageUser(ctx context.Context, managerID domain.ID, targetUserID domain.ID) (bool, error) {
	manager, err := s.userRepo.FindByID(ctx, managerID)
	if err != nil {
		return false, fmt.Errorf("manager not found: %w", err)
	}

	targetUser, err := s.userRepo.FindByID(ctx, targetUserID)
	if err != nil {
		return false, fmt.Errorf("target user not found: %w", err)
	}

	if !manager.TenantID.IsEmpty() && !targetUser.TenantID.IsEmpty() {
		if manager.TenantID != targetUser.TenantID {
			return false, nil
		}
	}

	isAdmin, err := s.IsAgencyAdmin(ctx, managerID)
	if err != nil {
		return false, err
	}

	if isAdmin {
		return true, nil
	}

	return s.CheckPermission(ctx, PermissionCheck{
		UserID:   managerID,
		Resource: "users",
		Action:   "manage",
		Context: map[string]interface{}{
			"target_user_id": targetUserID.String(),
		},
	})
}

// mustCreatePermission creates a permission or panics - used for default role creation
func mustCreatePermission(name, description, resource, action, scope string) userDomain.Permission {
	perm, err := userDomain.NewPermission(name, description, resource, action, scope)
	if err != nil {
		panic(fmt.Sprintf("Failed to create permission %s: %v", name, err))
	}
	return *perm
}

func (s *AuthorizationService) CreateDefaultRoles(ctx context.Context, tenantID domain.ID) error {
	defaultRoles := []struct {
		name        string
		description string
		permissions []userDomain.Permission
	}{
		{
			name:        "agency_admin",
			description: "Agency Administrator",
			permissions: []userDomain.Permission{
				mustCreatePermission("users:create", "Create new users", "users", "create", "tenant"),
				mustCreatePermission("users:read", "View user details", "users", "read", "tenant"),
				mustCreatePermission("users:update", "Update user information", "users", "update", "tenant"),
				mustCreatePermission("users:delete", "Delete users", "users", "delete", "tenant"),
				mustCreatePermission("properties:create", "Create new properties", "properties", "create", "tenant"),
				mustCreatePermission("properties:read", "View property details", "properties", "read", "tenant"),
				mustCreatePermission("properties:update", "Update property information", "properties", "update", "tenant"),
				mustCreatePermission("properties:delete", "Delete properties", "properties", "delete", "tenant"),
				mustCreatePermission("rentals:create", "Create rental agreements", "rentals", "create", "tenant"),
				mustCreatePermission("rentals:read", "View rental information", "rentals", "read", "tenant"),
				mustCreatePermission("rentals:update", "Update rental agreements", "rentals", "update", "tenant"),
				mustCreatePermission("rentals:delete", "Delete rental agreements", "rentals", "delete", "tenant"),
				mustCreatePermission("financial:read", "View financial reports", "financial", "read", "tenant"),
				mustCreatePermission("reports:read", "View all reports", "reports", "read", "tenant"),
			},
		},
		{
			name:        "agent",
			description: "Real Estate Agent",
			permissions: []userDomain.Permission{
				mustCreatePermission("properties:create", "Create new properties", "properties", "create", "tenant"),
				mustCreatePermission("properties:read", "View property details", "properties", "read", "tenant"),
				mustCreatePermission("properties:update", "Update property information", "properties", "update", "tenant"),
				mustCreatePermission("rentals:create", "Create rental agreements", "rentals", "create", "tenant"),
				mustCreatePermission("rentals:read", "View rental information", "rentals", "read", "tenant"),
				mustCreatePermission("rentals:update", "Update rental agreements", "rentals", "update", "tenant"),
				mustCreatePermission("maintenance:read", "View maintenance requests", "maintenance", "read", "tenant"),
				mustCreatePermission("maintenance:update", "Update maintenance status", "maintenance", "update", "tenant"),
			},
		},
		{
			name:        "owner",
			description: "Property Owner",
			permissions: []userDomain.Permission{
				mustCreatePermission("properties:read", "View owned properties", "properties", "read", "own"),
				mustCreatePermission("rentals:read", "View rental information for owned properties", "rentals", "read", "own"),
				mustCreatePermission("financial:read", "View financial information for owned properties", "financial", "read", "own"),
				mustCreatePermission("maintenance:read", "View maintenance requests for owned properties", "maintenance", "read", "own"),
				mustCreatePermission("reports:read", "View reports for owned properties", "reports", "read", "own"),
			},
		},
		{
			name:        "tenant",
			description: "Property Tenant",
			permissions: []userDomain.Permission{
				mustCreatePermission("rentals:read", "View own lease information", "rentals", "read", "own"),
				mustCreatePermission("payments:read", "View payment history", "payments", "read", "own"),
				mustCreatePermission("maintenance:create", "Create maintenance requests", "maintenance", "create", "own"),
				mustCreatePermission("maintenance:read", "View own maintenance requests", "maintenance", "read", "own"),
			},
		},
	}

	for _, roleData := range defaultRoles {
		existingRole, err := s.roleRepo.FindByName(ctx, roleData.name)
		if err == nil && existingRole != nil {
			continue
		}

		role, err := userDomain.NewRole(roleData.name, roleData.description, tenantID)
		if err != nil {
			return fmt.Errorf("failed to create role %s: %w", roleData.name, err)
		}
		
		for _, perm := range roleData.permissions {
			role.AddPermission(perm)
		}

		if err := s.roleRepo.Create(ctx, role); err != nil {
			return fmt.Errorf("failed to create role %s: %w", roleData.name, err)
		}
	}

	return nil
}

func (s *AuthorizationService) roleHasPermission(ctx context.Context, role *userDomain.Role, resource string, action string) (bool, error) {
	for _, permission := range role.Permissions {
		resourceMatch := permission.Resource == resource || permission.Resource == "*"
		actionMatch := permission.Action == action || permission.Action == "*"
		if resourceMatch && actionMatch {
			return true, nil
		}
	}
	return false, nil
}

func (s *AuthorizationService) checkPolicies(ctx context.Context, user *userDomain.User, check PermissionCheck) (bool, error) {
	policies, err := s.policyRepo.FindByResource(ctx, check.Resource)
	if err != nil {
		return true, nil
	}

	for _, policy := range policies {
		if !s.evaluatePolicy(user, policy, check) {
			return false, nil
		}
	}

	return true, nil
}

func (s *AuthorizationService) evaluatePolicy(user *userDomain.User, policy *userDomain.Policy, check PermissionCheck) bool {
	// For now, just return true for allow policies and false for deny policies
	// TODO: Implement proper policy evaluation based on the policy rules and conditions
	return policy.Effect == userDomain.PolicyEffectAllow
}

func (s *AuthorizationService) mergeActions(existing []string, new []string) []string {
	actionSet := make(map[string]bool)
	for _, action := range existing {
		actionSet[action] = true
	}
	
	for _, action := range new {
		actionSet[action] = true
	}
	
	var result []string
	for action := range actionSet {
		result = append(result, action)
	}
	
	return result
}