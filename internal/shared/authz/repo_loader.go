package authz

import (
	"context"
	"fmt"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/repositories"
)

// RepoCatalogLoader is the production-path CatalogLoader: it reads the LIVE
// role->permission catalog through the existing shared RoleRepository, using
// ListRolePermissionsBypassRLS — which calls the SECURITY DEFINER function
// app.list_role_permissions. That function walks parent_role_id with
// WITH RECURSIVE, so the permission sets it returns are already FLATTENED over
// the role hierarchy (Phase 0 requirement) and include system-scoped global
// permissions that tenant RLS would otherwise hide.
//
// No new pgx pool and no new SQL are introduced — this reuses the existing
// system-context DB path. The caller MUST pass a context already in system
// context (e.g. via database.RunInSystemContext) and supply the roles to load
// (typically Repo.FindSystemRoles + Repo.FindByTenantID per tenant).
type RepoCatalogLoader struct {
	Repo  repositories.RoleRepository
	Roles []*userDomain.Role
}

// Load turns each supplied role into a flattened RolePolicy. Because
// app.list_role_permissions already resolves inheritance, ParentSlug is left
// empty (no additional Casbin g line is needed for correctness).
func (l *RepoCatalogLoader) Load() ([]RolePolicy, error) {
	if l.Repo == nil {
		return nil, fmt.Errorf("authz: RepoCatalogLoader requires a RoleRepository")
	}
	ctx := context.Background()

	out := make([]RolePolicy, 0, len(l.Roles))
	for _, role := range l.Roles {
		if role == nil {
			continue
		}
		perms, err := l.Repo.ListRolePermissionsBypassRLS(ctx, role.GetID())
		if err != nil {
			return nil, fmt.Errorf("authz: load permissions for role %q: %w", role.Slug, err)
		}
		slugs := make([]string, 0, len(perms))
		for _, p := range perms {
			if p.Slug != "" {
				slugs = append(slugs, p.Slug)
			}
		}
		out = append(out, RolePolicy{
			RoleSlug:        role.Slug,
			Domain:          domainForRole(role),
			PermissionSlugs: slugs,
		})
	}
	return out, nil
}

// domainForRole maps a role to its Casbin domain: system/global roles live in
// GlobalDomain ("*"); tenant roles use their tenant UUID.
func domainForRole(role *userDomain.Role) string {
	if role.IsSystem || role.Category == "system" || role.TenantID.String() == domain.SystemTenantID {
		return GlobalDomain
	}
	if role.TenantID.IsEmpty() {
		return GlobalDomain
	}
	return role.TenantID.String()
}
