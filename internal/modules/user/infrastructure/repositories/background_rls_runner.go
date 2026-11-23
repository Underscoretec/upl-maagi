package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/infrastructure/database"
)

// BackgroundRLSRunner runs a function inside a background, tenant-scoped pgx
// transaction, using the RLS-fenced pilot pool. It lets application-layer event
// handlers run background work (e.g. role provisioning) under proper tenant
// isolation without holding a persistence driver themselves — the driver stays
// here in infrastructure. Because RunInTenantTx stashes the tx in the ctx handed
// to fn, pgx repositories invoked inside fn enlist in this same transaction.
type BackgroundRLSRunner struct {
	pool *pgxpool.Pool
}

// NewBackgroundRLSRunner builds the runner over the RLS-fenced pilot pool.
func NewBackgroundRLSRunner(pool *pgxpool.Pool) *BackgroundRLSRunner {
	return &BackgroundRLSRunner{pool: pool}
}

// RunInBackgroundRLS runs fn within a tenant-scoped transaction for tenantID
// (SET LOCAL ROLE + tenant GUC); fn receives a context already scoped to that
// transaction.
func (r *BackgroundRLSRunner) RunInBackgroundRLS(ctx context.Context, tenantID string, fn func(ctx context.Context) error) error {
	return database.RunInTenantTx(ctx, r.pool, tenantID, database.UserRoleFromContext(ctx),
		func(rlsCtx context.Context, _ pgx.Tx) error {
			return fn(rlsCtx)
		})
}
