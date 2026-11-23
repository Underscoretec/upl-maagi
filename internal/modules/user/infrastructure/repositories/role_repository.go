package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	userDomain "maagi/internal/modules/user/domain"
	usersqlc "maagi/internal/modules/user/infrastructure/sqlc"
	userdb "maagi/internal/modules/user/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedRepos "maagi/internal/shared/repositories"
)

// RoleRepositoryImpl implements the shared RoleRepository interface on sqlc/pgx
// over the pilot pool. identity.roles is FORCE row-level security, so
// tenant reads/writes run inside runInTenantTx (database.InTenantTx: enlist in
// the caller's tx if present, else open a fresh tenant-scoped tx). The
// role<->permission M2M lives in identity.role_permissions; a role's
// permissions are loaded per-role via ListPermissionsByRoleID (Preload parity),
// and effective/global-inclusive permissions via the app.list_role_permissions
// SECURITY DEFINER function (ListRolePermissionsBypassRLS).
type RoleRepositoryImpl struct {
	pool *pgxpool.Pool
	// bypass selects the RLS-bypass wiring used by the AUTH module (GORM-exit
	// Phase 2). When true, runRead runs on the superuser pool via
	// database.RunInSuperTx (no SET ROLE, no tenant GUC → bypasses RLS like the
	// retired GORM SuperDB), so tenant-less reads — the Casbin catalog List at
	// startup, FindByName for global/system roles — see every row. Default (false)
	// is the RLS-subject user-module behavior over the pilot pool — unchanged.
	bypass bool
}

// NewRoleRepository creates a new sqlc-backed role repository (RLS-subject).
func NewRoleRepository(pool *pgxpool.Pool) sharedRepos.RoleRepository {
	return &RoleRepositoryImpl{pool: pool}
}

// NewSuperRoleRepository returns a role repository bound to the SUPERUSER pool
// that bypasses RLS (see RoleRepositoryImpl.bypass). Used by the auth module —
// notably the tenant-less Casbin catalog load, which must see all roles.
func NewSuperRoleRepository(pool *pgxpool.Pool) sharedRepos.RoleRepository {
	return &RoleRepositoryImpl{pool: pool, bypass: true}
}

// runRead runs fn tenant-scoped when a tenant is available (services), else in a
// system tx (the tenant-less Casbin-catalog / system path). This mirrors the
// retired GORM path, which read through whatever ambient connection the caller
// held (RLS-scoped app connection for services, RLS-bypassing super/system
// connection for the authz catalog loader).
func (r *RoleRepositoryImpl) runRead(ctx context.Context, tenant string, fn func(context.Context, pgx.Tx) error) error {
	if r.bypass {
		return database.RunInSuperTx(ctx, r.pool, fn)
	}
	if tenant == "" {
		return database.RunInSystemTx(ctx, r.pool, fn)
	}
	return runInTenantTx(ctx, r.pool, tenant, fn)
}

// writeTenant picks the tenant for a write: the aggregate's own tenant when set
// (falls back to the ambient ctx tenant for global/system roles). When a tx is
// already in ctx, InTenantTx enlists and ignores this value.
func writeTenant(ctx context.Context, role *userDomain.Role) string {
	if role != nil && !role.TenantID.IsEmpty() {
		return role.TenantID.String()
	}
	return database.TenantFromContext(ctx)
}

// loadPermissions loads a role's directly-attached permissions (M2M Preload parity).
func loadPermissions(ctx context.Context, q *userdb.Queries, roleID domain.ID) ([]userDomain.Permission, error) {
	rows, err := q.ListPermissionsByRoleID(ctx, idToPgUUID(roleID))
	if err != nil {
		return nil, err
	}
	perms := make([]userDomain.Permission, 0, len(rows))
	for _, row := range rows {
		perms = append(perms, *permissionFromParts(row.ID, row.TenantID, row.Name, row.Slug, row.Description, row.Category, row.Scope, row.CreatedAt, row.UpdatedAt, row.CreatedBy, row.UpdatedBy))
	}
	return perms, nil
}

