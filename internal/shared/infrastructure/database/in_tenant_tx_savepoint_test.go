package database

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestInTenantTx_EnlistSavepointIsolatesFailure validates the two properties the
// legacy import relies on (see the fk_renter_accounts_engagement / 25P02 fix):
//
//  1. VISIBILITY — a unit-of-work that ENLISTS in a caller's ambient tenant tx
//     sees that tx's not-yet-committed rows (so a child insert's FK to a parent
//     the ambient tx just created resolves).
//  2. ISOLATION  — an enlisted unit-of-work runs in a SAVEPOINT, so a failure
//     inside it rolls back ONLY that sub-unit; the caller's ambient tx stays
//     usable and can keep going (the import's per-record continue-on-error).
//
// Uses ON COMMIT DROP temp tables so it needs no app schema/RLS. Runs against a
// real PostgreSQL (skips if none is reachable), like the sibling SET ROLE tests.
func TestInTenantTx_EnlistSavepointIsolatesFailure(t *testing.T) {
	pool := setupPostgresPool(t)
	ctx := context.Background()
	const tenant = "00000000-0000-0000-0000-0000000000aa" // arbitrary; temp tables have no RLS

	err := RunInTenantTx(ctx, pool, tenant, "", func(ambientCtx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ambientCtx, "CREATE TEMP TABLE _p(id int primary key) ON COMMIT DROP"); err != nil {
			return err
		}
		if _, err := tx.Exec(ambientCtx, "CREATE TEMP TABLE _c(id int, pid int references _p(id)) ON COMMIT DROP"); err != nil {
			return err
		}
		// Parent row — created in the ambient tx, NOT yet committed.
		if _, err := tx.Exec(ambientCtx, "INSERT INTO _p VALUES (1)"); err != nil {
			return err
		}

		// (1) VISIBILITY: an enlisted write sees the ambient tx's uncommitted parent.
		require.NoError(t, InTenantTx(ambientCtx, pool, tenant, "", func(c context.Context, sp pgx.Tx) error {
			_, e := sp.Exec(c, "INSERT INTO _c VALUES (10, 1)")
			return e
		}), "enlisted write must see the ambient tx's uncommitted parent row")

		// (2) ISOLATION: an enlisted write that violates the FK returns an error but
		// must NOT abort the ambient tx (the savepoint rolls back just this unit).
		failErr := InTenantTx(ambientCtx, pool, tenant, "", func(c context.Context, sp pgx.Tx) error {
			_, e := sp.Exec(c, "INSERT INTO _c VALUES (11, 999)") // parent 999 does not exist
			return e
		})
		require.Error(t, failErr, "FK violation must surface as an error")

		// The ambient tx is still usable after the failed enlisted write.
		var n int
		require.NoError(t, tx.QueryRow(ambientCtx, "SELECT count(*) FROM _p").Scan(&n),
			"ambient tx must remain usable after an enlisted failure (no 25P02)")
		assert.Equal(t, 1, n)

		// And a subsequent enlisted write still succeeds in the same ambient tx.
		require.NoError(t, InTenantTx(ambientCtx, pool, tenant, "", func(c context.Context, sp pgx.Tx) error {
			_, e := sp.Exec(c, "INSERT INTO _c VALUES (12, 1)")
			return e
		}), "ambient tx must accept further writes after the isolated failure")

		var childRows int
		require.NoError(t, tx.QueryRow(ambientCtx, "SELECT count(*) FROM _c").Scan(&childRows))
		assert.Equal(t, 2, childRows, "the two valid children commit; the FK-violating one was rolled back")
		return nil
	})
	require.NoError(t, err)
}
