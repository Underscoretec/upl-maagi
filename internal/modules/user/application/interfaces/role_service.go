package interfaces

import (
	"context"

	"maagi/internal/modules/user/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// RoleManagementServiceInterface defines the interface for role management operations
type RoleManagementServiceInterface interface {
	CreateRole(ctx context.Context, req services.CreateRoleRequest) (*userDomain.Role, error)
	UpdateRole(ctx context.Context, roleID domain.ID, req services.UpdateRoleRequest) (*userDomain.Role, error)
	DeleteRole(ctx context.Context, roleID domain.ID, deletedBy domain.ID) error
	AssignRole(ctx context.Context, req services.AssignRoleRequest) error
	RemoveRole(ctx context.Context, userID, roleID, removedBy domain.ID) error
	GetUserEffectivePermissions(ctx context.Context, userID domain.ID) ([]string, error)
	// ListRoles returns roles filtered based on the current user's permissions
	// - System roles are only visible to system administrators
	// - Roles with higher authority (lower org level) are filtered out for non-system users
	ListRoles(ctx context.Context, currentUserID domain.ID, tenantID domain.ID, category string) ([]*userDomain.Role, error)
	GetRole(ctx context.Context, tenantID domain.ID, roleID domain.ID) (*userDomain.Role, error)
	// GetRoleUsers returns all active users assigned to a specific role
	GetRoleUsers(ctx context.Context, tenantID domain.ID, roleID domain.ID) ([]*userDomain.User, error)
	// GetRolePermissions returns all permissions assigned to a specific role
	GetRolePermissions(ctx context.Context, tenantID domain.ID, roleID domain.ID) ([]userDomain.Permission, error)
	// GetRoleUserCounts returns a map of role ID to active user count for the given tenant
	GetRoleUserCounts(ctx context.Context, tenantID domain.ID, roleIDs []domain.ID) (map[domain.ID]int, error)
	// GetRolePermissionCounts returns a map of role ID to assigned permission count
	GetRolePermissionCounts(ctx context.Context, roleIDs []domain.ID) (map[domain.ID]int, error)
}