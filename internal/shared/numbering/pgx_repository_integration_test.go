//go:build integration

// Testcontainer integration test for the pgx-backed numbering path (Track C
// C-writes increment 1). Spins up postgres:17-alpine, runs the full embedded
// Goose stack, then exercises PgxRepository on a pgx.Tx obtained via
// database.RunInTenantTx — the same tx a future issuer unit-of-work will use.
//
// Proves the three properties that justify same-tx reservation:
//   - gap-free + unique under sequential AND concurrent load,
//   - a rolled-back tx does NOT advance the committed counter,
//   - the pool-backed path and the tx-bound path generate byte-identical numbers
//     through the shared, pure TemplateGenerator.
//
// Run: go test -tags integration ./internal/shared/numbering/ -run Integration
package numbering

import (
	"context"
	"database/sql"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
	sharedb "maagi/internal/shared/infrastructure/database"
)

// setupNumberingPgxDB returns a database/sql handle (for seeding FK rows) and a
// fenced pgx pool (the pilot pool) over a fresh, already-migrated database cloned
// from the package template (see TestMain) — no per-test container start or
// migration replay.
func setupNumberingPgxDB(t *testing.T) (*sql.DB, *pgxpool.Pool) {
	t.Helper()
	id := testbed.CloneMigrated(t)

	pool, err := sharedb.NewPilotPgxPool(context.Background(), id.DSN)
	require.NoError(t, err, "open pilot pgx pool")
	t.Cleanup(pool.Close)

	return id.SQL, pool
}

// saveDefaultScheme persists the default scheme for docType under tenantID via the
// pool-backed PgxPoolRepository so both legs read an identical, confirmed scheme.
func saveDefaultScheme(t *testing.T, pool *pgxpool.Pool, tenantID domain.ID, docType DocumentType) *NumberingScheme {
	t.Helper()
	s := DefaultScheme(docType)
	s.TenantID = tenantID
	s.CreatedBy = tenantID
	require.NoError(t, NewPgxPoolRepository(pool).SaveScheme(context.Background(), s))
	return s
}

