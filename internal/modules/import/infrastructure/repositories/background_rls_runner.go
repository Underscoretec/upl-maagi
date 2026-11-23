package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/infrastructure/database"
)

// BackgroundRLSRunner runs a function inside a background, tenant-scoped pgx
// transaction over the RLS-subject pool. It lets the import event handler run async
// job processing under proper tenant isolation without holding a persistence driver
// itself — the driver stays here in infrastructure. Because RunInTenantTx stashes the
// tx in the ctx handed to fn, pgx repositories invoked inside fn enlist in this same
// transaction.
type BackgroundRLSRunner struct {
	pool *pgxpool.Pool
}

// NewBackgroundRLSRunner builds the runner over the RLS-subject pgx pool.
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
