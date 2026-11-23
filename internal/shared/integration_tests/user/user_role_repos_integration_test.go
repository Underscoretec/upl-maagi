//go:build integration

// Package user — behavioral suite for the sqlc/pgx user + role repositories
// (RoleRepositoryImpl, UserRepositoryImpl) migrated off GORM. roles/users are
// ENABLE + FORCE ROW LEVEL SECURITY; the suite runs under app_user so RLS is
// enforced. Exercises the role<->permission M2M, nested user->roles->permissions
// hydration, the app.list_role_permissions bypass, and the cross-tenant
// FindByEmailGlobal/FindAllByEmail path (find_user_tenant_ids_by_email SECURITY
// DEFINER). Shared harness helpers live in user_leaf_repos_integration_test.go.
package user

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	userDomain "maagi/internal/modules/user/domain"
	repos "maagi/internal/modules/user/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

func newTestRole(tenant shared.ID, name, slug string) *userDomain.Role {
	r, _ := userDomain.NewRole(name, "desc", tenant)
	r.Slug = slug
	r.Category = "agency"
	r.UIProfile = "agency_dashboard"
	r.OrganizationLevel = 3
	return r
}

func newTestPermission(tenant shared.ID, slug string) *userDomain.Permission {
	p := &userDomain.Permission{Name: "Perm " + slug, Slug: slug, Category: "property_management", Scope: "tenant"}
	p.ID = shared.NewID()
	p.TenantID = tenant
	p.CreatedBy = shared.NewID()
	p.UpdatedBy = shared.NewID()
	return p
}

// TestRoleRepository_CreateFindWithPermissions_AndBypass covers role CRUD, the
// M2M permission attach + Preload-parity load, and the SECURITY DEFINER bypass.
func TestRoleRepository_CreateFindWithPermissions_AndBypass(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ctx := ctxFor(f.tenA)

	roleRepo := repos.NewRoleRepository(f.pool)
	permRepo := repos.NewPermissionRepository(f.pool)

	perm := newTestPermission(f.tenA, "property:create")
	require.NoError(t, permRepo.Create(ctx, perm))

	role := newTestRole(f.tenA, "Agency Manager", "agency_manager")
	require.NoError(t, roleRepo.Create(ctx, role))
	require.NoError(t, roleRepo.AttachPermissionByID(ctx, role.ID, perm.ID))

	got, err := roleRepo.FindByID(ctx, role.ID)
	require.NoError(t, err)
	assert.Equal(t, "Agency Manager", got.Name)
	assert.Equal(t, "agency_manager", got.Slug)
	assert.Equal(t, f.tenA, got.TenantID)
	require.Len(t, got.Permissions, 1, "role should have its attached permission (M2M Preload parity)")
	assert.Equal(t, "property:create", got.Permissions[0].Slug)
	assert.Equal(t, "property", got.Permissions[0].Resource, "Resource derived from slug")
	assert.Equal(t, "create", got.Permissions[0].Action, "Action derived from slug")

	// SECURITY DEFINER bypass returns the same permission set (system tx path).
	bypass, err := roleRepo.ListRolePermissionsBypassRLS(ctx, role.ID)
	require.NoError(t, err)
	require.Len(t, bypass, 1)
	assert.Equal(t, "property:create", bypass[0].Slug)

	ids, err := roleRepo.ListAttachedPermissionIDs(ctx, role.ID)
	require.NoError(t, err)
	require.Len(t, ids, 1)
	assert.Equal(t, perm.ID, ids[0])

	// Counts.
	pc, err := roleRepo.GetPermissionCountsByRoleIDs(ctx, []shared.ID{role.ID})
	require.NoError(t, err)
	assert.Equal(t, 1, pc[role.ID])
}

// TestUserRepository_CreateFindByID_NestedRoles covers user create + AddRole and
// the nested user->roles->permissions hydration on FindByID.
func TestUserRepository_CreateFindByID_NestedRoles(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ctx := ctxFor(f.tenA)

	roleRepo := repos.NewRoleRepository(f.pool)
	permRepo := repos.NewPermissionRepository(f.pool)
	userRepo := repos.NewUserRepository(f.pool)

	perm := newTestPermission(f.tenA, "lease:read")
	require.NoError(t, permRepo.Create(ctx, perm))
	role := newTestRole(f.tenA, "Renter", "renter")
	require.NoError(t, roleRepo.Create(ctx, role))
	require.NoError(t, roleRepo.AttachPermissionByID(ctx, role.ID, perm.ID))

	email, err := shared.NewEmail("nested@test.local")
	require.NoError(t, err)
	user, err := userDomain.NewUser(email, "password123", "Nes", "Ted", f.tenA)
	require.NoError(t, err)
	require.NoError(t, userRepo.Create(ctx, user))
	require.NoError(t, userRepo.AddRole(ctx, user, role))

	got, err := userRepo.FindByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, "nested@test.local", got.Email.String())
	assert.Equal(t, "Nes", got.FirstName)
	require.Len(t, got.Roles, 1, "user should have its assigned role")
	assert.Equal(t, "renter", got.Roles[0].Slug)
	require.Len(t, got.Roles[0].Permissions, 1, "role's permissions hydrated (Roles.Permissions)")
	assert.Equal(t, "lease:read", got.Roles[0].Permissions[0].Slug)

	// Remove the association and confirm.
	require.NoError(t, userRepo.RemoveRoleAssociation(ctx, user, role))
	got2, err := userRepo.FindByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Len(t, got2.Roles, 0)
}

// TestUserRepository_FindByEmailGlobal_CrossTenant verifies the pre-tenant-context
// login lookup via the find_user_tenant_ids_by_email SECURITY DEFINER function:
// with NO tenant in ctx, the user is still resolved (cross-tenant) and fetched.
func TestUserRepository_FindByEmailGlobal_CrossTenant(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	userRepo := repos.NewUserRepository(f.pool)

	email, err := shared.NewEmail("global@test.local")
	require.NoError(t, err)
	user, err := userDomain.NewUser(email, "password123", "Glo", "Bal", f.tenA)
	require.NoError(t, err)
	require.NoError(t, userRepo.Create(ctxFor(f.tenA), user))

	// No tenant in ctx — mimics the pre-login global lookup.
	got, err := userRepo.FindByEmailGlobal(context.Background(), email)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, user.ID, got.ID)
	assert.Equal(t, f.tenA, got.TenantID)

	all, err := userRepo.FindAllByEmail(context.Background(), email)
	require.NoError(t, err)
	require.Len(t, all, 1)
	assert.Equal(t, user.ID, all[0].ID)
}
