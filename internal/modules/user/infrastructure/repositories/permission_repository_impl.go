package repositories

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	userDomain "maagi/internal/modules/user/domain"
	usersqlc "maagi/internal/modules/user/infrastructure/sqlc"
	userdb "maagi/internal/modules/user/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedRepos "maagi/internal/shared/repositories"
)

// PermissionRepositoryImpl is the sqlc-on-pgx implementation of the shared
// PermissionRepository. identity.permissions is FORCE row-level security,
// so every query runs inside runInTenantTx (tenant from context) via
// usersqlc.NewQuerier(tx). FindBySlugBypassRLS calls the
// app.find_permission_by_slug SECURITY DEFINER function so global catalog rows
// (tenant_id IS NULL) are visible from inside a tenant context.
type PermissionRepositoryImpl struct {
	pool *pgxpool.Pool
}

// NewPermissionRepository creates a sqlc-on-pgx permission repository.
func NewPermissionRepository(pool *pgxpool.Pool) sharedRepos.PermissionRepository {
	return &PermissionRepositoryImpl{pool: pool}
}

// permissionFromParts builds a domain Permission from the (identical) column set
// shared by every permission query row.
func permissionFromParts(
	id, tenantID pgtype.UUID,
	name, slug string,
	description, category, scope pgtype.Text,
	createdAt, updatedAt pgtype.Timestamptz,
	createdBy, updatedBy pgtype.UUID,
) *userDomain.Permission {
	p := &userDomain.Permission{
		Name:        name,
		Slug:        slug,
		Description: pgTextVal(description),
		Category:    pgTextVal(category),
		Scope:       pgTextVal(scope),
	}
	// Resource/Action are gorm:"-" (not stored); derive them from the slug,
	// replicating the domain's GORM AfterFind hook EXACTLY (role.go:
	// strings.Split(slug, ":"); Resource=parts[0], Action=parts[1]). For scoped
	// 3-segment slugs like "properties:read:own" this yields Action="read" (the
	// scope lives in the separate Scope column) — NOT "read:own". Using SplitN(,2)
	// here diverged from the hook and made the enforced authz path miss scoped
	// grants (caught by the authz_reconciliation parity harness).
	if parts := strings.Split(slug, ":"); len(parts) >= 2 {
		p.Resource = parts[0]
		p.Action = parts[1]
	}
	p.ID = pgUUIDToID(id)
	p.TenantID = pgUUIDToID(tenantID)
	p.CreatedAt = timeFromPg(createdAt)
	p.UpdatedAt = timeFromPg(updatedAt)
	p.CreatedBy = pgUUIDToID(createdBy)
	p.UpdatedBy = pgUUIDToID(updatedBy)
	return p
}

func (r *PermissionRepositoryImpl) createParams(p *userDomain.Permission) userdb.CreatePermissionParams {
	createdAt := p.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	updatedAt := p.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = createdAt
	}
	return userdb.CreatePermissionParams{
		ID:          idToPgUUID(p.ID),
		TenantID:    idOrNull(p.TenantID),
		Name:        p.Name,
		Slug:        p.Slug,
		Description: pgTextPtrEmpty(p.Description),
		Category:    pgTextPtrEmpty(p.Category),
		Scope:       pgText(p.Scope),
		CreatedAt:   pgTimestamptz(createdAt),
		UpdatedAt:   pgTimestamptz(updatedAt),
		CreatedBy:   idOrNull(p.CreatedBy),
		UpdatedBy:   idOrNull(p.UpdatedBy),
	}
}

func (r *PermissionRepositoryImpl) FindByID(ctx context.Context, id domain.ID) (*userDomain.Permission, error) {
	var out *userDomain.Permission
	err := runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetPermissionByID(ctx, idToPgUUID(id))
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			row := rows[0]
			out = permissionFromParts(row.ID, row.TenantID, row.Name, row.Slug, row.Description, row.Category, row.Scope, row.CreatedAt, row.UpdatedAt, row.CreatedBy, row.UpdatedBy)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find permission: %w", err)
	}
	if out == nil {
		return nil, fmt.Errorf("permission not found")
	}
	return out, nil
}