// roleWithPermissions maps a role row to a domain Role and loads its permissions.
func roleWithPermissions(ctx context.Context, q *userdb.Queries, row userdb.IdentityRole) (*userDomain.Role, error) {
	role, err := roleRowToDomain(row)
	if err != nil {
		return nil, err
	}
	perms, err := loadPermissions(ctx, q, role.ID)
	if err != nil {
		return nil, err
	}
	role.Permissions = perms
	return role, nil
}

func (r *RoleRepositoryImpl) findOne(ctx context.Context, tenant string, fn func(*userdb.Queries) ([]userdb.IdentityRole, error)) (*userDomain.Role, error) {
	var out *userDomain.Role
	err := r.runRead(ctx, tenant, func(ctx context.Context, tx pgx.Tx) error {
		q := usersqlc.NewQuerier(tx)
		rows, e := fn(q)
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return nil
		}
		role, e := roleWithPermissions(ctx, q, rows[0])
		if e != nil {
			return e
		}
		out = role
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find role: %w", err)
	}
	if out == nil {
		return nil, fmt.Errorf("role not found")
	}
	return out, nil
}

func (r *RoleRepositoryImpl) findMany(ctx context.Context, tenant string, fn func(*userdb.Queries) ([]userdb.IdentityRole, error)) ([]*userDomain.Role, error) {
	var out []*userDomain.Role
	err := r.runRead(ctx, tenant, func(ctx context.Context, tx pgx.Tx) error {
		q := usersqlc.NewQuerier(tx)
		rows, e := fn(q)
		if e != nil {
			return e
		}
		out = make([]*userDomain.Role, 0, len(rows))
		for i := range rows {
			role, e := roleWithPermissions(ctx, q, rows[i])
			if e != nil {
				return e
			}
			out = append(out, role)
		}
		return nil
	})
	return out, err
}

func (r *RoleRepositoryImpl) FindByID(ctx context.Context, id domain.ID) (*userDomain.Role, error) {
	return r.findOne(ctx, database.TenantFromContext(ctx), func(q *userdb.Queries) ([]userdb.IdentityRole, error) {
		return q.GetRoleByID(ctx, idToPgUUID(id))
	})
}

func (r *RoleRepositoryImpl) FindByName(ctx context.Context, name string) (*userDomain.Role, error) {
	return r.findOne(ctx, database.TenantFromContext(ctx), func(q *userdb.Queries) ([]userdb.IdentityRole, error) {
		return q.GetRoleByName(ctx, name)
	})
}

func (r *RoleRepositoryImpl) FindBySlug(ctx context.Context, tenantID domain.ID, slug string) (*userDomain.Role, error) {
	return r.findOne(ctx, tenantID.String(), func(q *userdb.Queries) ([]userdb.IdentityRole, error) {
		return q.GetRoleBySlugTenant(ctx, userdb.GetRoleBySlugTenantParams{Slug: slug, TenantID: idToPgUUID(tenantID)})
	})
}

func (r *RoleRepositoryImpl) FindByTenantID(ctx context.Context, tenantID domain.ID) ([]*userDomain.Role, error) {
	return r.findMany(ctx, tenantID.String(), func(q *userdb.Queries) ([]userdb.IdentityRole, error) {
		return q.ListRolesByTenant(ctx, idToPgUUID(tenantID))
	})
}

func (r *RoleRepositoryImpl) FindByCategory(ctx context.Context, tenantID domain.ID, category string) ([]*userDomain.Role, error) {
	return r.findMany(ctx, tenantID.String(), func(q *userdb.Queries) ([]userdb.IdentityRole, error) {
		return q.ListRolesByCategory(ctx, userdb.ListRolesByCategoryParams{TenantID: idToPgUUID(tenantID), Category: pgText(category)})
	})
}

func (r *RoleRepositoryImpl) FindGlobalRoles(ctx context.Context) ([]*userDomain.Role, error) {
	return r.findMany(ctx, database.TenantFromContext(ctx), func(q *userdb.Queries) ([]userdb.IdentityRole, error) {
		return q.ListGlobalRoles(ctx)
	})
}

