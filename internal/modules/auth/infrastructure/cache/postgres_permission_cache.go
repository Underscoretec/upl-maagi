package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/auth/application/services"
	authsqlc "maagi/internal/modules/auth/infrastructure/sqlc"
	authdb "maagi/internal/modules/auth/infrastructure/sqlc/gen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PostgresPermissionCache implements PermissionCache using a PostgreSQL UNLOGGED
// table, via sqlc on the superuser pgx pool. The cache is read/written during
// auth-context building (pre-tenant), so all queries run under
// database.RunInSuperTx (bypasses RLS) — matching the retired raw *sql.DB path
// that used the GORM SuperDB connection.
type PostgresPermissionCache struct {
	pool   *pgxpool.Pool
	ttl    time.Duration
	logger domain.Logger
}

// NewPostgresPermissionCache creates a new PostgreSQL-backed permission cache.
func NewPostgresPermissionCache(pool *pgxpool.Pool, ttl time.Duration, logger domain.Logger) *PostgresPermissionCache {
	if ttl <= 0 {
		ttl = 15 * time.Minute
	}
	return &PostgresPermissionCache{
		pool:   pool,
		ttl:    ttl,
		logger: logger,
	}
}

func pgUUIDFromString(s string) (pgtype.UUID, error) {
	id, err := domain.ParseID(s)
	if err != nil {
		return pgtype.UUID{}, err
	}
	return pgtype.UUID{Bytes: id.UUID(), Valid: true}, nil
}

