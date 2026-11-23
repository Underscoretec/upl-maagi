package database

import (
	"context"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// pgx_unit_of_work.go — the per-request pgx unit of work (Track C — Phase 2).
//
// A PgxUoW is ONE tenant-scoped pgx transaction shared for the life of an HTTP
// request, so migrated (sqlc/pgx) handlers can do request-scoped reads AND
// writes that commit atomically and carry RLS — without GORM. It is the pgx
// counterpart of the per-request lib/pq RLS tx that TenantContextMiddleware
// opens, and it COEXISTS with it during the migration: a request may hold both
// (two separate transactions on two pools) until a given handler is fully on
// pgx. Once GORM is gone, this becomes the single request transaction.
//
// Lazy by design: the tx is opened on the first Tx()/RequestTx() call, so
// requests that never touch pgx open no pgx connection and pay nothing.
// TenantContextMiddleware commits it on a successful response and rolls it back
// on a 5xx/error/panic, mirroring the GORM tx decision.

// beginTenantTx opens a pgx tx and applies the RLS context: SET LOCAL ROLE
// <executionRole> (skipped when empty, matching dev) + tx-local set_config of
// app.current_tenant_id / app.current_user_role. On any setup error it rolls the
// partial tx back so the connection returns clean to the pool. Shared by
// RunInTenantTx and PgxUoW so the RLS-setup posture has a single source of truth.
func beginTenantTx(ctx context.Context, pool *pgxpool.Pool, tenantID, userRole string) (pgx.Tx, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tenant tx: %w", err)
	}
	if executionRole != "" {
		if _, err = tx.Exec(ctx, "SET LOCAL ROLE "+pgx.Identifier{executionRole}.Sanitize()); err != nil {
			_ = tx.Rollback(ctx)
			return nil, fmt.Errorf("SET LOCAL ROLE %s: %w", executionRole, err)
		}
	}
	if _, err = tx.Exec(ctx,
		"SELECT set_config('app.current_tenant_id', $1, true), set_config('app.current_user_role', $2, true)",
		tenantID, userRole,
	); err != nil {
		_ = tx.Rollback(ctx)
		return nil, fmt.Errorf("set tenant GUCs: %w", err)
	}
	return tx, nil
}

// PgxUoW is a lazy, request-scoped pgx unit of work. Safe for concurrent use.
type PgxUoW struct {
	pool     *pgxpool.Pool
	tenantID string
	userRole string

	mu sync.Mutex
	tx pgx.Tx // nil until first use; nil again after commit/rollback
}

// NewPgxUoW builds a not-yet-opened unit of work for a tenant/role.
func NewPgxUoW(pool *pgxpool.Pool, tenantID, userRole string) *PgxUoW {
	return &PgxUoW{pool: pool, tenantID: tenantID, userRole: userRole}
}

// Tx returns the request's tenant-scoped pgx tx, opening it on first use.
// Fail-closed: an empty tenantID or nil pool returns an error (never an unscoped
// tx). Subsequent calls return the same tx.
func (u *PgxUoW) Tx(ctx context.Context) (pgx.Tx, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.tx != nil {
		return u.tx, nil
	}
	if u.pool == nil {
		return nil, fmt.Errorf("PgxUoW: nil pool")
	}
	if u.tenantID == "" {
		return nil, fmt.Errorf("PgxUoW: empty tenantID (refusing to run unscoped)")
	}
	tx, err := beginTenantTx(ctx, u.pool, u.tenantID, u.userRole)
	if err != nil {
		return nil, err
	}
	u.tx = tx
	return tx, nil
}

// Opened reports whether the tx has been opened (and not yet finished).
func (u *PgxUoW) Opened() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.tx != nil
}

// Commit commits the tx if it was opened; a no-op otherwise.
func (u *PgxUoW) Commit(ctx context.Context) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.tx == nil {
		return nil
	}
	tx := u.tx
	u.tx = nil
	return tx.Commit(ctx)
}

// Rollback rolls the tx back if it was opened; a no-op otherwise.
func (u *PgxUoW) Rollback(ctx context.Context) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.tx == nil {
		return nil
	}
	tx := u.tx
	u.tx = nil
	return tx.Rollback(ctx)
}

type pgxUoWKey struct{}

// WithPgxUoW attaches a unit of work to the context.
func WithPgxUoW(ctx context.Context, u *PgxUoW) context.Context {
	return context.WithValue(ctx, pgxUoWKey{}, u)
}

// PgxUoWFromContext returns the request's unit of work, if any.
func PgxUoWFromContext(ctx context.Context) (*PgxUoW, bool) {
	u, ok := ctx.Value(pgxUoWKey{}).(*PgxUoW)
	return u, ok
}

// RequestTx is the handler/repository accessor for the request-scoped tenant pgx
// tx (lazily opened). Use it in migrated read+write handlers instead of a
// per-operation RunInTenantTx when the work should share the request's unit of
// work. Errors when called outside a request that carries a UoW (e.g. background
// jobs — those use RunInTenantTx / RunInBackgroundRLSContext).
func RequestTx(ctx context.Context) (pgx.Tx, error) {
	u, ok := PgxUoWFromContext(ctx)
	if !ok {
		return nil, fmt.Errorf("RequestTx: no pgx unit-of-work in context (request-scoped only)")
	}
	return u.Tx(ctx)
}
