package services

import (
	"context"
	"fmt"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/repositories"
)

// RoleManagementService handles role creation, assignment, and management
type RoleManagementService struct {
	roleRepo       repositories.RoleRepository
	userRepo       repositories.UserRepository
	permissionRepo repositories.PermissionRepository
	eventBus       domain.EventBus
	logger         domain.Logger

	// Subscription-plan gating for custom-role creation (S4.5). All optional / nil-safe — unset = not
	// plan-gated. quota reuses the package QuotaChecker port (see user_service.go).
	quota       QuotaChecker
	customRoles CustomRoleCounter
	modules     ModuleChecker
}

// CustomRoleCounter returns how many user-added custom roles a tenant has (for the custom_roles quota).
// Driver-free port satisfied by the role repository (S4.5).
type CustomRoleCounter interface {
	CountCustomRoles(ctx context.Context, tenantID domain.ID) (int64, error)
}

// ModuleChecker reports whether a plan module is enabled for a tenant (the derived custom-role ceiling).
// Driver-free port satisfied by an adapter over the shared EntitlementService (S4.5).
type ModuleChecker interface {
	ModuleEnabled(ctx context.Context, tenantID domain.ID, moduleCode string) (bool, error)
}

// SetQuotaChecker wires the subscription-plan custom_roles quota enforcer. Optional; nil-safe.
func (s *RoleManagementService) SetQuotaChecker(q QuotaChecker) { s.quota = q }

// SetCustomRoleCounter wires the custom-role counter used by the custom_roles quota. Optional; nil-safe.
func (s *RoleManagementService) SetCustomRoleCounter(c CustomRoleCounter) { s.customRoles = c }

// SetModuleChecker wires the plan-module checker used by the derived custom-role ceiling. Optional; nil-safe.
func (s *RoleManagementService) SetModuleChecker(m ModuleChecker) { s.modules = m }

// NewRoleManagementService creates a new role management service
func NewRoleManagementService(
	roleRepo repositories.RoleRepository,
	userRepo repositories.UserRepository,
	permissionRepo repositories.PermissionRepository,
	eventBus domain.EventBus,
	logger domain.Logger,
) *RoleManagementService {
	return &RoleManagementService{
		roleRepo:       roleRepo,
		userRepo:       userRepo,
		permissionRepo: permissionRepo,
		eventBus:       eventBus,
		logger:         logger,
	}
}

// CreateRoleRequest represents a request to create a new role
type CreateRoleRequest struct {
	TenantID          domain.ID  `json:"tenant_id" validate:"required"`
	Name              string     `json:"name" validate:"required,min=2,max=100"`
	Slug              string     `json:"slug" validate:"required,min=2,max=100"`
	Description       string     `json:"description" validate:"max=500"`
	Category          string     `json:"category" validate:"required,oneof=system agency external service"`
	UIProfile         string     `json:"ui_profile" validate:"required"`
	OrganizationLevel int        `json:"organization_level" validate:"required,min=0,max=10"`
	Department        string     `json:"department,omitempty" validate:"max=100"`
	ParentRoleID      *domain.ID `json:"parent_role_id,omitempty"`
	PermissionSlugs   []string   `json:"permission_slugs,omitempty"`
	CreatedBy         domain.ID  `json:"created_by" validate:"required"`
}

// UpdateRoleRequest represents a request to update an existing role
type UpdateRoleRequest struct {
	Name              string     `json:"name,omitempty" validate:"omitempty,min=2,max=100"`
	Description       string     `json:"description,omitempty" validate:"max=500"`
	UIProfile         string     `json:"ui_profile,omitempty"`
	OrganizationLevel *int       `json:"organization_level,omitempty" validate:"omitempty,min=0,max=10"`
	Department        string     `json:"department,omitempty" validate:"max=100"`
	ParentRoleID      *domain.ID `json:"parent_role_id,omitempty"`
	UpdatedBy         domain.ID  `json:"updated_by" validate:"required"`
}

