// Package jobs wires the invoice-first rolling generator onto River
// (github.com/riverqueue/river) — the in-process, Postgres-backed job queue
// chosen for IF-5a (no sidecar; fits the prod envelope; no dependency on the
// gated Temporal stack).
//
// The app runs on lib/pq + GORM; River requires pgx, so River gets its OWN
// dedicated pgx pool over the same database. That pool is used ONLY for
// job-queue mechanics — every tenant business write the workers perform stays
// on the GORM/app pool under RLS (RunInBackgroundRLSContext), never this pool.
//
// The River schema is owned by the Goose migration 20260817031729_river_schema
// (vendored), so River does not migrate at runtime.
package jobs

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"maagi/internal/shared/config"
	"maagi/internal/shared/infrastructure/database"
)

// RiverSchema is the dedicated Postgres schema that holds River's job-queue
// tables (moved out of public by the ..._move_river_tables_to_jobs_schema
// migration). It is passed to River via river.Config.Schema so River qualifies
// every query with it; the value MUST match the schema the migration targets.
const RiverSchema = "jobs"

// riverPoolMaxConns caps River's dedicated pool. Job-queue load is light and
// the prod box is small (4 vCPU / 8 GB), so keep River from competing with the
// app pool for the connection budget.
const riverPoolMaxConns = 4

// NewRiverPool opens the dedicated pgx pool River uses for its job-queue
// mechanics. dsn is the same database the app uses (the caller passes the
// resolved app/runtime DSN).
func NewRiverPool(ctx context.Context, dsn string, provider *config.DynamicDBCredentialProvider) (*pgxpool.Pool, error) {
	return newRiverPoolSized(ctx, dsn, provider, riverPoolMaxConns)
}

func newRiverPoolSized(ctx context.Context, dsn string, provider *config.DynamicDBCredentialProvider, maxConns int32) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse river pool dsn: %w", err)
	}
	cfg.MaxConns = maxConns

	// Prod runs on Vault dynamic DB credentials with a ~1h lease. Without
	// per-connection credential refresh this dedicated pool captured the startup
	// credential forever and every new connection failed auth once the lease
	// expired (River's `producer: Error fetching jobs`, incident 2026-09-27).
	// ApplyDynamicDBCredentials adds a BeforeConnect that re-resolves the current
	// credential + bounds MaxConnLifetime; no-op when provider is nil (dev/static).
	database.ApplyDynamicDBCredentials(cfg, provider)

	// Prod runs on NOINHERIT Vault creds: the DSN login role is a MEMBER of the
	// runtime role (app_user) but does NOT inherit its privileges, and River
	// (third-party) never issues SET ROLE — so its own queries hit "permission
	// denied for table river_queue" even though 20260817214615 granted the
	// river_* tables to app_user. Assume the runtime role on every pooled
	// connection. This pool is DEDICATED to River and every borrower wants the
	// same role, so a session-level SET ROLE (AfterConnect) is safe here —
	// unlike the app's shared pool, which must use tx-scoped SET LOCAL ROLE to
	// avoid leaking an assumed role to the next borrower (see pgx_tenant_context).
	// Empty role (dev without DB_EXECUTION_ROLE) → no-op: the DSN role keeps its
	// own privileges (dev connects as a superuser that already has them).
	if role := database.GetExecutionRole(); role != "" {
		assumeRole := "SET ROLE " + pgx.Identifier{role}.Sanitize()
		cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
			if _, err := conn.Exec(ctx, assumeRole); err != nil {
				return fmt.Errorf("river pool assume role %s: %w", role, err)
			}
			return nil
		}
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open river pool: %w", err)
	}
	return pool, nil
}

// RiverRuntime owns River's client plus its dedicated pool and exposes a
// Start/Stop lifecycle the financial module wires into app startup/shutdown.
type RiverRuntime struct {
	client *river.Client[pgx.Tx]
	pool   *pgxpool.Pool
	logger *slog.Logger
}

// NewRiverRuntime builds the River client over the given pool. cfg supplies the
// Workers, Queues, and PeriodicJobs (the sweeper). An empty Queues map yields
// an insert-only client. A nil logger is tolerated (River supplies a default).
func NewRiverRuntime(pool *pgxpool.Pool, cfg *river.Config, logger *slog.Logger) (*RiverRuntime, error) {
	if pool == nil {
		return nil, fmt.Errorf("river runtime: nil pool")
	}
	if cfg == nil {
		cfg = &river.Config{}
	}
	if cfg.Logger == nil && logger != nil {
		cfg.Logger = logger
	}
	client, err := river.NewClient(riverpgxv5.New(pool), cfg)
	if err != nil {
		return nil, fmt.Errorf("new river client: %w", err)
	}
	return &RiverRuntime{client: client, pool: pool, logger: logger}, nil
}

// Client exposes the underlying River client for job insertion and tests.
func (r *RiverRuntime) Client() *river.Client[pgx.Tx] { return r.client }

// Start begins River's fetch/work loops.
func (r *RiverRuntime) Start(ctx context.Context) error {
	if r == nil || r.client == nil {
		return nil
	}
	return r.client.Start(ctx)
}

// Stop gracefully drains in-flight jobs, then closes the dedicated pool. Wire
// this into Application.Shutdown BEFORE the app DB is closed.
func (r *RiverRuntime) Stop(ctx context.Context) error {
	if r == nil {
		return nil
	}
	if r.client != nil {
		if err := r.client.Stop(ctx); err != nil {
			return fmt.Errorf("stop river client: %w", err)
		}
	}
	if r.pool != nil {
		r.pool.Close()
	}
	return nil
}