func (r *RoleRepositoryImpl) FindSystemRoles(ctx context.Context) ([]*userDomain.Role, error) {
	return r.findMany(ctx, database.TenantFromContext(ctx), func(q *userdb.Queries) ([]userdb.IdentityRole, error) {
		return q.ListSystemRoles(ctx)
	})
}

func (r *RoleRepositoryImpl) List(ctx context.Context, limit, offset int) ([]*userDomain.Role, error) {
	return r.findMany(ctx, database.TenantFromContext(ctx), func(q *userdb.Queries) ([]userdb.IdentityRole, error) {
		return q.ListRoles(ctx, userdb.ListRolesParams{Limit: int32(limit), Offset: int32(offset)})
	})
}

func (r *RoleRepositoryImpl) Create(ctx context.Context, role *userDomain.Role) error {
	return r.runRead(ctx, writeTenant(ctx, role), func(ctx context.Context, tx pgx.Tx) error {
		params, e := roleCreateParams(role)
		if e != nil {
			return e
		}
		return usersqlc.NewQuerier(tx).CreateRole(ctx, params)
	})
}

func (r *RoleRepositoryImpl) Update(ctx context.Context, role *userDomain.Role) error {
	return r.runRead(ctx, writeTenant(ctx, role), func(ctx context.Context, tx pgx.Tx) error {
		params, e := roleUpdateParams(role)
		if e != nil {
			return e
		}
		_, e = usersqlc.NewQuerier(tx).UpdateRole(ctx, params)
		return e
	})
}

func (r *RoleRepositoryImpl) Delete(ctx context.Context, id domain.ID) error {
	return r.runRead(ctx, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		_, e := usersqlc.NewQuerier(tx).DeleteRole(ctx, idToPgUUID(id))
		return e
	})
}

// CountCustomRoles returns the number of user-added custom roles (is_custom) for the tenant, for the
// subscription-plan custom_roles quota (S4.5). Template-provisioned roles (is_custom=false) are excluded.
func (r *RoleRepositoryImpl) CountCustomRoles(ctx context.Context, tenantID domain.ID) (int64, error) {
	var n int64
	err := r.runRead(ctx, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		v, e := usersqlc.NewQuerier(tx).CountCustomRolesByTenant(ctx, idToPgUUID(tenantID))
		n = v
		return e
	})
	return n, err
}

// AssignPermission attaches a permission to a role via a direct join insert,
// bypassing GORM's many2many parent-upsert (Bug #461).
func (r *RoleRepositoryImpl) AssignPermission(ctx context.Context, roleID domain.ID, permission userDomain.Permission) error {
	return r.AttachPermissionByID(ctx, roleID, permission.ID)
}

// AttachPermissionByID inserts a role_permissions row directly (see Bug #461).
func (r *RoleRepositoryImpl) AttachPermissionByID(ctx context.Context, roleID, permissionID domain.ID) error {
	err := r.runRead(ctx, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).AttachPermissionToRole(ctx, userdb.AttachPermissionToRoleParams{
			RoleID:       idToPgUUID(roleID),
			PermissionID: idToPgUUID(permissionID),
		})
	})
	if err != nil {
		return fmt.Errorf("failed to attach permission %s to role %s: %w", permissionID, roleID, err)
	}
	return nil
}

// ListAttachedPermissionIDs returns the permission IDs attached to a role.
func (r *RoleRepositoryImpl) ListAttachedPermissionIDs(ctx context.Context, roleID domain.ID) ([]domain.ID, error) {
	var ids []domain.ID
	err := r.runRead(ctx, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).ListAttachedPermissionIDs(ctx, idToPgUUID(roleID))
		if e != nil {
			return e
		}
		ids = make([]domain.ID, 0, len(rows))
		for _, u := range rows {
			ids = append(ids, pgUUIDToID(u))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list attached permissions for role %s: %w", roleID, err)
	}
	return ids, nil
}

