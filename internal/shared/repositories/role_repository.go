package repositories

import (
	"context"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// RoleRepository defines the unified interface for role data access
// This interface merges requirements from both auth and user modules
type RoleRepository interface {
	// Core CRUD operations
	FindByID(ctx context.Context, id domain.ID) (*userDomain.Role, error)
	FindBySlug(ctx context.Context, tenantID domain.ID, slug string) (*userDomain.Role, error)
	FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.Role, error)
	Create(ctx context.Context, role *userDomain.Role) error
	Update(ctx context.Context, role *userDomain.Role) error
	Delete(ctx context.Context, id domain.ID) error
	List(ctx context.Context, limit, offset int) ([]*userDomain.Role, error)
	
	// Auth module specific methods
	FindByName(ctx context.Context, name string) (*userDomain.Role, error)
	FindGlobalRoles(ctx context.Context) ([]*userDomain.Role, error)
	
	// User module specific methods
	FindByCategory(ctx context.Context, tenantID domain.ID, category string) ([]*userDomain.Role, error)
	FindSystemRoles(ctx context.Context) ([]*userDomain.Role, error)
	GetEffectivePermissions(ctx context.Context, roleID domain.ID) ([]string, error)
	// ListRolePermissionsBypassRLS reads a role's effective permissions via the
	// app.list_role_permissions SECURITY DEFINER function. Bypasses tenant RLS
	// on identity.permissions so global rows are visible. Walks
	// parent_role_id in SQL via WITH RECURSIVE. See Bug #461 follow-up.
	ListRolePermissionsBypassRLS(ctx context.Context, roleID domain.ID) ([]userDomain.Permission, error)
	
	// Permission management (from both modules)
	AssignPermission(ctx context.Context, roleID domain.ID, permission userDomain.Permission) error
	// AttachPermissionByID inserts a row into role_permissions directly,
	// bypassing GORM's many2many association. See Bug #461 / domain
	// repositories.go for the rationale.
	AttachPermissionByID(ctx context.Context, roleID, permissionID domain.ID) error
	// ListAttachedPermissionIDs returns the permission IDs currently attached
	// to a role via role_permissions (which has no RLS).
	ListAttachedPermissionIDs(ctx context.Context, roleID domain.ID) ([]domain.ID, error)
	RemovePermission(ctx context.Context, roleID domain.ID, permissionID domain.ID) error

	// User count methods
	// GetUserCountsByRoleIDs returns a map of role ID to active user count for the given tenant
	GetUserCountsByRoleIDs(ctx context.Context, tenantID domain.ID, roleIDs []domain.ID) (map[domain.ID]int, error)
	// GetPermissionCountsByRoleIDs returns a map of role ID to assigned permission count
	GetPermissionCountsByRoleIDs(ctx context.Context, roleIDs []domain.ID) (map[domain.ID]int, error)
}