func (r *PermissionRepositoryImpl) FindBySlug(ctx context.Context, slug string) (*userDomain.Permission, error) {
	var out *userDomain.Permission
	err := runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).GetPermissionBySlug(ctx, slug)
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			row := rows[0]
			out = permissionFromParts(row.ID, row.TenantID, row.Name, row.Slug, row.Description, row.Category, row.Scope, row.CreatedAt, row.UpdatedAt, row.CreatedBy, row.UpdatedBy)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find permission: %w", err)
	}
	if out == nil {
		return nil, fmt.Errorf("permission not found")
	}
	return out, nil
}

// FindBySlugBypassRLS reads via the app.find_permission_by_slug SECURITY DEFINER
// function (RETURNS identity.permissions) so the lookup ignores RLS.
func (r *PermissionRepositoryImpl) FindBySlugBypassRLS(ctx context.Context, slug string) (*userDomain.Permission, error) {
	var out *userDomain.Permission
	err := runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).FindPermissionBySlugBypassRLS(ctx, slug)
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			row := rows[0]
			out = permissionFromParts(row.ID, row.TenantID, row.Name, row.Slug, row.Description, row.Category, row.Scope, row.CreatedAt, row.UpdatedAt, row.CreatedBy, row.UpdatedBy)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find permission via bypass: %w", err)
	}
	if out == nil {
		return nil, fmt.Errorf("permission not found")
	}
	return out, nil
}

func (r *PermissionRepositoryImpl) FindByCategory(ctx context.Context, category string) ([]*userDomain.Permission, error) {
	var out []*userDomain.Permission
	err := runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).ListPermissionsByCategory(ctx, pgText(category))
		if e != nil {
			return e
		}
		for _, row := range rows {
			out = append(out, permissionFromParts(row.ID, row.TenantID, row.Name, row.Slug, row.Description, row.Category, row.Scope, row.CreatedAt, row.UpdatedAt, row.CreatedBy, row.UpdatedBy))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find permissions by category: %w", err)
	}
	return out, nil
}

func (r *PermissionRepositoryImpl) Create(ctx context.Context, permission *userDomain.Permission) error {
	params := r.createParams(permission)
	err := runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).CreatePermission(ctx, params)
	})
	if err != nil {
		return fmt.Errorf("failed to create permission: %w", err)
	}
	return nil
}

func (r *PermissionRepositoryImpl) Update(ctx context.Context, permission *userDomain.Permission) error {
	params := userdb.UpdatePermissionParams{
		ID:          idToPgUUID(permission.ID),
		TenantID:    idOrNull(permission.TenantID),
		Name:        permission.Name,
		Slug:        permission.Slug,
		Description: pgTextPtrEmpty(permission.Description),
		Category:    pgTextPtrEmpty(permission.Category),
		Scope:       pgText(permission.Scope),
		UpdatedAt:   pgTimestamptz(time.Now().UTC()),
		UpdatedBy:   idOrNull(permission.UpdatedBy),
	}
	err := runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).UpdatePermission(ctx, params)
	})
	if err != nil {
		return fmt.Errorf("failed to update permission: %w", err)
	}
	return nil
}

func (r *PermissionRepositoryImpl) Delete(ctx context.Context, id domain.ID) error {
	err := runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).DeletePermission(ctx, idToPgUUID(id))
	})
	if err != nil {
		return fmt.Errorf("failed to delete permission: %w", err)
	}
	return nil
}

func (r *PermissionRepositoryImpl) List(ctx context.Context, limit, offset int) ([]*userDomain.Permission, error) {
	var out []*userDomain.Permission
	err := runInTenantTx(ctx, r.pool, database.TenantFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, e := usersqlc.NewQuerier(tx).ListPermissions(ctx, userdb.ListPermissionsParams{Limit: int32(limit), Offset: int32(offset)})
		if e != nil {
			return e
		}
		for _, row := range rows {
			out = append(out, permissionFromParts(row.ID, row.TenantID, row.Name, row.Slug, row.Description, row.Category, row.Scope, row.CreatedAt, row.UpdatedAt, row.CreatedBy, row.UpdatedBy))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list permissions: %w", err)
	}
	return out, nil
}
