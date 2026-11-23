package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/config"
)

// pgx_pilot_pool.go — the dedicated, RLS-fenced pgx pool for the sqlc financial
// pilot (Track C), modelled on jobs.NewRiverPool.
//
// Like River's pool, this is a SEPARATE pgxpool over the same database as the
// app's lib/pq + GORM pool. It exists because sqlc's generated queriers speak
// pgx, and the request's lib/pq *sql.Tx cannot be handed to a pgx querier. The
// pool is "fenced": every tenant query on it MUST go through RunInTenantTx /
// RunInSystemTx (which apply SET LOCAL ROLE + the tenant GUCs). A query issued
// on this pool OUTSIDE those helpers has no role assumed and no tenant context —
// prod's NOINHERIT login role + FORCE-RLS tables reject it (permission denied or
// zero rows). The Phase-0 spike test proves exactly this.
//
// Do NOT repoint GORM's pool at this. Do NOT run raw tenant queries on it.

// pilotPoolMaxConns caps the pilot pool. The prod box is small (4 vCPU / 8 GB)
// and this pool coexists with the 100-conn app pool and River's 4-conn pool, so
// keep it tight until real pilot traffic justifies more.
const pilotPoolMaxConns = 5

// NewPilotPgxPool opens the dedicated pgx pool for the sqlc financial pilot. dsn
// is the same database the app uses — pass the resolved app/runtime DSN
// (config.GetAppDatabaseDSN()) so the pool connects as the RLS-subject app login
// role, exactly like the app pool.
//
// The optional provider is the Vault dynamic-credential provider
// (config.GetDynamicDBProvider()); when supplied and non-nil, every new connection
// re-resolves the current Vault credential and connections are given a bounded
// lifetime so a rotated credential is adopted without a restart. It is variadic so
// existing static-credential callers (dev/tests, the migration DSN) need no change;
// omitting it (or passing nil) is a no-op.
func NewPilotPgxPool(ctx context.Context, dsn string, provider ...*config.DynamicDBCredentialProvider) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse pilot pool dsn: %w", err)
	}
	cfg.MaxConns = pilotPoolMaxConns
	var p *config.DynamicDBCredentialProvider
	if len(provider) > 0 {
		p = provider[0]
	}
	ApplyDynamicDBCredentials(cfg, p)

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open pilot pool: %w", err)
	}
	return pool, nil
}

// TODO(sqlc-pilot wiring): when the first financial repository is cut over to
// sqlc, construct one NewPilotPgxPool at startup (mirror the River wiring at
// cmd/api/bootstrap/modules/recurring_invoice_wiring.go, which calls
// jobs.NewRiverPool with app.Config.GetAppDatabaseDSN()) and Close() it in
// Application.Shutdown BEFORE the app DB is closed. It is intentionally NOT wired
// yet: with no runtime caller, an eagerly-opened pool would only consume part of
// the connection budget for nothing. The spike test constructs its own pool.