func (r *RoleRepositoryImpl) RemovePermission(ctx context.Context, roleID domain.ID, permissionID domain.ID) error {
	err := r.runRead(ctx, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		_, e := usersqlc.NewQuerier(tx).DeleteRolePermission(ctx, userdb.DeleteRolePermissionParams{
			RoleID:       idToPgUUID(roleID),
			PermissionID: idToPgUUID(permissionID),
		})
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to remove permission from role: %w", err)
	}
	return nil
}

// ListRolePermissionsBypassRLS reads a role's effective permissions (incl. those
// from parent roles and global catalog rows) via the app.list_role_permissions
// SECURITY DEFINER function, which bypasses RLS.
func (r *RoleRepositoryImpl) ListRolePermissionsBypassRLS(ctx context.Context, roleID domain.ID) ([]userDomain.Permission, error) {
	var perms []userDomain.Permission
	// SECURITY DEFINER bypass — no tenant context required (called from the
	// tenant-less Casbin loader at startup as well as tenant-scoped services), so
	// run in a system tx rather than a tenant-scoped one. In bypass mode (auth's
	// super pool) use RunInSuperTx: the pool's login role may not be grantable to
	// app_user, and the SECURITY DEFINER function bypasses RLS regardless.
	run := database.RunInSystemTx
	if r.bypass {
		run = database.RunInSuperTx
	}
	err := run(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).ListRolePermissionsBypass(ctx, idToPgUUID(roleID))
		if e != nil {
			return e
		}
		perms = make([]userDomain.Permission, 0, len(rows))
		for _, row := range rows {
			perms = append(perms, *permissionFromParts(row.ID, row.TenantID, row.Name, row.Slug, row.Description, row.Category, row.Scope, row.CreatedAt, row.UpdatedAt, row.CreatedBy, row.UpdatedBy))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list role permissions via bypass: %w", err)
	}
	return perms, nil
}

// GetEffectivePermissions returns a role's permission slugs, merged with those
// inherited from parent roles (recursive).
func (r *RoleRepositoryImpl) GetEffectivePermissions(ctx context.Context, roleID domain.ID) ([]string, error) {
	role, err := r.FindByID(ctx, roleID)
	if err != nil {
		return nil, err
	}

	permissionSet := make(map[string]bool)
	for _, permission := range role.Permissions {
		permissionSet[permission.Slug] = true
	}

	if role.ParentRoleID != nil {
		parentPermissions, err := r.GetEffectivePermissions(ctx, *role.ParentRoleID)
		if err != nil {
			return nil, fmt.Errorf("failed to get parent role permissions: %w", err)
		}
		for _, perm := range parentPermissions {
			permissionSet[perm] = true
		}
	}

	permissions := make([]string, 0, len(permissionSet))
	for perm := range permissionSet {
		permissions = append(permissions, perm)
	}
	return permissions, nil
}

// GetUserCountsByRoleIDs returns a map of role ID to active user count for the tenant.
func (r *RoleRepositoryImpl) GetUserCountsByRoleIDs(ctx context.Context, tenantID domain.ID, roleIDs []domain.ID) (map[domain.ID]int, error) {
	countMap := make(map[domain.ID]int)
	if len(roleIDs) == 0 {
		return countMap, nil
	}
	err := r.runRead(ctx, tenantID.String(), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).CountUsersByRoleIDs(ctx, userdb.CountUsersByRoleIDsParams{
			Column1:  idsToPgUUIDs(roleIDs),
			TenantID: idToPgUUID(tenantID),
		})
		if e != nil {
			return e
		}
		for _, row := range rows {
			countMap[pgUUIDToID(row.RoleID)] = int(row.UserCount)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get user counts by role IDs: %w", err)
	}
	return countMap, nil
}

// GetPermissionCountsByRoleIDs returns a map of role ID to attached-permission count.
func (r *RoleRepositoryImpl) GetPermissionCountsByRoleIDs(ctx context.Context, roleIDs []domain.ID) (map[domain.ID]int, error) {
	countMap := make(map[domain.ID]int)
	if len(roleIDs) == 0 {
		return countMap, nil
	}
	err := r.runRead(ctx, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).CountPermissionsByRoleIDs(ctx, idsToPgUUIDs(roleIDs))
		if e != nil {
			return e
		}
		for _, row := range rows {
			countMap[pgUUIDToID(row.RoleID)] = int(row.PermissionCount)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get permission counts by role IDs: %w", err)
	}
	return countMap, nil
}

