package repositories

import (
	"context"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// UserRepository defines the unified interface for user data access
// This interface merges requirements from both auth and user modules.
// Repository implementations use database.GetDB(ctx, r.db) to automatically
// pick up transactions from context when called within RunInTransaction.
type UserRepository interface {
	// Core CRUD operations
	FindByID(ctx context.Context, id domain.ID) (*userDomain.User, error)
	FindByEmail(ctx context.Context, email domain.Email, tenantID domain.ID) (*userDomain.User, error)
	FindByEmailGlobal(ctx context.Context, email domain.Email) (*userDomain.User, error)
	FindAllByEmail(ctx context.Context, email domain.Email) ([]*userDomain.User, error)
	FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.User, error)
	Create(ctx context.Context, user *userDomain.User) error
	Update(ctx context.Context, user *userDomain.User) error
	Delete(ctx context.Context, id domain.ID) error

	// Query operations
	List(ctx context.Context, limit, offset int) ([]*userDomain.User, error)
	Count(ctx context.Context) (int64, error)
	// CountAgencyStaff counts the tenant's agency-staff seats (agency-category role,
	// excluding the agency owner) for the subscription-plan "users" quota.
	CountAgencyStaff(ctx context.Context, tenantID domain.ID) (int64, error)
	FindActiveUsersByRole(ctx context.Context, roleSlug string) ([]*userDomain.User, error)

	// Batch operations
	FindByIDs(ctx context.Context, ids []domain.ID) ([]*userDomain.User, error)

	// Role association operations (manage user_roles join table directly)
	AddRole(ctx context.Context, user *userDomain.User, role *userDomain.Role) error
	RemoveRoleAssociation(ctx context.Context, user *userDomain.User, role *userDomain.Role) error

	// User activity tracking
	UpdateLastLoginAt(ctx context.Context, userID domain.ID) error
}