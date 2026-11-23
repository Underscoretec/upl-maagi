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
)

// CrossTenantAccessRepository is the sqlc/pgx implementation over the pilot pool.
// identity.cross_tenant_access is a SYSTEM/cross-tenant table (source is
// always the system tenant; no row-level security), so every query runs inside
// database.RunInSystemTx (platform-admin / tenant-switching context). Timestamps
// are `timestamp without time zone`.
type CrossTenantAccessRepository struct {
	pool *pgxpool.Pool
}

// NewCrossTenantAccessRepository creates a new sqlc-backed cross-tenant access repository.
func NewCrossTenantAccessRepository(pool *pgxpool.Pool) userDomain.CrossTenantAccessRepository {
	return &CrossTenantAccessRepository{pool: pool}
}

func (r *CrossTenantAccessRepository) Create(ctx context.Context, access *userDomain.CrossTenantAccess) error {
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		return usersqlc.NewQuerier(tx).CreateCrossTenantAccess(ctx, crossTenantAccessCreateParams(access))
	})
	if err != nil {
		return fmt.Errorf("failed to create cross-tenant access: %w", err)
	}
	return nil
}

func (r *CrossTenantAccessRepository) Update(ctx context.Context, access *userDomain.CrossTenantAccess) error {
	var affected int64
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).UpdateCrossTenantAccess(ctx, crossTenantAccessUpdateParams(access))
		affected = n
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to update cross-tenant access: %w", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *CrossTenantAccessRepository) FindByID(ctx context.Context, id domain.ID) (*userDomain.CrossTenantAccess, error) {
	return r.findOne(ctx, func(q *userdb.Queries) ([]userdb.IdentityCrossTenantAccess, error) {
		return q.GetCrossTenantAccessByID(ctx, idToPgUUID(id))
	})
}

func (r *CrossTenantAccessRepository) FindByUserAndTarget(ctx context.Context, userID, targetTenantID domain.ID) (*userDomain.CrossTenantAccess, error) {
	return r.findOne(ctx, func(q *userdb.Queries) ([]userdb.IdentityCrossTenantAccess, error) {
		return q.GetActiveCrossTenantAccessByUserTarget(ctx, userdb.GetActiveCrossTenantAccessByUserTargetParams{
			UserID: idToPgUUID(userID), TargetTenantID: idToPgUUID(targetTenantID),
		})
	})
}

func (r *CrossTenantAccessRepository) FindActiveByUser(ctx context.Context, userID domain.ID) ([]*userDomain.CrossTenantAccess, error) {
	return r.findMany(ctx, func(q *userdb.Queries) ([]userdb.IdentityCrossTenantAccess, error) {
		return q.ListActiveCrossTenantAccessByUser(ctx, idToPgUUID(userID))
	})
}

func (r *CrossTenantAccessRepository) FindByTargetTenant(ctx context.Context, targetTenantID domain.ID) ([]*userDomain.CrossTenantAccess, error) {
	return r.findMany(ctx, func(q *userdb.Queries) ([]userdb.IdentityCrossTenantAccess, error) {
		return q.ListCrossTenantAccessByTarget(ctx, idToPgUUID(targetTenantID))
	})
}

func (r *CrossTenantAccessRepository) RevokeExpired(ctx context.Context) (int, error) {
	var affected int64
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).RevokeExpiredCrossTenantAccess(ctx)
		affected = n
		return e
	})
	if err != nil {
		return 0, fmt.Errorf("failed to revoke expired accesses: %w", err)
	}
	return int(affected), nil
}

func (r *CrossTenantAccessRepository) Delete(ctx context.Context, id domain.ID) error {
	var affected int64
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		n, e := usersqlc.NewQuerier(tx).DeleteCrossTenantAccess(ctx, idToPgUUID(id))
		affected = n
		return e
	})
	if err != nil {
		return fmt.Errorf("failed to delete cross-tenant access: %w", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *CrossTenantAccessRepository) findOne(ctx context.Context, fn func(*userdb.Queries) ([]userdb.IdentityCrossTenantAccess, error)) (*userDomain.CrossTenantAccess, error) {
	var out *userDomain.CrossTenantAccess
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(usersqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return nil
		}
		m, e := crossTenantAccessRowToDomain(rows[0])
		if e != nil {
			return e
		}
		out = m
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find cross-tenant access: %w", err)
	}
	if out == nil {
		return nil, domain.ErrNotFound
	}
	return out, nil
}

