package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	entitlementdb "maagi/internal/shared/infrastructure/sqlc/entitlement/gen"
)

// PostgresEntitlementStore implements services.EntitlementStore over the RLS-fenced
// pilot pool. All queries are sqlc-generated (entitlementdb) and bound only to a
// RunInTenantTx tx, so app.current_tenant() + RLS scope every row.
type PostgresEntitlementStore struct {
	pool *pgxpool.Pool
}

// NewPostgresEntitlementStore constructs the store over the pilot pgx pool.
func NewPostgresEntitlementStore(pool *pgxpool.Pool) *PostgresEntitlementStore {
	return &PostgresEntitlementStore{pool: pool}
}

func (s *PostgresEntitlementStore) withQuerier(ctx context.Context, tenantID domain.ID, fn func(ctx context.Context, q *entitlementdb.Queries) error) error {
	if s == nil || s.pool == nil {
		return fmt.Errorf("entitlement store: nil pool")
	}
	return database.RunInTenantTx(ctx, s.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return fn(ctx, entitlementdb.New(tx))
		})
}

func (s *PostgresEntitlementStore) ModuleEnabled(ctx context.Context, tenantID domain.ID, moduleCode string) (bool, error) {
	var enabled bool
	err := s.withQuerier(ctx, tenantID, func(ctx context.Context, q *entitlementdb.Queries) error {
		v, e := q.ModuleEnabled(ctx, moduleCode)
		enabled = v
		return e
	})
	return enabled, err
}

func (s *PostgresEntitlementStore) QuotaLimit(ctx context.Context, tenantID domain.ID, quotaKey string) (*int64, error) {
	var limit *int64
	err := s.withQuerier(ctx, tenantID, func(ctx context.Context, q *entitlementdb.Queries) error {
		v, e := q.GetQuotaLimit(ctx, quotaKey)
		switch {
		case e == nil:
			if v.Valid {
				l := v.Int64
				limit = &l
			} // NULL limit -> unlimited (limit stays nil)
			return nil
		case errors.Is(e, pgx.ErrNoRows):
			return nil // no cap configured -> unlimited
		default:
			return e
		}
	})
	if err != nil {
		return nil, err
	}
	return limit, nil
}

func (s *PostgresEntitlementStore) ReserveStorage(ctx context.Context, tenantID domain.ID, n int64) (bool, error) {
	reserved := false
	err := s.withQuerier(ctx, tenantID, func(ctx context.Context, q *entitlementdb.Queries) error {
		if e := q.EnsureStorageUsageRow(ctx); e != nil {
			return fmt.Errorf("ensure storage usage row: %w", e)
		}
		rows, e := q.ReserveStorage(ctx, n)
		if e != nil {
			return fmt.Errorf("reserve storage: %w", e)
		}
		reserved = rows > 0
		return nil
	})
	return reserved, err
}

func (s *PostgresEntitlementStore) ReleaseStorage(ctx context.Context, tenantID domain.ID, n int64) error {
	return s.withQuerier(ctx, tenantID, func(ctx context.Context, q *entitlementdb.Queries) error {
		return q.ReleaseStorage(ctx, n)
	})
}

func (s *PostgresEntitlementStore) ReconcileStorage(ctx context.Context, tenantID domain.ID) error {
	return s.withQuerier(ctx, tenantID, func(ctx context.Context, q *entitlementdb.Queries) error {
		if e := q.EnsureStorageUsageRow(ctx); e != nil {
			return fmt.Errorf("ensure storage usage row: %w", e)
		}
		return q.ReconcileStorageUsage(ctx)
	})
}

func (s *PostgresEntitlementStore) StorageUsed(ctx context.Context, tenantID domain.ID) (int64, error) {
	var used int64
	err := s.withQuerier(ctx, tenantID, func(ctx context.Context, q *entitlementdb.Queries) error {
		u, e := q.GetStorageUsed(ctx)
		used = u
		return e
	})
	return used, err
}