// AssignRoleRequest represents a request to assign a role to a user
type AssignRoleRequest struct {
	UserID       domain.ID `json:"user_id" validate:"required"`
	RoleID       domain.ID `json:"role_id" validate:"required"`
	SetAsPrimary bool      `json:"set_as_primary,omitempty"`
	AssignedBy   domain.ID `json:"assigned_by" validate:"required"`
}

// CreateRole creates a new role
func (s *RoleManagementService) CreateRole(ctx context.Context, req CreateRoleRequest) (*userDomain.Role, error) {
	s.logger.Info("Creating new role", domain.Field{Key: "name", Value: req.Name})

	// Validate permissions
	if err := s.validateRoleCreation(ctx, req.CreatedBy, req.Category); err != nil {
		return nil, err
	}

	// Check if role with same slug already exists in tenant
	existing, err := s.roleRepo.FindBySlug(ctx, req.TenantID, req.Slug)
	if err == nil && existing != nil {
		return nil, domain.NewValidationError("slug", "role with this slug already exists")
	}

	// Subscription-plan custom_roles quota (S4.5): a new API-created role is custom. starter = 0 ⇒
	// enable/disable baseline roles but add none. Nil-safe (unset = not plan-gated).
	if s.quota != nil && s.customRoles != nil {
		count, cErr := s.customRoles.CountCustomRoles(ctx, req.TenantID)
		if cErr != nil {
			return nil, fmt.Errorf("failed to count custom roles for quota check: %w", cErr)
		}
		ok, qErr := s.quota.WithinQuota(ctx, req.TenantID, "custom_roles", count)
		if qErr != nil {
			return nil, fmt.Errorf("failed to check custom_roles quota: %w", qErr)
		}
		if !ok {
			return nil, userDomain.ErrCustomRoleQuotaExceeded
		}
	}

	// Derived module ceiling (S4.5 / Proposal B): a custom role may only grant permissions whose module
	// (permissions.category) is enabled for the tenant's plan (config.plan_modules).
	if err := s.enforcePlanModuleCeiling(ctx, req.TenantID, req.PermissionSlugs); err != nil {
		return nil, err
	}

	// Validate parent role if specified
	var parentRole *userDomain.Role
	if req.ParentRoleID != nil {
		parentRole, err = s.roleRepo.FindByID(ctx, *req.ParentRoleID)
		if err != nil {
			return nil, fmt.Errorf("invalid parent role: %w", err)
		}

		// Ensure parent role is in same tenant
		if parentRole.TenantID != req.TenantID {
			return nil, domain.NewValidationError("parent_role_id", "parent role must be in same tenant")
		}
	}

	// Create role using existing constructor
	role, err := userDomain.NewRole(req.Name, req.Description, req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to create role: %w", err)
	}

	// Set additional properties not handled by constructor
	role.Slug = req.Slug // Override auto-generated slug
	role.Category = req.Category
	role.UIProfile = req.UIProfile
	role.OrganizationLevel = req.OrganizationLevel
	role.IsCustom = true // API-created ⇒ counts against the custom_roles quota (S4.5)

	// Set optional fields
	if req.Department != "" {
		role.Department = req.Department
	}
	if req.ParentRoleID != nil {
		role.ParentRoleID = req.ParentRoleID
	}

	// Save role
	if err := s.roleRepo.Create(ctx, role); err != nil {
		s.logger.Error("Failed to create role", domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to create role: %w", err)
	}

	// Assign permissions if provided
	if len(req.PermissionSlugs) > 0 {
		if err := s.assignPermissionsToRole(ctx, role.ID, req.PermissionSlugs); err != nil {
			s.logger.Error("Failed to assign permissions to role", domain.Field{Key: "error", Value: err.Error()})
			// Don't fail role creation, just log the error
		}
	}

	s.logger.Info("Role created successfully",
		domain.Field{Key: "role_id", Value: role.ID.String()},
		domain.Field{Key: "name", Value: role.Name})

	return role, nil
}

// enforcePlanModuleCeiling rejects a custom-role request that grants any permission whose module
// (permissions.category) is not enabled for the tenant's plan (config.plan_modules). The ceiling is
// DERIVED from one join per distinct category — not a maintained list (Proposal B). Nil-safe (unset
// checker = no ceiling). Unmapped-category slugs (e.g. the *:* wildcard) are not module-gated.
func (s *RoleManagementService) enforcePlanModuleCeiling(ctx context.Context, tenantID domain.ID, permissionSlugs []string) error {
	if s.modules == nil || len(permissionSlugs) == 0 {
		return nil
	}
	moduleOK := make(map[string]bool) // category -> enabled (cache across repeated categories)
	var disallowed []string
	for _, slug := range permissionSlugs {
		perm, err := s.permissionRepo.FindBySlugBypassRLS(ctx, slug)
		if err != nil || perm == nil {
			// Unknown slug: not a module-ceiling violation; the assign path logs/skips it.
			continue
		}
		cat := perm.Category
		if cat == "" {
			continue // unmapped (e.g. *:*) — not module-gated
		}
		enabled, seen := moduleOK[cat]
		if !seen {
			e, mErr := s.modules.ModuleEnabled(ctx, tenantID, cat)
			if mErr != nil {
				return fmt.Errorf("failed to check plan module %q: %w", cat, mErr)
			}
			enabled = e
			moduleOK[cat] = e
		}
		if !enabled {
			disallowed = append(disallowed, slug)
		}
	}
	if len(disallowed) > 0 {
		s.logger.Warn("Custom role requested permissions outside the plan's enabled modules",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "disallowed", Value: disallowed})
		return userDomain.ErrPermissionOutsidePlanModules
	}
	return nil
}

