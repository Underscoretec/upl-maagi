//go:build integration

// Vendor account pgx-writer tests (Bundle 5a-5 — ADDITIVE: no caller flipped,
// no behavior change; these prove the new *OnTx primitives are correct in
// isolation, ahead of any ledger-flip wiring).
//
// (1) Standalone<->OnTx parity: CreateOnTx/UpdateOnTx must write EXACTLY the
//
//	same columns as the existing standalone Create/Update (createSQLC/
//	updateSQLC), column-for-column via to_jsonb — VendorAccountRepository is
//	GORM-free (Phase B), so parity is measured against its own standalone
//	sqlc path, not GORM.
//
// (2) FOR UPDATE reads: GetByIDForUpdateOnTx / GetByVendorIDForUpdateOnTx
//
//	return the right row, and two concurrent transactions row-locking the
//	same vendor account serialize (the deadlock guard a future pgx ledger
//	write path needs, mirroring the owner-account writer).
package sqlc_pilot

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	fdomain "maagi/internal/modules/financial/domain"
	frepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// vendorAccountPgxWriter is the narrow method set the new *OnTx primitives give
// the concrete *VendorAccountRepository, asserted here to avoid importing the
// services package (mirrors the owner-account writer pilot's pattern).
type vendorAccountPgxWriter interface {
	CreateOnTx(ctx context.Context, tx pgx.Tx, a *fdomain.VendorAccount) error
	UpdateOnTx(ctx context.Context, tx pgx.Tx, a *fdomain.VendorAccount) error
	GetByIDForUpdateOnTx(ctx context.Context, tx pgx.Tx, id, tenantID sharedDomain.ID) (*fdomain.VendorAccount, error)
	GetByVendorIDForUpdateOnTx(ctx context.Context, tx pgx.Tx, vendorID, tenantID sharedDomain.ID) (*fdomain.VendorAccount, error)
}

func TestVendorAccountPgxWriterIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	testDB, err := setupPilotDB(t, ctx)
	require.NoError(t, err, "failed to start test postgres container")
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB, err := testDB.DB.DB()
	require.NoError(t, err, "failed to get *sql.DB from gorm")

	// Superuser pool (execRole empty ⇒ SET LOCAL ROLE skipped). RLS is bypassed
	// by the superuser on both the standalone and OnTx write paths, and row-level
	// locking (FOR UPDATE) is a separate PostgreSQL mechanism unaffected by
	// superuser status, so the same pool drives the concurrency test below.
	prevRole := database.GetExecutionRole()
	database.SetExecutionRole("")
	defer database.SetExecutionRole(prevRole)

	pool, err := database.NewPilotPgxPool(ctx, testDB.DSN)
	require.NoError(t, err, "open pilot pgx pool")
	defer pool.Close()

	tenantID := sharedDomain.MustParseID(tenantA)
	createdBy := sharedDomain.MustParseID(actor)
	created := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)

	// financial.vendor_accounts.vendor_id has an FK to financial.vendors(id) in
	// the real migrated schema, so every vendor_id used below must be seeded.
	seedVendor := func(vendorID sharedDomain.ID, name string) {
		_, err := adminDB.ExecContext(ctx,
			`INSERT INTO financial.vendors (id, tenant_id, vendor_kind, display_name, created_by)
			 VALUES ($1, $2, 'contractor', $3, $4)`,
			vendorID.String(), tenantID.String(), name, createdBy.String())
		require.NoError(t, err, "seed financial.vendors FK parent")
	}

	repoIface := frepos.NewVendorAccountRepository(pool)
	writer := repoIface.(vendorAccountPgxWriter)

	t.Run("CreateOnTx then UpdateOnTx is column-identical to the standalone Create+Update path", func(t *testing.T) {
		stdVendor, pgxVendor := sharedDomain.NewID(), sharedDomain.NewID()
		seedVendor(stdVendor, "Std Vendor")
		seedVendor(pgxVendor, "Pgx Vendor")

		stdAcct := newVendorAccountFixture(sharedDomain.NewID(), stdVendor, tenantID, createdBy, created)
		pgxAcct := newVendorAccountFixture(sharedDomain.NewID(), pgxVendor, tenantID, createdBy, created)

		// Standalone path: public Create → createSQLC (opens its own RunInTenantTx).
		require.NoError(t, repoIface.Create(ctxWithRole(ctx), stdAcct), "standalone create")
		// OnTx path: composed into a caller-supplied tx.
		require.NoError(t, database.RunInTenantTx(ctx, pool, tenantA, "agency_admin",
			func(ctx context.Context, tx pgx.Tx) error {
				return writer.CreateOnTx(ctx, tx, pgxAcct)
			}), "pgx create")

		compareVendorAccountRows(t, adminDB, stdAcct.ID.String(), pgxAcct.ID.String())

		// Apply the SAME domain mutation on both, then compare the update.
		credit := sharedDomain.NewMoneyFromMinorUnits(20000, "XOF")
		require.NoError(t, stdAcct.Credit(credit))
		require.NoError(t, repoIface.Update(ctxWithRole(ctx), stdAcct), "standalone update")

		require.NoError(t, pgxAcct.Credit(credit))
		require.NoError(t, database.RunInTenantTx(ctx, pool, tenantA, "agency_admin",
			func(ctx context.Context, tx pgx.Tx) error {
				return writer.UpdateOnTx(ctx, tx, pgxAcct)
			}), "pgx update")

		compareVendorAccountRows(t, adminDB, stdAcct.ID.String(), pgxAcct.ID.String())
	})

	t.Run("UpdateOnTx returns vendor_account_not_found_or_stale for an unknown id", func(t *testing.T) {
		ghost := newVendorAccountFixture(sharedDomain.NewID(), sharedDomain.NewID(), tenantID, createdBy, created)
		err := database.RunInTenantTx(ctx, pool, tenantA, "agency_admin", func(ctx context.Context, tx pgx.Tx) error {
			return writer.UpdateOnTx(ctx, tx, ghost)
		})
		require.Error(t, err)
		var domErr *sharedDomain.DomainError
		require.ErrorAs(t, err, &domErr)
		require.Equal(t, "vendor_account_not_found_or_stale", domErr.Type)
	})

	t.Run("GetByIDForUpdateOnTx and GetByVendorIDForUpdateOnTx return the right row", func(t *testing.T) {
		vendorID := sharedDomain.NewID()
		seedVendor(vendorID, "Lookup Vendor")
		acct := newVendorAccountFixture(sharedDomain.NewID(), vendorID, tenantID, createdBy, created)
		require.NoError(t, repoIface.Create(ctxWithRole(ctx), acct), "seed account")

		require.NoError(t, database.RunInTenantTx(ctx, pool, tenantA, "agency_admin",
			func(ctx context.Context, tx pgx.Tx) error {
				byID, err := writer.GetByIDForUpdateOnTx(ctx, tx, acct.ID, tenantID)
				if err != nil {
					return err
				}
				require.Equal(t, acct.ID.String(), byID.ID.String())
				require.Equal(t, vendorID.String(), byID.VendorID.String())
				require.Equal(t, int64(80000), byID.Balance.Amount)

				byVendor, err := writer.GetByVendorIDForUpdateOnTx(ctx, tx, vendorID, tenantID)
				if err != nil {
					return err
				}
				require.Equal(t, acct.ID.String(), byVendor.ID.String())
				require.Equal(t, vendorID.String(), byVendor.VendorID.String())
				return nil
			}))

		// Unknown id ⇒ vendor_account_not_found.
		err := database.RunInTenantTx(ctx, pool, tenantA, "agency_admin", func(ctx context.Context, tx pgx.Tx) error {
			_, err := writer.GetByIDForUpdateOnTx(ctx, tx, sharedDomain.NewID(), tenantID)
			return err
		})
		require.Error(t, err)
		var domErr *sharedDomain.DomainError
		require.ErrorAs(t, err, &domErr)
		require.Equal(t, "vendor_account_not_found", domErr.Type)
	})

	t.Run("GetByIDForUpdateOnTx serializes two concurrent transactions on the same account", func(t *testing.T) {
		vendorID := sharedDomain.NewID()
		seedVendor(vendorID, "Locked Vendor")
		acct := newVendorAccountFixture(sharedDomain.NewID(), vendorID, tenantID, createdBy, created)
		require.NoError(t, repoIface.Create(ctxWithRole(ctx), acct), "seed account")

		lockAcquired := make(chan struct{})
		var g1Released, g2Acquired time.Time
		errCh := make(chan error, 2)

		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			errCh <- database.RunInTenantTx(ctx, pool, tenantA, "agency_admin", func(ctx context.Context, tx pgx.Tx) error {
				if _, err := writer.GetByIDForUpdateOnTx(ctx, tx, acct.ID, tenantID); err != nil {
					return err
				}
				close(lockAcquired)
				time.Sleep(300 * time.Millisecond)
				g1Released = time.Now()
				return nil
			})
		}()
		go func() {
			defer wg.Done()
			<-lockAcquired
			errCh <- database.RunInTenantTx(ctx, pool, tenantA, "agency_admin", func(ctx context.Context, tx pgx.Tx) error {
				if _, err := writer.GetByIDForUpdateOnTx(ctx, tx, acct.ID, tenantID); err != nil {
					return err
				}
				g2Acquired = time.Now()
				return nil
			})
		}()
		wg.Wait()
		close(errCh)
		for err := range errCh {
			require.NoError(t, err, "both transactions must complete without error")
		}
		require.False(t, g1Released.IsZero())
		require.False(t, g2Acquired.IsZero())
		require.False(t, g2Acquired.Before(g1Released),
			"the second transaction acquired the FOR UPDATE lock before the first released it: the lock a future pgx ledger write path relies on did not serialize the two workers")
	})
}

