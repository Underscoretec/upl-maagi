package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RoleAppUser is the value written to the app.current_user_role GUC for
// application/background units of work that carry no request-scoped user role
// (e.g. NATS event handlers). RLS policies read it via app.current_user_role().
// It is NOT the Postgres role assumed by SET LOCAL ROLE — that comes from the
// package-level executionRole (see SetExecutionRole).
const RoleAppUser = "app_user"

// pgx_tenant_context.go — the pgx/v5 equivalents of the GORM RLS helpers in
// tenant_context.go, for the sqlc financial pilot (Track C).
//
// These run tenant/system work on the dedicated, RLS-fenced pgx pool (see
// pgx_pilot_pool.go) rather than the app's lib/pq + GORM pool. They mirror the
// existing contract EXACTLY:
//   - the SAME package-level `executionRole` (configured once via
//     SetExecutionRole from DB_EXECUTION_ROLE) — there is no second source, and
//   - the SAME GUC keys `app.current_tenant_id` / `app.current_user_role` that
//     every RLS policy reads through app.current_tenant() / app.current_user_role().
//
// The one deliberate difference from RunInBackgroundRLSContext: role assumption
// uses `SET LOCAL ROLE` (transaction-scoped), not `SET ROLE`. pgxpool hands the
// connection back to the pool at tx end, so a non-LOCAL SET ROLE would leak the
// assumed role onto the next borrower of that connection. SET LOCAL ROLE resets
// automatically when the tx commits or rolls back.

// RunInTenantTx runs fn inside a pgx transaction bound to a tenant's RLS
// context: SET LOCAL ROLE <executionRole> (skipped when executionRole is empty,
// matching the GORM helper's dev behaviour), then set_config of
// app.current_tenant_id and app.current_user_role (tx-local). It commits on a
// nil error from fn and rolls back otherwise.
//
// FAIL CLOSED: an empty tenantID returns an error. This helper never runs an
// unscoped tenant query — that is the whole point of routing tenant reads/writes
// through it. Cross-tenant/system work must use RunInSystemTx instead.
func RunInTenantTx(
	ctx context.Context,
	pool *pgxpool.Pool,
	tenantID string,
	userRole string,
	fn func(ctx context.Context, tx pgx.Tx) error,
) (err error) {
	if pool == nil {
		return fmt.Errorf("RunInTenantTx: nil pool")
	}
	if tenantID == "" {
		return fmt.Errorf("RunInTenantTx: empty tenantID (refusing to run unscoped)")
	}

	// Shared RLS-setup posture (SET LOCAL ROLE + tenant GUCs) — see beginTenantTx.
	tx, err := beginTenantTx(ctx, pool, tenantID, userRole)
	if err != nil {
		return err
	}
	// Rollback is a no-op once the tx has been committed, so this is safe to
	// defer unconditionally and also covers panics.
	defer func() { _ = tx.Rollback(ctx) }()

	// Stash the tx in the ctx handed to fn so ctx-only repositories enlist in
	// this unit-of-work automatically (see pgx_tx_context.go). fn still receives
	// the explicit tx for existing *OnTx call sites during the migration.
	if err = fn(WithPgxTx(ctx, tx), tx); err != nil {
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tenant tx: %w", err)
	}
	return nil
}

// RunInSystemTx runs fn inside a pgx transaction with SET LOCAL ROLE only and NO
// tenant GUC. Use it for cross-tenant/system reads that rely on SECURITY DEFINER
// lookup functions or on tables without tenant-scoped RLS. Because no
// app.current_tenant_id is set, tenant-scoped RLS policies see NULL and return
// no rows — the same posture as the GORM RunInSystemContext.
func RunInSystemTx(
	ctx context.Context,
	pool *pgxpool.Pool,
	fn func(ctx context.Context, tx pgx.Tx) error,
) (err error) {
	if pool == nil {
		return fmt.Errorf("RunInSystemTx: nil pool")
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin system tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if executionRole != "" {
		if _, err = tx.Exec(ctx, "SET LOCAL ROLE "+pgx.Identifier{executionRole}.Sanitize()); err != nil {
			return fmt.Errorf("SET LOCAL ROLE %s: %w", executionRole, err)
		}
	}

	// Stash the tx in the ctx handed to fn so ctx-only repositories enlist in
	// this unit-of-work automatically (see pgx_tx_context.go). fn still receives
	// the explicit tx for existing *OnTx call sites during the migration.
	if err = fn(WithPgxTx(ctx, tx), tx); err != nil {
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit system tx: %w", err)
	}
	return nil
}

// RunInSuperTx runs fn inside a pgx transaction that issues NEITHER SET ROLE NOR
// any tenant GUC. It is the pgx equivalent of the GORM SuperDB connection: the
// pool it runs on (SuperPgxPool) connects with the migration/superuser
// credentials, and because this helper never assumes app_user, the transaction
// bypasses RLS entirely — exactly as SuperDB does today.
//
// Use it ONLY for the auth-owned repos whose lookups happen before any tenant or
// auth context exists (login, session creation, password reset, magic links,
// passkeys, authorization audit). It MUST be given the superuser pool; running
// it on the RLS-fenced app pool would still be RLS-subject and defeat the point.
//
// Deliberately distinct from RunInSystemTx: that helper honours the package-level
// executionRole (SET LOCAL ROLE app_user in prod), which re-enables RLS and would
// make these tenant-less lookups return zero rows.
func RunInSuperTx(
	ctx context.Context,
	pool *pgxpool.Pool,
	fn func(ctx context.Context, tx pgx.Tx) error,
) (err error) {
	if pool == nil {
		return fmt.Errorf("RunInSuperTx: nil pool")
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin super tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Stash the tx in the ctx handed to fn so ctx-only repositories enlist in
	// this unit-of-work automatically (see pgx_tx_context.go). fn still receives
	// the explicit tx for existing *OnTx call sites during the migration.
	if err = fn(WithPgxTx(ctx, tx), tx); err != nil {
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit super tx: %w", err)
	}
	return nil
}