// --- mappers ----------------------------------------------------------------

func roleRowToDomain(row userdb.IdentityRole) (*userDomain.Role, error) {
	role := &userDomain.Role{
		Name:              row.Name,
		Slug:              row.Slug,
		Description:       pgTextVal(row.Description),
		IsSystem:          pgBoolVal(row.IsSystemRole),
		IsCustom:          row.IsCustom,
		Category:          pgTextVal(row.Category),
		UIProfile:         pgTextVal(row.UiProfile),
		OrganizationLevel: pgInt4Val(row.OrganizationLevel),
		ParentRoleID:      pgUUIDToIDPtr(row.ParentRoleID),
		Department:        pgTextVal(row.Department),
		Permissions:       make([]userDomain.Permission, 0),
	}
	role.ID = pgUUIDToID(row.ID)
	role.TenantID = pgUUIDToID(row.TenantID)
	role.Version = pgInt4Val(row.Version)
	role.CreatedAt = timeFromPg(row.CreatedAt)
	role.UpdatedAt = timeFromPg(row.UpdatedAt)
	role.CreatedBy = pgUUIDToID(row.CreatedBy)
	role.UpdatedBy = pgUUIDToID(row.UpdatedBy)
	if err := unmarshalJSON(row.Metadata, &role.Metadata); err != nil {
		return nil, fmt.Errorf("metadata: %w", err)
	}
	return role, nil
}

func roleCreateParams(role *userDomain.Role) (userdb.CreateRoleParams, error) {
	metadata, err := marshalJSON(role.Metadata)
	if err != nil {
		return userdb.CreateRoleParams{}, fmt.Errorf("metadata: %w", err)
	}
	return userdb.CreateRoleParams{
		ID:                idToPgUUID(role.ID),
		TenantID:          idOrNull(role.TenantID),
		Name:              role.Name,
		Slug:              role.Slug,
		Description:       pgTextPtrEmpty(role.Description),
		IsSystemRole:      pgBool(role.IsSystem),
		Version:           pgInt4(role.Version),
		CreatedAt:         pgTimestamptz(role.CreatedAt),
		UpdatedAt:         pgTimestamptz(role.UpdatedAt),
		CreatedBy:         idOrNull(role.CreatedBy),
		UpdatedBy:         idOrNull(role.UpdatedBy),
		Category:          pgTextPtrEmpty(role.Category),
		UiProfile:         pgTextPtrEmpty(role.UIProfile),
		OrganizationLevel: pgInt4(role.OrganizationLevel),
		ParentRoleID:      idPtrToPgUUID(role.ParentRoleID),
		Department:        pgTextPtrEmpty(role.Department),
		Metadata:          metadata,
		IsCustom:          role.IsCustom,
	}, nil
}

func roleUpdateParams(role *userDomain.Role) (userdb.UpdateRoleParams, error) {
	metadata, err := marshalJSON(role.Metadata)
	if err != nil {
		return userdb.UpdateRoleParams{}, fmt.Errorf("metadata: %w", err)
	}
	return userdb.UpdateRoleParams{
		ID:                idToPgUUID(role.ID),
		Name:              role.Name,
		Slug:              role.Slug,
		Description:       pgTextPtrEmpty(role.Description),
		IsSystemRole:      pgBool(role.IsSystem),
		Version:           pgInt4(role.Version),
		UpdatedAt:         pgTimestamptz(role.UpdatedAt),
		UpdatedBy:         idOrNull(role.UpdatedBy),
		Category:          pgTextPtrEmpty(role.Category),
		UiProfile:         pgTextPtrEmpty(role.UIProfile),
		OrganizationLevel: pgInt4(role.OrganizationLevel),
		ParentRoleID:      idPtrToPgUUID(role.ParentRoleID),
		Department:        pgTextPtrEmpty(role.Department),
		Metadata:          metadata,
	}, nil
}
