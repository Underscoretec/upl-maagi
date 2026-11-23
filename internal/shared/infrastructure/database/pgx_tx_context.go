package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// pgx_tx_context.go — the pgx counterpart of transaction_context.go's
// context-carried GORM transaction (WithTx / TxFromContext / GetDB).
//
// The whole point is to keep the persistence driver OUT of application-service
// and repository *signatures*. Instead of threading a concrete `pgx.Tx` through
// every writer method (`FooOnTx(ctx, tx pgx.Tx, ...)`), the active transaction
// travels in the context. A repository asks the context for the executor to use
// and never mentions pgx.Tx in its interface:
//
//	func (r *FooRepository) Save(ctx context.Context, foo *Foo) error {
//	    q := foodb.New(database.PgxExecutorFromContext(ctx, r.pool)) // tx if in one, else pool
//	    return q.SaveFoo(ctx, ...)
//	}
//
// database.RunInTenantTx / RunInSystemTx stash the tx they open into the ctx they
// pass to fn, so any ctx-only repository invoked inside the unit-of-work
// automatically enlists in the same transaction.

// pgxTxContextKey is a private key type to avoid context collisions (mirrors
// txContextKey used for the GORM side).
type pgxTxContextKey struct{}

// PgxExecutor is the query surface shared by *pgxpool.Pool and pgx.Tx. It is
// intentionally identical to each module's sqlc-generated DBTX interface, so a
// value of this type can be handed straight to <module>db.New(...). This lets a
// repository resolve "tx-or-pool" without importing the driver into its own
// public API.
type PgxExecutor interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

// WithPgxTx returns a copy of ctx carrying the given pgx transaction.
func WithPgxTx(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, pgxTxContextKey{}, tx)
}

// PgxTxFromContext returns the pgx transaction carried by ctx, or nil if none.
func PgxTxFromContext(ctx context.Context) pgx.Tx {
	tx, _ := ctx.Value(pgxTxContextKey{}).(pgx.Tx)
	return tx
}

// PgxExecutorFromContext returns the transaction carried by ctx if present,
// otherwise the supplied pool. This is the pgx analogue of GetDB: a ctx-only
// repository calls it to obtain the executor for its sqlc queries, enlisting in
// the caller's unit-of-work transparently.
func PgxExecutorFromContext(ctx context.Context, pool *pgxpool.Pool) PgxExecutor {
	if tx := PgxTxFromContext(ctx); tx != nil {
		return tx
	}
	return pool
}

// InTenantTx is the primitive a ctx-aware repository write uses so it BOTH
// stands alone AND composes into a caller's unit-of-work:
//   - if ctx already carries a transaction (i.e. the call is inside a
//     TxManager.WithinTenantTx / RunInTenantTx), fn runs on that tx and enlists
//     in it — the caller commits/rolls back;
//   - otherwise a fresh tenant-scoped tx is opened (RLS GUCs applied) just for fn.
//
// A repository method is made ctx-aware simply by swapping its standalone
// `RunInTenantTx(ctx, pool, tenant, role, fn)` for
// `InTenantTx(ctx, pool, tenant, role, fn)`. No driver type leaks into the
// repository's public signature.
func InTenantTx(
	ctx context.Context,
	pool *pgxpool.Pool,
	tenantID string,
	userRole string,
	fn func(ctx context.Context, tx pgx.Tx) error,
) error {
	if tx := PgxTxFromContext(ctx); tx != nil {
		// Enlisting in a caller's ambient tx: run fn inside a SAVEPOINT (pgx nested
		// tx) so a failure here rolls back ONLY this sub-unit-of-work, not the
		// caller's whole transaction. Without this, one failed write (e.g. an
		// optional property-tax-account insert that an RLS policy rejects) aborts
		// the entire ambient tx (SQLSTATE 25P02), which breaks callers that handle
		// per-item errors and keep going — notably the legacy import, which runs
		// the whole job in one ambient tx and must continue past a bad record while
		// still letting each record's writes see each other (owner→engagement→
		// renter_account FK chain). The savepoint inherits the ambient tx's role +
		// tenant GUCs, so no re-scoping is needed.
		sp, err := tx.Begin(ctx)
		if err != nil {
			return err
		}
		if err := fn(WithPgxTx(ctx, sp), sp); err != nil {
			_ = sp.Rollback(ctx) // ROLLBACK TO SAVEPOINT — ambient tx stays usable
			return err
		}
		return sp.Commit(ctx) // RELEASE SAVEPOINT
	}
	return RunInTenantTx(ctx, pool, tenantID, userRole, fn)
}