// UpdateRole updates an existing role
func (s *RoleManagementService) UpdateRole(ctx context.Context, roleID domain.ID, req UpdateRoleRequest) (*userDomain.Role, error) {
	s.logger.Info("Updating role", domain.Field{Key: "role_id", Value: roleID.String()})

	// Get existing role
	role, err := s.roleRepo.FindByID(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("role not found: %w", err)
	}

	// Validate permissions
	if err := s.validateRoleModification(ctx, req.UpdatedBy, role); err != nil {
		return nil, err
	}

	// Update fields
	if req.Name != "" {
		role.Name = req.Name
	}
	if req.Description != "" {
		role.Description = req.Description
	}
	if req.UIProfile != "" {
		role.UIProfile = req.UIProfile
	}
	if req.OrganizationLevel != nil {
		role.OrganizationLevel = *req.OrganizationLevel
	}
	if req.Department != "" {
		role.Department = req.Department
	}
	if req.ParentRoleID != nil {
		// Validate parent role
		parentRole, err := s.roleRepo.FindByID(ctx, *req.ParentRoleID)
		if err != nil {
			return nil, fmt.Errorf("invalid parent role: %w", err)
		}
		if parentRole.TenantID != role.TenantID {
			return nil, domain.NewValidationError("parent_role_id", "parent role must be in same tenant")
		}
		role.ParentRoleID = req.ParentRoleID
	}

	// Save changes
	if err := s.roleRepo.Update(ctx, role); err != nil {
		s.logger.Error("Failed to update role", domain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to update role: %w", err)
	}

	s.logger.Info("Role updated successfully", domain.Field{Key: "role_id", Value: roleID.String()})
	return role, nil
}

// DeleteRole deletes a role (soft delete, marks as inactive)
func (s *RoleManagementService) DeleteRole(ctx context.Context, roleID domain.ID, deletedBy domain.ID) error {
	s.logger.Info("Deleting role", domain.Field{Key: "role_id", Value: roleID.String()})

	// Get role
	role, err := s.roleRepo.FindByID(ctx, roleID)
	if err != nil {
		return fmt.Errorf("role not found: %w", err)
	}

	// Validate permissions
	if err := s.validateRoleModification(ctx, deletedBy, role); err != nil {
		return err
	}

	// Check if role is system role
	if role.IsSystem {
		return domain.NewValidationError("is_system_role", "cannot delete system roles")
	}

	// Check if role is assigned to any users
	users, err := s.userRepo.FindActiveUsersByRole(ctx, role.Slug)
	if err != nil {
		return fmt.Errorf("failed to check role usage: %w", err)
	}
	if len(users) > 0 {
		return domain.NewValidationError("role_in_use", "cannot delete role that is assigned to users")
	}

	// Delete role
	if err := s.roleRepo.Delete(ctx, roleID); err != nil {
		s.logger.Error("Failed to delete role", domain.Field{Key: "error", Value: err.Error()})
		return fmt.Errorf("failed to delete role: %w", err)
	}

	s.logger.Info("Role deleted successfully", domain.Field{Key: "role_id", Value: roleID.String()})
	return nil
}

// AssignRole assigns a role to a user
func (s *RoleManagementService) AssignRole(ctx context.Context, req AssignRoleRequest) error {
	s.logger.Info("Assigning role to user",
		domain.Field{Key: "user_id", Value: req.UserID.String()},
		domain.Field{Key: "role_id", Value: req.RoleID.String()})

	// Validate assignment permissions
	if err := s.validateRoleAssignment(ctx, req.AssignedBy, req.RoleID); err != nil {
		return err
	}

	// Get user and role
	user, err := s.userRepo.FindByID(ctx, req.UserID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	role, err := s.roleRepo.FindByID(ctx, req.RoleID)
	if err != nil {
		return fmt.Errorf("role not found: %w", err)
	}

	// Ensure user and role are in same tenant
	if user.TenantID != role.TenantID {
		return domain.NewValidationError("tenant_mismatch", "user and role must be in same tenant")
	}

	// Add role association via join table
	if err := s.userRepo.AddRole(ctx, user, role); err != nil {
		return fmt.Errorf("failed to assign role: %w", err)
	}

	// Set as primary role if requested and user has no primary role
	if req.SetAsPrimary || user.PrimaryRoleID == nil {
		if err := user.SetPrimaryRole(*role); err != nil {
			return fmt.Errorf("failed to set primary role: %w", err)
		}
		// Save primary role update (Update omits Roles, but saves PrimaryRoleID)
		if err := s.userRepo.Update(ctx, user); err != nil {
			s.logger.Error("Failed to update primary role", domain.Field{Key: "error", Value: err.Error()})
			return fmt.Errorf("failed to update primary role: %w", err)
		}
	}

	s.logger.Info("Role assigned successfully",
		domain.Field{Key: "user_id", Value: req.UserID.String()},
		domain.Field{Key: "role_id", Value: req.RoleID.String()})

	return nil
}

// RemoveRole removes a role from a user
func (s *RoleManagementService) RemoveRole(ctx context.Context, userID, roleID, removedBy domain.ID) error {
	s.logger.Info("Removing role from user",
		domain.Field{Key: "user_id", Value: userID.String()},
		domain.Field{Key: "role_id", Value: roleID.String()})

	// Validate removal permissions
	if err := s.validateRoleAssignment(ctx, removedBy, roleID); err != nil {
		return err
	}

	// Get user
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// Find the role to remove
	role, err := s.roleRepo.FindByID(ctx, roleID)
	if err != nil {
		return fmt.Errorf("role not found: %w", err)
	}

	// Remove role association via join table
	if err := s.userRepo.RemoveRoleAssociation(ctx, user, role); err != nil {
		return fmt.Errorf("failed to remove role: %w", err)
	}

	// If this was the primary role, update primary role
	if user.PrimaryRoleID != nil && *user.PrimaryRoleID == roleID {
		// Remove the role from in-memory list to find a new primary
		user.RemoveRole(roleID)

		if len(user.Roles) > 0 {
			user.SetPrimaryRole(user.Roles[0])
		} else {
			user.PrimaryRoleID = nil
			user.PrimaryRole = nil
		}

		// Save primary role update
		if err := s.userRepo.Update(ctx, user); err != nil {
			s.logger.Error("Failed to update primary role after removal", domain.Field{Key: "error", Value: err.Error()})
			return fmt.Errorf("failed to update primary role: %w", err)
		}
	}

	s.logger.Info("Role removed successfully",
		domain.Field{Key: "user_id", Value: userID.String()},
		domain.Field{Key: "role_id", Value: roleID.String()})

	return nil
}

// GetUserEffectivePermissions returns all permissions for a user from all their roles.
//
// Uses ListRolePermissionsBypassRLS (Bug #461 follow-up) instead of
// GetEffectivePermissions so global permission rows (tenant_id IS NULL and the
// zero-UUID wildcard) are visible when called from inside a tenant RLS
// context. Parent-role inheritance is walked inside the SECURITY DEFINER
// function via WITH RECURSIVE — no Go-side recursion needed here.
func (s *RoleManagementService) GetUserEffectivePermissions(ctx context.Context, userID domain.ID) ([]string, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	permissionSet := make(map[string]bool)

	for _, role := range user.Roles {
		rolePermissions, err := s.roleRepo.ListRolePermissionsBypassRLS(ctx, role.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get role permissions: %w", err)
		}

		for _, perm := range rolePermissions {
			permissionSet[perm.Slug] = true
		}
	}

	permissions := make([]string, 0, len(permissionSet))
	for perm := range permissionSet {
		permissions = append(permissions, perm)
	}

	return permissions, nil
}

// ListRoles returns roles for a tenant filtered based on the current user's permissions
// Security filtering applied:
// - System roles are only visible to system administrators
// - Roles with higher authority (lower org level) are filtered out for non-system users
func (s *RoleManagementService) ListRoles(ctx context.Context, currentUserID domain.ID, tenantID domain.ID, category string) ([]*userDomain.Role, error) {
	s.logger.Info("Listing roles",
		domain.Field{Key: "user_id", Value: currentUserID.String()},
		domain.Field{Key: "tenant_id", Value: tenantID.String()})

	// Get current user to check their permissions
	currentUser, err := s.userRepo.FindByID(ctx, currentUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to find current user: %w", err)
	}

	// Get all roles for the tenant (with optional category filter)
	var allRoles []*userDomain.Role
	if category != "" {
		allRoles, err = s.roleRepo.FindByCategory(ctx, tenantID, category)
	} else {
		allRoles, err = s.roleRepo.FindByTenantID(ctx, tenantID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to list roles: %w", err)
	}

	// Filter roles based on current user's authorization
	filteredRoles := make([]*userDomain.Role, 0)
	currentUserLowestOrgLevel := currentUser.GetLowestOrgLevel()
	hasSystemRole := currentUser.HasRoleCategory("system")

	for _, role := range allRoles {
		// Rule 1: System roles can ONLY be viewed by system administrators
		if role.Category == "system" && !hasSystemRole {
			continue // Skip system roles for non-system users
		}

		// Rule 2: Roles with lower organization level (higher authority) cannot be assigned
		// by users with higher organization level (lower authority)
		// Exception: System administrators can manage all roles
		if !hasSystemRole && role.OrganizationLevel < currentUserLowestOrgLevel {
			continue // Skip roles with higher authority
		}

		// Rule 3: System roles from different tenants should not be visible
		// (System roles may have special tenant IDs)
		if role.Category == "system" && role.TenantID != tenantID {
			// System admins can see system roles even across tenants
			if !hasSystemRole {
				continue
			}
		}

		// Role passes all authorization checks
		filteredRoles = append(filteredRoles, role)
	}

	s.logger.Info("Filtered roles by permissions",
		domain.Field{Key: "total_roles", Value: len(allRoles)},
		domain.Field{Key: "visible_roles", Value: len(filteredRoles)})

	return filteredRoles, nil
}

// GetRole retrieves a specific role by ID for a given tenant
func (s *RoleManagementService) GetRole(ctx context.Context, tenantID domain.ID, roleID domain.ID) (*userDomain.Role, error) {
	role, err := s.roleRepo.FindByID(ctx, roleID)
	if err != nil {
		return nil, err
	}

	// Verify the role belongs to the tenant (unless it's a system role)
	if role.TenantID != tenantID && !role.IsSystemRole() {
		return nil, &domain.NotFoundError{
			Resource: "role",
			ID:       roleID.String(),
		}
	}

	return role, nil
}

// Helper methods for validation

func (s *RoleManagementService) validateRoleCreation(ctx context.Context, createdBy domain.ID, category string) error {
	user, err := s.userRepo.FindByID(ctx, createdBy)
	if err != nil {
		return fmt.Errorf("creator not found: %w", err)
	}

	// System roles can only be created by system administrators
	if category == "system" {
		if !user.HasRoleCategory("system") {
			return domain.NewValidationError("insufficient_permissions", "only system administrators can create system roles")
		}
	}

	// Agency roles can be created by system admins, agency owners, agency admins, or agency managers
	if category == "agency" {
		isSystemUser := user.HasRoleCategory("system")
		isAgencyOwner := user.HasRoleSlug("agency_owner")
		isAgencyAdmin := user.HasRoleSlug("agency_admin")
		isAgencyManager := user.HasRoleSlug("agency_manager")
		if !isSystemUser && !isAgencyOwner && !isAgencyAdmin && !isAgencyManager {
			return domain.NewValidationError("insufficient_permissions", "insufficient permissions to create agency roles")
		}
	}

	return nil
}

func (s *RoleManagementService) validateRoleModification(ctx context.Context, modifiedBy domain.ID, role *userDomain.Role) error {
	user, err := s.userRepo.FindByID(ctx, modifiedBy)
	if err != nil {
		return fmt.Errorf("modifier not found: %w", err)
	}

	// System roles can only be modified by system administrators
	if role.Category == "system" {
		if !user.HasRoleCategory("system") {
			return domain.NewValidationError("insufficient_permissions", "only system administrators can modify system roles")
		}
	}

	// Agency roles can be modified by system admins, agency owners, agency admins, or agency managers
	if role.Category == "agency" {
		isSystemUser := user.HasRoleCategory("system")
		isAgencyOwner := user.HasRoleSlug("agency_owner")
		isAgencyAdmin := user.HasRoleSlug("agency_admin")
		isAgencyManager := user.HasRoleSlug("agency_manager")
		if !isSystemUser && !isAgencyOwner && !isAgencyAdmin && !isAgencyManager {
			return domain.NewValidationError("insufficient_permissions", "insufficient permissions to modify agency roles")
		}
	}

	return nil
}

func (s *RoleManagementService) validateRoleAssignment(ctx context.Context, assignedBy domain.ID, roleID domain.ID) error {
	user, err := s.userRepo.FindByID(ctx, assignedBy)
	if err != nil {
		return fmt.Errorf("assigner not found: %w", err)
	}

	role, err := s.roleRepo.FindByID(ctx, roleID)
	if err != nil {
		return fmt.Errorf("role not found: %w", err)
	}

	// System roles can only be assigned by system administrators
	if role.Category == "system" {
		if !user.HasRoleCategory("system") {
			return domain.NewValidationError("insufficient_permissions", "only system administrators can assign system roles")
		}
	}

	// Agency roles can be assigned by system admins, agency owners, agency admins, or agency managers
	if role.Category == "agency" {
		isSystemUser := user.HasRoleCategory("system")
		isAgencyOwner := user.HasRoleSlug("agency_owner")
		isAgencyAdmin := user.HasRoleSlug("agency_admin")
		isAgencyManager := user.HasRoleSlug("agency_manager")
		if !isSystemUser && !isAgencyOwner && !isAgencyAdmin && !isAgencyManager {
			return domain.NewValidationError("insufficient_permissions", "insufficient permissions to assign agency roles")
		}
	}

	return nil
}

func (s *RoleManagementService) assignPermissionsToRole(ctx context.Context, roleID domain.ID, permissionSlugs []string) error {
	for _, slug := range permissionSlugs {
		permission, err := s.permissionRepo.FindBySlug(ctx, slug)
		if err != nil {
			s.logger.Warn("Permission not found", domain.Field{Key: "slug", Value: slug})
			continue
		}

		if err := s.roleRepo.AssignPermission(ctx, roleID, *permission); err != nil {
			s.logger.Warn("Failed to assign permission",
				domain.Field{Key: "role_id", Value: roleID.String()},
				domain.Field{Key: "permission", Value: slug})
		}
	}
	return nil
}

// GetRoleUsers returns all active users assigned to a specific role
func (s *RoleManagementService) GetRoleUsers(ctx context.Context, tenantID domain.ID, roleID domain.ID) ([]*userDomain.User, error) {
	s.logger.Info("Getting users for role",
		domain.Field{Key: "role_id", Value: roleID.String()},
		domain.Field{Key: "tenant_id", Value: tenantID.String()})

	// First get the role to verify it exists and belongs to the tenant
	role, err := s.roleRepo.FindByID(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("role not found: %w", err)
	}

	// Verify the role belongs to the tenant (unless it's a system role)
	if role.TenantID != tenantID && !role.IsSystemRole() {
		return nil, &domain.NotFoundError{
			Resource: "role",
			ID:       roleID.String(),
		}
	}

	// Find users with this role by slug
	allUsers, err := s.userRepo.FindActiveUsersByRole(ctx, role.Slug)
	if err != nil {
		return nil, fmt.Errorf("failed to find users by role: %w", err)
	}

	// Filter users to only those in the same tenant
	var filteredUsers []*userDomain.User
	for _, user := range allUsers {
		if user.TenantID == tenantID {
			filteredUsers = append(filteredUsers, user)
		}
	}

	s.logger.Info("Found users for role",
		domain.Field{Key: "role_id", Value: roleID.String()},
		domain.Field{Key: "user_count", Value: len(filteredUsers)})

	return filteredUsers, nil
}

// GetRolePermissions returns all permissions assigned to a specific role
func (s *RoleManagementService) GetRolePermissions(ctx context.Context, tenantID domain.ID, roleID domain.ID) ([]userDomain.Permission, error) {
	s.logger.Info("Getting permissions for role",
		domain.Field{Key: "role_id", Value: roleID.String()},
		domain.Field{Key: "tenant_id", Value: tenantID.String()})

	// Load the role for the tenant-ownership check. Note: GORM's Preload("Permissions")
	// reads the permissions table under RLS and returns 0 rows for shared/system-scoped
	// permissions, so we must NOT rely on role.Permissions here.
	role, err := s.roleRepo.FindByID(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("role not found: %w", err)
	}

	// Verify the role belongs to the tenant (unless it's a system role)
	if role.TenantID != tenantID && !role.IsSystemRole() {
		return nil, &domain.NotFoundError{
			Resource: "role",
			ID:       roleID.String(),
		}
	}

	// Read effective permissions via the SECURITY DEFINER function, which bypasses
	// RLS and includes permissions inherited from parent roles.
	permissions, err := s.roleRepo.ListRolePermissionsBypassRLS(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("failed to list role permissions: %w", err)
	}

	s.logger.Info("Found permissions for role",
		domain.Field{Key: "role_id", Value: roleID.String()},
		domain.Field{Key: "permission_count", Value: len(permissions)})

	return permissions, nil
}

// GetRoleUserCounts returns a map of role ID to active user count for the given tenant
func (s *RoleManagementService) GetRoleUserCounts(ctx context.Context, tenantID domain.ID, roleIDs []domain.ID) (map[domain.ID]int, error) {
	s.logger.Info("Getting user counts for roles",
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "role_count", Value: len(roleIDs)})

	counts, err := s.roleRepo.GetUserCountsByRoleIDs(ctx, tenantID, roleIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get user counts: %w", err)
	}

	return counts, nil
}

// GetRolePermissionCounts returns a map of role ID to assigned permission count
func (s *RoleManagementService) GetRolePermissionCounts(ctx context.Context, roleIDs []domain.ID) (map[domain.ID]int, error) {
	s.logger.Info("Getting permission counts for roles",
		domain.Field{Key: "role_count", Value: len(roleIDs)})

	counts, err := s.roleRepo.GetPermissionCountsByRoleIDs(ctx, roleIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get permission counts: %w", err)
	}

	return counts, nil
}