// ctxWithRole attaches the agency_admin user role so createSQLC/updateSQLC's
// UserRoleFromContext lookup matches the OnTx path's RunInTenantTx role.
func ctxWithRole(ctx context.Context) context.Context {
	return database.ContextWithUserRole(ctx, "agency_admin")
}

// newVendorAccountFixture builds a VendorAccount with fixed (not time.Now())
// timestamps so the standalone and OnTx fixtures compare byte-equal once
// id/vendor_id are excluded.
func newVendorAccountFixture(id, vendorID, tenantID, createdBy sharedDomain.ID, created time.Time) *fdomain.VendorAccount {
	a := &fdomain.VendorAccount{
		VendorID: vendorID,
		Balance:  sharedDomain.NewMoneyFromMinorUnits(80000, "XOF"),
		Currency: "XOF",
		Status:   fdomain.VendorAccountStatusActive,
	}
	a.ID = id
	a.TenantID = tenantID
	a.CreatedBy = createdBy
	a.UpdatedBy = createdBy
	a.CreatedAt = created
	a.UpdatedAt = created
	return a
}

// compareVendorAccountRows asserts the two rows are column-for-column identical
// apart from id/vendor_id (differ by fixture design) and created_at/updated_at
// (updated_at is stamped now() by both update paths, so it is not an exact-value
// comparison in this suite).
func compareVendorAccountRows(t *testing.T, db *sql.DB, stdID, pgxID string) {
	t.Helper()
	stdRow := rowAsMap(t, db, `SELECT to_jsonb(t) FROM financial.vendor_accounts t WHERE id = $1`, stdID)
	pgxRow := rowAsMap(t, db, `SELECT to_jsonb(t) FROM financial.vendor_accounts t WHERE id = $1`, pgxID)
	for _, k := range []string{"id", "vendor_id", "created_at", "updated_at"} {
		delete(stdRow, k)
		delete(pgxRow, k)
	}
	require.Equal(t, stdRow, pgxRow, "vendor_account row parity: OnTx write must match the standalone sqlc write column-for-column")
}