func TestNumberingPgx_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test (testcontainer)")
	}
	ctx := context.Background()
	gdb, pool := setupNumberingPgxDB(t)

	const userRole = "agency_admin"

	t.Run("gap-free + monotonic (sequential, single tx)", func(t *testing.T) {
		tenantID := domain.NewID()
		seedOrg(t, gdb, tenantID)

		var got []int64
		err := sharedb.RunInTenantTx(ctx, pool, tenantID.String(), userRole,
			func(ctx context.Context, tx pgx.Tx) error {
				repo := NewPgxRepository(tx)
				for i := 0; i < 5; i++ {
					v, e := repo.NextSequenceValue(ctx, tenantID, DocumentTypeStatement, "2026")
					if e != nil {
						return e
					}
					got = append(got, v)
				}
				return nil
			})
		require.NoError(t, err)
		assert.Equal(t, []int64{1, 2, 3, 4, 5}, got, "strictly increasing, no gaps/dupes")

		// A different scope starts fresh.
		var other int64
		require.NoError(t, sharedb.RunInTenantTx(ctx, pool, tenantID.String(), userRole,
			func(ctx context.Context, tx pgx.Tx) error {
				v, e := NewPgxRepository(tx).NextSequenceValue(ctx, tenantID, DocumentTypeStatement, "2027")
				other = v
				return e
			}))
		assert.Equal(t, int64(1), other)
	})

	t.Run("gap-free + unique under concurrency (one tx per goroutine)", func(t *testing.T) {
		tenantID := domain.NewID()
		seedOrg(t, gdb, tenantID)

		const n = 25
		var (
			mu   sync.Mutex
			seen = make(map[int64]int, n)
			wg   sync.WaitGroup
		)
		errs := make(chan error, n)
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				e := sharedb.RunInTenantTx(ctx, pool, tenantID.String(), userRole,
					func(ctx context.Context, tx pgx.Tx) error {
						v, err := NewPgxRepository(tx).NextSequenceValue(ctx, tenantID, DocumentTypeStatement, "2026")
						if err != nil {
							return err
						}
						mu.Lock()
						seen[v]++
						mu.Unlock()
						return nil
					})
				if e != nil {
					errs <- e
				}
			}()
		}
		wg.Wait()
		close(errs)
		for e := range errs {
			require.NoError(t, e)
		}

		// Exactly {1..n}, each once: no gaps, no dupes.
		require.Len(t, seen, n, "every reserved value distinct")
		for v := int64(1); v <= n; v++ {
			assert.Equalf(t, 1, seen[v], "value %d reserved exactly once", v)
		}
	})

	t.Run("rollback releases the reservation (counter does not advance)", func(t *testing.T) {
		tenantID := domain.NewID()
		seedOrg(t, gdb, tenantID)

		reserve := func(rollback bool) int64 {
			var v int64
			errSentinel := assertErr("force rollback")
			err := sharedb.RunInTenantTx(ctx, pool, tenantID.String(), userRole,
				func(ctx context.Context, tx pgx.Tx) error {
					got, e := NewPgxRepository(tx).NextSequenceValue(ctx, tenantID, DocumentTypeStatement, "2026")
					if e != nil {
						return e
					}
					v = got
					if rollback {
						return errSentinel
					}
					return nil
				})
			if rollback {
				require.ErrorIs(t, err, errSentinel)
			} else {
				require.NoError(t, err)
			}
			return v
		}

		// Commit → 1 (committed baseline).
		assert.Equal(t, int64(1), reserve(false))
		// Reserve → 2 inside a tx that rolls back: the UPSERT is undone.
		assert.Equal(t, int64(2), reserve(true))
		// Next committed reservation gets 2 again — the rollback released it, so
		// the committed counter never advanced past 1. This is the whole reason
		// the numbering reservation must live in the caller's tx.
		assert.Equal(t, int64(2), reserve(false))
	})

	t.Run("pool vs tx parity through the shared TemplateGenerator", func(t *testing.T) {
		// Two fresh tenants, identical default scheme, identical starting counter:
		// the k-th generated number must be byte-identical across the pool-backed
		// and tx-bound pgx repos.
		tenantGorm := domain.NewID()
		tenantPgx := domain.NewID()
		seedOrg(t, gdb, tenantGorm)
		seedOrg(t, gdb, tenantPgx)
		schemePool := saveDefaultScheme(t, pool, tenantGorm, DocumentTypeStatement)
		schemePgx := saveDefaultScheme(t, pool, tenantPgx, DocumentTypeStatement)

		tokens := map[string]string{"RENTER_CODE": "R-00042"}

		// pool leg: generate 3 numbers via the shared generator on the pool-backed repo
		// (PgxPoolRepository, which opens its own tenant tx per call).
		poolGen := NewTemplateGenerator(NewPgxPoolRepository(pool))
		var poolNums []string
		for i := 0; i < 3; i++ {
			num, err := poolGen.Generate(ctx, schemePool, tenantGorm, tokens)
			require.NoError(t, err)
			poolNums = append(poolNums, num)
		}

		// tx leg: same shared generator, tx-bound repo, inside one RunInTenantTx.
		var pgxNums []string
		require.NoError(t, sharedb.RunInTenantTx(ctx, pool, tenantPgx.String(), userRole,
			func(ctx context.Context, tx pgx.Tx) error {
				pgxGen := NewTemplateGenerator(NewPgxRepository(tx))
				for i := 0; i < 3; i++ {
					num, err := pgxGen.Generate(ctx, schemePgx, tenantPgx, tokens)
					if err != nil {
						return err
					}
					pgxNums = append(pgxNums, num)
				}
				return nil
			}))

		assert.Equal(t, poolNums, pgxNums, "identical scheme + starting counter → identical numbers")
		// And the sequence is actually rendered (not a stripped/empty token).
		assert.Contains(t, poolNums[0], "R-00042")
		assert.Contains(t, poolNums[0], "0001")
	})

	t.Run("GetActiveScheme parity (tx repo reads what the pool repo wrote)", func(t *testing.T) {
		tenantID := domain.NewID()
		seedOrg(t, gdb, tenantID)
		want := saveDefaultScheme(t, pool, tenantID, DocumentTypeInvoice)

		var got *NumberingScheme
		require.NoError(t, sharedb.RunInTenantTx(ctx, pool, tenantID.String(), userRole,
			func(ctx context.Context, tx pgx.Tx) error {
				s, e := NewPgxRepository(tx).GetActiveScheme(ctx, tenantID, DocumentTypeInvoice)
				got = s
				return e
			}))
		require.NotNil(t, got)
		assert.Equal(t, want.Template, got.Template)
		assert.Equal(t, want.Prefix, got.Prefix)
		assert.Equal(t, want.SeqResetMode, got.SeqResetMode)
		assert.Equal(t, want.SeqPadding, got.SeqPadding)
		assert.Equal(t, tenantID, got.TenantID)
		assert.Equal(t, DocumentTypeInvoice, got.DocumentType)
		assert.Nil(t, got.ReplacedAt, "active scheme has no replaced_at")

		// No scheme for an unconfigured doc type → (nil, nil).
		var none *NumberingScheme
		require.NoError(t, sharedb.RunInTenantTx(ctx, pool, tenantID.String(), userRole,
			func(ctx context.Context, tx pgx.Tx) error {
				s, e := NewPgxRepository(tx).GetActiveScheme(ctx, tenantID, DocumentType("receipt"))
				none = s
				return e
			}))
		assert.Nil(t, none, "unconfigured doc type falls back to DefaultScheme in the caller")
	})
}

// assertErr is a tiny error type so the rollback subtest can assert the tx failed
// for the reason it forced (and not some incidental DB error).
type assertErr string

func (e assertErr) Error() string { return string(e) }