// Get retrieves cached permissions for a user.
func (c *PostgresPermissionCache) Get(ctx context.Context, userID string) (*services.CachedPermissions, error) {
	uid, err := pgUUIDFromString(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to parse user_id: %w", err)
	}

	var out *services.CachedPermissions
	err = database.RunInSuperTx(ctx, c.pool, func(ctx context.Context, tx pgx.Tx) error {
		row, qerr := authsqlc.NewQuerier(tx).GetPermissionCache(ctx, uid)
		if qerr != nil {
			if errors.Is(qerr, pgx.ErrNoRows) {
				return nil // Cache miss
			}
			return fmt.Errorf("failed to get cached permissions: %w", qerr)
		}

		var permissions []services.FlatPermission
		if len(row.Permissions) > 0 {
			if uerr := json.Unmarshal(row.Permissions, &permissions); uerr != nil {
				return fmt.Errorf("failed to unmarshal permissions: %w", uerr)
			}
		}

		out = &services.CachedPermissions{
			UserID:          domain.IDFromUUID(row.UserID.Bytes),
			TenantID:        domain.IDFromUUID(row.TenantID.Bytes),
			Permissions:     permissions,
			UIProfile:       row.UiProfile,
			RoleSlugs:       row.RoleSlugs,
			IsPlatformAdmin: row.IsPlatformAdmin.Valid && row.IsPlatformAdmin.Bool,
			ExpiresAt:       row.ExpiresAt.Time,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Set stores cached permissions for a user.
func (c *PostgresPermissionCache) Set(ctx context.Context, userID, tenantID string, perms *services.CachedPermissions) error {
	uid, err := pgUUIDFromString(userID)
	if err != nil {
		return fmt.Errorf("failed to parse user_id: %w", err)
	}
	tid, err := pgUUIDFromString(tenantID)
	if err != nil {
		return fmt.Errorf("failed to parse tenant_id: %w", err)
	}

	permissionsJSON, err := json.Marshal(perms.Permissions)
	if err != nil {
		return fmt.Errorf("failed to marshal permissions: %w", err)
	}

	expiresAt := time.Now().Add(c.ttl)

	err = database.RunInSuperTx(ctx, c.pool, func(ctx context.Context, tx pgx.Tx) error {
		return authsqlc.NewQuerier(tx).UpsertPermissionCache(ctx, authdb.UpsertPermissionCacheParams{
			UserID:          uid,
			TenantID:        tid,
			Permissions:     permissionsJSON,
			UiProfile:       perms.UIProfile,
			RoleSlugs:       perms.RoleSlugs,
			IsPlatformAdmin: pgtype.Bool{Bool: perms.IsPlatformAdmin, Valid: true},
			ExpiresAt:       pgtype.Timestamp{Time: expiresAt, Valid: true},
		})
	})
	if err != nil {
		return fmt.Errorf("failed to cache permissions: %w", err)
	}

	if c.logger != nil {
		c.logger.Debug("cached permissions for user",
			domain.Field{Key: "user_id", Value: userID},
			domain.Field{Key: "tenant_id", Value: tenantID},
			domain.Field{Key: "expires_at", Value: expiresAt},
		)
	}
	return nil
}

// InvalidateUser removes cached permissions for a specific user.
func (c *PostgresPermissionCache) InvalidateUser(ctx context.Context, userID string) error {
	uid, err := pgUUIDFromString(userID)
	if err != nil {
		return fmt.Errorf("failed to parse user_id: %w", err)
	}
	err = database.RunInSuperTx(ctx, c.pool, func(ctx context.Context, tx pgx.Tx) error {
		return authsqlc.NewQuerier(tx).DeletePermissionCacheByUser(ctx, uid)
	})
	if err != nil {
		return fmt.Errorf("failed to invalidate user cache: %w", err)
	}
	if c.logger != nil {
		c.logger.Debug("invalidated user cache", domain.Field{Key: "user_id", Value: userID})
	}
	return nil
}

// InvalidateTenant removes cached permissions for all users in a tenant.
func (c *PostgresPermissionCache) InvalidateTenant(ctx context.Context, tenantID string) error {
	tid, err := pgUUIDFromString(tenantID)
	if err != nil {
		return fmt.Errorf("failed to parse tenant_id: %w", err)
	}
	err = database.RunInSuperTx(ctx, c.pool, func(ctx context.Context, tx pgx.Tx) error {
		return authsqlc.NewQuerier(tx).DeletePermissionCacheByTenant(ctx, tid)
	})
	if err != nil {
		return fmt.Errorf("failed to invalidate tenant cache: %w", err)
	}
	if c.logger != nil {
		c.logger.Debug("invalidated tenant cache", domain.Field{Key: "tenant_id", Value: tenantID})
	}
	return nil
}

// InvalidateAll removes all cached permissions.
func (c *PostgresPermissionCache) InvalidateAll(ctx context.Context) error {
	err := database.RunInSuperTx(ctx, c.pool, func(ctx context.Context, tx pgx.Tx) error {
		return authsqlc.NewQuerier(tx).DeleteAllPermissionCache(ctx)
	})
	if err != nil {
		return fmt.Errorf("failed to invalidate all cache: %w", err)
	}
	if c.logger != nil {
		c.logger.Info("invalidated all cache entries")
	}
	return nil
}

// CleanupExpired removes all expired cache entries.
func (c *PostgresPermissionCache) CleanupExpired(ctx context.Context) (int64, error) {
	var rowsAffected int64
	err := database.RunInSuperTx(ctx, c.pool, func(ctx context.Context, tx pgx.Tx) error {
		a, qerr := authsqlc.NewQuerier(tx).DeleteExpiredPermissionCache(ctx)
		if qerr != nil {
			return fmt.Errorf("failed to cleanup expired cache: %w", qerr)
		}
		rowsAffected = a
		return nil
	})
	if err != nil {
		return 0, err
	}
	if c.logger != nil && rowsAffected > 0 {
		c.logger.Info("cleaned up expired cache entries", domain.Field{Key: "rows_affected", Value: rowsAffected})
	}
	return rowsAffected, nil
}

// Stats returns cache statistics.
func (c *PostgresPermissionCache) Stats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	err := database.RunInSuperTx(ctx, c.pool, func(ctx context.Context, tx pgx.Tx) error {
		q := authsqlc.NewQuerier(tx)
		total, err := q.CountPermissionCache(ctx)
		if err != nil {
			return fmt.Errorf("failed to get total count: %w", err)
		}
		expired, err := q.CountExpiredPermissionCache(ctx)
		if err != nil {
			return fmt.Errorf("failed to get expired count: %w", err)
		}
		platformAdmin, err := q.CountPlatformAdminPermissionCache(ctx)
		if err != nil {
			return fmt.Errorf("failed to get platform admin count: %w", err)
		}
		stats["total_entries"] = total
		stats["expired_entries"] = expired
		stats["valid_entries"] = total - expired
		stats["platform_admin_entries"] = platformAdmin
		return nil
	})
	if err != nil {
		return nil, err
	}
	return stats, nil
}
