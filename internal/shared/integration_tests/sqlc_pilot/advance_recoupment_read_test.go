// Package sqlc_pilot — owner_advance_recoupments (Phase B: GORM removed
// entirely from AdvanceRecoupmentEntryRepository).
//
// Drives repositories.NewAdvanceRecoupmentEntryRepository(pilotPool) through
// ListByAdvance: the sqlc path returns a tenant's recoupment entries for an
// advance, oldest first, with the Money jsonb columns decoded — and RLS scopes
// them to the caller's tenant. The Writes subtest (bottom of the test function)
// covers the pgx WRITE path (Create — the only write; AdvanceRecoupmentEntry is
// append-only). GORM-vs-pgx parity coverage was removed with the GORM
// implementation; there is nothing left to compare against.
package sqlc_pilot

import (
	"context"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

const (
	arAdvanceA = "0000000d-0000-0000-0000-0000000000a1"
	arAdvanceB = "0000000d-0000-0000-0000-0000000000b1"
	arEntryA1  = "dddd0001-0000-0000-0000-000000000001"
	arEntryA2  = "dddd0001-0000-0000-0000-000000000002"
	arEntryB1  = "dddd0002-0000-0000-0000-000000000001"
)

func TestAdvanceRecoupmentSQLCReadIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	testDB, err := setupBarePilotDB(t, ctx)
	require.NoError(t, err)
	defer func() { _ = testDB.Container.Terminate(ctx) }()

	adminDB, err := testDB.DB.DB()
	require.NoError(t, err)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	loginRole := "sqlc_ar_login_" + suffix
	loginPwd := "pwd_" + loginRole
	execRole := "sqlc_ar_app_" + suffix

	ins := func(id, tenant, advance, recoupedAt, amount string) string {
		return fmt.Sprintf(`INSERT INTO financial.owner_advance_recoupments
		    (id, tenant_id, advance_id, payment_id, amount, remaining_after,
		     recouped_at, transaction_id, created_at, created_by, updated_at, updated_by)
		    VALUES ('%s','%s','%s', uuid_generate_v4(), '%s'::jsonb, '%s'::jsonb,
		            '%s'::timestamptz, uuid_generate_v4(), NOW(), '%s', NOW(), '%s')`,
			id, tenant, advance, amount, amount, recoupedAt, actor, actor)
	}

	setup := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE SCHEMA IF NOT EXISTS app`,
		`CREATE SCHEMA IF NOT EXISTS financial`,
		`CREATE OR REPLACE FUNCTION app.current_tenant()
		    RETURNS uuid LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
		    AS $$ SELECT NULLIF(current_setting('app.current_tenant_id', true), '')::UUID; $$`,
		`CREATE TABLE financial.owner_advance_recoupments (
		    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		    tenant_id UUID NOT NULL, advance_id UUID NOT NULL, payment_id UUID NOT NULL,
		    amount JSONB NOT NULL, remaining_after JSONB NOT NULL,
		    recouped_at TIMESTAMPTZ NOT NULL, transaction_id UUID NOT NULL,
		    created_at TIMESTAMPTZ NOT NULL, created_by UUID NOT NULL,
		    updated_at TIMESTAMPTZ NOT NULL, updated_by UUID NOT NULL
		)`,
		`ALTER TABLE financial.owner_advance_recoupments ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE financial.owner_advance_recoupments FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY tenant_isolation ON financial.owner_advance_recoupments
		    FOR ALL USING (tenant_id = app.current_tenant())`,

		// Tenant A: two entries for advance A (insert newest first to prove ORDER BY).
		ins(arEntryA2, tenantA, arAdvanceA, "2026-04-01T00:00:00Z", moneyBig),
		ins(arEntryA1, tenantA, arAdvanceA, "2026-03-01T00:00:00Z", moneyXOF),
		// Tenant B: one entry for advance B.
		ins(arEntryB1, tenantB, arAdvanceB, "2026-03-01T00:00:00Z", moneyXOF),

		fmt.Sprintf(`CREATE ROLE %s NOLOGIN NOSUPERUSER`, execRole),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, execRole),
		fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON financial.owner_advance_recoupments TO %s`, execRole),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION app.current_tenant() TO %s`, execRole),
		fmt.Sprintf(`CREATE ROLE %s LOGIN NOSUPERUSER NOINHERIT PASSWORD '%s'`, loginRole, loginPwd),
		fmt.Sprintf(`GRANT USAGE ON SCHEMA app, financial TO %s`, loginRole),
		fmt.Sprintf(`GRANT %s TO %s`, execRole, loginRole),
	}
	for _, stmt := range setup {
		if _, err := adminDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup failed (%.70q...): %v", stmt, err)
		}
	}
	defer func() {
		for _, stmt := range []string{
			fmt.Sprintf(`REVOKE ALL ON financial.owner_advance_recoupments FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, execRole),
			fmt.Sprintf(`REVOKE ALL ON SCHEMA app, financial FROM %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, loginRole),
			fmt.Sprintf(`DROP ROLE IF EXISTS %s`, execRole),
		} {
			_, _ = adminDB.ExecContext(ctx, stmt)
		}
	}()

	prevRole := database.GetExecutionRole()
	database.SetExecutionRole(execRole)
	defer database.SetExecutionRole(prevRole)

	loginDSN := substituteUserPassword(testDB.DSN, loginRole, loginPwd)
	pool, err := database.NewPilotPgxPool(ctx, loginDSN)
	require.NoError(t, err)
	defer pool.Close()

	tA := sharedDomain.MustParseID(tenantA)
	advA := sharedDomain.MustParseID(arAdvanceA)

	reqCtx := database.ContextWithUserRole(ctx, "agency_admin")
	sqlcRepo := financialRepos.NewAdvanceRecoupmentEntryRepository(pool)

	t.Run("sqlc ListByAdvance returns the advance's entries, oldest first", func(t *testing.T) {
		list, err := sqlcRepo.ListByAdvance(reqCtx, advA, tA)
		require.NoError(t, err)
		require.Len(t, list, 2, "only tenant A's entries for advance A")
		require.Equal(t, arEntryA1, list[0].ID.String(), "recouped_at ASC → March entry first")
		require.Equal(t, arEntryA2, list[1].ID.String())
		require.Equal(t, int64(80000), list[0].Amount.Amount, "Money jsonb must decode")
		require.Equal(t, "XOF", list[0].Amount.Currency)
		require.Equal(t, int64(125000), list[1].Amount.Amount)
		require.Equal(t, arAdvanceA, list[0].AdvanceID.String())
	})

	// --- Writes (Phase B): Create over the same RLS-fenced pool -----------------
	// execRole already holds INSERT/UPDATE/DELETE on
	// financial.owner_advance_recoupments (see the setup grants above), so the
	// write path is exercised on the SAME container/schema/pool as the reads —
	// no second testcontainer needed.

	t.Run("sqlc Create persists a fully-mapped row, tenant-scoped (RLS)", func(t *testing.T) {
		newTenant := sharedDomain.NewID()
		createdBy := sharedDomain.NewID()
		advanceID := sharedDomain.NewID()
		paymentID := sharedDomain.NewID()
		txID := sharedDomain.NewID()
		recoupedAt := mustParseTime(t, "2026-05-01T00:00:00Z")

		entry := financialDomain.NewAdvanceRecoupmentEntry(
			advanceID, paymentID, txID,
			sharedDomain.Money{Amount: 25000, Currency: "XOF"},
			sharedDomain.Money{Amount: 55000, Currency: "XOF"},
			recoupedAt,
			newTenant, createdBy,
		)

		require.NoError(t, sqlcRepo.Create(reqCtx, entry), "pgx Create must succeed")

		list, err := sqlcRepo.ListByAdvance(reqCtx, advanceID, newTenant)
		require.NoError(t, err, "the written row must be readable back by its own tenant")
		require.Len(t, list, 1)
		got := list[0]
		require.Equal(t, entry.ID.String(), got.ID.String())
		require.Equal(t, newTenant.String(), got.TenantID.String())
		require.Equal(t, paymentID.String(), got.PaymentID.String())
		require.Equal(t, txID.String(), got.TransactionID.String())
		require.Equal(t, int64(25000), got.Amount.Amount)
		require.Equal(t, "XOF", got.Amount.Currency)
		require.Equal(t, int64(55000), got.RemainingAfter.Amount)
		require.Equal(t, createdBy.String(), got.CreatedBy.String())

		// RLS: another tenant must not see the just-written row.
		other, err := sqlcRepo.ListByAdvance(reqCtx, advanceID, sharedDomain.NewID())
		require.NoError(t, err)
		require.Empty(t, other, "a different tenant must not read the written row (RLS)")
	})
}
