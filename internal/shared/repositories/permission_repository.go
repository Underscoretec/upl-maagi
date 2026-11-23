package repositories

import (
	"context"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// PermissionRepository defines the interface for permission data access
type PermissionRepository interface {
	// Core CRUD operations
	FindByID(ctx context.Context, id domain.ID) (*userDomain.Permission, error)
	FindBySlug(ctx context.Context, slug string) (*userDomain.Permission, error)
	// FindBySlugBypassRLS reads via the app.find_permission_by_slug
	// SECURITY DEFINER function so the lookup ignores tenant RLS. Required by
	// RoleProvisioningHandler — see Bug #461.
	FindBySlugBypassRLS(ctx context.Context, slug string) (*userDomain.Permission, error)
	FindByCategory(ctx context.Context, category string) ([]*userDomain.Permission, error)
	Create(ctx context.Context, permission *userDomain.Permission) error
	Update(ctx context.Context, permission *userDomain.Permission) error
	Delete(ctx context.Context, id domain.ID) error
	List(ctx context.Context, limit, offset int) ([]*userDomain.Permission, error)
}