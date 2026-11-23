package interfaces

import (
	"context"

	"maagi/internal/shared/domain"
)

// The types below are the raw result shapes returned by the RLS-bypassing
// SECURITY DEFINER functions the tenant-switching flow relies on. They carry
// gorm column tags so the concrete reader can Scan directly into them; the tags
// are plain struct tags and require no gorm import here. Domain-object assembly
// from these rows stays in the application service.

// TenantSwitchTenantInfo is the minimal tenant record returned by
// tenant.lookup_tenant_by_id.
type TenantSwitchTenantInfo struct {
	ID         domain.ID
	Name       string
	AgencyType string
	Status     string
}

// TenantSwitchUserTenant is a row from identity.find_user_tenant_ids_by_email.
type TenantSwitchUserTenant struct {
	UserID        domain.ID
	TenantID      domain.ID
	PrimaryRoleID *domain.ID
	Status        string
}

// TenantSwitchMembership is a row from identity.find_user_memberships_by_email.
type TenantSwitchMembership struct {
	UserID   domain.ID
	TenantID domain.ID
	RoleID   *domain.ID
	Status   string
}

// TenantSwitchAuthContextRow is a denormalized row from
// identity.find_user_auth_context (one row per role/permission pair).
type TenantSwitchAuthContextRow struct {
	UserID        domain.ID
	TenantID      domain.ID
	Email         string
	FirstName     string
	LastName      string
	Status        string
	PrimaryRoleID *domain.ID
	RoleID        *domain.ID
	RoleName      *string
	RoleSlug      *string
	RoleUIProfile *string
	RoleCategory  *string
	RoleOrgLevel  *int
	PermID        *domain.ID
	PermSlug      *string
	PermCategory  *string
}

// TenantSwitchRolePermissionRow is a row from
// identity.lookup_role_with_permissions (role info repeated, one
// permission per row).
type TenantSwitchRolePermissionRow struct {
	RoleID    domain.ID
	RoleName  string
	RoleSlug  string
	UIProfile string
	Category  string
	OrgLevel  int
	PermSlug  string
}

// TenantSwitchReader performs the RLS-bypassing SECURITY DEFINER lookups the
// tenant-switching flow needs before (or across) tenant context boundaries. The
// concrete implementation (repositories.TenantSwitchReader) owns the persistence
// driver, keeping the application service driver-free.
type TenantSwitchReader interface {
	// LookupTenantByID resolves a tenant via tenant.lookup_tenant_by_id.
	// Returns (nil, nil) when the tenant is not found/inactive.
	LookupTenantByID(ctx context.Context, id domain.ID) (*TenantSwitchTenantInfo, error)
	// FindUserTenantIDsByEmail returns duplicate-user-record tenant rows.
	FindUserTenantIDsByEmail(ctx context.Context, email string) ([]TenantSwitchUserTenant, error)
	// FindUserMembershipsByEmail returns tenant-membership rows (auto-linked/invited).
	FindUserMembershipsByEmail(ctx context.Context, email string) ([]TenantSwitchMembership, error)
	// FindUserAuthContext returns the denormalized auth context (roles+perms) for a user.
	FindUserAuthContext(ctx context.Context, userID domain.ID) ([]TenantSwitchAuthContextRow, error)
	// LookupRoleWithPermissions returns a role and its permissions by role ID.
	LookupRoleWithPermissions(ctx context.Context, roleID domain.ID) ([]TenantSwitchRolePermissionRow, error)
}
