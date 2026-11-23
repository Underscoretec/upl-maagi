package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PgxTxManager is the pgx-backed implementation of the persistence.TxManager
// port (interface declared in internal/shared/application/persistence). It runs
// each unit-of-work on a dedicated RLS-fenced pool via RunInTenantTx, which
// applies the SET LOCAL ROLE + tenant GUCs and stashes the tx in the ctx handed
// to fn — so ctx-only repositories enlist automatically.
//
// It deliberately satisfies persistence.TxManager structurally rather than by
// importing it, keeping this infrastructure package free of an application
// import cycle. Bootstrap wires it: `var _ persistence.TxManager = txMgr`.
type PgxTxManager struct {
	pool *pgxpool.Pool
	// role is the SET LOCAL ROLE applied to each tx; empty means "no role
	// change" (the connection's default), matching most current callers.
	role string
}

// NewPgxTxManager builds a TxManager over the given RLS-fenced pool.
func NewPgxTxManager(pool *pgxpool.Pool) *PgxTxManager {
	return &PgxTxManager{pool: pool}
}

// WithRole sets the SET LOCAL ROLE applied to every transaction (e.g. a
// dedicated app role for third-party/NOINHERIT Vault credentials).
func (m *PgxTxManager) WithRole(role string) *PgxTxManager {
	m.role = role
	return m
}

// WithinTenantTx implements persistence.TxManager. fn receives a ctx that
// already carries the open transaction (see WithPgxTx); the explicit pgx.Tx is
// intentionally not exposed to fn.
//
// Uses InTenantTx (enlist-or-open), not RunInTenantTx (always-open): when called
// inside a caller's ambient tenant tx (e.g. the legacy import's whole-job tx),
// the unit-of-work ENLISTS — in a savepoint — so it both sees the caller's
// not-yet-committed writes (fixing the import's fk_renter_accounts_engagement
// 23503, where a renter-account insert in a fresh disconnected tx couldn't see
// the engagement/owner the ambient tx had created) AND stays failure-isolated (a
// failed optional write rolls back its savepoint, not the whole job). With no
// ambient tx (the HTTP request path), it opens+commits a fresh tenant tx exactly
// as before.
func (m *PgxTxManager) WithinTenantTx(ctx context.Context, tenantID string, fn func(ctx context.Context) error) error {
	return InTenantTx(ctx, m.pool, tenantID, m.role, func(txCtx context.Context, _ pgx.Tx) error {
		return fn(txCtx)
	})
}