func (r *CrossTenantAccessRepository) findMany(ctx context.Context, fn func(*userdb.Queries) ([]userdb.IdentityCrossTenantAccess, error)) ([]*userDomain.CrossTenantAccess, error) {
	var out []*userDomain.CrossTenantAccess
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := fn(usersqlc.NewQuerier(tx))
		if e != nil {
			return e
		}
		out = make([]*userDomain.CrossTenantAccess, 0, len(rows))
		for i := range rows {
			m, e := crossTenantAccessRowToDomain(rows[i])
			if e != nil {
				return e
			}
			out = append(out, m)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to find cross-tenant accesses: %w", err)
	}
	return out, nil
}

// --- mappers ----------------------------------------------------------------

func crossTenantAccessRowToDomain(row userdb.IdentityCrossTenantAccess) (*userDomain.CrossTenantAccess, error) {
	a := &userDomain.CrossTenantAccess{
		UserID:         pgUUIDToID(row.UserID),
		SourceTenantID: pgUUIDToID(row.SourceTenantID),
		TargetTenantID: pgUUIDToID(row.TargetTenantID),
		AccessType:     userDomain.CrossTenantAccessType(row.AccessType),
		Permissions:    row.Permissions,
		GrantedBy:      pgUUIDToID(row.GrantedBy),
		GrantedAt:      timeFromTimestamp(row.GrantedAt),
		ExpiresAt:      timePtrFromTimestamp(row.ExpiresAt),
		RevokedAt:      timePtrFromTimestamp(row.RevokedAt),
		RevokedBy:      pgUUIDToIDPtr(row.RevokedBy),
		IsActive:       pgBoolVal(row.IsActive),
	}
	a.ID = pgUUIDToID(row.ID)
	a.CreatedAt = timeFromTimestamp(row.CreatedAt)
	a.UpdatedAt = timeFromTimestamp(row.UpdatedAt)
	if err := unmarshalJSON(row.Metadata, &a.Metadata); err != nil {
		return nil, fmt.Errorf("metadata: %w", err)
	}
	return a, nil
}

func crossTenantAccessCreateParams(a *userDomain.CrossTenantAccess) userdb.CreateCrossTenantAccessParams {
	return userdb.CreateCrossTenantAccessParams{
		ID:             idToPgUUID(a.ID),
		UserID:         idToPgUUID(a.UserID),
		SourceTenantID: idToPgUUID(a.SourceTenantID),
		TargetTenantID: idToPgUUID(a.TargetTenantID),
		AccessType:     string(a.AccessType),
		Permissions:    a.Permissions,
		GrantedBy:      idToPgUUID(a.GrantedBy),
		GrantedAt:      pgTimestamp(a.GrantedAt),
		ExpiresAt:      pgTimestampPtr(a.ExpiresAt),
		RevokedAt:      pgTimestampPtr(a.RevokedAt),
		RevokedBy:      idPtrToPgUUID(a.RevokedBy),
		IsActive:       pgBool(a.IsActive),
		Metadata:       crossTenantMetadata(a),
		CreatedAt:      pgTimestamp(a.CreatedAt),
		UpdatedAt:      pgTimestamp(a.UpdatedAt),
	}
}

func crossTenantAccessUpdateParams(a *userDomain.CrossTenantAccess) userdb.UpdateCrossTenantAccessParams {
	return userdb.UpdateCrossTenantAccessParams{
		ID:             idToPgUUID(a.ID),
		UserID:         idToPgUUID(a.UserID),
		SourceTenantID: idToPgUUID(a.SourceTenantID),
		TargetTenantID: idToPgUUID(a.TargetTenantID),
		AccessType:     string(a.AccessType),
		Permissions:    a.Permissions,
		GrantedBy:      idToPgUUID(a.GrantedBy),
		GrantedAt:      pgTimestamp(a.GrantedAt),
		ExpiresAt:      pgTimestampPtr(a.ExpiresAt),
		RevokedAt:      pgTimestampPtr(a.RevokedAt),
		RevokedBy:      idPtrToPgUUID(a.RevokedBy),
		IsActive:       pgBool(a.IsActive),
		Metadata:       crossTenantMetadata(a),
		UpdatedAt:      pgTimestamp(a.UpdatedAt),
	}
}

// crossTenantMetadata marshals the domain JSONMap (nil ⇒ NULL bytes handled by
// the caller/DB default).
func crossTenantMetadata(a *userDomain.CrossTenantAccess) []byte {
	b, err := marshalJSON(a.Metadata)
	if err != nil {
		return nil
	}
	return b
}
